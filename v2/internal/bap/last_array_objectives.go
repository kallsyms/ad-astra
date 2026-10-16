package bap

import "fmt"

func lastArrayPlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	for _, interaction := range lastArrayInteractions {
		if interaction.ID == id {
			tokens = append(tokens, interaction.Token)
		}
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

func lastArrayObjective(id string) ([]storySensorCommand, error) {
	type presentation struct {
		ID, Name string
		Phase    int32
		Point    int16
		Bubble   int32
		Position [3]float32
	}
	// These are exact authored HUD points, never player landing coordinates.
	objectives := []presentation{
		{"reach_ghosts", "cosmo_m4_phase00_array.obj_m4_o1a._player_objective", 0, 45, 0, [3]float32{-643.72656, -443.99512, 71.62553}},
		{"recover_ghosts", "cosmo_m4_phase00_array.obj_m4_o1b._player_objective", 0, 25, 0, [3]float32{-648.2992, -448.6071, 75.471016}},
		{"station", "cosmo_m4_phase01_dome_c.obj_m4_o2._player_objective", 1, 32, 9, [3]float32{-604.2914, -326.471, 82.45741}},
		{"defense", "cosmo_m4_phase02_dome_c.obj_m4_o3a._player_objective", 2, 40, 9, [3]float32{-631.6556, -291.8604, 82.81008}},
		{"defense_end", "cosmo_m4_phase02_dome_c.obj_m4_o3b._player_objective", 2, 40, 9, [3]float32{-631.6556, -291.8604, 82.81008}},
		{"finish", "cosmo_m4_phase_end.obj_m4_finish._player_objective", 3, 36, 9, [3]float32{-604.2924, -326.47192, 82.468414}},
	}
	found := false
	var commands []storySensorCommand
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			found = true
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{lastArrayMission, 44, objective.Point}, MapBubble: objective.Bubble, Position: objective.Position})
			commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
				State: lastArrayLifetime(objective.Phase)})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: lastArrayMission, Name: objective.Name, Family: 32, State: state})
	}
	if !found {
		return nil, fmt.Errorf("unknown Last Array objective %q", id)
	}
	return append(commands, lastArrayPlayerTokens("")), nil
}
