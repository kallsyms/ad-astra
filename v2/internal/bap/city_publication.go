package bap

import (
	"fmt"
	"maps"
	"math"
)

type cityContinuation uint8

const (
	cityNoContinuation cityContinuation = iota
	cityNextScene
	cityInstallNextScene
	cityCountdown
	cityUnload
)

func (core *selectedAccountCore) acknowledgeCityContinuation(next cityContinuation) {
	if next == cityNoContinuation || core.City == nil {
		return
	}
	if next == cityInstallNextScene && core.City.Phase == 0 && core.City.continuation == cityNextScene {
		core.City.continuation = next
		if demand := core.pendingMissionSnapshot(); demand != nil {
			demand.city = true
		}
	}
}

func (core *selectedAccountCore) observeCityState(key StorySensorKey, state missionSensorState) {
	city := core.City
	previous := city.observed[key]
	if movie, ok := core.MissionAuthority[key].(CinematicSensorState); ok &&
		movie.Unknown08 && !previous.activationKnown {
		previous.activationKnown, previous.activation = true, movie.Unknown00
	}
	if city.observed == nil {
		city.observed = make(map[StorySensorKey]observedCinematicState)
	}
	city.nextObservation++
	next := observedCinematicState{state: state, revision: city.nextObservation, lifecycle: core.cinematicLifecycle[key]}
	if _, ok := state.(CinematicSensorState); ok && next.lifecycle == cinematicStopping {
		next.activationKnown, next.activation = previous.activationKnown, previous.activation
	}
	city.observed[key] = next
}

// Only matching whole-write observations advance the logical movie sequence.
// Encoding and investment publication stay in the ordinary owned drain/adapter.
func (core *selectedAccountCore) acknowledgeCityObservations(revisions map[StorySensorKey]uint64) {
	city := core.City
	if city == nil {
		return
	}
	for key, revision := range revisions {
		observed, exists := city.observed[key]
		if !exists || observed.revision != revision {
			continue
		}
		if _, ok := observed.state.(CinematicSensorState); ok && observed.lifecycle == cinematicRetired {
			if city.Phase == 0 && key == city.Keys[0] {
				city.continuation = cityNextScene
			} else if city.Phase == 1 && key == city.Keys[1] {
				city.continuation = cityCountdown
			}
		}
		if life, ok := observed.state.(ActivityLifetimeState); ok && life.Phase == ActivityLifetimeCountdown && city.Phase == 1 {
			city.continuation = cityUnload
			city.countdownPending = false
		}
		delete(city.observed, key)
	}
	if city.continuation != cityNoContinuation {
		if demand := core.pendingMissionSnapshot(); demand != nil {
			demand.city = true
		}
	}
}

func (core *selectedAccountCore) bindCityPublicationObservations(publication *cinematicStatePublication) {
	city := core.City
	for key, revision := range publication.observations {
		observed, exists := city.observed[key]
		if !exists || observed.revision != revision {
			continue
		}
		observed.state = publication.states[key]
		if movie, ok := observed.state.(CinematicSensorState); ok {
			if observed.lifecycle == cinematicPlaying || observed.lifecycle == cinematicStopping {
				observed.activationKnown, observed.activation = true, movie.Unknown00
			}
			for i, movieKey := range city.Keys {
				if key == movieKey {
					city.Movies[i] = movie
				}
			}
		}
		city.observed[key] = observed
	}
}

// Record the revision of this phase's actually written load application. A
// matching client acknowledgment can arrive while that write is blocked; its
// already validated MembershipAcknowledged value is reconsidered afterward.
type cityLoadPublication struct {
	revision uint32
	load     MembershipLoadState
}

func (core *selectedAccountCore) noteCityLoadPublished(publication *cityLoadPublication) {
	city := core.City
	if publication == nil || publication.revision == 0 || city == nil || city.Phase > 1 ||
		publication.load.GoalPhase != 0 || publication.load.Goal.Index != int32(25+city.Phase) || core.Load != publication.load {
		return
	}
	if !city.LoadReady || city.loadRevision == 0 {
		city.LoadReady, city.loadRevision = true, publication.revision
	}
}

func (s *Session) prepareCityStatePublication(token [8]byte, loadChanged bool) (*cinematicStatePublication, error) {
	core := s.selectedCore
	preparedCore := *core
	preparedCore.cinematicLifecycle = maps.Clone(core.cinematicLifecycle)
	preparedCore.ActivityEvents = core.ActivityEvents.clone()
	preparedCity := *core.City
	if core.PlayerEntry != nil {
		preparedCore.PlayerEntry = resourcePointer(*core.PlayerEntry)
	}
	preparedCity.observed = maps.Clone(core.City.observed)
	preparedCore.City = &preparedCity
	publication, err := prepareCityStatePublication(&preparedCore, *s.restorationWire(), token, loadChanged)
	if err != nil {
		return nil, err
	}
	*core.City = preparedCity
	core.PlayerEntry = preparedCore.PlayerEntry
	core.ActivityEvents = preparedCore.ActivityEvents
	core.cinematicLifecycle = preparedCore.cinematicLifecycle
	core.Load, core.Globals, core.Membership = preparedCore.Load, preparedCore.Globals, preparedCore.Membership
	if publication.membership != nil && core.DeferredMissionSnapshot != nil {
		core.DeferredMissionSnapshot.cityLoad = true
	}
	return publication, nil
}

