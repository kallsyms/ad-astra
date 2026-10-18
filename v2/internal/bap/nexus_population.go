package bap

import "fmt"

// Authored selectors and attachments are decoded from80fe192e/80fe1a6e.
// The three Servitors and six guards follow the retail encounter contract.
// Additional populations and reinforcement thresholds are reconstructed policy,
// never inferred from the lengths of native candidate arrays.
func nexusSquad(scene packageSceneDefinition, name, objective string, selector, attachment int32, counts []int16, fixed bool) ([]storySensorCommand, error) {
	members, err := missionSquadMembers("nexus", scene, nexusRegistry, name)
	if err != nil {
		return nil, err
	}
	definition := missionSquadDefinition{Registry: nexusRegistry, Name: name, Objective: objective,
		Selector: selector, Attachment: attachment, Members: members}
	if fixed {
		definition.FixedActors = []missionFixedActorDefinition{{Name: "ruins_phase.sq_boss__ultra_hydra",
			SquadIndex: 40, MemberNameHash: 0xa1c3e84c, State: ActorSensorState{Enabled: true}}}
	}
	return missionSquadCommands(scene, definition, counts, true)
}

func nexusPopulation(effect string) ([]storySensorCommand, error) {
	return nexusPopulationForSnapshot(effect, nil)
}

func nexusPopulationForSnapshot(effect string, snapshot map[string]any) ([]storySensorCommand, error) {
	index := nexusRuinsScene
	if effect == "nexus_engineering" || effect == "nexus_servitors_2" || effect == "nexus_engineering_clear" {
		index = nexusEngineeringScene
	} else if effect == "nexus_dig_site" {
		index = 40
	}
	scene, err := destinationPackageScene("nexus", index)
	if err != nil {
		return nil, err
	}
	commands, err := nexusApproachCommands(scene, effect, snapshot, false)
	if err != nil {
		return nil, err
	}
	appendSquad := func(name, objective string, selector, attachment int32, counts []int16, fixed bool) error {
		batch, err := nexusSquad(scene, name, objective, selector, attachment, counts, fixed)
		commands = append(commands, batch...)
		return err
	}
	const engineeringObjective = "engineering_phase.obj_engineering_strike_phase"
	const ruinsObjective = "ruins_phase.obj_ruins_strike"
	switch effect {
	case "nexus_engineering", "nexus_servitors_2":
		commands = append(commands, nexusDoor(false))
		for i, route := range []struct{ selector, attachment int32 }{{2, 1}, {3, 2}, {7, 6}} {
			count := int16(0)
			if effect == "nexus_engineering" && i == 0 || effect == "nexus_servitors_2" && i != 0 {
				count = 1
			}
			if effect == "nexus_servitors_2" && i == 0 {
				continue // Preserve the first Servitor's completed authority.
			}
			if err := appendSquad(fmt.Sprintf("engineering_phase.sq_objective%02d", i+1), engineeringObjective,
				route.selector, route.attachment, []int16{count}, false); err != nil {
				return nil, err
			}
		}
	case "nexus_engineering_clear":
		commands = append(commands, nexusDoor(true))
	case "nexus_dig_site":
		// Optional traversal cohorts above own no progression gate.
	case "nexus_guards":
		retired, err := nexusRetireRuinsSupport(scene)
		if err != nil {
			return nil, err
		}
		commands = append(commands, retired...)
		commands = append(commands, nexusCommand("ruins_phase.sq_boss__ultra_hydra", 2, ActorSensorState{}))
		for i := 1; i <= 6; i++ {
			if err := appendSquad(fmt.Sprintf("ruins_phase.sq_boss_guard%02d", i), ruinsObjective, 4, 2, []int16{1}, false); err != nil {
				return nil, err
			}
		}
	case "nexus_boss":
		if err := appendSquad("ruins_phase.sq_boss", ruinsObjective, 2, 1, []int16{0}, true); err != nil {
			return nil, err
		}
	case "nexus_enforcer":
		if err := appendSquad("ruins_phase.sq_boss_enforcer", ruinsObjective, 1, 0, []int16{1}, false); err != nil {
			return nil, err
		}
	case "nexus_adds_1", "nexus_adds_2":
		// Separate authored groups prevent the second health threshold from
		// retiring a still-live first wave after one large damage update.
		wave := 1
		if effect == "nexus_adds_2" {
			wave = 2
		}
		if err := appendSquad(fmt.Sprintf("ruins_phase.sq_strike%02d_4", wave), ruinsObjective, 3, 3, []int16{4}, false); err != nil {
			return nil, err
		}
	case "nexus_finished":
		// Entrance enemies remain optional during the guard/boss encounter,
		// then retire with the other support when the actual boss dies.
		entrance, err := nexusApproachCommands(scene, "nexus_guards", nil, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, entrance...)
		retired, err := nexusRetireRuinsSupport(scene)
		if err != nil {
			return nil, err
		}
		commands = append(commands, retired...)
	default:
		return nil, fmt.Errorf("unknown Nexus encounter %q", effect)
	}
	return commands, nil
}

// Arena re-entry and completion both dispose any still-live optional cohorts.
func nexusRetireRuinsSupport(scene packageSceneDefinition) ([]storySensorCommand, error) {
	groups := []struct {
		name                 string
		selector, attachment int32
	}{
		{"ruins_phase.sq_boss_enforcer", 1, 0},
		{"ruins_phase.sq_strike01_4", 3, 3},
		{"ruins_phase.sq_strike02_4", 3, 3},
	}
	var commands []storySensorCommand
	for _, group := range groups {
		batch, err := nexusSquad(scene, group.name, "ruins_phase.obj_ruins_strike", group.selector, group.attachment, []int16{0}, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
