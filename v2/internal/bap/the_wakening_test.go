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
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type wakeningSourceFixture struct {
	InitialSpawn struct {
		Current   int
		MapBubble int `json:"map_bubble"`
		Row       struct {
			NameHash string `json:"name_hash"`
		}
		RawSpawnRow struct{ Hex string } `json:"raw_spawn_row"`
	} `json:"initial_spawn"`
	Source []struct {
		Tag, SHA256 string
		Size        int
		RawHex      string `json:"raw_hex"`
	}
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	FixedActors    []struct {
		Config, Member string
		Index, Root    int
		ParentKey      string `json:"parent_key"`
		ParentIndex    int    `json:"parent_index"`
		IdentityWords  []struct {
			Tag, Expected string
			Offset        int
		} `json:"identity_words"`
	} `json:"fixed_actors"`
	Squads []struct {
		Name, Registry, Definition string
		Members                    []struct {
			Offset    int
			NameHash  string `json:"name_hash"`
			Templates [3][]struct {
				Offset int
				Tag    string
			} `json:"templates"`
		}
	}
	AIPolicies []struct {
		Tag      string
		Policies []struct{ Row, Offset, Selector int }
	} `json:"ai_policies"`
}

func wakeningFixture(t *testing.T) wakeningSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/the-wakening-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture wakeningSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}
func (f wakeningSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, source := range f.Source {
		if source.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(source.RawHex)
		if err != nil || len(blob) != source.Size || offset < 0 || offset+4 > len(blob) {
			t.Fatal("invalid retained source extent", tag, offset)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != source.SHA256 {
			t.Fatal("source hash mismatch", tag)
		}
		return binary.BigEndian.Uint32(blob[offset : offset+4])
	}
	t.Fatal("missing source", tag)
	return 0
}
func wakeningHash(t *testing.T, value string) uint32 {
	t.Helper()
	number, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(number)
}
func TestWakeningOrdinaryIdentitySourceAndHistoricalReward(t *testing.T) {
	fixture := wakeningFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("normalized source changed", content.Path)
		}
	}
	spawn, err := hex.DecodeString(fixture.InitialSpawn.RawSpawnRow.Hex)
	if err != nil || len(spawn) != 48 || fixture.InitialSpawn.Current != 48 || fixture.InitialSpawn.MapBubble != 6 || binary.BigEndian.Uint32(spawn[32:36]) != theWakeningInitialSpawn {
		t.Fatal("own AnchorLight resident startup row mismatch")
	}
	d := activityDefinitions[theWakeningSelection]
	if d.Kind != "the-wakening" || d.Global.ActivityIndex != 208 || d.MissionLevel != 14 ||
		d.Global.ActivityIdentifier != "act_moon_m7_selection" || theWakeningSelection.ActivityHash != 0xdd37b122 ||
		theWakeningSelection.ActivityType != directorActivityTypeStory ||
		d.Global.PrimaryChecksum != fixture.word(t, "80d4c0a8", 0x8) || d.Global.WorldChecksum != fixture.word(t, "80d4c0a8", 0xc) ||
		d.Global.BubbleCount != int32(fixture.word(t, "80d4c0a8", 0x34)) {
		t.Fatal("ordinary identity differs from installed source")
	}
	for index, offset := range []int{0x540, 0x548, 0x550, 0x558, 0x560, 0x568} {
		// Offsets are the independently parsed six8080073f rows, stride8.
		if theWakeningLifetime(int32(index)).PhaseHash != fixture.word(t, "80d4c0a8", offset) {
			t.Fatal("phase order changed", index)
		}
	}
	if d.Global.InitialInsertion != 48 || d.Global.InitialSpawnHash != 0x2ea8fb98 ||
		d.Adapter.Startup.Playable.Index != 48 || d.Adapter.Startup.Playable.Hash != 0x2ea8fb98 {
		t.Fatal("source-owned reconstructed Anchor startup lost")
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: theWakeningSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *d.Adapter.Startup)
	if err != nil || startup == nil || startup.Complete || startup.CinematicKey != nil || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("startup fabricated readiness", err)
	}
	policy, ok := activityCompletionPolicy(theWakeningSelection, d)
	if !ok || policy.activity != 208 || len(policy.items) != 0 {
		t.Fatal("invented mission items")
	}
	reward, ok := investment.MissionRewardByActivity(theWakeningSelection.ActivityHash)
	if !ok || reward.XP != 4000 || reward.Kind != "the-wakening" || reward.Basis != "historical-guide-fallback" || reward.QuestObjective != nil {
		t.Fatal("historical Level26 XP provenance/quest scope")
	}
	if _, ok := investment.MissionRewardByActivity(0x1b1fb7e0); ok {
		t.Fatal("normal policy covers excluded209")
	}
}
func TestWakeningPublishedChecksumsMatchNativeHeaderLanes(t *testing.T) {
	fixture := wakeningFixture(t)
	// Native 272a78 reads resourceRoot+8+lane*4. The actual primary false
	// branch used lane 0 and compared 895aa862 against installed f7aa543f;
	// see 20261012-wakening-checksum-native-mismatch/receipt.json.
	for _, test := range []struct {
		name   string
		role   SelectedAccountStreamRole
		offset int
	}{
		{"primary-full", SelectedAccountPrimaryStream, 8},
		{"world-compact", SelectedAccountCurrentWorldStream, 12},
	} {
		t.Run(test.name, func(t *testing.T) {
			state, err := theWakeningDefinition().Global.State(ActivityGlobalInputs{
				Role: test.role, InstanceTime: time.Unix(1791837015, 0),
			})
			if err != nil {
				t.Fatal(err)
			}
			body, err := state.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			published, err := ParseGlobalActivityState(body)
			if err != nil || published.ResourceChecksum != fixture.word(t, "80d4c0a8", test.offset) {
				t.Fatalf("published checksum differs from installed header lane: %08x, %v", published.ResourceChecksum, err)
			}
		})
	}
}
func TestWakeningSourceParentsCohortAndFinitePopulationWidths(t *testing.T) {
	fixture := wakeningFixture(t)
	resolved, err := theWakeningSpec().resolve()
	if err != nil || len(resolved) != 13 {
		t.Fatal("finite scene resolution", err)
	}
	for _, actor := range theWakeningFixedActors {
		scene, err := destinationPackageScene("the-wakening", 80)
		if err != nil {
			t.Fatal(err)
		}
		sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", wakeningSelection), actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		binding := resolved[80].bindings[StorySensorKey{wakeningSelection, 2, sensor.Index}]
		if binding.ID != actor.ID || binding.MemberNameHash != actor.Member || binding.CombatantHash != actor.Combatant ||
			!binding.RequireDeathWitness || binding.sourceRole() != 1 {
			t.Fatal("fixed actor lost source/current-life contract", actor.ID)
		}
		found := false
		for _, source := range fixture.FixedActors {
			if source.Index != sensor.Index {
				continue
			}
			found = true
			if len(source.IdentityWords) != 3 {
				t.Fatal("missing all-tier identity join", actor.ID)
			}
			for _, word := range source.IdentityWords {
				if fixture.word(t, word.Tag, word.Offset) != actor.Combatant || wakeningHash(t, word.Expected) != actor.Combatant {
					t.Fatal("candidate identity differs from fixed binding", actor.ID)
				}
			}
			if fixture.word(t, source.Config, source.Root+0x34) != actor.Member ||
				fixture.word(t, source.Config, source.Root+0x44) != wakeningSelection ||
				fixture.word(t, source.Config, source.Root+0x48) != uint32(0x01000000|actor.SquadIndex) ||
				source.ParentIndex != actor.SquadIndex {
				t.Fatal("fixed member parent join", actor.ID)
			}
		}
		if !found {
			t.Fatal("missing independent fixed source", actor.ID)
		}
		commands, err := theWakeningFixed(actor.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "the-wakening"}
		missionPolicyRecords(t, core, commands)
		authority := core.MissionAuthority[StorySensorKey{wakeningSelection, 1, actor.SquadIndex}].(SquadSensorState)
		for _, count := range *authority.DesiredMemberCounts {
			if count != 0 {
				t.Fatal("fixed actor received dynamic duplicates")
			}
		}
	}
	for id, encounter := range theWakeningEncounters {
		t.Run(id, func(t *testing.T) {
			for _, group := range encounter.Groups {
				found := false
				for _, source := range fixture.Squads {
					if source.Name != group.Name || wakeningHash(t, source.Registry) != encounter.Registry {
						continue
					}
					found = true
					if len(source.Members) != len(group.Counts) {
						t.Fatal("demand width differs from native categories", group.Name)
					}
					for index, member := range source.Members {
						if fixture.word(t, source.Definition, member.Offset) != wakeningHash(t, member.NameHash) || group.Counts[index] != 1 {
							t.Fatal("member category/count changed")
						}
					}
				}
				if !found {
					t.Fatal("missing source squad", group.Name)
				}
				config := "80d4c536"
				if encounter.Registry == wakeningTemple {
					config = "80d56919"
				} else if encounter.Registry == wakeningGrave {
					config = "80d4d490"
				} else if encounter.Objective == "obj_selection_m7_boss" {
					config = "80d4c537"
				}
				valid := false
				for _, source := range fixture.AIPolicies {
					if source.Tag != config {
						continue
					}
					for _, row := range source.Policies {
						if int32(row.Row) == group.Attachment {
							valid = int32(fixture.word(t, source.Tag, row.Offset+12)) == group.Selector
						}
					}
				}
				if !valid {
					t.Fatal("selector/attachment pair is not installed", group.Name)
				}
			}
			if _, err := theWakeningCohorts(id, nil, false); err != nil {
				t.Fatal(err)
			}
		})
	}
	if len(theWakeningSpec().ActorCohorts) != 1 || len(theWakeningSpec().ActorCohorts[0].Actors) != 4 {
		t.Fatal("four-key cohort declaration lost")
	}
}

