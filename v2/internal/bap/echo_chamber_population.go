package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Categories and policy selectors come from the installed scenario. Counts
// and ordinary encounter grouping are explicit preservation reconstruction.
var echoChamberEncounters = map[string]missionEncounter{
	"campus": {21, echoSouthern, "obj_campus", []missionEncounterGroup{
		{"sq_campus[0]", 2, 0, []int16{3}}, {"sq_campus[1]", 3, 1, []int16{3, 2}},
		{"sq_campus[2]", 4, 2, []int16{3, 2}}, {"sq_campus[3]", 5, 3, []int16{3}},
		{"sq_campus[4]", 6, 4, []int16{3, 2}},
	}},
	"charge_guards": {21, echoSouthern, "obj_southern_tides", []missionEncounterGroup{
		{"sq_charge_guard[0]", 3, 1, []int16{1}}, {"sq_charge_guard[1]", 3, 1, []int16{1}},
	}},
	"steps": {13, echoNorthern, "obj_northern_tides", []missionEncounterGroup{
		{"sq_vex_near[0]", 4, 0, []int16{3, 2}}, {"sq_vex_near[1]", 3, 1, []int16{3, 2}},
		{"sq_vex_mid", 2, 2, []int16{4}},
		{"sq_cyclops[0]", 6, 3, []int16{1}}, {"sq_cyclops[1]", 5, 4, []int16{1}},
	}},
	"arena_initial": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_initial_harpies[0]", 2, 0, []int16{1, 1, 1, 1}},
		{"sq_initial_harpies[1]", 3, 1, []int16{1, 1, 1, 1}},
	}},
	// Optional boss adds use authored candidates and already-used objective
	// routes. These small counts and the three selected route alternatives are
	// preservation policy, not recovered retail demand or boss AI phases.
	"boss_initial_adds": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_initial_pickup_adds", 2, 0, []int16{3}},
	}},
	"boss_pickup_adds_0": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_pickup_adds[0]", 2, 0, []int16{1}},
	}},
	"boss_pickup_adds_1": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_pickup_adds[1]", 2, 0, []int16{1}},
	}},
	"boss_pickup_adds_2": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_pickup_adds[2]", 2, 0, []int16{1}},
	}},
	"boss_delivery_adds_0": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_deliver_adds[0]", 3, 1, []int16{1}},
	}},
	"boss_delivery_adds_1": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_deliver_adds[1]", 3, 1, []int16{1}},
	}},
	"boss_delivery_adds_2": {25, echoTracker, "obj_adds", []missionEncounterGroup{
		{"sq_deliver_adds[2]", 3, 1, []int16{1}},
	}},
}

var echoChamberBossAddEffects = []string{
	"boss_initial_adds", "boss_pickup_adds_0", "boss_pickup_adds_1", "boss_pickup_adds_2",
	"boss_delivery_adds_0", "boss_delivery_adds_1", "boss_delivery_adds_2",
}

