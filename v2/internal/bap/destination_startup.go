package bap

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"reflect"
	"strings"
)

// destinationStartup is intentionally bounded to the first playable objective.
// Later encounters belong to mission scripts, not transport/bootstrap policy.
// Each instance belongs to the selected-account admission and its service lease.
type destinationStartup struct {
	CinematicKey        *StorySensorKey
	ObjectiveKey        StorySensorKey
	Cinematic           CinematicSensorState
	Lifetime            ActivityLifetimeState
	Objective           *PlayerObjectiveState
	Playable            WorldLoadReference
	InitialLoadComplete bool
	PlayableRequested   bool
	Complete            bool
	LastIncident        *uint32
	observed            map[StorySensorKey]observedCinematicState
	nextObservation     uint64
	definition          *destinationStartupDefinition
	lifetimeKey         StorySensorKey
}

// A mission opts into the existing cinematic/load handshake with authored
// names and scene references. This metadata does not grant Ready or completion.
type destinationStartupDefinition struct {
	CinematicRegistry  uint32
	CinematicName      string
	ObjectiveRegistry  uint32
	ObjectiveName      string
	NoObjective        bool
	Playable           WorldLoadReference
	InitialPhaseHash   uint32
	PlayablePhaseIndex int32
	PlayablePhaseHash  uint32
}

func authoredPhaseHash(name string) uint32 {
	phase, _, _ := strings.Cut(name, ".")
	return authoredNameHash(phase)
}

