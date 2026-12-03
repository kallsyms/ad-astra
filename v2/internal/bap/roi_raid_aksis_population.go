package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var roiRaidAksisElements = [...]string{"arc", "solar", "void"}

// Captain/servitor elements are alternatives, not simultaneous populations.
// This finite normal-mode reconstruction rotates a bijection across the three
// lanes. Installed candidates provide the actors and routes, not these counts
// or a claim that the retail randomizer has been recovered.
func roiRaidAksisPopulation(phase string, round int, retire, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(roiRaidCatalog, 9<<3)
	if err != nil {
		return nil, err
	}
	if phase != "guard" && phase != "guard-boss" || round < 0 || round > 2 {
		return nil, fmt.Errorf("aksis population has an invalid phase or round")
	}
	var commands []storySensorCommand
	add := func(registry uint32, name, objective string, selector, attachment int32, actor string, member uint32, enabled bool) error {
		members, err := missionSquadMembers(roiRaidCatalog, scene, registry, name)
		if err != nil {
			return err
		}
		definition := missionSquadDefinition{Registry: registry, Name: name, Objective: objective,
			Selector: selector, Attachment: attachment, Members: members}
		counts := make([]int16, len(members))
		if actor != "" {
			squad, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, 1)
			if err != nil {
				return err
			}
			definition.FixedActors = []missionFixedActorDefinition{{Name: actor, SquadIndex: squad.Index,
				MemberNameHash: member, State: ActorSensorState{Enabled: enabled && !retire}}}
		} else if enabled && !retire {
			for index := range counts {
				counts[index] = 1
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, restart)
		if err == nil {
			commands = append(commands, batch...)
		}
		return err
	}
	registry := roiRaidAksisRegistry
	if phase == "guard" {
		registry = roiRaidGuardRegistry
	}
	for lane, side := range []string{"left", "mid", "right"} {
		// Native obj_infantry has separate selector-table and policy-row
		// orderings in the containment scene. Do not cast one into the other.
		selector, attachment := int32(lane+1), int32(lane)
		if phase == "guard" {
			selector, attachment = int32(lane*3+1), int32(lane*3+2)
		}
		for wave := range 3 {
			name := fmt.Sprintf("sq_%s_infantry[%d]", side, wave)
			if err := add(registry, name, "obj_infantry", selector, attachment, "", 0, wave == round); err != nil {
				return nil, err
			}
		}
		if err := add(registry, "sq_"+side+"_dregs", "obj_infantry", selector, attachment, "", 0, true); err != nil {
			return nil, err
		}

		// Both map9 registries are resident. The final-arena registry owns
		// the shared elemental fixed actors; containment's cannon objectives
		// provide corresponding lanes, but no cross-registry route is guessed.
		// The installed final obj_infantry supplies each actor's exact lane.
		selector, attachment = int32(4+lane*2), int32(4+lane*2)
		for elementIndex, element := range roiRaidAksisElements {
			enabled := elementIndex == (lane+round)%len(roiRaidAksisElements)
			captain := fmt.Sprintf("cannon_captain[%d].sq_captain_%s", lane, element)
			if err := add(roiRaidAksisRegistry, captain, "obj_infantry", selector, attachment,
				captain+"__captain", 0x4dc4aacb, enabled); err != nil {
				return nil, err
			}
			servitor := fmt.Sprintf("promise_servitor[%d].sq_servitor_%s", lane, element)
			if err := add(roiRaidAksisRegistry, servitor, "obj_infantry", selector, attachment,
				servitor+"__servitor", 0x02fa1e45, enabled); err != nil {
				return nil, err
			}
		}
	}
	return commands, nil
}

func roiRaidAksisBoss(enabled, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(roiRaidCatalog, 9<<3)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers(roiRaidCatalog, scene, roiRaidAksisRegistry, "boss.sq_boss")
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: roiRaidAksisRegistry, Name: "boss.sq_boss", Objective: "obj_boss",
		Selector: 2, Attachment: 1, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "boss.sq_boss__boss", SquadIndex: 92,
			MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: enabled}}},
	}, []int16{0}, restart)
}

func roiRaidAksisCommandOrdinal(name, prefix string, limit int) (int, bool) {
	if len(name) != len(prefix)+1 || !strings.HasPrefix(name, prefix) {
		return 0, false
	}
	ordinal := int(name[len(prefix)]) - '0'
	return ordinal, ordinal >= 0 && ordinal < limit
}

