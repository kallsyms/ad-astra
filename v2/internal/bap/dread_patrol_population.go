package bap

import "fmt"

const dreadPatrolHullPopulation uint32 = 0x4e8d6ed0

// These opposing ordinary squads belong to this mission's private Hull
// resources. Each has one category and its own single authored AI policy.
// Two finite actors are a minimal reconstructed skirmish, not retail counts.
var dreadPatrolScoutEncounters = []missionEncounter{
	{1, dreadPatrolHullPopulation, "sp_enc_ca_plateau_e._objective", []missionEncounterGroup{
		{"sp_enc_ca_plateau_e._squad[0]", 1, 0, []int16{1}},
	}},
	{1, dreadPatrolHullPopulation, "sp_enc_hi_harass_a._objective", []missionEncounterGroup{
		{"sp_enc_hi_harass_a._squad[0]", 1, 0, []int16{1}},
	}},
}

func dreadPatrolScoutPopulation(state map[string]any, retry bool) ([]storySensorCommand, error) {
	beacons, _ := state["beacons"].([]any)
	beaconPlaced := len(beacons) > 0 && beacons[0] == true
	// The physical first beacon earns the scouting activity. Surviving members
	// remain while leaving the ledge; a completed cohort never refills on reentry.
	active := state["scene"] == "hull" && state["completed"] != true && beaconPlaced &&
		(state["phase"] == "scout" || state["scoutComplete"] == true)
	cleared, _ := state["scoutClears"].(map[string]any)
	var commands []storySensorCommand
	for _, encounter := range dreadPatrolScoutEncounters {
		group := encounter.Groups[0]
		batch, err := missionEncounterCommands("dread-patrol", encounter,
			!active || cleared["scout:"+group.Name] == true)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			// Repeated occupancy/HUD updates keep the existing finite lifetime.
			batch[index].Restart = retry || state["completed"] == true
			if batch[index].Family == 1 && active && cleared["scout:"+group.Name] != true && retry {
				// These individual group clears survive observer replacement.
				// Preserve the surviving allocation; a cold core still allocates.
				batch[index].Restart = false
				batch[index].ResumeAllocation = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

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
		population, err := dreadPatrolScoutPopulation(state, retry)
		if err != nil {
			return nil, err
		}
		commands = append(commands, population...)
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
	// Source8127cbb0 binds F28:40 to the local arena volume58:46. Its
	// publication re-arms occupancy even for a player already inside. It earns
	// presentation only; no existing quota, blight or quest gate depends on it.
	revision := int32(0)
	if !completed && phase == "hunt" {
		value, ok := state["scoutRevision"].(float64)
		if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
			return nil, fmt.Errorf("invalid Dread Patrol hunt monitor revision")
		}
		revision = int32(value)
	}
	commands = append(commands, dreadPatrolHuntMusicMonitor(revision))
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
