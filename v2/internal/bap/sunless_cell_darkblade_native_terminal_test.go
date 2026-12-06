package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// The prerequisite encounter is reached through the production state machine.
// Only the final seven native packets exercise the terminal admission under
// test; no synthetic actor.killed event substitutes for the captured C12.
func TestSunlessCellNativeDarkbladeTerminalCompletesAndAwardsOnce(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "sunless.sqlite"), "tower-solo-gold")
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
	selection := installedStrikeActivities[288].Selection
	policy := sunlessCellDefinition()
	definition := game.SunlessCellDefinition()
	definition.ActivityHash = selection.ActivityHash
	const instanceID = "sunless-native-darkblade-terminal"
	runtime, err := game.OpenDefinition(ctx, instanceID, account.ID+"/"+character.ID, definition, store)
	if err != nil {
		t.Fatal(err)
	}
	prepareSunlessNativeDarkbladeEncounter(t, runtime)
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
	crypts, err := destinationPackageScene(policy.Catalog, 24)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(crypts)
	if err != nil {
		t.Fatal(err)
	}
	primary.selectedCore = &selectedAccountCore{Catalog: policy.Catalog, Selection: selection,
		Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
		Definition: policy.Global, Admission: &layout, PlayerCharacterKey: characterKey,
		Join: SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(primary.serviceToken[:]),
			Identity: SelectedAccountJoinIdentity{CharacterKey: characterKey}}}
	if err := policy.Checkpoints.Reset(primary.selectedCore, "crypts"); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{sunlessCrypts, 2, 7}
	generation := uint32(1) // Independently captured active authority/lifetime.
	primary.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: &generation}
	primary.towerBubble.current = &bubbleReference{Index: 24, Hash: EmptyDefinitionHash}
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
	scenes, err := sunlessCellSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := scenes[24].bindings[key]
	if binding.CombatantHash != 0xca071555 || binding.MemberNameHash != 0x5cfe4c22 || !binding.RequireDeathWitness {
		t.Fatal("production binding differs from the independent native identity", binding)
	}
	var frames []SelectedAccountRequest
	for _, frame := range loadDarkbladeTerminalFixture(t).Frames {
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
		t.Fatal("actual native terminal/getter sequence did not complete Sunless", state["actors"])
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

func prepareSunlessNativeDarkbladeEncounter(t *testing.T, runtime *game.Instance) {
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
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "founts"})
	clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	send("strike.scene.ready", map[string]any{"id": "asylum"})
	for _, rune := range []string{"rune_left", "rune_right"} {
		send("strike.object", map[string]any{"name": rune, "generation": 1, "authorityGeneration": 1,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false,
			"interactionRevision": 1, "interactionActive": true})
	}
	clear("sq_terrace_left", "sq_terrace_right")
	clear("sq_suppress_left", "sq_suppress_right")
	clear("sq_stormers_weak", "sq_stormers_strong")
	clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	send("strike.scene.ready", map[string]any{"id": "crypts"})
	send("strike.trigger", map[string]any{"name": "descended"})
	if state := runtime.Snapshot().State; state["phase"] != "darkblade" || state["asylumComplete"] != true {
		t.Fatal("production prerequisite state machine did not reach Darkblade", state)
	}
}
