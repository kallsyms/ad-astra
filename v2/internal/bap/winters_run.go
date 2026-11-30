package bap

import (
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	wintersMission    uint32 = 0x8f025a50
	wintersDock       uint32 = 0x95ea1a17
	wintersLair       uint32 = 0x53061783
	wintersAsh        uint32 = 0x27ae5a6d
	wintersArena      uint32 = 0xb51c3dae
	wintersMusic      uint32 = 0x989f44bc
	wintersGhostToken uint32 = 0xaee9ac74
	// Native C12 takes initializer80801333+10 through actor runtime+38.
	wintersAksorCombatant uint32 = 0xaaa2c1f3
)

func wintersRunDefinition() activityDefinition {
	return wintersRunActivityDefinition(307, 14)
}

func wintersRunActivityDefinition(node int16, level uint8) activityDefinition {
	spec := wintersRunSpec()
	return activityDefinition{
		Kind: "winters-run", Catalog: "winters-run", WorldCatalog: "venus_world", Destination: "venus",
		RespawnRestriction: wintersRunRespawnRestrictionPolicy(false),
		MissionLevel:       level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Completes: true, Adapter: spec.adapter(),
		Global: ActivityGlobalDefinition{ActivityIdentifier: "venus_portal_2", BubbleCount: 29,
			DisabledBubbles: []int{14, 19}, InitialInsertion: 20 * 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x3fdd058e, WorldChecksum: 0xe24950ec, InitialVariables: missionObjectiveVariables()},
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"winters_lair": {Scene: checkpointScenePolicy{Index: 184, Registry: wintersLair, EntryPhaseIndex: 0}, Phases: []string{"approach"}},
			"ash_coves":    {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"travel"}},
			"dock":         {Scene: checkpointScenePolicy{Index: 6 * 8, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"dock_clear", "terminal", "defense", "travel"}},
			"arena":        {Scene: checkpointScenePolicy{Index: 22 * 8, Registry: storyCommonRegistry, EntryPhaseIndex: 4}, Phases: []string{"arena_clear", "arena_reinforcements", "summon", "aksor"}},
		}, 4*time.Second, wintersRunLifetime),
	}
}

func wintersRunSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "winters-run", Definition: game.WintersRunDefinition,
		ResultsPhaseIndex: 7, Initialize: wintersRunInitialize, Effects: wintersRunEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("winters-run", instance, character, class, level)
		},
	}
	for _, route := range []struct {
		id    string
		index int32
	}{
		{"headlands", 160}, {"ember_caves", 72}, {"lair_approach", 24}, {"winters_lair", 184}, {"dock", 48}, {"ash_coves", 8}, {"arena", 176},
	} {
		scene := authoredStrikeScene{ID: route.id, Index: route.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		seen := map[string]bool{}
		var groups []string
		for effect := range wintersRunEncounters {
			groups = append(groups, effect)
		}
		sort.Strings(groups)
		for _, effect := range groups {
			encounter := wintersRunEncounters[effect]
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: route.id + ":" + group.Name,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if route.id == "dock" {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "ghost_terminal", Registry: wintersDock,
				Name: "pf_door_terminal._object", Family: 4, InteractionToken: wintersGhostToken})
		} else if route.id == "arena" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "summon", Registry: wintersArena, Name: "pt_summon_boss", Family: 29},
				authoredStrikeBinding{ID: "aksor", Registry: wintersArena, Name: "sq_boss__ultra_captain", Family: 2, CombatantHash: wintersAksorCombatant})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func wintersRunLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	phases := []string{"phase_thieves_den_goto", "phase_dock_objective01", "phase_dock_defend", "phase_technogod_goto", "phase_technogod_objective02", "phase_technogod_boss", "phase_technogod_boss"}
	if phase >= 0 && int(phase) < len(phases) {
		state.PhaseHash = authoredPhaseHash(phases[phase])
	}
	state.MapBubble = 3
	if phase == 1 || phase == 2 {
		state.MapBubble = 6
	} else if phase == 3 {
		state.MapBubble = 1
	} else if phase >= 4 {
		state.MapBubble = 22
	}
	return state
}

func wintersRunInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, wintersMission, wintersDock, wintersLair, wintersAsh, wintersArena},
		Lifetime:   wintersRunLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("winters-run", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedSequenceInitialCommands(scene, wintersMusic, "venus_portal2_intro_music", "venus_portal2_music_cue1", "venus_portal2_music_cue2")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	if scene.MapBubble == 6 {
		commands = append(commands, wintersRunDeviceInitial(wintersMission, "phase_dock_defend.o_fallen_door"), wintersRunTerminal(false),
			primarySensorCommand(wintersDock, "pf_door_terminal._object_filter", 33, interactionTokenFilter(wintersGhostToken)))
	} else if scene.MapBubble == 22 {
		commands = append(commands, wintersRunDeviceInitial(wintersArena, "soul_coffin_prefab.o_soul_coffin"),
			primarySensorCommand(wintersArena, "sq_boss__ultra_captain", 2, ActorSensorState{}),
			primarySensorCommand(wintersArena, "ho_invincible", 24, HolderSensorState{Filter: nullSensorReference()}))
	}
	return annotations, commands, nil
}

func wintersRunDoor(open bool) storySensorCommand {
	return objectDeviceMotion(wintersMission, "phase_dock_defend.o_fallen_door", open)
}

func wintersRunCoffin(open bool) storySensorCommand {
	return objectDeviceMotion(wintersArena, "soul_coffin_prefab.o_soul_coffin", open)
}

func wintersRunDeviceInitial(registry uint32, name string) storySensorCommand {
	return primarySensorCommand(registry, name, 4, ObjectInitialState{Enabled: true,
		Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}}})
}

func wintersRunTerminal(enabled bool) storySensorCommand {
	state := ObjectInitialState{}
	if enabled {
		state = initialFilteredInteraction(StorySensorKey{wintersDock, 33, 48})
	}
	return primarySensorCommand(wintersDock, "pf_door_terminal._object", 4, state)
}

func wintersRunEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("winters-run", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return wintersRunObjectiveState(command.Objective, state)
	case "encounter.activate":
		if command.Objective == "music_intro" {
			return []storySensorCommand{primarySequenceCommand(wintersMusic, "venus_portal2_intro_music", 0)}, nil
		}
		if command.Objective == "music_stop" {
			return wintersRunMusicStopCommands(), nil
		}
		if command.Objective == "music" {
			return wintersRunMusicCommands(state), nil
		}
		return wintersRunPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Winter's Run projection %s/%s", command.Type, command.Objective)
	}
}

func wintersRunMusicStopCommands() []storySensorCommand {
	return []storySensorCommand{
		stopSequenceCommand(wintersMusic, "venus_portal2_intro_music"),
		stopSequenceCommand(wintersMusic, "venus_portal2_music_cue1"),
		stopSequenceCommand(wintersMusic, "venus_portal2_music_cue2"),
	}
}

// Only the server-classified current scene/phase target describes a cancellable
// hold. Legacy interruptions have no target and retain their immediate stop.
func wintersRunPendingMusicCheckpoint(snapshot map[string]any) bool {
	target, ok := snapshot["checkpointTarget"].(map[string]any)
	if !ok {
		return false
	}
	scene, _ := snapshot["scene"].(string)
	phase, _ := snapshot["phase"].(string)
	epoch, ok := snapshot["sceneEpoch"].(float64)
	return ok && epoch > 0 && scene != "" && phase != "" &&
		target["scene"] == scene && target["phase"] == phase && target["epoch"] == epoch
}

