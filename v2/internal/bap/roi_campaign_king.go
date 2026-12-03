package bap

import "fmt"

const (
	roiKingMission      uint32 = 0x898e3eb8
	roiKingWorld        uint32 = 0x85519f31
	roiKingLandingSpawn uint32 = 0x9f973f52
	roiKingCatalog             = "orbis56578_roi_king_of_the_mountain"
)

func roiCampaignActivityDefinitions() map[DirectorSelection]activityDefinition {
	definitions := map[DirectorSelection]activityDefinition{}
	for _, chapter := range []roiCampaignChapter{roiKingChapter(), roiWallsChapter(), roiDownloadChapter(), roiPlaguelandsChapter(), roiTombChapter()} {
		definitions[chapter.Selection] = chapter.definition()
	}
	return definitions
}

func roiKingChapter() roiCampaignChapter {
	chapter := roiCampaignChapter{
		Kind: "king-of-the-mountain", Symbol: "mission_pug", Catalog: roiKingCatalog, Destination: "observatory_iron",
		Selection: DirectorSelection{ActivityHash: 103493304, ActivityType: 1686739444}, Index: 387,
		Primary: 0xa4029fc2, Public: 0xf656dbb7, Bubbles: 2,
		// The source's only opening F6 is state1 on the same map as the
		// gondola/player insertion. State2 owns the distinct ending F6.
		// Map1's source group9f973f52 is uniquely colocated with the placed
		// opening landing cinematic. The empty/default group instead settles at
		// the upper Temple, as observed in the first native run. The association
		// is a spatial source inference, subsequently confirmed by native landing
		// and movement. See roi-king-spawn-contract.json.
		Initial: 9, Playable: 8, InitialSpawn: roiKingLandingSpawn, Registry: roiKingMission,
		Opening:        "phase_landing_cinematic.bookened_cine_220_lnd._cinematic",
		Phases:         []uint32{0xddde0f44, 0xa4843254, 0x59560c45, 0x79ca3cce, 0xddbb0394, 0x148751b9, 0x63dff801},
		InitialObjects: roiKingInitialObjects, Mechanics: roiKingMechanics,
		// These are the installed map1 groups pug, pug_mountaintop and pug_end.
		// Publish them only after the preceding route is actually earned; a
		// normal revive must not return a later objective to the lower station.
		RespawnGroups: map[string]roiCampaignRespawnGroup{
			"ascend-mountain":       {Name: 0x367749bf, Prerequisite: "escape-gondola"},
			"defend-mountaintop":    {Name: 0x8c8553cc, Prerequisite: "ascend-mountain"},
			"reach-temple":          {Name: 0x8c8553cc, Prerequisite: "defend-mountaintop"},
			"eliminate-worshippers": {Name: 0x351e4961, Prerequisite: "reach-temple"},
			"defeat-sepiks":         {Name: 0x351e4961, Prerequisite: "eliminate-worshippers"},
		},
	}
	intro := roiCampaignStage{ID: "capture-observatory", Map: 1, Phase: 1,
		Objective: "phase_intro_to_gondola.obj_goto_gondola._player_objective",
		// The installed approach trigger references tv_gondola. Retail proceeds
		// from reaching this station to a separate Ghost power-box interaction;
		// neither source establishes depletion of every nearby squad as a gate.
		// See roi-king-gondola-approach-contract.json for the source/inference split.
		Witnesses: []roiCampaignWitness{{ID: "gondola-approach", Type: "trigger", Registry: roiKingMission,
			Name: "phase_intro_to_gondola.pt_gondola", Family: 29}}}
	for _, name := range []string{"sq_intro_shanks", "sq_study_dreg01", "sq_study_dreg02", "sq_study_dreg03", "sq_study_dreg04", "sq_gondola_defense"} {
		full := "phase_intro_to_gondola." + name
		intro.Witnesses = append(intro.Witnesses, roiCampaignWitness{ID: name, Type: "squad", Registry: roiKingMission, Name: full, Family: 1, Optional: true})
		intro.Population = append(intro.Population, roiCampaignPopulation{roiKingMission, full, "phase_intro_to_gondola.obj_gondola", 1, 0, nil})
	}
	chapter.Stages = append(chapter.Stages, intro,
		roiCampaignStage{ID: "restart-gondola", Map: 1, Phase: 1,
			Objective: "phase_gondola.obj_start_gondola._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "gondola-power", Type: "ghost-link", Registry: roiKingMission,
				Name: "phase_intro_to_gondola.gl_gondola_power_box", Family: 63}}},
		roiCampaignStage{ID: "ride-gondola", Map: 1, Phase: 2,
			Objective: "phase_gondola.obj_ride_the_gondola._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "gondola-start", Type: "ghost-link", Registry: roiKingMission,
				Name: "phase_gondola.gl_gondola_start", Family: 63}}})
	escape := roiCampaignStage{ID: "escape-gondola", Map: 1, Phase: 2,
		Objective: "phase_gondola.obj_escape_gondola._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "escape-gondola", Type: "trigger", Registry: roiKingMission,
			Name: "phase_gondola.obj_escape_gondola._player_trigger", Family: 29}}}
	for _, name := range []string{"sq_ridgeline_1", "sq_ridgeline_2", "sq_ridgeline_3", "sq_ridgeline_3_a", "sq_ridgeline_3_b", "sq_ridgeline_4", "sq_ridgeline_5", "sq_ridgeline_6", "sq_ridgeline_7", "sq_ridgeline_8"} {
		escape.Population = append(escape.Population, roiCampaignPopulation{roiKingMission, "phase_gondola." + name, "phase_gondola.obj_gondola", 1, 0, nil})
	}
	// The installed skiff owns the gondola attack. Its source routing is
	// allocated during the escape; it is not a required kill quota.
	escape.Population = append(escape.Population, roiCampaignPopulation{roiKingWorld, "sq_dropship_gondola_destroy", "obj_observatory", 1, 0, nil})
	climb := roiCampaignStage{ID: "ascend-mountain", Map: 1, Phase: 3,
		Objective: "phase_mountain_climb.obj_ascend_mountain._player_objective",
		Witnesses: []roiCampaignWitness{{ID: "ascend-mountain", Type: "trigger", Registry: roiKingMission,
			Name: "phase_mountain_climb.obj_ascend_mountain._player_trigger", Family: 29}}}
	for _, name := range []string{"sq_campfire_0", "sq_campfire_1", "sq_campfire_2", "sq_campfire_3"} {
		climb.Population = append(climb.Population, roiCampaignPopulation{roiKingMission, "phase_mountain_climb." + name, "phase_mountain_climb.obj_mountain_climb", 2, 0, nil})
	}
	defend := roiCampaignStage{ID: "defend-mountaintop", Map: 1, Phase: 4,
		Objective: "phase_mountain_top.obj_mountain_clear._player_objective",
		// Retail permits passing the stealth ambush. Keep those fixed actors,
		// but require the landing-pad guards rather than an unsupported stealth
		// kill quota. See roi-king-mountaintop-spatial.json and the retail transcript.
		Witnesses: []roiCampaignWitness{{ID: "mountaintop-stealth", Type: "cohort", Optional: true}}}
	// The AI interface name 3152fa45 matches the native terminal combatant;
	// source placement name 828e782b is separate. See roi-king-stealth-combatant.json.
	stealth := authoredStrikeActorCohort{ID: "mountaintop-stealth", Scene: roiCampaignSceneID(8), RecoverCancelledCheckpoint: true}
	for i := 0; i < 6; i++ {
		name := "phase_mountain_top.sq_intro_stealth"
		if i > 0 {
			name += fmt.Sprintf("_%d", i)
		}
		id := fmt.Sprintf("stealth-%d", i)
		actor := name + "__vandal"
		stealth.Actors = append(stealth.Actors, id)
		defend.Witnesses = append(defend.Witnesses, roiCampaignWitness{ID: id, Registry: roiKingMission, Name: actor, Family: 2, Combatant: 0x3152fa45})
		defend.Population = append(defend.Population, roiCampaignPopulation{roiKingMission, name, "phase_mountain_top.obj_mountain_top", 1, 0,
			[]missionFixedActorDefinition{{Name: actor, SquadIndex: 45 + i*2, MemberNameHash: 0x74bdfeeb, State: ActorSensorState{Enabled: true}}}})
	}
	for _, name := range []string{"sq_reinforce_intro", "sq_reinforce_intro_2", "sq_mountain_top_1", "sq_mountain_top_2", "sq_mountain_mid_1", "sq_mountain_mid_2", "sq_mountain_mid_3", "sq_mountain_mid_4"} {
		full := "phase_mountain_top." + name
		// Phase4 also covers the later Temple approach. These four source
		// regions lie beyond the landing-pad cluster; their phase membership
		// alone does not make them prerequisites for opening that route.
		optional := name == "sq_mountain_mid_1" || name == "sq_mountain_mid_2" || name == "sq_mountain_mid_3" || name == "sq_mountain_mid_4"
		defend.Witnesses = append(defend.Witnesses, roiCampaignWitness{ID: name, Type: "squad", Registry: roiKingMission, Name: full, Family: 1, Optional: optional})
		defend.Population = append(defend.Population, roiCampaignPopulation{roiKingMission, full, "phase_mountain_top.obj_mountain_top", 1, 0, nil})
	}
	chapter.Cohorts = append(chapter.Cohorts, stealth)
	chapter.Stages = append(chapter.Stages, escape, climb, defend,
		roiCampaignStage{ID: "reach-temple", Map: 1, Phase: 4,
			Objective: "phase_mountain_top.obj_sepiks_investigate._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "reach-temple", Type: "trigger", Registry: roiKingMission,
				Name: "phase_mountain_top.obj_sepiks_investigate._player_trigger", Family: 29}}})
	worshippers := roiCampaignStage{ID: "eliminate-worshippers", Map: 1, Phase: 4,
		Objective: "phase_mountain_top.obj_kill_worshippers._player_objective"}
	population := roiCampaignPopulation{Registry: roiKingWorld, Squad: "sq_worshippers", Objective: "obj_boss_fight", Selector: 2, Attachment: 0}
	for i, member := range []uint32{0x19c57e65, 0x19c57e66, 0x19c57e67, 0x19c57e60} {
		name, id := fmt.Sprintf("sq_worshippers__cell_%d", i+1), fmt.Sprintf("worshipper-%d", i+1)
		worshippers.Witnesses = append(worshippers.Witnesses, roiCampaignWitness{ID: id, Type: "actor", Registry: roiKingWorld, Name: name, Family: 2, Combatant: 0x54cfab9c})
		population.Actors = append(population.Actors, missionFixedActorDefinition{Name: name, SquadIndex: 31, MemberNameHash: member, State: ActorSensorState{Enabled: true}})
	}
	worshippers.Population = append(worshippers.Population, population)
	chapter.Stages = append(chapter.Stages, worshippers,
		roiCampaignStage{ID: "defeat-sepiks", Map: 1, Phase: 5,
			Objective: "phase_boss_fight.obj_kill_sepiks._player_objective",
			Witnesses: []roiCampaignWitness{{ID: "sepiks-final", Type: "actor", Registry: roiKingWorld, Name: "sq_sepiks_final__sepiks", Family: 2, Combatant: 0x274e79db}},
			Population: []roiCampaignPopulation{{roiKingWorld, "sq_sepiks_final", "obj_boss_fight", 1, 4,
				[]missionFixedActorDefinition{{Name: "sq_sepiks_final__sepiks", SquadIndex: 29, MemberNameHash: 0x624249b2, State: ActorSensorState{Enabled: true}}}}}},
		roiCampaignStage{ID: "temple-cinematic", Map: 1, Phase: 6, Cinematic: "outro", CinematicSlice: 10,
			Objective: "phase_post_mountain_clear.bookend_cine_230_cav._cinematic",
			Witnesses: []roiCampaignWitness{{ID: "outro", Type: "cinematic-retired"}}})
	return chapter
}

