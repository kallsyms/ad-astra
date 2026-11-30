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
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type siegeWarmindSourceFixture struct {
	Source []struct {
		Tag, SHA256 string
		RawHex      string `json:"raw_hex"`
		Size        int
	}
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	AIPolicies     []struct {
		Tag      string
		Policies []struct{ Row, Selector, Offset int }
	} `json:"ai_policies"`
	Squads []struct {
		Name, Registry, Definition string
		Index                      int
		Members                    []struct {
			Offset   int
			NameHash string `json:"name_hash"`
			Tiers    [][]struct {
				Placement struct {
					Offset   int
					Template string
				}
			}
		}
	}
	FixedActors []struct {
		ID, Config, Member, Combatant string
		SquadDefinition               string `json:"squad_definition"`
		Tiers                         []struct {
			IdentityOffset int `json:"identity_offset"`
		}
	} `json:"fixed_actors"`
	GateComponentOffset int `json:"gate_component_offset"`
	Gates               []struct {
		Name, Registry, Config string
		Index                  int
		Placement              struct {
			Offset    int
			Template  string
			Arguments []struct {
				Offset         int
				Schema         string
				ComponentIndex int `json:"component_index"`
			}
		}
	}
}

func siegeWarmindFixture(t *testing.T) siegeWarmindSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/siege-warmind-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture siegeWarmindSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture siegeWarmindSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, resource := range fixture.Source {
		if resource.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(resource.RawHex)
		if err != nil || len(blob) != resource.Size || offset < 0 || offset+4 > len(blob) {
			t.Fatal("invalid Siege source extent", tag, offset, err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != resource.SHA256 {
			t.Fatal("Siege source hash changed", tag)
		}
		return binary.BigEndian.Uint32(blob[offset : offset+4])
	}
	t.Fatal("missing Siege raw source", tag)
	return 0
}

func TestSiegeOfTheWarmindOrdinaryIdentityAndReconstructedStartup(t *testing.T) {
	fixture := siegeWarmindFixture(t)
	definition := activityDefinitions[siegeOfTheWarmindSelection]
	if definition.Kind != "siege-warmind" || definition.Global.ActivityIndex != 206 ||
		definition.Global.ActivityIdentifier != "act_cosmo_m6_rasputin" || definition.MissionLevel != 12 ||
		definition.Destination != "cosmodrome" || definition.Global.PrimaryChecksum != fixture.word(t, "80cb8101", 8) ||
		definition.Global.WorldChecksum != fixture.word(t, "80cb8101", 12) || definition.Global.BubbleCount != 22 {
		t.Fatal("ordinary206 differs from installed identity")
	}
	for i := range 4 {
		if siegeOfTheWarmindLifetime(int32(i)).PhaseHash != fixture.word(t, "80cb8101", 2144+i*8) {
			t.Fatal("lifetime phase order differs from installed rows", i)
		}
	}
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("normalized declared source changed", content.Path)
		}
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: siegeOfTheWarmindSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup.Complete || startup.CinematicKey != nil || startup.Playable.Index != 56 ||
		startup.Playable.Hash != 0x2ea8fb98 || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("reconstructed Steppes insertion fabricated readiness", startup, err)
	}
	reward, ok := investment.MissionRewardByActivity(0xb9fccac5)
	if !ok || reward.XP != 4000 || reward.Basis != "historical-guide-fallback" || reward.QuestObjective != nil {
		t.Fatal("normal-only historical Level25 fallback lost provenance", reward)
	}
	if _, ok := investment.MissionRewardByActivity(0xd39684a1); ok {
		t.Fatal("normal fallback silently covers heroic207")
	}
	policy, ok := activityCompletionPolicy(siegeOfTheWarmindSelection, definition)
	if !ok || len(policy.items) != 0 || policy.activity != 206 {
		t.Fatal("ordinary completion invented quest/items", policy)
	}
}

