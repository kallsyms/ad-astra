package bap

import "fmt"

const (
	roiTombMission uint32 = 0xde5cc722
	roiTombTanker  uint32 = 0x5ea85051
	roiTombSiteSix uint32 = 0xeff29b22
	roiTombCatalog        = "orbis56578_roi_the_iron_tomb"
)

var roiTombIronAxeKey = StorySensorKey{roiTombSiteSix, 4, 3}

func roiTombChapter() roiCampaignChapter {
	chapter := roiCampaignChapter{
		Kind: "the-iron-tomb", Symbol: "mission_mutt", Catalog: roiTombCatalog, WorldCatalog: roiTombCatalog, Destination: "cosmo_plaguelands",
		Selection: DirectorSelection{ActivityHash: 157980450, ActivityType: 1686739444}, Index: 395,
		Primary: 0x864cad38, Public: 0x6f6109d6, Bubbles: 25,
		// The 2016 Lord's Watch cluster route identifies the landing region.
		// Source map1 is Lords' Watch; map5 is the later Doomed Sea, and map17
		// is the first objective inside the tanker. The authored opening is public
		// and uses the auxiliary world's load before the private tanker handoff.
		Initial: 8, Playable: 8, Registry: roiTombMission,
		Phases:         []uint32{0x6948d576, 0xc06f2121, 0xa24a9643, 0x8849883c, 0x6e109129, 0xcd69a187, 0xd43da7c1, 0x404a3af7, 0x57df6aed},
		InitialObjects: roiTombInitialObjects, Mechanics: roiTombMechanics, Schedule: scheduleROITombEscape,
		Carries: roiTombReactorCarries(),
		// 52e15803 is the authored upper console-room group. Using it after
		// the scan is a spatial reconstruction. The chamber-base volume
		// explicitly selects 23b316d7 after the descent. See the Site 6
		// respawn source receipt.
		RespawnGroups: map[string]roiCampaignRespawnGroup{
			"descend-iron-tomb":  {Name: 0x52e15803, Prerequisite: "unlock-elevator"},
			"open-outer-vault":   {Name: 0x23b316d7, Prerequisite: "descend-iron-tomb"},
			"open-inner-vault":   {Name: 0x23b316d7, Prerequisite: "descend-iron-tomb"},
			"open-chamber-door":  {Name: 0x23b316d7, Prerequisite: "descend-iron-tomb"},
			"enter-siva-chamber": {Name: 0x23b316d7, Prerequisite: "descend-iron-tomb"},
			// These stages already own the chamber. The installed chamber
			// group is a spatially reconstructed recovery policy; its original
			// mission activation condition is unresolved. Retain each stage's
			// actual phase and require its preceding earned outcome.
			"access-replicator":           {Name: roiTombChamberRespawn, Prerequisite: "enter-siva-chamber"},
			"start-self-destruct":         {Name: roiTombChamberRespawn, Prerequisite: "access-replicator"},
			"take-iron-axe":               {Name: roiTombChamberRespawn, Prerequisite: "start-self-destruct"},
			"defeat-felwinter":            {Name: roiTombChamberRespawn, Prerequisite: "take-iron-axe"},
			"defeat-remaining-iron-lords": {Name: roiTombChamberRespawn, Prerequisite: "defeat-felwinter"},
			"resume-self-destruct":        {Name: roiTombChamberRespawn, Prerequisite: "defeat-remaining-iron-lords"},
			"escape-explosion":            {Name: roiTombChamberRespawn, Prerequisite: "resume-self-destruct"},
		},
	}
	enter := roiCampaignStage{ID: "enter-giants-husk", Map: 17, Phase: 0,
		Objective: "mission_mutt_tanker_goto_phase.mutt_tanker_goto_generic_objective._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "tanker-entry", Type: "trigger", Registry: roiTombMission,
			Name: "mission_mutt_tanker_goto_phase.mutt_tanker_goto_trigger", Family: 29}}}
	roiTombPopulate(&enter, roiTombTanker, "exterior_objective", 4,
		"exterior_ground_inf01_squad", "exterior_ground_inf02_squad", "exterior_ship_sniper01_squad", "exterior_ship_inf01_squad", "exterior_ship_anchor01_squad")
	reactor := roiCampaignStage{ID: "reset-reactor", Map: 17, Phase: 1,
		Objective: "mission_mutt_tanker_interact_phase.mutt_tanker_destroy_generic_objective._player_objective",
		Witnesses: roiTombReactorWitnesses()}
	roiTombPopulate(&reactor, roiTombTanker, "halls_objective", 2, "halls_fallen_inf01_squad", "halls_fallen_inf02_squad")
	roiTombPopulate(&reactor, roiTombTanker, "engines_objective", 1, "engines_fallen_front01_squad", "engines_fallen_mid01_squad", "engines_fallen_mid02_squad",
		"engines_fallen_anchor01_squad", "engines_fallen_anchor02_squad", "engines_fallen_shanks_left_squad", "engines_fallen_crawler1_squad", "engines_fallen_crawler2_squad", "engines_fallen_swinger1_squad")
	fortress := roiCampaignStage{ID: "go-to-archons-keep", Map: 6, Phase: 2,
		Objective: "mission_mutt_fortress_goto_phase.mutt_fortress_goto_generic_objective._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "fortress-entry", Type: "trigger", Registry: roiTombMission,
			Name: "mission_mutt_fortress_goto_phase.mutt_fortress_goto_trigger", Family: 29}}}
	roiTombPopulate(&fortress, 0x87934d52, "outside_objective", 1, "outside_inf01_squad", "outside_inf02_squad", "outside_inf03_squad", "outside_pike01_squad", "outside_pike02_squad")
	roiTombPopulate(&fortress, 0x87934d52, "thunderdome_entrance_objective", 3, "thunderdome_entrance_inf01_squad", "thunderdome_entrance_inf02_squad", "entrance_sniper01_squad")
	reach := roiCampaignStage{ID: "reach-siva-complex", Map: 19, Phase: 3,
		Objective: "mission_mutt_tomb_find_elevator_phase.mutt_tomb_goto_generic_objective._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "site-six-entry", Type: "trigger", Registry: roiTombSiteSix, Name: "hvac_spawn_trigger", Family: 29}}}
	roiTombPopulate(&reach, roiTombSiteSix, "hvac_objective", 2, "hvac_dropdown_inf01_squad", "hvac_midlevel_inf01_squad", "hvac_midlevel_inf02_squad",
		"hvac_defence_front01_squad", "hvac_defence_front02_squad", "hvac_defence_anchor01_squad")
	unlock := roiCampaignStage{ID: "unlock-elevator", Map: 19, Phase: 3,
		Objective: "mission_mutt_tomb_find_elevator_phase.mutt_tomb_find_elev_interact_objective._player_objective",
		Witnesses: []roiCampaignWitness{
			{ID: "elevator-terminal", Type: "interaction", Registry: roiTombSiteSix, Name: "mutt_tomb_find_elev_interact_placement._object", Family: 4, Optional: true},
			{ID: "unlock-elevator", Type: "ghost-link", Registry: roiTombMission, Name: "mission_mutt_tomb_find_elevator_phase.monitor_ghost_link", Family: 63},
		}}
	descend := roiCampaignStage{ID: "descend-iron-tomb", Map: 19, Phase: 4,
		Objective: "mission_mutt_tomb_enter_elevator_phase.mutt_tomb_enter_elevator_trigger_objective._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "elevator-descent", Type: "trigger", Registry: roiTombMission,
			Name: "mission_mutt_tomb_enter_elevator_phase.mutt_tomb_enter_elevator_trigger_objective._player_trigger", Family: 29}}}
	roiTombPopulate(&descend, roiTombSiteSix, "elevator_objective", 2, "elevator_dummy01_squad", "elevator_dummy02_squad", "elevator_left_top01_squad", "elevator_left_mid01_squad",
		"elevator_left_mid02_squad", "elevator_left_lower01_squad", "elevator_left_bottom01_squad", "elevator_right_top01_squad", "elevator_anchor01_squad", "elevator_back_reinf01a_squad", "elevator_back_reinf01b_squad")
	chamber := roiCampaignStage{ID: "enter-siva-chamber", Map: 19, Phase: 5,
		Objective:  "mission_mutt_tomb_enter_chamber_phase.mutt_tomb_enter_chamber_trigger_objective._player_objective",
		Navigation: roiCampaignNavPoint(roiTombMission, 52, 19, [3]float32{16.791534, 1062.4941, -296.06857}),
		Witnesses: []roiCampaignWitness{{ID: "chamber-entry", Type: "trigger", Registry: roiTombMission,
			Name: "mission_mutt_tomb_enter_chamber_phase.mutt_tomb_enter_chamber_trigger_objective._player_trigger", Family: 29}}}
	roiTombPopulate(&chamber, roiTombSiteSix, "chamber_objective", 4, "chamber_front_lower01_squad", "chamber_front_upper01_squad", "chamber_interior_mid01_squad", "chamber_interior_upper01_squad",
		"chamber_bridge_front01_squad", "chamber_bridge_back01_squad", "chamber_door_inf01_squad", "chamber_door_anchor01_squad")
	chapter.Stages = append(chapter.Stages, enter, reactor, fortress, reach, unlock, descend,
		roiCampaignStage{ID: "open-outer-vault", Map: 19, Phase: 5,
			Objective: chamber.Objective, Navigation: chamber.Navigation,
			Witnesses: []roiCampaignWitness{{ID: "outer-vault", Type: "monitor", Registry: roiTombSiteSix, Name: "seraph_giant_door1_monitor", Family: 28}}},
		roiCampaignStage{ID: "open-inner-vault", Map: 19, Phase: 5,
			Objective: chamber.Objective, Navigation: chamber.Navigation,
			Witnesses: []roiCampaignWitness{{ID: "inner-vault", Type: "trigger", Registry: roiTombSiteSix, Name: "seraph_giant_door2_trigger", Family: 29}}},
		roiCampaignStage{ID: "open-chamber-door", Map: 19, Phase: 5,
			Objective: chamber.Objective, Navigation: chamber.Navigation,
			Witnesses: []roiCampaignWitness{{ID: "chamber-door", Type: "trigger", Registry: roiTombSiteSix, Name: "seraph_main_door_trigger", Family: 29}}}, chamber,
		roiCampaignStage{ID: "access-replicator", Map: 19, Phase: 5,
			Objective:  "mission_mutt_tomb_enter_chamber_phase.mutt_tomb_find_button_objective._player_objective",
			Navigation: roiCampaignNavPoint(roiTombMission, 90, 19, [3]float32{17.535528, 1061.6615, -295.8419}),
			Witnesses: []roiCampaignWitness{{ID: "replicator-console", Type: "monitor", Registry: roiTombMission,
				Name: "mission_mutt_tomb_enter_chamber_phase.mutt_tomb_find_button_monitor", Family: 28}}},
		roiTombSelfDestructStage("start-self-destruct", 6, "mission_mutt_tomb_boss_phase.mutt_tomb_press_button_objective._player_objective", "mutt_tomb_press_button_interact_placement._object",
			roiCampaignNavPoint(roiTombMission, 63, 19, [3]float32{17.818893, 1061.3174, -297.0549})),
		roiCampaignStage{ID: "take-iron-axe", Map: 19, Phase: 6,
			Objective:  "mission_mutt_tomb_boss_phase.mutt_tomb_pick_up_axe_objective._player_objective",
			Navigation: roiCampaignNavPoint(roiTombMission, 59, 19, [3]float32{16.790318, 1062.4941, -296.0678}),
			Witnesses:  []roiCampaignWitness{{ID: "iron-axe", Type: "carried", Registry: roiTombSiteSix, Name: "axe_artifact_object", Family: 4}}})
	felwinter := roiTombBossStage("defeat-felwinter", []int{1})
	roiTombPopulate(&felwinter, roiTombSiteSix, "tomb_adds_objective", 1, "tomb_wave1_infantry1_squad", "tomb_wave1_infantry2_squad", "tomb_wave1_infantry3_squad")
	remnants := roiTombBossStage("defeat-remaining-iron-lords", []int{2, 3})
	roiTombPopulate(&remnants, roiTombSiteSix, "tomb_adds_objective", 1, "tomb_wave2_infantry1_squad", "tomb_wave2_infantry2_squad", "tomb_wave2_infantry3_squad",
		"tomb_wave3_infantry1_squad", "tomb_wave3_infantry2_squad", "tomb_wave3_infantry3_squad", "tomb_wave3_infantry4_squad", "tomb_wave3_infantry5_squad")
	escape := roiCampaignStage{ID: "escape-explosion", Map: 19, Phase: 7, TimeLimit: roiTombEscapeDuration,
		Objective:  "mission_mutt_tomb_escape_phase.mutt_tomb_escape_objective._player_objective",
		Navigation: roiCampaignNavPoint(roiTombMission, 79, 19, [3]float32{199.53355, 879.901, -296.63678}),
		Witnesses:  []roiCampaignWitness{{ID: "escaped-tomb", Type: "monitor", Registry: roiTombMission, Name: "mission_mutt_tomb_escape_phase.tomb_escape_monitor", Family: 28}}}
	roiTombPopulate(&escape, roiTombSiteSix, "escape_objective", 1, "escape_inf_squad[0]", "escape_inf_squad[1]", "escape_inf_squad[2]", "escape_inf_squad[3]", "escape_inf_squad[4]", "escape_initial01_squad", "escape_initial02_squad")
	chapter.Stages = append(chapter.Stages, felwinter, remnants,
		roiTombSelfDestructStage("resume-self-destruct", 7, "mission_mutt_tomb_escape_phase.mutt_tomb_start_destruct_objective._player_objective", "mutt_tomb_start_destruct_placement._object",
			roiCampaignNavPoint(roiTombMission, 81, 19, [3]float32{17.765713, 1061.3907, -296.03494})), escape,
		roiCampaignStage{ID: "replicator-destroyed", Map: 19, Phase: 8, Cinematic: "ending-fade", CinematicSlice: 152,
			Objective: "mission_mutt_tomb_end_phase.black_screen_cinematic",
			Witnesses: []roiCampaignWitness{{ID: "ending-fade", Type: "cinematic-retired"}}})
	chapter.Carries = append(chapter.Carries, authoredStrikeCarryBinding{ID: "iron-axe", Scene: "slice-152", Registry: roiTombSiteSix, Object: "axe_artifact_object", RecoveryOnly: true,
		Active: func(state map[string]any) bool {
			return state["phase"] == "take-iron-axe" || state["phase"] == "defeat-felwinter" || state["phase"] == "defeat-remaining-iron-lords"
		}})
	return chapter
}

