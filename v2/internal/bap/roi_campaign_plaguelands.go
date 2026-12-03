package bap

const (
	roiPlagueCatalog         = "orbis56578_roi_the_plaguelands"
	roiPlagueMission  uint32 = 0xcb140fae
	roiPlagueBunker   uint32 = 0x7aae6008
	roiPlagueTrenches uint32 = 0x56182075
)

func roiPlaguelandsChapter() roiCampaignChapter {
	chapter := roiCampaignChapter{
		Kind: "the-plaguelands", Symbol: "mission_hound", Catalog: roiPlagueCatalog, Destination: "cosmo_plaguelands",
		Selection: DirectorSelection{ActivityHash: 2446491566, ActivityType: 1686739444}, Index: 391,
		Primary: 0x03ab28c1, Public: 0x6f6109d6, Bubbles: 25, Initial: 112, Playable: 112, Registry: roiPlagueMission,
		Phases:         []uint32{0x72934776, 0x471a595e, 0xb8d53a79, 0x98b39480, 0xb7a70326, 0xea3d19cc},
		InitialObjects: roiPlaguelandsInitialObjects, Mechanics: roiPlaguelandsMechanics,
	}
	chapter.Stages = []roiCampaignStage{
		{ID: "scan-dead-vandal", Map: 14, Phase: 0,
			Objective: "phase_rocketyard_intro.rocketyard_goto_foundry_obj._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "dead-vandal", Type: "ghost-link", Registry: roiPlagueMission,
				Name: "phase_rocketyard_intro.hound_rocketyard_splicer_ghost_link", Family: 63}}},
		{ID: "push-into-plaguelands", Map: 14, Phase: 0,
			Objective: "phase_rocketyard_intro.rocketyard_goto_foundry_obj._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "foundry-route", Type: "trigger", Registry: roiPlagueMission,
				Name: "phase_rocketyard_intro.rocketyard_goto_foundry_obj._player_trigger", Family: 29}}},
		{ID: "enter-foundry", Map: 21, Phase: 1,
			Objective: "phase_foundry_arrival.foundry_interior_enter_plaguelands_generic_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "foundry-entry", Type: "trigger", Registry: 0x9d3694b6,
				Name: "hound_foundry_start_encounter_player_trigger", Family: 29}}},
	}
	foundry := roiCampaignStage{ID: "clear-foundry", Map: 21, Phase: 1,
		Objective: "phase_foundry_arrival.foundry_interior_kill_ai_generic_objective._player_objective"}
	for _, name := range []string{"hound_foundry_int_dreg_2_vandal_1_squad", "hound_foundry_int_vandal_1_squad", "hound_foundry_int_dreg_2_squad",
		"hound_foundry_int_vandal_sniper_squad", "hound_foundry_int_vandal_1_squad_1", "hound_foundry_int_vandal_2_squad", "hound_foundry_int_dreg_2_squad_1",
		"hound_foundry_int_dreg_2_squad_2", "hound_foundry_int_dreg_2_squad_3", "hound_foundry_int_shank_2_squad", "hound_foundry_int_shank_3_squad",
		"hound_foundry_int_vandal_1_dreg_2_squad", "hound_foundry_int_vandal_1_squad_2", "hound_foundry_int_vandal_1_squad_3"} {
		foundry.Witnesses = append(foundry.Witnesses, roiCampaignWitness{ID: name, Type: "squad", Registry: 0x9d3694b6, Name: name, Family: 1})
		foundry.Population = append(foundry.Population, roiCampaignPopulation{0x9d3694b6, name, "hound_foundry_int_enemy_obj", 2, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, foundry,
		roiCampaignStage{ID: "leave-foundry", Map: 21, Phase: 1,
			Objective: "phase_foundry_arrival.foundry_goto_bluff_obj._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "bluff-route", Type: "trigger", Registry: roiPlagueMission,
				Name: "phase_foundry_arrival.foundry_goto_bluff_obj._player_trigger", Family: 29}}},
		roiCampaignStage{ID: "capture-bunker", Map: 1, Phase: 2,
			Objective: "phase_bluff_plaguelands.bluff_goto_bunker_objective._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "bunker-route", Type: "trigger", Registry: roiPlagueMission,
				Name: "phase_bluff_plaguelands.bluff_goto_bunker_objective._player_trigger", Family: 29}}})
	bunker := roiCampaignStage{ID: "enter-bunker", Map: 4, Phase: 3,
		Objective: "phase_bunker_takedown.bunker_go_to_gun_obj._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "bunker-guns", Type: "trigger", Registry: roiPlagueMission,
			Name: "phase_bunker_takedown.bunker_go_to_gun_obj._player_trigger", Family: 29}}}
	for _, name := range []string{"hound_bunker_ext_vandal_1_squad", "hound_bunker_ext_serv_1_vandal_2_squad", "hound_bunker_ext_vandal_1_shank_3_squad",
		"hound_bunker_ext_capt_2_squad", "hound_bunker_ext_dreg_2_squad", "hound_bunker_ext_dreg_2_squad_2"} {
		bunker.Population = append(bunker.Population, roiCampaignPopulation{roiPlagueBunker, name, "hound_bunker_ext_enemy_obj", 2, 0, nil})
	}
	generators := roiCampaignStage{ID: "destroy-shield-generators", Map: 4, Phase: 3,
		Objective: "phase_bunker_takedown.bunker_destroy_generators_generic_obj._player_objective",
		Witnesses: []roiCampaignWitness{
			{ID: "generator-one", Type: "bound-object-dead", Registry: roiPlagueBunker, Name: "bunker_int_destruct_1.o_siva_tendril_cloud", Family: 4},
			{ID: "generator-two", Type: "bound-object-dead", Registry: roiPlagueBunker, Name: "bunker_int_destruct_2.o_siva_tendril_cloud", Family: 4},
		}}
	for _, name := range []string{"hound_bunker_int_dreg_2_squad", "hound_bunker_int_vandal_1_dreg_2_squad", "hound_bunker_int_capt_1_squad",
		"hound_bunker_int_vandal_1_squad", "hound_bunker_int_shank_1_dreg_1_squad", "hound_bunker_int_shank_5_squad"} {
		generators.Population = append(generators.Population, roiCampaignPopulation{roiPlagueBunker, name, "hound_bunker_int_enemy_obj", 2, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, bunker, generators,
		roiCampaignStage{ID: "reach-trenches", Map: 4, Phase: 3,
			Objective: "phase_bunker_takedown.bunker_go_to_trenches_obj._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "trenches-route", Type: "trigger", Registry: roiPlagueMission,
				Name: "phase_bunker_takedown.bunker_go_to_trenches_obj._player_trigger", Family: 29}}},
		roiCampaignStage{ID: "assault-fortifications", Map: 20, Phase: 4,
			Objective: "phase_trenches_infiltrate.trenches_go_to_exterior_obj._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "gun-emplacements", Type: "trigger", Registry: roiPlagueMission,
				Name: "phase_trenches_infiltrate.trenches_go_to_exterior_obj._player_trigger", Family: 29}}})
	guns := roiCampaignStage{ID: "disable-guns", Map: 20, Phase: 4,
		Objective: "phase_trenches_infiltrate.trenches_destroy_aaguns_generic_obj._player_objective",
		Witnesses: []roiCampaignWitness{
			{ID: "gun-one", Type: "bound-object-dead", Registry: roiPlagueTrenches, Name: "turret_aagun_destruct_1.o_siva_tendril_cloud", Family: 4},
			{ID: "gun-two", Type: "bound-object-dead", Registry: roiPlagueTrenches, Name: "turret_aagun_destruct_2.o_siva_tendril_cloud", Family: 4},
			{ID: "gun-three", Type: "bound-object-dead", Registry: roiPlagueTrenches, Name: "turret_aagun_destruct_3.o_siva_tendril_cloud", Family: 4},
		}}
	for _, name := range []string{"hound_trenches_dreg_2_capt_1_squad", "hound_trenches_vandal_2_shank_1_squad", "hound_trenches_shank_2_capt_1_squad",
		"hound_trenches_capt_1_squad_1", "hound_trenches_capt_1_squad_2", "hound_trenches_capt_1_squad_3", "hound_trenches_dreg_3_squad"} {
		guns.Population = append(guns.Population, roiCampaignPopulation{roiPlagueTrenches, name, "hound_bunker_trenches_enemy_obj", 1, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, guns,
		roiCampaignStage{ID: "destroy-walker", Map: 20, Phase: 5,
			Objective: "phase_trenches_destroy.trenches_kill_tank_generic_obj._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "perfected-walker", Type: "actor", Registry: roiPlagueTrenches,
				Name: "hound_trenches_siva_tank_squad__tank", Family: 2, Combatant: 0x95e05fbd}},
			Population: []roiCampaignPopulation{{roiPlagueTrenches, "hound_trenches_siva_tank_squad", "hound_bunker_sivatank_enemy_obj", 1, 0,
				[]missionFixedActorDefinition{{Name: "hound_trenches_siva_tank_squad__tank", SquadIndex: 36, MemberNameHash: 0xbf231591, State: ActorSensorState{Enabled: true}}}}}})
	return chapter
}

