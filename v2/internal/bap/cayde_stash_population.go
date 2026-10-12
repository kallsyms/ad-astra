package bap

import "fmt"

// Routing rows and member categories are installed. These finite optional
// populations are reconstruction and never stand in for the Echo terminal.
var caydeStashEncounters = map[string]missionEncounter{
	"elevator": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"elevator_squad", 1, 0, []int16{1, 1, 1, 1, 1, 1, 1}},
	}},
	"climb": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"taken_mid_squad01", 7, 5, []int16{1, 2}},
	}},
	"boss": {1, caydeStashBall, "mission_elevator_boss_objective", []missionEncounterGroup{
		{"psion_boss_squad01", 9, 7, []int16{1}},
		{"psion_boss_squad02", 10, 8, []int16{1}},
		{"psion_boss_squad03", 11, 9, []int16{1}},
	}},
}

func caydeStashScanRevision(state map[string]any) (int32, error) {
	value, ok := state["scanRevision"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
		return 0, fmt.Errorf("invalid Cayde gantry scan revision %v", state["scanRevision"])
	}
	return int32(value), nil
}

func caydeStashPopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	if state["scene"] != "spire" {
		return nil, fmt.Errorf("cayde encounter %s outside admitted Spire", id)
	}
	switch id {
	case "elevator":
		commands, err := missionEncounterCommands("cayde-stash", caydeStashEncounters["elevator"], state["elevatorCleared"] == true)
		if err != nil {
			return nil, err
		}
		return commands, nil
	case "lift":
		return caydeStashLiftCommands(state)
	case "scan":
		revision, err := caydeStashScanRevision(state)
		if err != nil {
			return nil, err
		}
		return []storySensorCommand{{Role: 1, Registry: caydeStashMission, Name: "gantry_ball_phase.gantry_ghost_link", Family: 63,
			State: GhostLinkState{RestartRevision: revision, Enabled: true}}}, nil
	case "bridge", "climb":
		if state["bridgePowered"] != true {
			return nil, fmt.Errorf("cayde gantry motion precedes physical scan")
		}
		revision, err := caydeStashScanRevision(state)
		if err != nil {
			return nil, err
		}
		commands, err := missionEncounterCommands("cayde-stash", caydeStashEncounters["climb"], false)
		if err != nil {
			return nil, err
		}
		return append(commands, []storySensorCommand{
			{Role: 1, Registry: caydeStashMission, Name: "gantry_ball_phase.gantry_ghost_link", Family: 63, State: GhostLinkState{RestartRevision: revision}},
			caydeStashMotion(caydeStashMission, "climb_ball_phase.o_gantry_arm", 4),
			caydeStashMotion(caydeStashMission, "climb_ball_phase.o_elevator", 4),
			caydeStashMotion(caydeStashBall, "ball_panels_device", 22),
		}...), nil
	case "boss":
		if state["bridgePowered"] != true || state["phase"] != "boss" {
			return nil, fmt.Errorf("cayde Echo allocation precedes earned climb")
		}
		scene, err := destinationPackageScene("cayde-stash", 8)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("cayde-stash", scene, caydeStashBall, "boss_squad")
		if err != nil {
			return nil, err
		}
		// Fixed actor authority allocates the one authored boss. Zero dynamic
		// demand prevents an extra copy. Selector2/attachment0 is a real AI row.
		commands, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: caydeStashBall, Name: "boss_squad", Objective: "mission_elevator_boss_objective",
			Selector: 2, Attachment: 0, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: "boss_squad__boss", SquadIndex: 23, MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: true}}},
		}, []int16{0}, true)
		if err != nil {
			return nil, err
		}
		adds, err := missionEncounterCommands("cayde-stash", caydeStashEncounters["boss"], false)
		return append(commands, adds...), err
	case "cache":
		if state["bossDead"] != true || state["phase"] != "cache" {
			return nil, fmt.Errorf("cayde cache authorization precedes earned Echo death")
		}
		commands := caydeStashCache(true)
		return append(commands, caydeStashMotion(caydeStashBall, "fallen_crate_device", 22)), nil
	default:
		return nil, fmt.Errorf("unknown Cayde's Stash encounter %q", id)
	}
}
