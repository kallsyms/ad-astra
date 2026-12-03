package bap

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidAksisTargetCommand(name string) (int, uint8, bool) {
	encoded, found := strings.CutPrefix(name, "aksis-containment-targets-")
	if !found {
		return 0, 0, false
	}
	roundText, maskText, found := strings.Cut(encoded, "-")
	round, roundErr := strconv.Atoi(roundText)
	mask, maskErr := strconv.Atoi(maskText)
	valid := found && roundErr == nil && maskErr == nil && round >= 0 && round < 3 && mask >= 0 && mask < 128 &&
		roundText == strconv.Itoa(round) && maskText == strconv.Itoa(mask)
	if valid {
		valid = bits.OnesCount(uint(mask)) <= []int{2, 3, 7}[round]
	}
	return round, uint8(mask), valid
}

// The installed map9 c51f1499 pairs are F4:41,43,...53 and F22:42,44,...54.
// Target selection changes only authority and the paired device channel. It
// supplies no hit, bound death, charge consumption or containment progress.
func roiRaidAksisVentPairCommands(mask uint8, restart bool) []storySensorCommand {
	var commands []storySensorCommand
	for vent := range 7 {
		enabled := mask&(1<<vent) != 0
		state := ObjectInitialState{Enabled: enabled}
		if enabled {
			state.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
		}
		object := primarySensorCommand(roiRaidGuardRegistry,
			fmt.Sprintf("exhaust_vent_controller.exhaust_vent[%d].o_exhaust_vent", vent), 4,
			state)
		object.Restart = restart
		commands = append(commands, object)
		target := float32(0)
		if enabled {
			// Selection uses the normalized endpoint as reconstruction policy.
			// Source proves this exact physical binding and motion channel;
			// endpoint polarity still needs an ordinary native observation.
			target = 1
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidGuardRegistry,
			Name: fmt.Sprintf("exhaust_vent_controller.exhaust_vent[%d].d_exhaust_vent", vent), Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}})
	}
	return commands
}

func roiRaidAksisContainmentVentCommands(state map[string]any, retire, restart bool) ([]storySensorCommand, error) {
	var mask uint8
	if !retire {
		value, _ := state["containment"].(map[string]any)
		round, ok := value["round"].(float64)
		if !ok || round < 0 || round > 3 || round != float64(int(round)) {
			return nil, fmt.Errorf("aksis vent projection lacks its containment round")
		}
		if raw, present := value["targets"]; present {
			targets, ok := raw.([]any)
			if !ok || round >= 3 || len(targets) != []int{2, 3, 7}[int(round)] {
				return nil, fmt.Errorf("aksis vent projection lacks its exact target set")
			}
			nodes, _ := value["nodes"].(map[string]any)
			var selected uint8
			for _, raw := range targets {
				vent, ok := raw.(float64)
				if !ok || vent < 0 || vent > 6 || vent != float64(int(vent)) || selected&(1<<int(vent)) != 0 {
					return nil, fmt.Errorf("aksis vent projection contains an invalid target")
				}
				selected |= 1 << int(vent)
				if nodes["id:"+strconv.Itoa(int(vent))] != true {
					mask |= 1 << int(vent)
				}
			}
		}
	}
	return roiRaidAksisVentPairCommands(mask, restart || retire), nil
}

func roiRaidAksisTargetCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "aksis-containment-targets-") {
		return nil, false, nil
	}
	round, mask, valid := roiRaidAksisTargetCommand(command.Objective)
	if !valid || state["phase"] != "guard" {
		return nil, true, fmt.Errorf("aksis target command has an invalid round, mask or phase")
	}
	// A full target set starts a new round and its actual target allocations.
	// Removing an already consumed target preserves the remaining allocations.
	restart := bits.OnesCount8(mask) == []int{2, 3, 7}[round]
	return roiRaidAksisVentPairCommands(mask, restart), true, nil
}
