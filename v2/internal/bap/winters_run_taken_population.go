package bap

import "fmt"

// These are the remix's authored member categories and scoped AI policy rows.
// Counts and phase admission are explicit reconstruction policy. The remix
// retains mixed Fallen/Taken opening groups, then uses its own Taken defenses.
var wintersRunTakenEncounters = map[string]missionEncounter{
	"dock_clear": {6, wintersTakenDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_fallen01", 1, 0, []int16{3, 2}}, {"sq_fallen02", 1, 0, []int16{3, 2}},
		{"sq_taken01", 1, 0, []int16{3, 2}}, {"sq_taken02", 1, 0, []int16{3, 2}},
		{"sq_taken_top", 3, 2, []int16{3}}, {"sq_taken_snipers", 2, 1, []int16{2}},
	}},
	"wave_1": {6, wintersTakenDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_wave01_taken_anchor", 9, 6, []int16{1}},
		{"sq_wave01_taken_fodder01", 10, 7, []int16{4}}, {"sq_wave01_taken_fodder02", 10, 7, []int16{4}},
	}},
	"wave_2": {6, wintersTakenDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_wave02_taken_anchor", 12, 8, []int16{1}},
		{"sq_wave02_taken_fodder01", 13, 9, []int16{4}}, {"sq_wave02_taken_fodder02", 13, 9, []int16{4}},
		{"sq_wave02_taken_snipers", 14, 10, []int16{2}},
	}},
	"wave_3": {6, wintersTakenDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_wave03_taken_anchor", 17, 12, []int16{1}},
		{"sq_wave03_taken_fodder01", 18, 13, []int16{4}}, {"sq_wave03_taken_fodder02", 18, 13, []int16{4}},
	}},
	"winters_lair": {23, wintersTakenLair, "obj_thieves_den_portal2", []missionEncounterGroup{
		{"sq_entrance_taken", 1, 0, []int16{4}},
		{"sq_taken_bottom01", 8, 6, []int16{4}}, {"sq_taken_bottom02", 8, 6, []int16{4}},
		{"sq_bottom_taken_big", 5, 4, []int16{1}}, {"sq_ledge_taken", 9, 7, []int16{3}},
		{"sq_ledge_taken_snipers", 10, 8, []int16{2}}, {"sq_taken_snipers", 4, 3, []int16{2}},
		{"sq_taken_hall", 12, 10, []int16{3}},
	}},
	"ash_coves": {1, wintersTakenAsh, "obj_baby_dock_portal2", []missionEncounterGroup{
		{"sq_mid_taken_snipers", 9, 8, []int16{2}},
		{"sq_mid_taken01", 7, 6, []int16{3, 2}}, {"sq_mid_taken02", 8, 7, []int16{3}},
		{"sq_mid_taken_anchor", 6, 5, []int16{1}},
		{"sq_back_taken_anchor_ledge", 4, 3, []int16{1}}, {"sq_back_taken_ledge", 5, 4, []int16{3, 2}},
		{"sq_back_taken_anchor_bottom", 2, 1, []int16{1}}, {"sq_back_taken_bottom", 3, 2, []int16{4}},
	}},
	"arena_clear": {22, wintersTakenArena, "obj_technogod_portal2", []missionEncounterGroup{
		{"sq_fallen_init", 8, 6, []int16{3, 1}}, {"sq_init_taken", 9, 7, []int16{3, 3}},
	}},
	"arena_reinforcements": {22, wintersTakenArena, "obj_technogod_portal2", []missionEncounterGroup{
		{"sq_taken_melee01", 9, 7, []int16{3}}, {"sq_taken_melee02", 9, 7, []int16{3}},
		{"sq_taken_ranged01", 10, 8, []int16{3}}, {"sq_taken_ranged02", 10, 8, []int16{3}},
		{"sq_taken_sniper01", 11, 9, []int16{2}}, {"sq_taken_sniper02", 12, 10, []int16{2}},
	}},
	"boss_adds_1": {22, wintersTakenArena, "obj_technogod_portal2", []missionEncounterGroup{
		{"sq_taken_fodder_btm01", 17, 15, []int16{4}}, {"sq_taken_fodder_btm02", 17, 15, []int16{4}},
		{"sq_taken_fodder_top01", 16, 14, []int16{4}}, {"sq_taken_fodder_top02", 16, 14, []int16{4}},
	}},
	"boss_adds_2": {22, wintersTakenArena, "obj_technogod_portal2", []missionEncounterGroup{
		{"sq_taken_mid_fodder_top", 15, 13, []int16{3, 2}},
		{"sq_taken_mid_fodder_btm01", 15, 13, []int16{3, 2}}, {"sq_taken_mid_fodder_btm02", 15, 13, []int16{3, 2}},
		{"sq_taken_anchor", 18, 16, []int16{1}}, {"sq_taken_heavy", 18, 16, []int16{1, 1}},
	}},
}