func roiTombPopulate(stage *roiCampaignStage, registry uint32, objective string, selector int32, names ...string) {
	for _, name := range names {
		stage.Population = append(stage.Population, roiCampaignPopulation{Registry: registry, Squad: name, Objective: objective, Selector: selector})
	}
}

func roiTombSelfDestructStage(id string, phase int32, objective, button string, waypoint *ObjectiveWaypoint) roiCampaignStage {
	return roiCampaignStage{ID: id, Map: 19, Phase: phase, Objective: objective,
		Navigation: waypoint,
		Witnesses: []roiCampaignWitness{
			{ID: id + "-terminal", Type: "interaction", Registry: roiTombSiteSix, Name: button, Family: 4, Optional: true},
			{ID: "replicator-scan", Type: "ghost-link", Registry: roiTombMission, Name: "mission_mutt_tomb_boss_phase.replicator_ghost_link", Family: 63},
		}}
}

func roiTombBossStage(id string, lords []int) roiCampaignStage {
	stage := roiCampaignStage{ID: id, Map: 19, Phase: 6,
		Objective:  "mission_mutt_tomb_boss_phase.mutt_tomb_boss_generic_objective._player_objective",
		Navigation: roiCampaignNavPoint(roiTombMission, 60, 19, [3]float32{16.96598, 1061.9949, -296.47247}),
		Witnesses:  []roiCampaignWitness{{ID: "iron-axe", Type: "carry", Registry: roiTombSiteSix, Name: "axe_artifact_object", Family: 4}}}
	combatants := []uint32{0x460a312b, 0x21d3c0a5, 0xfdbcf085}
	for _, lord := range lords {
		squad := fmt.Sprintf("tomb_iron_lord%d_squad", lord)
		actor := squad + "__iron_lord"
		stage.Witnesses = append(stage.Witnesses, roiCampaignWitness{ID: fmt.Sprintf("iron-lord-%d", lord), Type: "actor", Registry: roiTombSiteSix, Name: actor, Family: 2, Combatant: combatants[lord-1]})
		stage.Population = append(stage.Population, roiCampaignPopulation{roiTombSiteSix, squad, "tomb_iron_lord_objective", 2, 0,
			[]missionFixedActorDefinition{{Name: actor, SquadIndex: 65 + (lord-1)*2, MemberNameHash: 0xcfbda243, State: ActorSensorState{Enabled: true}}}})
	}
	return stage
}

