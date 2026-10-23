package bap

import "fmt"

// These finite demands are reconstructed ordinary encounters. Category widths,
// templates and selector/attachment pairs are source; kills of these optional
// populations never replace a crystal interaction, relic deposit or exit event.
var lostToLightEncounters = map[string]missionEncounter{
	"boss-adds": {10, lostLightChamber, "boss_objective", []missionEncounterGroup{
		{"boss_thrall_squads[0]", 2, 1, []int16{1, 1, 1}},
		{"boss_thrall_squads[1]", 2, 1, []int16{1, 1, 1}},
	}},
	"taken-baxx": {10, lostLightChamber, "ambush_objective", []missionEncounterGroup{
		{"taken_boss_squad", 1, 0, []int16{1}},
		{"ambush_chaser_squads[0]", 1, 0, []int16{1}},
	}},
	"first-door": {11, lostLightGrave, "ambush_a_objective", []missionEncounterGroup{
		{"ambush_a_skirmisher_squads[0]", 2, 0, []int16{1}},
	}},
	"second-door": {11, lostLightGrave, "ambush_b_objective", []missionEncounterGroup{
		{"ambush_b_orb_guardian_squads[0]", 2, 0, []int16{1}},
	}},
	"second-door-rear": {11, lostLightGrave, "ambush_c_objective", []missionEncounterGroup{
		{"ambush_c_orb_guardian_squads[0]", 3, 0, []int16{1}},
		{"ambush_c_orb_guardian_squads[1]", 3, 0, []int16{1}},
	}},
	"third-door": {3, lostLightTemple, "ambush_d_objective", []missionEncounterGroup{
		{"ambush_d_wave_1_anchor_squads[0]", 3, 0, []int16{1}},
		{"ambush_d_wave_1_sniper_squads[0]", 3, 0, []int16{1}},
	}},
	"exterior": {3, lostLightTemple, "ambush_e_objective", []missionEncounterGroup{
		{"ambush_e_skirmisher_squads[0]", 2, 0, []int16{1}},
	}},
}

func lostToLightSceneMap(state map[string]any) int32 {
	switch state["scene"] {
	case "circle":
		return 5
	case "chamber":
		return 10
	case "grave":
		return 11
	case "temple":
		return 3
	default:
		return -1
	}
}

func lostToLightBaxx(retire, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("lost-to-light", 80)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("lost-to-light", scene, lostLightChamber, "boss_squad")
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: lostLightChamber, Name: "boss_squad", Objective: "boss_objective", Members: members,
		Selector: 1, Attachment: 0,
		FixedActors: []missionFixedActorDefinition{{Name: "boss_squad__boss", SquadIndex: 7,
			MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: !retire}}},
	}, []int16{0}, restart)
}

func lostToLightEncounterActive(id, phase string) bool {
	switch id {
	case "boss-adds":
		return phase == "weaken"
	case "taken-baxx":
		return phase == "escape-chamber"
	case "first-door":
		return phase == "door-1"
	case "second-door", "second-door-rear":
		return phase == "door-2"
	case "third-door":
		return phase == "door-3"
	case "exterior":
		return phase == "exit"
	}
	return false
}

