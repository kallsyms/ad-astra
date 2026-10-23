package bap

import "fmt"

// Member categories, AI selectors and firing-area sets come from the installed
// package. This finite supply and its selector assignment are reconstructed;
// no population quota grants the survival or extraction objective.
var lastRitesStages = []string{"patrol", "funeral", "taken"}

var lastRitesEncounters = map[string]missionEncounter{
	"patrol": {4, lastRitesBridge, "bridge_objective", []missionEncounterGroup{
		{"right_balcony_patrol_squad", 1, 0, []int16{1}},
		{"left_balcony_patrol_squad", 2, 1, []int16{1}},
		{"key_room_patrol_squad", 3, 2, []int16{1}},
		{"door_patrol_squad", 4, 3, []int16{1}},
	}},
	"funeral": {4, lastRitesFuneral, "funeral_objective", []missionEncounterGroup{
		{"oryx_squad", 3, 2, []int16{1}},
		{"wizard_squad", 1, 0, []int16{1, 1, 1, 1}},
		{"knight_squad", 2, 1, []int16{1, 1, 1, 1, 1}},
	}},
	"taken": {4, lastRitesFuneral, "taken_objective", []missionEncounterGroup{
		{"taken_right_back_squad", 1, 0, []int16{1, 1}},
		{"taken_left_back_squad", 2, 1, []int16{1, 1}},
		{"taken_right_squad", 3, 2, []int16{1}},
		{"taken_left_squad", 4, 3, []int16{1}},
		{"taken_right_sniper_squad", 5, 4, []int16{1}},
		{"taken_left_sniper_squad", 6, 5, []int16{1}},
		{"taken_bottom_squad", 7, 6, []int16{1}},
		{"taken_bottom_anchor_squad", 8, 7, []int16{1}},
		{"taken_bouncer_squad", 9, 8, []int16{1, 1}},
		{"taken_left_tower_squad", 10, 9, []int16{1}},
		{"taken_right_tower_squad", 11, 10, []int16{1}},
		{"taken_left_thrall_squad", 12, 11, []int16{1}},
		{"taken_right_thrall_squad", 12, 11, []int16{1}},
		{"ultra_ogre_squad", 11, 10, []int16{1}},
		{"ultra_centurion_squad", 12, 11, []int16{1}},
	}},
}

func lastRitesRevision(state map[string]any, name string) (int32, error) {
	value, ok := state[name].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
		return 0, fmt.Errorf("invalid Last Rites %s: %v", name, state[name])
	}
	return int32(value), nil
}

func lastRitesHolder(registry uint32, name string, active bool) storySensorCommand {
	holder := HolderSensorState{Filter: nullSensorReference()}
	if active {
		holder.Targets = AllPlayerHolderTargets{}
	}
	return primarySensorCommand(registry, name, 24, holder)
}

// Per-device endpoint polarity is a native candidate, not recovered from the
// door/bridge names. Use only the authored motion channel.
func lastRitesDevice(registry uint32, name string, open bool) storySensorCommand {
	return deviceControllerMotion(registry, name, open)
}

