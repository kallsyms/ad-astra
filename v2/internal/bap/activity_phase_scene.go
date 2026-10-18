package bap

import (
	"context"
	"fmt"
	"maps"
	"reflect"
)

// A Current transition is an occurrence, not a request count or a permanent
// phase-hash deduplication key. Transport replacement retains this world state.
type activityPhaseSceneState struct {
	current    bubbleReference
	observed   bool
	occurrence uint64
	published  uint64
}

func (state *activityPhaseSceneState) observeCurrent(current bubbleReference) {
	if state.observed && state.current.Index == current.Index && state.current.Hash == current.Hash {
		return
	}
	state.current, state.observed = current, true
	if current.Index >= 0 {
		state.occurrence++
	}
}

// These primary mission adapters publish their owned lifetime at committed
// scene entry. Public rooms and cinematic-only City have different ownership.
func (core *selectedAccountCore) ownsPhaseScenePublication() bool {
	if core.Role != SelectedAccountPrimaryStream {
		return false
	}
	switch core.Selection {
	case guardianActivity, restorationActivity, darkWithinActivity, warmindActivity, devilsLairActivity, crotasEndActivity, crotasEndHardActivity:
		return true
	default:
		return false
	}
}

type missionScenePublication struct {
	rows                      []SelectedAccountResponse
	states                    map[StorySensorKey]missionSensorState
	initial                   map[StorySensorKey]SensorInitialState
	visited                   map[StorySensorKey]bool
	events                    []activityEventPublication
	scene                     int32
	entry                     uint64
	initialize                bool
	restrictionFloor          uint32
	resetRestrictionReadiness bool
	supersession              *destinationSceneSupersession
}

// Caller holds the session lock. Constructors work on private maps; only the
// frozen wire reservation and event serial are retained before the write.
func (s *Session) prepareOwnedPhaseScene(demand *missionSnapshotDemand) (*missionScenePublication, error) {
	core, wire := s.selectedCore, *s.restorationWire()
	publication := &missionScenePublication{scene: demand.scene, initialize: demand.initialize}
	reference, committed := core.sceneReference(&wire)
	if reference == nil || reference.Index != demand.scene {
		// A newer Current superseded a not-yet-prepared request.
		return nil, nil
	}
	if committed && core.ClientSceneInitialized && core.VisitedScenes[demand.scene] && !wire.handoff && core.PhaseScenes.published == core.PhaseScenes.occurrence {
		// A duplicate Current arrived while the exact scene write was pending.
		return nil, nil
	}
	private := *core
	private.MissionPublishing = false
	private.MissionAuthority = maps.Clone(core.MissionAuthority)
	private.SensorAuthority = maps.Clone(core.SensorAuthority)
	private.VisitedSensors = maps.Clone(core.VisitedSensors)
	private.VisitedScenes = maps.Clone(core.VisitedScenes)
	private.ActivityEvents = core.ActivityEvents.clone()
	private.PublicWorld = nil
	private.MissionClock = wire.sensorSequence
	if committed {
		if err := private.prepareDevilsLairEntryLifetime(demand.scene); err != nil {
			return nil, err
		}
	}
	body, err := private.buildDestinationSensorSnapshot(demand.scene, demand.reset, demand.initialize)
	if err != nil {
		return nil, err
	}
	publication.resetRestrictionReadiness = demand.initialize && core.managedRespawnRestriction()
	publication.restrictionFloor = private.respawnRestrictionFloor
	if demand.coupled {
		publication.rows = append(publication.rows, wire.generatedResponse(s.serviceToken, SAReplicateMembership, core.Membership.marshal()))
	}
	entry := core.PhaseScenes
	if committed && entry.observed && entry.current.Index == demand.scene && entry.occurrence != entry.published {
		life, ok := private.MissionAuthority[private.lifetimeSensorKey()].(ActivityLifetimeState)
		// Scripted initial scenes precede phase selection. Admission already
		// publishes the null-phase lifetime; scene delivery must not wait for
		// Ready or manufacture a notification for that unselected phase.
		publication.entry = entry.occurrence
		if ok && life.PhaseIndex >= 0 && life.PhaseHash != EmptyDefinitionHash {
			payload := ActivityPhaseIncident{Unknown18: core.MissionSeed, ActivityIndex: core.Definition.ActivityIndex, PhaseHash: life.PhaseHash, Unknown28: true}
			id := fmt.Sprintf("phase-scene/%d", entry.occurrence)
			event, due, err := private.ActivityEvents.freeze(id, core.MissionSeed, payload, incidentActivityPhase)
			if err != nil {
				return nil, err
			}
			if due {
				encoded, err := event.marshal()
				if err != nil {
					return nil, err
				}
				publication.rows = append(publication.rows, wire.generatedResponse(s.serviceToken, SAIncident, encoded))
				publication.events = append(publication.events, event)
			}
		}
	}
	publication.supersession = wire.destinationSceneSupersession(core, demand.scene, committed)
	publication.rows = append(publication.rows, destinationSceneRows(&private, &wire, s.serviceToken, demand.scene, committed, body)...)
	if demand.coupled {
		globals, err := core.Globals.Marshal()
		if err != nil {
			return nil, err
		}
		publication.rows = append(publication.rows, wire.generatedResponse(s.serviceToken, SAGlobalActivityState, globals), wire.generatedResponse(s.serviceToken, 2, core.World.Marshal()))
	}
	publication.states = make(map[StorySensorKey]missionSensorState)
	for key, state := range private.MissionAuthority {
		if !reflect.DeepEqual(state, core.MissionAuthority[key]) {
			publication.states[key] = state
		}
	}
	publication.initial = make(map[StorySensorKey]SensorInitialState)
	for key, state := range private.SensorAuthority {
		if !reflect.DeepEqual(state, core.SensorAuthority[key]) {
			publication.initial[key] = state
		}
	}
	publication.visited = maps.Clone(private.VisitedSensors)
	core.ActivityEvents = private.ActivityEvents
	*s.restorationWire() = wire
	return publication, nil
}

