package bap

import "fmt"

func roiStrikeObjective(id string, state map[string]any) ([]storySensorCommand, error) {
	objectives := []string{
		"phase_gotobunker.pobj_gotobunker", "phase_hubbunker.pobj_hubbunker", "phase_hubbunker.pobj_gotomidboss",
		"phase_midboss.pobj_midboss_fallen", "phase_midboss.pobj_midboss_hive", "phase_gotosilo.pobj_gotosilo_fallen",
		"phase_gotosilo.pobj_gotosilo_hive", "phase_hubsilo.pobj_hubsilo", "phase_gotoboss.pobj_gotoboss",
		"phase_boss.pobj_scanogre", "phase_boss.pobj_killboss",
	}
	indices := map[string]int{"approach": 0, "bunker-nodes": 1, "midboss": 3, "silos": 5, "silo-nodes": 7, "boss-room": 8, "scan": 9, "kovik": 10}
	index, ok := indices[id]
	if !ok {
		return nil, fmt.Errorf("unknown Wretched Eye objective %s", id)
	}
	var commands []storySensorCommand
	for _, name := range objectives {
		commands = append(commands, primarySensorCommand(roiStrikeMission, name, 32, initialPlayerObjectiveState()))
	}
	active := initialPlayerObjectiveState()
	active.Phase = 3
	nodes, _ := state["nodes"].(map[string]any)
	var points []ObjectiveWaypoint
	if id == "bunker-nodes" || id == "silo-nodes" {
		completed := int32(0)
		for _, node := range roiStrikeNodes {
			if (id == "bunker-nodes") != (node.Scene == "bunker") {
				continue
			}
			if nodes[node.Letter] == true {
				completed++
				continue
			}
			if node.Scene == "bunker" && node.Letter != "a" && state["outerOpen"] != true {
				continue
			}
			bubble := int32(4)
			if node.Scene == "silos" {
				bubble = 16
			}
			points = append(points, ObjectiveWaypoint{Kind: 3, MapBubble: bubble, Position: node.Position,
				Source: nullSensorReference(), Target: SensorReference{node.Registry, 4, node.Index}})
		}
		active.Completed, active.Required = resourcePointer(completed), resourcePointer(int32(3))
	}
	active.Waypoints = objectiveWaypoints(points...)
	commands = append(commands, primarySensorCommand(roiStrikeMission, objectives[index], 32, active))
	phase := map[string]int32{"approach": 0, "bunker-nodes": 1, "midboss": 2, "silos": 3, "silo-nodes": 4, "boss-room": 5, "scan": 6, "kovik": 6}[id]
	commands = append(commands, primarySensorCommand(roiStrikeCommon, "lifetime", 16, roiStrikeLifetime(phase)))
	return commands, nil
}
