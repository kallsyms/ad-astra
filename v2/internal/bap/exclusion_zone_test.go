package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"
)

type exclusionZoneSourceFixture struct {
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	Phases         []struct {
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
		Index                         int
		Definition                    int `json:"definition_offset"`
	}
	AIPolicies []struct {
		Registry, Config string
		Policies         []struct{ Row, Offset, Selector int }
	} `json:"ai_policies"`
	Squads []struct {
		Key, Name, Definition string
		DefinitionTag         string `json:"definition_tag"`
		Index                 int
		SourceMembers         []struct {
			NameHash string `json:"name_hash"`
			Tiers    [][]struct {
				Placement struct {
					Offset   int
					Template string
				}
			}
		} `json:"source_members"`
	}
	HUDPoints []struct {
		Key      string
		Offset   int
		Map      int32 `json:"map_bubble"`
		Position [3]float32
	} `json:"hud_points"`
	Loot struct {
		Definition int `json:"definition_offset"`
		Target     string
		Controller struct {
			Config string `json:"config_tag"`
		}
	}
	Resources []struct {
		Tag   string
		Spans []struct {
			Offset int
			Hex    string
		}
	}
}

func exclusionZoneFixture(t *testing.T) exclusionZoneSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/exclusion-zone-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture exclusionZoneSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func exclusionZoneSourceWord(t *testing.T, fixture exclusionZoneSourceFixture, tag string, offset int) uint32 {
	t.Helper()
	for _, resource := range fixture.Resources {
		if resource.Tag != tag {
			continue
		}
		for _, span := range resource.Spans {
			blob, err := hex.DecodeString(span.Hex)
			if err != nil {
				t.Fatal(err)
			}
			start := offset - span.Offset
			if start >= 0 && start+4 <= len(blob) {
				return binary.BigEndian.Uint32(blob[start : start+4])
			}
		}
	}
	t.Fatalf("missing exact Exclusion Zone source word %s+%x", tag, offset)
	return 0
}

func exclusionZoneHex(t *testing.T, value string) uint32 {
	t.Helper()
	result, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(result)
}

func TestExclusionZoneAllInstalledStatesAndExactPhaseOrder(t *testing.T) {
	fixture := exclusionZoneFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != content.SHA256 {
			t.Fatal("normalized content differs from verified source", content.Path, err)
		}
	}
	definition := exclusionZoneDefinition()
	if definition.Kind != "exclusion-zone" || definition.Global.ActivityIndex != 193 || !definition.StoryProtocol || !definition.Completes ||
		definition.Global.PrimaryChecksum != exclusionZoneSourceWord(t, fixture, "80d0000b", 8) ||
		definition.Global.WorldChecksum != exclusionZoneSourceWord(t, fixture, "80d0000b", 12) ||
		definition.Global.BubbleCount != int32(exclusionZoneSourceWord(t, fixture, "80d0000b", 0x34)) {
		t.Fatal("ordinary193 definition lost its source or canonical mission identity")
	}
	if len(fixture.Phases) != 6 || len(fixture.SceneScopes) != 30 || len(exclusionZoneSpec().Scenes) != 30 {
		t.Fatal("complete phase or scene coverage was filtered")
	}
	for _, phase := range fixture.Phases {
		if life := exclusionZoneLifetime(int32(phase.Index)); life.PhaseHash != exclusionZoneSourceWord(t, fixture, "80d0000b", phase.Offset) ||
			life.PhaseHash != exclusionZoneHex(t, phase.Hash) {
			t.Fatal("phase order/hash differs from exact8080073f table", phase)
		}
	}
	for _, source := range fixture.SceneScopes {
		scene, err := destinationPackageScene(definition.Catalog, source.Map*8+source.StateIndex)
		if err != nil || scene.StateHash != source.StateHash || len(scene.Sensors) != source.SensorCount || scene.Public == nil || *scene.Public != source.Public {
			t.Fatal("an authored scene lost registrations or private/world scope", source, err)
		}
		if !reflect.DeepEqual(scene.Sensors, source.RawSensors) {
			t.Fatal("serving scene differs from the independently retained full raw roster", source.Map, source.StateIndex)
		}
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: marsExclusionZoneActivity, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup == nil || startup.Complete || startup.CinematicKey == nil || startup.Playable.Index != 144 ||
		startup.Playable.Hash != 0x4398aad3 || definition.Global.InitialInsertion != 145 || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("normal193 startup lost the movie/playable handshake or fabricated readiness", startup, err)
	}
}