func wintersRunMusicCommands(snapshot map[string]any) []storySensorCommand {
	const dock = "venus_portal2_music_cue1"
	const arena = "venus_portal2_music_cue2"
	stopIntro := stopSequenceCommand(wintersMusic, "venus_portal2_intro_music")
	stopDock := stopSequenceCommand(wintersMusic, dock)
	stopArena := stopSequenceCommand(wintersMusic, arena)
	if snapshot["completed"] == true || snapshot["interrupted"] == true && !wintersRunPendingMusicCheckpoint(snapshot) {
		return wintersRunMusicStopCommands()
	}
	if scene, _ := snapshot["scene"].(string); scene == "" {
		return nil // An absent observation does not establish departure.
	}
	// Cue1 bits 2/8 reach the same authored playlist. Cue2 bits 2/4 have
	// equivalent ordered clips and loops. Keep both source-backed choices
	// available to native eligibility; these sets are not numeric phases.
	if snapshot["scene"] == "dock" && snapshot["phase"] == "defense" {
		return []storySensorCommand{stopIntro, stopArena, primarySequenceCommand(wintersMusic, dock, 0, 2|8)}
	}
	if snapshot["scene"] == "arena" && (snapshot["phase"] == "summon" || snapshot["phase"] == "aksor") {
		return []storySensorCommand{stopIntro, stopDock, primarySequenceCommand(wintersMusic, arena, 0, 2|4)}
	}
	// Marker255 posts each descriptor's secondary event: authored ending
	// switch, native 20-second stop and State reset. Do not emulate that tail
	// with a server delay or replace it with a guessed ending mask. Stop the
	// old controller before starting another because they share music State.
	return []storySensorCommand{stopDock, stopArena}
}

func wintersRunObjective(id string) ([]storySensorCommand, error) {
	return wintersRunObjectiveState(id, nil)
}

func wintersRunObjectiveState(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	type presentation struct {
		id, name string
		phase    int32
		waypoint ObjectiveWaypoint
	}
	point := func(index int16, bubble int32, kind int8, position [3]float32) ObjectiveWaypoint {
		return ObjectiveWaypoint{Kind: kind, Source: nullSensorReference(), MapBubble: bubble, Target: SensorReference{wintersMission, 44, index}, Position: position}
	}
	// Native scoped activity points in config80fec5e2. These are HUD targets,
	// not safe teleport positions. The terminal marker uses its authored point.
	objectives := []presentation{
		{"approach", "phase_thieves_den_goto.pf_goto_thieves_den._player_objective", 0, point(51, 3, 1, [3]float32{-240.3, 483.7, 79.3})},
		{"dock_clear", "phase_dock_objective01.pf_clear_dock._player_objective", 1, point(60, 6, 8, [3]float32{-287.0879, 728.9583, 74.02923})},
		{"terminal", "phase_dock_defend.pf_open_door._player_objective", 2, point(50, 6, 1, [3]float32{-337.51794, 750.0773, 70.65521})},
		{"defense", "phase_dock_defend.pf_defend_ghost._player_objective", 2, point(43, 6, 8, [3]float32{-337.16907, 749.9535, 72.52856})},
		{"travel", "phase_technogod_goto.pf_goto_technogod._player_objective", 3, point(32, 1, 1, [3]float32{-594.8513, 1136.7981, 20.2})},
		{"arena_clear", "phase_technogod_objective02.pf_kill_fallen._player_objective", 4, point(39, 22, 8, [3]float32{-587.23694, 1078.2478, 11.350555})},
		{"summon", "phase_technogod_boss.pf_summon_boss._player_objective", 5, point(46, 22, 1, [3]float32{-575.35, 1071.85, 5.1})},
		{"aksor", "phase_technogod_boss.pf_kill_archon._player_objective", 6, point(46, 22, 8, [3]float32{-575.35, 1071.85, 5.1})},
	}
	found := false
	var commands []storySensorCommand
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if objective.id == id {
			found = true
			state.Phase, state.Waypoints = 3, objectiveWaypoints(objective.waypoint)
			life := wintersRunLifetime(objective.phase)
			if id == "approach" && snapshot["scene"] == "winters_lair" {
				life.MapBubble = 23
			}
			commands = append(commands, primarySensorCommand(storyCommonRegistry, "lifetime", 16, life))
		}
		commands = append(commands, primarySensorCommand(wintersMission, objective.name, 32, state))
	}
	if !found {
		return nil, fmt.Errorf("unknown Winter's Run objective %q", id)
	}
	tokens := []uint32{}
	if id == "terminal" {
		tokens = append(tokens, wintersGhostToken)
	}
	commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens})
	return commands, nil
}