func TestWakeningServingCandidatesMatchAllSourceTiers(t *testing.T) {
	fixture := wakeningFixture(t)
	for _, source := range fixture.Squads {
		registry := wakeningHash(t, source.Registry)
		var current int32
		switch registry {
		case wakeningTemple:
			current = 24
		case wakeningGrave:
			current = 88
		case wakeningSelection:
			current = 80
		default:
			t.Fatal("candidate has no declared private scene", source.Name)
		}
		scene, err := destinationPackageScene("the-wakening", current)
		if err != nil {
			t.Fatal(err)
		}
		members, err := missionSquadMembers("the-wakening", scene, registry, source.Name)
		if err != nil || len(members) != len(source.Members) {
			t.Fatal("serving candidates differ from installed categories", source.Name, err)
		}
		for index, member := range source.Members {
			if fixture.word(t, source.Definition, member.Offset) != wakeningHash(t, members[index].NameHash) {
				t.Fatal("serving category differs from installed source", source.Name, index)
			}
			for tier, templates := range member.Templates {
				alternatives := members[index].Alternatives[tier]
				if len(alternatives) != len(templates) {
					t.Fatal("serving tier differs from installed placements", source.Name, index, tier)
				}
				for candidate, template := range templates {
					installed := fixture.word(t, source.Definition, template.Offset)
					if installed != wakeningHash(t, template.Tag) || installed != wakeningHash(t, alternatives[candidate]) {
						t.Fatal("serving template differs from installed placement", source.Name, index, tier, candidate)
					}
				}
			}
		}
	}
}

