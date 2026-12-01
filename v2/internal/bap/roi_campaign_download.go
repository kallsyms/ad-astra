package bap

const (
	roiDownloadMission   uint32 = 0xaf720cf5
	roiDownloadPenthouse uint32 = 0x88fb49f0
	roiDownloadAtrium    uint32 = 0xe45dbdc3
)

func roiDownloadChapter() roiCampaignChapter {
	chapter := roiCampaignChapter{
		Kind: "download-complete", Symbol: "mission_pitbull", Catalog: "orbis56578_roi_download_complete", Destination: "mars",
		Selection: DirectorSelection{ActivityHash: 1783107168, ActivityType: 1686739444}, Index: 393,
		Primary: 0x45bae8bc, Public: 0x325c4bed, Bubbles: 29, Initial: 136, Playable: 136, Registry: roiDownloadMission,
		Phases:         []uint32{0xe38af847, 0xa48402e0, 0x69e9e122, 0x244a15e8, 0x29190cc3, 0xd32109e5},
		InitialObjects: roiDownloadInitialObjects, Mechanics: roiDownloadMechanics,
	}
	approach := roiCampaignStage{ID: "enter-clovis-bray", Map: 17, Phase: 0,
		Objective: "pitbull_penthouse_goto_phase.pitbull_penthouse_goto_objective._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "penthouse-entry", Type: "trigger", Registry: roiDownloadMission,
			Name: "pitbull_penthouse_goto_phase.dialog_030_010_start_trigger", Family: 29}}}
	for _, name := range []string{"breadcrumbs_inf01_squad", "breadcrumbs_inf02_squad", "breadcrumbs_inf03_squad", "breadcrumbs_kiosk01_squad",
		"breadcrumbs_planters01_squad", "upper_chokepoint_inf01_squad", "upper_chokepoint_inf02_squad", "upper_chokepoint_phalanx01_squad", "upper_chokepoint_phalanx02_squad"} {
		approach.Population = append(approach.Population, roiCampaignPopulation{roiDownloadPenthouse, name, "breadcrumbs_objective", 4, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, approach,
		roiCampaignStage{ID: "access-laboratory", Map: 17, Phase: 1,
			Objective: "pitbull_penthouse_interact_phase.pitbull_penthouse_interactable_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "laboratory-access", Type: "interaction", Registry: roiDownloadPenthouse,
				Name: "pitbull_penthouse_interactable_placement._object", Family: 4}}},
		roiCampaignStage{ID: "find-laboratory", Map: 17, Phase: 1,
			Objective: "pitbull_penthouse_interact_phase.pitbull_penthouse_terminal_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "laboratory-terminal", Type: "interaction", Registry: roiDownloadPenthouse,
				Name: "pitbull_penthouse_terminal_placement._object", Family: 4}}},
		roiCampaignStage{ID: "open-elevator-shaft", Map: 0, Phase: 2,
			Objective: "pitbull_atrium_open_door_phase.pitbull_atrium_open_door_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "elevator-access", Type: "interaction", Registry: roiDownloadAtrium,
				Name: "pitbull_atrium_open_door_placement._object", Family: 4}}},
		roiCampaignStage{ID: "descend-shaft", Map: 0, Phase: 2,
			Objective: "pitbull_atrium_open_door_phase.pitbull_atrium_drop_down_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "descend-shaft", Type: "trigger", Registry: roiDownloadMission,
				Name: "pitbull_atrium_open_door_phase.pitbull_atrium_drop_down_objective._player_trigger", Family: 29}}})
	clear := roiCampaignStage{ID: "clear-archives", Map: 0, Phase: 3,
		Objective: "pitbull_atrium_get_data_phase.pitbull_atrium_clear_objective._player_objective"}
	for _, name := range []string{"surprise_squad", "top_inf01_squad", "center_platform_inf01_squad", "door_defence_inf01_squad", "door_defence_anchor01_squad",
		"engineering_front_ffc1_squad", "engineering_front_heavy1_squad", "engineering_lower_inf1_squad", "engineering_lower_inf2_squad", "engineering_anchor_squad"} {
		clear.Witnesses = append(clear.Witnesses, roiCampaignWitness{ID: name, Type: "squad", Registry: roiDownloadAtrium, Name: name, Family: 1})
		clear.Population = append(clear.Population, roiCampaignPopulation{roiDownloadAtrium, name, "atrium_objective", 1, 0, nil})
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
	for _, door := range []string{"elevator_door_upper_device_object", "elevator_door_lower_device_object"} {
		target := float32(0)
		if earned["open-elevator-shaft"] == true {
			target = 1
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiDownloadAtrium, Name: door, Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}})
	}
	return commands, nil
}
