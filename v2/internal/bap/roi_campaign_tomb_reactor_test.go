package bap

import "testing"

func TestROITombReactorSourceCommandsAndRetry(t *testing.T) {
	scene, err := destinationPackageScene("orbis56578_roi_the_iron_tomb", 136)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := roiTombReactorInitial(scene)
	if err != nil || len(initial) != 10 {
		t.Fatal("source reactor closure", initial, err)
	}
	for _, command := range initial {
		if _, err := command.sensorKey("orbis56578_roi_the_iron_tomb"); err != nil {
			t.Fatal("command does not name an installed sensor", err)
		}
		if _, err := command.State.record(false); err != nil {
			t.Fatal("unserializable reactor command", err)
		}
		if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
			t.Fatal("cold reactor authorized a pickup/deposit", command)
		}
	}
	stage := &roiCampaignStage{ID: "reset-reactor"}
	state := map[string]any{"phase": "reset-reactor", "stageProofs": map[string]any{}}
	commands, err := roiTombReactorCommands(stage, state, 136)
	if err != nil {
		t.Fatal(err)
	}
	check := func(id string, enabled bool) {
		t.Helper()
		for _, command := range commands {
			if command.Name == id {
				object := command.State.(ObjectInitialState)
				if object.Enabled != enabled || command.Restart {
					t.Fatal("incorrect per-cell lifetime", command)
				}
				return
			}
		}
		t.Fatal("missing cell", id)
	}
	check("carry1_object", true)
	check("carry2_object", true)
	state["stageProofs"].(map[string]any)["carry-deposit/reactor-cell-one-deposit"] = true
	commands, err = roiTombReactorCommands(stage, state, 136)
	if err != nil {
		t.Fatal(err)
	}
	check("carry1_object", false)
	check("carry2_object", true)
	// The real checkpoint retry clears current-stage proofs. It must allocate
	// the two pickups again rather than retaining the interrupted deposit.
	state["stageProofs"] = map[string]any{}
	commands, err = roiTombReactorCommands(stage, state, 136)
	if err != nil {
		t.Fatal(err)
	}
	check("carry1_object", true)
	check("carry2_object", true)
	state["earnedStages"] = map[string]any{"reset-reactor": true}
	commands, err = roiTombReactorCommands(&roiCampaignStage{ID: "reach-fortress"}, state, 136)
	if err != nil {
		t.Fatal(err)
	}
	check("carry1_object", false)
	check("carry2_object", false)
}

func TestROITombReactorEarnedDepositRetiresOnlyHeldCellOnce(t *testing.T) {
	spec := roiTombChapter().spec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	const character uint64 = 0x2000000011f35ec8
	core := &selectedAccountCore{Catalog: spec.Catalog, ClientSceneInitialized: true,
		Admission: &ActivityAdmissionLayout{Registry: storyCommonRegistry, FirstPlayer: 5, PlayerSlots: 16},
		MissionAuthority: map[StorySensorKey]missionSensorState{
			{storyCommonRegistry, 12, 5}: missionPlayerState{initialPlayerSensorState(character)},
		}}
	scene, err := destinationPackageScene(spec.Catalog, 136)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := roiTombReactorInitial(scene)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range initial {
		key, err := command.sensorKey(spec.Catalog)
		if err != nil {
			t.Fatal(err)
		}
		if object, ok := command.State.(ObjectInitialState); ok {
			object.Generation = 7
			if command.Name == "carry1_object" || command.Name == "carry2_object" {
				object.Enabled = true
			}
			command.State = object
		}
		core.MissionAuthority[key] = command.State
	}
	state := map[string]any{"scene": "slice-136", "phase": "reset-reactor",
		"carryRevisions": map[string]any{"reactor-cell-one": float64(2)},
		"stageProofs":    map[string]any{},
		"objects": map[string]any{"reactor-cell-one": map[string]any{
			"hasLiveEntity": true, "hasParent": true, "generation": float64(7), "authorityGeneration": float64(7),
			"parentCharacterKey": "2000000011f35ec8", "parentPlayerSensor": map[string]any{
				"registry": float64(storyCommonRegistry), "family": float64(12), "index": float64(5)},
		}},
	}
	activity := &activityInstance{sockets: [4]*Session{{selectedCore: core}}}
	apply := func(commands []storySensorCommand) {
		t.Helper()
		for _, command := range commands {
			key, err := command.sensorKey(spec.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal("actual carry authority application", err)
			}
		}
	}
	commands, err := activity.authoredStrikeCarryCommands(state, spec.Carries, scenes, nil)
	if err != nil {
		t.Fatal(err)
	}
	apply(commands)
	one := core.MissionAuthority[StorySensorKey{roiTombReactorRegistry, 4, 7}].(ObjectInitialState)
	two := core.MissionAuthority[StorySensorKey{roiTombReactorRegistry, 4, 11}].(ObjectInitialState)
	if !one.Enabled || two.Enabled {
		t.Fatal("one held cell authorized the wrong terminal", one, two)
	}
	state["stageProofs"].(map[string]any)["carry-deposit/reactor-cell-one-deposit"] = true
	commands, err = activity.authoredStrikeCarryCommands(state, spec.Carries, scenes, nil)
	if err != nil {
		t.Fatal(err)
	}
	retires := 0
	for _, command := range commands {
		if command.Restart {
			retires++
			if command.Name != "carry1_object" || command.State.(ObjectInitialState).Enabled {
				t.Fatal("deposit retired a foreign pickup", command)
			}
		}
	}
	if retires != 1 {
		t.Fatal("earned deposit did not consume its native pickup once", commands)
	}
	apply(commands)
	consumed := core.MissionAuthority[StorySensorKey{roiTombReactorRegistry, 4, 5}].(ObjectInitialState)
	if consumed.Enabled || consumed.Generation != 8 {
		t.Fatal("earned deposit did not advance only its attached native lifetime", consumed)
	}
	commands, err = activity.authoredStrikeCarryCommands(state, spec.Carries, scenes, nil)
	if err != nil || len(commands) != 0 {
		t.Fatal("duplicate proof restarted or reauthorized the pickup", commands, err)
	}
	if !core.MissionAuthority[StorySensorKey{roiTombReactorRegistry, 4, 9}].(ObjectInitialState).Enabled {
		t.Fatal("first deposit consumed the second cell")
	}
}
