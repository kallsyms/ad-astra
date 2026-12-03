package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIStrikeInstalledControllersAndProjection(t *testing.T) {
	if err := validateOrbisActivityDefinition(roiWretchedEyeSelection, roiWretchedEyeDefinition()); err != nil {
		t.Fatal(err)
	}
	if _, err := roiStrikeSpec().resolve(); err != nil {
		t.Fatal(err)
	}
	scenes, err := loadPackageSceneCatalog(roiStrikeCatalog)
	if err != nil || len(scenes) != 26 {
		t.Fatal("installed source scene coverage", len(scenes), err)
	}
	for _, scene := range scenes {
		annotations, commands, err := roiStrikeInitialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: roiStrikeCatalog, Role: SelectedAccountPrimaryStream}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			t.Fatalf("Current%d/%d: %v", scene.MapBubble*8, scene.StateIndex, err)
		}
	}
	state := map[string]any{"nodes": map[string]any{}, "cleared": map[string]any{}}
	for _, capability := range game.WretchedEyeDefinition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if name == "strike.retire-cleared" || name == "strike.cohort.recover" || name == "strike.carry.changed" || name == "strike.carry.recover" || name == "hoard-publish" {
				continue
			}
			commands, err := roiStrikeEffects(game.Command{Type: capability.Type, Objective: name}, state)
			if err != nil {
				t.Fatalf("%s/%s: %v", capability.Type, name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey(roiStrikeCatalog); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if command.State != nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatalf("%s/%s: %v", name, command.Name, err)
					}
				}
			}
		}
	}
}

func TestROIStrikeRestoresInnerDoorBeforeCaptain(t *testing.T) {
	cases := []struct {
		name           string
		nodes          map[string]any
		bunkerComplete bool
		want           float32
	}{
		{name: "A outstanding", nodes: map[string]any{"b": true, "c": true}},
		{name: "B outstanding", nodes: map[string]any{"a": true, "c": true}},
		{name: "C outstanding", nodes: map[string]any{"a": true, "b": true}},
		{name: "Captain pending", nodes: map[string]any{"a": true, "b": true, "c": true}, want: 1},
		{name: "older completed checkpoint", bunkerComplete: true, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			commands, err := roiStrikeRestoreBunker(map[string]any{
				"nodes":          tc.nodes,
				"outerOpen":      true,
				"bunkerComplete": tc.bunkerComplete,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				if command.Name != "d_bunker_door_inner" {
					continue
				}
				if len(command.DeviceTargets) != 1 || command.DeviceTargets[0].Target != tc.want {
					t.Fatalf("inner door targets = %+v, want one target at %v", command.DeviceTargets, tc.want)
				}
				return
			}
			t.Fatal("inner door command missing")
		})
	}
}

func TestROIStrikeNodesKeepOneLocationPerGroupAndEarnedBarrier(t *testing.T) {
	state := map[string]any{"nodes": map[string]any{}, "cleared": map[string]any{}}
	for _, command := range roiStrikeNodeCommands("bunker", state) {
		object := command.State.(ObjectInitialState)
		if object.Enabled != (command.Name == roiStrikeNodes[0].Name) || command.Restart {
			t.Fatal("unearned inner node admitted or living generation replaced", command)
		}
	}
	state["nodes"] = map[string]any{"d": true, "e": true}
	commands, err := roiStrikeRestoreSilos(state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == "d_final_panel" && (len(command.DeviceTargets) != 1 || command.DeviceTargets[0].Target != 0) {
			t.Fatal("two nodes opened the three-node barrier")
		}
	}
	state["nodes"].(map[string]any)["f"] = true
	commands, err = roiStrikeRestoreSilos(state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == "d_final_panel" && (len(command.DeviceTargets) != 1 || command.DeviceTargets[0].Target != 1) {
			t.Fatal("earned final barrier was not restored")
		}
	}
}
