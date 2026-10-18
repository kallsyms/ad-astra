package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The prerequisite encounter is reached through the production state machine.
// Only the final eleven native packets exercise the terminal admission under
// test; no synthetic actor.killed event substitutes for the captured C12.
func TestUndyingMindNativeTerminalHealthGatesCompleteAndAwardOnce(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "undying.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const characterKey uint64 = 0x2000000011f35ec8
	// Match this disposable account fixture to the captured owned identity,
	// as the offline admission tests do. Never rewrite the native C12/C06.
	if _, err := store.DB().ExecContext(ctx, "UPDATE characters SET runtime_key_hex=? WHERE id=?",
		fmt.Sprintf("%016x", characterKey), character.ID); err != nil {
		t.Fatal(err)
	}
	character, err = store.Character(ctx, character.ID)
	if err != nil || character.RuntimeKeyHex != fmt.Sprintf("%016x", characterKey) {
		t.Fatal("disposable character fixture did not retain captured identity", err)
	}
	selection := installedStrikeActivities[303].Selection
	policy := undyingMindDefinition()
	definition := game.UndyingMindDefinition()
	definition.ActivityHash = selection.ActivityHash
	const instanceID = "undying-native-mind-terminal"
	runtime, err := game.OpenDefinition(ctx, instanceID, account.ID+"/"+character.ID, definition, store)
	if err != nil {
		t.Fatal(err)
	}
	prepareUndyingNativeMindEncounter(t, runtime)
	// Admission/earlier objective publications are outside this terminal
	// fixture. Consume their outbox before attaching the exact current scene.
	if err := runtime.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	server := &Server{Store: store, Registry: NewRegistry()}
	activity := &activityInstance{id: instanceID, owner: account.ID + "/" + character.ID,
		kind: policy.Kind, policy: &policy, selection: selection, game: runtime,
		startedAt: time.Now().Add(-time.Minute)}
	main := &Session{id: "main", role: "main", server: server, activity: activity,
		outbound: make(chan outboundBatch, 8), cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	publishInitialMissionLevelForTest(t, main, account, character)
	primary := &Session{id: "primary", role: "activity", server: server, activity: activity,
		outbound: make(chan outboundBatch, 8), restorationSocket: 1,
		selectedCoreOwned: true, serviceToken: [8]byte{1}}
	bossRoom, err := destinationPackageScene(policy.Catalog, 88)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(bossRoom)
	if err != nil {
		t.Fatal(err)
	}
	primary.selectedCore = &selectedAccountCore{Catalog: policy.Catalog, Selection: selection,
		Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
		Definition: policy.Global, Admission: &layout, PlayerCharacterKey: characterKey,
		Join: SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(primary.serviceToken[:]),
			Identity: SelectedAccountJoinIdentity{CharacterKey: characterKey}}}
	if err := policy.Checkpoints.Reset(primary.selectedCore, "boss-room"); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{ordinaryUndyingMindPolicy().boss, 2, 12}
	generation := uint32(1) // Independently captured active authority/lifetime.
	primary.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: &generation}
	primary.towerBubble.current = &bubbleReference{Index: 88, Hash: EmptyDefinitionHash}
	primary.towerBubble.purgeReceived = true
	admitStrikePresentationSceneForTest(t, primary)
	activity.sockets[0] = primary
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	primary.resourceJoinGeneration = main.resourceActivity.Generation
	main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, 0)
	main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	server.Registry.register(main)
	server.Registry.register(primary)
	for _, session := range []*Session{main, primary} {
		go func() {
			for {
				select {
				case batch := <-session.outbound:
					if batch.done != nil {
						batch.done <- nil
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	scenes, err := ordinaryUndyingMindPolicy().spec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := scenes[88].bindings[key]
	if binding.CombatantHash != 0x98628da9 || binding.MemberNameHash != 0xa1c3e84c || !binding.RequireDeathWitness {
		t.Fatal("production binding differs from the independent native identity", binding)
	}
	var frames []SelectedAccountRequest
	for _, frame := range loadUndyingMindTerminalFixture(t).Frames {
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		frames = append(frames, SelectedAccountRequest{Kind: frame.RequestKind, Body: body})
	}
	for index, request := range frames {
		request.ServiceToken = primary.serviceToken
		if request.Kind == SAKind06 {
			if _, err := primary.destinationCoreSensorFeedback(request); err != nil {
				t.Fatalf("native frame%d ownership/commit: %v", index, err)
			}
		}
		if err := activity.authoredStrikeInput(ctx, primary, request, scenes); err != nil {
			t.Fatalf("native frame%d: %v", index, err)
		}
		if request.Kind == SAKind06 {
			update, err := DecodeStorySense(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range update.Records {
				if record.Sensor != key {
					continue
				}
				want := float64(0)
				if record.Sequence >= 256 {
					want = 1
				}
				if record.Sequence >= 269 {
					want = 2
				}
				if runtime.Snapshot().State["bossAdds"] != want {
					t.Fatal("real body threshold did not publish its required reinforcement gate", record.Sequence, runtime.Snapshot().State["bossAdds"], want)
				}
			}
		}
		if index < len(frames)-1 && runtime.Snapshot().State["completed"] == true {
			t.Fatal("terminal completed without its final native death getter", index)
		}
		if index < len(frames)-1 {
			if _, found, err := store.ActivityAwardReceipt(ctx, instanceID, "mission-complete", character.ID); err != nil || found {
				t.Fatal("reward preceded corroborated native death", index, err)
			}
		}
	}
	state := runtime.Snapshot().State
	if state["completed"] != true || state["phase"] != "mission_complete" {
		t.Fatal("actual native terminal/getter sequence did not complete Undying Mind", state["actors"])
	}
	receipt, found, err := store.ActivityAwardReceipt(ctx, instanceID, "mission-complete", character.ID)
	if err != nil || !found || len(receipt.Items) != 2 || !receipt.DeferItemsUntilReturn || !activity.resultsScheduled {
		t.Fatal("native completion did not commit ordinary loot/results", receipt, found, err)
	}
	if receipt.ActivityHash != selection.ActivityHash || receipt.CompletionCommandID == "" || receipt.CompletedAtUnixMilli <= 0 {
		t.Fatal("reward lost exact launch or completion identity", receipt)
	}
	for _, request := range frames[len(frames)-2:] {
		request.ServiceToken = primary.serviceToken
		if request.Kind == SAKind06 {
			if _, err := primary.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal("duplicate getter ownership/commit", err)
			}
		}
		if err := activity.authoredStrikeInput(ctx, primary, request, scenes); err != nil {
			t.Fatal("duplicate native terminal/getter delivery", err)
		}
	}
	latest, found, err := store.ActivityAwardReceipt(ctx, instanceID, "mission-complete", character.ID)
	if err != nil || !found || !reflect.DeepEqual(receipt, latest) || len(runtime.Snapshot().Pending) != 0 {
		t.Fatal("duplicate native delivery changed the durable award/outbox", latest, err)
	}
}

// These prerequisite events set up the production encounter, rather than
// reconstructing a boss-completed snapshot. The Mind's terminal and lifetime
// under test are exclusively the unchanged captured native requests.
func prepareUndyingNativeMindEncounter(t *testing.T, runtime *game.Instance) {
	t.Helper()
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("prerequisite/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	clear := func(names ...string) {
		t.Helper()
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "lower"})
	clear("sq_harpy_right", "sq_harpy_left", "sq_sniper_right", "sq_sniper_left")
	clear("wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]")
	clear("wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]")
	clear("wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]")
	send("strike.scene.ready", map[string]any{"id": "upper"})
	clear("sq_bottom", "sq_bottom_1", "sq_stair_a", "sq_stair_b", "sq_stair_c", "sq_stair_d", "sq_stair_upper")
	send("strike.actor", map[string]any{"name": "cyclops", "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "cyclops", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true})
	send("strike.scene.ready", map[string]any{"id": "boss-room"})
	clear("sq_entry_probe", "sq_entry_anchor", "sq_entry_upper")
	send("strike.trigger", map[string]any{"name": "boss-start"})
	state := runtime.Snapshot().State
	if state["phase"] != "boss" || state["bossAdds"] != float64(0) || state["sceneEpoch"] != float64(3) ||
		state["entryCleared"] != true || state["upperCleared"] != true || state["lowerCleared"] != true {
		t.Fatal("production prerequisite state machine did not reach the recorded Mind encounter", state)
	}
}

type undyingMindTerminalFixture struct {
	Frames []struct {
		FrameOrder     int                 `json:"frame_order"`
		Time           float64             `json:"time"`
		RequestKind    SelectedAccountKind `json:"request_kind"`
		RequestBodyHex string              `json:"request_body_hex"`
	} `json:"frames"`
}

func loadUndyingMindTerminalFixture(t *testing.T) undyingMindTerminalFixture {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/rpcs3/analysis/20261009-undying-replay/mind-health-gates-terminal-getters.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(blob)) != "52520d06294b3af8c084aa08f18475aff72a5bf3a375c08a9489b38de9ba2c3a" {
		t.Fatal("native Mind frame/journal/health-gate fixture differs from its retained receipt")
	}
	var fixture undyingMindTerminalFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Frames) != 11 {
		t.Fatal("native Mind seed/health gates/terminal/zero fixture changed")
	}
	wantedBodies := map[uint32]uint64{254: 14, 255: 11, 256: 10, 257: 6, 269: 5, 270: 1, 277: 0}
	var terminalTime, zeroTime float64
	for _, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		if frame.RequestKind == SAIncident {
			incident, err := DecodeStoryIncident(body)
			if err != nil {
				t.Fatal(err)
			}
			report, err := DecodeCombatIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(incident.Events, []uint16{606, 1484, 1893, 2396, 1990, 1411, 958, 879, 1710, 1114, 347, 1039, 2762}) ||
				!report.Attacker.ownedBy(report.Context.Header.Subject) || report.Context.Header.Subject.Key != 0x2000000011f35ec8 ||
				!report.Victim.Identity.Unknown00 || report.Victim.Identity.Unknown01 || report.Victim.CharacterKey == nil || *report.Victim.CharacterKey != 0 ||
				report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0x98628da9 ||
				report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0xa1c3e84c ||
				len(report.CompatibleTails) != 1 || report.CompatibleTails[0].Schema != 0x80803021 {
				t.Fatal("native Mind owned ordinary terminal identity differs", incident.Events, report)
			}
			terminalTime = frame.Time
		} else {
			update, err := DecodeStorySense(body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range update.Records {
				if record.Sensor != (StorySensorKey{ordinaryUndyingMindPolicy().boss, 2, 12}) {
					continue
				}
				if want, present := wantedBodies[record.Sequence]; present && record.NativeFields[8] != want {
					t.Fatal("retained native body threshold differs", record.Sequence, record.NativeFields)
				}
				if record.Sequence == 2 && record.NativeFields[0] != 1 {
					t.Fatal("native gen1 seed missing")
				}
				if record.Sequence == 277 {
					if record.NativeFields[8] != 0 || record.NativeFields[10] != 1 {
						t.Fatal("native final retiredzero differs")
					}
					zeroTime = frame.Time
				}
			}
		}
	}
	if terminalTime == 0 || zeroTime-terminalTime < .514 || zeroTime-terminalTime > .515 {
		t.Fatal("native Mind terminal/getter ordering changed", terminalTime, zeroTime)
	}
	return fixture
}
