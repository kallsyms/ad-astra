package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
)

func scourgeFixture(t *testing.T) archiveSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/scourge-of-winter-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture archiveSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func TestScourgeOfWinterInstalledMetadataStartupAndSourceContent(t *testing.T) {
	fixture := scourgeFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("normalized installed content changed", content.Path)
		}
	}
	definition := activityDefinitions[scourgeOfWinterSelection]
	if definition.Kind != "scourge-of-winter" || !definition.StoryProtocol || !definition.Completes || definition.MissionLevel != 14 ||
		definition.Global.ActivityIndex != 188 || definition.Global.ActivityIdentifier != "act_venus_m06_ketch" ||
		definition.Global.PrimaryChecksum != fixture.word(t, "80fe0079", 8) || definition.Global.WorldChecksum != fixture.word(t, "80fe0079", 12) ||
		definition.Global.BubbleCount != int32(fixture.word(t, "80fe0079", 0x34)) {
		t.Fatal("ordinary188 metadata differs from installed scenario")
	}
	for _, phase := range fixture.Phases {
		if scourgeLifetime(int32(phase.Index)).PhaseHash != fixture.word(t, "80fe0079", phase.Offset) {
			t.Fatal("phase identity differs from the exact authored phase array", phase)
		}
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: scourgeOfWinterSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup == nil || startup.Complete || startup.CinematicKey != nil || startup.Playable.Index != 24 ||
		startup.Playable.Hash != 0x2ea8fb98 || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("startup copied a foreign insertion or invented a cinematic/readiness", startup, err)
	}
	for _, objective := range scourgeObjectives {
		matched := false
		for _, point := range fixture.HUDPoints {
			if point.Key != fmt.Sprintf("%08x:44:%d", scourgeMission, objective.Point) {
				continue
			}
			matched = true
			for axis := range 3 {
				value := math.Float32frombits(fixture.word(t, "80fec37d", point.Offset+32+axis*4))
				if math.Abs(float64(value-objective.Position[axis])) > .0001 {
					t.Fatal("HUD point differs from its source transform", objective.ID)
				}
			}
		}
		if !matched {
			t.Fatal("objective has no exact source HUD point", objective.ID)
		}
	}
}

func TestScourgeOfWinterFixedActorSourceIdentityAndNativeDeathWitness(t *testing.T) {
	fixture := scourgeFixture(t)
	scenes, err := scourgeOfWinterSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, actor := range scourgeActors {
		scene, err := destinationPackageScene("scourge-of-winter", actor.Map*8)
		if err != nil {
			t.Fatal(err)
		}
		controller, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		binding := scenes[actor.Map*8].bindings[StorySensorKey{actor.Registry, 2, controller.Index}]
		if binding.ID != actor.ID || binding.MemberNameHash != actor.Member || binding.CombatantHash != actor.Combatant || !binding.RequireDeathWitness || binding.sourceRole() != 1 {
			t.Fatal("fixed actor lost its exact current-source identity", actor, binding)
		}
		for _, source := range fixture.FixedActors {
			if source.ID != actor.ID {
				continue
			}
			if archiveHex(t, source.Member) != actor.Member || archiveHex(t, source.Combatant) != actor.Combatant || len(source.Tiers) != 3 {
				t.Fatal("actor differs from independent installed categories", source)
			}
			for _, tier := range source.Tiers {
				if fixture.word(t, tier.Component, tier.InterfaceField) != archiveHex(t, tier.Interface) ||
					fixture.word(t, source.SquadDefinition, tier.Initializer+16) != actor.Combatant {
					t.Fatal("typed AI component/initializer identity changed", actor.ID, tier)
				}
			}
		}
	}
	if scourgeActors[1].Member == scourgeActors[2].Member {
		t.Fatal("the two blade Guards became an ambiguous fixed member")
	}
}

