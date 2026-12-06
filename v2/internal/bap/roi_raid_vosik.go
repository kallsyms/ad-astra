package bap

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The installed 817a4757 visual graph starts on position >=.99.
// The 817a475c damageable graph provides .2/.6 long and .4/.8 short
// timed profiles. Select a short profile that covers the current monitor
// window. The actual F4 bound-object life remains the death authority.
const roiRaidVosikShortMonitorProfile float32 = 0.4

func roiRaidVosikMonitorName(index int, damageable bool) string {
	suffix := "countdown_monitor_1"
	if damageable {
		suffix = "countdown_monitor_damageable_1"
	}
	return fmt.Sprintf("promise_nest_boss_monitor[%d].%s", index, suffix)
}

func roiRaidVosikMonitorEffect(name string) (int, bool) {
	suffix, found := strings.CutPrefix(name, "vosik-monitor-")
	if !found {
		return -1, false
	}
	index, err := strconv.Atoi(suffix)
	if err != nil || index < 0 || index >= 15 || suffix != strconv.Itoa(index) {
		return -1, false
	}
	return index, true
}

func roiRaidVosikDispenserResetCommands() []storySensorCommand {
	commands := make([]storySensorCommand, 0, 9)
	for _, lane := range []string{"right", "center", "left"} {
		for location := range 3 {
			commands = append(commands, deviceControllerMotion(roiRaidVosikRegistry,
				fmt.Sprintf("d_nest_grenade_%s[%d]", lane, location), false))
		}
	}
	return commands
}

// These finite opening populations use installed candidates and policy rows.
// The quantities and route selection are reconstruction; the three candidate
// difficulty alternatives do not determine desired member counts.
func roiRaidVosikPopulation(scene packageSceneDefinition, retire, restart bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, route := range []struct {
		name, objective string
		selector        int32
		attachment      int32
	}{
		{"sq_machine", "obj_machine", 1, 0},
		{"sq_center_adds[0]", "obj_add_waves", 1, 0},
		{"sq_right_adds[0]", "obj_add_waves", 7, 6},
		{"sq_left_adds[0]", "obj_add_waves", 10, 9},
	} {
		members, err := missionSquadMembers(roiRaidCatalog, scene, roiRaidVosikRegistry, route.name)
		if err != nil {
			return nil, err
		}
		definition := missionSquadDefinition{Registry: roiRaidVosikRegistry, Name: route.name,
			Objective: route.objective, Selector: route.selector, Attachment: route.attachment, Members: members}
		counts := make([]int16, len(members))
		if route.name == "sq_machine" {
			definition.FixedActors = []missionFixedActorDefinition{{Name: "sq_machine__boss", SquadIndex: 9,
				MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: !retire}}}
		} else if !retire {
			for index := range counts {
				counts[index] = 1
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, restart || retire)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func roiRaidVosikCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || state["phase"] != "nest-boss" {
		return nil, false, nil
	}
	if command.Objective == "raid-reset" {
		return nil, true, nil // initializePhase already issued its fresh opening.
	}
	if command.Objective == "vosik-rearm" {
		return roiRaidVosikShieldCommandsForState(state, true, false), true, nil
	}
	if command.Objective == "vosik-density-offer" || command.Objective == "vosik-density-withdraw" {
		commands, err := roiRaidVosikRoomOfferCommands(command, state)
		return commands, true, err
	}
	selected, monitorEffect := roiRaidVosikMonitorEffect(command.Objective)
	if command.Objective != "vosik-opening" && !monitorEffect && command.Objective != "raid-wipe" &&
		command.Objective != "vosik-damage" && command.Objective != "vosik-monitor-cleared" && command.Objective != "vosik-await-density" {
		return nil, false, nil
	}
	scene, err := destinationPackageScene(roiRaidCatalog, 24<<3)
	if err != nil {
		return nil, true, err
	}
	retire := command.Objective == "raid-wipe"
	var commands []storySensorCommand
	if command.Objective == "vosik-opening" || retire {
		commands, err = roiRaidVosikPopulation(scene, retire, command.Objective == "vosik-opening")
		if err != nil {
			return nil, true, err
		}
		commands = append(commands, roiRaidVosikShieldCommandsForState(state, !retire, false)...)
		commands = append(commands, roiRaidVosikDispenserResetCommands()...)
		var revision int32
		if !retire {
			epoch, valid := roiRaidAksisScheduleInteger(state["sceneEpoch"], 1, 0x7fffffff)
			if !valid {
				return nil, true, fmt.Errorf("vosik fight monitor lacks a valid scene revision")
			}
			revision = int32(epoch)
		}
		commands = append(commands, primarySensorCommand(roiRaidVosikRegistry, "pm_start_fight", 28,
			PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}))
	}
	if command.Objective == "vosik-damage" {
		commands = append(commands, roiRaidVosikShieldCommandsForState(state, false, false)...)
	}
	if command.Objective == "vosik-await-density" {
		commands = append(commands, roiRaidVosikShieldCommandsForState(state, false, true)...)
	}
	if retire {
		if vosik, _ := state["vosik"].(map[string]any); vosik["nativeDensityOffer"] != nil {
			commands = append(commands, roiRaidVosikRoomPlacements([4]bool{})...)
		}
	}
	for index := range 15 {
		for _, damageable := range []bool{false, true} {
			name := roiRaidVosikMonitorName(index, damageable)
			if _, err := scene.sensorNamed("9d51e118", name, 4); err != nil {
				return nil, true, err
			}
			object := ObjectInitialState{Enabled: index == selected}
			if object.Enabled && damageable {
				object.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: roiRaidVosikRegistry,
				Name: name, Family: 4, State: object, Restart: index == selected})
		}
	}
	if monitorEffect {
		base := fmt.Sprintf("promise_nest_boss_monitor[%d]", selected)
		commands = append(commands,
			deviceControllerMotion(roiRaidVosikRegistry, base+".d_monitor_base", true),
			storySensorCommand{Role: 1, Registry: roiRaidVosikRegistry, Name: base + ".d_monitor_damage", Family: 22,
				DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: roiRaidVosikShortMonitorProfile}}},
		)
	}
	return commands, true, nil
}
