package bap

import (
	"fmt"
	"strings"
)

// Counts and selected AI policies are finite reconstruction. Every member,
// selector and attachment is checked against the installed scene resources.
var enemyOfMyEnemyEncounters = map[string]missionEncounter{
	"hull": {1, enemyOfMyEnemyHull, "_objective_cabal", []missionEncounterGroup{
		{"sq_cabal_initial_center", 2, 1, []int16{1, 1}},
		{"sq_cabal_initial_left", 3, 2, []int16{1, 1}},
		{"sq_cabal_initial_right", 4, 3, []int16{1, 1}},
	}},
	"hold": {12, enemyOfMyEnemyHold, "_obj_cabal", []missionEncounterGroup{
		{"_sq_front_room_floor_fodder", 1, 0, []int16{1}},
		{"_sq_final_room_terminal_core", 7, 6, []int16{1, 1}},
	}},
	"contain": {19, enemyOfMyEnemyWall, "_obj_portal_thrall", []missionEncounterGroup{
		{"_sq_hive_portal_thrall_bot", 1, 0, []int16{4}},
		{"_sq_hive_portal_thrall_mid", 2, 1, []int16{4}},
		{"_sq_hive_portal_thrall_top", 3, 2, []int16{4}},
	}},
}

// The ordinary Echo fight has Taken support after containment is cleared.
// These two installed Thrall cohorts are finite optional supplies. One actor
// per category and the selected boss-fodder routes are reconstruction; the
// third, explicitly tier-two cohort and anti-camping groups remain separate.
var enemyOfMyEnemyEchoAdds = missionEncounter{19, enemyOfMyEnemyWall, "_obj_boss_fodder", []missionEncounterGroup{
	{"_sq_hive_boss_fodder_taken_thrall_1", 15, 14, []int16{1}},
	{"_sq_hive_boss_fodder_taken_thrall_2", 16, 15, []int16{1}},
}}