func (core *selectedAccountCore) commitOwnedPhaseScene(wire *towerBubbleState, publication *missionScenePublication) {
	wire.commitDestinationSceneSupersession(core, publication.supersession)
	if core.SensorAuthority == nil {
		core.SensorAuthority = make(map[StorySensorKey]SensorInitialState)
	}
	for key, state := range publication.initial {
		if _, exists := core.SensorAuthority[key]; !exists {
			core.SensorAuthority[key] = state
		}
	}
	if core.VisitedSensors == nil {
		core.VisitedSensors = make(map[StorySensorKey]bool)
	}
	maps.Copy(core.VisitedSensors, publication.visited)
	if core.VisitedScenes == nil {
		core.VisitedScenes = make(map[int32]bool)
	}
	core.VisitedScenes[publication.scene] = true
	core.PhaseScenes.published = max(core.PhaseScenes.published, publication.entry)
	if publication.initialize && wire.current != nil && wire.current.Index == publication.scene && (publication.entry == 0 || core.PhaseScenes.occurrence == publication.entry) {
		if publication.resetRestrictionReadiness {
			core.respawnRestrictionFloor = publication.restrictionFloor
			core.respawnRestrictionReady = nil
		}
		core.ClientSceneInitialized, wire.active = true, true
	}
}

// The caller serializes bubble changes. This joins the existing snapshot owner
// when a mission write is already pending; otherwise it creates that same plan.
func (s *Session) sendOwnedPhaseScene(ctx context.Context, req SelectedAccountRequest, core *selectedAccountCore, index int32, initialize bool) error {
	s.mu.Lock()
	a, generation := s.activity, s.resourceJoinGeneration
	if s.selectedCore != core || a == nil {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	retain := func(demand *missionSnapshotDemand) {
		demand.scene, demand.sceneRequested = index, true
		demand.reset, demand.coupled, demand.phaseScene = true, true, true
		demand.initialize = demand.initialize || initialize
	}
	if core.MissionPublishing {
		// A validated fresh Current remains intent even while the replacement
		// baseline is unreceived. That baseline still owns the first write.
		if core.DeferredMissionSnapshot == nil {
			core.DeferredMissionSnapshot = &missionSnapshotDemand{}
		}
		retain(core.DeferredMissionSnapshot)
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	s.mu.Lock()
	if s.selectedCore != core || s.resourceJoinGeneration != generation || a.retired || a.sockets[0] != s || s.closed.Load() || s.serviceToken != req.ServiceToken {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	if len(a.storyPending) != 0 || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	if core.DeferredMissionSnapshot == nil {
		core.DeferredMissionSnapshot = &missionSnapshotDemand{}
	}
	retain(core.DeferredMissionSnapshot)
	s.mu.Unlock()
	return a.publishPendingMissionSnapshot(ctx, s, core, generation)
}

// Caller holds the activity lock. An obsolete control owner can release an
// already accepted Current initializer or generic snapshot. Adopt that demand
// into the existing delivery plan without waiting for another client input.
func (a *activityInstance) publishPendingMissionSnapshot(ctx context.Context, s *Session, core *selectedAccountCore, generation uint64) error {
	s.mu.Lock()
	if s.selectedCore != core || s.resourceJoinGeneration != generation || a.retired || a.sockets[0] != s || s.closed.Load() {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	if len(a.storyPending) != 0 || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	if core.DeferredMissionSnapshot == nil {
		s.mu.Unlock()
		return nil
	}
	core.MissionPublishing = true
	owner := &storyDeliveryOwner{target: s, core: core, generation: generation, baseline: map[StorySensorKey]missionSensorState{}, initial: maps.Clone(core.SensorAuthority)}
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending["phase-scene"] = plan
	s.mu.Unlock()
	return a.deliverStoryPlan(ctx, "phase-scene", plan)
}
