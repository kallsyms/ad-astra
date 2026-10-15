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
	claim := assertQuestStepAdvanced(t, store, character, sleeperKey, 39031, [8]int32{1}, 39032, 3989739295)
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
	if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&afterCount); err != nil || afterCount != itemCount {
		t.Fatalf("objective credit changed inventory: before=%d after=%d error=%v", itemCount, afterCount, err)
	}
	if !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
		t.Fatal("Sleeper transition changed XP")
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
