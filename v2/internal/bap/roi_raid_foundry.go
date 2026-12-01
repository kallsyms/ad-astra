package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These controllers, fixed-member hashes and policy rows are independently
// exported in roi-raid-encounter-source.json.gz. The finite opening cohort is
// reconstruction: one ordinary member per authored category in each lane.
// Candidate alternatives are never interpreted as a retail spawn quantity.
var roiRaidFoundryLanes = [...]struct {
	Name string
	Side int
}{
	{"center", 0}, {"right", 1}, {"left", 2},
}

func roiRaidFoundryCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || state["phase"] != "foundry" {
		return nil, false, nil
	}
	switch command.Objective {
	case "foundry-opening", "foundry-retreat", "raid-wipe", "raid-reset":
	default:
		return nil, false, nil
	}
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		return nil, true, err
	}
	retire := command.Objective == "raid-wipe"
	retreat := command.Objective == "foundry-retreat"
	restart := command.Objective == "foundry-opening"
	// initializePhase already emitted the complete opening projection before
	// raid-reset. Acknowledge that marker without restarting allocations twice.
	if command.Objective == "raid-reset" {
		return nil, true, nil
	}
	var commands []storySensorCommand
	addSquad := func(name, objective string, selector, attachment int32, fixed string, member uint32) error {
		members, err := missionSquadMembers(roiRaidCatalog, scene, roiRaidFoundryRegistry, name)
		if err != nil {
			return err
		}
		definition := missionSquadDefinition{Registry: roiRaidFoundryRegistry, Name: name,
			Objective: objective, Selector: selector, Attachment: attachment, Members: members}
		counts := make([]int16, len(members))
		if fixed != "" {
			squad, err := scene.sensorNamed("9248431d", name, 1)
			if err != nil {
				return err
			}
			definition.FixedActors = []missionFixedActorDefinition{{Name: fixed, SquadIndex: squad.Index,
				MemberNameHash: member, State: ActorSensorState{Enabled: !retire}}}
		} else if !retire && !retreat {
			for index := range counts {
				counts[index] = 1
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, restart || retire)
		if err == nil {
			commands = append(commands, batch...)
		}
		return err
	}
	objective := "obj_machine"
	if retreat {
		// obj_machine_leave's only native row selects ce573cc0 and firing
		// area set132. Retarget the existing cohort; do not replace the boss.
		objective = "obj_machine_leave"
	}
	if err := addSquad("sq_machine", objective, 1, 0, "sq_machine__boss", 0x5cfe4c22); err != nil {
		return nil, true, err
	}
	for _, lane := range roiRaidFoundryLanes {
		if !retreat {
			name := "sq_shank_" + lane.Name
			// The first authored shank policy provides the initial approach.
			// A later route to a spinner is a separate, unqualified decision.
			if err := addSquad(name, "obj_shank", 1, 0, name+"__shank_1", 0xe65aabd4); err != nil {
				return nil, true, err
			}
		}
		for category := 0; category < 4; category++ {
			name := fmt.Sprintf("sq_grunts_%s[%d]", lane.Name, category)
			if err := addSquad(name, fmt.Sprintf("obj_grunts_side[%d]", lane.Side), 1, 0, "", 0); err != nil {
				return nil, true, err
			}
		}
	}
	if !retreat {
		for index := 0; index < 3; index++ {
			commands = append(commands, primarySensorCommand(roiRaidFoundryRegistry,
				fmt.Sprintf("station[%d]", index), 4, ObjectInitialState{Enabled: !retire}))
		}
		if retire {
			// Withdraw each possible beacon allocation after a wipe. The native
			// pickup/rearm path has not yet qualified which pool entry to offer.
			for _, sensor := range scene.Sensors {
				if sensor.Key == "9248431d" && sensor.Variant == 4 && strings.Contains(sensor.Name, "_beacon[") {
					commands = append(commands, primarySensorCommand(roiRaidFoundryRegistry, sensor.Name, 4, ObjectInitialState{}))
				}
			}
		}
	}
	return commands, true, nil
}
