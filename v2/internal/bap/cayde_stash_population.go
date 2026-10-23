package bap

import (
	"fmt"
	"strings"
)

// Routing rows and member categories are installed. These finite optional
// populations are reconstruction and never stand in for the Echo terminal.
var caydeStashEncounters = map[string]missionEncounter{
	"blast-entry": {2, 0x4a0f2dd9, "mission_elevator_blast_objective", []missionEncounterGroup{
		{"initial_fallen_squad01", 1, 0, []int16{2, 1}},
		{"initial_fallen_squad02", 1, 0, []int16{2, 1}},
		{"initial_taken_squad01", 2, 1, []int16{2, 1}},
		{"initial_taken_squad02", 2, 1, []int16{2, 1}},
	}},
	"lair-entry": {21, 0x73410941, "mission_elevator_ship_objective", []missionEncounterGroup{
		{"sniper_left_squad", 1, 0, []int16{1}},
		{"sniper_back_squad", 2, 1, []int16{1}},
		{"anchor_left_squad", 3, 2, []int16{1}},
		{"anchor_right_squad", 3, 2, []int16{1}},
	}},
	"lair-psions": {21, 0x73410941, "mission_elevator_ship_objective", []missionEncounterGroup{
		{"psion_right_squad", 3, 2, []int16{2}},
		{"psion_left_squad", 3, 2, []int16{2}},
	}},
	"elevator": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"elevator_squad", 1, 0, []int16{1, 1, 1, 1, 1, 1, 1}},
	}},
	"climb": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"taken_mid_squad01", 7, 5, []int16{1, 2}},
	}},
	"climb-ambush": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"sniper_ambush_squad01", 2, 1, []int16{1}},
		{"sniper_ambush_squad02", 3, 2, []int16{1}},
		{"lower_ambush_squad", 6, 4, []int16{1, 1, 1, 1, 1, 1}},
	}},
	"climb-midsection": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"taken_mid_squad01", 7, 5, []int16{1, 2}},
		{"taken_mid_squad02", 8, 6, []int16{2}},
		{"sniper_mid_lower_squad", 9, 7, []int16{1}},
		{"sniper_mid_upper_squad", 10, 8, []int16{1}},
		{"anchor_mid_squad", 11, 9, []int16{1, 1}},
		{"fallen_mid_squad", 12, 10, []int16{2}},
	}},
	"climb-ring": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"fallen_ring_squad01", 13, 11, []int16{2, 1}},
		{"fallen_ring_squad02", 14, 12, []int16{2}},
		{"sniper_ring_squad", 15, 13, []int16{1}},
	}},
	"climb-taken-ring": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"phalanx_ring_squad01", 17, 15, []int16{1, 1}},
	}},
	"climb-lift": {1, caydeStashBall, "mission_elevator_ball_objective", []missionEncounterGroup{
		{"lift_squad", 20, 18, []int16{2, 1}},
	}},
	"boss": {1, caydeStashBall, "mission_elevator_boss_objective", []missionEncounterGroup{
		{"psion_boss_squad01", 9, 7, []int16{1}},
		{"psion_boss_squad02", 10, 8, []int16{1}},
		{"psion_boss_squad03", 11, 9, []int16{1}},
	}},
}

var caydeStashWaveOrder = []string{"blast-entry", "lair-entry", "lair-psions", "climb-ambush", "climb-midsection", "climb-ring", "climb-taken-ring", "climb-lift"}

func caydeStashRetainPopulation(commands []storySensorCommand) []storySensorCommand {
	for index := range commands {
		command := &commands[index]
		command.Restart = false
		switch state := command.State.(type) {
		case SquadSensorState:
			active := command.Name == "boss_squad" // Fixed actor's zero-demand parent still needs its first allocation.
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					active = active || count > 0
				}
			}
			command.ResumeAllocation = active
		case ActorSensorState:
			command.ResumeAllocation = state.Enabled
		}
	}
	return commands
}

func caydeStashRestorePopulation(state map[string]any) ([]storySensorCommand, error) {
	waves, modern := state["populationWaves"].(map[string]any)
	clears, _ := state["populationClears"].(map[string]any)
	var commands []storySensorCommand
	for _, id := range caydeStashWaveOrder {
		// Old policy allocated taken_mid_squad01 at scan completion. Preserve
		// that already-existing intent on legacy restore; fresh runs use the
		// authored midsection volume. Legacy state gains no additional cohorts.
		legacy := !modern && id == "climb-midsection" && state["bridgePowered"] == true
		if waves[id] != true && !legacy {
			continue
		}
		encounter := caydeStashEncounters[id]
		if legacy {
			encounter = caydeStashEncounters["climb"]
		}
		if state["scene"] != map[int32]string{1: "spire", 2: "blast", 21: "lair"}[encounter.MapBubble] {
			continue
		}
		for _, group := range encounter.Groups {
			single := encounter
			single.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("cayde-stash", single, clears[group.Name] == true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, caydeStashRetainPopulation(batch)...)
		}
	}
	return commands, nil
}

func caydeStashScanRevision(state map[string]any) (int32, error) {
	value, ok := state["scanRevision"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
		return 0, fmt.Errorf("invalid Cayde gantry scan revision %v", state["scanRevision"])
	}
	return int32(value), nil
}

func caydeStashPopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	if id == "echo-recover" {
		if state["bossDead"] == true || state["completed"] == true {
			return nil, fmt.Errorf("cayde Echo recovery follows earned death")
		}
		commands, err := caydeStashPopulation("boss", state)
		if err != nil {
			return nil, err
		}
		for _, command := range commands {
			if command.Family == 2 && command.Name == "boss_squad__boss" {
				command.Restart, command.ResumeAllocation = true, false
				return []storySensorCommand{command}, nil
			}
		}
		return nil, fmt.Errorf("cayde source Echo actor is absent")
	}
	if id == "population-restore" {
		return caydeStashRestorePopulation(state)
	}
	if strings.HasPrefix(id, "wave/") {
		wave := strings.TrimPrefix(id, "wave/")
		encounter, ok := caydeStashEncounters[wave]
		waves, _ := state["populationWaves"].(map[string]any)
		if !ok || waves[wave] != true || state["scene"] != map[int32]string{1: "spire", 2: "blast", 21: "lair"}[encounter.MapBubble] {
			return nil, fmt.Errorf("cayde wave %q lacks its earned scene/volume", wave)
		}
		return missionEncounterCommands("cayde-stash", encounter, false)
	}
	if id == "elevator-restore" || id == "boss-restore" {
		commands, err := caydeStashPopulation(strings.TrimSuffix(id, "-restore"), state)
		return caydeStashRetainPopulation(commands), err
	}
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
		return []storySensorCommand{
			{Role: 1, Registry: caydeStashMission, Name: "gantry_ball_phase.gantry_ghost_link", Family: 63, State: GhostLinkState{RestartRevision: revision}},
			caydeStashMotion(caydeStashMission, "climb_ball_phase.o_gantry_arm", 4),
			caydeStashMotion(caydeStashMission, "climb_ball_phase.o_elevator", 4),
			caydeStashMotion(caydeStashBall, "ball_panels_device", 22),
		}, nil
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