func TestWakeningAllColdConstructorsAndPhaseScopedApproaches(t *testing.T) {
	for _, mapBubble := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		t.Run(fmt.Sprint(mapBubble*8), func(t *testing.T) {
			d := theWakeningDefinition()
			scene, err := destinationPackageScene(d.Catalog, mapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: theWakeningSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			before := make(map[StorySensorKey]missionSensorState)
			lifetimeFound := false
			for key, state := range core.MissionAuthority {
				before[key] = state
				if lifetime, ok := state.(ActivityLifetimeState); ok {
					lifetimeFound = true
					wire, err := lifetime.record(true)
					if err != nil {
						t.Fatal(err)
					}
					decoded, err := readActivityLifetimeRecord(wire)
					if err != nil || decoded.Phase != ActivityLifetimeInitial || decoded.MapBubble != mapBubble {
						t.Fatalf("cold lifetime must name its declared map %d: %+v, %v", mapBubble, decoded, err)
					}
				}
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("premature future approach", key)
				}
				if squad, ok := state.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, n := range *squad.DesiredMemberCounts {
						if n != 0 {
							t.Fatal("cold population", key)
						}
					}
				}
			}
			if !lifetimeFound {
				t.Fatal("cold constructor omitted the declared lifetime")
			}
			if err := d.Adapter.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(before, core.MissionAuthority) {
				t.Fatal("cold constructor idempotence", err)
			}
			if mapBubble != 10 {
				return
			}
			for stage, active := range map[string]string{"twist": "cave_approach", "cave": "hall_approach", "hall": "deck_approach", "ogre": "", "wakers": "", "soul": "", "finished": ""} {
				commands, err := theWakeningPopulation(stage, nil)
				if err != nil {
					t.Fatal(err)
				}
				missionPolicyRecords(t, core, commands)
				for _, approach := range theWakeningApproaches {
					sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", wakeningSelection), approach.Name, 29)
					if err != nil {
						t.Fatal(err)
					}
					if core.MissionAuthority[StorySensorKey{wakeningSelection, 29, sensor.Index}].(TriggerInitialState).Enabled != (approach.ID == active) {
						t.Fatal("wrong phase arm", stage, approach.ID)
					}
				}
				for _, command := range commands {
					if command.PlayerTokens != nil && len(*command.PlayerTokens) != 0 {
						t.Fatal("invented Square token")
					}
				}
			}
		})
	}
}

