package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The original Earth adapters keep their input and projection paths. Only
// scene observation and true-wipe reconstruction are added here; ordinary
// refresh/reconnect must not run a checkpoint reset or restart surviving NPCs.
func legacyEarthCheckpointAdapter(kind string) *activityAdapter {
	adapter := &activityAdapter{
		ReconcileScene: func(ctx context.Context, a *activityInstance, s *Session) error {
			if a == nil || a.game == nil || s == nil || s.closed.Load() {
				return nil
			}
			a.retireLegacyEarthRestore(s)
			s.mu.Lock()
			core, wire := s.selectedCore, s.restorationWire()
			admitted := s.selectedCoreOwned && core != nil && core.Catalog == kind && core.Published &&
				!core.PeerWithdrawn && !core.MissionPublishing && core.PendingMissionSceneLoad == nil &&
				!core.Publication.loadPending() && core.Load.GoalPhase == 0 && wire.active
			s.mu.Unlock()
			if !admitted {
				return nil
			}
			catalogScenes, err := loadPackageSceneCatalog(kind)
			if err != nil {
				return err
			}
			scenes := make(map[int32]resolvedStrikeScene)
			for _, source := range catalogScenes {
				index := source.MapBubble*8 + source.StateIndex
				id := fmt.Sprintf("route-%d-%d", source.MapBubble, source.StateIndex)
				switch {
				case kind == "restoration" && index == 104:
					id = "dock13"
				case kind == "dark-within" && index == 64:
					id = "lunar"
				case kind == "warmind" && index == 72:
					id = "terrestrial"
				}
				scenes[index] = resolvedStrikeScene{authoredStrikeScene: authoredStrikeScene{ID: id, Index: index}}
			}
			if err := a.reconcileAuthoredStrikeScene(ctx, s, scenes); err != nil {
				return err
			}
			return a.restoreLegacyEarthScene(ctx, s)
		},
		Resume: func(ctx context.Context, a *activityInstance, transportID string) error {
			if a == nil || a.game == nil {
				return nil
			}
			return a.resumeMissionScene(ctx, game.Event{ID: "legacy-earth/observation/" + transportID,
				Type: "legacy.observation.restarted"})
		},
	}
	if kind == "dark-within" {
		// The capture-qualified wizard warning is an earned one-shot owned by
		// lunar Current64. Ordinary legacy effects keep their existing path.
		scenes := []authoredStrikeScene{{ID: "lunar", Index: 64}}
		adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
			if handled, err := activity.preflightMissionPresentation(command, state, scenes); handled || err != nil {
				return err
			}
			commands, err := storyEffectCommands(command.Type + "/" + command.Objective)
			if err != nil {
				return err
			}
			return activity.projectMissionPresentationCommands(ctx, command, state, commands, scenes)
		}
	}
	return adapter
}

func (a *activityInstance) reconcileLegacyEarthCheckpoint(ctx context.Context, s *Session) error {
	if adapter := a.activityAdapter(); adapter != nil && adapter.ReconcileScene != nil {
		return adapter.ReconcileScene(ctx, a, s)
	}
	return nil
}

func legacyEarthCheckpointEntryCommands(kind string) ([]storySensorCommand, error) {
	var effects []string
	switch kind {
	case "restoration":
		effects = []string{"objective.activate/restoration_warp_drive", "encounter.activate/restoration_dock_entry"}
	case "dark-within":
		effects = []string{"objective.activate/dark_deploy_ghost"}
	case "warmind":
		effects = []string{"objective.activate/warmind_infiltrate_skywatch"}
	default:
		return nil, fmt.Errorf("unsupported legacy Earth checkpoint entry %q", kind)
	}
	var commands []storySensorCommand
	if kind == "dark-within" {
		// The original deploy objective assumes startup already published this
		// Playing lifetime. A true reset has retired that authority; restore
		// only the existing lifetime command, without replaying opening cues.
		ready, err := storyEffectCommands("activity.player-ready/dark-within")
		if err != nil {
			return nil, err
		}
		for _, command := range ready {
			if command.Family == 16 {
				commands = append(commands, command)
			}
		}
	}
	for _, effect := range effects {
		entry, err := storyEffectCommands(effect)
		if err != nil {
			return nil, err
		}
		for _, command := range entry {
			if command.Role == 1 {
				commands = append(commands, command)
			}
		}
	}
	return commands, nil
}

func legacyEarthCheckpointPolicy(kind string) *missionCheckpointPolicy {
	var selection DirectorSelection
	var scene string
	var index, phase int32
	var phases []string
	switch kind {
	case "restoration":
		selection, scene, index, phase = restorationActivity, "dock13", 104, 1
		phases = []string{"find_warp_drive", "dock_combat", "archon_combat"}
	case "dark-within":
		selection, scene, index, phase = darkWithinActivity, "lunar", 64, 0
		phases = []string{"reach_skywatch", "deploy_ghost", "enter_hive", "combat"}
	case "warmind":
		selection, scene, index, phase = warmindActivity, "terrestrial", 72, 2
		phases = []string{"infiltrate_skywatch", "defend_wave_1", "defend_wave_2", "defend_wave_3"}
	default:
		panic("unsupported legacy Earth checkpoint: " + kind)
	}
	spec := authoredStrikeSpec{Catalog: kind, InitializeCore: func(core *selectedAccountCore, source packageSceneDefinition) error {
		return initializeLegacyEarthCheckpointScene(core, kind, source)
	}}
	return spec.checkpointPolicy(selection, map[string]checkpointEncounter{
		scene: {Scene: checkpointScenePolicy{Index: index, Registry: storyCommonRegistry, EntryPhaseIndex: phase}, Phases: phases},
	}, 4*time.Second, func(phase int32) ActivityLifetimeState { return legacyEarthCheckpointLifetime(kind, phase) })
}

