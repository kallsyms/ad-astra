package bap

import "fmt"

// Selectors/attachments and member categories come from the installed scenario.
// Finite counts and three sequential waves reconstruct ordinary mission policy;
// neither candidate multiplicities nor quota consumption are player kill credit.
var lastArrayEncounters = map[string]missionEncounter{
	"station": {9, lastArrayRoom, "obj_dome_c_m4_fallen", []missionEncounterGroup{
		{"sq_fallen_controlentrance01", 1, 10, []int16{2, 1}},
		{"sq_fallen_controlentrance_guards", 14, 11, []int16{2, 1}},
	}},
	"wave_1": {9, lastArrayRoom, "obj_dome_c_m4_hive", []missionEncounterGroup{
		{"sq_hive_assault_thrall_first1", 1, 0, []int16{3}},
		{"sq_hive_assault_heavy01a", 5, 10, []int16{1}},
	}},
	"wave_2": {9, lastArrayRoom, "obj_dome_c_m4_hive", []missionEncounterGroup{
		{"sq_hive_assault_trooper02a", 7, 4, []int16{3}},
		{"sq_hive_assault_heavy02a", 8, 5, []int16{1}},
	}},
	"wave_3": {9, lastArrayRoom, "obj_dome_c_m4_hive", []missionEncounterGroup{
		{"sq_hive_assault_trooper03a", 10, 6, []int16{3}},
		{"sq_hive_assault_heavy03a", 11, 7, []int16{1}},
	}},
}

func lastArrayPopulation(id string) ([]storySensorCommand, error) {
	return lastArrayPopulationForState(id, nil)
}

func lastArrayPopulationForState(id string, state map[string]any) ([]storySensorCommand, error) {
	if encounter, ok := lastArrayEncounters[id]; ok {
		commands, err := missionEncounterCommands("last-array", encounter, false)
		if err != nil {
			return nil, err
		}
		if id == "station" {
			commands = append(commands, lastArrayDoor(lastArrayRoom, "o_auto_door02", 1))
		}
		return append(commands, lastArrayFinishTrigger(false)), nil
	}
	switch id {
	case "reach_ghosts":
		return []storySensorCommand{lastArrayLoot(false)}, nil
	case "recover_ghosts", "recover_ghosts_retry":
		quota, err := lastArrayRecoveryQuota(state)
		if err != nil {
			return nil, err
		}
		if id == "recover_ghosts" && lastArrayRecoveryExhausted(state) {
			quota = 0
		}
		commands, err := lastArrayRecoveryPopulation(quota, id == "recover_ghosts_retry")
		if err != nil {
			return nil, err
		}
		return append([]storySensorCommand{lastArrayLoot(true)}, commands...), nil
	case "recovery_exhausted":
		return lastArrayRecoveryPopulation(0, false)
	case "ghosts_recovered":
		commands, err := lastArrayRecoveryPopulation(0, true)
		if err != nil {
			return nil, err
		}
		return append([]storySensorCommand{lastArrayLoot(false)}, commands...), nil
	case "terminal", "finish":
		var commands []storySensorCommand
		for _, interaction := range lastArrayInteractions {
			commands = append(commands, lastArrayInteractionCommands(interaction, id == "terminal" && interaction.ID == id)...)
		}
		tokenID := ""
		if id == "terminal" {
			tokenID = "terminal"
		}
		commands = append(commands, lastArrayPlayerTokens(tokenID), lastArrayFinishTrigger(id == "finish"))
		return commands, nil
	case "finished":
		commands := []storySensorCommand{lastArrayLoot(false), lastArrayPlayerTokens(""), lastArrayFinishTrigger(false)}
		for _, interaction := range lastArrayInteractions {
			commands = append(commands, lastArrayInteractionCommands(interaction, false)...)
		}
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Last Array encounter %q", id)
	}
}
