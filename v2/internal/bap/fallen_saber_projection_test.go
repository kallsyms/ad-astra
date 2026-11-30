package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberProjectionScopesAndCarryContract(t *testing.T) {
	t.Parallel()
	definition := fallenSaberDefinition()
	if definition.MissionLevel != 36 || definition.Global.InitialInsertion != 88 ||
		definition.Global.PrimaryChecksum != 0x3cfb03d3 {
		t.Fatal("ordinary SABER launch lost installed identity", definition)
	}
	for name := range definition.Checkpoints.Scenes {
		if _, err := definition.Checkpoints.Generate(name); err != nil {
			t.Fatalf("checkpoint %s: %v", name, err)
		}
	}
	spec := fallenSaberSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range spec.Definition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "objective.complete" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := fallenSaberEffects(game.Command{Type: capability.Type, Objective: name},
				map[string]any{"warsatRevision": float64(1), "shoreScanRevision": float64(1), "shoreScanComplete": true})
			if err != nil {
				t.Fatalf("%s/%s: %v", capability.Type, name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey(spec.Catalog); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
				if command.DeviceTargets == nil && command.ActorArguments == nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatalf("%s/%s: %v", name, command.Name, err)
					}
				}
			}
		}
	}
}

func TestFallenSaberNativeMotionChannelAndInitialSafety(t *testing.T) {
	t.Parallel()
	for _, mapBubble := range []int32{15, 16, 5} {
		scene, err := destinationPackageScene("fallen-saber", mapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		_, commands, err := fallenSaberInitial(scene)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("fallen-saber"); err != nil {
				t.Fatal(err)
			}
			if _, err := command.State.record(false); err != nil {
				t.Fatal(err)
			}
			if command.Name == "specops_carry_seraph.interact_object" || command.Name == "specops_carry_seraph.carry_object" {
				if command.State.(ObjectInitialState).Enabled {
					t.Fatal("unproven pickup/deposit authorization enabled at constructor", command)
				}
			}
		}
	}
	initial := saberDeviceInitial(saberWarsat, "device_hive_shore_door", false)
	key, err := initial.sensorKey("fallen-saber")
	if err != nil {
		t.Fatal(err)
	}
	core := selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: initial.State}}
	opened, err := core.deviceControllerTargetState(key, deviceControllerMotion(saberWarsat, initial.Name, true).DeviceTargets)
	if err != nil {
		t.Fatal(err)
	}
	if opened.Channels[0].Target != 1 || opened.Channels[0].Revision != 2 ||
		opened.Channels[1].Revision != 0 || opened.Channels[2].Revision != 0 {
		t.Fatal("family22 door updated non-motion channels", opened)
	}
}

func TestFallenSaberWarsatGhostArmsNativeAcknowledgement(t *testing.T) {
	t.Parallel()
	commands, err := fallenSaberObjective("warsat_deploy", map[string]any{"warsatRevision": float64(2)})
	if err != nil {
		t.Fatal(err)
	}
	armed := 0
	filterCount := 0
	var playerFilter StorySensorKey
	for _, command := range commands {
		if command.Name == "pf_private_countdown_hive_shore._object_filter" {
			filterCount++
			playerFilter, err = command.sensorKey("fallen-saber")
			if err != nil {
				t.Fatal(err)
			}
			state := command.State.(ObjectFilterState)
			if len(state.Predicates) != 1 || state.Predicates[0] != (PlayerFilterPredicate{Operation: ObjectFilterInclude}) {
				t.Fatal("Warsat filter does not include players", state)
			}
			continue
		}
		if command.Name != "pf_private_countdown_hive_shore.o_event_countdown_object_spawner" {
			continue
		}
		armed++
		state := command.State.(ObjectInitialState)
		if !state.Enabled || len(state.Arguments) != 2 || !command.Restart {
			t.Fatal("Warsat Ghost object was not armed", state)
		}
		capture := state.Arguments[1].Capture
		if capture == nil || capture.Revision != 2 || capture.ResetRevision != 4 || !capture.HoldReset ||
			capture.Filter == nil || *capture.Filter != playerFilter {
			t.Fatal("deployment did not hold the native capture reset", capture)
		}
		filter := state.Arguments[0].Filter
		if filter == nil || filter.Field0 != 1 || filter.Reference == nil ||
			*filter.Reference != playerFilter || filter.Field2 != 2 || filter.Field3 {
			t.Fatal("Ghost arming did not retain inactive native acknowledgement", filter)
		}
	}
	if armed != 1 || filterCount != 1 {
		t.Fatal("Warsat Ghost arming/filter count", armed, filterCount)
	}
	if _, err := fallenSaberObjective("warsat_deploy", nil); err == nil {
		t.Fatal("Ghost deployment accepted a missing attempt revision")
	}
	commands, err = fallenSaberObjective("warsat", map[string]any{"warsatRevision": float64(2), "downloadMilliseconds": float64(1000)})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name != "pf_private_countdown_hive_shore.o_event_countdown_object_spawner" {
			continue
		}
		state := command.State.(ObjectInitialState)
		if len(state.Arguments) != 2 || state.Arguments[0].Filter == nil || !state.Arguments[0].Filter.Field3 ||
			state.Arguments[1].Capture == nil || state.Arguments[1].Capture.HoldReset || state.Arguments[1].Capture.ResetRevision != 5 {
			t.Fatal("real Ghost acknowledgment did not release capture without changing attempt", state)
		}
	}
}
