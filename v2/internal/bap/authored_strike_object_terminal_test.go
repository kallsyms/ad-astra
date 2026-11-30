package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Independent canonical-schema decoding of the actual Flashbang/open-blocker
// contact. C12 is a named-object terminal; the adjacent C06 contains only a
// player Ready/Started record, so it cannot supply a Family4 getter witness.
func recordedCoolantTerminalRequests(t *testing.T) []SelectedAccountRequest {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/rpcs3/analysis/20261010-saber-coolant-contact-observation/flashbang-open-native-feedback-independent.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != "6325c2aad1eb108d22fbdea6acc7a79ae45724733963254a18cca5f4d5b7c170" {
		t.Fatal("independent actual coolant feedback changed", err)
	}
	var fixture struct {
		Frames []struct {
			Frame int                 `json:"frame_order"`
			Kind  SelectedAccountKind `json:"request_kind"`
			Body  string              `json:"request_body_hex"`
			SHA   string              `json:"request_body_sha256"`
		} `json:"frames"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Frames) != 2 {
		t.Fatal("missing actual C12/C06", err)
	}
	var requests []SelectedAccountRequest
	for index, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.Body)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != frame.SHA || frame.Frame != 1962+index {
			t.Fatal("recorded request identity/body differs", frame.Frame, err)
		}
		requests = append(requests, SelectedAccountRequest{Kind: frame.Kind, Body: body})
	}
	return requests
}

func TestAuthoredStrikeRecordedObjectTerminalClass(t *testing.T) {
	requests := recordedCoolantTerminalRequests(t)
	incident, err := DecodeStoryIncident(requests[0].Body)
	if err != nil || requests[0].Kind != SAIncident || !slices.Equal(incident.Events, []uint16{606, 1465}) || len(incident.Arguments) != 0 {
		t.Fatal("actual named-object terminal class differs", incident, err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Serial != 148613735 || report.Context.Header.Subject.Key != 0x2000000011f35ec8 ||
		!report.Attacker.ownedBy(report.Context.Header.Subject) || !authoredStrikeObjectDestructionReport(incident, report) {
		t.Fatal("actual typed object terminal was rejected", report, err)
	}
	if kind, _, _ := classifyMissionCombat(incident); kind != "" || authoredStrikeFixedActorDestructionReport(incident, report) || authoredStrikeFixedActorTerminal(incident, report) {
		t.Fatal("named-object destruction became player statistics or fixed AI death", kind)
	}
	update, err := DecodeStorySense(requests[1].Body)
	if err != nil || requests[1].Kind != SAKind06 || len(update.Records) != 1 || update.Records[0].Sensor != (StorySensorKey{0xf29221f5, 12, 4}) || update.Records[0].Sequence != 3 {
		t.Fatal("adjacent native C06 is not the independently decoded player-only record", update, err)
	}
	for _, scenario := range []struct {
		name   string
		change func(*StoryIncident, *CombatIncident)
	}{
		{"missing contextual tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{1465} }},
		{"adjacent terminal tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 1466} }},
		{"extra tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 1465, 950} }},
		{"duplicate tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{1465, 1465} }},
		{"zero serial", func(_ *StoryIncident, out *CombatIncident) { out.Context.Header.Serial = 0 }},
		{"foreign attacker", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.CharacterKey = resourcePointer(uint64(1)) }},
		{"foreign subject kind", func(_ *StoryIncident, out *CombatIncident) { out.Context.Header.Subject.Kind = 2 }},
		{"typed AI attacker", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.Identity.Unknown00 = true }},
		{"adjacent attacker type", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.Identity.Unknown08 = 0 }},
		{"named attacker", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.Unknown10 = resourcePointer(uint32(1)) }},
		{"player victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = resourcePointer(uint64(1)) }},
		{"absent victim key", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = nil }},
		{"unit victim flags", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown00 = true }},
		{"adjacent typed victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown0A++ }},
		{"adjacent victim field0b", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Unknown0B = 0 }},
		{"absent victim field20", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Unknown20 = nil }},
		{"foreign victim field20", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Unknown20 = resourcePointer(uint64(1)) }},
		{"foreign victim field28", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Unknown28 = resourcePointer(uint64(1)) }},
		{"named AI combatant", func(_ *StoryIncident, out *CombatIncident) {
			out.Victim.Identity.CombatantNameHash = resourcePointer(uint32(1))
		}},
		{"foreign secondary identity", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Unknown0C = resourcePointer(uint32(1)) }},
		{"absent object token", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Unknown10 = nil }},
		{"zero object token", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Unknown10 = resourcePointer(uint32(0)) }},
		{"empty object token", func(_ *StoryIncident, out *CombatIncident) {
			out.Victim.Unknown10 = resourcePointer(uint32(0x811c9dc5))
		}},
		{"foreign tail", func(_ *StoryIncident, out *CombatIncident) { out.CompatibleTails[0].Schema = 0x80803023 }},
		{"ambiguous tail", func(_ *StoryIncident, out *CombatIncident) {
			out.CompatibleTails = append(out.CompatibleTails, out.CompatibleTails[0])
		}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			in, out := incident, report
			out.CompatibleTails = slices.Clone(report.CompatibleTails)
			scenario.change(&in, &out)
			if authoredStrikeObjectDestructionReport(in, out) {
				t.Fatal("adjacent report gained named-object terminal admission")
			}
		})
	}
}

func TestAuthoredStrikeObjectTerminalRequiresUniqueOptedInAuthority(t *testing.T) {
	incident, err := DecodeStoryIncident(recordedCoolantTerminalRequests(t)[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	scenes, err := fallenSaberSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{saberBunker, 4, 105}
	if binding := scenes[128].bindings[key]; binding.ObjectToken != 0xc20dd425 || binding.ID != "coolant" || !binding.ObjectDestructionReport {
		t.Fatal("installed Family4 definition identity differs", binding)
	}
	for _, name := range []string{"installed identity", "not opted in", "foreign token", "disabled", "zero generation", "negative generation", "wrong authority class", "ambiguous token"} {
		t.Run(name, func(t *testing.T) {
			scene := scenes[128]
			scene.bindings = maps.Clone(scene.bindings)
			authority := map[StorySensorKey]missionSensorState{key: ObjectInitialState{Enabled: true, Generation: 1}}
			binding := scene.bindings[key]
			switch name {
			case "not opted in":
				binding.ObjectDestructionReport = false
			case "foreign token":
				binding.ObjectToken++
			case "disabled":
				authority[key] = ObjectInitialState{Generation: 1}
			case "zero generation":
				authority[key] = ObjectInitialState{Enabled: true}
			case "negative generation":
				authority[key] = ObjectInitialState{Enabled: true, Generation: -1}
			case "wrong authority class":
				authority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
			case "ambiguous token":
				other := StorySensorKey{saberBunker, 4, 112}
				duplicate := binding
				duplicate.key, duplicate.ID = other, "other-object"
				scene.bindings[other], authority[other] = duplicate, authority[key]
			}
			scene.bindings[key] = binding
			got, generation, accepted := authoredStrikeReportedObject(scene, authority, report.Victim)
			if name == "installed identity" {
				if !accepted || got.ID != "coolant" || generation != 1 {
					t.Fatal("exact installed enabled object not resolved", got, generation)
				}
			} else if accepted {
				t.Fatal("unowned or ambiguous object admitted", got)
			}
		})
	}
}

func TestAuthoredStrikeRecordedObjectInputKeepsCurrentStreamFences(t *testing.T) {
	requests := recordedCoolantTerminalRequests(t)
	scenes, err := fallenSaberSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"owned duplicate", "foreign character", "preload", "unsettled purge", "wrong current", "not initialized", "withdrawn occurrence", "closed session", "wrong service role", "wrong authority class"} {
		t.Run(name, func(t *testing.T) {
			definition := game.Definition{Activity: "object-input-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
                ctx.on("activity.created", function() {
                    AuthoredStrikeCommon.initialize(ctx.state);
                    AuthoredStrikeCommon.enterScene(ctx.state, "bunker");
                    ctx.state.terminals = 0;
                });
                ctx.on("strike.object.destroyed", function(event) {
                    if (AuthoredStrikeCommon.observeObjectDestruction(ctx.state, event)) ctx.state.terminals++;
                });
            })`)}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{saberBunker, 4, 105}
			session := &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{Catalog: "fallen-saber", Role: SelectedAccountPrimaryStream,
				ClientSceneInitialized: true, Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
				MissionAuthority: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Enabled: true, Generation: 1}}}}
			session.towerBubble.current = &bubbleReference{Index: 128, Hash: 0x811c9dc5}
			session.towerBubble.purgeReceived = true
			activity := &activityInstance{kind: "object-input-test", game: runtime, sockets: [4]*Session{session}}
			switch name {
			case "foreign character":
				session.selectedCore.Join.Identity.CharacterKey++
			case "preload":
				session.towerBubble.pendingScene = []byte{1}
			case "unsettled purge":
				session.towerBubble.handoff, session.towerBubble.purgeReceived = true, false
			case "wrong current":
				session.towerBubble.current.Index = 120
			case "not initialized":
				session.selectedCore.ClientSceneInitialized = false
			case "withdrawn occurrence":
				activity.sockets[0] = nil
			case "closed session":
				session.closed.Store(true)
			case "wrong service role":
				session.selectedCore.Role = SelectedAccountCurrentWorldStream
			case "wrong authority class":
				session.selectedCore.MissionAuthority[key] = TriggerInitialState{Enabled: true}
			}
			for range 2 {
				for _, request := range requests {
					if err := activity.authoredStrikeInput(t.Context(), session, request, scenes); err != nil {
						t.Fatal(err)
					}
				}
			}
			state := runtime.Snapshot().State
			want := float64(0)
			if name == "owned duplicate" {
				want = 1
			}
			if state["terminals"] != want {
				t.Fatal("normal recorded input crossed ownership/current fence", state)
			}
			if want == 1 {
				object := state["objects"].(map[string]any)["coolant"].(map[string]any)
				if object["terminalSerial"] != float64(148613735) || object["destructionToken"] != float64(0xc20dd425) || object["authorityGeneration"] != float64(1) || object["sequence"] != nil || object["generation"] != nil || object["boundDead"] != nil {
					t.Fatal("terminal serial became a fabricated F4 getter witness", object)
				}
			}
		})
	}
}

