package bap

import (
	"context"
	"fmt"
	"maps"
	"reflect"
)

// A late participant shares the earned script but owns a fresh scene manager.
// Its projection is separate from a same-runtime transport replacement, which
// already transfers the previous manager's typed authority.
type legacyEarthRestoreScope struct {
	activity   *activityInstance
	session    *Session
	core       *selectedAccountCore
	generation uint64
	current    bubbleReference
	occurrence uint64
	epoch      byte
}

// Session.mu is held; this inspection never consumes an early Started report.
func (scope legacyEarthRestoreScope) validateStoryPublication(s *Session, core *selectedAccountCore) error {
	wire := s.restorationWire()
	if s != scope.session || s.closed.Load() || s.activity != scope.activity || core != scope.core || s.resourceJoinGeneration != scope.generation ||
		core.PhaseScenes.occurrence != scope.occurrence || wire.sensorEpoch != scope.epoch ||
		wire.current == nil || *wire.current != scope.current || !missionInteractionPlayerReady(core, wire) {
		return errStoryPublicationScope
	}
	return nil
}

func (a *activityInstance) restoreLegacyEarthScene(ctx context.Context, s *Session) error {
	if a.kind != "dark-within" || a.game == nil || a.sockets[0] != s {
		return nil
	}
	state := a.game.Snapshot().State
	phase, _ := state["phase"].(string)
	ghost, _ := state["ghost"].(map[string]any)
	if state["completed"] == true || state["interrupted"] == true ||
		(phase != "enter_hive" && phase != "combat") || ghost["2934"] != true || ghost["2805"] != true || ghost["sensed"] != true {
		return nil
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || core.Catalog != "dark-within" || core.Selection != a.selection || core.MissionPublishing ||
		wire.current == nil || wire.current.Index != 64 || !s.selectedCoreOwned ||
		!missionInteractionPlayerReady(core, wire) || core.missionSceneObservation == nil ||
		*core.missionSceneObservation != core.currentMissionSceneObservation(s, wire) {
		s.mu.Unlock()
		return nil
	}
	// Existing managers retain their current generations and later arguments.
	// This also makes sparse traffic silent once the missing projection commits.
	if legacyDarkWithinOpenObject(core, 0, 1) && legacyDarkWithinOpenObject(core, 46, 2) {
		s.mu.Unlock()
		return nil
	}
	scope := legacyEarthRestoreScope{activity: a, session: s, core: core, generation: s.resourceJoinGeneration,
		current: *wire.current, occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch}
	id := fmt.Sprintf("legacy-earth/restore/%s/%d/%d/%d", s.id, scope.generation, scope.epoch, scope.occurrence)
	s.mu.Unlock()
	commands, err := darkWithinEarnedRestoreCommands(phase)
	if err != nil {
		return err
	}
	for index := range commands {
		commands[index].PublicationGuard = scope
	}
	return a.projectStoryCommands(ctx, id, commands)
}

func legacyDarkWithinOpenObject(core *selectedAccountCore, index int, revision int32) bool {
	object, ok := core.MissionAuthority[StorySensorKey{0x41d61614, 4, index}].(ObjectInitialState)
	if !ok || !object.Enabled {
		return false
	}
	for _, argument := range object.Arguments {
		if fields := argument.Fields; fields != nil && fields.Channel2Revision >= revision && fields.Channel2Target == 1 {
			return true
		}
	}
	return false
}

// These are understood steady states from the ordinary authored effects, not
// a replay of their sequences, actor restarts or the console's intermediate
// 0.4 animation. Retain both ordered deploy-objective updates: one clears its
// waypoints while omitting Phase; the next explicitly sets Phase0.
func darkWithinEarnedRestoreCommands(phase string) ([]storySensorCommand, error) {
	if phase != "enter_hive" && phase != "combat" {
		return nil, fmt.Errorf("unsupported earned Dark Within restore phase %q", phase)
	}
	entry, err := storyEffectCommands("objective.activate/dark_enter_hive")
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, command := range entry {
		include := false
		switch command.Family {
		case 4:
			object, ok := command.State.(ObjectInitialState)
			if ok && command.Name == "obj_placement_m1_o1b._object" {
				for _, argument := range object.Arguments {
					include = include || argument.Fields != nil && argument.Fields.Channel2Revision == 2 && argument.Fields.Channel2Target == 1
				}
			}
			include = include || phase == "enter_hive" && command.Name == "o_door01"
		case 12:
			include = command.Name == "players[0]" && command.PlayerTokens != nil && len(*command.PlayerTokens) == 0
		case 32:
			include = command.Name == "cosmo_m1_phase00_dome_a.obj_m1_o1b._player_objective"
			if phase == "enter_hive" && command.Name == "cosmo_m1_phase00_dome_a.obj_m1_o1c._player_objective" {
				goal, ok := command.State.(PlayerObjectiveState)
				include = ok && goal.Phase == 3 && goal.Waypoints != nil
			}
		}
		if include {
			commands = append(commands, command)
		}
	}
	if phase == "enter_hive" {
		ready, err := storyEffectCommands("activity.player-ready/dark-within")
		if err != nil {
			return nil, err
		}
		for _, command := range ready {
			if command.Family == 16 {
				commands = append(commands, command)
			}
		}
		return commands, nil
	}
	combat, err := storyEffectCommands("objective.activate/dark_clear_hive")
	if err != nil {
		return nil, err
	}
	for _, command := range combat {
		include := false
		switch command.Family {
		case 4:
			include = command.Name == "o_door01"
		case 32:
			include = command.Name == "cosmo_m1_phase00_dome_a.obj_m1_o1c._player_objective" ||
				command.Name == "cosmo_m1_phase01_dome_a.obj_m1_o2._player_objective"
		case 16:
			include = command.Name == "lifetime"
		}
		if include {
			commands = append(commands, command)
		}
	}
	return commands, nil
}

// Only this adapter's guarded plans are retired. New constructors/epochs must
// never inherit an old write receipt or have their committed authority replaced
// by its baseline. Written stages remain the last published baseline.
func (a *activityInstance) retireLegacyEarthRestore(s *Session) {
	for id, plan := range a.storyPending {
		owner := plan.owners[1]
		if owner == nil || owner.target != s {
			continue
		}
		var scope *legacyEarthRestoreScope
		for _, guard := range owner.guards {
			if value, ok := guard.(legacyEarthRestoreScope); ok {
				copy := value
				scope = &copy
				break
			}
		}
		if scope == nil {
			continue
		}
		s.mu.Lock()
		valid := scope.validateStoryPublication(s, s.selectedCore) == nil
		s.mu.Unlock()
		if valid {
			continue
		}
		for _, batch := range plan.batches {
			batch.receipt.retired.Store(true)
			if batch.receipt.written.Load() {
				maps.Copy(owner.baseline, batch.after)
			}
		}
		if owner.recovery != nil {
			owner.recovery.receipt.retired.Store(true)
		}
		if owner.snapshot != nil {
			owner.snapshot.receipt.retired.Store(true)
		}
		s.mu.Lock()
		core, wire := s.selectedCore, s.restorationWire()
		if core == owner.core && s.resourceJoinGeneration == owner.generation {
			owner.advanceWrittenSnapshot()
			if wire.sensorEpoch == scope.epoch && core.PhaseScenes.published == scope.occurrence {
				for _, batch := range plan.batches {
					for key, prepared := range batch.after {
						if !reflect.DeepEqual(core.MissionAuthority[key], prepared) {
							continue
						}
						if prior := owner.baseline[key]; prior != nil {
							core.MissionAuthority[key] = prior
						} else {
							delete(core.MissionAuthority, key)
						}
					}
				}
			}
			core.MissionPublishing = false
			if core.StoryRecovery == owner.recovery {
				core.StoryRecovery = nil
			}
		}
		s.mu.Unlock()
		delete(a.storyPending, id)
	}
}