func enemyOfMyEnemyEchoSupport(state map[string]any, finished bool) ([]storySensorCommand, error) {
	if state["scene"] != "mausoleum" || state["containmentCleared"] != true ||
		!finished && (state["phase"] != "echo" || state["completed"] == true) ||
		finished && (state["echoDead"] != true || state["completed"] != true) {
		return nil, fmt.Errorf("enemy Echo support outside earned containment/final state")
	}
	cleared, _ := state["clearedOptional"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range enemyOfMyEnemyEchoAdds.Groups {
		encounter := enemyOfMyEnemyEchoAdds
		encounter.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("enemy-of-my-enemy", encounter,
			finished || cleared["optional:"+group.Name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func enemyOfMyEnemyPopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	if strings.HasSuffix(id, "-restore") && id != "population-restore" {
		commands, err := enemyOfMyEnemyPopulation(strings.TrimSuffix(id, "-restore"), state)
		return enemyOfMyEnemyRetainPopulation(commands), err
	}
	if strings.HasPrefix(id, "wave/") {
		return enemyOfMyEnemyWave(strings.TrimPrefix(id, "wave/"), state, false)
	}
	switch id {
	case "rupture-entry-arm":
		if state["scene"] != "mausoleum" || state["phase"] != "enter-rupture" || state["containmentCleared"] != true {
			return nil, fmt.Errorf("unearned Enemy rupture entry arm")
		}
		// A new activation permits a fresh native report while already inside
		// the authored volume. It is not a physical-crossing requirement.
		return []storySensorCommand{primarySensorCommand(enemyOfMyEnemyMission, "contain_rupture_phase.pt_enter_gate", 29, TriggerInitialState{Enabled: true})}, nil
	case "population-restore", "population-retry":
		return enemyOfMyEnemyRestoreWaves(state, id == "population-retry")
	case "echo-arrival-reset":
		if state["scene"] != "mausoleum" || state["phase"] != "echo" || state["containmentCleared"] != true || state["echoArrivalPending"] != true {
			return nil, fmt.Errorf("unearned Enemy Echo arrival reset")
		}
		return []storySensorCommand{stopSequenceCommand(enemyOfMyEnemyNarrative, "_seq_taken_boss_spawns")}, nil
	case "terminal-core":
		if state["scene"] != "hold" || state["phase"] != "hold" || state["hullCleared"] != true || state["terminalFightStarted"] == false {
			return nil, fmt.Errorf("unearned Enemy terminal fight")
		}
		encounter := enemyOfMyEnemyEncounters["hold"]
		encounter.Groups = encounter.Groups[1:]
		cleared, _ := state["cleared"].(map[string]any)
		return missionEncounterCommands("enemy-of-my-enemy", encounter, cleared["hold:_sq_final_room_terminal_core"] == true)
	}
	if encounter, found := enemyOfMyEnemyEncounters[id]; found {
		wantScene, wantPhase := id, id
		if id == "hull" {
			wantPhase = "weaken"
		}
		if id == "contain" {
			wantScene = "mausoleum"
		}
		if state["scene"] != wantScene || state["phase"] != wantPhase {
			return nil, fmt.Errorf("enemy encounter %s outside its earned scene/phase", id)
		}
		var commands []storySensorCommand
		cleared, _ := state["cleared"].(map[string]any)
		for _, group := range encounter.Groups {
			if id == "hold" && group.Name == "_sq_final_room_terminal_core" {
				continue
			}
			one := encounter
			one.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("enemy-of-my-enemy", one, cleared[id+":"+group.Name] == true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return commands, nil
	}
	switch id {
	case "echo-adds", "echo-finished":
		return enemyOfMyEnemyEchoSupport(state, id == "echo-finished")
	case "doors":
		return enemyOfMyEnemyDoorCommands(state)
	case "scans":
		return enemyOfMyEnemyScanCommands(state)
	case "echo":
		if state["scene"] != "mausoleum" || state["phase"] != "echo" || state["containmentCleared"] != true {
			return nil, fmt.Errorf("enemy Echo precedes earned containment")
		}
		scene, err := destinationPackageScene("enemy-of-my-enemy", 152)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("enemy-of-my-enemy", scene, enemyOfMyEnemyWall, "_sq_echo")
		if err != nil {
			return nil, err
		}
		return missionSquadCommands(scene, missionSquadDefinition{Registry: enemyOfMyEnemyWall,
			Name: "_sq_echo", Objective: "_obj_echo_boss", Selector: 2, Attachment: 1, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: "_sq_echo__boss", SquadIndex: 36, MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: true}}},
		}, []int16{0}, true)
	default:
		return nil, fmt.Errorf("unknown Enemy of My Enemy encounter %q", id)
	}
}

func enemyOfMyEnemyScanCommands(state map[string]any) ([]storySensorCommand, error) {
	revision, ok := state["scanRevision"].(float64)
	if !ok || revision < 1 || revision > 2147483647 || revision != float64(int32(revision)) {
		return nil, fmt.Errorf("invalid Enemy of My Enemy scan revision %v", state["scanRevision"])
	}
	object := func(registry uint32, name string) storySensorCommand {
		return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: ObjectInitialState{Enabled: true}}
	}
	ghost := func(registry uint32, name string, enabled bool) storySensorCommand {
		return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 63, State: GhostLinkState{Enabled: enabled, RestartRevision: int32(revision)}}
	}
	if state["scene"] == "hold" && state["holdCleared"] == true {
		return []storySensorCommand{object(enemyOfMyEnemyHold, "o_cabal_terminal"), ghost(enemyOfMyEnemyHold, "gl_cabal_terminal", state["phase"] == "terminal" && state["terminalScanned"] != true)}, nil
	}
	if state["scene"] != "mausoleum" || state["terminalScanned"] != true {
		return nil, fmt.Errorf("enemy statue scan outside earned Mausoleum")
	}
	commands := []storySensorCommand{object(enemyOfMyEnemyWall, "o_hive_statue_static_first"), ghost(enemyOfMyEnemyWall, "gl_first_statue", state["phase"] == "first-statue" && state["firstStatueScanned"] != true)}
	scanned, _ := state["otherStatuesScanned"].(map[string]any)
	for index := 0; index < 9; index++ {
		commands = append(commands, object(enemyOfMyEnemyWall, fmt.Sprintf("o_hive_statue[%d]", index)),
			ghost(enemyOfMyEnemyWall, fmt.Sprintf("gl_statues[%d]", index), state["phase"] == "other-statues" && state["firstStatueScanned"] == true && scanned[fmt.Sprintf("statue:%d", index)] != true))
	}
	return commands, nil
}

func enemyOfMyEnemyDoorCommands(state map[string]any) ([]storySensorCommand, error) {
	mapID := int32(0)
	switch state["scene"] {
	case "hull":
		mapID = 1
	case "hold":
		mapID = 12
	case "mausoleum":
		mapID = 19
	default:
		return nil, fmt.Errorf("enemy doors lack an admitted mission scene")
	}
	scene, err := destinationPackageScene("enemy-of-my-enemy", mapID*8)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	if mapID == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: enemyOfMyEnemyMission, Name: "goto_hold_phase.o_door_stern", Family: 4, State: ObjectInitialState{Enabled: true}})
	} else if mapID == 19 && state["terminalScanned"] == true {
		for _, name := range []string{"pf_gateway.gateway_object", "pf_gateway.startup_fx_object"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: enemyOfMyEnemyWall, Name: name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	for _, row := range []struct {
		name    string
		enabled bool
	}{
		{"goto_hold_phase.stern_door_device", state["hullCleared"] == true},
		{"hold_to_breach_door_device", state["hullCleared"] == true},
		{"breech_door_device", state["hullCleared"] == true},
		{"hold_to_wall_door_device", state["terminalScanned"] == true},
		{"use_hold_computer_phase.wall_door_device", state["terminalScanned"] == true},
	} {
		if !row.enabled {
			continue
		}
		if _, err := scene.sensorNamed(fmt.Sprintf("%08x", enemyOfMyEnemyMission), row.name, 22); err != nil {
			continue
		}
		// F22 channel0 is physical motion. Endpoint1 remains a native polarity
		// candidate; the unrelated F4 argument channel is not substituted.
		commands = append(commands, storySensorCommand{Role: 1, Registry: enemyOfMyEnemyMission, Name: row.name, Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: 1}}})
	}
	return commands, nil
}
