package bap

import "testing"

func TestROITombChamberPassage(t *testing.T) {
	stage := &roiCampaignStage{ID: "enter-siva-chamber", Map: 19}
	for _, sample := range []struct {
		name    string
		proof   map[string]any
		blocked bool
	}{
		{"inner door open", map[string]any{"open-inner-vault": true}, true},
		{"chamber door open", map[string]any{"open-chamber-door": true}, false},
		{"escape complete", map[string]any{"open-chamber-door": true, "escape-explosion": true}, true},
	} {
		t.Run(sample.name, func(t *testing.T) {
			commands, err := roiTombMechanics(stage, map[string]any{"earnedStages": sample.proof}, 152)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				key, err := command.sensorKey(roiTombCatalog)
				if err != nil || key != (StorySensorKey{Key: roiTombSiteSix, Variant: 4, Index: 9}) {
					continue
				}
				state, ok := command.State.(ObjectInitialState)
				if !ok || state.Enabled != sample.blocked {
					t.Fatalf("chamber collision state = %+v, want blocked %t", command.State, sample.blocked)
				}
				return
			}
			t.Fatal("missing chamber collision object")
		})
	}
}

func TestROITombOuterVaultMovesTheBoundDoor(t *testing.T) {
	const name = "seraph_giant_door1_object"
	// The native Titan struck this leaf after earning its approach monitor.
	// In the object's 56578 consumer, the third argument drives physical motion.
	leaf := StorySensorKey{Key: roiTombSiteSix, Variant: 4, Index: 1}
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{
		leaf: ObjectInitialState{Enabled: true},
	}}
	proofs := map[string]any{}
	stage := &roiCampaignStage{ID: "open-inner-vault", Map: 19}
	project := func(target float32) {
		t.Helper()
		commands, err := roiTombMechanics(stage, map[string]any{"earnedStages": proofs}, 152)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Name != name {
				continue
			}
			key, err := command.sensorKey(roiTombCatalog)
			if err != nil || key != leaf {
				t.Fatalf("outer door resolved to %v: %v", key, err)
			}
			next, err := core.deviceTargetState(key, command.DeviceTargets)
			if err != nil {
				t.Fatal(err)
			}
			object := next.(ObjectInitialState)
			if len(object.Arguments) != 1 || object.Arguments[0].Fields == nil {
				t.Fatal("missing vault door motion argument")
			}
			fields := object.Arguments[0].Fields
			if !object.Enabled || fields.Channel2Revision <= 0 || fields.Channel2Target != target {
				t.Fatalf("expected physical target %v on the bound vault door, got %+v", target, fields)
			}
			core.MissionAuthority[key] = object
			return
		}
		t.Fatal("missing outer vault door")
	}
	project(0)
	proofs["open-outer-vault"] = true
	project(1)
	proofs["escape-explosion"] = true
	project(0)
}

func TestROITombForgeDoorScopeAndEarnedEndpoint(t *testing.T) {
	const forgeRegistry uint32 = 0xd13d9c8f
	stage := &roiCampaignStage{ID: "reach-siva-complex", Map: 19}
	for _, test := range []struct {
		name   string
		slice  int32
		earned bool
		count  int
		target float32
	}{
		{"keep", 48, true, 0, 0},
		{"forge before reactor", 144, false, 1, 1},
		{"forge after reactor", 144, true, 1, 0},
		{"warrens", 64, true, 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := map[string]any{"earnedStages": map[string]any{"reset-reactor": test.earned}}
			commands, err := roiTombMechanics(stage, state, test.slice)
			if err != nil {
				t.Fatal(err)
			}
			var found int
			for _, command := range commands {
				if command.Name != "d_tdome_door" && command.Name != "thunderdome_door_device" {
					continue
				}
				found++
				targets := command.DeviceTargets
				if command.Role != 1 || command.Registry != forgeRegistry || command.Name != "d_tdome_door" ||
					command.Family != 22 || len(targets) != 1 ||
					targets[0] != (DeviceChannelTarget{Channel: deviceControllerMotionChannel, Target: test.target}) {
					t.Fatalf("wrong Forge demand: %+v", command)
				}
			}
			if found != test.count {
				t.Fatalf("got %d door demands, want %d", found, test.count)
			}
		})
	}
}