func roiKingInitialObjects(scene packageSceneDefinition) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, sensor := range scene.Sensors {
		if sensor.Key == "898e3eb8" && sensor.Variant == 4 && sensor.Name == "phase_gondola.o_gondola_interactable" {
			commands = append(commands, storySensorCommand{Role: 1, Registry: roiKingMission, Name: sensor.Name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
		if sensor.Key != "85519f31" || sensor.Variant != 4 {
			continue
		}
		switch sensor.Name {
		case "o_gondola", "o_gondola_shoot_1", "o_gondola_shoot_2", "o_iron_tower_gate", "o_boss_door_shoot":
			commands = append(commands, storySensorCommand{Role: 1, Registry: roiKingWorld, Name: sensor.Name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	return commands, nil
}

func roiKingMechanics(stage *roiCampaignStage, state map[string]any, index int32) ([]storySensorCommand, error) {
	if index != 8 {
		return nil, nil
	}
	earned, _ := state["earnedStages"].(map[string]any)
	gondola, gate := float32(0), float32(0)
	if earned["ride-gondola"] == true {
		gondola = 1
	}
	if earned["defend-mountaintop"] == true {
		gate = 1
	}
	// Source F22 bindings establish the devices and the family-specific motion
	// channel. Endpoint polarity and actual passenger travel need native play.
	return []storySensorCommand{
		{Role: 1, Registry: roiKingWorld, Name: "d_gondola", Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: gondola}}},
		{Role: 1, Registry: roiKingWorld, Name: "d_iron_tower_gate", Family: 22,
			DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: gate}}},
	}, nil
}
