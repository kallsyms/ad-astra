package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"
)

type ishtarSourceFixture struct {
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	Interactions   []struct {
		Key, Name, Config   string
		Index, Family, Role int
		DefinitionOffset    int `json:"definition_offset"`
	}
	AIObjectives []struct {
		Config   string
		Policies []struct{ Row, Selector, Offset int }
	} `json:"ai_objectives"`
	Squads []struct {
		Key, Name, Definition string
		Index                 int
		Members               []struct {
			Offset    int
			NameHash  string `json:"name_hash"`
			Templates [][]struct {
				Offset int
				Tag    string
			}
		}
	}
	HUDPoints []struct {
		Key       string
		MapBubble int32 `json:"map_bubble"`
		Offset    int
		Position  [3]float32
	} `json:"hud_points"`
	RawSpans []struct {
		Tag    string
		Offset int
		Raw    string `json:"raw_hex"`
	} `json:"raw_spans"`
}

func ishtarFixture(t *testing.T) ishtarSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/ishtar-collective-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture ishtarSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture ishtarSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, span := range fixture.RawSpans {
		if span.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(span.Raw)
		if err != nil {
			t.Fatal(err)
		}
		start := offset - span.Offset
		if start >= 0 && start+4 <= len(blob) {
			return binary.BigEndian.Uint32(blob[start : start+4])
		}
	}
	t.Fatalf("missing installed word %s+%x", tag, offset)
	return 0
}

func ishtarHex(t *testing.T, value string) uint32 {
	t.Helper()
	parsed, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(parsed)
}

func TestIshtarCollectiveInstalledIdentityStartsBeforeCoreRecovery(t *testing.T) {
	fixture := ishtarFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("changed installed runtime content", content.Path)
		}
	}
	definition := activityDefinitions[ishtarCollectiveSelection]
	if definition.Kind != "ishtar-collective" || !definition.StoryProtocol || !definition.Completes ||
		definition.Global.ActivityIndex != 184 || definition.MissionLevel != 11 ||
		definition.Global.ActivityIdentifier != "act_venus_m02_southern_tides" ||
		definition.Global.PrimaryChecksum != fixture.word(t, "80fe0032", 8) ||
		definition.Global.WorldChecksum != fixture.word(t, "80fe0032", 12) {
		t.Fatal("ordinary184 inherited Stranger181 or the legacy survey")
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: ishtarCollectiveSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup == nil || startup.Complete || !startup.InitialLoadComplete ||
		startup.CinematicKey != nil || startup.Playable.Index != 80 || startup.Playable.Hash != 0xbac57d4b ||
		startup.ObjectiveKey != (StorySensorKey{ishtarMission, 32, 0}) || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("startup skipped the Cyclops/core or fabricated a movie/Ready", startup, err)
	}
}

func TestIshtarCollectiveBindingOwnershipAndDistinctReturnVolume(t *testing.T) {
	scenes, err := ishtarCollectiveSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	cyclops := scenes[80].bindings[StorySensorKey{ishtarCliffs, 1, 39}]
	if cyclops.ID != "cyclops" || cyclops.sourceRole() != 2 || cyclops.Catalog != "venus_world" {
		t.Fatal("public Cyclops was imported into primary authority", cyclops)
	}
	analyze := scenes[168].bindings[StorySensorKey{ishtarMission, 4, 20}]
	if analyze.ID != "analyze" || analyze.sourceRole() != 1 || analyze.InteractionToken != ishtarAnalyzeToken {
		t.Fatal("private Ghost analysis lost its exact token", analyze)
	}
	finish := scenes[168].bindings[StorySensorKey{ishtarMission, 29, 31}]
	if finish.ID != "return_ghost" || finish.sourceRole() != 1 || finish.InteractionToken != 0 {
		t.Fatal("return-Ghost volume was replaced by another terminal interaction", finish)
	}
	fixture := ishtarFixture(t)
	if fixture.word(t, "80fe12c9", 448) != ishtarMission || fixture.word(t, "80fe12c9", 452) != 0x3a00002f {
		t.Fatal("return trigger no longer references exact F58:47")
	}
	for _, source := range fixture.Interactions {
		if source.Config == "80fe1318" && fixture.word(t, source.Config, source.DefinitionOffset+52) != ishtarAnalyzeToken {
			t.Fatal("analyze token differs from installed F4 definition")
		}
	}
}

