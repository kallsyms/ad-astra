package bap

import "fmt"

// Routes come from the native AI objective policy rows, categories from the
// authored candidate catalog. Counts are normal-mode reconstruction policy.
var wintersRunEncounters = map[string]missionEncounter{
	"dock_clear": {6, wintersDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_fallen01", 1, 0, []int16{3, 2}}, {"sq_fallen02", 2, 1, []int16{3, 2}},
		{"sq_vex01", 3, 2, []int16{4, 1}}, {"sq_vex02", 5, 3, []int16{4, 1}},
	}},
	"wave_1": {6, wintersDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_wave01_minotaur", 8, 5, []int16{1}},
		{"sq_wave01_goblins01", 9, 6, []int16{4}}, {"sq_wave01_goblins02", 10, 7, []int16{4}},
	}},
	"wave_2": {6, wintersDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_wave02_goblins01", 12, 8, []int16{4}}, {"sq_wave02_goblins02", 13, 9, []int16{4}},
		{"sq_wave02_hobgoblins", 14, 10, []int16{2}}, {"sq_wave02_snipers", 16, 11, []int16{2}},
	}},
	"wave_3": {6, wintersDock, "obj_fallen_dock_portal2", []missionEncounterGroup{
		{"sq_wave03_hydra", 17, 12, []int16{2}},
		{"sq_wave03_harpies01", 18, 13, []int16{4}}, {"sq_wave03_harpies02", 19, 14, []int16{4}},
	}},
	"winters_lair": {23, wintersLair, "obj_thieves_den_portal2", []missionEncounterGroup{
		{"sq_entrance_fallen", 1, 0, []int16{3}}, {"sq_entrance_vex", 2, 1, []int16{4}},
		{"sq_bottom_fallen", 3, 2, []int16{2, 3}}, {"sq_bottom01", 4, 3, []int16{4}},
		{"sq_bottom02", 5, 4, []int16{4}}, {"sq_bottom_hydra", 6, 5, []int16{1}},
		{"sq_ledge_vex", 10, 8, []int16{4}}, {"sq_ledge_hydra", 12, 10, []int16{1}},
	}},
	"ash_coves": {1, wintersAsh, "obj_baby_dock_portal2", []missionEncounterGroup{
		{"sq_back_anchor_ledge", 1, 0, []int16{1}}, {"sq_back_anchor_bottom", 2, 1, []int16{1}},
		{"sq_back_ledge", 3, 2, []int16{3, 2}}, {"sq_back_bottom", 4, 3, []int16{4}},
		{"sq_center", 5, 4, []int16{3, 1}}, {"sq_mid_snipers", 6, 5, []int16{2}},
		{"sq_mid01", 7, 6, []int16{3, 2}}, {"sq_mid02", 8, 7, []int16{3}},
		{"sq_mid_anchor", 9, 8, []int16{1}},
	}},
	"arena_clear": {22, wintersArena, "obj_technogod_portal2", []missionEncounterGroup{
		{"sq_vex", 2, 1, []int16{4, 3, 1}}, {"sq_vex_snipers", 3, 2, []int16{2}},
		{"sq_fallen_init", 4, 3, []int16{3, 1}},
	}},
	"arena_reinforcements": {22, wintersArena, "obj_technogod_portal2", []missionEncounterGroup{
		{"sq_ledge01", 5, 4, []int16{3, 2}}, {"sq_ledge02", 7, 5, []int16{3, 2}},
		{"sq_ledge03", 8, 6, []int16{3, 3}}, {"sq_lower01", 9, 7, []int16{2, 2, 3}},
	}},
	"boss_adds_1": {22, wintersArena, "obj_technogod_portal2", []missionEncounterGroup{
		{"sq_boss_servitor", 12, 9, []int16{1}},
		{"sq_boss_shanks_btm01", 13, 10, []int16{4}}, {"sq_boss_shanks_top01", 15, 12, []int16{4}},
	}},
	"boss_adds_2": {22, wintersArena, "obj_technogod_portal2", []missionEncounterGroup{
		// The ordinary guide has two sniper Vandals; Heroic/Epic replaces
		// them with Majors. Keep tier zero and admit this optional pair in
		// the existing late support round, whose threshold is reconstruction.
		{"sq_ledge_sniper01", 7, 5, []int16{1}}, {"sq_ledge_sniper02", 8, 6, []int16{1}},
		{"sq_boss_invis_vandals_top", 17, 14, []int16{3}},
		{"sq_boss_invis_vandals_btm01", 18, 15, []int16{3}},
		{"sq_boss_shanks_btm02", 14, 11, []int16{4}}, {"sq_boss_shanks_top02", 16, 13, []int16{4}},
	}},
}

func wintersRunPopulation(effect string, state map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	if effect == "dock_clear" || effect == "arena_clear" || effect == "finished" {
		// Restarting an encounter must retire old reinforcements as well as its
		// boss. A completed cohort otherwise remains allocated after backtracking.
		groups := []string{"wave_1", "wave_2", "wave_3"}
		if effect != "dock_clear" {
			groups = []string{"arena_reinforcements", "boss_adds_1", "boss_adds_2"}
		}
		for _, id := range groups {
			batch, err := missionEncounterCommands("winters-run", wintersRunEncounters[id], true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		if effect == "dock_clear" {
			commands = append(commands, wintersRunDoor(false), wintersRunTerminal(false))
		} else if effect == "arena_clear" {
			commands = append(commands, primarySensorCommand(wintersArena, "sq_boss__ultra_captain", 2, ActorSensorState{}), wintersRunCoffin(false))
		}
	}
	if encounter, exists := wintersRunEncounters[effect]; exists {
		batch, err := missionEncounterCommands("winters-run", encounter, false)
		if err == nil && effect == "boss_adds_2" {
			squads, _ := state["squads"].(map[string]any)
			filtered := batch[:0]
			for _, command := range batch {
				if command.Name == "sq_ledge_sniper01" || command.Name == "sq_ledge_sniper02" {
					if state["scene"] != "arena" || state["phase"] != "aksor" || state["reinforcements"] != float64(2) ||
						state["completed"] == true || state["interrupted"] == true {
						continue
					}
					cleared, _ := squads["arena:"+command.Name].(map[string]any)
					if cleared["cleared"] == true {
						zero := []int16{0}
						demand := command.State.(SquadSensorState)
						demand.DesiredMemberCounts = &zero
						command.State, command.Restart = demand, false
					}
				}
				filtered = append(filtered, command)
			}
			batch = filtered
		}
		return append(commands, batch...), err
	}
	switch effect {
	case "terminal":
		commands = append(commands, wintersRunTerminal(true))
	case "dock_open":
		commands = append(commands, wintersRunDoor(true), wintersRunTerminal(false))
	case "aksor":
		scene, err := destinationPackageScene("winters-run", 22*8)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("winters-run", scene, wintersArena, "sq_boss")
		if err != nil {
			return nil, err
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: wintersArena, Name: "sq_boss", Objective: "obj_technogod_portal2", Selector: 1, Attachment: 0,
			Members: members, FixedActors: []missionFixedActorDefinition{{Name: "sq_boss__ultra_captain", SquadIndex: 1,
				MemberNameHash: 0x2deffd64, State: ActorSensorState{Enabled: true}}},
		}, []int16{0}, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, wintersRunCoffin(true))
		commands = append(commands, batch...)
	case "finished":
	default:
		return nil, fmt.Errorf("unknown Winter's Run encounter %q", effect)
	}
	return commands, nil
}
