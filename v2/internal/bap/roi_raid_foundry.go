package bap

import (
	"fmt"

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

func roiRaidFoundryBossCommands(scene packageSceneDefinition, objective string, enabled, restart bool) ([]storySensorCommand, error) {
	const name = "sq_machine"
	members, err := missionSquadMembers(roiRaidCatalog, scene, roiRaidFoundryRegistry, name)
	if err != nil {
		return nil, err
	}
	squad, err := scene.sensorNamed("9248431d", name, 1)
	if err != nil {
		return nil, err
	}
	definition := missionSquadDefinition{Registry: roiRaidFoundryRegistry, Name: name,
		Objective: objective, Selector: 1, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "sq_machine__boss", SquadIndex: squad.Index,
			MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: enabled}}}}
	return missionSquadCommands(scene, definition, make([]int16, len(members)), restart)
}

func roiRaidFoundryCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || state["phase"] != "foundry" {
		return nil, false, nil
	}
	switch command.Objective {
	case "foundry-charge-gate":
		// This earned effect releases invincibility while retaining the native
		// selective shield. Separate charge allocation remains its own command.
		return roiRaidFoundryBossGates(true, false), true, nil
	case "foundry-damage":
		// The reducer requires observed depletion of the current selective
		// shield. Withdraw only the two source-bound boss effects;
		// the original actor allocation and damage remain native-owned.
		return roiRaidFoundryBossGates(false, false), true, nil
	case "foundry-shield":
		// A qualified native shield return begins the next generator cycle.
		// Station motion is emitted separately by the durable reducer.
		return roiRaidFoundryBossGates(true, true), true, nil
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
	// The normal opening loads the authored route with zero ordinary demand.
	// The first accepted max-voltage use enables the fixed actor separately.
	boss, err := roiRaidFoundryBossCommands(scene, objective, retreat, restart || retire)
	if err != nil {
		return nil, true, err
	}
	commands = append(commands, boss...)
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
		epoch, valid := state["sceneEpoch"].(float64)
		if !valid || epoch <= 0 || epoch > 0x7fffffff || epoch != float64(int32(epoch)) {
			return nil, true, fmt.Errorf("foundry monitor lacks its scene revision")
		}
		commands = append(commands, roiRaidFoundryMonitorCommands(int32(epoch), retire)...)
	}
	beacons, err := roiRaidFoundryBeaconCommands(!retire && !retreat, state)
	if err != nil {
		return nil, true, err
	}
	commands = append(commands, beacons...)
	if restart || retire {
		commands = append(commands, roiRaidFoundryStationResetCommands()...)
	}
	commands = append(commands, roiRaidFoundryExpiryCommands(!retire && !retreat)...)
	commands = append(commands, roiRaidFoundryBossGates(!retire && !retreat, !retire)...)
	return commands, true, nil
}