func lastRitesRestore(state map[string]any, finished bool) ([]storySensorCommand, error) {
	index, err := lastRitesSceneIndex(state)
	if err != nil || state["scene"] == "" {
		return nil, fmt.Errorf("last rites restoration requires an admitted scene")
	}
	active := !finished && state["completed"] != true && state["interrupted"] != true
	if index == 0 {
		return []storySensorCommand{
			primarySensorCommand(lastRitesMission, "abyss_phase.exit_trigger", 29, TriggerInitialState{Enabled: active && state["phase"] == "abyss"}),
			lastRitesHolder(lastRitesAbyss, "invisibility_hop_on", false),
			lastRitesDevice(lastRitesAbyss, "bridge_device", active),
			lastRitesDevice(lastRitesAbyss, "door_device", active),
		}, nil
	}
	if index == 16 {
		return []storySensorCommand{lastRitesHolder(lastRitesDescent, "invisibility_hop_on", false)}, nil
	}
	if state["lensEntered"] != true && !finished {
		return nil, fmt.Errorf("last rites Lens effects precede actual entry")
	}
	phase, _ := state["phase"].(string)
	delivered := state["huskDelivered"] == true
	cloak := active && state["coffinScanned"] != true &&
		(phase == "key" || phase == "deposit" || phase == "bridge" || phase == "hallway" || phase == "funeral")
	commands := lastRitesHusk(active && (phase == "key" || phase == "deposit"), delivered)
	commands = append(commands,
		lastRitesHolder(lastRitesLens, "invisibility_hop_on", cloak),
		lastRitesHolder(lastRitesFuneral, "tomb_activated_hop_on", active && state["coffinScanned"] == true),
		lastRitesHolder(lastRitesFuneral, "teleport_hop_on", active && phase == "extract" && state["survivalElapsed"] == true),
		primarySensorCommand(lastRitesMission, "lens_bridge_phase.end_trigger", 29, TriggerInitialState{Enabled: active && delivered && phase == "bridge"}),
		primarySensorCommand(lastRitesMission, "lens_hallway_phase.end_trigger", 29, TriggerInitialState{Enabled: active && delivered && phase == "hallway"}),
		primarySensorCommand(lastRitesMission, "lens_bridge_phase.door_trigger", 29, TriggerInitialState{Enabled: active && delivered && phase == "bridge" && state["bridgeDoorReached"] != true}),
		lastRitesDevice(lastRitesBridge, "bridge_device", delivered),
		lastRitesDevice(lastRitesBridge, "door_device", delivered),
		lastRitesCoffin(active && delivered && (phase == "funeral" || phase == "survive" || phase == "extract")),
	)
	scanner := GhostLinkState{}
	if active && delivered && phase == "funeral" && state["coffinScanned"] != true {
		revision, err := lastRitesRevision(state, "scanRevision")
		if err != nil {
			return nil, err
		}
		scanner = GhostLinkState{Enabled: true, RestartRevision: revision}
	}
	commands = append(commands, primarySensorCommand(lastRitesMission, "lens_funeral_phase.crota_ghost_link", 63, scanner))
	monitor := PlayerMonitorState{Filter: nullSensorReference()}
	if active && phase == "extract" && state["coffinScanned"] == true && state["survivalElapsed"] == true {
		monitor.Unknown08, err = lastRitesRevision(state, "extractionRevision")
		if err != nil {
			return nil, err
		}
	}
	commands = append(commands, primarySensorCommand(lastRitesMission, "lens_bomb_phase.teleport_success_monitor", 28, monitor))
	for _, name := range []string{"teleport_point", "teleport_point_1", "teleport_point_2", "teleport_point_3"} {
		commands = append(commands, primarySensorCommand(lastRitesFuneral, name, 4,
			ObjectInitialState{Enabled: active && state["coffinScanned"] == true}))
	}
	for _, name := range []string{"deathsinger_chants_a", "deathsinger_chants_b", "deathsinger_chants_c", "deathsinger_chants_d"} {
		commands = append(commands, primarySensorCommand(lastRitesFuneral, name, 4,
			ObjectInitialState{Enabled: active && delivered && state["coffinScanned"] != true}))
	}
	cleared, _ := state["cleared"].(map[string]any)
	for _, stage := range lastRitesStages {
		encounter := lastRitesEncounters[stage]
		stageActive := active && (stage == "patrol" && state["coffinScanned"] != true ||
			stage == "funeral" && delivered || stage == "taken" && state["coffinScanned"] == true)
		for _, group := range encounter.Groups {
			one := encounter
			one.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("last-rites", one, !stageActive || cleared[stage+":"+group.Name] == true)
			if err != nil {
				return nil, err
			}
			// Another quota, interaction or observer reconstruction must not
			// replenish survivors. A committed retry owns a fresh allocation;
			// zero-demand retirement still disposes the prior cohort.
			if stageActive && cleared[stage+":"+group.Name] != true && state["populationRetry"] != true {
				for index := range batch {
					if _, ok := batch[index].State.(SquadSensorState); ok {
						batch[index].Restart = false
						batch[index].ResumeAllocation = true
					}
				}
			}
			commands = append(commands, batch...)
		}
	}
	return commands, nil
}

// The retained8108ef95 interaction has mode0 and no intrinsic predicates or
// authored holder-filter sibling. Clear only the constructor's external-filter
// requirement; the client still owns range, view, acknowledgement and scan.
func lastRitesCoffin(enabled bool) storySensorCommand {
	return primarySensorCommand(lastRitesMission, "lens_funeral_phase.sarcophagus_object", 4,
		initialIntrinsicInteraction(enabled))
}