func TestIshtarCollectivePopulationMatchesInstalledRoutingAndCandidates(t *testing.T) {
	fixture := ishtarFixture(t)
	encounters := map[string]missionEncounter{"cyclops": ishtarCollectiveCyclops, "support": ishtarCollectiveSupport}
	for name, encounter := range ishtarCollectiveEncounters {
		encounters[name] = encounter
	}
	for name, encounter := range encounters {
		t.Run(name, func(t *testing.T) {
			config := "80fe12d5"
			if name == "cyclops" {
				config = "80ff4b9c"
			}
			if name == "support" {
				config = "80ff4b9e"
			}
			scene, err := destinationPackageScene("ishtar-collective", encounter.MapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			for _, group := range encounter.Groups {
				valid := false
				for _, objective := range fixture.AIObjectives {
					if objective.Config != config {
						continue
					}
					for _, row := range objective.Policies {
						if int32(row.Row) == group.Attachment {
							valid = int32(fixture.word(t, config, row.Offset+12)) == group.Selector
						}
					}
				}
				if !valid {
					t.Fatal("selector/attachment not present in installed objective", group)
				}
				members, err := missionSquadMembers("ishtar-collective", scene, encounter.Registry, group.Name)
				if err != nil || len(members) != len(group.Counts) {
					t.Fatal("count vector does not match authored categories", group, err)
				}
				found := false
				for _, squad := range fixture.Squads {
					if squad.Name != group.Name || ishtarHex(t, squad.Key) != encounter.Registry {
						continue
					}
					found = true
					if len(squad.Members) != len(members) {
						t.Fatal("changed category count", group.Name)
					}
					for i, source := range squad.Members {
						if fixture.word(t, squad.Definition, source.Offset) != ishtarHex(t, members[i].NameHash) {
							t.Fatal("changed category order", group.Name, i)
						}
						for tier, templates := range source.Templates {
							if len(templates) != len(members[i].Alternatives[tier]) {
								t.Fatal("changed candidate tier", group.Name, i, tier)
							}
							for j, template := range templates {
								if fixture.word(t, squad.Definition, template.Offset) != ishtarHex(t, members[i].Alternatives[tier][j]) {
									t.Fatal("changed candidate entity", group.Name, i, tier, j)
								}
							}
						}
					}
				}
				if !found {
					t.Fatal("missing independent squad definition", group.Name)
				}
			}
		})
	}
}

func TestIshtarCollectiveHUDTokensAndDropBeforeDeath(t *testing.T) {
	fixture := ishtarFixture(t)
	for _, phase := range []string{"cyclops", "collect_core", "campus", "clear_site", "analyze", "defense", "return_ghost"} {
		commands, err := ishtarCollectiveObjective(phase)
		if err != nil {
			t.Fatal(err)
		}
		active, tokenUpdates := 0, 0
		for _, command := range commands {
			if command.PlayerTokens != nil {
				key, err := command.sensorKey("ishtar-collective")
				if err != nil || command.Role != 1 || key != (StorySensorKey{storyCommonRegistry, 12, 5}) {
					t.Fatal("tokens did not update primary player", key, err)
				}
				expected := []uint32{}
				if phase == "analyze" {
					expected = append(expected, ishtarAnalyzeToken)
				}
				if !reflect.DeepEqual(*command.PlayerTokens, expected) {
					t.Fatal("phase token/filter mismatch", phase, *command.PlayerTokens)
				}
				tokenUpdates++
			}
			state, ok := command.State.(PlayerObjectiveState)
			if !ok || state.Phase != 3 {
				continue
			}
			active++
			if state.Waypoints == nil || state.Waypoints[0].Kind != 1 {
				t.Fatal("missing finite authored HUD target", phase)
			}
			for _, inactive := range state.Waypoints[1:] {
				if inactive.Kind != 0 || inactive.MapBubble != -1 || inactive.Target != nullSensorReference() {
					t.Fatal("extra waypoint became active", phase, inactive)
				}
			}
			point := (*state.Waypoints)[0]
			found := false
			for _, source := range fixture.HUDPoints {
				if source.Key != "6d4a34f4:44:"+strconv.Itoa(int(point.Target.Index)) {
					continue
				}
				found = source.MapBubble == point.MapBubble
				for axis, value := range point.Position {
					found = found && math.Float32bits(value) == fixture.word(t, "80fec24e", source.Offset+0x20+axis*4)
				}
			}
			if !found {
				t.Fatal("HUD position differs from installed point", phase, point)
			}
		}
		if active != 1 || tokenUpdates != 1 {
			t.Fatal("phase published multiple objectives or omitted token replacement", phase, active, tokenUpdates)
		}
	}
	commands, err := ishtarCollectivePopulation("cyclops")
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) == 0 || commands[0].Family != 35 || commands[0].Role != 1 {
		t.Fatal("drop not enabled before public population")
	}
	loot, ok := commands[0].State.(LootSensorState)
	if !ok || !loot.Enabled || loot.Unknown0C != 0 || loot.Source != nullSensorReference() {
		t.Fatal("loot authority fabricated pickup/count/source", loot)
	}
	if fixture.word(t, "80fec241", 492+0x48) != 0x80fe13bf || fixture.word(t, "80fec241", 492+0x88) != 0x80fec267 {
		t.Fatal("drop entity/callback resource changed")
	}
	for _, command := range commands[1:] {
		if command.Family == 1 && command.Role != 2 {
			t.Fatal("public squad published on primary", command)
		}
	}
}