// Reconstructed client packets exercise real service lease/C03 construction;
// they are not a historical208 startup capture.
func TestWakeningStartsOnlyThroughAuthenticatedCurrentReadyAndStarted(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(theWakeningSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, theWakeningSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "wakening-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	globalBody, err := core.Globals.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	publishedGlobal, err := ParseGlobalActivityState(globalBody)
	if err != nil || !core.Published || publishedGlobal.ResourceChecksum != wakeningFixture(t).word(t, "80d4c0a8", 8) ||
		publishedGlobal.ReferenceIndex != 48 || publishedGlobal.ReferenceHash != theWakeningInitialSpawn {
		t.Fatalf("authenticated admission published the wrong resource checksum/start: %+v, %v", publishedGlobal, err)
	}
	assertCold := func() {
		t.Helper()
		if core.Story.Started || activity.game.Snapshot().State["ready"] == true {
			t.Fatal("premature mission startup")
		}
		for key, state := range core.MissionAuthority {
			if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
				t.Fatal("premature actor", key)
			}
			if squad, ok := state.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
				for _, n := range *squad.DesiredMemberCounts {
					if n != 0 {
						t.Fatal("premature population", key)
					}
				}
			}
		}
	}
	assertCold()
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 48, Index: 48, Hash: 0x2ea8fb98, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	assertCold()
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 6, 1, true, false))
	assertCold()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 6, 2, true, true))
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || !core.Startup.Complete ||
		snapshot.State["ready"] != true || snapshot.State["phase"] != "travel" || snapshot.State["scene"] != "route-6" || len(snapshot.Pending) != 0 {
		t.Fatalf("actual startup failed: %+v", snapshot)
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 6, 3, true, true))
	if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started changed progress")
	}
}

func TestWakeningGateServingWholeWriteRetryAndChannelMerge(t *testing.T) {
	for _, mapBubble := range []int32{3, 11} {
		t.Run(fmt.Sprint(mapBubble), func(t *testing.T) {
			definition := theWakeningDefinition()
			scene, err := destinationPackageScene(definition.Catalog, mapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: theWakeningSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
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
			checked := 0
			for _, gate := range []struct {
				Registry uint32
				Name     string
				Index    int
			}{
				{wakeningTemple, "o_gate_intro", 0}, {wakeningTemple, "o_gate_blocker", 1}, {wakeningTemple, "o_gate_exit", 2},
				{wakeningGrave, "o_gate_intro", 0}, {wakeningGrave, "o_gate_selection", 1}, {wakeningGrave, "o_gate_selection_b", 2}, {wakeningGrave, "o_gate_rush", 3},
			} {
				key := StorySensorKey{gate.Registry, 4, gate.Index}
				state, ok := core.MissionAuthority[key].(ObjectInitialState)
				if !ok {
					continue // The other map's gates are not in this scene.
				}
				checked++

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
			if checked == 0 {
				t.Fatal("scene constructed none of its gates")
			}
		})
	}
}
