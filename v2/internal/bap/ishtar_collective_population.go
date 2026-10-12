package bap

import "fmt"

// Installed candidate identities and valid selector/attachment pairs are facts.
// Their group assignment, finite counts and three-wave order reconstruct the
// ordinary guide. No retail demand count or fourth-wave requirement is claimed.
var ishtarCollectiveEncounters = map[string]missionEncounter{
	"clear_site": {21, ishtarCampus, "obj_southern_tides_m02", []missionEncounterGroup{
		{"sq_fallen01", 2, 0, []int16{2, 1}},
		{"sq_fallen02", 4, 1, []int16{1, 1}},
		{"sq_fallen06", 3, 2, []int16{1, 1}},
	}},
	"wave_1": {21, ishtarCampus, "obj_southern_tides_m02", []missionEncounterGroup{
		{"sq_wave1_v1", 6, 3, []int16{2}},
		{"sq_wave1_v3", 5, 4, []int16{3}},
	}},
	"wave_2": {21, ishtarCampus, "obj_southern_tides_m02", []missionEncounterGroup{
		{"sq_wave2_v3", 9, 5, []int16{3}},
		{"sq_wave2_v6", 8, 6, []int16{2}},
	}},
	"wave_3": {21, ishtarCampus, "obj_southern_tides_m02", []missionEncounterGroup{
		{"sq_wave3_v1", 7, 7, []int16{2}},
		{"sq_wave3_v3", 10, 8, []int16{2}},
	}},
}

var ishtarCollectiveCyclops = missionEncounter{10, ishtarCliffs, "vex_dropship_m2_cyclops._objective", []missionEncounterGroup{
	{"vex_dropship_m2_cyclops._squad[0]", 1, 0, []int16{1}},
}}

var ishtarCollectiveSupport = missionEncounter{10, ishtarCliffs, "vex_dropship_m2_second_wave._objective", []missionEncounterGroup{
	{"vex_dropship_m2_second_wave._squad[0]", 2, 1, []int16{3}},
}}

func ishtarCollectivePublicPopulation(encounter missionEncounter, retire bool) ([]storySensorCommand, error) {
	commands, err := missionEncounterCommands("ishtar-collective", encounter, retire)
	if err != nil {
		return nil, err
	}
	for index := range commands {
		commands[index].Role = 2
	}
	return commands, nil
}

func ishtarCollectivePopulation(id string) ([]storySensorCommand, error) {
	if encounter, ok := ishtarCollectiveEncounters[id]; ok {
		commands, err := missionEncounterCommands("ishtar-collective", encounter, false)
		if err != nil {
			return nil, err
		}
		return append(ishtarCollectiveAnalyze(false), commands...), nil
	}
	switch id {
	case "cyclops":
		commands := []storySensorCommand{ishtarCollectiveLoot(true)}
		for _, encounter := range []missionEncounter{ishtarCollectiveCyclops, ishtarCollectiveSupport} {
			batch, err := ishtarCollectivePublicPopulation(encounter, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return commands, nil
	case "collect_core":
		// Retained enable lets the real authored death/drop callback complete.
		return []storySensorCommand{ishtarCollectiveLoot(true)}, nil
	case "campus":
		return []storySensorCommand{ishtarCollectiveLoot(false), ishtarCollectivePlayerTokens("")}, nil
	case "analyze":
		commands := ishtarCollectiveAnalyze(true)
		return append(commands, ishtarCollectivePlayerTokens(id)), nil
	case "return_ghost", "finished":
		commands := ishtarCollectiveAnalyze(false)
		commands = append(commands, ishtarCollectivePlayerTokens(""), ishtarCollectiveLoot(false),
			ishtarCollectiveReturnTrigger(id == "return_ghost"))
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Ishtar encounter %q", id)
	}
}