func authoredNameHash(name string) uint32 {
	h := fnv.New32()
	_, _ = h.Write([]byte(name))
	return h.Sum32()
}
func newDestinationStartup(core *selectedAccountCore) (*destinationStartup, error) {
	if core.Role != SelectedAccountPrimaryStream || core.Catalog == "" {
		return nil, nil
	}
	if adapter := core.missionAdapter(); adapter != nil && adapter.Startup != nil {
		return newConfiguredDestinationStartup(core, *adapter.Startup)
	}
	scene, err := destinationPackageScene(core.Catalog, core.Definition.InitialInsertion)
	if err != nil {
		return nil, err
	}
	var cinematicName, objectiveName string
	var registry string
	playable := WorldLoadReference{Unknown00: 1, Index: core.Definition.InitialInsertion, Hash: core.Definition.InitialSpawnHash}
	switch core.Catalog {
	case "moon":
		registry = "7029bd3d"
		cinematicName = "phase_intro_cin.pf_cine_109_mnr._cinematic"
		objectiveName = "phase_1_accelerator.pf_gen_obj_explore._player_objective"
		playable.Index = 8
	case "mars":
		registry = "c1799e02"
		cinematicName = "phase_plains_cinematic.sp_cinematic_bookend._cinematic"
		objectiveName = "phase_plains_intro.sp_objective_vent._player_objective"
		playable.Index = 144
		playable.Hash = 0x4398aad3
	case "venus":
		registry = "6d4a34f4"
		objectiveName = "phase_goto_tides.southern_tides_objective._player_objective"
	default:
		return nil, nil
	}
	playableScene, err := destinationPackageScene(core.Catalog, playable.Index)
	if err != nil {
		return nil, err
	}
	objective, err := playableScene.sensorNamed(registry, objectiveName, 32)
	if err != nil {
		return nil, err
	}
	key, err := objective.sensorKey()
	if err != nil {
		return nil, err
	}
	life := initialActivityLifetimeState(ActivityLifetimeInitial)
	life.PhaseIndex = 0
	life.PhaseHash = authoredPhaseHash(objectiveName)
	life.MapBubble = playable.Index >> 3
	startup := &destinationStartup{ObjectiveKey: key, Playable: playable, Lifetime: life, InitialLoadComplete: core.Definition.InitialLoad == InitialActivityLoadIdle}
	if cinematicName != "" {
		def, err := scene.sensorNamed(registry, cinematicName, 6)
		if err != nil {
			return nil, err
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		startup.CinematicKey = &key
		startup.Cinematic = CinematicSensorState{Phase: CinematicIdle, Source: nullSensorReference(), Team: -1}
		startup.Lifetime.PhaseHash = authoredPhaseHash(cinematicName)
	} else {
		startup.Lifetime.PhaseIndex = 1
		startup.Lifetime.MapBubble = 21
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = make(map[StorySensorKey]missionSensorState)
	}
	core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = startup.Lifetime
	if startup.CinematicKey != nil {
		core.MissionAuthority[*startup.CinematicKey] = startup.Cinematic
	}
	return startup, nil
}

func newConfiguredDestinationStartup(core *selectedAccountCore, definition destinationStartupDefinition) (*destinationStartup, error) {
	if definition.Playable.Index < 0 || definition.Playable.Unknown00 != 1 || definition.PlayablePhaseIndex < 0 ||
		definition.NoObjective && (definition.ObjectiveName != "" || definition.ObjectiveRegistry != 0) ||
		!definition.NoObjective && (definition.ObjectiveName == "" || definition.ObjectiveRegistry == 0) ||
		(definition.CinematicName == "") != (definition.CinematicRegistry == 0) {
		return nil, fmt.Errorf("invalid destination startup definition")
	}
	initial, err := destinationPackageScene(core.Catalog, core.Definition.InitialInsertion)
	if err != nil {
		return nil, err
	}
	playable, err := destinationPackageScene(core.Catalog, definition.Playable.Index)
	if err != nil {
		return nil, err
	}
	layout, err := destinationAdmissionLayout(initial)
	if err != nil {
		return nil, err
	}
	// Existing movie publication and load consumers use this gameplay common
	// registry. Opt-in metadata does not extend their supported layout.
	if layout.Registry != 0x4786c0e0 || layout.Lifetime != 3 || layout.FirstPlayer != 5 {
		return nil, fmt.Errorf("destination startup requires the gameplay common layout")
	}
	playableLayout, err := destinationAdmissionLayout(playable)
	if err != nil || !reflect.DeepEqual(playableLayout, layout) {
		return nil, fmt.Errorf("destination startup changes its admission layout")
	}
	lifetime := initialActivityLifetimeState(ActivityLifetimeInitial)
	lifetime.PhaseIndex = 0
	lifetime.PhaseHash = definition.InitialPhaseHash
	lifetime.MapBubble = definition.Playable.Index >> 3
	startup := &destinationStartup{
		definition: &definition, lifetimeKey: StorySensorKey{layout.Registry, 16, layout.Lifetime},
		Playable: definition.Playable, Lifetime: lifetime,
		InitialLoadComplete: core.Definition.InitialLoad == InitialActivityLoadIdle,
	}
	if !definition.NoObjective {
		objective, err := playable.sensorNamed(fmt.Sprintf("%08x", definition.ObjectiveRegistry), definition.ObjectiveName, 32)
		if err != nil {
			return nil, err
		}
		startup.ObjectiveKey, err = objective.sensorKey()
		if err != nil {
			return nil, err
		}
	}
	if definition.CinematicName != "" {
		movie, err := initial.sensorNamed(fmt.Sprintf("%08x", definition.CinematicRegistry), definition.CinematicName, 6)
		if err != nil {
			return nil, err
		}
		key, err := movie.sensorKey()
		if err != nil {
			return nil, err
		}
		startup.CinematicKey = &key
		startup.Cinematic = CinematicSensorState{Phase: CinematicIdle, Source: nullSensorReference(), Team: -1}
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = make(map[StorySensorKey]missionSensorState)
	}
	core.MissionAuthority[startup.lifetimeSensorKey()] = startup.Lifetime
	if startup.CinematicKey != nil {
		core.MissionAuthority[*startup.CinematicKey] = startup.Cinematic
	}
	return startup, nil
}

func (s *destinationStartup) lifetimeSensorKey() StorySensorKey {
	if s.definition != nil {
		return s.lifetimeKey
	}
	return StorySensorKey{0x4786c0e0, 16, 3}
}
func (s *destinationStartup) records(reset bool) (map[StorySensorKey]initialSensorRecord, error) {
	records := map[StorySensorKey]initialSensorRecord{}
	life, err := missionCommandRecord(s.Lifetime, reset)
	if err != nil {
		return nil, err
	}
	records[s.lifetimeSensorKey()] = life
	if s.CinematicKey != nil {
		record, err := missionCommandRecord(s.Cinematic, reset)
		if err != nil {
			return nil, err
		}
		records[*s.CinematicKey] = record
	}
	if s.Objective != nil {
		record, err := s.Objective.record(reset)
		if err != nil {
			return nil, err
		}
		records[s.ObjectiveKey] = record
	}
	return records, nil
}
func (core *selectedAccountCore) activateDestinationObjective() {
	startup := core.Startup
	startup.Lifetime.Phase = ActivityLifetimePlaying
	startup.Lifetime.PhaseIndex = 1
	startup.Complete = true
	if startup.definition != nil {
		startup.Lifetime.PhaseIndex = startup.definition.PlayablePhaseIndex
		startup.Lifetime.PhaseHash = startup.definition.PlayablePhaseHash
		if !startup.definition.NoObjective {
			startup.Objective = &PlayerObjectiveState{Phase: 1}
		}
		return
	}
	switch core.Catalog {
	case "moon":
		startup.Lifetime.PhaseHash = authoredPhaseHash("phase_1_accelerator")
	case "mars":
		startup.Lifetime.PhaseHash = authoredPhaseHash("phase_plains_intro")
	}
	objective := PlayerObjectiveState{Phase: 1}
	if core.Catalog == "venus" {
		points := emptyObjectiveWaypoints()
		// Authored paired808003e0/808005da arrays in80fec24e, entry36,
		// phase_goto_tides.southern_tides_objective._nav_point (map21).
		// This is HUD geometry, not a player landing position.
		points[0] = ObjectiveWaypoint{Kind: 3, Source: nullSensorReference(), MapBubble: 21, Position: [3]float32{374.9580993652344, -453.7006530761719, 4.040361404418945}, Target: SensorReference{0x6d4a34f4, 44, 36}}
		objective.Phase = 3
		objective.Waypoints = &points
	}
	startup.Objective = &objective
}

// advanceDestinationStartup consumes current owned state. It does not count
// requests, infer silence, or advance from auxiliary-world observations.
func (core *selectedAccountCore) advanceDestinationStartup(clock uint32) (bool, error) {
	startup := core.Startup
	if startup == nil || startup.Complete || !core.Published {
		return false, nil
	}
	if startup.PlayableRequested {
		if core.Load.GoalPhase == 0 && core.Load.Goal == startup.Playable && !core.Publication.loadPending() {
			core.activateDestinationObjective()
			return true, nil
		}
		return false, nil
	}
	playerKey := StorySensorKey{0x4786c0e0, 12, 5}
	if startup.definition != nil {
		playerKey = core.primaryPlayerSensorKey()
	}
	player, ok := core.Senses[playerKey]
	if !ok || player.PlayerState == nil {
		return false, nil
	}
	metadata := player.PlayerState.Core
	if metadata.ContentOrdinal != core.Definition.InitialInsertion>>3 || !metadata.Ready() {
		return false, nil
	}
	changed := false
	if startup.Lifetime.Phase == ActivityLifetimeInitial {
		startup.Lifetime.Phase = ActivityLifetimeReady
		changed = true
	}
	if metadata.Started() && startup.Lifetime.Phase == ActivityLifetimeReady && startup.InitialLoadComplete && !core.Publication.loadPending() {
		if startup.CinematicKey == nil {
			core.activateDestinationObjective()
		} else {
			if err := startCinematic(&startup.Cinematic, &clock); err != nil {
				return false, err
			}
			startup.Lifetime.Phase = ActivityLifetimeCinematic
		}
		changed = true
	}
	return changed, nil
}
func (core *selectedAccountCore) observeDestinationCinematic(event uint16, in CinematicIncident) (bool, error) {
	startup := core.Startup
	if startup == nil || startup.CinematicKey == nil || startup.Complete || startup.PlayableRequested {
		return false, nil
	}
	key := *startup.CinematicKey
	feedback, changed, accepted := applyCinematicIncident(&startup.Cinematic, cinematicFeedback{LastSerial: startup.LastIncident}, core.Join.Identity.CharacterKey, key, false, event, in)
	if !accepted {
		return false, nil
	}
	startup.LastIncident = feedback.LastSerial
	if !changed {
		return false, nil
	}
	// Client feedback records intent. The shared whole-write receipt commits
	// the movie and its dependent playable load together.
	if startup.observed == nil {
		startup.observed = make(map[StorySensorKey]observedCinematicState)
	}
	startup.nextObservation++
	observed := observedCinematicState{state: startup.Cinematic, revision: startup.nextObservation}
	if startup.Cinematic.Phase == CinematicStopping {
		observed.activationKnown, observed.activation = true, startup.Cinematic.Unknown00
	}
	startup.observed[key] = observed
	return true, nil
}

// lockDestinationAdmission prevents reselection between lease validation and
// applying a player/load/incident observation. The returned function releases
// both locks; callers must release before sending or investment publication.
func (s *Session) lockDestinationAdmission(req SelectedAccountRequest) (func(), error) {
	if s.closed.Load() {
		return nil, fmt.Errorf("destination connection is closed")
	}
	s.mu.Lock()
	owned := s.resourceServiceOwned
	join := s.resourceJoin
	s.mu.Unlock()
	var release func()
	if owned {
		main := s.associatedMain()
		if main == nil || join == nil {
			return nil, fmt.Errorf("destination lost its admitted owner")
		}
		main.resourcePublishMu.Lock()
		release = main.resourcePublishMu.Unlock
		if err := s.validateActivityServiceLease(*join); err != nil {
			release()
			return nil, err
		}
	}
	s.mu.Lock()
	if core := s.selectedCore; core != nil && binary.BigEndian.Uint64(req.ServiceToken[:]) != core.Join.ServiceToken {
		s.mu.Unlock()
		if release != nil {
			release()
		}
		return nil, fmt.Errorf("destination request does not match admitted service")
	}
	return func() {
		s.mu.Unlock()
		if release != nil {
			release()
		}
	}, nil
}
func (s *Session) destinationCoreIncident(req SelectedAccountRequest) (bool, error) {
	incident, err := DecodeStoryIncident(req.Body)
	if err != nil {
		return false, err
	}
	if len(incident.Events) != 1 {
		return false, nil
	}
	switch incident.Events[0] {
	case IncidentCinematicStarted, IncidentCinematicEnded, IncidentCinematicRetired:
	default:
		return false, nil
	}
	event, err := DecodeCinematicIncident(incident)
	if err != nil {
		return false, err
	}
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return false, err
	}
	defer unlock()
	core := s.selectedCore
	if core == nil || !core.Published {
		return false, fmt.Errorf("cinematic event before destination publication")
	}
	changed, err := core.observeDestinationCinematic(incident.Events[0], event)
	if err != nil || !changed {
		return false, err
	}
	return true, nil
}