func TestSiegeOfTheWarmindSourceCategoriesRoutingAndRepeatedActors(t *testing.T) {
	fixture := siegeWarmindFixture(t)
	for id, encounter := range siegeOfTheWarmindEncounters {
		t.Run(id, func(t *testing.T) {
			config := "80cb9684"
			if encounter.Registry == siegeWarmindHall {
				config = "80cb96eb"
			} else if id == "boss-adds" {
				config = "80cb9685"
			}
			for _, group := range encounter.Groups {
				valid := false
				for _, objective := range fixture.AIPolicies {
					if objective.Tag != config {
						continue
					}
					for _, row := range objective.Policies {
						if int32(row.Row) == group.Attachment {
							valid = int32(fixture.word(t, config, row.Offset+12)) == group.Selector
						}
					}
				}
				if !valid {
					t.Fatal("AI selector was mistaken for a sensor index", group)
				}
				found := false
				for _, source := range fixture.Squads {
					if source.Name != group.Name || source.Registry != fmt.Sprintf("%08x", encounter.Registry) {
						continue
					}
					found = true
					if len(source.Members) != len(group.Counts) {
						t.Fatal("finite demand does not match authored categories", group.Name)
					}
					for _, member := range source.Members {
						if fixture.word(t, source.Definition, member.Offset) != fistCrotaHex(t, member.NameHash) {
							t.Fatal("source member changed")
						}
						for _, tier := range member.Tiers {
							for _, candidate := range tier {
								if fixture.word(t, source.Definition, candidate.Placement.Offset) != fistCrotaHex(t, candidate.Placement.Template) {
									t.Fatal("source placement changed")
								}
							}
						}
						if len(group.Name) >= len("sq_minions_wizard") && group.Name[:len("sq_minions_wizard")] == "sq_minions_wizard" {
							if member.NameHash != "70772d33" || len(member.Tiers) != 3 {
								t.Fatal("Watcher ambiguity assumption changed")
							}
						}
					}
				}
				if !found {
					t.Fatal("missing declared source cohort", group.Name)
				}
			}
		})
	}
	resolved, err := siegeOfTheWarmindSpec().resolve()
	if err != nil || len(resolved) != 22 {
		t.Fatal("finite scene resolution", len(resolved), err)
	}
	var actors []string
	for _, scene := range resolved {
		for key, binding := range scene.bindings {
			if binding.InteractionToken != 0 || binding.PickupToken != 0 || binding.ReportRole != 0 || binding.sourceRole() != 1 {
				t.Fatal("unproved interaction, pickup, or public report join", key)
			}
			if key.Variant == 2 {
				actors = append(actors, binding.ID)
				if !binding.RequireDeathWitness || binding.ID != "might" && binding.ID != "omnigul" {
					t.Fatal("repeated Watcher/watch actor acquired fixed terminal binding", binding)
				}
			}
		}
	}
	if len(actors) != 2 {
		t.Fatal("unique active fixed-actor scope changed", actors)
	}
	for _, source := range fixture.FixedActors {
		root := int(fixture.word(t, source.Config, 12)) + 12
		if fixture.word(t, source.Config, root+0x34) != fistCrotaHex(t, source.Member) {
			t.Fatal("fixed member lost its exact controller join", source.ID)
		}
		for _, tier := range source.Tiers {
			if fixture.word(t, source.SquadDefinition, tier.IdentityOffset) != fistCrotaHex(t, source.Combatant) {
				t.Fatal("fixed actor borrowed another combatant", source.ID)
			}
		}
	}
}

