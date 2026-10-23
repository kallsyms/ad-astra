package bap

import "fmt"

// These categories and routes are authored. Counts and ordinary-strike cohort
// grouping are explicit reconstruction policy, not candidate-array lengths.
var shieldBrothersEncounters = map[string]missionEncounter{
	"hold_approach": {12, shieldHold, "objective_overlord_door_to_tank", []missionEncounterGroup{
		{"engine_bay_squad1", 1, 1, []int16{4}}, {"engine_bay_squad2", 3, 2, []int16{3}},
		{"engine_bay_squad3", 4, 3, []int16{4}}, {"hall_high_squad1", 5, 4, []int16{3}},
	}},
	"tank_adds": {12, shieldHold, "objective_overlord_hold", []missionEncounterGroup{
		{"sq_tank_sentries", 1, 2, []int16{4}}, {"sq_tank_backguard", 5, 5, []int16{1}},
		{"sq_tank_frontguard", 7, 7, []int16{1}},
	}},
	"deck": {11, shieldDeck, "obj_deck_battle", []missionEncounterGroup{
		{"sq_anchor", 2, 1, []int16{1}}, {"sq_guard01", 3, 2, []int16{3}},
		{"sq_guard02", 4, 3, []int16{3}}, {"sq_fodder01", 5, 4, []int16{4}},
		{"sq_fodder02", 6, 5, []int16{4}},
	}},
	"arena_initial": {10, shieldNarthex, "obj_crux_overlord", []missionEncounterGroup{
		{"sq_psions01", 14, 10, []int16{4}}, {"sq_phalanx01", 16, 12, []int16{3}},
		{"sq_legionary01", 3, 1, []int16{4}},
	}},
	"intermission_1": {10, shieldNarthex, "obj_crux_overlord", []missionEncounterGroup{
		{"sq_enforcers_lite01", 3, 1, []int16{1, 2, 2}}, {"sq_legionary02", 3, 1, []int16{4}},
	}},
	"intermission_2": {10, shieldNarthex, "obj_crux_overlord", []missionEncounterGroup{
		{"sq_enforcers_heavy01", 3, 1, []int16{1, 3, 1}}, {"sq_centurion01", 3, 1, []int16{3, 1}},
	}},
}

func shieldBrothersFixedActor(registry uint32, squadName, actorName, objective string,
	squadIndex int, memberHash uint32, selector, attachment int32, restart bool) ([]storySensorCommand, error) {
	index := int32(80)
	if registry == shieldHold {
		index = 96
	}
	scene, err := destinationPackageScene("shield-brothers", index)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("shield-brothers", scene, registry, squadName)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: registry, Name: squadName, Objective: objective, Selector: selector, Attachment: attachment,
		Members: members, FixedActors: []missionFixedActorDefinition{{Name: actorName, SquadIndex: squadIndex,
			MemberNameHash: memberHash, State: ActorSensorState{Enabled: true}}},
	}, []int16{0}, restart)
}

func shieldBrothersBoss(name string, retreat, restart bool) ([]storySensorCommand, error) {
	squad, member := 13, uint32(0xcdd4daaf)
	selector, attachment := int32(3), int32(1)
	if name == "mortar" {
		squad, member = 11, 0xf7bee6a2
		selector, attachment = 4, 8
	} else if name != "melee" {
		return nil, fmt.Errorf("unknown Shield Brother %q", name)
	}
	if retreat {
		selector, attachment = 2, 0
	}
	return shieldBrothersFixedActor(shieldNarthex, "sq_boss_"+name, "sq_boss_"+name+"__boss_"+name,
		"obj_crux_overlord", squad, member, selector, attachment, restart)
}

func shieldBrothersSafeguard(name string, enabled bool) storySensorCommand {
	filter := nullSensorReference()
	if enabled {
		index := int16(40)
		if name == "mortar" {
			index = 41
		}
		filter = SensorReference{shieldNarthex, 33, index}
	}
	return primarySensorCommand(shieldNarthex, "ho_"+name+"_safeguard", 24, HolderSensorState{Filter: filter})
}

func shieldBrothersUltraHealth(enabled bool) storySensorCommand {
	filter := nullSensorReference()
	if enabled {
		filter = SensorReference{shieldNarthex, 33, 39}
	}
	// The spawned native kind-28 event dispatches process_named_event to
	// body response 247b889f. Its decreasing 50% threshold can reduce a
	// newly admitted actor to half health, but cannot heal one below half.
	return primarySensorCommand(shieldNarthex, "ho_ultra_health", 24, HolderSensorState{Filter: filter})
}