func wintersRunTakenPolypCommands(first, end int, enabled bool) []storySensorCommand {
	var commands []storySensorCommand
	for index := first; index < end; index++ {
		for _, suffix := range []string{"o_blight", "o_polyp"} {
			commands = append(commands, wintersRunTakenCommand(wintersTakenArena,
				fmt.Sprintf("pf_polyp[%d].%s", index, suffix), 4, ObjectInitialState{Enabled: enabled}))
		}
	}
	return commands
}

func wintersRunTakenPopulation(effect string, state map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	if effect == "dock_clear" || effect == "arena_clear" || effect == "finished" {
		groups := []string{"wave_1", "wave_2", "wave_3"}
		if effect != "dock_clear" {
			groups = []string{"arena_reinforcements", "boss_adds_1", "boss_adds_2"}
		}
		for _, id := range groups {
			batch, err := missionEncounterCommands("winters-run-taken", wintersRunTakenEncounters[id], true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		if effect == "dock_clear" {
			commands = append(commands, wintersRunTakenDoor(false), wintersRunTakenTerminal(false))
		} else {
			commands = append(commands, wintersRunTakenCommand(wintersTakenArena, "sq_boss_taken__ultra_captain", 2, ActorSensorState{}))
			commands = append(commands, wintersRunTakenPolypCommands(0, 8, false)...)
			commands = append(commands, wintersRunTakenBossBlight(effect == "arena_clear"))
		}
	}
	encounterID := effect
	if effect == "dock_resume" {
		encounterID = "dock_clear"
	} else if effect == "arena_resume" {
		encounterID = "arena_clear"
	}
	if encounter, exists := wintersRunTakenEncounters[encounterID]; exists {
		earned, _ := state["earnedSquads"].(map[string]any)
		prefix := "arena:"
		if encounter.MapBubble == 6 {
			prefix = "dock:"
		}
		groups := make([]missionEncounterGroup, 0, len(encounter.Groups))
		for _, group := range encounter.Groups {
			if earned[prefix+group.Name] != true {
				groups = append(groups, group)
			}
		}
		encounter.Groups = groups
		batch, err := missionEncounterCommands("winters-run-taken", encounter, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		if effect == "boss_adds_1" {
			commands = append(commands, wintersRunTakenPolypCommands(0, 4, true)...)
		} else if effect == "boss_adds_2" {
			commands = append(commands, wintersRunTakenPolypCommands(4, 8, true)...)
		}
		return commands, nil
	}
	switch effect {
	case "terminal":
		commands = append(commands, wintersRunTakenTerminal(true))
	case "dock_open":
		commands = append(commands, wintersRunTakenDoor(true), wintersRunTakenTerminal(false))
	case "summon":
		commands = append(commands, wintersRunTakenBossBlight(true))
	case "nixis", "nixis_resume":
		scene, err := destinationPackageScene("winters-run-taken", 22*8)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("winters-run-taken", scene, wintersTakenArena, "sq_boss_taken")
		if err != nil {
			return nil, err
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: wintersTakenArena, Name: "sq_boss_taken", Objective: "obj_technogod_portal2", Selector: 18, Attachment: 16,
			Members: members, FixedActors: []missionFixedActorDefinition{{Name: "sq_boss_taken__ultra_captain", SquadIndex: 63,
				MemberNameHash: 0x2deffd64, State: ActorSensorState{Enabled: true}}},
		}, []int16{0}, effect == "nixis")
		if err != nil {
			return nil, err
		}
		commands = append(commands, wintersRunTakenBossBlight(false))
		commands = append(commands, batch...)
	case "finished":
	default:
		return nil, fmt.Errorf("unknown Taken Winter's Run encounter %q", effect)
	}
	return commands, nil
}