func TestSiegeOfTheWarmindColdConstructorsAndTypedGateMerges(t *testing.T) {
	fixture := siegeWarmindFixture(t)
	if fixture.word(t, "80cc0528", fixture.GateComponentOffset) != 0x80bb61bc ||
		fixture.word(t, "80bb61bc", 76) != 0x808028ef || fixture.word(t, "80bb61bc", 1200) != 0x808025e3 {
		t.Fatal("placed gate is not the qualified device wrapper")
	}
	for mapBubble := int32(0); mapBubble < 22; mapBubble++ {
		t.Run(fmt.Sprint(mapBubble*8), func(t *testing.T) {
			definition := siegeOfTheWarmindDefinition()
			scene, err := destinationPackageScene(definition.Catalog, mapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: siegeOfTheWarmindSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			cold := make(map[StorySensorKey]missionSensorState)
			for key, state := range core.MissionAuthority {
				cold[key] = state
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold constructor allocated actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("cold constructor armed a future approach", key)
				}
			}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
				t.Fatal("cold constructor is not idempotent", err)
			}
			// This isolated delivery context uses the real serving projector and
			// whole-write acknowledgement. Authenticated startup is tested below.
			activity := &activityInstance{kind: definition.Kind}
			connection := &storyPartialWriteConn{}
			session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
				restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: connection,
				cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
			activity.sockets[0] = session
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			project := func(key StorySensorKey, command storySensorCommand, step int) {
				t.Helper()
				before := core.MissionAuthority[key]
				id := fmt.Sprintf("gate-%s-%d", command.Name, step)
				done := make(chan error, 1)
				connection.fail = true
				go func() {
					done <- activity.projectStoryCommands(ctx, id, []storySensorCommand{command})
				}()
				failed := nextStoryBatch(t, ctx, session)
				plan := activity.storyPending[id]
				receipt := failed.messages[0].missionPublication
				if plan == nil || receipt == nil || receipt.written.Load() || activity.storyApplied[id] ||
					!reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
					t.Fatal("staged motion lost its prior published baseline", command.Name)
				}
				if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("failed whole-write control did not refuse delivery", err)
				}
				if err := <-done; !errors.Is(err, io.ErrClosedPipe) || receipt.written.Load() || activity.storyApplied[id] ||
					!reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
					t.Fatal("failed delivery acknowledged the gate", command.Name, err)
				}
				retained := core.MissionAuthority[key]
				connection.fail = false
				go func() { done <- activity.projectStoryCommands(ctx, id, []storySensorCommand{command}) }()
				retry := nextStoryBatch(t, ctx, session)
				if len(failed.messages) != len(retry.messages) {
					t.Fatal("gate retry changed the frozen message count")
				}
				for index, message := range failed.messages {
					if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
						t.Fatal("gate retry changed the frozen authority bytes", index)
					}
				}
				if err := finishStoryBatch(session, retry); err != nil {
					t.Fatal(err)
				}
				if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied[id] ||
					activity.storyPending[id] != nil || !reflect.DeepEqual(retained, core.MissionAuthority[key]) {
					t.Fatal("successful retry reapplied gate intent or lost its receipt", err)
				}
				if err := activity.projectStoryCommands(ctx, id, []storySensorCommand{command}); err != nil || len(session.outbound) != 0 {
					t.Fatal("acknowledged gate command resent authority", err)
				}
				if core.MissionAuthority[key].(ObjectInitialState).Generation != before.(ObjectInitialState).Generation {
					t.Fatal("gate delivery replaced its initialized generation")
				}
			}
			for _, gate := range fixture.Gates {
				key := StorySensorKey{fistCrotaHex(t, gate.Registry), 4, gate.Index}
				state, ok := core.MissionAuthority[key].(ObjectInitialState)
				if !ok {
					continue
				}
				if fixture.word(t, gate.Config, gate.Placement.Offset) != 0x80cc0528 || len(gate.Placement.Arguments) != 1 ||
					fixture.word(t, gate.Config, gate.Placement.Arguments[0].Offset-4) != 0x808028fa ||
					fixture.word(t, gate.Config, gate.Placement.Arguments[0].Offset+4) != 0 {
					t.Fatal("gate lost exact placement/ordinal join", gate.Name)
				}
				fields := state.Arguments[0].Fields
				if !state.Enabled || fields.Channel2Target != 0 || fields.Channel0Target != 1 {
					t.Fatal("gate was not constructed enabled and closed", gate.Name, fields)
				}
				command := objectDeviceMotion(key.Key, gate.Name, true)
				project(key, command, 1)
				opened := core.MissionAuthority[key].(ObjectInitialState).Arguments[0].Fields
				if opened.Channel2Target != 1 || opened.Channel2Revision <= fields.Channel2Revision ||
					opened.Channel0Revision != fields.Channel0Revision || opened.Channel0Target != fields.Channel0Target ||
					opened.Channel1Revision != fields.Channel1Revision || opened.Channel1Target != fields.Channel1Target {
					t.Fatal("Family4 motion merge changed unrelated channels", gate.Name, opened)
				}
				project(key, command, 2)
				if !reflect.DeepEqual(opened, core.MissionAuthority[key].(ObjectInitialState).Arguments[0].Fields) {
					t.Fatal("duplicate opening advanced device revision", gate.Name)
				}
			}
		})
	}
}