func lostToLightPopulation(state map[string]any, finished bool) ([]storySensorCommand, error) {
	mapBubble := lostToLightSceneMap(state)
	phase, _ := state["phase"].(string)
	delivered, _ := state["delivered"].(map[string]any)
	cleared, _ := state["clearedOptional"].(map[string]any)
	reset := state["populationReset"] == true
	var commands []storySensorCommand
	for _, approach := range lostToLightApproaches {
		if approach.Map != mapBubble {
			continue
		}
		active := !finished && (approach.ID == "boss-approach" && phase == "boss-approach" ||
			approach.ID == "exterior" && phase == "exit" ||
			approach.ID == "door-1" && phase == "approach-1" ||
			approach.ID == "door-2" && phase == "approach-2" ||
			approach.ID == "door-3" && phase == "approach-3")
		commands = append(commands, storySensorCommand{Role: 1, Registry: approach.Registry, Name: approach.Name,
			Family: 29, State: TriggerInitialState{Enabled: active}})
	}
	for _, id := range []string{"boss-adds", "taken-baxx", "first-door", "second-door", "second-door-rear", "third-door", "exterior"} {
		encounter := lostToLightEncounters[id]
		if encounter.MapBubble != mapBubble {
			continue
		}
		for _, group := range encounter.Groups {
			current := encounter
			current.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("lost-to-light", current,
				finished || !lostToLightEncounterActive(id, phase) || cleared["optional:"+group.Name] == true)
			if err != nil {
				return nil, err
			}
			// Reprojecting another deposit in the same phase preserves the
			// cohort's allocation/consumption. Scene/phase changes may
			// start one new occurrence; there is no ambient refill policy.
			for i := range batch {
				batch[i].Restart = reset || finished
			}
			if !reset && !finished {
				lostToLightRetainPopulation(batch, false)
			}
			commands = append(commands, batch...)
		}
	}
	for _, relic := range lostToLightRelics {
		if relic.Map != mapBubble {
			continue
		}
		active := !finished && phase == fmt.Sprintf("door-%d", relic.Door) && delivered[relic.ID] != true
		commands = append(commands, lostToLightRelicCommands(relic, active, delivered[relic.ID] == true)...)
		commands = append(commands, lostToLightDevice(relic.Registry, relic.Prefix+".lock_device", delivered[relic.ID] == true))
	}
	if mapBubble == 10 {
		batch, err := lostToLightBaxx(finished || phase != "weaken", reset || finished)
		if err != nil {
			return nil, err
		}
		if !reset && !finished {
			lostToLightRetainPopulation(batch, phase == "weaken")
		}
		commands = append(commands, batch...)
		crystal := lostToLightCrystal(!finished && phase == "crystal")
		crystal.Restart = state["crystalCollected"] == true
		commands = append(commands, crystal)
		for _, name := range []string{"taken_fx_object", "taken_boss_blight"} {
			commands = append(commands, lostToLightObject(lostLightChamber, name, !finished && phase == "escape-chamber"))
		}
		// Keep the source DeviceGroup object alive while changing its motion.
		// Retiring the Ogre or crystal does not withdraw physical door authority.
		var doorTarget float32 = 1
		if !finished && phase == "weaken" {
			doorTarget = 0
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: lostLightChamber, Name: "boss_door_object", Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: doorTarget}}})
		filter := ObjectFilterState{}
		holder := HolderSensorState{Filter: nullSensorReference()}
		if !finished && phase == "escape-chamber" {
			// The all-tier Taken candidate's authored actor name is418cb112.
			// Its source holder/filter provide the ordinary invulnerable threat;
			// exact hash-filter attachment remains a native validation boundary.
			filter.Predicates = []ObjectFilterPredicate{HashFilterPredicate{Hash: 0x418cb112}}
			holder.Filter = SensorReference{lostLightChamber, 33, 55}
		}
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: lostLightChamber, Name: "invulnerable_filter", Family: 33, State: filter},
			storySensorCommand{Role: 1, Registry: lostLightChamber, Name: "invulnerable_hop_on", Family: 24, State: holder})
	}
	if mapBubble == 11 {
		commands = append(commands, lostToLightScan(state))
		for _, name := range []string{"ambient_first_ambush_trigger", "ambient_second_ambush_trigger"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: lostLightGrave, Name: name, Family: 29,
				State: TriggerInitialState{Enabled: !finished && state["crystalCollected"] != true && phase == "travel"}})
		}
	} else if mapBubble == 3 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: lostLightTemple, Name: "ambush_e_trigger", Family: 29,
			State: TriggerInitialState{Enabled: !finished && phase == "exit"}})
	}
	// The relic barriers belong to the return escape. Keep the ordinary
	// inbound path open before the crystal is collected; source endpoint
	// polarity remains a native candidate until the actual aperture is seen.
	inbound := state["crystalCollected"] != true
	first := inbound || delivered["husk-1-0"] == true
	second := inbound || delivered["husk-2-0"] == true && delivered["husk-2-1"] == true
	third := inbound || delivered["husk-3-0"] == true && delivered["husk-3-1"] == true && delivered["husk-3-2"] == true
	if mapBubble == 11 {
		commands = append(commands, lostToLightDevice(lostLightGrave, "first_door_device", first),
			lostToLightDevice(lostLightGrave, "second_door_device", second))
		for _, name := range []string{"strength_door_a_device", "strength_door_b_device", "strength_door_c_device", "strength_door_d_device", "strength_door_e_device"} {
			commands = append(commands, lostToLightDevice(lostLightMission, name, true))
		}
	} else if mapBubble == 3 {
		commands = append(commands, lostToLightDevice(lostLightTemple, "third_door_device", third),
			lostToLightDevice(lostLightTemple, "fourth_door_device", third),
			lostToLightDevice(lostLightMission, "launchtubes_door_a_device", true))
	}
	return commands, nil
}

func lostToLightObjective(id string, state map[string]any) ([]storySensorCommand, error) {
	active, phase, point, bubble, position := "goto_selection_objective._player_objective", int32(0), int16(74), int32(10),
		[3]float32{-76.337395, -603.0901, -37.765774}
	switch id {
	case "travel":
	case "weaken":
		active, phase = "kill_boss_objective._player_objective", 2
	case "crystal":
		active, phase, point = "gather_shard_objective._player_objective", 3, -1
	case "escape", "relic":
		active, phase, point = "escape_objective._player_objective", 5, 55
		bubble, position = 11, [3]float32{180.02988, -45.44324, -71.65196}
		if state["door"] == float64(2) {
			phase, point, position = 6, 58, [3]float32{263.29816, -92.92101, -61.06355}
		} else if state["scene"] == "temple" || state["door"] == float64(3) {
			phase, point, bubble, position = 8, 62, 3, [3]float32{276.77246, -164.8568, -43.07742}
		}
	case "exit":
		active, phase, point, bubble, position = "escape_objective._player_objective", 9, 66, 3, [3]float32{270.24626, -232.01932, 2.6088662}
	default:
		return nil, fmt.Errorf("unknown Lost to Light objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: lostToLightLifetime(phase)}}
	for _, name := range []string{"goto_selection_objective._player_objective", "kill_boss_objective._player_objective",
		"gather_shard_objective._player_objective", "escape_objective._player_objective", "pick_up_key_objective._player_objective"} {
		objective := initialPlayerObjectiveState()
		if name == active {
			objective.Phase = 3
			target := nullSensorReference()
			if point >= 0 {
				target = SensorReference{lostLightMission, 44, point}
			}
			objective.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: target, MapBubble: bubble, Position: position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: lostLightMission, Name: name, Family: 32, State: objective})
	}
	return commands, nil
}
