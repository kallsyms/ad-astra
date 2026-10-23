package bap

import "fmt"

type rulingHouseEncounter struct {
	ID string
	missionEncounter
}

// The selected categories and AI selector/attachment pairs exist in the exact
// installed mission_pact resources. Quantities, routing choices and activation
// order are reconstructed policy, not recovered script scheduling. Candidate
// tiers are alternatives; they are never summed into a desired population.
var rulingHouseEncounters = []rulingHouseEncounter{
	{"grottos", missionEncounter{15, rulingHouseGrottos, "obj_hive_hive_shore", []missionEncounterGroup{
		{"sq_hive_road_base01", 1, 0, []int16{1}},
		{"sq_hive_road_mid01", 2, 1, []int16{1}},
		{"sq_hive_entrance_front01", 5, 4, []int16{1}},
		{"sq_hive_entrance_shrieker01", 7, 6, []int16{1}},
	}}},
	{"servitor-a", missionEncounter{15, rulingHouseGrottos, "obj_fallen_hive_shore", []missionEncounterGroup{
		{"sq_fallen_servitor", 9, 7, []int16{1}},
	}}},
	// Both normal recordings show exterior Fallen/Hive crossfire. Exact source
	// member alternatives and these AI areas are verified; one of each member
	// category and the entrance-volume producer are reconstructed finite policy.
	{"entrance-fallen", missionEncounter{15, rulingHouseGrottos, "obj_fallen_hive_shore", []missionEncounterGroup{
		{"sq_fallen_entrance01", 3, 2, []int16{1}},
		{"sq_fallen_entrance02", 4, 3, []int16{1, 1}},
		{"sq_fallen_entrance03", 5, 4, []int16{1, 1}},
	}}},
	{"servitor-b", missionEncounter{19, rulingHouseRefinery, "obj_fallen_refinery", []missionEncounterGroup{
		{"sq_fallen_servitor", 7, 6, []int16{1}},
	}}},
	{"refinery-fallen", missionEncounter{19, rulingHouseRefinery, "obj_fallen_refinery", []missionEncounterGroup{
		{"sq_fallen_strike01", 2, 0, []int16{1}},
		{"sq_fallen_strike02", 1, 1, []int16{1, 1}},
	}}},
	{"refinery-hive", missionEncounter{19, rulingHouseRefinery, "obj_hive_refinery", []missionEncounterGroup{
		{"sq_hive_strike01", 3, 0, []int16{1}},
		{"sq_hive_strike02", 2, 1, []int16{1, 1}},
	}}},
	{"kings-watch", missionEncounter{4, rulingHouseCommand, "obj_fallen_command", []missionEncounterGroup{
		{"sq_fallen_lockerroom01", 2, 0, []int16{1, 1}},
		{"sq_fallen_lunchroom01", 1, 1, []int16{1}},
		{"sq_fallen_lunchroom02", 4, 2, []int16{1, 1}},
		{"sq_fallen_lunchroom03", 3, 3, []int16{1}},
		{"sq_fallen_2levels_lower01", 7, 4, []int16{1}},
		{"sq_fallen_2levels_lower02", 6, 5, []int16{1, 1}},
		{"sq_fallen_2levels_upper01", 5, 6, []int16{1, 1}},
		{"sq_fallen_2levels_upper02", 8, 7, []int16{1}},
		{"sq_fallen_2levels_upper03", 11, 8, []int16{1}},
		{"sq_fallen_servitor", 10, 9, []int16{1}},
	}}},
	{"barons", missionEncounter{4, rulingHouseCommand, "obj_fallen_command", []missionEncounterGroup{
		{"sq_boss_devils", 13, 11, []int16{1}},
		{"sq_boss_wolves", 14, 12, []int16{1}},
		{"sq_boss_kings", 15, 13, []int16{1}},
	}}},
}

func rulingHousePopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var selected *rulingHouseEncounter
	for i := range rulingHouseEncounters {
		if rulingHouseEncounters[i].ID == id {
			selected = &rulingHouseEncounters[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown ruling house encounter %q", id)
	}
	if rulingHouseSceneMap(snapshot) != selected.MapBubble {
		return nil, fmt.Errorf("ruling house encounter %q outside its declared scene", id)
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range selected.Groups {
		retire := cleared[group.Name] == true || !rulingHouseGroupEnabled(group.Name, snapshot)
		if id == "servitor-a" {
			retire = snapshot["servitorACleared"] == true
		} else if id == "servitor-b" {
			retire = snapshot["servitorBCleared"] == true
		}
		if _, staged := snapshot["earnedStages"]; staged {
			retire = retire || snapshot["completed"] == true ||
				selected.MapBubble == 19 && snapshot["refineryReached"] != true ||
				id == "servitor-a" && snapshot["grottosReached"] != true ||
				id == "servitor-b" && snapshot["refineryReached"] != true ||
				id == "kings-watch" && snapshot["kingsWatchReached"] != true ||
				id == "barons" && snapshot["baronsReached"] != true
		}
		one := selected.missionEncounter
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("ruling-house", one, retire)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			if batch[index].Family == 1 && !retire {
				batch[index].Restart = false
				batch[index].ResumeAllocation = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func rulingHouseCurrentPopulation(snapshot map[string]any, restart bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, encounter := range rulingHouseEncounters {
		if encounter.MapBubble != rulingHouseSceneMap(snapshot) {
			continue
		}
		batch, err := rulingHousePopulation(encounter.ID, snapshot)
		if err != nil {
			return nil, err
		}
		if restart {
			for index := range batch {
				if batch[index].ResumeAllocation {
					batch[index].ResumeAllocation = false
					batch[index].Restart = true
				}
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