func TestIshtarCollectiveColdSceneDoesNotSkipClearOrReturn(t *testing.T) {
	for _, current := range []int32{80, 168} {
		scene, err := destinationPackageScene("ishtar-collective", current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "ishtar-collective", Selection: ishtarCollectiveSelection, Role: SelectedAccountPrimaryStream}
		if err := ishtarCollectiveSpec().adapter().InitializeScene(core, scene); err != nil {
			t.Fatal(current, err)
		}
		for key, state := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				t.Fatal("cold initialization admitted combatants", key, state)
			}
		}
		if current == 168 {
			if object, ok := core.MissionAuthority[StorySensorKey{ishtarMission, 4, 20}].(ObjectInitialState); !ok || object.Enabled {
				t.Fatal("cold Campus skipped Fallen clear", object)
			}
			if trigger, ok := core.MissionAuthority[StorySensorKey{ishtarMission, 29, 31}].(TriggerInitialState); !ok || trigger.Enabled {
				t.Fatal("cold Campus allowed return before defense", trigger)
			}
		}
	}
	for _, effect := range []string{"cyclops", "collect_core", "campus", "clear_site", "analyze", "wave_1", "wave_2", "wave_3", "return_ghost", "finished"} {
		commands, err := ishtarCollectivePopulation(effect)
		if err != nil {
			t.Fatal(effect, err)
		}
		missionPolicyRecords(t, &selectedAccountCore{Catalog: "ishtar-collective"}, commands)
	}
}

func TestIshtarCollectiveGhostAuthorizationRetriesFrozenWholeWrite(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	key := StorySensorKey{storyCommonRegistry, 12, 5}
	live := initialPlayerSensorState(0x2000000011f35ec8)
	live.LevelMetric = 40
	live.Core = PlayerCore{ContentOrdinal: 21, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.ObjectTokens = []uint32{0xdeadbeef}
	core := &selectedAccountCore{Catalog: "ishtar-collective", Role: SelectedAccountPrimaryStream,
		PlayerCharacterKey: live.CharacterKey, Story: &storyMissionState{Kind: "ishtar-collective"},
		Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 17, PlayerState: &live}}}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "ishtar-collective"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := ishtarCollectiveObjective("analyze")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "owned-ghost-analysis", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("negative transport did not exercise the partial write", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["owned-ghost-analysis"] {
		t.Fatal("partial publication acknowledged Ghost authorization", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "owned-ghost-analysis", commands) }()
	retried := nextStoryBatch(t, ctx, session)
	if len(retried.messages) != len(failed.messages) {
		t.Fatal("retry rebuilt phase publication")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retried.messages[index].payload) || message.context != retried.messages[index].context {
			t.Fatal("retry changed frozen Ghost/player bytes", index)
		}
	}
	if err := finishStoryBatch(session, retried); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	current := core.MissionAuthority[key].(missionPlayerState).PlayerSensorState
	if current.Core != live.Core || current.CharacterKey != live.CharacterKey || current.LevelMetric != live.LevelMetric ||
		core.Senses[key].Sequence != 17 || !reflect.DeepEqual(*core.Senses[key].PlayerState, live) ||
		!reflect.DeepEqual(current.ObjectTokens, []uint32{ishtarAnalyzeToken}) {
		t.Fatal("phase token replacement changed current player/Ready/sequence", current)
	}
	if err := activity.projectStoryCommands(ctx, "owned-ghost-analysis", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate resent acknowledged Ghost authority", err)
	}
}
