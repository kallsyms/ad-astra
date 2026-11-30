package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

type risingTideSourceFixture struct {
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	EntryPolicy    struct {
		InitialInsertion int32 `json:"initial_insertion"`
		Map              int32
		SourceMapOffset  int    `json:"source_map_offset"`
		MapTag           string `json:"map_tag"`
		SourceNameRow    int    `json:"source_name_row"`
		BubbleHash       string `json:"bubble_hash"`
	} `json:"entry_policy"`
	Phases []struct {
		Index, Offset int
		Hash          string
	}
	SceneScopes []struct {
		Map         int32
		StateIndex  int32  `json:"state_index"`
		StateHash   string `json:"state_hash"`
		SensorCount int    `json:"sensor_count"`
		Public      bool
		RawSensors  []SensorInitialDefinition `json:"raw_sensors"`
	} `json:"scene_scopes"`
	Interactions []struct {
		Registry, Name, Config, Token string
		Index, Role                   int
		Definition                    int `json:"definition_offset"`
	}
	AIPolicies []struct {
		Registry, Name, Config string
		Policies               []struct{ Row, Offset, Selector int }
	} `json:"ai_policies"`
	Squads []struct {
		Key, Name     string
		Index         int
		DefinitionTag string `json:"definition_tag"`
		SourceMembers []struct {
			NameHash string `json:"name_hash"`
			Tiers    [][]struct {
				Placement struct {
					Offset   int
					Template string
				}
			}
		} `json:"source_members"`
	}
	FixedActors []struct {
		Registry, Name, Member, Combatant string
		ActorIndex                        int `json:"actor_index"`
		Tiers                             []struct {
			Entity, Component, Interface, Combatant string
			EntityRow                               int  `json:"entity_component_row"`
			InterfaceField                          int  `json:"interface_field_offset"`
			Initializer                             *int `json:"initializer_offset"`
		}
	} `json:"fixed_actors"`
	HUDPoints []struct {
		Key      string
		Offset   int
		Map      int32 `json:"map_bubble"`
		Position [3]float32
	} `json:"hud_points"`
	Resources []struct {
		Tag   string
		Spans []struct {
			Offset int
			Hex    string
		}
	}
}

func risingTideFixture(t *testing.T) risingTideSourceFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/rising-tide-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture risingTideSourceFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func risingTideHex(t *testing.T, value string) uint32 {
	t.Helper()
	result, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(result)
}

func risingTideSourceWord(t *testing.T, fixture risingTideSourceFixture, tag string, offset int) uint32 {
	t.Helper()
	for _, resource := range fixture.Resources {
		if resource.Tag != tag {
			continue
		}
		for _, span := range resource.Spans {
			bytes, err := hex.DecodeString(span.Hex)
			if err != nil {
				t.Fatal(err)
			}
			start := offset - span.Offset
			if start >= 0 && start+4 <= len(bytes) {
				return binary.BigEndian.Uint32(bytes[start : start+4])
			}
		}
	}
	t.Fatalf("missing exact A Rising Tide source word %s+%x", tag, offset)
	return 0
}

