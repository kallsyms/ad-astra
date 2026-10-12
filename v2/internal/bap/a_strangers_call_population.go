package bap

import "fmt"

// Native selector/attachment rows and candidate categories are source facts.
// These finite normal-mode counts/groupings reconstruct the guide's Academy
// clear and three escalating waves; no retail quota curve is claimed.
var aStrangersCallEncounters = map[string]missionEncounter{
	"entry_clear": {8, strangerAcademy, "obj_entrance_m01", []missionEncounterGroup{
		{"sq_center01", 6, 4, []int16{3}}, {"sq_mid_goblins", 7, 5, []int16{3}},
	}},
	"wave_1": {8, strangerAcademy, "obj_entrance_m01", []missionEncounterGroup{
		{"sq_def_center01", 7, 5, []int16{4}},
	}},
	"wave_2": {8, strangerAcademy, "obj_entrance_m01", []missionEncounterGroup{
		{"sq_def_center02", 9, 6, []int16{3}}, {"sq_mid_snipers", 11, 8, []int16{2}},
	}},
	"wave_3": {8, strangerAcademy, "obj_entrance_m01", []missionEncounterGroup{
		{"sq_def_anchor01", 2, 1, []int16{2, 2}},
	}},
}

var aStrangersCallOutpost = missionEncounter{20, strangerCoast, "simple_outpost._objective", []missionEncounterGroup{
	{"simple_outpost._squad[0]", 1, 1, []int16{2, 2}},
}}

func aStrangersCallPopulation(id string) ([]storySensorCommand, error) {
	if encounter, ok := aStrangersCallEncounters[id]; ok {
		commands, err := missionEncounterCommands("a-strangers-call", encounter, false)
		if err != nil {
			return nil, err
		}
		return append(aStrangersCallInteraction(aStrangersCallInteractions[2], false), commands...), nil
	}
	var commands []storySensorCommand
	switch id {
	case "sensor_1", "sensor_2", "academy":
		for index, terminal := range aStrangersCallInteractions[:2] {
			commands = append(commands, aStrangersCallInteraction(terminal, id == terminal.ID)...)
			commands = append(commands, storySensorCommand{Role: 2, Registry: strangerCoast,
				Name: fmt.Sprintf("o_m1_sensor_cage_%c", 'a'+index), Family: 4, State: ObjectInitialState{Enabled: true}})
		}
		if id == "sensor_1" {
			batch, err := missionEncounterCommands("a-strangers-call", aStrangersCallOutpost, false)
			if err != nil {
				return nil, err
			}
			for index := range batch {
				batch[index].Role = 2
			}
			commands = append(commands, batch...)
		}
	case "conflux":
		commands = append(commands, aStrangersCallInteraction(aStrangersCallInteractions[2], true)...)
	case "finished":
		commands = append(commands, aStrangersCallPlayerTokens(""))
		commands = append(commands, aStrangersCallInteraction(aStrangersCallInteractions[2], false)...)
		for _, effect := range []string{"entry_clear", "wave_1", "wave_2", "wave_3"} {
			batch, err := missionEncounterCommands("a-strangers-call", aStrangersCallEncounters[effect], true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	default:
		return nil, fmt.Errorf("unknown Stranger encounter %q", id)
	}
	return commands, nil
}
