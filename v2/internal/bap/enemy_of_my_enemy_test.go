package bap

import (
	"fmt"

	"reflect"
	"testing"
)

func TestEnemyOfMyEnemyAllDeclaredScenesConstructColdWholeLifetime(t *testing.T) {
	t.Parallel()
	definition := enemyOfMyEnemyDefinition()
	for mapID := int32(0); mapID < 20; mapID++ {
		if mapID == 7 {
			continue
		}
		t.Run(fmt.Sprint(mapID), func(t *testing.T) {
			scene, err := destinationPackageScene(definition.Catalog, mapID*8)
			if err != nil {
				t.Fatal(err)
			}
			if scene.Public == nil || *scene.Public {
				t.Fatal("private scene changed ownership")
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: enemyOfMyEnemySelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("actual cold initializer", err)
			}
			body, err := core.destinationSensorSnapshot(mapID*8, true)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			lifetimes := 0
			for _, record := range stream.Records {
				if record.Key.Variant == 16 {
					lifetimes++
					life, err := readActivityLifetimeRecord(record.initialSensorRecord)
					if err != nil || life.Phase != ActivityLifetimeInitial || life.MapBubble != mapID {
						t.Fatal("cold F16 borrowed phase map/advanced readiness", life, err)
					}
				}
			}
			if lifetimes != 1 {
				t.Fatal("missing unique lifetime", lifetimes)
			}
			for _, authority := range core.MissionAuthority {
				switch state := authority.(type) {
				case GhostLinkState:
					if state.Enabled {
						t.Fatal("cold scanner armed")
					}
				case ActorSensorState:
					if state.Enabled {
						t.Fatal("cold Echo armed")
					}
				}
			}
		})
	}
}

func TestEnemyOfMyEnemyProjectionKeepsPhysicalMotionAndScanScope(t *testing.T) {
	t.Parallel()
	commands, err := enemyOfMyEnemyDoorCommands(map[string]any{"scene": "hold", "hullCleared": true, "terminalScanned": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 4 {
		t.Fatal("expected four local physical door aliases", len(commands))
	}
	for _, command := range commands {
		if command.Family != 22 || len(command.DeviceTargets) != 1 || command.DeviceTargets[0].Channel != deviceControllerMotionChannel {
			t.Fatal("physical motion used object argument/another channel", command)
		}
		if _, err := command.sensorKey("enemy-of-my-enemy"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := enemyOfMyEnemyScanCommands(map[string]any{"scene": "hull", "scanRevision": float64(1)}); err == nil {
		t.Fatal("foreign scan scene accepted")
	}
	state := map[string]any{"scene": "mausoleum", "phase": "other-statues", "terminalScanned": true, "firstStatueScanned": true, "scanRevision": float64(2), "otherStatuesScanned": map[string]any{"statue:1": true}}
	commands, err = enemyOfMyEnemyScanCommands(state)
	if err != nil {
		t.Fatal(err)
	}
	enabled := 0
	for _, command := range commands {
		if command.PlayerTokens != nil {
			t.Fatal("sentinel Ghost object acquired player interaction tokens")
		}
		if ghost, ok := command.State.(GhostLinkState); ok {
			if ghost.RestartRevision != 2 {
				t.Fatal("old scan challenge restored")
			}
			if ghost.Enabled {
				enabled++
			}
			if command.Name == "gl_statues[1]" && ghost.Enabled {
				t.Fatal("earned statue rearmed")
			}
		}
	}
	if enabled != 8 {
		t.Fatal("expected only the eight unscanned other statues", enabled)
	}
	if _, err := enemyOfMyEnemyPopulation("echo", state); err == nil {
		t.Fatal("Echo allocated before containment")
	}
	state["phase"] = "echo"
	state["containmentCleared"] = true
	commands, err = enemyOfMyEnemyPopulation("echo", state)
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 2 || !reflect.DeepEqual(*commands[0].State.(SquadSensorState).DesiredMemberCounts, []int16{0}) || !commands[1].State.(ActorSensorState).Enabled {
		t.Fatal("fixed Echo acquired duplicate dynamic demand", commands)
	}
}

func TestEnemyOfMyEnemyEarnedPhaseBeforeBoundaryRetainsActualSceneMap(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		id, scene string
		mapID     int32
	}{{"enter-hold", "hull", 1}, {"wall", "hold", 12}, {"first-statue", "mausoleum", 19}} {
		commands, err := enemyOfMyEnemyObjective(test.id, map[string]any{"scene": test.scene})
		if err != nil {
			t.Fatal(err)
		}
		life := commands[0].State.(ActivityLifetimeState)
		if life.MapBubble != test.mapID {
			t.Fatal("earned phase published foreign scene map", test, life)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("enemy-of-my-enemy"); err != nil {
				t.Fatal("foreign objective controller", test, err)
			}
		}
	}
}
