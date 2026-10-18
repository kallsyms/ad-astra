package bap

import (
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	wintersTakenMission    uint32 = 0xcdf2d9b1
	wintersTakenDock       uint32 = 0xbe11abb8
	wintersTakenLair       uint32 = 0x303a4fc4
	wintersTakenAsh        uint32 = 0xbf405526
	wintersTakenArena      uint32 = 0xd2503051
	wintersTakenGhostToken uint32 = 0xaee9ac74
	wintersNixisCombatant  uint32 = 0xc4827a4a
)

func wintersRunTakenDefinition(node int16, level uint8) activityDefinition {
	spec := wintersRunTakenSpec()
	return activityDefinition{
		Kind: "winters-run-taken", Catalog: "winters-run-taken", WorldCatalog: "venus_world", Destination: "venus",
		RespawnRestriction: wintersRunRespawnRestrictionPolicy(true),
		MissionLevel:       level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Completes: true, Mission: spec.adapter(),
		Global: ActivityGlobalDefinition{ActivityIdentifier: "venus_portal_2_redux", BubbleCount: 29,
			DisabledBubbles: []int{14, 19}, InitialInsertion: 20 * 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x9086f7ae, WorldChecksum: 0xe24950ec, InitialVariables: missionObjectiveVariables()},
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"winters_lair": {Scene: checkpointScenePolicy{Index: 184, Registry: wintersTakenLair, EntryPhaseIndex: 0}, Phases: []string{"approach"}},
			"ash_coves":    {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"travel"}},
			"dock":         {Scene: checkpointScenePolicy{Index: 6 * 8, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"dock_clear", "terminal", "defense", "travel"}},
			"arena":        {Scene: checkpointScenePolicy{Index: 22 * 8, Registry: storyCommonRegistry, EntryPhaseIndex: 4}, Phases: []string{"arena_clear", "arena_taken", "arena_reinforcements", "summon", "nixis"}},
		}, 4*time.Second, wintersRunTakenLifetime),
	}
}

func wintersRunTakenSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "winters-run-taken", Definition: game.WintersRunTakenDefinition,
		ResultsPhaseIndex: 7, Initialize: wintersRunTakenInitialize, Effects: wintersRunTakenEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("winters-run-taken", instance, character, class, level)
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
		for effect := range wintersRunTakenEncounters {
			groups = append(groups, effect)
		}
		sort.Strings(groups)
		for _, effect := range groups {
			encounter := wintersRunTakenEncounters[effect]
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
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "ghost_terminal", Registry: wintersTakenDock,
				Name: "pf_door_terminal._object", Family: 4, InteractionToken: wintersTakenGhostToken})
		} else if route.id == "arena" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "summon", Registry: wintersTakenArena, Name: "pt_summon_boss", Family: 29},
				authoredStrikeBinding{ID: "nixis", Registry: wintersTakenArena, Name: "sq_boss_taken__ultra_captain", Family: 2, CombatantHash: wintersNixisCombatant})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func wintersRunTakenLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	phases := []string{"phase_thieves_den_goto_redux", "phase_dock_objective1_redux", "phase_dock_defend_redux", "phase_technogod_goto_redux", "phase_technogod_objective_redux", "phase_technogod_boss_redux", "phase_technogod_boss_redux"}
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

func wintersRunTakenInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, wintersTakenMission, wintersTakenDock, wintersTakenLair, wintersTakenAsh, wintersTakenArena},
		Lifetime:   wintersRunTakenLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 6 {
		commands = append(commands, wintersRunTakenDeviceInitial(wintersTakenMission, "phase_dock_defend_redux.o_fallen_door"), wintersRunTakenTerminal(false),
			primarySensorCommand(wintersTakenDock, "pf_door_terminal._object_filter", 33, interactionTokenFilter(wintersTakenGhostToken)))
	} else if scene.MapBubble == 22 {
		commands = append(commands, primarySensorCommand(wintersTakenArena, "soul_coffin_prefab.o_soul_coffin", 4, ObjectInitialState{}),
			wintersRunTakenBossBlight(false),
			primarySensorCommand(wintersTakenArena, "sq_boss__ultra_captain", 2, ActorSensorState{}),
			primarySensorCommand(wintersTakenArena, "sq_boss_taken__ultra_captain", 2, ActorSensorState{}),
			primarySensorCommand(wintersTakenArena, "ho_invincible", 24, HolderSensorState{Filter: nullSensorReference()}))
	}
	return annotations, commands, nil
}

