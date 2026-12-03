package bap

const (
	roiDownloadCortex    uint32 = 0xb3107af0
	roiDownloadMission   uint32 = 0xaf720cf5
	roiDownloadPenthouse uint32 = 0x88fb49f0
	roiDownloadAtrium    uint32 = 0xe45dbdc3
)

func roiDownloadChapter() roiCampaignChapter {
	cortexMap := int32(5)
	chapter := roiCampaignChapter{
		Kind: "download-complete", Symbol: "mission_pitbull", Catalog: "orbis56578_roi_download_complete", Destination: "mars",
		Selection: DirectorSelection{ActivityHash: 1783107168, ActivityType: 1686739444}, Index: 393,
		Primary: 0x45bae8bc, Public: 0x325c4bed, Bubbles: 29, Initial: 40, Playable: 40, InitialSpawn: 0xd84ee8ad, Registry: roiDownloadMission,
		Phases:         []uint32{0xe38af847, 0xa48402e0, 0x69e9e122, 0x244a15e8, 0x29190cc3, 0xd32109e5},
		InitialObjects: roiDownloadInitialObjects, Mechanics: roiDownloadMechanics,
		TransitPopulation: roiDownloadTransitPopulation,
		// The opening group precedes the Cortex first-contact line. This
		// source/retail insertion inference still needs native floor acceptance;
		// retries in this map must retain it rather than borrow Overwatch.
		RespawnGroups: map[string]roiCampaignRespawnGroup{
			"enter-clovis-bray": {Name: 0xd84ee8ad, MapBubble: &cortexMap},
		},
	}
	approach := roiCampaignStage{ID: "enter-clovis-bray", Map: 17, Phase: 0,
		Objective: "pitbull_penthouse_goto_phase.pitbull_penthouse_goto_objective._player_objective",
		// The dialogue trigger's volume lies in the corridor the client crosses
		// under Cortex Current. The native Overwatch handoff settles after it.
		Witnesses: []roiCampaignWitness{{ID: roiCampaignSceneID(40), Type: "scene-from"}}}
	laboratory := roiCampaignStage{ID: "access-laboratory", Map: 17, Phase: 1,
		Objective: "pitbull_penthouse_interact_phase.pitbull_penthouse_interactable_objective._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "laboratory-access", Type: "interaction", Registry: roiDownloadPenthouse,
			Name: "pitbull_penthouse_interactable_placement._object", Family: 4}}}
	for _, name := range []string{"breadcrumbs_inf01_squad", "breadcrumbs_inf02_squad", "breadcrumbs_inf03_squad", "breadcrumbs_kiosk01_squad",
		"breadcrumbs_planters01_squad", "upper_chokepoint_inf01_squad", "upper_chokepoint_inf02_squad", "upper_chokepoint_phalanx01_squad", "upper_chokepoint_phalanx02_squad"} {
		laboratory.Population = append(laboratory.Population, roiCampaignPopulation{roiDownloadPenthouse, name, "breadcrumbs_objective", 4, 0, nil})
	}
	shaftAccess := roiCampaignStage{ID: "open-elevator-shaft", Map: 0, Phase: 2,
		Objective: "pitbull_atrium_open_door_phase.pitbull_atrium_open_door_objective._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "elevator-access", Type: "interaction", Registry: roiDownloadAtrium,
			Name: "pitbull_atrium_open_door_placement._object", Family: 4}},
		Population: []roiCampaignPopulation{
			{roiDownloadAtrium, "surprise_squad", "atrium_objective", 1, 0, nil},
			{roiDownloadAtrium, "top_inf01_squad", "atrium_objective", 3, 1, nil},
			{roiDownloadAtrium, "center_platform_inf01_squad", "atrium_objective", 2, 2, nil},
			{roiDownloadAtrium, "door_defence_inf01_squad", "atrium_objective", 5, 3, nil},
			{roiDownloadAtrium, "door_defence_anchor01_squad", "atrium_objective", 4, 4, nil},
		},
	}
	chapter.Stages = append(chapter.Stages, approach, laboratory,
		roiCampaignStage{ID: "find-laboratory", Map: 17, Phase: 1,
			Objective: "pitbull_penthouse_interact_phase.pitbull_penthouse_terminal_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "laboratory-terminal", Type: "interaction", Registry: roiDownloadPenthouse,
				Name: "pitbull_penthouse_terminal_placement._object", Family: 4}}},
		shaftAccess,
		roiCampaignStage{ID: "descend-shaft", Map: 0, Phase: 2,
			Objective: "pitbull_atrium_open_door_phase.pitbull_atrium_drop_down_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "descend-shaft", Type: "trigger", Registry: roiDownloadMission,
				Name: "pitbull_atrium_open_door_phase.pitbull_atrium_drop_down_objective._player_trigger", Family: 29}}})
	clear := roiCampaignStage{ID: "clear-archives", Map: 0, Phase: 3,
		Objective: "pitbull_atrium_get_data_phase.pitbull_atrium_clear_objective._player_objective",
		// Allocate the engineering groups using authored lower-room firing
		// areas. The front groups cover sets 41 and 42. The remaining groups
		// cover sets 39, 43 and 44 on the archive floor. The exact retail
		// per-group assignment is reconstructed from room geography.
		Population: []roiCampaignPopulation{
			{roiDownloadAtrium, "engineering_front_ffc1_squad", "atrium_objective", 11, 9, nil},
			{roiDownloadAtrium, "engineering_front_heavy1_squad", "atrium_objective", 12, 10, nil},
			{roiDownloadAtrium, "engineering_lower_inf1_squad", "atrium_objective", 9, 7, nil},
			{roiDownloadAtrium, "engineering_lower_inf2_squad", "atrium_objective", 13, 11, nil},
			{roiDownloadAtrium, "engineering_anchor_squad", "atrium_objective", 14, 12, nil},
		},
	}
	for _, group := range clear.Population {
		clear.Witnesses = append(clear.Witnesses, roiCampaignWitness{ID: group.Squad, Type: "squad",
			Registry: group.Registry, Name: group.Squad, Family: 1})
	}
	chapter.Stages = append(chapter.Stages, clear,
		roiCampaignStage{ID: "download-archives", Map: 0, Phase: 4,
			Objective: "pitbull_atrium_defend_phase.pitbull_atrium_get_data_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "archives", Type: "ghost-link", Registry: roiDownloadMission,
				Name: "pitbull_atrium_defend_phase.archive_ghost_link", Family: 63}}})
	for _, wave := range []struct {
		id     string
		squads []string
	}{
		{"repel-cabal-one", []string{"engineering_wave1_inf1_squad", "engineering_wave1_inf2_squad", "engineering_wave1_inf3_squad"}},
		{"repel-cabal-two", []string{"engineering_wave2_inf1_squad"}},
		{"repel-cabal-three", []string{"engineering_wave3_inf1_squad", "engineering_wave3_inf2_squad"}},
	} {
		stage := roiCampaignStage{ID: wave.id, Map: 0, Phase: 4,
			Objective: "pitbull_atrium_defend_phase.pitbull_atrium_clear_again_objective._player_objective"}
		for _, name := range wave.squads {
			stage.Witnesses = append(stage.Witnesses, roiCampaignWitness{ID: name, Type: "squad", Registry: roiDownloadAtrium, Name: name, Family: 1})
			stage.Population = append(stage.Population, roiCampaignPopulation{roiDownloadAtrium, name, "atrium_waves_objective", 1, 0, nil})
		}
		chapter.Stages = append(chapter.Stages, stage)
	}
	return chapter
}