func TestRisingTideFullRawRosterPhaseOrderAndHeaderChecksum(t *testing.T) {
	fixture := risingTideFixture(t)
	for _, content := range fixture.RuntimeContent {
		bytes, err := readDiskContentJSON(content.Path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(bytes)) != content.SHA256 {
			t.Fatal("serving content differs from the qualified raw source", content.Path, err)
		}
	}
	definition := risingTideDefinition()
	entry := fixture.EntryPolicy
	if entry.Map != 18 || entry.InitialInsertion != entry.Map*8 || entry.MapTag != "80d2ba40" || entry.BubbleHash != "5a95c41a" ||
		risingTideSourceWord(t, fixture, "80d24002", entry.SourceMapOffset) != risingTideHex(t, entry.MapTag) ||
		risingTideSourceWord(t, fixture, "80d24003", entry.SourceNameRow+16) != uint32(entry.Map) ||
		risingTideSourceWord(t, fixture, "80d24003", entry.SourceNameRow+8) != risingTideHex(t, entry.BubbleHash) {
		t.Fatal("ordinary retail Barrens entry lost its independent authored map identity", entry)
	}
	if definition.Kind != "rising-tide" || definition.Global.ActivityIndex != 199 || definition.MissionLevel != 17 || !definition.Completes ||
		definition.Global.InitialInsertion != 144 || definition.Global.PrimaryChecksum != risingTideSourceWord(t, fixture, "80d0007e", 8) ||
		definition.Global.WorldChecksum != risingTideSourceWord(t, fixture, "80d0007e", 12) || definition.Global.BubbleCount != 29 {
		t.Fatal("ordinary199 lost its actual header+8 checksum or canonical launch identity")
	}
	if len(fixture.Phases) != 8 || len(fixture.SceneScopes) != 29 || len(risingTideSpec().Scenes) != 29 {
		t.Fatal("authored phases or cold scenes were filtered")
	}
	for _, phase := range fixture.Phases {
		if lifetime := risingTideLifetime(int32(phase.Index)); lifetime.PhaseHash != risingTideSourceWord(t, fixture, "80d0007e", phase.Offset) ||
			lifetime.PhaseHash != risingTideHex(t, phase.Hash) {
			t.Fatal("Playing phase ordinal differs from the literal8080073f table", phase)
		}
	}
	registrations := 0
	for _, source := range fixture.SceneScopes {
		scene, err := destinationPackageScene("rising-tide", source.Map*8+source.StateIndex)
		if err != nil || scene.StateHash != source.StateHash || scene.Public == nil || *scene.Public != source.Public ||
			len(scene.Sensors) != source.SensorCount || !reflect.DeepEqual(scene.Sensors, source.RawSensors) {
			t.Fatal("a serving scene lost its independent full raw roster or applicable globals", source.Map, err)
		}
		registrations += len(scene.Sensors)
	}
	if registrations != 3391 {
		t.Fatal("full registration inventory changed", registrations)
	}
}

func TestRisingTideEveryColdConstructorPublishesDeclaredMapAndNoFutureMechanic(t *testing.T) {
	definition := risingTideDefinition()
	for _, declared := range risingTideSpec().Scenes {
		t.Run(fmt.Sprint(declared.Index), func(t *testing.T) {
			scene, err := destinationPackageScene("rising-tide", declared.Index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: "rising-tide", Selection: marsRisingTideActivity,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("actual cold constructor", err)
			}
			body, err := core.destinationSensorSnapshot(declared.Index, true)
			if err != nil {
				t.Fatal("whole cold S05 publication", err)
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
				if err != nil || life.Phase != ActivityLifetimeInitial || life.MapBubble != scene.MapBubble || life.PhaseIndex != 0 ||
					life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
					t.Fatal("cold constructor borrowed the future objective map or gameplay lifetime", life, err)
				}
			}
			if lifetimes != 1 || core.Story != nil && (core.Story.Ready || core.Story.Started) {
				t.Fatal("cold constructor lost its lifetime or manufactured readiness")
			}
			for key, state := range core.MissionAuthority {
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold constructor allocated an unearned fixed actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("cold constructor armed a future trigger", key)
				}
				if key == (StorySensorKey{risingTideMission, 4, 29}) && state.(ObjectInitialState).Enabled {
					t.Fatal("cold constructor exposed the unearned Eye scan")
				}
			}
		})
	}
}