func wintersRunTakenDoor(open bool) storySensorCommand {
	return objectDeviceMotion(wintersTakenMission, "phase_dock_defend_redux.o_fallen_door", open)
}

func wintersRunTakenBossBlight(enabled bool) storySensorCommand {
	return primarySensorCommand(wintersTakenArena, "pf_boss_blight.blight", 4, ObjectInitialState{Enabled: enabled})
}

func wintersRunTakenDeviceInitial(registry uint32, name string) storySensorCommand {
	return primarySensorCommand(registry, name, 4, ObjectInitialState{Enabled: true,
		Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}}})
}

func wintersRunTakenTerminal(enabled bool) storySensorCommand {
	state := ObjectInitialState{}
	if enabled {
		state = initialFilteredInteraction(StorySensorKey{wintersTakenDock, 33, 137})
	}
	return primarySensorCommand(wintersTakenDock, "pf_door_terminal._object", 4, state)
}

func wintersRunTakenEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	switch command.Type {
	case "objective.activate":
		return wintersRunTakenObjectiveState(command.Objective, state)
	case "encounter.activate":
		return wintersRunTakenPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Taken Winter's Run projection %s/%s", command.Type, command.Objective)
	}
}

func wintersRunTakenObjective(id string) ([]storySensorCommand, error) {
	return wintersRunTakenObjectiveState(id, nil)
}

func wintersRunTakenObjectiveState(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	type presentation struct {
		id, name string
		phase    int32
		waypoint ObjectiveWaypoint
	}
	point := func(index int16, bubble int32, kind int8, position [3]float32) ObjectiveWaypoint {
		return ObjectiveWaypoint{Kind: kind, Source: nullSensorReference(), MapBubble: bubble, Target: SensorReference{wintersTakenMission, 44, index}, Position: position}
	}
	// Native scoped activity points in config80fed20b. These are HUD targets,
	// not safe teleport positions. The terminal marker uses its authored point.
	objectives := []presentation{
		{"approach", "phase_thieves_den_goto_redux.pf_goto_thieves_den._player_objective", 0, point(47, 23, 1, [3]float32{-240.3, 483.7, 79.3})},
		{"dock_clear", "phase_dock_objective1_redux.pf_clear_dock._player_objective", 1, point(58, 6, 8, [3]float32{-287.0879, 728.9583, 74.02923})},
		{"terminal", "phase_dock_defend_redux.pf_open_door._player_objective", 2, point(46, 6, 1, [3]float32{-337.51794, 750.0773, 70.65521})},
		{"defense", "phase_dock_defend_redux.pf_defend_ghost._player_objective", 2, point(43, 6, 8, [3]float32{-337.16907, 749.9535, 72.52856})},
		{"travel", "phase_technogod_goto_redux.pf_goto_technogod._player_objective", 3, point(62, 1, 1, [3]float32{-594.8513, 1136.7981, 20.2})},
		{"arena_clear", "phase_technogod_objective_redux.pf_kill_fallen._player_objective", 4, point(75, 22, 8, [3]float32{-587.23694, 1078.2478, 11.350555})},
		{"arena_taken", "phase_technogod_objective_redux.pf_kill_taken._player_objective", 4, point(75, 22, 8, [3]float32{-587.23694, 1078.2478, 11.350555})},
		{"summon", "phase_technogod_boss_redux.pf_summon_taken_boss._player_objective", 5, point(50, 22, 1, [3]float32{-575.35, 1071.85, 5.1})},
		{"nixis", "phase_technogod_boss_redux.pf_kill_taken_boss._player_objective", 6, point(50, 22, 8, [3]float32{-575.35, 1071.85, 5.1})},
	}
	found := false
	var commands []storySensorCommand
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if objective.id == id {
			found = true
			state.Phase, state.Waypoints = 3, objectiveWaypoints(objective.waypoint)
			life := wintersRunTakenLifetime(objective.phase)
			if id == "approach" && snapshot["scene"] == "winters_lair" {
				life.MapBubble = 23
			}
			commands = append(commands, primarySensorCommand(storyCommonRegistry, "lifetime", 16, life))
		}
		commands = append(commands, primarySensorCommand(wintersTakenMission, objective.name, 32, state))
	}
	if !found {
		return nil, fmt.Errorf("unknown Taken Winter's Run objective %q", id)
	}
	tokens := []uint32{}
	if id == "terminal" {
		tokens = append(tokens, wintersTakenGhostToken)
	}
	commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens})
	return commands, nil
}