func prepareCityStatePublication(core *selectedAccountCore, wire towerBubbleState, token [8]byte, loadChanged bool) (*cinematicStatePublication, error) {
	city := core.City
	if entry := core.PlayerEntry; entry != nil && entry.eligible && !entry.published {
		if wire.responseContext == math.MaxUint32 {
			return nil, fmt.Errorf("city entry response context exhausted")
		}
		event, due, err := core.ActivityEvents.freeze(entry.id(), core.MissionSeed, entry.payload, incidentActivityPlayer)
		if err != nil {
			return nil, err
		}
		if due {
			body, err := event.marshal()
			if err != nil {
				return nil, err
			}
			row := wire.generatedResponse(token, SAIncident, body)
			// This event is its own stage; independent load demand remains for
			// the existing drain after the entry receipt.
			city.entryLoadPending = city.entryLoadPending || loadChanged
			return &cinematicStatePublication{rows: []SelectedAccountResponse{row}, events: []activityEventPublication{event}, wire: wire}, nil
		}
	}
	lifeKey := StorySensorKey{storyCommonRegistry, 16, 3}
	continuation := city.continuation
	if continuation == cityNextScene {
		return prepareCityPhaseAnnouncement(core, wire, token)
	}
	switch continuation {
	case cityInstallNextScene:
		city.selectPhase(1)
		core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 26, Hash: EmptyDefinitionHash}
		core.Load.GoalPhase = 2
		core.Globals.ReferenceIndex = 26
		loadChanged = true
	case cityCountdown:
		city.countdownPending = true
		city.Lifetime.Phase = ActivityLifetimeCountdown
		city.Lifetime.Unknown01 = 0
	case cityUnload:
		city.Phase = 2
		city.Lifetime.Phase = ActivityLifetimePhase(8)
		city.Lifetime.Unknown01 = 0
		city.Lifetime.PhaseIndex = 2
		city.Lifetime.PhaseHash = EmptyDefinitionHash
		city.Lifetime.MapBubble = -1
		// Phase8 releases the cinematic manager. It does not request another
		// server load: hardware3736 still publishes the preceding Goal0/26
		// after the client's Current withdrawal and source-mask release.
	}
	if continuation != cityNoContinuation {
		core.observeCityState(lifeKey, city.Lifetime)
		city.continuation = cityNoContinuation
	}
	if loadChanged {
		core.Membership.Load = core.Load.Marshal()
	}
	var countdown *int32
	if city.countdownPending {
		countdown = resourcePointer(int32(0))
	}
	publication, err := prepareCinematicStatePublication(core, wire, token, city.observed, city.Keys[:], nil, countdown)
	if err != nil {
		return nil, err
	}
	if loadChanged {
		if publication.wire.responseContext == math.MaxUint32 {
			return nil, fmt.Errorf("city membership response context exhausted")
		}
		membership, delta := cityLoadMembership(core)
		publication.wire.revision = membership.Revision
		publication.rows = append(publication.rows, publication.wire.generatedResponse(token, SAReplicateMembership, delta.marshal()))
		publication.membership = &membership
	}
	return publication, nil
}

// Hardware3621→3625→3629 has no intervening input: retirement is followed
// by a next-phase announcement/Goal1, then lifetime installation/Goal2.
// Each stage is frozen by the ordinary owned publication engine; its receipt
// makes the following stage eligible without inferring a retail time delay.
func prepareCityPhaseAnnouncement(core *selectedAccountCore, wire towerBubbleState, token [8]byte) (*cinematicStatePublication, error) {
	if wire.responseContext > math.MaxUint32-2 {
		return nil, fmt.Errorf("city phase announcement context exhausted")
	}
	next := *core.City
	next.selectPhase(1)
	payload := ActivityPhaseIncident{Unknown18: core.MissionSeed, ActivityIndex: core.Definition.ActivityIndex, PhaseHash: next.Lifetime.PhaseHash}
	event, due, err := core.ActivityEvents.freeze("city/next-phase", core.MissionSeed, payload, incidentActivityPhase)
	if err != nil {
		return nil, err
	}
	if !due {
		return nil, fmt.Errorf("city phase announcement already acknowledged without continuation")
	}
	body, err := event.marshal()
	if err != nil {
		return nil, err
	}
	core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 26, Hash: EmptyDefinitionHash}
	core.Load.GoalPhase = 1
	membership, delta := cityLoadMembership(core)
	wire.revision = membership.Revision
	publication := &cinematicStatePublication{
		wire: wire, membership: &membership,
		events: []activityEventPublication{event}, cityNext: cityInstallNextScene,
	}
	publication.rows = []SelectedAccountResponse{
		publication.wire.generatedResponse(token, SAIncident, body),
		publication.wire.generatedResponse(token, SAReplicateMembership, delta.marshal()),
	}
	return publication, nil
}

// Load application republishes the configured members with its load tuple.
// Identity slots remain retained, rather than becoming part of every delta.
func cityLoadMembership(core *selectedAccountCore) (towerMembership, towerMembership) {
	delta := towerMembership{
		Revision: core.Membership.Revision + 1,
		Groups:   core.Membership.Groups,
		Members:  append([]bubbleMember(nil), core.Membership.Members...),
		Load:     core.Load.Marshal(),
	}
	retained := cloneMembershipDelta(core.Membership)
	mergeTowerMembership(&retained, delta)
	return retained, delta
}
