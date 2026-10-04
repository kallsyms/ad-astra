package bap

import (
	"context"
	"fmt"
	"maps"
)

// Guardian feedback records intent under the admission lock. Publication uses
// the same frozen plan/demand drain as other missions, so one-shot cinematic
// retirement remains pending while an earlier writer owns the stream.
func (s *Session) sendGuardianOwnedState(ctx context.Context, req SelectedAccountRequest, loadChanged bool) error {
	return s.sendOwnedCinematicState(ctx, req, loadChanged, "guardian-state")
}

func (core *selectedAccountCore) retainCinematicDemand(demand *missionSnapshotDemand, id string, loadChanged bool) {
	if id == "guardian-state" {
		demand.guardian = true
		demand.guardianLoad = demand.guardianLoad || loadChanged
	} else if id == "destination-state" {
		demand.destination = true
		demand.destinationLoad = demand.destinationLoad || core.Startup.Cinematic.Phase == CinematicRetired
	} else {
		demand.city = true
		demand.cityLoad = demand.cityLoad || loadChanged
	}
}

func (s *Session) sendOwnedCinematicState(ctx context.Context, req SelectedAccountRequest, loadChanged bool, id string) error {
	s.mu.Lock()
	core, a, generation := s.selectedCore, s.activity, s.resourceJoinGeneration
	if core == nil || id == "guardian-state" && core.Guardian == nil || id == "city-state" && core.City == nil || id == "destination-state" && core.Startup == nil {
		s.mu.Unlock()
		return nil
	}
	if id != "guardian-state" && id != "city-state" && id != "destination-state" {
		s.mu.Unlock()
		return fmt.Errorf("unsupported cinematic publication owner %q", id)
	}
	if s.closed.Load() || req.ServiceToken != s.serviceToken || a == nil {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	if demand := core.pendingMissionSnapshot(); demand != nil {
		core.retainCinematicDemand(demand, id, loadChanged)
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if plan := a.storyPending[id]; plan != nil {
		if err := a.deliverStoryPlan(ctx, id, plan); err != nil {
			return err
		}
	}
	if err := a.publishDueSensorStatus(s); err != nil {
		return err
	}
	s.mu.Lock()
	if s.selectedCore != core || s.resourceJoinGeneration != generation || a.retired || a.sockets[0] != s || s.closed.Load() || req.ServiceToken != s.serviceToken {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	if len(a.storyPending) != 0 || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	core.MissionPublishing = true
	demand := core.pendingMissionSnapshot()
	core.retainCinematicDemand(demand, id, loadChanged)
	owner := &storyDeliveryOwner{target: s, core: core, generation: generation,
		baseline: map[StorySensorKey]missionSensorState{}, initial: maps.Clone(core.SensorAuthority)}
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	s.mu.Unlock()
	return a.deliverStoryPlan(ctx, id, plan)
}

type cinematicStatePublication struct {
	rows            []SelectedAccountResponse
	states          map[StorySensorKey]missionSensorState
	baseline        map[StorySensorKey]missionSensorState
	observations    map[StorySensorKey]uint64
	clock           gameplayClockState
	wire            towerBubbleState
	membership      *towerMembership
	events          []activityEventPublication
	cityNext        cityContinuation
	destinationLoad *destinationPlayablePublication
}

// Caller holds Session.mu. Only validated observed changes enter these stages;
// a full retained scene is not a substitute for a startup/cinematic transition.
func (s *Session) prepareGuardianStatePublication(token [8]byte, loadChanged bool) (*cinematicStatePublication, error) {
	return prepareGuardianStatePublication(s.selectedCore, *s.restorationWire(), token, loadChanged)
}

func prepareGuardianStatePublication(core *selectedAccountCore, wire towerBubbleState, token [8]byte, loadChanged bool) (*cinematicStatePublication, error) {
	if core == nil || core.Guardian == nil {
		return &cinematicStatePublication{wire: wire}, nil
	}
	var entries []cinematicPhaseEntry
	if observed, exists := core.Guardian.observed[StorySensorKey{0x4786c0e0, 16, 3}]; exists {
		if life, ok := observed.state.(ActivityLifetimeState); ok {
			for _, command := range guardianPhaseEntryCommands(life) {
				key, err := command.sensorKey("guardian")
				if err != nil {
					return nil, err
				}
				entries = append(entries, cinematicPhaseEntry{key, command.State, command.Restart})
			}
		}
	}
	publication, err := prepareCinematicStatePublication(core, wire, token, core.Guardian.observed, core.Guardian.MovieKeys[:], entries, nil)
	if err != nil {
		return nil, err
	}
	if loadChanged {
		rows, membership, err := core.guardianLoadRows(&publication.wire, token)
		if err != nil {
			return nil, err
		}
		publication.rows = append(publication.rows, rows...)
		publication.membership = &membership
	}
	return publication, nil
}

type cinematicPhaseEntry struct {
	key     StorySensorKey
	state   missionSensorState
	restart bool
}

// The typed handshake and cinematic binding are shared. Authored phase-entry
// commands and movie ordering remain the owning activity's policy.
func prepareCinematicStatePublication(core *selectedAccountCore, wire towerBubbleState, token [8]byte, observations map[StorySensorKey]observedCinematicState, movieKeys []StorySensorKey, phaseEntry []cinematicPhaseEntry, countdown *int32) (*cinematicStatePublication, error) {
	publication := &cinematicStatePublication{states: map[StorySensorKey]missionSensorState{}, observations: map[StorySensorKey]uint64{}, wire: wire}
	baseline, err := core.storyBaselineAuthorities()
	if err != nil {
		return nil, err
	}
	publication.baseline = baseline
	var stages missionPublicationStages
	lifetimeKey := StorySensorKey{0x4786c0e0, 16, 3}
	if observed, exists := observations[lifetimeKey]; exists {
		previous, previousOK := baseline[lifetimeKey].(ActivityLifetimeState)
		next, nextOK := observed.state.(ActivityLifetimeState)
		if !previousOK || !nextOK {
			return nil, fmt.Errorf("cinematic startup has no typed lifetime")
		}
		if startupLifetimeTransition(previous.Phase, next.Phase) {
			stage, states, err := core.prepareStartupLifetimeWithRoster(previous.Phase, next, baseline)
			if err != nil {
				return nil, err
			}
			stages.addStartup(stage)
			maps.Copy(publication.states, states)
			prepared := core.prepareMissionCommands()
			for _, command := range phaseEntry {
				key := command.key
				if prior, exists := baseline[key]; exists {
					prepared.core.MissionAuthority[key] = prior
				}
				result, err := prepared.apply(key, command.state, command.restart, core.MissionClock)
				if err != nil {
					return nil, err
				}
				// Phase entry initializes this local authority before dependent
				// cinematic activation. Its native full initial envelope resets.
				record, err := missionCommandRecord(result.Publication, true)
				if err != nil {
					return nil, err
				}
				if err := stages.add(key, record); err != nil {
					return nil, err
				}
				publication.states[key] = result.Retained
			}
			// Activity policy supplied any phase-entry commands above. Keep
			// that application boundary separate from movie activation.
			stages.barrier()
		} else {
			if countdown != nil {
				if next.Phase != ActivityLifetimeCountdown {
					return nil, fmt.Errorf("cinematic countdown has no matching lifetime")
				}
				timer, err := missionCommandRecord(missionTimerState{missionCountdownState(*countdown, 0)}, true)
				if err != nil {
					return nil, err
				}
				if err := stages.addDerived(missionCountdownKey, timer); err != nil {
					return nil, err
				}
			}
			record, err := missionCommandRecord(next, false)
			if err != nil {
				return nil, err
			}
			if err := stages.add(lifetimeKey, record); err != nil {
				return nil, err
			}
			publication.states[lifetimeKey] = next
		}
		publication.observations[lifetimeKey] = observed.revision
	}
	for _, key := range movieKeys {
		observed, exists := observations[key]
		if !exists {
			continue
		}
		record, err := missionCommandRecord(observed.state, false)
		if err != nil {
			return nil, err
		}
		if err := stages.add(key, record); err != nil {
			return nil, err
		}
		movie, ok := observed.state.(CinematicSensorState)
		if !ok {
			return nil, fmt.Errorf("cinematic observation has wrong authority type")
		}
		command := missionCinematicPublication{index: len(stages.current) - 1, state: movie}
		if observed.activationKnown {
			command.pendingActivation = resourcePointer(observed.activation)
		}
		stages.cinematics = append(stages.cinematics, command)
		publication.states[key] = observed.state
		publication.observations[key] = observed.revision
	}
	built, err := stages.build()
	if err != nil {
		return nil, err
	}
	clock, world := core.publicationGameplayClock()
	worldState := maps.Clone(baseline)
	for _, stage := range built {
		if countdown != nil && len(stage.records) != 0 && stage.records[0].Key == missionCountdownKey {
			stage.countdown = countdown
		}
		if err := stage.includeGameplayClock(clock, activityScoreboardKey); err != nil {
			return nil, err
		}
		row, next, bound, err := stage.responseWithWorldState(&publication.wire, token, clock, world, worldState)
		if err != nil {
			return nil, err
		}
		clock = next
		maps.Copy(worldState, bound)
		maps.Copy(publication.states, bound)
		publication.rows = append(publication.rows, row)
	}
	publication.clock = clock
	return publication, nil
}

func (core *selectedAccountCore) guardianLoadRows(wire *towerBubbleState, token [8]byte) ([]SelectedAccountResponse, towerMembership, error) {
	globals, err := core.Globals.Marshal()
	if err != nil {
		return nil, towerMembership{}, err
	}
	membership := core.Membership
	membership.Revision++
	wire.global, wire.revision = globals, membership.Revision
	return []SelectedAccountResponse{wire.generatedResponse(token, SAGlobalActivityState, globals), wire.generatedResponse(token, SAReplicateMembership, membership.marshal())}, membership, nil
}

func (s *Session) guardianLoadRowsLocked(token [8]byte) ([]SelectedAccountResponse, error) {
	wire := *s.restorationWire()
	rows, membership, err := s.selectedCore.guardianLoadRows(&wire, token)
	if err != nil {
		return nil, err
	}
	s.selectedCore.Membership = membership
	*s.restorationWire() = wire
	return rows, nil
}

// A prepared activation remains legitimate lineage for a client incident even
// when only a prefix reached the client. Published authority still follows its
// whole-write receipt; newer observed revisions are never replaced here.
func (core *selectedAccountCore) bindGuardianPublicationObservations(publication *cinematicStatePublication) {
	for key, revision := range publication.observations {
		if observed, exists := core.Guardian.observed[key]; exists && observed.revision == revision {
			observed.state = publication.states[key]
			if movie, ok := observed.state.(CinematicSensorState); ok && (movie.Phase == CinematicPlaying || movie.Phase == CinematicStopping) {
				observed.activationKnown, observed.activation = true, movie.Unknown00
			}
			core.Guardian.observed[key] = observed
		}
	}
}