// The mission lands in the Cortex before entering Overwatch. Its source
// courtyard populations are encountered while travelling to Overwatch.
func roiDownloadTransitPopulation(stage *roiCampaignStage, index int32) []roiCampaignPopulation {
	if stage.ID != "enter-clovis-bray" || index != 40 {
		return nil
	}
	var populations []roiCampaignPopulation
	for _, name := range []string{"ambush_legionary1_squad", "ambush_legionary2_squad", "helipad_psions_squad",
		"first_contact1_squad", "first_contact2_squad", "transition_entrance_squad",
		"transition_entrance_anchor_squad", "transition_phalanx_squad"} {
		populations = append(populations, roiCampaignPopulation{roiDownloadCortex, name, "courtyard_objective", 4, 2, nil})
	}
	return populations
}

func roiDownloadInitialObjects(scene packageSceneDefinition) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, sensor := range scene.Sensors {
		if sensor.Variant != 4 {
			continue
		}
		if sensor.Key == "88fb49f0" && sensor.Name == "dummy_door3_object" || sensor.Key == "e45dbdc3" &&
			(sensor.Name == "elevator_door_upper_device_object" || sensor.Name == "elevator_door_lower_device_object") {
			key, err := sensor.sensorKey()
			if err != nil {
				return nil, err
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: 4,
				State: ObjectInitialState{Enabled: true}})
		}
	}
	return commands, nil
}

func roiDownloadMechanics(stage *roiCampaignStage, state map[string]any, index int32) ([]storySensorCommand, error) {
	earned, _ := state["earnedStages"].(map[string]any)
	if index == 136 {
		target := float32(0)
		if earned["access-laboratory"] == true {
			target = 1
		}
		return []storySensorCommand{{Role: 1, Registry: roiDownloadPenthouse, Name: "dummy_door3_device", Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}}}, nil
	}
	if index != 0 {
		return nil, nil
	}
	var commands []storySensorCommand
	target := float32(0)
	if earned["open-elevator-shaft"] == true {
		target = 1
	}
	for _, door := range []string{"elevator_door_upper_device_object", "elevator_door_lower_device_object"} {
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiDownloadAtrium, Name: door, Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}})
	}
	// The shaft entrance is a separate Map 0 leaf. F22:23 binds placement
	// a0429788a29f6933 beside the console, with the authored open motion.
	// The two F4 elevator doors above are on the higher switchback.
	commands = append(commands, storySensorCommand{Role: 1, Registry: roiDownloadAtrium,
		Name: "atrium_engineering_door_device", Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}})
	return commands, nil
}
