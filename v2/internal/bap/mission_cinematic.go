package bap

import (
	"context"
	"fmt"
	"maps"
	"reflect"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// missionCinematicDefinition grants one named script command an authored movie
// and scene load. Scene/Return spawn hashes may be reconstructed defaults; the
// mission's source evidence must identify that limit separately. Metadata never
// grants native readiness or completion.
type missionCinematicDefinition struct {
	Name              string
	Registry          uint32
	SensorName        string
	Scene             WorldLoadReference
	Return            *WorldLoadReference
	RetiredEvent      string
	PhaseIndex        int32
	PhaseHash         uint32
	Result            missionCinematicResultBoundary
	LifetimeUnknown02 *bool
	// Admission is an explicit source-qualified common layout for activities
	// such as the raid. Nil retains the established campaign common layout.
	Admission *ActivityAdmissionLayout
}

type missionCinematicResultBoundary uint8

const (
	missionCinematicNoResult missionCinematicResultBoundary = iota
	missionCinematicResultBeforePlayback
	missionCinematicResultAfterRetirement
)

// The activity mutex owns policy/observations. Session.mu owns the actual
// native admission and whole-write load receipt. A movie never grants a scene's
// Ready/Started from its predecessor, even when both share a content ordinal.
type missionCinematicState struct {
	definition missionCinematicDefinition
	commandID  string
	key        StorySensorKey
	core       *selectedAccountCore
	owner      uint64
	loadSent   bool
	playing    bool
	movie      CinematicSensorState
	feedback   cinematicFeedback
	// Native feedback may precede the activation's whole-write receipt.
	// Keep that exact prepared authority separate from the desired feedback.
	activation *CinematicSensorState
	delivered  *uint32
	returned   bool
	completed  bool
}

func resolveMissionCinematic(core *selectedAccountCore, name string) (missionCinematicDefinition, StorySensorKey, error) {
	adapter := core.activityAdapter()
	if adapter == nil {
		return missionCinematicDefinition{}, StorySensorKey{}, fmt.Errorf("mission has no cinematic adapter")
	}
	var found *missionCinematicDefinition
	for _, definition := range adapter.Cinematics {
		if definition.Name == name {
			if found != nil {
				return missionCinematicDefinition{}, StorySensorKey{}, fmt.Errorf("duplicate cinematic name %q", name)
			}
			copy := definition
			found = &copy
		}
	}
	if found == nil || found.Registry == 0 || found.SensorName == "" || found.RetiredEvent == "" ||
		found.PhaseIndex < 0 || found.PhaseHash == 0 || found.PhaseHash == EmptyDefinitionHash ||
		found.Scene.Unknown00 != 1 || found.Scene.Index < 0 || found.Result > missionCinematicResultAfterRetirement {
		return missionCinematicDefinition{}, StorySensorKey{}, fmt.Errorf("invalid mission cinematic %q", name)
	}
	scene, err := destinationPackageScene(core.Catalog, found.Scene.Index)
	if err != nil {
		return missionCinematicDefinition{}, StorySensorKey{}, err
	}
	layout, err := destinationAdmissionLayout(scene)
	validLayout := err == nil && layout.Registry == storyCommonRegistry && layout.Lifetime == 3 && layout.FirstPlayer == 5
	if found.Admission != nil {
		validLayout = err == nil && reflect.DeepEqual(layout, *found.Admission)
	}
	if !validLayout {
		return missionCinematicDefinition{}, StorySensorKey{}, fmt.Errorf("cinematic requires the gameplay common layout")
	}
	definition, err := scene.sensorNamed(fmt.Sprintf("%08x", found.Registry), found.SensorName, 6)
	if err != nil {
		return missionCinematicDefinition{}, StorySensorKey{}, err
	}
	key, err := definition.sensorKey()
	if err != nil {
		return missionCinematicDefinition{}, StorySensorKey{}, err
	}
	if found.Return != nil {
		value := *found.Return
		if value.Unknown00 != 1 || value.Index < 0 || value.Index == found.Scene.Index {
			return missionCinematicDefinition{}, StorySensorKey{}, fmt.Errorf("invalid cinematic return scene")
		}
		returnScene, err := destinationPackageScene(core.Catalog, value.Index)
		if err != nil {
			return missionCinematicDefinition{}, StorySensorKey{}, err
		}
		returnLayout, err := destinationAdmissionLayout(returnScene)
		if err != nil || !reflect.DeepEqual(layout, returnLayout) {
			return missionCinematicDefinition{}, StorySensorKey{}, fmt.Errorf("cinematic changes its return admission layout")
		}
		found.Return = &value
	}
	return *found, key, nil
}

// Caller holds Session.mu. These are declared movie/return targets, rather than
// arbitrary scene changes or package insertion defaults.
func (core *selectedAccountCore) missionCinematicLoadTarget(index int32) bool {
	if core.Story == nil || !core.Story.Started {
		return false
	}
	committed := core.Load.GoalPhase == 2 && core.Load.Goal.Index == index
	pending := core.PendingMissionSceneLoad != nil && core.PendingMissionSceneLoad.Index == index
	if !committed && !pending {
		return false
	}
	if adapter := core.activityAdapter(); adapter != nil {
		for _, definition := range adapter.Cinematics {
			if definition.Scene.Index == index || definition.Return != nil && definition.Return.Index == index {
				return true
			}
		}
	}
	return false
}

func (a *activityInstance) projectMissionCinematic(ctx context.Context, command game.Command) error {
	s := a.sockets[0]
	if s == nil {
		return errStoryStreamPending
	}
	s.mu.Lock()
	core := s.selectedCore
	valid := !a.retired && !s.closed.Load() && core != nil && core.Role == SelectedAccountPrimaryStream &&
		!core.PeerWithdrawn && core.Published && core.Story != nil && core.Story.Started
	if !valid {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	definition, key, err := resolveMissionCinematic(core, command.Objective)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	if a.cinematic == nil || a.cinematic.completed && a.cinematic.commandID != command.ID {
		var serialFloor *uint32
		if previous := a.cinematic; previous != nil && previous.core == core && previous.key == key &&
			previous.owner == core.Join.Identity.CharacterKey {
			// The same admitted event producer does not regain consumed serials
			// merely because policy starts another command on this sensor.
			serialFloor = previous.feedback.LastSerial
		}
		a.cinematic = &missionCinematicState{definition: definition, commandID: command.ID, key: key, core: core,
			owner: core.Join.Identity.CharacterKey, movie: CinematicSensorState{Revision: cinematicInitialRevision, Source: nullSensorReference(), Team: -1},
			feedback: cinematicFeedback{LastSerial: serialFloor}}
	}
	state := a.cinematic
	if state.commandID != command.ID || !reflect.DeepEqual(state.definition, definition) {
		s.mu.Unlock()
		return fmt.Errorf("another mission cinematic is active")
	}
	s.mu.Unlock()
	if state.completed || state.playing {
		return nil
	}
	activationID := "cinematic-playing/" + command.ID
	if state.feedback.Observed {
		// A partial activation can already have produced owned feedback.
		// Retry its original frozen command without constructing another
		// start from the newer stopping/retired state.
		if plan := a.storyPending[activationID]; plan != nil {
			if err := a.deliverStoryPlan(ctx, activationID, plan); err != nil {
				return err
			}
		}
		if a.storyApplied[activationID] {
			state.playing = true
			return nil
		}
		return errStoryStreamPending
	}
	if !state.loadSent {
		if err := a.projectMissionSceneLoad(ctx, "cinematic-load/"+command.ID, definition.Scene); err != nil {
			return err
		}
		state.loadSent = true
	}
	if !a.missionCinematicSceneReady(s, state, definition.Scene) {
		return errStoryStreamPending
	}
	if definition.Result == missionCinematicResultBeforePlayback {
		if err := a.publishMissionCinematicResult(ctx, s, state); err != nil {
			return err
		}
	}
	movie := state.movie
	if err := startCinematic(&movie, state.feedback.Lifecycle, nil); err != nil {
		return err
	}
	life := initialActivityLifetimeState(ActivityLifetimeCinematic)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = definition.PhaseIndex, definition.PhaseHash, definition.Scene.Index>>3
	if definition.LifetimeUnknown02 != nil {
		life.Unknown02 = *definition.LifetimeUnknown02
	}
	commonRegistry := storyCommonRegistry
	if definition.Admission != nil {
		commonRegistry = definition.Admission.Registry
	}
	publicationErr := a.projectStoryCommands(ctx, activationID, []storySensorCommand{
		{Role: 1, Registry: commonRegistry, Name: "lifetime", Family: 16, State: life},
		{Role: 1, Registry: definition.Registry, Name: definition.SensorName, Family: 6, State: movie, Cinematic: cinematicStart},
	})
	s.mu.Lock()
	if state.activation == nil && s.selectedCore == state.core &&
		(a.storyPending[activationID] != nil || a.storyApplied[activationID]) {
		if prepared, ok := coreMissionCinematic(state.core, state.key); ok && prepared.Unknown08 {
			state.activation = resourcePointer(prepared)
		}
	}
	if publicationErr == nil && state.feedback.Lifecycle == cinematicIdle {
		state.movie, _ = s.selectedCore.MissionAuthority[state.key].(CinematicSensorState)
		state.feedback.Lifecycle = cinematicPlaying
	}
	s.mu.Unlock()
	if publicationErr != nil {
		return publicationErr
	}
	state.playing = true
	return nil
}

func (a *activityInstance) missionCinematicSceneReady(s *Session, state *missionCinematicState, target WorldLoadReference) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || core != state.core || core.Join.Identity.CharacterKey != state.owner ||
		core.PeerWithdrawn || !core.Published || !core.ClientSceneInitialized || core.Role != SelectedAccountPrimaryStream ||
		wire.current == nil || wire.current.Index != target.Index ||
		wire.pendingScene != nil || wire.handoff && !wire.purgeReceived || core.Load.Goal != target || core.Load.GoalPhase != 0 || core.Publication.loadPending() {
		return false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	return player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == target.Index>>3 &&
		player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
}

func (a *activityInstance) observeMissionCinematic(ctx context.Context, s *Session, request SelectedAccountRequest) error {
	state := a.cinematic
	if state == nil || state.completed || request.Kind != SAIncident || s != a.sockets[0] {
		return nil
	}
	// A native incident can arrive after a delivered prefix but before its
	// whole-write receipt. Retain that observation without claiming delivery;
	// feedback publication still waits for the frozen activation below.
	if state.feedback.Lifecycle == cinematicIdle {
		activation := "cinematic-playing/" + state.commandID
		if a.storyApplied[activation] || a.storyPending[activation] != nil {
			s.mu.Lock()
			if s.selectedCore == state.core {
				if movie, ok := state.core.MissionAuthority[state.key].(CinematicSensorState); ok && movie.Unknown08 {
					state.movie = movie
					state.activation = resourcePointer(movie)
					state.feedback.Lifecycle = cinematicPlaying
				}
			}
			s.mu.Unlock()
		}
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		return err
	}
	if len(incident.Events) != 1 {
		return nil
	}
	switch incident.Events[0] {
	case IncidentCinematicStarted, IncidentCinematicEnded, IncidentCinematicRetired:
	default:
		return nil
	}
	input, err := DecodeCinematicIncident(incident)
	if err != nil {
		return err
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	valid := core == state.core && !s.closed.Load() && !core.PeerWithdrawn && core.Published && core.ClientSceneInitialized &&
		wire.current != nil && wire.current.Index == state.definition.Scene.Index
	s.mu.Unlock()
	if !valid {
		return nil
	}
	feedback, _, accepted := applyCinematicIncident(&state.movie, state.feedback, state.owner, state.key, false, incident.Events[0], input)
	if accepted {
		state.feedback = feedback
	}
	return a.advanceMissionCinematic(ctx, s)
}

// This runs outside game.Drain: dispatching a retirement event from a writer's
// callback or a command projector would recursively take the runtime mutex.
func (a *activityInstance) advanceMissionCinematic(ctx context.Context, s *Session) error {
	state := a.cinematic
	if state == nil || state.completed || s != a.sockets[0] {
		return nil
	}
	s.mu.Lock()
	core := s.selectedCore
	if core != state.core {
		// A normal authenticated replacement must finish its retained scene
		// admission and recover this exact typed movie before it owns feedback.
		// A fresh core, another character or a constructor default is insufficient.
		movie, retained := coreMissionCinematic(core, state.key)
		expected := state.movie
		if state.delivered == nil && state.activation != nil &&
			a.storyApplied["cinematic-playing/"+state.commandID] {
			// Recovery first completes the original activation's whole write.
			// Owned feedback waiting behind it is published only after fresh
			// admission transfers this exact activation to the replacement.
			expected = *state.activation
		}
		valid := core != nil && !s.closed.Load() && !core.PeerWithdrawn && core.Published && core.ClientSceneInitialized &&
			core.Role == SelectedAccountPrimaryStream && core.Selection == state.core.Selection && core.Catalog == state.core.Catalog &&
			core.Join.Identity.CharacterKey == state.owner && core.Story != nil && core.Story.PlayerReadmission && core.Story.Started &&
			retained && reflect.DeepEqual(movie, expected)
		if !valid {
			s.mu.Unlock()
			return errStoryStreamPending
		}
		state.core = core
	}
	s.mu.Unlock()
	if !state.playing {
		if !a.storyApplied["cinematic-playing/"+state.commandID] {
			return nil
		}
		if !state.feedback.Observed && state.activation != nil {
			state.movie = *state.activation
			state.feedback.Lifecycle = cinematicPlaying
		}
		state.playing = true
	}
	if state.feedback.Observed && state.feedback.LastSerial != nil && (state.delivered == nil || *state.delivered != *state.feedback.LastSerial) {
		serial := *state.feedback.LastSerial
		if err := a.projectStoryCommands(ctx, fmt.Sprintf("cinematic-feedback/%s/%d", state.commandID, serial), []storySensorCommand{
			{Role: 1, Registry: state.definition.Registry, Name: state.definition.SensorName, Family: 6, State: state.movie, Cinematic: state.feedback.Intent},
		}); err != nil {
			return err
		}
		state.delivered = resourcePointer(serial)
	}
	if state.feedback.Lifecycle != cinematicRetired || state.delivered == nil {
		return nil
	}
	if state.definition.Result == missionCinematicResultAfterRetirement {
		if err := a.publishMissionCinematicResult(ctx, s, state); err != nil {
			return err
		}
	}
	if state.definition.Return != nil {
		if !state.returned {
			if err := a.projectMissionSceneLoad(ctx, "cinematic-return/"+state.commandID, *state.definition.Return); err != nil {
				return err
			}
			state.returned = true
		}
		if !a.missionCinematicSceneReady(s, state, *state.definition.Return) {
			return errStoryStreamPending
		}
	}
	if err := a.game.Dispatch(ctx, game.Event{ID: "cinematic-retired/" + state.commandID, Type: state.definition.RetiredEvent,
		Data: map[string]any{"id": state.definition.Name, "serial": *state.delivered}}); err != nil {
		return err
	}
	state.completed = true
	return nil
}

func coreMissionCinematic(core *selectedAccountCore, key StorySensorKey) (CinematicSensorState, bool) {
	if core == nil {
		return CinematicSensorState{}, false
	}
	movie, ok := core.MissionAuthority[key].(CinematicSensorState)
	return movie, ok
}

type missionSceneLoadPublication struct {
	target             WorldLoadReference
	sourceCurrent      int32
	before             MembershipLoadState
	priorIndex         int32
	priorReferenceHash uint32
	revision           uint32
}

// Caller holds Session.mu. Only its complete frozen burst commits the target;
// C15 may independently retain a newer Current while the writer is in flight.
func (s *Session) prepareMissionSceneLoad(target WorldLoadReference) ([]SelectedAccountResponse, *missionSceneLoadPublication, error) {
	core := s.selectedCore
	publication := &missionSceneLoadPublication{target: target, sourceCurrent: -1, before: core.Load,
		priorIndex: core.Globals.ReferenceIndex, priorReferenceHash: core.Globals.ReferenceHash}
	globals := core.Globals
	globals.ReferenceIndex, globals.ReferenceHash = target.Index, target.Hash
	body, err := globals.Marshal()
	if err != nil {
		return nil, nil, err
	}
	load := core.Load
	load.GoalPhase, load.Goal = 2, target
	membership := core.Membership
	membership.Load = load.Marshal()
	membership.Revision++
	publication.revision = membership.Revision
	wire := s.restorationWire()
	if wire.current != nil {
		publication.sourceCurrent = wire.current.Index
	}
	rows := []SelectedAccountResponse{wire.generatedResponse(s.serviceToken, SAGlobalActivityState, body),
		wire.generatedResponse(s.serviceToken, SAReplicateMembership, membership.marshal())}
	// A client can construct this scene after seeing a prefix of the burst.
	// Remember only its requested identity; this grants neither load completion
	// nor Ready/Started and survives a failed whole-write for the frozen retry.
	core.PendingMissionSceneLoad = resourcePointer(target)
	core.Membership.Revision = membership.Revision
	return rows, publication, nil
}

func (core *selectedAccountCore) commitMissionSceneLoad(load *missionSceneLoadPublication) {
	if core.PendingMissionSceneLoad != nil && *core.PendingMissionSceneLoad == load.target {
		core.PendingMissionSceneLoad = nil
	}
	if core.Load.Goal == load.before.Goal && core.Load.GoalPhase == load.before.GoalPhase {
		core.Load.GoalPhase, core.Load.Goal = 2, load.target
	}
	if core.Globals.ReferenceIndex == load.priorIndex && core.Globals.ReferenceHash == load.priorReferenceHash {
		core.Globals.ReferenceIndex, core.Globals.ReferenceHash = load.target.Index, load.target.Hash
	}
	core.Membership.Load = core.Load.Marshal()
	core.Membership.Revision = max(core.Membership.Revision, load.revision)
}

func (a *activityInstance) projectMissionSceneLoad(ctx context.Context, id string, target WorldLoadReference, guards ...storyPublicationGuard) error {
	if a.storyApplied[id] {
		return nil
	}
	if plan := a.storyPending[id]; plan != nil {
		return a.deliverStoryPlan(ctx, id, plan)
	}
	if len(a.storyPending) != 0 {
		return errStoryStreamPending
	}
	s := a.sockets[0]
	if s == nil {
		return errStoryStreamPending
	}
	unlockGroups := lockStoryPublicationGroups(guards)
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.PeerWithdrawn || !core.Published || core.MissionPublishing || s.closed.Load() {
		s.mu.Unlock()
		unlockGroups()
		return errStoryStreamPending
	}
	for _, guard := range guards {
		if err := validateStoryPublicationGuardWithGroupLocked(guard, s, core); err != nil {
			s.mu.Unlock()
			unlockGroups()
			return err
		}
	}
	rows, load, err := s.prepareMissionSceneLoad(target)
	if err != nil {
		s.mu.Unlock()
		unlockGroups()
		return err
	}
	receipt := &missionPublicationReceipt{core: core, generation: s.resourceJoinGeneration, sceneLoad: load,
		guards: append([]storyPublicationGuard(nil), guards...)}
	for i := range rows {
		rows[i].missionPublication = receipt
	}
	core.MissionPublishing = true
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration,
		baseline: map[StorySensorKey]missionSensorState{}, initial: maps.Clone(core.SensorAuthority)}
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}, batches: []*storyDeliveryBatch{
		{role: 1, rows: clonePublicationRows(rows), receipt: receipt, after: map[StorySensorKey]missionSensorState{}},
	}}
	s.mu.Unlock()
	unlockGroups()
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	return a.deliverStoryPlan(ctx, id, plan)
}
