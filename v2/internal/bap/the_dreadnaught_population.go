package bap

import (
	"fmt"
)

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

// Source members/placements and AI policies are retained. Finite counts and
// event anchors are best-effort reconstruction, never objective kill quotas.
var theDreadnaughtWaves = map[string]missionEncounter{
	"caves": theDreadnaughtEncounters["infiltrate"],
	"hall-intro": {9, theDreadnaughtCores, "defend_objective", []missionEncounterGroup{
		{"intro_minion1_squad", 13, 12, []int16{3}},
	}},
	"taken-cores": theDreadnaughtEncounters["cores"],
	"hull-brawl": {1, theDreadnaughtHull, "assault_objective", []missionEncounterGroup{
		{"cabal_w1s1_squad", 2, 0, []int16{3}},
		{"cabal_w1s2_squad", 3, 1, []int16{2}},
		{"hive_w1s1_squad", 19, 12, []int16{3}},
		{"hive_w1s2_squad", 20, 13, []int16{2}},
	}},
}

var theDreadnaughtWaveOrder = []string{"caves", "hall-intro", "taken-cores", "hull-brawl"}

func theDreadnaughtWave(id string, state map[string]any, restore bool) ([]storySensorCommand, error) {
	encounter, found := theDreadnaughtWaves[id]
	waves, _ := state["populationWaves"].(map[string]any)
	scene, _ := state["scene"].(string)
	resident := map[int32]string{16: "landing", 9: "cores", 1: "hull"}
	if !found || waves[id] != true || resident[encounter.MapBubble] != scene {
		return nil, fmt.Errorf("unearned Dreadnaught wave %q", id)
	}
	clears, _ := state["optionalClears"].(map[string]any)
	groups := make([]missionEncounterGroup, 0, len(encounter.Groups))
	for _, group := range encounter.Groups {
		if clears["optional:"+group.Name] != true {
			groups = append(groups, group)
		}
	}
	encounter.Groups = groups
	commands, err := missionEncounterCommands("the-dreadnaught", encounter, false)
	if restore {
		commands = theDreadnaughtRetainPopulation(commands)
	}
	return commands, err
}

func theDreadnaughtRestorePopulation(state map[string]any, reset bool) ([]storySensorCommand, error) {
	waves, modern := state["populationWaves"].(map[string]any)
	if !modern {
		id := ""
		if state["scene"] == "landing" && state["phase"] == "infiltrate" {
			id = "infiltrate"
		}
		if state["scene"] == "cores" && state["phase"] == "cores" {
			id = "cores"
		}
		if id == "" {
			return nil, nil
		}
		commands, err := theDreadnaughtOptionalPopulation(id, state)
		if !reset {
			commands = theDreadnaughtRetainPopulation(commands)
		}
		return commands, err
	}
	var commands []storySensorCommand
	for _, id := range theDreadnaughtWaveOrder {
		encounter := theDreadnaughtWaves[id]
		scene, _ := state["scene"].(string)
		resident := map[int32]string{16: "landing", 9: "cores", 1: "hull"}
		if waves[id] != true || resident[encounter.MapBubble] != scene {
			continue
		}
		batch, err := theDreadnaughtWave(id, state, !reset)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
