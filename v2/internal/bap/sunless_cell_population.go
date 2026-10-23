package bap

import "fmt"

// Native policy rows/selectors and candidate categories are preserved here.
// Desired counts and normal-mode wave grouping are reconstructed mission policy.
var sunlessCellEncounters = map[string]missionEncounter{
	"founts": {0, sunlessFounts, "obj_pandora_block", []missionEncounterGroup{
		{"sq_initial_lower", 1, 0, []int16{4}},
		{"sq_initial_thrall01", 4, 2, []int16{4}}, {"sq_initial_thrall02", 5, 3, []int16{4}},
		{"sq_main_trooper", 10, 7, []int16{4}},
		// The normal Wizard controllers and left/right/anchor policy rows are
		// authored. One member per candidate category is explicit reconstruction
		// policy; the candidate list does not recover the retail population.
		{"sq_wizard1", 11, 9, []int16{1, 1}},
		{"sq_wizard2", 14, 10, []int16{1}},
		{"sq_anchor_wizard", 16, 12, []int16{1}},
	}},
	"asylum_initial": {17, sunlessAsylum, "obj_pandora_tower", []missionEncounterGroup{
		{"sq_initial_fodder", 8, 8, []int16{5}}, {"sq_sentinel1", 12, 11, []int16{1}},
		{"sq_sentinel2", 13, 12, []int16{1, 3}},
		{"sq_balcony1", 10, 9, []int16{2}}, {"sq_balcony2", 11, 10, []int16{2}},
	}},
	// The September 2015 walkthrough places Hive Wizards at both batteries
	// before the Rune interactions. One guard per side is finite reconstruction,
	// not the number of candidate alternatives or an interaction prerequisite.
	"asylum_guards": {17, sunlessAsylum, "obj_pandora_tower", []missionEncounterGroup{
		{"sq_left_wizard", 3, 3, []int16{1, 0}},
		{"sq_right_wizard", 5, 5, []int16{1, 0}},
	}},
	"rune_left": {17, sunlessAsylum, "obj_pandora_tower", []missionEncounterGroup{
		{"sq_left_shrieker", 4, 2, []int16{1}}, {"sq_thrall1", 1, 0, []int16{4}},
	}},
	"rune_right": {17, sunlessAsylum, "obj_pandora_tower", []missionEncounterGroup{
		{"sq_right_shrieker", 6, 4, []int16{1}}, {"sq_thrall2", 2, 1, []int16{4}},
	}},
	"wave_1": {17, sunlessAsylum, "obj_pandora_taken", []missionEncounterGroup{
		{"sq_terrace_left", 7, 5, []int16{4}}, {"sq_terrace_right", 8, 6, []int16{4}},
	}},
	"wave_2": {17, sunlessAsylum, "obj_pandora_taken", []missionEncounterGroup{
		{"sq_suppress_left", 14, 11, []int16{1, 3}}, {"sq_suppress_right", 15, 12, []int16{1, 3}},
	}},
	"wave_3": {17, sunlessAsylum, "obj_pandora_taken", []missionEncounterGroup{
		{"sq_stormers_weak", 16, 13, []int16{5}}, {"sq_stormers_strong", 16, 13, []int16{2}},
	}},
	"wave_4": {17, sunlessAsylum, "obj_pandora_taken", []missionEncounterGroup{
		{"sq_door_bouncer", 1, 0, []int16{1}}, {"sq_door_enforcer", 2, 1, []int16{1}},
		{"sq_door_guardian", 9, 7, []int16{1}},
	}},
	"after_door": {17, sunlessAsylum, "obj_pandora_tower_to_cell", []missionEncounterGroup{
		{"sq_after_door_fodder", 6, 6, []int16{4}},
		{"sq_after_door_enforcer", 2, 2, []int16{1, 1, 3}},
		{"sq_after_door_anchor", 4, 4, []int16{1}},
	}},
	"shriekers": {3, sunlessCrypts, "obj_cell_initial", []missionEncounterGroup{
		{"sq_shrieker_always1", 1, 0, []int16{1}}, {"sq_shrieker_always2", 1, 0, []int16{1}},
		{"sq_shrieker_always3", 1, 0, []int16{1}},
		{"sq_shrieker_left1", 1, 0, []int16{1}}, {"sq_shrieker_right1", 1, 0, []int16{1}},
		{"sq_fodder_left1", 4, 2, []int16{4}}, {"sq_fodder_right1", 8, 5, []int16{4}},
	}},
	"bridge": {3, sunlessCrypts, "obj_cell_bridge", []missionEncounterGroup{
		{"sq_bridge01", 1, 0, []int16{4}}, {"sq_bridge02", 1, 0, []int16{4}},
		{"sq_bridge03", 1, 0, []int16{4}}, {"sq_bridge04", 1, 0, []int16{4}},
	}},
	"boss_adds_1": {3, sunlessCrypts, "obj_cell_pandora", []missionEncounterGroup{
		{"sq_adds1", 5, 3, []int16{6, 0}}, {"sq_adds2", 6, 4, []int16{6}},
	}},
	"boss_adds_2": {3, sunlessCrypts, "obj_cell_pandora", []missionEncounterGroup{
		{"sq_adds3", 7, 5, []int16{6}}, {"sq_adds4", 8, 6, []int16{4, 2}},
	}},
	"boss_adds_3": {3, sunlessCrypts, "obj_cell_pandora", []missionEncounterGroup{
		{"sq_adds5", 9, 7, []int16{4, 4}}, {"sq_adds6", 10, 8, []int16{4, 4}},
	}},
}

