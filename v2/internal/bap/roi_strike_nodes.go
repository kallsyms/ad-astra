package bap

import "fmt"

type roiStrikeNode struct {
	Letter, Scene, Name string
	Registry            uint32
	Index               int16
	Position            [3]float32
}

// The six named groups each supply three authored locations. The ordinary
// reconstruction selects location0 from every group. These are actual object
// placements, not a count of alternatives or inferred safe player floor.
var roiStrikeNodes = []roiStrikeNode{
	{"a", "bunker", "nanite_colony_a[0].o_siva_tendril_cloud", roiStrikeBunker, 107, [3]float32{257.90683, 177.51714, -0.200419}},
	{"b", "bunker", "nanite_colony_b[0].o_siva_tendril_cloud", roiStrikeBunker, 110, [3]float32{94.7848, 109.805115, 4.635713}},
	{"c", "bunker", "nanite_colony_c[0].o_siva_tendril_cloud", roiStrikeBunker, 113, [3]float32{77.74298, 203.52087, 10.852738}},
	{"d", "silos", "nanite_colony_d[0].o_siva_tendril_cloud", roiStrikeSilos, 113, [3]float32{-35.595604, 269.76395, -17.571613}},
	{"e", "silos", "nanite_colony_e[0].o_siva_tendril_cloud", roiStrikeSilos, 116, [3]float32{-45.358, 298.47177, -29.744976}},
	{"f", "silos", "nanite_colony_f[0].o_siva_tendril_cloud", roiStrikeSilos, 119, [3]float32{74.69955, 375.6356, -39.698788}},
}

func roiStrikeInitialDoor() DeviceControllerState {
	return DeviceControllerState{Channels: [3]DeviceControllerChannel{
		{Revision: 1}, {Target: 1, Revision: 1}, {},
	}}
}

func roiStrikeNodeCommands(scene string, state map[string]any) []storySensorCommand {
	nodes, _ := state["nodes"].(map[string]any)
	var commands []storySensorCommand
	for _, node := range roiStrikeNodes {
		if node.Scene != scene {
			continue
		}
		enabled := nodes[node.Letter] != true
		if scene == "bunker" && node.Letter != "a" && state["outerOpen"] != true {
			enabled = false
		}
		commands = append(commands, primarySensorCommand(node.Registry, node.Name, 4,
			ObjectInitialState{Enabled: enabled, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}))
	}
	return commands
}

// Native F4 retains an unchanged live getter across a player respawn. Start a
// new allocation only for the current encounter's uncredited active nodes, so
// the new player life must observe its own positive before any removal counts.
func roiStrikeRearmNodes(scene string, state map[string]any) []storySensorCommand {
	commands := roiStrikeNodeCommands(scene, state)
	for index := range commands {
		commands[index].Restart = commands[index].State.(ObjectInitialState).Enabled
	}
	return commands
}

func roiStrikeRestoreBunker(state map[string]any) ([]storySensorCommand, error) {
	commands := roiStrikeNodeCommands("bunker", state)
	nodes, _ := state["nodes"].(map[string]any)
	// The inner door guards the Captain's room. Earned bunker nodes open it
	// so the player can reach the Captain and earn the next objective.
	innerOpen := state["bunkerComplete"] == true ||
		(nodes["a"] == true && nodes["b"] == true && nodes["c"] == true)
	commands = append(commands,
		deviceControllerMotion(roiStrikeBunker, "d_bunker_door_outer", state["outerOpen"] == true),
		deviceControllerMotion(roiStrikeBunker, "d_bunker_door_inner", innerOpen))
	return commands, nil
}

func roiStrikeRestoreSilos(state map[string]any) ([]storySensorCommand, error) {
	nodes, _ := state["nodes"].(map[string]any)
	opened := nodes["d"] == true && nodes["e"] == true && nodes["f"] == true
	commands := roiStrikeNodeCommands("silos", state)
	// Both side routes stay traversable while locating the nodes. The final
	// barrier remains earned. Endpoint polarity awaits native qualification.
	for _, prefix := range []string{"alpha", "bravo"} {
		for index := 1; index <= 6; index++ {
			commands = append(commands, deviceControllerMotion(roiStrikeSilos, fmt.Sprintf("d_door_%s_%d", prefix, index), true))
		}
	}
	for index := 1; index <= 4; index++ {
		commands = append(commands, deviceControllerMotion(roiStrikeSilos, fmt.Sprintf("d_door_omega_%d", index), opened))
	}
	commands = append(commands,
		deviceControllerMotion(roiStrikeSilos, "d_final_panel", opened),
		primarySensorCommand(roiStrikeSilos, "o_scanogre", 4, initialIntrinsicInteraction(false)),
		primarySensorCommand(roiStrikeMission, "phase_gotoboss.pm_bossroom", 28, PlayerMonitorState{Filter: nullSensorReference()}))
	return commands, nil
}
