package bap

const roiWallsMission uint32 = 0xe2277a66

func roiWallsChapter() roiCampaignChapter {
	chapter := roiCampaignChapter{
		Kind: "the-walls-come-down", Symbol: "mission_beagle", Catalog: "orbis56578_roi_the_walls_come_down", Destination: "cosmo_plaguelands",
		Selection: DirectorSelection{ActivityHash: 3220294246, ActivityType: 1686739444}, Index: 389,
		Primary: 0x05a2621f, Public: 0x6f6109d6, Bubbles: 25, Initial: 88, Playable: 88, Registry: roiWallsMission,
		Phases:         []uint32{0xd3037919, 0xc5523611, 0x61d0998e, 0x5c8f8a28, 0x0dec74c7, 0xfd12afdb, 0x23acd1fa},
		InitialObjects: roiWallsInitialObjects, Mechanics: roiWallsMechanics,
	}
	approach := roiCampaignStage{ID: "pursue-sepiks", Map: 11, Phase: 0,
		Objective: "phase_highway_gameplay.obj_goto_breach._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "approach-wall", Type: "trigger", Registry: 0xd7bf1a45, Name: "pt_approach_wall", Family: 29}}}
	for _, name := range []string{"sq_fodder[0]", "sq_fodder[1]", "sq_fodder[2]", "sq_sniper"} {
		approach.Population = append(approach.Population, roiCampaignPopulation{0xd7bf1a45, name, "obj_highway", 1, 0, nil})
	}
	breach := roiCampaignStage{ID: "cross-breach", Map: 2, Phase: 0,
		Objective: "phase_highway_gameplay.obj_goto_breach._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "cross-breach", Type: "trigger", Registry: roiWallsMission,
			Name: "phase_highway_gameplay.obj_goto_breach._player_trigger", Family: 29}}}
	for _, name := range []string{"sq_sniper[0]", "sq_sniper[1]", "sq_sniper[2]", "sq_sniper[3]", "sq_sniper[4]", "sq_sniper[5]", "sq_sniper[6]",
		"sq_hall[0]", "sq_hall[1]", "sq_hall[2]", "sq_hall[3]", "sq_hall[4]", "sq_fallen_garage_vandals_2", "sq_fallen_garage_vandals_3"} {
		breach.Population = append(breach.Population, roiCampaignPopulation{0xe5211e7b, name, "obj_breach", 1, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, approach, breach,
		roiCampaignStage{ID: "follow-signs", Map: 7, Phase: 1,
			Objective: "phase_goto_graveyard.obj_goto_graveyard._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "graveyard", Type: "trigger", Registry: roiWallsMission,
				Name: "phase_goto_graveyard.obj_goto_graveyard._player_trigger", Family: 29}}},
		roiCampaignStage{ID: "investigate-pattern", Map: 7, Phase: 2,
			Objective: "phase_scan_graveyard.obj_scannables._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "siva-pattern", Type: "ghost-link", Registry: roiWallsMission,
				Name: "phase_scan_graveyard.gl_siva_stalk", Family: 63}}},
		roiCampaignStage{ID: "find-sensor-grid", Map: 14, Phase: 3,
			Objective: "phase_goto_rocketyard.obj_goto_rocketyard._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "rocketyard", Type: "trigger", Registry: roiWallsMission,
				Name: "phase_goto_rocketyard.obj_goto_rocketyard._player_trigger", Family: 29}}})
	hive := roiCampaignStage{ID: "clear-hive", Map: 14, Phase: 4,
		Objective: "phase_rocketyard_boss.obj_kill_hive._player_objective"}
	for _, name := range []string{"sq_initial_hive[0]", "sq_initial_hive[1]", "sq_hive[0]", "sq_hive[1]"} {
		hive.Witnesses = append(hive.Witnesses, roiCampaignWitness{ID: "hive-" + name, Type: "squad", Registry: 0x9cf102d4, Name: name, Family: 1})
		hive.Population = append(hive.Population, roiCampaignPopulation{0x9cf102d4, name, "obj_hive", 1, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, hive,
		roiCampaignStage{ID: "activate-sensors", Map: 14, Phase: 5,
			Objective: "phase_siva_reveal.obj_sensor_grid._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "sensor-grid", Type: "ghost-link", Registry: 0x9cf102d4, Name: "gl_sensor_grid", Family: 63}}})
	fallen := roiCampaignStage{ID: "eliminate-fallen", Map: 14, Phase: 5,
		Objective: "phase_siva_reveal.obj_clear_out_hostiles._player_objective"}
	for _, name := range []string{"sq_fallen_ambush_vandal_1", "sq_fallen_ambush_vandal_2", "sq_fallen_ambush_vandal_3", "sq_fallen_ambush_vandal_4", "sq_fallen_ambush_vandal_5",
		"sq_fallen[0]", "sq_fallen[1]", "sq_fallen[2]"} {
		fallen.Witnesses = append(fallen.Witnesses, roiCampaignWitness{ID: "fallen-" + name, Type: "squad", Registry: 0x9cf102d4, Name: name, Family: 1})
		fallen.Population = append(fallen.Population, roiCampaignPopulation{0x9cf102d4, name, "obj_fallen", 1, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, fallen)
	return chapter
}

func roiWallsInitialObjects(scene packageSceneDefinition) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, sensor := range scene.Sensors {
		if sensor.Key == "9cf102d4" && sensor.Variant == 4 && (sensor.Name == "o_laser_wall" || sensor.Name == "o_laser_blocker") {
			commands = append(commands, storySensorCommand{Role: 1, Registry: 0x9cf102d4, Name: sensor.Name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	return commands, nil
}

func roiWallsMechanics(stage *roiCampaignStage, state map[string]any, index int32) ([]storySensorCommand, error) {
	earned, _ := state["earnedStages"].(map[string]any)
	if index == 88 {
		target := float32(0)
		if earned["pursue-sepiks"] == true {
			target = 1
		}
		return []storySensorCommand{{Role: 1, Registry: 0xd7bf1a45, Name: "d_ketch_door", Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}}}, nil
	}
	if index != 112 {
		return nil, nil
	}
	blocked := earned["clear-hive"] != true
	screens := float32(0)
	if earned["activate-sensors"] == true {
		screens = 1
	}
	return []storySensorCommand{
		{Role: 1, Registry: 0x9cf102d4, Name: "o_laser_wall", Family: 4, State: ObjectInitialState{Enabled: blocked}},
		{Role: 1, Registry: 0x9cf102d4, Name: "o_laser_blocker", Family: 4, State: ObjectInitialState{Enabled: blocked}},
		{Role: 1, Registry: 0x9cf102d4, Name: "d_screens", Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: screens}}},
	}, nil
}
