package bap

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Source8179ee6b/c/d bind these three F22 controllers to world instances of
// template817e83b1 by their complete instance identities. The station F4s are
// different spark anchors; their first two indices have a different order.
// See roi-raid-foundry-station-source-v2.json.gz.
var roiRaidFoundryStationDevices = [...]string{"d_station0", "d_station1", "d_station2"}

func roiRaidFoundryStationResultID(use string) string { return "roi/foundry/station-result/" + use }

func roiRaidFoundryStationPosition(station, quarter int) storySensorCommand {
	// Four genuine maximum-voltage deliveries fill a spinner in retail.
	// Mapping that policy to normalized device_position is reconstruction;
	// native application/appearance must be verified separately from credit.
	return storySensorCommand{Role: 1, Registry: roiRaidFoundryRegistry,
		Name: roiRaidFoundryStationDevices[station], Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel,
			Target: float32(quarter) / 4}}}
}

func roiRaidFoundryStationResetCommands() []storySensorCommand {
	commands := make([]storySensorCommand, 0, len(roiRaidFoundryStationDevices))
	for station := range roiRaidFoundryStationDevices {
		commands = append(commands, roiRaidFoundryStationPosition(station, 0))
	}
	return commands
}

func roiRaidFoundryStationPositionCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type == "encounter.activate" && command.Objective == "foundry-charges" {
		if state["phase"] != "foundry" {
			return nil, true, fmt.Errorf("foundry charge command is outside its scene")
		}
		// The durable policy command declares all three spinners full. Their
		// existing world components emit the actual charge817ebbfa at position1;
		// the installed event graph and isolated native asset trial qualify this
		// path. Reuse the real device outputs, retaining each channel's revision.
		// No F4 allocation, carried owner or impact is synthesized here.
		commands := make([]storySensorCommand, 0, len(roiRaidFoundryStationDevices))
		for station := range roiRaidFoundryStationDevices {
			commands = append(commands, roiRaidFoundryStationPosition(station, 4))
		}
		return commands, true, nil
	}
	const prefix = "foundry-station-"
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, prefix) {
		return nil, false, nil
	}
	fields := strings.Split(strings.TrimPrefix(command.Objective, prefix), "-")
	if len(fields) != 2 {
		return nil, true, fmt.Errorf("invalid foundry station position")
	}
	station, stationErr := strconv.Atoi(fields[0])
	quarter, quarterErr := strconv.Atoi(fields[1])
	if stationErr != nil || quarterErr != nil || station < 0 || station >= 3 || quarter < 0 || quarter > 4 ||
		fmt.Sprintf("%d-%d", station, quarter) != strings.Join(fields, "-") {
		return nil, true, fmt.Errorf("invalid foundry station position")
	}
	if state["phase"] != "foundry" {
		return nil, true, fmt.Errorf("foundry station command is outside its scene")
	}
	// The immutable command carries the earned absolute quarter. A delayed
	// command cannot reinterpret a newer counter; projectROIRaid reuses an
	// already frozen whole-write plan before invoking this callback.
	commands := []storySensorCommand{roiRaidFoundryStationPosition(station, quarter)}
	foundry, _ := state["foundry"].(map[string]any)
	start, _ := foundry["bossStart"].(map[string]any)
	use, _ := start["use"].(string)
	// Station motion is the first command emitted by the exact native use
	// result. Later quarters, including after a spinner was drained, cannot
	// attach a new actor allocation to their own motion command.
	if use != "" && quarter > 0 && start["station"] == float64(station) && start["quarter"] == float64(quarter) &&
		command.ID == roiRaidFoundryStationResultID(use)+"/0" {
		scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
		if err != nil {
			return nil, true, err
		}
		boss, err := roiRaidFoundryBossCommands(scene, "obj_machine", true, false)
		if err != nil {
			return nil, true, err
		}
		for i := range boss {
			boss[i].ResumeAllocation = true
		}
		commands = append(commands, boss...)
	}
	return commands, true, nil
}