func roiPlaguelandsInitialObjects(scene packageSceneDefinition) ([]storySensorCommand, error) {
	if scene.MapBubble != 4 || scene.StateIndex != 0 {
		return nil, nil
	}
	return []storySensorCommand{{Role: 1, Registry: roiPlagueBunker, Name: "bunker_int_shield_barrier", Family: 4,
		State: ObjectInitialState{Enabled: true}}}, nil
}

func roiPlaguelandsMechanics(stage *roiCampaignStage, state map[string]any, index int32) ([]storySensorCommand, error) {
	if index == 32 {
		earned, _ := state["earnedStages"].(map[string]any)
		// F22:37 binds the F4:1 placement. Its render and collision components
		// require position_off, which the device deselects at motion 1.
		return []storySensorCommand{deviceControllerMotion(roiPlagueBunker, "bunker_int_shield_barrier_device",
			earned["destroy-shield-generators"] == true)}, nil
	}
	if index != 160 {
		return nil, nil
	}
	var commands []storySensorCommand
	for _, gun := range []struct{ name, proof string }{
		{"hound_turret_aa_gun_1", "gun-one"}, {"hound_turret_aa_gun_2", "gun-two"}, {"hound_turret_aa_gun_3", "gun-three"},
	} {
		commands = append(commands, deviceControllerMotion(roiPlagueTrenches, gun.name,
			!roiPlagueArtilleryDisabled(stage.ID, state, gun.proof)))
	}
	return commands, nil
}

func roiPlagueArtilleryDisabled(stage string, state map[string]any, name string) bool {
	earned, _ := state["earnedStages"].(map[string]any)
	proofs, _ := state["stageProofs"].(map[string]any)
	return earned["disable-guns"] == true || stage == "disable-guns" && proofs["bound-object-dead/"+name] == true
}