func TestRisingTideSourceTiersAIPoliciesAndFixedAllocation(t *testing.T) {
	fixture := risingTideFixture(t)
	for _, id := range risingTideCohortOrder {
		cohort := risingTideCohorts[id]
		scene, err := destinationPackageScene("rising-tide", cohort.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range cohort.Groups {
			route := false
			for _, source := range fixture.AIPolicies {
				if source.Name != cohort.Objective || risingTideHex(t, source.Registry) != cohort.Registry {
					continue
				}
				for _, policy := range source.Policies {
					if int32(policy.Row) == group.Attachment && int32(risingTideSourceWord(t, fixture, source.Config, policy.Offset+12)) == group.Selector {
						route = true
					}
				}
			}
			if !route {
				t.Fatal("requested route is not an exact source policy row", id, group.Name)
			}
			members, err := missionSquadMembers("rising-tide", scene, cohort.Registry, group.Name)
			if err != nil {
				t.Fatal(err)
			}
			matched := false
			for _, source := range fixture.Squads {
				if source.Name != group.Name || risingTideHex(t, source.Key) != cohort.Registry {
					continue
				}
				matched = true
				if len(members) != len(source.SourceMembers) || len(group.Counts) != len(members) {
					t.Fatal("population categories differ from raw tier rows", group.Name)
				}
				for category, member := range source.SourceMembers {
					if member.NameHash != members[category].NameHash || len(member.Tiers) != 3 {
						t.Fatal("source member/tier identity lost", group.Name)
					}
					for tier, alternatives := range member.Tiers {
						if len(members[category].Alternatives[tier]) != len(alternatives) {
							t.Fatal("raw tiers were not normalized into serving alternatives", group.Name)
						}
						for candidate, placement := range alternatives {
							if members[category].Alternatives[tier][candidate] != placement.Placement.Template ||
								risingTideSourceWord(t, fixture, source.DefinitionTag, placement.Placement.Offset) != risingTideHex(t, placement.Placement.Template) {
								t.Fatal("serving template differs from its independent literal placement", group.Name)
							}
						}
					}
				}
			}
			if !matched {
				t.Fatal("missing exact source squad", group.Name)
			}
		}
		commands, err := risingTideCohortCommands(id, nil)
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, &selectedAccountCore{Catalog: "rising-tide"}, commands)
	}
	for _, actor := range risingTideFixedActors {
		commands, err := risingTideFixedCommands(actor, map[string]any{"northReached": true, "subwayReached": true})
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family != 1 {
				continue
			}
			for _, count := range *command.State.(SquadSensorState).DesiredMemberCounts {
				if count != 0 {
					t.Fatal("fixed actor acquired duplicate dynamic demand", actor.ID)
				}
			}
		}
	}

}

func TestRisingTideExactInteractionServicesActorJoinsAndHUD(t *testing.T) {
	fixture := risingTideFixture(t)
	scenes, err := risingTideSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, interaction := range risingTideInteractions {
		matched := false
		for _, source := range fixture.Interactions {
			if source.Name != interaction.Name || risingTideHex(t, source.Registry) != interaction.Registry {
				continue
			}
			matched = true
			binding := scenes[interaction.Map*8].bindings[StorySensorKey{interaction.Registry, 4, source.Index}]
			if binding.ID != interaction.ID || binding.sourceRole() != source.Role || binding.InteractionToken != interaction.Token ||
				interaction.Token != risingTideSourceWord(t, fixture, source.Config, source.Definition+52) ||
				interaction.Role == 2 && binding.Catalog != "mars_world" {
				t.Fatal("scan lost its real token or independently admitted service", interaction.ID)
			}
		}
		if !matched {
			t.Fatal("scan producer absent from source", interaction.ID)
		}
	}
	for _, actor := range risingTideFixedActors {
		matched := false
		for _, source := range fixture.FixedActors {
			if source.Name != actor.Name || risingTideHex(t, source.Registry) != actor.Registry {
				continue
			}
			matched = true
			binding := scenes[actor.Map*8].bindings[StorySensorKey{actor.Registry, 2, source.ActorIndex}]
			if binding.ID != actor.ID || binding.MemberNameHash != actor.Member || binding.CombatantHash != actor.Combatant || !binding.RequireDeathWitness ||
				actor.Member != risingTideHex(t, source.Member) || actor.Combatant != risingTideHex(t, source.Combatant) || len(source.Tiers) != 3 {
				t.Fatal("fixed actor lost its source member/combatant/current-life death contract", actor.ID)
			}
			for _, tier := range source.Tiers {
				if risingTideSourceWord(t, fixture, tier.Entity, tier.EntityRow) != risingTideHex(t, tier.Component) ||
					risingTideSourceWord(t, fixture, tier.Component, tier.InterfaceField) != risingTideHex(t, tier.Interface) {
					t.Fatal("fixed actor component/interface join differs from literal source", actor.ID)
				}
			}
		}
		if !matched {
			t.Fatal("missing fixed actor source", actor.ID)
		}
	}
	for _, objective := range risingTideObjectives {
		matched := false
		for _, point := range fixture.HUDPoints {
			if point.Key == fmt.Sprintf("%08x:44:%d", risingTideMission, objective.Point) && point.Map == objective.Map && point.Position == objective.Position {
				matched = true
			}
		}
		if !matched {
			t.Fatal("HUD target differs from the paired authored activity point", objective.ID)
		}
	}
}
