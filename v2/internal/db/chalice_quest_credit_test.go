package db

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestChaliceQuestCreditRequiresCompletionAndPreservesQuestRewards(t *testing.T) {
	for _, hash := range []uint32{0x75aaf5c8, 0x7b8b5941, 0x78882a7c, 0xacb681d8} {
		t.Run(fmt.Sprintf("%08x", hash), func(t *testing.T) {
			store, account, character, _ := missionQuestStore(t)
			_, _, chaliceKey, _ := rewardQuest(t, store, 39320)
			initializeMissionQuest(t, store, character, chaliceKey, 39320)
			_, _, otherKey, _ := rewardQuest(t, store, 39069)
			initializeMissionQuest(t, store, character, otherKey, 39069)
			beforeCharacter, err := store.Character(t.Context(), character)
			if err != nil {
				t.Fatal(err)
			}
			xp := missionQuestXP(t, store, character)
			var itemCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&itemCount); err != nil {
				t.Fatal(err)
			}
			command := game.Command{ID: "malok-death/0", Type: "strike.quest.credit", Objective: "chalice.complete"}
			for _, trial := range []struct {
				name, activity string
				hash           uint32
				completed      bool
				pending        bool
				accepted       bool
			}{
				{name: "unfinished", activity: "blighted-chalice", hash: hash, pending: true},
				{name: "wrong activity", activity: "summoning-pits", hash: hash, completed: true, pending: true},
				{name: "wrong alias", activity: "blighted-chalice", hash: 0x91d7a4c7, completed: true, pending: true},
				{name: "missing outbox", activity: "blighted-chalice", hash: hash, completed: true},
				{name: "earned completion", activity: "blighted-chalice", hash: hash, completed: true, pending: true, accepted: true},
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
				if err := store.CommitGameState(t.Context(), snapshot.ID, 0, raw, []byte(`{}`)); err != nil {
					t.Fatal(err)
				}
				if _, _, err := store.ApplyStrikeQuestCredit(t.Context(), "foreign-account", character, snapshot.ID, command); err == nil {
					t.Fatal("foreign owner received credit")
				}
				receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command)
				if !trial.accepted {
					if err == nil || applied {
						t.Fatalf("%s accepted: %+v %v %v", trial.name, receipt, applied, err)
					}
					continue
				}
				if err != nil || !applied || !reflect.DeepEqual(receipt.RuntimeKeys, []string{chaliceKey}) {
					t.Fatalf("credit: %+v %v %v", receipt, applied, err)
				}
				before, err := store.ListQuestProgress(t.Context(), character)
				if err != nil {
					t.Fatal(err)
				}
				if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
					t.Fatalf("retry: %v %v", applied, err)
				}
				after, err := store.ListQuestProgress(t.Context(), character)
				if err != nil || !reflect.DeepEqual(before, after) {
					t.Fatal("delivery retry changed quest state", err)
				}
			}
			states, err := store.ListQuestProgress(t.Context(), character)
			if err != nil || len(states) != 2 {
				t.Fatal("unexpected quest states", states, err)
			}
			for _, state := range states {
				if state.RuntimeKeyHex == chaliceKey {
					if state.Values != [8]int32{1} || !state.ObjectivesComplete {
						t.Fatal("Malok objective was not completed", state)
					}
				} else if state.RuntimeKeyHex != otherKey || state.Values != [8]int32{} || state.ObjectivesComplete {
					t.Fatal("unrelated quest changed", state)
				}
			}
			var afterCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&afterCount); err != nil || itemCount != afterCount {
				t.Fatal("objective credit changed inventory", err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), chaliceKey); err != nil {
				t.Fatal("objective credit retired the quest step", err)
			}
			claims, err := store.ListQuestRewardClaims(t.Context(), character)
			if err != nil || len(claims) != 0 || !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
				t.Fatal("objective credit inferred a quest reward", err)
			}
			afterCharacter, err := store.Character(t.Context(), character)
			if err != nil || !reflect.DeepEqual(beforeCharacter, afterCharacter) {
				t.Fatal("objective credit advanced questline stage or character progression", err)
			}
		})
	}
}

func TestChaliceEmptyCreditReceiptCannotCreditLaterAcquisition(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	command := game.Command{ID: "malok-death/0", Type: "strike.quest.credit", Objective: "chalice.complete"}
	snapshot := game.Snapshot{ID: "unowned-completion", Owner: account + "/" + character,
		Activity: "blighted-chalice", ActivityHash: 0x78882a7c,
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
		t.Fatal("empty credit decision failed", receipt, applied, err)
	}
	_, _, key, _ := rewardQuest(t, store, 39320)
	initializeMissionQuest(t, store, character, key, 39320)
	if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
		t.Fatal("retry credited a quest acquired after completion", applied, err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(states) != 1 || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
		t.Fatal("later acquisition changed", states, err)
	}
}
