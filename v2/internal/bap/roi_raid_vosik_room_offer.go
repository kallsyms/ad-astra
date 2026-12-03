package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Room template 817a470f uses graph 817a474e. This target enters its
// authored intermediate position bands. The illuminated offer and the
// lock's response to a shot still require native observation.
const roiRaidVosikRoomOfferPosition float32 = 0.3

func roiRaidVosikRoomOfferCommands(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Objective == "vosik-density-withdraw" {
		return roiRaidVosikRoomPlacements([4]bool{}), nil
	}
	vosik, _ := state["vosik"].(map[string]any)
	offer, _ := vosik["nativeDensityOffer"].(map[string]any)
	if state["phaseCleared"] == true || state["interrupted"] == true || vosik["stage"] != "density" ||
		command.DeadlineUnixMilli <= time.Now().UnixMilli() || offer["round"] != vosik["round"] ||
		offer["deadline"] != float64(command.DeadlineUnixMilli) || offer["deadline"] != vosik["densityDeadline"] {
		return nil, nil // An unprepared expired offer has no device authority.
	}
	rooms, _ := vosik["activeRooms"].([]any)
	if len(rooms) < 1 || len(rooms) > 2 {
		return nil, fmt.Errorf("vosik density offer requires one or two source rooms")
	}
	var offered [4]bool
	for _, raw := range rooms {
		index, valid := roiRaidAksisScheduleInteger(raw, 0, 3)
		if !valid || offered[index] {
			return nil, fmt.Errorf("vosik density offer references an invalid or duplicate room")
		}
		offered[index] = true
	}
	return roiRaidVosikRoomPlacements(offered), nil
}

func roiRaidVosikRoomPlacements(offered [4]bool) []storySensorCommand {
	var commands []storySensorCommand
	for room, available := range offered {
		base := fmt.Sprintf("promise_safe_house[%d]", room)
		lock := ObjectInitialState{Enabled: available}
		var target float32
		if available {
			lock.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
			target = roiRaidVosikRoomOfferPosition
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidVosikRegistry,
			Name: base + ".force_field", Family: 4, State: lock, Restart: available},
			storySensorCommand{Role: 1, Registry: roiRaidVosikRegistry,
				Name: base + ".d_force_field", Family: 22, DeviceTargets: []DeviceChannelTarget{{
					Channel: deviceControllerMotionChannel, Target: target,
				}}},
			deviceControllerMotion(roiRaidVosikRegistry, base+".d_room_light", available),
		)
	}
	return commands
}