func TestExclusionZoneExactGhostKeyAndOwnedServiceBindings(t *testing.T) {
	fixture := exclusionZoneFixture(t)
	scenes, err := exclusionZoneSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, interaction := range exclusionZoneInteractions {
		matched := false
		for _, source := range fixture.Interactions {
			if source.Name != interaction.Name || exclusionZoneHex(t, source.Registry) != interaction.Registry {
				continue
			}
			matched = true
			binding := scenes[interaction.Map*8].bindings[StorySensorKey{interaction.Registry, 4, source.Index}]
			if binding.ID != interaction.ID || binding.InteractionToken != interaction.Token ||
				interaction.Token != exclusionZoneSourceWord(t, fixture, source.Config, source.Definition+52) || binding.sourceRole() != interaction.Role {
				t.Fatal("interaction lost its exact token or admitted service", interaction.ID)
			}
			if interaction.Map == 26 && (binding.Catalog != "mars_world" || binding.sourceRole() != 2) {
				t.Fatal("public survey post was moved to the private primary service")
			}
		}
		if !matched {
			t.Fatal("missing independent interaction source", interaction.ID)
		}
	}
	key := scenes[24].bindings[StorySensorKey{exclusionZoneMission, 35, 19}]
	if key.ID != "key" || key.ReportRole != 1 || key.PickupToken != exclusionZoneKeyToken ||
		key.PickupToken != exclusionZoneSourceWord(t, fixture, fixture.Loot.Controller.Config, fixture.Loot.Definition+0x50) {
		t.Fatal("private key callback lost its exact cb6 target or reporting service")
	}
	boss := scenes[24].bindings[StorySensorKey{exclusionZoneCheckpoint, 2, 15}]
	if boss.ID != "bracus" || boss.MemberNameHash != 0x5cfe4c22 || boss.CombatantHash != 0x4bec41ac || !boss.RequireDeathWitness || boss.sourceRole() != 1 {
		t.Fatal("Bracus lost his current fixed actor death contract")
	}
}

