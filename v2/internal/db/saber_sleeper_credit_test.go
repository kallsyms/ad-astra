package db

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSleeperStrikeCreditRequiresOwnedQuestExactActivityAndCompletion(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	_, _, sleeperKey, _ := rewardQuest(t, store, 39031)
	initializeMissionQuest(t, store, character, sleeperKey, 39031)
	_, _, discoveryKey, _ := rewardQuest(t, store, 39069)
	initializeMissionQuest(t, store, character, discoveryKey, 39069)
	xp := missionQuestXP(t, store, character)
	var itemCount int
	if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&itemCount); err != nil {
		t.Fatal(err)
	}
	command := game.Command{ID: "final-death/0", Type: "strike.quest.credit", Objective: "saber.sleeper"}
	for _, trial := range []struct {
		name, activity string
		hash           uint32
		completed      bool
		pending        bool
		accepted       bool
	}{
		{name: "ordinary", activity: "fallen-saber", hash: 0x020bca3c, completed: true, pending: true},
		{name: "wrong activity", activity: "will-of-crota", hash: 0x31a01db8, completed: true, pending: true},
		{name: "unfinished", activity: "fallen-saber", hash: 0x31a01db8, pending: true},
		{name: "missing outbox", activity: "fallen-saber", hash: 0x31a01db8, completed: true},
		{name: "quest", activity: "fallen-saber", hash: 0x31a01db8, completed: true, pending: true, accepted: true},
	} {
		snapshot := game.Snapshot{ID: trial.name, Owner: account + "/" + character,
			Activity: trial.activity, ActivityHash: trial.hash, State: map[string]any{"completed": trial.completed}}
		if trial.pending {
			snapshot.Pending = []game.Command{command}
		}
		raw, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.CommitGameState(t.Context(), trial.name, 0, raw, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
		receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, trial.name, command)
		if !trial.accepted {
			if err == nil || applied {
				t.Fatalf("%s accepted: %+v %v %v", trial.name, receipt, applied, err)
			}
			continue
		}
		if err != nil || !applied || !reflect.DeepEqual(receipt.RuntimeKeys, []string{sleeperKey}) {
			t.Fatalf("Sleeper credit: %+v %v %v", receipt, applied, err)
		}
		if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, trial.name, command); err != nil || applied {
			t.Fatalf("retry: applied=%v error=%v", applied, err)
		}
	}
	claim := assertQuestStepAdvanced(t, store, character, sleeperKey, 39031, [8]int32{1}, 39032, 3989739295, 37374)
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(states) != 2 {
		t.Fatalf("quest states: %+v %v", states, err)
	}
	for _, state := range states {
		if state.RuntimeKeyHex != claim.SuccessorKey && (state.RuntimeKeyHex != discoveryKey || state.Values != [8]int32{} || state.ObjectivesComplete) {
			t.Fatalf("Sleeper transition changed discovery quest: %+v", state)
		}
	}
	var afterCount int
	if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&afterCount); err != nil || afterCount != itemCount+1 {
		t.Fatalf("completion must add exactly one frame: before=%d after=%d error=%v", itemCount, afterCount, err)
	}
	if !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
		t.Fatal("Sleeper transition changed XP")
	}
	if len(claim.GrantedItems) != 1 {
		t.Fatal("completion did not grant one weapon frame", claim)
	}
	frameKey := claim.GrantedItems[0]
	frame, err := store.ItemByRuntimeKey(t.Context(), frameKey)
	if err != nil || frame.RawBAPKind != 37374 || frame.StackCount != 1 {
		t.Fatal("wrong quest material", frame, err)
	}
	request := QuestVendorActionRequest{AccountID: account, CharacterID: character,
		RequestID: "banshee/sleeper-turn-in", Vendor: 25, Event: 9, Action: 0, Sale: 244}
	turnedIn, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || !applied || len(turnedIn.GrantedKeys) != 1 {
		t.Fatal("earned frame could not be redeemed", turnedIn, applied, err)
	}
	weapon, err := store.ItemByRuntimeKey(t.Context(), turnedIn.GrantedKeys[0])
	if err != nil || weapon.RawBAPKind != 37842 || weapon.PowerLevel != 49 {
		t.Fatal("wrong Sleeper reward or source creation level", weapon, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), frameKey); err == nil {
		t.Fatal("weapon frame survived its turn-in")
	}
	if retry, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err != nil || applied || !reflect.DeepEqual(retry, turnedIn) {
		t.Fatal("turn-in retry changed the reward", retry, applied, err)
	}
}