// Authenticated C03 and ordinary client packets construct this reconstructed
// startup; no socket, Current, Ready, or Started field is manually seeded.
func TestSiegeOfTheWarmindStartsThroughFreshAuthenticatedAdmission(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(siegeOfTheWarmindSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, siegeOfTheWarmindSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "siege-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	assertCold := func(stage string) {
		t.Helper()
		if core.Story.Started || activity.game.Snapshot().State["ready"] == true || activity.game.Snapshot().State["phase"] != "loading" {
			t.Fatal("startup played before genuine Started", stage)
		}
	}
	if core.Catalog != "siege-warmind" || core.Role != SelectedAccountPrimaryStream || activity.sockets[0] != primary {
		t.Fatal("C03 did not bind the ordinary primary")
	}
	assertCold("heartbeat")
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 56, Index: 56, Hash: 0x2ea8fb98, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	assertCold("Current56")
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 1, true, false))
	assertCold("Ready-only7")
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 2, true, true))
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || !core.Startup.Complete ||
		snapshot.State["ready"] != true || snapshot.State["phase"] != "travel" || len(snapshot.Pending) != 0 {
		t.Fatal("fresh Started omitted ordinary travel admission", snapshot)
	}
	for key, state := range core.MissionAuthority {
		if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
			t.Fatal("Steppes startup spawned future Vault boss", key)
		}
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 3, true, true))
	// Startup's Started transition precedes ordinary authored scene admission.
	// The next fresh native player observation earns the finite landing cue.
	if activity.game.Snapshot().State["scene"] != "route-7" {
		t.Fatal("fresh ordinary Current/Started scene was not admitted")
	}
	landing, ok := core.MissionAuthority[StorySensorKey{0xef78ad7a, 5, 3}].(SequenceSensorState)
	if !ok || landing.Marker != 0 || landing.StartTick < 0 {
		t.Fatal("first admitted ordinary arrival omitted its installed landing", landing)
	}
	snapshot = activity.game.Snapshot()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 4, true, true))
	if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started manufactured stage progress")
	}
}

func TestSiegeOfTheWarmindRestorePreservesClearedFiniteSupply(t *testing.T) {
	encounter := siegeOfTheWarmindEncounters["wave-2"]
	cleared := encounter.Groups[0].Name
	commands, err := siegeOfTheWarmindCohorts("wave-2", map[string]any{
		"squads": map[string]any{cleared: map[string]any{"cleared": true}},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		state := command.State.(SquadSensorState)
		want := []int16{1}
		if command.Name == cleared {
			want = []int16{0}
		}
		if !reflect.DeepEqual(*state.DesiredMemberCounts, want) {
			t.Fatal("reconnect replenished a cleared finite cohort", command.Name)
		}
	}
}