func TestExclusionZoneDemandUsesExactCandidateTiersAndAIPolicyRows(t *testing.T) {
	fixture := exclusionZoneFixture(t)
	for id, cohort := range exclusionZoneCohorts {
		t.Run(id, func(t *testing.T) {
			scene, err := destinationPackageScene("exclusion-zone", cohort.MapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			for _, group := range cohort.Groups {
				valid := false
				for _, source := range fixture.AIPolicies {
					if exclusionZoneHex(t, source.Registry) != cohort.Registry {
						continue
					}
					for _, policy := range source.Policies {
						if int32(policy.Row) == group.Attachment && int32(exclusionZoneSourceWord(t, fixture, source.Config, policy.Offset+12)) == group.Selector {
							valid = true
						}
					}
				}
				if !valid {
					t.Fatal("requested AI route has no exact source policy row", group.Name)
				}
				members, err := missionSquadMembers("exclusion-zone", scene, cohort.Registry, group.Name)
				if err != nil {
					t.Fatal(err)
				}
				matched := false
				for _, source := range fixture.Squads {
					if source.Name != group.Name || exclusionZoneHex(t, source.Key) != cohort.Registry {
						continue
					}
					matched = true
					if len(members) != len(source.SourceMembers) || len(group.Counts) != len(members) {
						t.Fatal("demand categories differ from installed squad", group.Name)
					}
					for index, member := range source.SourceMembers {
						if members[index].NameHash != member.NameHash || len(member.Tiers) != 3 {
							t.Fatal("member identity/tier normalization differs from source")
						}
						for tier, alternatives := range member.Tiers {
							if len(members[index].Alternatives[tier]) != len(alternatives) {
								t.Fatal("raw placement candidates were not normalized as alternatives")
							}
							for candidate, placement := range alternatives {
								if members[index].Alternatives[tier][candidate] != placement.Placement.Template ||
									exclusionZoneSourceWord(t, fixture, source.DefinitionTag, placement.Placement.Offset) != exclusionZoneHex(t, placement.Placement.Template) {
									t.Fatal("candidate template differs from exact source placement")
								}
							}
						}
					}
				}
				if !matched {
					t.Fatal("missing source squad", group.Name)
				}
			}
			commands, err := exclusionZoneCohortCommands(id, nil)
			if err != nil {
				t.Fatal(err)
			}
			missionPolicyRecords(t, &selectedAccountCore{Catalog: "exclusion-zone"}, commands)
		})
	}
	boss, err := exclusionZoneBracus(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(boss) != 2 || !reflect.DeepEqual(*boss[0].State.(SquadSensorState).DesiredMemberCounts, []int16{0}) || !boss[1].State.(ActorSensorState).Enabled {
		t.Fatal("fixed Bracus category also acquired dynamic demand")
	}
}

func TestExclusionZoneEveryColdConstructorAndExactHUDTargets(t *testing.T) {
	definition := exclusionZoneDefinition()
	for _, entry := range exclusionZoneSpec().Scenes {
		t.Run(fmt.Sprint(entry.Index), func(t *testing.T) {
			scene, err := destinationPackageScene(definition.Catalog, entry.Index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: marsExclusionZoneActivity, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("actual cold constructor failed", err)
			}
			before := make(map[StorySensorKey]missionSensorState)
			for key, state := range core.MissionAuthority {
				before[key] = state
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold admission allocated an unearned fixed actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("cold admission armed a future trigger", key)
				}
				if object, ok := state.(ObjectInitialState); ok && key.Variant == 4 &&
					(key.Key == exclusionZoneBunker && key.Index >= 24 || key.Key == exclusionZoneCheckpoint && key.Index == 37) && object.Enabled {
					t.Fatal("cold admission enabled an unearned Ghost interaction", key)
				}
			}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(before, core.MissionAuthority) {
				t.Fatal("cold constructor changed retained authority on repetition", err)
			}
		})
	}
	fixture := exclusionZoneFixture(t)
	for _, objective := range exclusionZoneObjectives {
		matched := false
		for _, point := range fixture.HUDPoints {
			if point.Key != fmt.Sprintf("%08x:44:%d", exclusionZoneMission, objective.Point) {
				continue
			}
			matched = true
			if point.Map != objective.Map {
				t.Fatal("HUD target was moved to another bubble")
			}
			for axis := range 3 {
				raw := math.Float32frombits(exclusionZoneSourceWord(t, fixture, "80d0ba9e", point.Offset+32+axis*4))
				if math.Abs(float64(raw-objective.Position[axis])) > 0.0001 {
					t.Fatal("HUD target replaced exact authored point with an object or enemy position", objective.ID)
				}
			}
		}
		if !matched {
			t.Fatal("missing source HUD point", objective.ID)
		}
	}
}

func TestExclusionZoneEarnedDoorPublicationKeepsFrozenWholeWriteRetry(t *testing.T) {
	definition := exclusionZoneDefinition()
	scene, err := destinationPackageScene(definition.Catalog, 144)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: marsExclusionZoneActivity, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: definition.Kind}
	connection := &storyPartialWriteConn{fail: true}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	command := exclusionZoneBunkerPassage("o_door")
	key := StorySensorKey{exclusionZoneBunker, 4, 0}
	before := core.MissionAuthority[key]
	done := make(chan error, 1)
	go func() {
		done <- activity.projectStoryCommands(ctx, "owned-control-door", []storySensorCommand{command})
	}()
	failed := nextStoryBatch(t, ctx, session)
	plan := activity.storyPending["owned-control-door"]
	if plan == nil || activity.storyApplied["owned-control-door"] || !reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
		t.Fatal("staged motion lost the published closed baseline")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial write did not refuse acknowledgement", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["owned-control-door"] {
		t.Fatal("failed motion was acknowledged", err)
	}
	connection.fail = false
	go func() {
		done <- activity.projectStoryCommands(ctx, "owned-control-door", []storySensorCommand{command})
	}()
	retry := nextStoryBatch(t, ctx, session)
	if len(failed.messages) != len(retry.messages) {
		t.Fatal("retry changed the frozen message count")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
			t.Fatal("retry changed frozen mission authority bytes")
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !activity.storyApplied["owned-control-door"] {
		t.Fatal("complete retry failed to acknowledge the retained door", err)
	}
	state := core.MissionAuthority[key].(ObjectInitialState)
	if !state.Enabled || len(state.Arguments) != 1 || state.Arguments[0].Fields.Channel2Target != 1 || state.Arguments[0].Fields.Channel0Target != 0 {
		t.Fatal("earned passage overwrote unrelated channels or missed motion channel2", state)
	}
}
