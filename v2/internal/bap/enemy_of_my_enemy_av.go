package bap

import (
	"fmt"
	"strings"
)

// These are complete source choice masks, with reconstructed event anchors.
// The native selector owns descriptor continuity, State and quantization.
// Several later choices share media; no waveform uniquely identifies a row.
var enemyOfMyEnemyMusicMasks = map[string]uint32{
	"stopped": 0, "arrival": 1, "ship-battle": 2, "hold": 4, "wall-transition": 8,
	"mausoleum": 16, "statues": 32, "rupture-battle": 64, "ending": 128,
}

func enemyOfMyEnemyMusicEffect(id string) ([]storySensorCommand, bool, error) {
	if !strings.HasPrefix(id, "music/") {
		return nil, false, nil
	}
	mask, found := enemyOfMyEnemyMusicMasks[strings.TrimPrefix(id, "music/")]
	if !found {
		return nil, true, fmt.Errorf("unknown Enemy music stage %q", id)
	}
	command, err := primaryMusicCommand(enemyOfMyEnemyMission, "_music_score_omen", mask)
	return []storySensorCommand{command}, true, err
}

func enemyOfMyEnemyAVBindings(scene string) []authoredStrikeBinding {
	var bindings []authoredStrikeBinding
	for _, id := range enemyOfMyEnemyWaveOrder {
		encounter := enemyOfMyEnemyWaves[id]
		if enemyOfMyEnemySceneForMap(encounter.MapBubble) != scene {
			continue
		}
		for _, group := range encounter.Groups {
			bindings = append(bindings, authoredStrikeBinding{ID: "optional:" + group.Name,
				Registry: encounter.Registry, Name: group.Name, Family: 1})
		}
	}
	rows := map[string][]authoredStrikeBinding{
		"hull": {{ID: "ship-approach", Registry: enemyOfMyEnemyMission, Family: 29, Name: "goto_hold_phase.pt_approach_cabal_ship_sequence"}},
		"hold": {
			{ID: "hold-floor", Registry: enemyOfMyEnemyHold, Family: 29, Name: "pt_first_room_floor_fodder_advance_trigger"},
			{ID: "hold-catwalk", Registry: enemyOfMyEnemyHold, Family: 29, Name: "pt_mid_room_spawn_catwalk_anchor_trigger"},
			{ID: "terminal-fight", Registry: enemyOfMyEnemyHold, Family: 29, Name: "pt_start_terminal_fight_trigger"},
			{ID: "terminal-psions", Registry: enemyOfMyEnemyHold, Family: 29, Name: "pt_spawn_terminal_psions_trigger"},
			{ID: "wall-transition", Registry: enemyOfMyEnemyMission, Family: 29, Name: "goto_wall_phase.pt_start_wall_transition_music"},
		},
		"mausoleum": {
			{ID: "statue-near", Registry: enemyOfMyEnemyMission, Family: 29, Name: "activate_rupture_phase.pt_scan_first_statue"},
			{ID: "contain-gate", Registry: enemyOfMyEnemyMission, Family: 29, Name: "contain_rupture_phase.pt_gate"},
			{ID: "contain-enter-gate", Registry: enemyOfMyEnemyMission, Family: 29, Name: "contain_rupture_phase.pt_enter_gate"},
		},
	}
	return append(bindings, rows[scene]...)
}

func enemyOfMyEnemySceneForMap(mapID int32) string {
	return map[int32]string{1: "hull", 12: "hold", 19: "mausoleum"}[mapID]
}

func enemyOfMyEnemyRetainPopulation(commands []storySensorCommand) []storySensorCommand {
	for index := range commands {
		command := &commands[index]
		command.Restart = false
		switch state := command.State.(type) {
		case SquadSensorState:
			active := command.Name == "_sq_echo"
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					active = active || count > 0
				}
			}
			command.ResumeAllocation = active
		case ActorSensorState:
			command.ResumeAllocation = state.Enabled
		}
	}
	return commands
}