func legacyEarthCheckpointLifetime(kind string, phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	switch kind {
	case "restoration":
		life.PhaseHash, life.MapBubble = 0x02cb0ee3, 13
	case "dark-within":
		life.PhaseHash, life.MapBubble = 0x749b9dcf, 8
	case "warmind":
		life.PhaseHash, life.MapBubble = 0x45e28246, 9
	}
	return life
}

// Use the same named scene constructors as cold legacy admission. In
// particular, the three original Restoration support parents retain their
// implicit constructor lifetime: no invented received generation0 or initial
// Restart is introduced by checkpoint reconstruction.
func initializeLegacyEarthCheckpointScene(core *selectedAccountCore, kind string, source packageSceneDefinition) error {
	var annotations []namedSensorInitialState
	var err error
	switch kind {
	case "restoration":
		annotations, err = generatedRestorationDockInitialAnnotations(source)
	case "dark-within":
		annotations, err = darkWithinLunarAnnotations(source)
	case "warmind":
		annotations, err = generatedWarmindTerrestrialInitialAnnotations(source)
	default:
		return fmt.Errorf("unsupported legacy Earth checkpoint scene %q", kind)
	}
	if err != nil {
		return err
	}
	if err := core.initializeMissionScene(source, annotations, storySceneFilters(kind, source.MapBubble)); err != nil {
		return err
	}
	if adapter := core.activityAdapter(); adapter != nil && adapter.InitializeScene != nil {
		return adapter.InitializeScene(core, source)
	}
	return nil
}

// Legacy event IDs formerly used a phase and native sequence alone. A true
// checkpoint can reset that sequence while replaying the same phase. Include
// the owned script attempt so fresh input remains admissible without allowing
// a prior attempt's dedup identity to stand in for current evidence.
func legacyEarthEventScope(state map[string]any) string {
	return fmt.Sprintf("legacy-earth/%v/%v/", state["sceneEpoch"], state["observationEpoch"])
}

// These legacy encounters formerly decoded raw squad fields after the core
// had rejected a stale C06. Reuse the existing committed-record and received
// generation proof, rather than admitting a pre-reset clear into the new
// attempt. Restoration's three never-restarted initial supports use their
// separate, explicitly qualified constructor route in restoration_population.go.
func (a *activityInstance) legacyEarthCommittedSquads(session *Session, update StorySenseUpdate, sceneIndex int32) map[committedSquadSenseKey]StorySenseRecord {
	if session == nil || session.closed.Load() || a.sockets[0] != session || session.restorationSocket != 1 {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if !legacyEarthInputReady(core, wire, session.selectedCoreOwned, sceneIndex) {
		return nil
	}
	committed := core.committedStrikeSquadSenses(update, core.MissionAuthority)
	for key, record := range committed {
		demand, owned := core.MissionAuthority[record.Sensor].(SquadSensorState)
		observed, valid := record.SquadState()
		if !owned || !valid || demand.Generation == nil || observed.Generation == nil || *observed.Generation != *demand.Generation {
			delete(committed, key)
		}
	}
	return committed
}

func (a *activityInstance) legacyEarthCommittedObjects(session *Session, update StorySenseUpdate, sceneIndex int32) map[committedObjectSenseKey]time.Time {
	if session == nil || session.closed.Load() || a.sockets[0] != session || session.restorationSocket != 1 {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if !legacyEarthInputReady(core, wire, session.selectedCoreOwned, sceneIndex) {
		return nil
	}
	return core.committedStrikeObjectSenses(update)
}

// Session.mu is held. These exact legacy private controllers use already
// committed observations; public auxiliary interaction routes remain intact.
func legacyEarthInputReady(core *selectedAccountCore, wire *towerBubbleState, owned bool, sceneIndex int32) bool {
	if core == nil || !owned || wire == nil || core.Role != SelectedAccountPrimaryStream ||
		!core.Published || !core.ClientSceneInitialized || core.PeerWithdrawn || core.MissionPublishing ||
		core.PendingMissionSceneLoad != nil || core.Publication.loadPending() || core.Load.GoalPhase != 0 ||
		!wire.active || wire.current == nil || wire.current.Index != sceneIndex || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived || core.Story == nil || !core.Story.Started {
		return false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if player.Sequence == 0 || player.PlayerState == nil || player.PlayerState.Core.ContentOrdinal != sceneIndex>>3 ||
		!player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
		return false
	}
	return true
}