func TestScourgeOfWinterPopulationsUseExactPoliciesAndZeroFixedDemand(t *testing.T) {
	fixture := scourgeFixture(t)
	for id, cohort := range scourgeCohorts {
		t.Run(id, func(t *testing.T) {
			config := map[uint32]string{scourgeLair: "80fe150c", scourgeDock: "80fe13b3", scourgeKetch: "80fe14ac"}[cohort.Registry]
			for _, group := range cohort.Groups {
				valid := false
				for _, source := range fixture.AIPolicies {
					if source.Config == config {
						for _, policy := range source.Policies.Policies {
							if int32(policy.Row) == group.Attachment {
								valid = int32(fixture.word(t, config, policy.Offset+12)) == group.Selector
							}
						}
					}
				}
				if !valid {
					t.Fatal("selector/attachment lacks an installed policy row", group)
				}
				for _, source := range fixture.Squads {
					if source.Name != group.Name || archiveHex(t, source.Key) != cohort.Registry {
						continue
					}
					if len(group.Counts) != len(source.SourceMembers) {
						t.Fatal("quota categories differ from the installed squad", group.Name)
					}
					for index, member := range source.SourceMembers {
						if fixture.word(t, source.Definition, member.Offset) != archiveHex(t, member.NameHash) {
							t.Fatal("source category hash changed")
						}
						for _, actor := range scourgeActors {
							if actor.Squad == group.Name && actor.Member == archiveHex(t, member.NameHash) && group.Counts[index] != 0 {
								t.Fatal("fixed actor also requests a dynamic duplicate", actor.ID)
							}
						}
					}
				}
			}
			commands, err := scourgeCohortCommands(id, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			missionPolicyRecords(t, &selectedAccountCore{Catalog: "scourge-of-winter"}, commands)
		})
	}
}

func TestScourgeOfWinterColdConstructorAndEarnedDoorTriggerProjection(t *testing.T) {
	fixture := scourgeFixture(t)
	if fixture.word(t, "808c8f6f", 76) != 0x808028ef {
		t.Fatal("door lost the exact Family4 device-group wrapper")
	}
	for _, current := range []int32{24, 72, 184, 48, 88} {
		scene, err := destinationPackageScene("scourge-of-winter", current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "scourge-of-winter", Selection: scourgeOfWinterSelection, Role: SelectedAccountPrimaryStream}
		if err := scourgeOfWinterSpec().adapter().InitializeScene(core, scene); err != nil {
			t.Fatal("actual constructor failed", current, err)
		}
		for key, value := range core.MissionAuthority {
			if actor, ok := value.(ActorSensorState); ok && actor.Enabled {
				t.Fatal("cold constructor enabled an unearned fixed actor", key)
			}
			if trigger, ok := value.(TriggerInitialState); ok && trigger.Enabled {
				t.Fatal("cold constructor armed an unearned trigger", key)
			}
		}
		if current == 48 || current == 88 {
			index := 6
			if current == 88 {
				index = 16
			}
			door := core.MissionAuthority[StorySensorKey{scourgeMission, 4, index}].(ObjectInitialState)
			if !door.Enabled || len(door.Arguments) != 1 || door.Arguments[0].Fields.Channel2Target != 0 || door.Arguments[0].Fields.Channel2Revision != 1 {
				t.Fatal("typed cold constructor did not initialize the closed channel2", door)
			}
		}
	}
	for _, state := range []map[string]any{
		{"scene": "cinders", "guardsCleared": true},
		{"scene": "cinders", "guardsCleared": true, "boardingCleared": true, "dockReached": true},
		{"scene": "ketch", "boardingCleared": true, "ketchEntered": true, "phase": "assault-throne"},
		{"scene": "ketch", "boardingCleared": true, "ketchEntered": true, "throneReached": true, "phase": "kill-draksis"},
	} {
		commands, err := scourgePopulation("travel", state)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.PlayerTokens != nil && len(*command.PlayerTokens) != 0 {
				t.Fatal("spatial mission invented interaction tokens")
			}
			if command.Family == 4 {
				expected := float32(0)
				if state["boardingCleared"] == true && state["phase"] != "kill-draksis" {
					expected = 1
				}
				if !reflect.DeepEqual(command.DeviceTargets, []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: expected}}) {
					t.Fatal("earned stage requested another family/channel or lost door gating", command)
				}
			}
		}
	}
	commands, err := scourgeObjectiveCommands("find-draksis", map[string]any{"scene": "lair"})
	if err != nil {
		t.Fatal(err)
	}
	if commands[0].State.(ActivityLifetimeState).MapBubble != 23 {
		t.Fatal("a Cinders HUD destination changed actual Lair residency")
	}
}
