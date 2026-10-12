package bap

import "fmt"

// The native quest candidates are independent one-member controllers. Selector4
// on obj_cell_pandora uses authored attachment2; the quarter-health admission
// schedule belongs to the reconstructed quest script, not the package layout.
var sunlessCellWardenEncounters = []missionEncounter{
	{3, sunlessCrypts, "obj_cell_pandora", []missionEncounterGroup{{"sq_blademaster0", 4, 2, []int16{1}}}},
	{3, sunlessCrypts, "obj_cell_pandora", []missionEncounterGroup{{"sq_blademaster1", 4, 2, []int16{1}}}},
	{3, sunlessCrypts, "obj_cell_pandora", []missionEncounterGroup{{"sq_blademaster2", 4, 2, []int16{1}}}},
}

func sunlessCellWardenPopulation(effect string) ([]storySensorCommand, bool, error) {
	if effect == "wardens_reset" {
		var commands []storySensorCommand
		for _, encounter := range sunlessCellWardenEncounters {
			retire, err := missionEncounterCommands("sunless-cell", encounter, true)
			if err != nil {
				return nil, true, err
			}
			commands = append(commands, retire...)
		}
		return commands, true, nil
	}
	for index, encounter := range sunlessCellWardenEncounters {
		admit := fmt.Sprintf("warden_%d", index)
		retire := fmt.Sprintf("warden_retire_%d", index)
		if effect != admit && effect != retire {
			continue
		}
		commands, err := missionEncounterCommands("sunless-cell", encounter, effect == retire)
		return commands, true, err
	}
	return nil, false, nil
}
