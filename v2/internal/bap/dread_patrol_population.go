package bap

import "fmt"

func dreadPatrolHaste(active bool) storySensorCommand {
	var targets HolderTargets
	if active {
		targets = AllPlayerHolderTargets{}
	}
	return storySensorCommand{Role: 1, Registry: dreadPatrolMission,
		Name: "race_wall_phase.quest_deadflower_race._ho_haste_foot", Family: 24,
		State: HolderSensorState{Filter: nullSensorReference(), Targets: targets}}
}

func dreadPatrolPopulation(state map[string]any, retry bool) ([]storySensorCommand, error) {
	current := dreadPatrolCurrent(state)
	phase, _ := state["phase"].(string)
	completed := state["completed"] == true
	var commands []storySensorCommand
	for index, beacon := range dreadPatrolBeacons {
		if beacon.MapBubble*8 != current {
			continue
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: dreadPatrolMission,
			Name: beacon.Name, Family: 4, Restart: retry,
			State: initialIntrinsicInteraction(!completed && phase == fmt.Sprintf("plant%d", index))})
	}
	if current == 8 {
		revision := int32(0)
		if !completed && phase == "scout" {
			value, ok := state["scoutRevision"].(float64)
			if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
				return nil, fmt.Errorf("invalid Dread Patrol scout revision")
			}
			revision = int32(value)
		}
		commands = append(commands, dreadPatrolScoutMonitor(revision))
	}
	if current == 152 {
		checkpoints, _ := state["raceCheckpoints"].(map[string]any)
		for _, gold := range []bool{false, true} {
			count, kind := 17, "normal"
			if gold {
				count, kind = 3, "gold"
			}
			for index := 0; index < count; index++ {
				active := !completed && phase == "race" && checkpoints[fmt.Sprintf("race-%s-%d", kind, index)] != true
				commands = append(commands,
					storySensorCommand{Role: 1, Registry: dreadPatrolMission,
						Name: dreadPatrolRaceName(gold, index, "_checkpoint"), Family: 4, Restart: retry,
						State: ObjectInitialState{Enabled: active}},
					storySensorCommand{Role: 1, Registry: dreadPatrolMission,
						Name: dreadPatrolRaceName(gold, index, "_player_trigger"), Family: 29,
						State: TriggerInitialState{Enabled: active}})
			}
		}
		commands = append(commands, dreadPatrolHaste(!completed && phase == "race"))
	}
	if current != 128 {
		return commands, nil
	}
	scene, err := destinationPackageScene("dread-patrol", current)
	if err != nil {
		return nil, err
	}
	selected, _ := state["huntGroup"].(float64)
	destroyed, _ := state["destroyedBlights"].(map[string]any)
	squads, _ := state["squads"].(map[string]any)
	for group := 0; group < 3; group++ {
		active := !completed && phase == "hunt" && selected == float64(group)
		for blight := 0; blight < 3; blight++ {
			prefix := dreadPatrolHuntPrefix(group, blight)
			blightName := prefix + "._blight"
			commands = append(commands, storySensorCommand{Role: 1, Registry: dreadPatrolHunt,
				Name: blightName, Family: 4, Restart: retry,
				State: ObjectInitialState{Enabled: active && destroyed[blightName] != true,
					Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}})
			for squad := 0; squad < 2; squad++ {
				if group == 2 && blight == 0 && squad == 1 {
					continue
				}
				name := fmt.Sprintf("%s._sq_taken[%d]", prefix, squad)
				members, err := missionSquadMembers("dread-patrol", scene, dreadPatrolHunt, name)
				if err != nil {
					return nil, err
				}
				// Each source squad has one member category. Request one
				// occurrence, not one actor for every candidate alternative.
				counts := make([]int16, len(members))
				observed, _ := squads[name].(map[string]any)
				if active && observed["cleared"] != true {
					for index := range counts {
						counts[index] = 1
					}
				}
				batch, err := missionSquadCommands(scene, missionSquadDefinition{
					Registry: dreadPatrolHunt, Name: name, Objective: prefix + "._objective",
					Selector: 1, Attachment: 0, Members: members,
				}, counts, retry)
				if err != nil {
					return nil, err
				}
				commands = append(commands, batch...)
			}
		}
	}
	return commands, nil
}