func roiTombInitialObjects(scene packageSceneDefinition) ([]storySensorCommand, error) {
	commands, err := roiTombReactorInitial(scene)
	if err != nil {
		return nil, err
	}
	if scene.MapBubble != 19 || scene.StateIndex != 0 {
		return commands, nil
	}
	for _, name := range []string{"signal_flare1_object", "seraph_giant_door1_object", "seraph_giant_door2_object", "seraph_main_door_left_object", "seraph_main_door_right_object",
		"nutblocker_arena_object", "siva_angry_object", "siva_iron_lord_sack_object[0]", "siva_iron_lord_sack_object[1]", "siva_iron_lord_sack_object[2]", "escape_siva_debris_object", "karla_console_screen_object"} {
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiTombSiteSix, Name: name, Family: 4, State: ObjectInitialState{Enabled: true}})
	}
	return append(commands, roiTombEscapeKillVolume(false)), nil
}

func roiTombMechanics(stage *roiCampaignStage, state map[string]any, index int32) ([]storySensorCommand, error) {
	commands, err := roiTombReactorCommands(stage, state, index)
	if err != nil {
		return nil, err
	}
	travel, err := roiTombTravelPopulation(stage, index)
	if err != nil {
		return nil, err
	}
	commands = append(commands, travel...)
	earned, _ := state["earnedStages"].(map[string]any)
	if index == 144 {
		// The Forge shield's render and collision components select position_on.
		// Native passage qualified motion 0 as the open endpoint.
		target := float32(1)
		if earned["reset-reactor"] == true {
			target = 0
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: 0xd13d9c8f, Name: "d_tdome_door", Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}})
	}
	if index != 152 {
		return commands, nil
	}
	if stage.ID == "resume-self-destruct" || stage.ID == "escape-explosion" {
		commands = append(commands, roiTombEscapeKillVolume(state["escapeExpired"] == true))
	}
	door := float32(0)
	if earned["unlock-elevator"] == true {
		door = 1
	}
	commands = append(commands, storySensorCommand{Role: 1, Registry: roiTombSiteSix, Name: "elevator_control_doors_device", Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: door}}})
	// These source object placements are the physical doors and native refill
	// urns. Endpoint polarity and axe damage/refill behavior need native play.
	for _, door := range []struct{ name, proof string }{
		{"seraph_giant_door1_object", "open-outer-vault"}, {"seraph_giant_door2_object", "open-inner-vault"},
		{"seraph_main_door_left_object", "open-chamber-door"}, {"seraph_main_door_right_object", "open-chamber-door"},
	} {
		open := earned[door.proof] == true && earned["escape-explosion"] != true
		commands = append(commands, objectDeviceMotion(roiTombSiteSix, door.name, open))
	}
	// A separate collision box spans the gap between the moving chamber leaves.
	// The native Titan reached its near face with both leaves fully open.
	closed := earned["open-chamber-door"] != true || earned["escape-explosion"] == true
	commands = append(commands, primarySensorCommand(roiTombSiteSix, "nutblocker_arena_object", 4, ObjectInitialState{Enabled: closed}))
	for urn := 0; urn < 6; urn++ {
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiTombSiteSix, Name: fmt.Sprintf("urn_object[%d]", urn), Family: 4,
			State: ObjectInitialState{Enabled: earned["start-self-destruct"] == true}})
	}
	return commands, nil
}