func sunlessCellPopulation(effect string, state map[string]any) ([]storySensorCommand, error) {
	if effect == "asylum_guards" {
		return sunlessCellAsylumGuards(state, false)
	}
	if encounter, exists := sunlessCellEncounters[effect]; exists {
		return missionEncounterCommands("sunless-cell", encounter, false)
	}
	var commands []storySensorCommand
	retire := func(ids ...string) error {
		for _, id := range ids {
			batch, err := missionEncounterCommands("sunless-cell", sunlessCellEncounters[id], true)
			if err != nil {
				return err
			}
			commands = append(commands, batch...)
		}
		return nil
	}
	switch effect {
	case "founts_reset":
		if err := retire("founts"); err != nil {
			return nil, err
		}
		commands = append(commands, deviceControllerMotion(sunlessFountDoors, "tower_door_device", false))
	case "founts_open":
		commands = append(commands, deviceControllerMotion(sunlessFountDoors, "tower_door_device", true))
	case "runes_arm":
		if err := retire("rune_left", "rune_right", "wave_1", "wave_2", "wave_3", "wave_4"); err != nil {
			return nil, err
		}
		commands = append(commands, sunlessCellRune(0, true), sunlessCellRune(1, true),
			deviceControllerMotion(sunlessAsylum, "pandora_cell_door_device", false))
	case "runes_complete":
		commands = append(commands, sunlessCellRune(0, false), sunlessCellRune(1, false))
	case "asylum_open":
		commands = append(commands, deviceControllerMotion(sunlessAsylum, "pandora_cell_door_device", true))
	case "cell_reset", "finished":
		if err := retire("boss_adds_1", "boss_adds_2", "boss_adds_3"); err != nil {
			return nil, err
		}
		if effect == "cell_reset" {
			commands = append(commands, primarySensorCommand(sunlessCrypts, "sq_boss__boss", 2, ActorSensorState{}))
		} else {
			guards, err := sunlessCellAsylumGuards(state, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, guards...)
		}
	case "recover_darkblade":
		// Renew only the unavailable fixed allocation. Its zero-demand parent,
		// living support and phase holder keep their published authority.
		commands = append(commands, storySensorCommand{Role: 1, Registry: sunlessCrypts,
			Name: "sq_boss__boss", Family: 2, State: ActorSensorState{Enabled: true}, Restart: true})
	case "darkblade":
		scene, err := destinationPackageScene("sunless-cell", 24)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("sunless-cell", scene, sunlessCrypts, "sq_boss")
		if err != nil {
			return nil, err
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: sunlessCrypts, Name: "sq_boss", Objective: "obj_cell_pandora", Selector: 3, Attachment: 1,
			Members: members, FixedActors: []missionFixedActorDefinition{{Name: "sq_boss__boss", SquadIndex: 6,
				MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: true}}},
		}, []int16{0}, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		commands = append(commands, sunlessCellBossPhase(1))
	case "enrage":
		// Entity8127653e binds event8127655c to expression81276546 channel29.
		// Its exact range [2,2] removes the helmet; native attack policy owns
		// the resulting behavior. Updating the argument retains the live boss.
		commands = append(commands, sunlessCellBossPhase(2))
	default:
		return nil, fmt.Errorf("unknown Sunless Cell encounter %q", effect)
	}
	return commands, nil
}

func sunlessCellAsylumGuards(state map[string]any, retire bool) ([]storySensorCommand, error) {
	if !retire && (state["scene"] != "asylum" || state["fountsComplete"] != true ||
		state["completed"] == true || state["interrupted"] == true ||
		state["phase"] != "runes" && state["phase"] != "defense" && state["phase"] != "travel") {
		return nil, nil
	}
	encounter := sunlessCellEncounters["asylum_guards"]
	cleared, _ := state["asylumGuardClears"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		one := encounter
		one.Groups = []missionEncounterGroup{group}
		isCleared := cleared[group.Name] == true
		batch, err := missionEncounterCommands("sunless-cell", one, retire || isCleared)
		if err != nil {
			return nil, err
		}
		if !retire && isCleared {
			// Refresh can retain positive authority from before the earned
			// clear. Explicitly withdraw it without restarting its generation.
			for index := range batch {
				batch[index].Restart = false
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func sunlessCellBossPhase(phase float32) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: sunlessCrypts, Name: "sq_boss__boss", Family: 2,
		ActorArguments: []ActorRouteArgument{{Name: 0xed8750e2, Values: [4]float32{phase}}}}
}
