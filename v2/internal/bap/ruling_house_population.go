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
	{"servitor-b", missionEncounter{19, rulingHouseRefinery, "obj_fallen_refinery", []missionEncounterGroup{
		{"sq_fallen_servitor", 7, 6, []int16{1}},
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
		retire := cleared[group.Name] == true
		if id == "servitor-a" {
			retire = snapshot["servitorACleared"] == true
		} else if id == "servitor-b" {
			retire = snapshot["servitorBCleared"] == true
		}
		one := selected.missionEncounter
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("ruling-house", one, retire)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