// A destination movie and its playable load share one frozen publication.
// No request counters or contexts are consumed by observing its incident.
func (s *Session) prepareDestinationStatePublication(token [8]byte, loadChanged bool) (*cinematicStatePublication, error) {
	core := s.selectedCore
	startup := core.Startup
	publication, err := prepareCinematicStatePublication(core, *s.restorationWire(), token, startup.observed, []StorySensorKey{*startup.CinematicKey}, nil, nil)
	if err != nil {
		return nil, err
	}
	observed, pending := startup.observed[*startup.CinematicKey]
	movie, valid := observed.state.(CinematicSensorState)
	if loadChanged && pending && valid && movie.Phase == CinematicRetired && !startup.PlayableRequested {
		load := core.Load
		load.GoalPhase, load.Goal = 2, startup.Playable
		globals := core.Globals
		globals.InsertionPoint, globals.SpawnHash = startup.Playable.Index, startup.Playable.Hash
		body, err := globals.Marshal()
		if err != nil {
			return nil, err
		}
		membership := core.Membership
		membership.Load = load.Marshal()
		membership.Revision++
		publication.wire.global, publication.wire.revision = body, membership.Revision
		publication.rows = append(publication.rows,
			publication.wire.generatedResponse(token, SAGlobalActivityState, body),
			publication.wire.generatedResponse(token, SAReplicateMembership, membership.marshal()))
		publication.destinationLoad = &destinationPlayablePublication{before: core.Load, load: load, insertion: globals.InsertionPoint, spawn: globals.SpawnHash, priorInsertion: core.Globals.InsertionPoint, priorSpawn: core.Globals.SpawnHash, revision: membership.Revision}
		// Reserve the outgoing revision so a client acknowledgment arriving
		// before the writer callback can be retained by the ordinary C24 path.
		core.Membership.Revision = membership.Revision
	}
	return publication, nil
}

type destinationPlayablePublication struct {
	before, load              MembershipLoadState
	insertion, priorInsertion int32
	spawn, priorSpawn         uint32
	revision                  uint32
}

func (core *selectedAccountCore) acknowledgeDestinationObservations(revisions map[StorySensorKey]uint64, load *destinationPlayablePublication) {
	if core.Startup == nil {
		return
	}
	for key, revision := range revisions {
		if core.Startup.observed[key].revision == revision {
			delete(core.Startup.observed, key)
		}
	}
	if load != nil {
		// Commit only this publication's owned fields. C15 can have retained
		// a newer Current or roster while the transport write was in flight.
		if core.Load.Goal == load.before.Goal && core.Load.GoalPhase == load.before.GoalPhase {
			core.Load.GoalPhase, core.Load.Goal = load.load.GoalPhase, load.load.Goal
		}
		if core.Globals.InsertionPoint == load.priorInsertion && core.Globals.SpawnHash == load.priorSpawn {
			core.Globals.InsertionPoint, core.Globals.SpawnHash = load.insertion, load.spawn
		}
		core.Membership.Load = core.Load.Marshal()
		core.Membership.Revision = max(core.Membership.Revision, load.revision)
		core.Startup.PlayableRequested = true
	}
}