// Member categories, placements and available policy rows are installed.
// Finite counts and the chosen route rows are best-effort reconstruction.
// Optional cohorts never become substitute deaths for the mission gates.
var enemyOfMyEnemyWaves = map[string]missionEncounter{
	"hull-hive": {1, enemyOfMyEnemyHull, "_objective_hive", []missionEncounterGroup{
		{"sq_hive_initial_center_left", 1, 0, []int16{2}},
		{"sq_hive_initial_center_right", 2, 1, []int16{2, 1}},
	}},
	"hull-reinforcements": {1, enemyOfMyEnemyHull, "_objective_cabal", []missionEncounterGroup{
		{"sq_cabal_miniboss", 1, 0, []int16{1}},
		{"sq_cabal_advance_fodder_left", 5, 4, []int16{2, 1}},
		{"sq_cabal_advance_fodder_right", 6, 5, []int16{2, 1}},
	}},
	"hold-front": {12, enemyOfMyEnemyHold, "_obj_cabal", []missionEncounterGroup{
		{"_sq_front_room_nook_fodder", 3, 2, []int16{2}},
	}},
	"hold-floor": {12, enemyOfMyEnemyHold, "_obj_cabal", []missionEncounterGroup{
		{"_sq_mid_room_under_catwalk_fodder", 4, 3, []int16{2}},
	}},
	"hold-catwalk": {12, enemyOfMyEnemyHold, "_obj_cabal", []missionEncounterGroup{
		{"_sq_mid_room_catwalk_legionary", 5, 4, []int16{2}},
	}},
	"terminal-psions": {12, enemyOfMyEnemyHold, "_obj_cabal", []missionEncounterGroup{
		{"_sq_final_room_terminal_psions", 8, 7, []int16{3}},
	}},
	"mausoleum-battle": {19, enemyOfMyEnemyWall, "_obj_cabal_rocksteady_transformation", []missionEncounterGroup{
		{"_sq_rocksteady_fodder_front", 6, 5, []int16{2}},
		{"_sq_rocksteady_fodder_rear", 9, 8, []int16{2}},
	}},
	"mausoleum-taken": {19, enemyOfMyEnemyWall, "_obj_hive_rocksteady_transformation", []missionEncounterGroup{
		{"_sq_hive_range_vs_rocksteady_a", 2, 1, []int16{2}},
		{"_sq_hive_range_vs_rocksteady_b", 3, 2, []int16{2}},
	}},
}

var enemyOfMyEnemyWaveOrder = []string{"hull-hive", "hull-reinforcements", "hold-front", "hold-floor", "hold-catwalk", "terminal-psions", "mausoleum-battle", "mausoleum-taken"}

func enemyOfMyEnemyWave(id string, state map[string]any, restore bool) ([]storySensorCommand, error) {
	encounter, found := enemyOfMyEnemyWaves[id]
	waves, _ := state["populationWaves"].(map[string]any)
	if !found || waves[id] != true || state["scene"] != enemyOfMyEnemySceneForMap(encounter.MapBubble) {
		return nil, fmt.Errorf("unearned Enemy wave %q", id)
	}
	clears, _ := state["clearedOptional"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		one := encounter
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("enemy-of-my-enemy", one, clears["optional:"+group.Name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	if restore {
		commands = enemyOfMyEnemyRetainPopulation(commands)
	}
	return commands, nil
}

func enemyOfMyEnemyRestoreWaves(state map[string]any, reset bool) ([]storySensorCommand, error) {
	waves, _ := state["populationWaves"].(map[string]any)
	var commands []storySensorCommand
	for _, id := range enemyOfMyEnemyWaveOrder {
		encounter := enemyOfMyEnemyWaves[id]
		if waves[id] != true || state["scene"] != enemyOfMyEnemySceneForMap(encounter.MapBubble) {
			continue
		}
		batch, err := enemyOfMyEnemyWave(id, state, !reset)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
