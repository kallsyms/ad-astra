package bap

import (
	"fmt"
	"math"
)

// These are the two authored object spawners joined to d_wall[0/1] by UUID.
// Their allocation and normalized motion are separate from the arena's F30
// hazards, which remain removed. No decoded angle curve or retail timer is
// assigned: new legs follow the client's current applied-revision endpoint.
func echoChamberBossWalls(enabled, restart bool) []storySensorCommand {
	var commands []storySensorCommand
	for index := range 2 {
		command := primarySensorCommand(echoTracker, fmt.Sprintf("o_wall[%d]", index), 4,
			ObjectInitialState{Enabled: enabled})
		command.Restart = restart
		commands = append(commands, command)
	}
	return commands
}

func echoChamberWallMotion(effect string, state map[string]any) ([]storySensorCommand, error) {
	if state["phase"] != "boss" || state["scene"] != "tracker" ||
		state["bossAdmitted"] != true || state["bossWallsAllocated"] != true ||
		state["bossWallMotionActive"] != true || state["interrupted"] == true || state["completed"] == true {
		return nil, nil
	}
	cycle, valid := state["bossCycle"].(float64)
	targets, present := state["bossWallTargets"].([]any)
	if !valid || cycle <= 0 || cycle > 1<<53-1 || math.Trunc(cycle) != cycle || !present || len(targets) != 2 {
		return nil, fmt.Errorf("invalid Echo wall episode state")
	}
	for index, target := range targets {
		value, valid := target.(float64)
		if !valid || value != 0 && value != 1 {
			return nil, fmt.Errorf("invalid Echo wall%d endpoint %v", index, target)
		}
	}
	if targets[0].(float64)+targets[1].(float64) != 1 {
		return nil, fmt.Errorf("echo wall endpoints must be complementary")
	}
	index := 0
	if effect == "boss_wall_1" {
		index = 1
	} else if effect != "boss_wall_0" {
		return nil, fmt.Errorf("unknown Echo wall motion effect %q", effect)
	}
	target, valid := targets[index].(float64)
	if !valid || target != 0 && target != 1 {
		return nil, fmt.Errorf("invalid Echo wall endpoint %v", targets[index])
	}
	return []storySensorCommand{{Role: 1, Registry: echoTracker, Family: 22,
		Name:          fmt.Sprintf("d_wall[%d]", index),
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: float32(target)}},
	}}, nil
}
