package bap

import "fmt"

// The exact member categories and AI routes are installed. These small finite
// travel populations are reconstruction and never substitute for core deaths.
var theDreadnaughtEncounters = map[string]missionEncounter{
	"infiltrate": {16, theDreadnaughtLanding, "infiltrate_objective", []missionEncounterGroup{
		{"cave1_h1_squad", 1, 0, []int16{3}},
		{"cave2_h1_squad", 2, 1, []int16{3}},
		{"cave3_h1_squad", 3, 2, []int16{3, 1}},
	}},
	"cores": {9, theDreadnaughtCores, "defend_objective", []missionEncounterGroup{
		{"breech_minion1_squad", 1, 0, []int16{3}},
		{"passage_minion1_squad", 5, 4, []int16{3}},
		{"wall_minion1_squad", 9, 8, []int16{3}},
	}},
}

func theDreadnaughtOptionalPopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	encounter, found := theDreadnaughtEncounters[id]
	if !found {
		return nil, fmt.Errorf("unknown Dreadnaught optional population %q", id)
	}
	// Ordinary observation replacement retains completed optional quotas. They
	// are not replayed after a fresh scene constructor invalidates observations.
	clears, _ := state["optionalClears"].(map[string]any)
	groups := make([]missionEncounterGroup, 0, len(encounter.Groups))
	for _, group := range encounter.Groups {
		if clears["optional:"+group.Name] != true {
			groups = append(groups, group)
		}
	}
	encounter.Groups = groups
	return missionEncounterCommands("the-dreadnaught", encounter, false)
}