func shieldBrothersBossPhase(name string, phase float32) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: shieldNarthex, Name: "sq_boss_" + name + "__boss_" + name, Family: 2,
		ActorArguments: []ActorRouteArgument{{Name: 0xed8750e2, Values: [4]float32{phase}}}}
}

func shieldBrothersPopulation(effect string, state map[string]any) ([]storySensorCommand, error) {
	if encounter, ok := shieldBrothersEncounters[effect]; ok {
		cleared, _ := state["arenaSquads"].(map[string]any)
		groups := make([]missionEncounterGroup, 0, len(encounter.Groups))
		for _, group := range encounter.Groups {
			if cleared[group.Name] != true {
				groups = append(groups, group)
			}
		}
		encounter.Groups = groups
		commands, err := missionEncounterCommands("shield-brothers", encounter, false)
		if err != nil {
			return nil, err
		}
		// Restore the same living cohort and its consumed quota. Explicit
		// arena reset/finish still retires demand below; checkpoint delivery
		// clears attempt authority before allocating a new retry.
		for index := range commands {
			commands[index].Restart = false
			commands[index].ResumeAllocation = true
		}
		return commands, nil
	}
	var commands []storySensorCommand
	retire := func(ids ...string) error {
		for _, id := range ids {
			batch, err := missionEncounterCommands("shield-brothers", shieldBrothersEncounters[id], true)
			if err != nil {
				return err
			}
			commands = append(commands, batch...)
		}
		return nil
	}
	switch effect {
	case "tank":
		return shieldBrothersFixedActor(shieldHold, "sq_tank", "sq_tank__tank", "objective_overlord_hold",
			28, 0xbf231591, 1, 2, true)
	case "hold_open":
		if err := retire("tank_adds"); err != nil {
			return nil, err
		}
		commands = append(commands, deviceControllerMotion(shieldHoldDoors, "deck_door_device", true))
	case "scan_arm":
		commands = append(commands, shieldBrothersScan(true))
	case "arena_reset", "finished":
		if err := retire("arena_initial", "intermission_1", "intermission_2"); err != nil {
			return nil, err
		}
		commands = append(commands, shieldBrothersScan(false),
			shieldBrothersSafeguard("melee", false), shieldBrothersSafeguard("mortar", false),
			shieldBrothersUltraHealth(false),
			deviceControllerMotion(shieldNarthexDoors, "arena1_door_device", true))
		if effect == "arena_reset" {
			for _, name := range []string{"melee", "mortar"} {
				commands = append(commands, primarySensorCommand(shieldNarthex,
					"sq_boss_"+name+"__boss_"+name, 2, ActorSensorState{}))
			}
		}
	case "melee", "mortar", "melee_resume", "mortar_resume":
		name, restart := effect, true
		if effect == "melee_resume" || effect == "mortar_resume" {
			restart = false
			name = "melee"
			if effect == "mortar_resume" {
				name = "mortar"
			}
		}
		batch, err := shieldBrothersBoss(name, false, restart)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		commands = append(commands, shieldBrothersScan(false), shieldBrothersSafeguard(name, false),
			shieldBrothersBossPhase(name, 0), deviceControllerMotion(shieldNarthexDoors, "arena1_door_device", false))
	case "melee_retreat", "mortar_retreat":
		name := "melee"
		if effect == "mortar_retreat" {
			name = "mortar"
		}
		dead, _ := state["brotherDeaths"].(map[string]any)
		if dead[name] == true {
			return nil, nil
		}
		batch, err := shieldBrothersBoss(name, true, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, shieldBrothersSafeguard(name, true))
		commands = append(commands, batch...)
	case "joint":
		dead, _ := state["brotherDeaths"].(map[string]any)
		for _, name := range []string{"melee", "mortar"} {
			if dead[name] == true {
				continue
			}
			batch, err := shieldBrothersBoss(name, false, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, shieldBrothersSafeguard(name, false))
			commands = append(commands, batch...)
		}
		commands = append(commands, shieldBrothersUltraHealth(true))
	case "melee_empowered":
		commands = append(commands, shieldBrothersBossPhase("melee", 2))
	case "mortar_empowered":
		commands = append(commands, shieldBrothersBossPhase("mortar", 2))
	default:
		return nil, fmt.Errorf("unknown Shield Brothers encounter %q", effect)
	}
	return commands, nil
}
