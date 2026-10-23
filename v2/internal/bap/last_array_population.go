package bap

import "fmt"

// The corrected July26 ordinary169 capture independently supplies these finite
// demands and routing pairs. The scanner's selector/attachment words each carry
// the schema's +1 bias; these are their typed values, checked against installed
// AI policy rows. The grouping into finite all-clear stages is reconstruction.
var lastArrayEncounters = map[string]missionEncounter{
	"station": {9, lastArrayRoom, "obj_dome_c_m4_fallen", []missionEncounterGroup{
		{"sq_fallen_controlentrance01", 21, 18, []int16{3, 2}},
		{"sq_fallen_controlentrance_shanks", 19, 17, []int16{4}},
		{"sq_fallen_controlentrance_guards", 18, 20, []int16{1, 1}},
	}},
	"wave_1": {9, lastArrayRoom, "obj_dome_c_m4_hive", []missionEncounterGroup{
		{"sq_hive_assault_thrall_first1", 1, 0, []int16{3}},
		{"sq_hive_assault_thrall_first2", 1, 0, []int16{3}},
		{"sq_hive_assault_heavy01a", 8, 5, []int16{1}},
	}},
	"wave_2": {9, lastArrayRoom, "obj_dome_c_m4_hive", []missionEncounterGroup{
		{"sq_hive_assault_trooper02a", 7, 4, []int16{2}},
		{"sq_hive_assault_trooper02b", 7, 4, []int16{2}},
		{"sq_hive_assault_heavy02a", 4, 3, []int16{1}},
	}},
	"wave_3": {9, lastArrayRoom, "obj_dome_c_m4_hive", []missionEncounterGroup{
		{"sq_hive_assault_trooper03a", 10, 6, []int16{2}},
		{"sq_hive_assault_trooper03b", 10, 6, []int16{2}},
		{"sq_hive_assault_trooper03c", 10, 6, []int16{2}},
		{"sq_hive_assault_heavy03a", 3, 1, []int16{1}},
	}},
}

// Original constructor16922 and its replay17715 precede the monitor releases.
// Each route cohort is finite and optional; only the earned station group is
// a console gate. Native cumulative pressure refills are not copied as timers.
var lastArrayRouteEncounters = map[string]missionEncounter{
	"corridor": {9, lastArrayRoom, "obj_dome_c_m4_fallen", []missionEncounterGroup{
		{"sq_fallen_corridor01a", 3, 1, []int16{2}},
		{"sq_fallen_corridor01b", 5, 2, []int16{1, 1}},
		{"sq_fallen_corridor02a", 10, 6, []int16{2}},
		{"sq_fallen_corridor02b", 9, 7, []int16{1, 1}},
	}},
	"corridor-ambush": {9, lastArrayRoom, "obj_dome_c_m4_fallen", []missionEncounterGroup{
		{"sq_fallen_corridor01d", 7, 4, []int16{2}},
	}},
	"outdoor": {9, lastArrayRoom, "obj_dome_c_m4_fallen", []missionEncounterGroup{
		{"sq_fallen_landing01", 16, 12, []int16{3, 1}},
		{"sq_fallen_flank01", 15, 13, []int16{2, 1}},
		{"sq_fallen_raised01", 14, 11, []int16{1, 1}},
	}},
}

var lastArrayPressureEncounter = missionEncounter{9, lastArrayRoom, "obj_dome_c_m4_hive", []missionEncounterGroup{
	{"sq_hive_assault_thrall[0]", 1, 0, []int16{2, 2}},
}}

var lastArrayAdditionalSquads = map[string]bool{
	"sq_fallen_controlentrance_shanks": true,
	"sq_hive_assault_thrall_first2":    true,
	"sq_hive_assault_trooper02b":       true,
	"sq_hive_assault_trooper03b":       true,
	"sq_hive_assault_trooper03c":       true,
}