// These transit encounters have no mandatory quota gate. They are published
// only in their actual admitted map while the current route passes through it.
func roiTombTravelPopulation(stage *roiCampaignStage, index int32) ([]storySensorCommand, error) {
	var registry uint32
	var objective string
	var selector int32
	var names []string
	switch {
	case stage.ID == "go-to-archons-keep" && index == 40:
		registry, objective, selector = 0x71eb65ee, "coast_objective", 1
		names = []string{"coast_front_inf01_squad", "coast_back_inf01_squad"}
	case stage.ID == "reach-siva-complex" && index == 144:
		registry, objective, selector = 0xd13d9c8f, "thunderdome_int_objective", 1
		names = []string{"thunderdome_int_top_inf01_squad", "thunderdome_int_bowl_inf01_squad", "thunderdome_int_bowl_inf02_squad", "thunderdome_int_bowl_anchor01_squad"}
	case stage.ID == "reach-siva-complex" && index == 64:
		registry, objective, selector = 0xe1dfab35, "grotto_objective", 2
		names = []string{"pit_captain01_squad", "pit_inf01_squad", "pit_vandal_drop01_squad", "pit_vandal_drop02_squad"}
	default:
		return nil, nil
	}
	scene, err := destinationPackageScene(roiTombCatalog, index)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, name := range names {
		members, err := missionSquadMembers(roiTombCatalog, scene, registry, name)
		if err != nil {
			return nil, err
		}
		counts := make([]int16, len(members))
		for member := range counts {
			counts[member] = 1
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{Registry: registry, Name: name, Objective: objective,
			Selector: selector, Members: members}, counts, false)
		if err != nil {
			return nil, err
		}
		for i := range batch {
			batch[i].ResumeAllocation = true
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