// This projector publishes authored native populations and effect holders.
// It does not invent pickup, charged shot, impact, empowerment or stun reports.
// Those physical inputs remain independent requirements for raid registration.
func roiRaidAksisCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	phase, _ := state["phase"].(string)
	if command.Type != "encounter.activate" || phase != "guard" && phase != "guard-boss" {
		return nil, false, nil
	}
	switch command.Objective {
	case "raid-reset":
		// initializePhase already emitted the complete new opening.
		return nil, true, nil
	case "raid-wipe", "aksis-containment", "aksis-containment-round-1", "aksis-containment-round-2", "aksis-containment-clear",
		"aksis-opening", "aksis-rearm-0", "aksis-rearm-1", "aksis-rearm-2":
		return roiRaidAksisPopulationCommands(command, state, phase)
	case "aksis-teleport-0", "aksis-teleport-1", "aksis-teleport-2", "aksis-teleport-3",
		"aksis-stun", "aksis-density", "aksis-final-stand":
		return roiRaidAksisGateCommands(command, state)
	case "aksis-pillar-used-0", "aksis-pillar-used-1", "aksis-pillar-used-2", "aksis-pillar-used-3":
		if phase != "guard-boss" {
			return nil, true, fmt.Errorf("aksis platform effect belongs to another phase")
		}
		ordinal, _ := roiRaidAksisCommandOrdinal(command.Objective, "aksis-pillar-used-", 4)
		command := primarySensorCommand(roiRaidAksisRegistry, fmt.Sprintf("boss.safe_zone[%d].o_safe_zone", ordinal), 4, ObjectInitialState{})
		command.Restart = true
		return []storySensorCommand{command}, true, nil
	case "aksis-containment-refill-3", "aksis-containment-refill-1":
		if phase != "guard" {
			return nil, true, fmt.Errorf("aksis containment refill belongs to another phase")
		}
		commands, err := roiRaidAksisServitorRefill(command.Objective == "aksis-containment-refill-1")
		return commands, true, err
	default:
		return nil, false, nil
	}
}

// Seven third-round targets require additional real Servitors. The reducer
// requests these finite3/1 batches only after3/6 distinct charges have actually
// been consumed at targets. The element rotation remains that round's choice;
// the already held cannons and every unrelated actor/object retain their lives.
func roiRaidAksisServitorRefill(last bool) ([]storySensorCommand, error) {
	population, err := roiRaidAksisPopulation("guard", 2, false, true)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, command := range population {
		if command.Registry != roiRaidAksisRegistry || !strings.HasPrefix(command.Name, "promise_servitor[") {
			continue
		}
		if actor, ok := command.State.(ActorSensorState); ok && last && !strings.HasPrefix(command.Name, "promise_servitor[0]") {
			actor.Enabled = false
			command.State = actor
		}
		commands = append(commands, command)
	}
	return commands, nil
}

func roiRaidAksisPopulationCommands(command game.Command, state map[string]any, phase string) ([]storySensorCommand, bool, error) {
	effect := command.Objective
	round, rearm := roiRaidAksisCommandOrdinal(effect, "aksis-rearm-", 3)
	if phase == "guard" && (effect == "aksis-opening" || rearm) ||
		phase == "guard-boss" && strings.HasPrefix(effect, "aksis-containment") {
		return nil, true, fmt.Errorf("aksis population effect belongs to another phase")
	}
	retire := effect == "raid-wipe" || effect == "aksis-containment-clear"
	if ordinal, ok := roiRaidAksisCommandOrdinal(effect, "aksis-containment-round-", 3); ok {
		round = ordinal
	}
	commands, err := roiRaidAksisPopulation(phase, round, retire, true)
	if err != nil {
		return nil, true, err
	}
	if phase == "guard-boss" || retire {
		// Rearming a damage cycle preserves the current boss generation and
		// vitality. Only encounter entry and full recovery allocate a new boss.
		if !rearm {
			boss, err := roiRaidAksisBoss(phase == "guard-boss" && !retire, true)
			if err != nil {
				return nil, true, err
			}
			commands = append(commands, boss...)
		} else {
			commands = append(commands, roiRaidAksisBossRoute(2, 1))
		}
		commands = append(commands, roiRaidAksisBossGates(!retire, !retire, false)...)
	}
	if effect == "aksis-opening" || effect == "raid-wipe" {
		commands = append(commands, roiRaidAksisEmpowermentWithdrawal()...)
	}
	if phase == "guard" {
		vents, err := roiRaidAksisContainmentVentCommands(state, retire, strings.HasPrefix(effect, "aksis-containment-round-"))
		if err != nil {
			return nil, true, err
		}
		commands = append(commands, vents...)
		commands = append(commands, roiRaidAksisChestCommand(effect == "aksis-containment-clear"))
	} else if !rearm {
		commands = append(commands, roiRaidAksisChestCommand(false))
		for index := range 4 {
			object := primarySensorCommand(roiRaidAksisRegistry,
				fmt.Sprintf("boss.safe_zone[%d].o_safe_zone", index), 4,
				ObjectInitialState{Enabled: !retire})
			object.Restart = retire
			commands = append(commands, object)
		}
	}
	return commands, true, nil
}