func lastArrayAdditionalPopulation(state map[string]any) ([]storySensorCommand, error) {
	cleared, _ := state["routeClears"].(map[string]any)
	stages, _ := state["defenseExtraStages"].(map[string]any)
	var commands []storySensorCommand
	for _, stage := range []string{"station", "wave_1", "wave_2", "wave_3"} {
		if stage == "station" && state["stationReleased"] != true || stage != "station" && stages[stage] != true {
			continue
		}
		encounter := lastArrayEncounters[stage]
		var extras []missionEncounterGroup
		for _, group := range encounter.Groups {
			if lastArrayAdditionalSquads[group.Name] {
				extras = append(extras, group)
			}
		}
		encounter.Groups = extras
		batch, err := lastArrayRetainedPopulation(encounter, cleared)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func lastArrayRetainedPopulation(encounter missionEncounter, cleared map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		cohort := encounter
		cohort.Groups = []missionEncounterGroup{group}
		retired := cleared[group.Name] == true
		batch, err := missionEncounterCommands("last-array", cohort, retired)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			if batch[index].Family == 1 && !retired {
				batch[index].Role = 1
				batch[index].Restart = false
				batch[index].ResumeAllocation = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

// The ordinary Lunar upper skirmish is described before Skywatch recovery.
// Its seven controllers and normal candidate categories are installed source.
// One occurrence per category and row0 routing within each faction's local
// firing areas are reconstruction; neither side becomes a mission kill gate.
var lastArrayLunarEncounters = []missionEncounter{
	{8, lastArrayUpper, "obj_dome_a_hive_m4", []missionEncounterGroup{
		{"sq_hive_upper01", 4, 0, []int16{1}},
		{"sq_hive_upper02", 4, 0, []int16{1}},
		{"sq_hive_upper03", 4, 0, []int16{1}},
	}},
	{8, lastArrayUpper, "obj_dome_a_fallen_m4", []missionEncounterGroup{
		{"sq_fallen_upper_front01", 4, 0, []int16{1}},
		{"sq_fallen_upper_back01", 4, 0, []int16{1}},
		{"sq_fallen_upper_sniper01", 4, 0, []int16{1}},
		{"sq_fallen_upper_anchors01", 4, 0, []int16{1, 1}},
	}},
}

func lastArrayPopulation(id string) ([]storySensorCommand, error) {
	return lastArrayPopulationForState(id, nil)
}

func lastArrayPopulationForState(id string, state map[string]any) ([]storySensorCommand, error) {
	if id == "defense-extra" {
		return lastArrayAdditionalPopulation(state)
	}
	if id == "route" {
		released, _ := state["routeReleased"].(map[string]any)
		cleared, _ := state["routeClears"].(map[string]any)
		var commands []storySensorCommand
		for _, stage := range []string{"corridor", "corridor-ambush", "outdoor"} {
			if released[stage] != true {
				continue
			}
			batch, err := lastArrayRetainedPopulation(lastArrayRouteEncounters[stage], cleared)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return commands, nil
	}
	if id == "assault-pressure" {
		cleared, _ := state["routeClears"].(map[string]any)
		return lastArrayRetainedPopulation(lastArrayPressureEncounter, cleared)
	}
	if id == "lunar-skirmish" {
		if state["scene"] != "lunar_upper" || state["ready"] != true || state["lunarReleased"] != true || state["completed"] == true {
			return nil, nil
		}
		cleared, _ := state["optionalClears"].(map[string]any)
		var commands []storySensorCommand
		for _, encounter := range lastArrayLunarEncounters {
			for _, group := range encounter.Groups {
				cohort := encounter
				cohort.Groups = []missionEncounterGroup{group}
				batch, err := missionEncounterCommands("last-array", cohort, cleared[group.Name] == true)
				if err != nil {
					return nil, err
				}
				commands = append(commands, batch...)
			}
		}
		return commands, nil
	}
	if encounter, ok := lastArrayEncounters[id]; ok {
		cleared, _ := state["currentClears"].(map[string]any)
		routeClears, _ := state["routeClears"].(map[string]any)
		retainedClears := make(map[string]any, len(cleared)+len(routeClears))
		for name, value := range cleared {
			retainedClears[name] = value
		}
		for name, value := range routeClears {
			retainedClears[name] = value
		}
		commands, err := lastArrayRetainedPopulation(encounter, retainedClears)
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