func echoChamberBossAddPopulation(effect string, state map[string]any, retire bool) ([]storySensorCommand, error) {
	waves, _ := state["bossAddWaves"].(map[string]any)
	if !retire && (state["phase"] != "boss" || state["scene"] != "tracker" ||
		state["bossAdmitted"] != true || state["completed"] == true || state["interrupted"] == true) {
		return nil, nil
	}
	var commands []storySensorCommand
	for _, id := range echoChamberBossAddEffects {
		if effect != "boss_adds_resume" && effect != "finished" && effect != id {
			continue
		}
		encounter := echoChamberEncounters[id]
		wave, _ := waves[encounter.Groups[0].Name].(map[string]any)
		if wave == nil || wave["effect"] != id || !retire && wave["cleared"] == true {
			continue
		}
		// A continuation needs a prior native generation witness. A pending
		// first publication remains its original queued command and receipt.
		if effect == "boss_adds_resume" && wave["admitted"] != true {
			continue
		}
		batch, err := missionEncounterCommands("echo-chamber", encounter, retire)
		if err != nil {
			return nil, err
		}
		if effect == "boss_adds_resume" {
			for index := range batch {
				batch[index].Restart = false
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func echoChamberBossInvulnerability(enabled bool) storySensorCommand {
	filter := nullSensorReference()
	if enabled {
		filter = SensorReference{echoTracker, 33, 115}
	}
	return primarySensorCommand(echoTracker, "ho_boss_invulnerability", 24, HolderSensorState{Filter: filter})
}

func echoChamberBossRemover() (storySensorCommand, error) {
	// Native duration8080046b preserves endpoints0/511.75 with eleven bits.
	// Interior code c decodes to (c-0.5)*511.75/2046, with native float32
	// rounding. Derive the closest finite value from the script's same policy.
	const upperSeconds = 511.75
	const interiorSteps = 2046
	seconds := float64(game.EchoChamberBossWindowDurationMillis) / 1000
	if seconds <= 0 || seconds >= upperSeconds {
		return storySensorCommand{}, fmt.Errorf("echo boss window is outside the finite native duration range")
	}
	code := uint16(math.Round(seconds*interiorSteps/upperSeconds + 0.5))
	return primarySensorCommand(echoTracker, "sq_boss__ultra_harpy", 2,
		ActorSensorState{Enabled: true, Commands: &ActorCommandChanges{
			StartingCursor: 0, Entries: []*ActorCommand{{
				Key: ActorHashCommand{Unknown00: 0x9d6e81b6}, Value: ActorQuantizedValue{Code: code},
			}},
		}}), nil
}

func echoChamberBoss(restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("echo-chamber", 200)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("echo-chamber", scene, echoTracker, "sq_boss")
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: echoTracker, Name: "sq_boss", Objective: "obj_tracker", Selector: 2, Attachment: 0,
		Members: members, FixedActors: []missionFixedActorDefinition{{
			Name: "sq_boss__ultra_harpy", SquadIndex: 6, MemberNameHash: 0x57299360,
			State: ActorSensorState{Enabled: true},
		}},
	}, []int16{0}, restart)
}

func echoChamberPopulation(effect string, state map[string]any) ([]storySensorCommand, error) {
	if effect == "boss_adds_resume" {
		return echoChamberBossAddPopulation(effect, state, false)
	}
	for _, id := range echoChamberBossAddEffects {
		if effect == id {
			return echoChamberBossAddPopulation(effect, state, false)
		}
	}
	if encounter, ok := echoChamberEncounters[effect]; ok {
		cleared, _ := state["cleared"].(map[string]any)
		var groups []missionEncounterGroup
		for _, group := range encounter.Groups {
			if cleared[group.Name] != true {
				groups = append(groups, group)
			}
		}
		encounter.Groups = groups
		commands, err := missionEncounterCommands("echo-chamber", encounter, false)
		if err != nil {
			return nil, err
		}
		if effect == "arena_initial" {
			commands = append(echoChamberInitialArenaSafety(), commands...)
		}
		return commands, nil
	}
	var commands []storySensorCommand
	switch effect {
	case "southern_charge":
		gate, err := echoChamberSouthernGate(state)
		if err != nil || gate == 3 {
			return nil, fmt.Errorf("invalid Echo southern charge gate %d: %v", gate, err)
		}
		for index := range 3 {
			commands = append(commands, echoChamberChargeCommands(echoChamberCharges[index], index == gate)...)
		}
	case "southern_open":
		gate, err := echoChamberSouthernGate(state)
		if err != nil {
			return nil, err
		}
		for index := range 3 {
			commands = append(commands, deviceControllerMotion(echoSouthern, fmt.Sprintf("d_door[%d]", index), index < gate))
			if index < gate {
				commands = append(commands, echoChamberRetireChargeCommands(echoChamberCharges[index])...)
			}
		}
	case "north_charge":
		commands = append(commands, echoChamberChargeCommands(echoChamberCharges[3], true)...)
	case "north_open":
		commands = append(commands, echoChamberRetireChargeCommands(echoChamberCharges[3])...)
		commands = append(commands, deviceControllerMotion(echoTrackerDoor, "d_tracker_door", true))
	case "initial_charge":
		commands = append(commands, echoChamberInitialArenaSafety()...)
		commands = append(commands, echoChamberChargeCommands(echoChamberCharges[4], true)...)
	case "boss_summon", "boss":
		commands = append(commands, echoChamberInitialArenaSafety()...)
		// Only the earned summoning capacitor allocates this actor lifetime.
		// Ordinary tracker reentry resumes it without advancing generation.
		batch, err := echoChamberBoss(effect == "boss_summon")
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		commands = append(commands, echoChamberBossWalls(state["bossWallsRetired"] != true, false)...)
		commands = append(commands, echoChamberRetireChargeCommands(echoChamberCharges[4])...)
		charges, err := echoChamberArenaChargeCommands(state, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, charges...)
		commands = append(commands, echoChamberBossInvulnerability(state["bossWindowOpen"] != true))
	case "boss_wall_0", "boss_wall_1":
		return echoChamberWallMotion(effect, state)
	case "boss_walls_retire":
		return echoChamberBossWalls(false, true), nil
	case "boss_window":
		commands = append(commands, echoChamberBossInvulnerability(state["bossWindowOpen"] != true))
		// The existing earned-deposit effect owns both holder withdrawal and
		// intrinsic removal. Closing, reentry and expiry do not replay commands.
		if state["bossWindowOpen"] == true && state["phase"] == "boss" && state["scene"] == "tracker" &&
			state["bossAdmitted"] == true && state["completed"] != true && state["interrupted"] != true {
			cycle, ok := state["bossCycle"].(float64)
			if !ok || cycle <= 0 || cycle > 1<<53-1 || math.Trunc(cycle) != cycle {
				return nil, fmt.Errorf("invalid Echo earned combat cycle %v", state["bossCycle"])
			}
			remover, err := echoChamberBossRemover()
			if err != nil {
				return nil, err
			}
			commands = append(commands, remover)
		}
	case "boss_charge_delivered":
		previous, ok := state["bossPreviousRoute"].(float64)
		if !ok || previous < 0 || previous >= float64(len(echoChamberArenaCharges)) || previous != float64(int(previous)) {
			return nil, fmt.Errorf("invalid Echo delivered arena route %v", state["bossPreviousRoute"])
		}
		commands = append(commands, echoChamberRetireChargeCommands(echoChamberArenaCharges[int(previous)])...)
		charges, err := echoChamberArenaChargeCommands(state, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, charges...)
	case "boss_charge_reset":
		charges, err := echoChamberArenaChargeCommands(state, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, charges...)
	case "finished":
		adds, err := echoChamberBossAddPopulation(effect, state, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, adds...)
		for _, id := range []string{"arena_initial"} {
			batch, err := missionEncounterCommands("echo-chamber", echoChamberEncounters[id], true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		commands = append(commands, echoChamberBossInvulnerability(false), deviceControllerMotion(echoTracker, "d_exit_door", true))
		for _, charge := range echoChamberArenaCharges {
			commands = append(commands, echoChamberRetireChargeCommands(charge)...)
		}
	default:
		return nil, fmt.Errorf("unknown Echo Chamber encounter %q", effect)
	}
	return commands, nil
}
