package bap

import (
	"fmt"
	"slices"
	"strings"
)

// These ordinary inbound source categories were previously cold forever.
// One finite member per category is conservative reconstructed demand, not a
// retail count or the native repeating-wave budget. Later Thralls use own F29s.
var prometheanCodeInboundEncounters = map[string]missionEncounter{
	"vault": {17, prometheanCodeVault, "mission_turing_rasputin_objective", []missionEncounterGroup{
		{"sniper_front_squad", 1, 0, []int16{1}},
		{"sniper_mid_squad", 2, 1, []int16{1}},
		{"sniper_stairs_squad", 3, 2, []int16{1}},
		{"sniper_back_squad", 4, 3, []int16{1}},
		{"mid_anchor_squad", 5, 4, []int16{1}},
		{"back_anchor_squad", 6, 5, []int16{1}},
		{"thrall_squad01", 7, 6, []int16{1}},
	}},
	"vault-thrall-2": {17, prometheanCodeVault, "mission_turing_rasputin_objective", []missionEncounterGroup{
		{"thrall_squad02", 7, 6, []int16{1}},
	}},
	"vault-thrall-3": {17, prometheanCodeVault, "mission_turing_rasputin_objective", []missionEncounterGroup{
		{"thrall_squad03", 7, 6, []int16{1}},
	}},
}

// The installed member categories and AI policy rows are source-qualified.
// Counts and the grouping into finite encounters are reconstructed policy.
var prometheanCodeEncounters = map[string]missionEncounter{
	"bunker": {5, prometheanCodeBunker, "mission_turing_crypt_objective", []missionEncounterGroup{
		{"centurion_squad", 3, 1, []int16{1}},
		{"psion_squad", 1, 0, []int16{1, 1, 1}},
	}},
	"entry": {16, prometheanCodeMine, "mission_turing_mind_a_objective", []missionEncounterGroup{
		{"entry_upper_sniper_squad", 1, 0, []int16{1}},
		{"entry_lower_sniper_squad", 2, 1, []int16{1}},
		{"entry_lower_squad01", 3, 2, []int16{1}},
		{"entry_lower_squad02", 4, 3, []int16{1}},
		{"entry_anchor_adds_squad", 5, 4, []int16{1}},
		{"entry_anchor_squad", 6, 5, []int16{1}},
		{"entry_front_anchor_squad", 7, 6, []int16{1}},
	}},
	"hall": {16, prometheanCodeMine, "mission_turing_mind_a_objective", []missionEncounterGroup{
		{"hall_thrall_squad", 8, 7, []int16{1}},
		{"hall_sniper_squad", 9, 8, []int16{1}},
	}},
	"depths": {16, prometheanCodeMine, "mission_turing_mind_a_objective", []missionEncounterGroup{
		{"depths_sniper_mid_squad", 10, 9, []int16{1}},
		{"depths_sniper_rear_squad", 11, 10, []int16{1}},
		{"depths_anchor_btm_squad", 12, 11, []int16{1}},
		{"depths_btm_squad", 13, 12, []int16{1, 1, 1}},
		{"depths_top_squad", 14, 13, []int16{1}},
		{"depths_top_right_squad", 15, 14, []int16{1}},
		{"depths_top_left_squad", 16, 15, []int16{1}},
	}},
}

func prometheanCodePopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	if strings.HasPrefix(id, "restore/") {
		commands, err := prometheanCodePopulation(strings.TrimPrefix(id, "restore/"), state)
		for index := range commands {
			if squad, ok := commands[index].State.(SquadSensorState); ok {
				commands[index].Restart = false
				commands[index].ResumeAllocation = squad.DesiredMemberCounts != nil &&
					slices.ContainsFunc(*squad.DesiredMemberCounts, func(count int16) bool { return count > 0 })
			}
		}
		return commands, err
	}
	if encounter, found := prometheanCodeInboundEncounters[id]; found {
		if state["scene"] != "route-17" || state["phase"] != "approach" || state["vaultEntered"] != true ||
			id == "vault-thrall-2" && state["vaultThrall2"] != true || id == "vault-thrall-3" && state["vaultThrall3"] != true {
			return nil, fmt.Errorf("promethean inbound %s lacks its earned scene/trigger", id)
		}
		var commands []storySensorCommand
		cleared, _ := state["cleared"].(map[string]any)
		for _, group := range encounter.Groups {
			one := encounter
			one.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("promethean-code", one, cleared["vault:"+group.Name] == true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return commands, nil
	}
	if encounter, found := prometheanCodeEncounters[id]; found {
		wantScene := "mine"
		if id == "bunker" {
			wantScene = "bunker"
		}
		if state["scene"] != wantScene || state["phase"] != id || id != "bunker" && state["bunkerCleared"] != true {
			return nil, fmt.Errorf("promethean encounter %s outside its earned scene/phase", id)
		}
		var commands []storySensorCommand
		cleared, _ := state["cleared"].(map[string]any)
		for _, group := range encounter.Groups {
			one := encounter
			one.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("promethean-code", one, cleared[id+":"+group.Name] == true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		fx := "taken_fx_controller_mind_a.taken_area_fx_object"
		if id == "bunker" {
			fx = "taken_fx_controller_crypt.taken_area_fx_object"
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: encounter.Registry, Name: fx, Family: 4,
			State: ObjectInitialState{Enabled: true}})
		return commands, nil
	}
	switch id {
	case "av-triggers":
		var commands []storySensorCommand
		if state["scene"] == "route-17" {
			for _, trigger := range []struct{ name, flag string }{
				{"thrall_squad02_trigger", "vaultThrall2"}, {"thrall_squad03_trigger", "vaultThrall3"},
			} {
				commands = append(commands, storySensorCommand{Role: 1, Registry: prometheanCodeVault, Name: trigger.name, Family: 29,
					State: TriggerInitialState{Enabled: state["phase"] == "approach" && state["vaultEntered"] == true && state[trigger.flag] != true}})
			}
		} else if state["scene"] == "bunker" {
			commands = append(commands, storySensorCommand{Role: 1, Registry: prometheanCodeBunker, Name: "end_music_trigger", Family: 29,
				State: TriggerInitialState{Enabled: state["bunkerCleared"] == true && state["bunkerExitReached"] != true}})
		}
		return commands, nil
	case "scans":
		return prometheanCodeScans(state)
	case "doors":
		return prometheanCodeDoors(state)
	default:
		return nil, fmt.Errorf("unknown Promethean Code encounter %q", id)
	}
}

func prometheanCodeScans(state map[string]any) ([]storySensorCommand, error) {
	if state["scene"] != "mine" || state["bunkerCleared"] != true {
		return nil, fmt.Errorf("promethean scans outside earned Mine")
	}
	revision, ok := state["scanRevision"].(float64)
	if !ok || revision < 1 || revision > 2147483647 || revision != float64(int32(revision)) {
		return nil, fmt.Errorf("invalid Promethean Code scan revision %v", state["scanRevision"])
	}
	return []storySensorCommand{
		{Role: 1, Registry: prometheanCodeMission, Name: "open_door_mind_a_phase.monitor_ghost_link", Family: 63,
			State: GhostLinkState{Enabled: state["completed"] != true && state["monitorScanned"] != true, RestartRevision: int32(revision)}},
		{Role: 1, Registry: prometheanCodeMission, Name: "open_door_mind_a_phase.get_codes_ghost_link", Family: 63,
			State: GhostLinkState{Enabled: state["phase"] == "codes" && state["depthsCleared"] == true && state["codesScanned"] != true, RestartRevision: int32(revision)}},
	}, nil
}

func prometheanCodeDoors(state map[string]any) ([]storySensorCommand, error) {
	var registry uint32
	var names []string
	if state["scene"] == "bunker" {
		if state["bunkerCleared"] != true {
			return nil, nil
		}
		registry = prometheanCodeBunker
		names = []string{"device_turing_strikedoor_left", "device_turing_strikedoor_right"}
	} else if state["scene"] == "mine" && state["bunkerCleared"] == true {
		if state["entryCleared"] != true {
			return nil, nil
		}
		registry = prometheanCodeMine
		names = []string{"turing_strikedoor_device"}
	} else {
		return nil, nil
	}
	var commands []storySensorCommand
	for _, name := range names {
		// Channel0 is the physical F22 motion channel. Target1 polarity remains
		// a native candidate; neither a marker nor an F4 channel substitutes it.
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: 1}}})
	}
	if state["scene"] == "mine" && state["hallCleared"] == true {
		commands = append(commands, storySensorCommand{Role: 1, Registry: prometheanCodeMission, Name: "open_door_mind_a_phase.door_device", Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: 1}}})
	}
	return commands, nil
}
