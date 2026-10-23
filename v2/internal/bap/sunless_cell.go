package bap

import (
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	sunlessMission    uint32 = 0x458998cb
	sunlessFounts     uint32 = 0x62f33e56
	sunlessAsylum     uint32 = 0x36befb56
	sunlessCrypts     uint32 = 0xc6b5b997
	sunlessFountDoors uint32 = 0x92fe2532
	sunlessCryptDoors uint32 = 0x916a0d4f
	// C12 actor+04 carries resolved AI initializer+10, not its distinct +14 role.
	sunlessBossCombatant uint32 = 0xca071555
)

func sunlessCellDefinition() activityDefinition {
	return sunlessCellOrdinaryDefinition(288, 36)
}

func sunlessCellLevel40Definition() activityDefinition {
	return sunlessCellOrdinaryDefinition(290, 40)
}

func sunlessCellOrdinaryDefinition(node int16, level uint8) activityDefinition {
	return sunlessCellActivityDefinition(node, level, false)
}

func sunlessCellSwordQuestDefinition() activityDefinition {
	return sunlessCellActivityDefinition(289, 42, true)
}

func sunlessCellActivityDefinition(node int16, level uint8, swordQuest bool) activityDefinition {
	spec := sunlessCellVariantSpec(swordQuest)
	mission := spec.adapter()
	if !swordQuest {
		mission = sunlessCellRecoveryAdapter(mission)
	}
	return activityDefinition{
		Kind: "sunless-cell", Catalog: "sunless-cell", WorldCatalog: "dreadnaught_world", Destination: "dreadnaught",
		RespawnRestriction: sunlessCellRespawnRestrictionPolicy(),
		MissionLevel:       level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Completes: true, Mission: mission,
		Global: ActivityGlobalDefinition{ActivityIdentifier: "strike_pandora", BubbleCount: 20, DisabledBubbles: []int{7},
			InitialInsertion: 19 * 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xb8780178, WorldChecksum: 0x3608a83b, InitialVariables: missionObjectiveVariables()},
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"founts": {Scene: checkpointScenePolicy{Index: 0, Registry: sunlessFounts, EntryPhaseIndex: 0}, Phases: []string{"founts", "approach"}},
			"asylum": {Scene: checkpointScenePolicy{Index: 17 * 8, Registry: strikeCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"runes", "defense", "travel"}},
			"crypts": {Scene: checkpointScenePolicy{Index: 3 * 8, Registry: strikeCommonRegistry, EntryPhaseIndex: 5}, Phases: []string{"cell_intro", "darkblade"}},
		}, 4*time.Second, sunlessCellLifetime),
	}
}

func sunlessCellSpec() authoredStrikeSpec {
	return sunlessCellVariantSpec(false)
}

func sunlessCellVariantSpec(swordQuest bool) authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "sunless-cell", Definition: game.SunlessCellDefinition,
		ResultsPhaseIndex: 7, Initialize: sunlessCellInitialize, Effects: sunlessCellEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("sunless-cell", instance, character, class, level)
		},
	}
	if swordQuest {
		spec.Definition = game.SunlessCellSwordQuestDefinition
		spec.Initialize = sunlessCellInitializeBase
		spec.Effects = sunlessCellSwordQuestEffects
	}
	for _, route := range []struct {
		id    string
		index int32
	}{
		{"mausoleum", 152}, {"founts", 0}, {"asylum", 136}, {"crypts", 24},
	} {
		scene := authoredStrikeScene{ID: route.id, Index: route.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: strikeCommonRegistry, Name: "players[0]", Family: 12},
		}}
		var groups []string
		for effect := range sunlessCellEncounters {
			groups = append(groups, effect)
		}
		sort.Strings(groups)
		seen := map[string]bool{}
		for _, effect := range groups {
			encounter := sunlessCellEncounters[effect]
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if route.id == "asylum" {
			for index, id := range []string{"rune_right", "rune_left"} {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: id, Registry: sunlessMission,
					Name: fmt.Sprintf("pandora_tower_open_cell_phase.pf_multi_interact_tower._objects[%d]", index), Family: 4})
			}
		} else if route.id == "crypts" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "crypts-entry", Registry: sunlessMission, Name: "pandora_cell_goto_phase.pf_goto_cell._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "bridge", Registry: sunlessMission, Name: "pandora_cell_intro_phase.pt_bridge01", Family: 29},
				authoredStrikeBinding{ID: "descended", Registry: sunlessMission, Name: "pandora_cell_boss_phase.pt_descended_into_pit01", Family: 29},
				authoredStrikeBinding{ID: "darkblade", Registry: sunlessCrypts, Name: "sq_boss__boss", Family: 2,
					CombatantHash: sunlessBossCombatant, TrackActorAvailability: !swordQuest})
			if swordQuest {
				// C12 uses the resolved initializer+10 identity for these
				// ordinary squad members, as it does for fixed actors.
				for index, combatant := range []uint32{0x8f65f880, 0x10a02858, 0x66425c1f} {
					name := fmt.Sprintf("sq_blademaster%d", index)
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: name,
						Registry: sunlessCrypts, Name: name, Family: 1, QuestCombatantHash: combatant})
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func sunlessCellSwordQuestEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		if commands, found, err := sunlessCellWardenPopulation(command.Objective); found {
			return commands, err
		}
	}
	commands, err := sunlessCellEffects(command, state)
	if err != nil || command.Type != "encounter.activate" || command.Objective != "finished" {
		return commands, err
	}
	// Preserve the existing generation/demand only for already-killed eligible
	// Wardens awaiting their quota witness. Restarting or zeroing that demand
	// would prevent the native late sense from reaching the sealed script facts.
	sealed, _ := state["questReconciliation"].(map[string]any)
	eligible, _ := sealed["eligible"].(map[string]any)
	wardens, _ := state["wardens"].(map[string]any)
	for index := range sunlessCellWardenEncounters {
		name := fmt.Sprintf("sq_blademaster%d", index)
		warden, _ := wardens[name].(map[string]any)
		_, killedBeforeCompletion := eligible[name]
		if killedBeforeCompletion && warden["retired"] != true {
			continue
		}
		retire, _, err := sunlessCellWardenPopulation(fmt.Sprintf("warden_retire_%d", index))
		if err != nil {
			return nil, err
		}
		commands = append(commands, retire...)
	}
	return commands, nil
}

func sunlessCellLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	phases := []struct {
		name   string
		bubble int32
	}{
		{"pandora_block_goto_phase", 0}, {"pandora_tower_goto_phase", 17},
		{"pandora_tower_open_cell_phase", 17}, {"pandora_tower_defeat_taken_phase", 17},
		{"pandora_cell_goto_phase", 3}, {"pandora_cell_intro_phase", 3},
		{"pandora_cell_boss_phase", 3}, {"pandora_cell_post_boss_phase", 3},
	}
	if phase >= 0 && int(phase) < len(phases) {
		state.PhaseHash = authoredPhaseHash(phases[phase].name)
		state.MapBubble = phases[phase].bubble
	}
	return state
}

func sunlessCellRune(index int, enabled bool) storySensorCommand {
	filter := StorySensorKey{sunlessMission, 33, 31 + index}
	state := initialFilteredInteraction(filter)
	state.Enabled = enabled
	// Mode0 in80aad784 sets native Active only after the real interaction.
	// A reset recreates the attempt; the server always requests inactive.
	state.Arguments[0].Filter.Field2 = 1
	command := primarySensorCommand(sunlessMission,
		fmt.Sprintf("pandora_tower_open_cell_phase.pf_multi_interact_tower._objects[%d]", index), 4, state)
	command.Restart = true
	return command
}

func sunlessCellInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := sunlessCellInitializeBase(scene)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedMusicInitialCommands(scene, 0x822c64ec, "ms_pandora")
	return annotations, append(commands, music...), err
}

func sunlessCellInitializeBase(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{strikeCommonRegistry, sunlessMission, sunlessFounts, sunlessAsylum, sunlessCrypts, sunlessFountDoors, sunlessCryptDoors},
		Lifetime:   sunlessCellLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("sunless-cell", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	device := func(registry uint32, name string, open bool) {
		target := float32(0)
		if open {
			target = 1
		}
		commands = append(commands, primarySensorCommand(registry, name, 22, DeviceControllerState{Channels: [3]DeviceControllerChannel{
			{Target: target, Revision: 1}, {Target: 1, Revision: 1}, {},
		}}))
	}
	switch scene.MapBubble {
	case 0:
		device(sunlessFountDoors, "tower_door_device", false)
	case 17:
		for index := range 2 {
			commands = append(commands, sunlessCellRune(index, false),
				primarySensorCommand(sunlessMission, fmt.Sprintf("pandora_tower_open_cell_phase.pf_multi_interact_tower._object_filters[%d]", index), 33,
					ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}))
		}
		device(sunlessAsylum, "pandora_cell_door_device", false)
		device(sunlessAsylum, "pandora_tower_arena_door_device", true)
	case 3:
		// The Shrieker corridor permits one exit. Its enemies are optional;
		// opening the left branch does not require exhausting every cohort.
		device(sunlessCryptDoors, "cell_left_door_device", true)
		device(sunlessCryptDoors, "cell_right_door_device", false)
		commands = append(commands, primarySensorCommand(sunlessCrypts, "sq_boss__boss", 2, ActorSensorState{}),
			primarySensorCommand(sunlessCrypts, "ho_slippery", 24, HolderSensorState{Filter: nullSensorReference()}))
	}
	return annotations, commands, nil
}

func sunlessCellEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("sunless-cell", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "encounter.activate" {
		var musicMask uint32
		switch command.Objective {
		case "music/arrival":
			musicMask = 1 << 0
		case "music/combat":
			musicMask = 1 << 2
		case "music/defense-final":
			// The final earned cohort is a lower-confidence event inference;
			// this row's source playlist carries the matched late-defense cut.
			musicMask = 1 << 4
		case "music/boss":
			musicMask = 1 << 7
		case "music/victory":
			musicMask = 1 << 9
		case "music/stop":
			musicMask = 0
		default:
			return sunlessCellPopulation(command.Objective, state)
		}
		music, err := primaryMusicCommand(0x822c64ec, "ms_pandora", musicMask)
		if err != nil {
			return nil, err
		}
		return []storySensorCommand{music}, nil
	}
	switch command.Type {
	case "objective.activate":
		return sunlessCellObjectiveState(command.Objective, state)
	case "encounter.activate":
		return sunlessCellPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Sunless Cell projection %s/%s", command.Type, command.Objective)
	}
}

func sunlessCellObjective(id string) ([]storySensorCommand, error) {
	return sunlessCellObjectiveState(id, nil)
}

func sunlessCellObjectiveState(id string, mission map[string]any) ([]storySensorCommand, error) {
	type presentation struct {
		id, name string
		phase    int32
		point    int16
		bubble   int32
		position [3]float32
	}
	objectives := []presentation{
		{"approach", "pandora_block_goto_phase.pf_objective_block._player_objective", 0, 62, 0, [3]float32{270.10172, 183.41298, 10.62576}},
		{"asylum", "pandora_tower_goto_phase.pf_goto_tower._player_objective", 1, 41, 0, [3]float32{431.30835, 413.28107, 25.12706}},
		{"runes", "pandora_tower_open_cell_phase.pf_obj_open_door._player_objective", 2, 41, 17, [3]float32{431.30835, 413.28107, 25.12706}},
		{"defense", "pandora_tower_defeat_taken_phase.pf_obj_crypt_keepers._player_objective", 3, 41, 17, [3]float32{431.30835, 413.28107, 25.12706}},
		{"crypts", "pandora_cell_goto_phase.pf_goto_cell._player_objective", 4, 63, 17, [3]float32{282.33496, 1092.9111, -18.737938}},
		{"cell_intro", "pandora_cell_intro_phase.pf_generic_cell_intro._player_objective", 5, 69, 3, [3]float32{314.49283, 1075.8757, -15.31663}},
		{"darkblade", "pandora_cell_boss_phase.pf_generic_pandora_boss._player_objective", 6, 45, 3, [3]float32{281.95953, 1093.128, -38.259083}},
	}
	var commands []storySensorCommand
	found := false
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if id == objective.id {
			found = true
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1,
				Source: nullSensorReference(), Target: SensorReference{sunlessMission, 44, objective.point},
				MapBubble: objective.bubble, Position: objective.position})
			if id == "runes" {
				runes, _ := mission["runes"].(map[string]any)
				completed := int32(0)
				var markers []ObjectiveWaypoint
				for _, rune := range []struct {
					name     string
					point    int16
					position [3]float32
				}{
					{"rune_left", 149, [3]float32{335.812, 465.473, 22.828}},
					{"rune_right", 150, [3]float32{522.937, 465.786, 23.459}},
				} {
					if runes[rune.name] == true {
						completed++
						continue
					}
					markers = append(markers, ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
						Target: SensorReference{sunlessAsylum, 44, rune.point}, MapBubble: 17, Position: rune.position})
				}
				state.Completed, state.Required = resourcePointer(completed), resourcePointer(int32(2))
				state.Waypoints = objectiveWaypoints(markers...)
			}
			life := sunlessCellLifetime(objective.phase)
			if id == "asylum" && mission["scene"] == "founts" && mission["fountsComplete"] == true {
				// Retail keeps the skull through the earned Founts exit.
				life.MapBubble = 0
			} else if id == "crypts" && mission["scene"] == "asylum" && mission["asylumComplete"] == true {
				// Track the Darkblade remains restricted in the old Asylum
				// hallway, before the actual Hanging Crypts admission.
				life.MapBubble = 17
			}
			commands = append(commands, primarySensorCommand(strikeCommonRegistry, "lifetime", 16, life))
		}
		commands = append(commands, primarySensorCommand(sunlessMission, objective.name, 32, state))
	}
	if !found {
		return nil, fmt.Errorf("unknown Sunless Cell objective %q", id)
	}
	return commands, nil
}
