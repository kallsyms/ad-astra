package bap

import (
	"fmt"

	"testing"
)

func TestPrometheanCodeAllDeclaredColdConstructorsPublishTheirOwnMapAndPrimaryToken(t *testing.T) {
	t.Parallel()
	d := prometheanCodeDefinition()
	for mapID := int32(0); mapID < 22; mapID++ {
		t.Run(fmt.Sprint(mapID), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, mapID*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: prometheanCodeSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("actual initializer", err)
			}
			if key := core.primaryPlayerSensorKey(); key != (StorySensorKey{storyCommonRegistry, 12, 5}) {
				t.Fatal("primary F12 selected public group1 or another player", key)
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
				if record.Key.Variant != 16 {
					continue
				}
				lifetimes++
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.Phase != ActivityLifetimeInitial || life.MapBubble != mapID {
					t.Fatal("cold whole F16 borrowed another map or readiness", life, err)
				}
			}
			if lifetimes != 1 {
				t.Fatal("missing unique primary lifetime", lifetimes)
			}
			for _, authority := range core.MissionAuthority {
				if scanner, ok := authority.(GhostLinkState); ok && scanner.Enabled {
					t.Fatal("cold constructor enabled a future scan")
				}
			}
			if scene.Public == nil {
				t.Fatal("scene has no declared service ownership")
			}
			if *scene.Public {
				world, err := destinationPackageScene(d.WorldCatalog, mapID*8)
				if err != nil {
					t.Fatal(err)
				}
				player, err := world.sensorNamed("eaaf16e2", "players[0]", 12)
				if err != nil || !sensorResourceScopeAllows(player, SelectedAccountCurrentWorldStream) || sensorResourceScopeAllows(player, SelectedAccountPrimaryStream) {
					t.Fatal("public world player lost Role2 scope", player, err)
				}
			}
		})
	}
}

func TestPrometheanCodeProjectionRequiresEarnedLocalSceneAndUsesPhysicalMotion(t *testing.T) {
	t.Parallel()
	for _, state := range []map[string]any{
		{"scene": "bunker", "bunkerCleared": true, "depthsCleared": true, "phase": "codes", "scanRevision": float64(1)},
		{"scene": "mine", "bunkerCleared": false, "depthsCleared": true, "phase": "codes", "scanRevision": float64(1)},
		{"scene": "route-17", "bunkerCleared": true, "depthsCleared": true, "phase": "codes", "scanRevision": float64(1)},
	} {
		if _, err := prometheanCodeScans(state); err == nil {
			t.Fatal("foreign/unearned scene enabled Mine scan", state)
		}
	}
	state := map[string]any{"scene": "mine", "phase": "entry", "bunkerCleared": true, "scanRevision": float64(3)}
	commands, err := prometheanCodeScans(state)
	if err != nil || !commands[0].State.(GhostLinkState).Enabled || commands[1].State.(GhostLinkState).Enabled {
		t.Fatal("early Mine enabled codes or lost optional monitor", commands, err)
	}
	state["phase"], state["depthsCleared"] = "codes", true
	commands, err = prometheanCodeScans(state)
	if err != nil || !commands[1].State.(GhostLinkState).Enabled || commands[1].State.(GhostLinkState).RestartRevision != 3 {
		t.Fatal("earned codes lost interaction revision", commands, err)
	}
	state["entryCleared"], state["hallCleared"] = true, true
	commands, err = prometheanCodeDoors(state)
	if err != nil || len(commands) != 2 {
		t.Fatal("earned door projection", commands, err)
	}
	for _, command := range commands {
		if command.Family != 22 || len(command.DeviceTargets) != 1 || command.DeviceTargets[0].Channel != deviceControllerMotionChannel {
			t.Fatal("physical motion borrowed an object/render channel", command)
		}
	}
	if _, err := prometheanCodeObjective("codes", map[string]any{"scene": "route-16junk"}); err == nil {
		t.Fatal("malformed scene borrowed a local objective")
	}
}

func TestPrometheanCodeReentryDoesNotReplenishClearedCohort(t *testing.T) {
	t.Parallel()
	state := map[string]any{"scene": "mine", "phase": "entry", "bunkerCleared": true,
		"cleared": map[string]any{"entry:entry_upper_sniper_squad": true}}
	commands, err := prometheanCodePopulation("entry", state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family != 1 {
			continue
		}
		counts := *command.State.(SquadSensorState).DesiredMemberCounts
		want := int16(1)
		if command.Name == "entry_upper_sniper_squad" {
			want = 0
		}
		if len(counts) != 1 || counts[0] != want || !command.Restart {
			t.Fatal("readmission recreated an earned cohort", command.Name, counts)
		}
	}
}