func newSaberCoolantPublicationTrial(t *testing.T) (*earnedCheckpointTrial, *activityInstance, *Session) {
	t.Helper()
	trial, activity, session, _ := saberShorePublicationTrial(t)
	// Registered script setup earns the earlier gates. The coolant terminal
	// itself below uses the unchanged native fixture through the normal adapter.
	trial.send("strike.ghost-link", map[string]any{"name": "shore_ghost", "authorityRevision": 1, "restartRevision": 1, "scanning": false, "normalizedProgress": 1})
	trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
	trial.clear("sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor")
	if trial.runtime.Snapshot().State["phase"] != "coolant" {
		t.Fatal("ordinary test setup did not earn coolant")
	}
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	core := session.selectedCore
	core.Join.Identity.CharacterKey = 0x2000000011f35ec8
	scene, err := destinationPackageScene("fallen-saber", 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.policy.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	session.towerBubble.current = &bubbleReference{Index: 128, Hash: 0x811c9dc5}
	session.towerBubble.purgeReceived = true
	_, err = runSaberShorePublication(t, session, func(ctx context.Context) error {
		return activity.policy.Adapter.Project(ctx, activity, game.Command{ID: "earned-coolant", Type: "objective.activate", Objective: "coolant"}, trial.runtime.Snapshot().State)
	})
	if err != nil {
		t.Fatal(err)
	}
	return trial, activity, session
}

func TestFallenSaberRecordedObjectTerminalPublishesCarryWithFrozenRetry(t *testing.T) {
	trial, activity, session := newSaberCoolantPublicationTrial(t)
	request := recordedCoolantTerminalRequests(t)[0]
	beforeStats := maps.Clone(trial.runtime.Snapshot().State["stats"].(map[string]any))
	conn := session.conn.(*storyPartialWriteConn)
	conn.fail = true
	first, err := runSaberShorePublication(t, session, func(ctx context.Context) error { return activity.policy.Adapter.Input(ctx, activity, session, request) })
	if !errors.Is(err, io.ErrClosedPipe) || len(first) == 0 || len(activity.storyPending) != 1 {
		t.Fatal("actual terminal lost frozen failed-write delivery", len(first), err)
	}
	state := trial.runtime.Snapshot().State
	if state["phase"] != "carry" || state["completed"] != false || !reflect.DeepEqual(state["stats"], beforeStats) {
		t.Fatal("terminal did not earn carry without reward/kill credit", state)
	}
	_, err = runSaberShorePublication(t, session, session.resumePendingMissionPublications)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed pending write claimed success", err)
	}
	conn.fail = false
	retried, err := runSaberShorePublication(t, session, session.resumePendingMissionPublications)
	if err != nil || len(retried) != len(first) || len(activity.storyPending) != 0 {
		t.Fatal("frozen terminal retry failed", err)
	}
	for index := range first {
		if first[index].Key != retried[index].Key || first[index].Bits != retried[index].Bits || !bytes.Equal(first[index].Data, retried[index].Data) {
			t.Fatal("failed write retry changed native authority", index)
		}
	}
	// Drain the remaining normal next-objective effects, then duplicates must
	// issue neither a second completion nor another carry restart/revision.
	_, err = runSaberShorePublication(t, session, func(ctx context.Context) error { return activity.drain(ctx) })
	if err != nil {
		t.Fatal(err)
	}
	before := trial.runtime.Snapshot()
	for _, input := range recordedCoolantTerminalRequests(t) {
		records, err := runSaberShorePublication(t, session, func(ctx context.Context) error { return activity.policy.Adapter.Input(ctx, activity, session, input) })
		if err != nil || len(records) != 0 {
			t.Fatal("duplicate terminal/player echo republished coolant effects", len(records), err)
		}
	}
	if after := trial.runtime.Snapshot(); !reflect.DeepEqual(before.State, after.State) {
		t.Fatal("duplicate terminal changed earned state", after.State)
	}
	key := StorySensorKey{saberBunker, 4, 105}
	if state, ok := session.selectedCore.MissionAuthority[key].(ObjectInitialState); !ok || state.Enabled {
		t.Fatal("coolant terminal left destruction authority armed", state)
	}
}