func TestSleeperStrikeEmptyReceiptDoesNotCreditLaterOwnedQuest(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	_, _, wrongKey, _ := rewardQuest(t, store, 39032)
	initializeMissionQuest(t, store, character, wrongKey, 39032)
	command := game.Command{ID: "final-death/0", Type: "strike.quest.credit", Objective: "saber.sleeper"}
	snapshot := game.Snapshot{ID: "unowned", Owner: account + "/" + character,
		Activity: "fallen-saber", ActivityHash: 0x31a01db8,
		State: map[string]any{"completed": true}, Pending: []game.Command{command}}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), snapshot.ID, 0, raw, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command)
	if err != nil || !applied || len(receipt.RuntimeKeys) != 0 {
		t.Fatalf("unowned decision: %+v %v %v", receipt, applied, err)
	}
	// Replace the wrong current step in this disposable fixture. Keeping two
	// children of one parent would test quarantine rather than late ownership.
	if _, err := store.ReplaceDebugItem(t.Context(), character, wrongKey, nil); err != nil {
		t.Fatal(err)
	}
	_, _, key, _ := rewardQuest(t, store, 39031)
	initializeMissionQuest(t, store, character, key, 39031)
	if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
		t.Fatalf("retry credited later acquisition: %v %v", applied, err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(states) != 1 || states[0].RuntimeKeyHex != key {
		t.Fatalf("quest states: %+v %v", states, err)
	}
	for _, state := range states {
		if state.Values != [8]int32{} || state.ObjectivesComplete {
			t.Fatalf("wrong step or later quest changed: %+v", state)
		}
	}
}

func TestSleeperFinalTurnInRequiresFrameAndRetainsOneRewardAfterReconnect(t *testing.T) {
	store, account, character, path := missionQuestStore(t)
	_, _, questKey, _ := rewardQuest(t, store, 39032)
	initializeMissionQuest(t, store, character, questKey, 39032)
	request := QuestVendorActionRequest{AccountID: account, CharacterID: character, RequestID: "missing-frame", Vendor: 25, Event: 9, Action: 0, Sale: 244}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("final vendor turn-in accepted a missing frame")
	}
	frame := grantRelicFixture(t, store, account, character, 37374)
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("rejected original request gained later frame ownership")
	}
	wrongVendor := request
	wrongVendor.RequestID, wrongVendor.Vendor = "wrong-npc", 24
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), wrongVendor); err == nil {
		t.Fatal("another vendor redeemed the Sleeper frame")
	}
	request.RequestID = "owned-frame"
	receipt, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || !applied || len(receipt.GrantedKeys) != 1 {
		t.Fatal("owned frame did not redeem", receipt, applied, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), frame); err == nil {
		t.Fatal("redeemed frame remains owned")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	for _, requestID := range []string{"owned-frame", "new-session/new-context"} {
		request.RequestID = requestID
		replay, applied, err := reopened.ApplyQuestVendorActionRequest(t.Context(), request)
		if err != nil || applied || !reflect.DeepEqual(receipt, replay) {
			t.Fatal("reconnect repeated final reward", replay, applied, err)
		}
	}
	var count int
	if err := reopened.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=? AND raw_bap_kind=37842`, character).Scan(&count); err != nil || count != 1 {
		t.Fatal("final turn-in did not retain exactly one Sleeper", count, err)
	}
}
