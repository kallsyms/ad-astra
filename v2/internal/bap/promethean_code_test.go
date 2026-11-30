package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func prometheanCodeFixture(t *testing.T) comingWarSourceFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/promethean-code-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture comingWarSourceFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func TestPrometheanCodeExactNormalIdentityAndInitializerDeclarations(t *testing.T) {
	fixture := prometheanCodeFixture(t)
	for _, source := range []struct{ path, hash string }{
		{"content/promethean-code_sensor_catalog.json", fixture.CatalogSHA},
		{"content/promethean-code_mission_candidates.json", fixture.CandidatesSHA},
	} {
		data, err := readDiskContentJSON(source.path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(data)
		if hex.EncodeToString(hash[:]) != source.hash {
			t.Fatal("runtime content differs from registered extraction", source.path)
		}
	}
	d := prometheanCodeDefinition()
	header := fixture.span(t, "80cb813b", 0)
	if d.Global.ActivityIndex != 274 || d.Global.ActivityIdentifier != "mission_turing" || d.MissionLevel != 32 ||
		prometheanCodeSelection.ActivityHash != 0xfcc4b6bb || prometheanCodeSelection.ActivityType != directorActivityTypeStory ||
		d.Global.PrimaryChecksum != binary.BigEndian.Uint32(header[8:12]) || d.Global.WorldChecksum != binary.BigEndian.Uint32(header[12:16]) ||
		d.WorldCatalog != "patrol_world" || !d.PrimaryHostsPrivateAreas || !d.PrimaryHostsPrivateGlobals {
		t.Fatal("normal identity, checksum lane or hosting scope substituted")
	}
	initial := fixture.span(t, "80a5ea2b", 0)
	if len(d.Global.InitialVariables) != 3 || d.Global.InitialVariables[2].Key != binary.BigEndian.Uint32(initial[40:44]) ||
		d.Global.InitialVariables[2].Value.Schema != activityVariableReal || d.Global.InitialVariables[2].Value.Real != -4 {
		t.Fatal("installed scalar differs from declared reconstruction")
	}
	if d.Adapter.Startup.CinematicName != "" || d.Adapter.Startup.Playable.Index != 88 || d.Global.InitialInsertion != 88 || d.Global.InitialSpawnHash != EmptyDefinitionHash {
		t.Fatal("startup borrowed an unrelated movie or mission")
	}
}

func TestPrometheanCodeAllDeclaredColdConstructorsPublishTheirOwnMapAndPrimaryToken(t *testing.T) {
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

func TestPrometheanCodeScannersJoinExactResidentStaticObjects(t *testing.T) {
	fixture := prometheanCodeFixture(t)
	scenes, err := prometheanCodeSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		id, config string
		index, off int
	}{
		{"monitor", "80cc139c", 15, 8096},
		{"codes", "80cc139d", 16, 8224},
	} {
		binding := scenes[128].bindings[StorySensorKey{prometheanCodeMission, 63, row.index}]
		controller := fixture.span(t, row.config, 424)
		placement := fixture.span(t, "80ceb1af", row.off)
		if binding.ID != row.id || !reflect.DeepEqual(controller[72:80], placement[112:120]) || binary.BigEndian.Uint32(placement[:4]) != 0x80ceb1d2 {
			t.Fatal("Ghost link targets another static instance", row.id)
		}
	}
}

func TestPrometheanCodeFiniteMembersAndAISelectorsMatchIndependentSource(t *testing.T) {
	raw, err := os.ReadFile("testdata/promethean-code-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Name string
			Key  string
			AI   *struct {
				Selectors []string
				Policies  []struct{ Selector int32 }
			} `json:"ai"`
		} `json:"controllers"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	for stage, encounter := range prometheanCodeEncounters {
		scene, err := destinationPackageScene("promethean-code", encounter.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		var selectors []string
		var policies []struct{ Selector int32 }
		for _, controller := range source.Controllers {
			if controller.Key == fmt.Sprintf("%08x", encounter.Registry) && controller.Name == encounter.Objective && controller.AI != nil {
				selectors, policies = controller.AI.Selectors, controller.AI.Policies
			}
		}
		for _, group := range encounter.Groups {
			members, err := missionSquadMembers("promethean-code", scene, encounter.Registry, group.Name)
			if err != nil || len(members) != len(group.Counts) || group.Attachment < 0 || int(group.Attachment) >= len(policies) ||
				policies[group.Attachment].Selector != group.Selector || group.Selector < 0 || int(group.Selector) >= len(selectors) {
				t.Fatal("member vector or selector/attachment domain changed", stage, group.Name, err)
			}
		}
	}
	// Repeated sniper identities are separate scoped cohorts, not a global
	// victim-hash quota. Resolving the same member must retain both controllers.
	scenes, err := prometheanCodeSpec().resolve()
	if err != nil || scenes[128].bindings[StorySensorKey{prometheanCodeMine, 1, 3}].ID == scenes[128].bindings[StorySensorKey{prometheanCodeMine, 1, 4}].ID {
		t.Fatal("repeated member collapsed distinct squads", err)
	}
}

func TestPrometheanCodeProjectionRequiresEarnedLocalSceneAndUsesPhysicalMotion(t *testing.T) {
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
