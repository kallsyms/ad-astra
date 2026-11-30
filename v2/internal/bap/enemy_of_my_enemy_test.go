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

func enemyOfMyEnemyFixture(t *testing.T) comingWarSourceFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/enemy-of-my-enemy-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture comingWarSourceFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func TestEnemyOfMyEnemyInstalledIdentityAndDeclarations(t *testing.T) {
	fixture := enemyOfMyEnemyFixture(t)
	for _, source := range []struct{ path, hash string }{
		{"content/enemy-of-my-enemy_sensor_catalog.json", fixture.CatalogSHA},
		{"content/enemy-of-my-enemy_mission_candidates.json", fixture.CandidatesSHA},
	} {
		blob, err := readDiskContentJSON(source.path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != source.hash {
			t.Fatal("source export changed", source.path)
		}
	}
	definition := enemyOfMyEnemyDefinition()
	header := fixture.span(t, "8127006e", 0)
	if definition.Global.ActivityIndex != 251 || definition.Global.ActivityIdentifier != "mission_omen" || definition.MissionLevel != 30 ||
		enemyOfMyEnemySelection.ActivityHash != 0xece80ead || enemyOfMyEnemySelection.ActivityType != directorActivityTypeStory ||
		definition.Global.PrimaryChecksum != binary.BigEndian.Uint32(header[8:12]) || definition.Global.WorldChecksum != binary.BigEndian.Uint32(header[12:16]) ||
		!reflect.DeepEqual(definition.Global.DisabledBubbles, []int{7}) {
		t.Fatal("ordinary source identity substituted")
	}
	variables := definition.Global.InitialVariables
	initial := fixture.span(t, "80a5ea2b", 0)
	if len(variables) != 3 || variables[2].Key != binary.BigEndian.Uint32(initial[40:44]) || variables[2].Value.Schema != activityVariableReal || variables[2].Value.Real != -4 {
		t.Fatal("installed scalar or explicit reconstructed arrays changed")
	}
	if !definition.PrimaryHostsPrivateAreas || !definition.PrimaryHostsPrivateGlobals || definition.WorldCatalog != "" {
		t.Fatal("mission acquired a public constructor")
	}
}

func TestEnemyOfMyEnemyAllDeclaredScenesConstructColdWholeLifetime(t *testing.T) {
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

func TestEnemyOfMyEnemyScanObjectsAndEchoUseExactSourceBindings(t *testing.T) {
	fixture := enemyOfMyEnemyFixture(t)
	scenes, err := enemyOfMyEnemySpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Name, Key  string
			Variant    int
			Config     string `json:"config_tag"`
			Root       int    `json:"descriptor_offset"`
			Placements []struct{ Offset int }
		} `json:"controllers"`
	}
	blob, err := os.ReadFile("testdata/enemy-of-my-enemy-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	for _, scan := range source.Controllers {
		if scan.Variant != 63 {
			continue
		}
		objectName := "o_cabal_terminal"
		index := 96
		if scan.Key == "14d44d70" {
			index = 152
			if scan.Name == "gl_first_statue" {
				objectName = "o_hive_statue_static_first"
			} else {
				var number int
				if _, err := fmt.Sscanf(scan.Name, "gl_statues[%d]", &number); err != nil {
					t.Fatal(err)
				}
				objectName = fmt.Sprintf("o_hive_statue[%d]", number)
			}
		}
		matches := 0
		for _, object := range source.Controllers {
			if object.Variant != 4 || object.Key != scan.Key || object.Name != objectName {
				continue
			}
			for _, placement := range object.Placements {
				placed := fixture.span(t, object.Config, placement.Offset)
				raw := fixture.span(t, scan.Config, scan.Root)
				if !reflect.DeepEqual(raw[72:80], placed[112:120]) {
					t.Fatal("scanner controls another placed object", scan.Name)
				}
				matches++
				objectKey := earnedCheckpointSensor(t, "enemy-of-my-enemy", mustHexSensorRegistry(t, object.Key), objectName, 4)
				if _, found := scenes[int32(index)].bindings[objectKey]; found {
					t.Fatal("sentinel scan object acquired unrelated destruction/interaction binding")
				}
			}
		}
		if matches != 1 {
			t.Fatal("scanner lacks unique physical object", scan.Name, matches)
		}
	}
	actor := scenes[152].bindings[StorySensorKey{enemyOfMyEnemyWall, 2, 37}]
	raw := fixture.span(t, "8127612a", 2660)
	if actor.ID != "echo" || !actor.RequireDeathWitness || actor.MemberNameHash != binary.BigEndian.Uint32(raw[52:56]) {
		t.Fatal("fixed Echo actor/member identity changed", actor)
	}
	for _, offset := range []int{276, 532, 788} {
		identity := fixture.span(t, "8127614b", offset)
		if actor.CombatantHash != binary.BigEndian.Uint32(identity[16:20]) || actor.CombatantHash != 0x46c5227b {
			t.Fatal("Echo victim came from wrong initializer domain")
		}
	}
}

func mustHexSensorRegistry(t *testing.T, raw string) uint32 {
	t.Helper()
	blob, err := hex.DecodeString(raw)
	if err != nil || len(blob) != 4 {
		t.Fatal("invalid fixture registry", raw, err)
	}
	return binary.BigEndian.Uint32(blob)
}

func TestEnemyOfMyEnemyProjectionKeepsPhysicalMotionAndScanScope(t *testing.T) {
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

func TestEnemyOfMyEnemyAIRoutesUseIndependentSelectorsAndAttachments(t *testing.T) {
	var fixture struct {
		AI []struct {
			Name, Key string
			AI        struct {
				Selectors []string
				Policies  []struct{ Row, Selector int }
			}
		} `json:"selected_ai"`
	}
	blob, err := os.ReadFile("testdata/enemy-of-my-enemy-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	encounters := []missionEncounter{enemyOfMyEnemyEchoAdds}
	for _, encounter := range enemyOfMyEnemyEncounters {
		encounters = append(encounters, encounter)
	}
	for _, encounter := range enemyOfMyEnemyWaves {
		encounters = append(encounters, encounter)
	}
	for _, encounter := range encounters {
		for _, group := range encounter.Groups {
			found := false
			for _, objective := range fixture.AI {
				if objective.Key != fmt.Sprintf("%08x", encounter.Registry) || objective.Name != encounter.Objective {
					continue
				}
				for _, policy := range objective.AI.Policies {
					if policy.Row == int(group.Attachment) && policy.Selector == int(group.Selector) && policy.Selector < len(objective.AI.Selectors) {
						found = true
					}
				}
			}
			if !found {
				t.Fatal("population route lacks installed AI row/hash slot", encounter.Objective, group)
			}
			if len(group.Counts) == 0 {
				t.Fatal("candidate alternatives substituted for finite demand")
			}
		}
	}
}
