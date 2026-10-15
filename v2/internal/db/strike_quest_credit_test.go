package db

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func pendingStrikeQuest(t *testing.T, store *Store, account, character, instance, activity string, hash uint32, commands ...game.Command) {
	t.Helper()
	snapshot := game.Snapshot{ID: instance, Owner: account + "/" + character, Activity: activity, ActivityHash: hash, Pending: commands}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(context.Background(), instance, 0, raw, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
}

func TestStrikeQuestCreditsRequireExactVariantAndPersistedCommand(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, store, 38716)
	initializeMissionQuest(t, store, character, key, 38716)
	command := game.Command{ID: "darkblade-kill/0", Type: "strike.quest.credit", Objective: "sunless.arc"}
	pendingStrikeQuest(t, store, account, character, "ordinary", "sunless-cell", 0x920d685b, command)
	pendingStrikeQuest(t, store, account, character, "quest-no-outbox", "sunless-cell", 0x8529c59a)
	pendingStrikeQuest(t, store, account, character, "quest", "sunless-cell", 0x8529c59a, command)
	for _, instance := range []string{"ordinary", "quest-no-outbox"} {
		if _, _, err := store.ApplyStrikeQuestCredit(context.Background(), account, character, instance, command); err == nil {
			t.Fatalf("accepted %s", instance)
		}
	}
	if _, _, err := store.ApplyStrikeQuestCredit(context.Background(), "another-account", character, "quest", command); err == nil {
		t.Fatal("credited foreign character")
	}
	xp := missionQuestXP(t, store, character)
	receipt, applied, err := store.ApplyStrikeQuestCredit(context.Background(), account, character, "quest", command)
	if err != nil || !applied || !reflect.DeepEqual(receipt.RuntimeKeys, []string{key}) {
		t.Fatalf("credit: %+v %v %v", receipt, applied, err)
	}
	beforeClaim := assertQuestStepAdvanced(t, store, character, key, 38716, [8]int32{1, 1}, 38717, 2055602672)
	before, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(before) != 1 {
		t.Fatal("unexpected successor state", before, err)
	}
	if _, applied, err = store.ApplyStrikeQuestCredit(context.Background(), account, character, "quest", command); err != nil || applied {
		t.Fatalf("retry: %v %v", applied, err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	afterClaim := assertQuestStepAdvanced(t, store, character, key, 38716, [8]int32{1, 1}, 38717, 2055602672)
	if err != nil || !reflect.DeepEqual(states, before) || !reflect.DeepEqual(beforeClaim, afterClaim) {
		t.Fatalf("retry changed successor or completed receipt: %+v %v", states, err)
	}
	if !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
		t.Fatal("quest kill credit inferred XP reward")
	}
	command.Objective = "sunless.void"
	if _, _, err = store.ApplyStrikeQuestCredit(context.Background(), account, character, "quest", command); err == nil {
		t.Fatal("receipt accepted a different credit")
	}
}

func TestStrikeQuestEmptyDecisionCannotCreditLaterAcquisition(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	command := game.Command{ID: "darkblade-kill/0", Type: "strike.quest.credit", Objective: "sunless.solar"}
	pendingStrikeQuest(t, store, account, character, "quest-empty", "sunless-cell", 0x8529c59a, command)
	receipt, applied, err := store.ApplyStrikeQuestCredit(context.Background(), account, character, "quest-empty", command)
	if err != nil || !applied || len(receipt.RuntimeKeys) != 0 {
		t.Fatalf("empty: %+v %v %v", receipt, applied, err)
	}
	_, _, key, _ := rewardQuest(t, store, 38723)
	initializeMissionQuest(t, store, character, key, 38723)
	if _, applied, err = store.ApplyStrikeQuestCredit(context.Background(), account, character, "quest-empty", command); err != nil || applied {
		t.Fatalf("retry: %v %v", applied, err)
	}
	states, err := store.ListQuestProgress(context.Background(), character)
	if err != nil || len(states) != 1 || states[0].Values != [8]int32{} {
		t.Fatalf("late quest credited: %+v %v", states, err)
	}
}

func TestShieldQuestCreditsEachBrotherAndPreservesOtherObjectives(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, store, 38986)
	initializeMissionQuest(t, store, character, key, 38986)
	melee := game.Command{ID: "melee-kill/0", Type: "strike.quest.credit", Objective: "shield.valus-mauual"}
	mortar := game.Command{ID: "mortar-kill/0", Type: "strike.quest.credit", Objective: "shield.valus-tluurn"}
	pendingStrikeQuest(t, store, account, character, "brothers", "shield-brothers", 0xd51e1dca, melee, mortar)
	for i, command := range []game.Command{melee, melee, mortar} {
		_, applied, err := store.ApplyStrikeQuestCredit(context.Background(), account, character, "brothers", command)
		if err != nil || applied != (i != 1) {
			t.Fatalf("credit%d: %v %v", i, applied, err)
		}
		if i == 2 {
			assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
			continue
		}
		states, err := store.ListQuestProgress(t.Context(), character)
		if err != nil || len(states) != 1 || states[0].RuntimeKeyHex != key || states[0].Values != [8]int32{1, 0} || states[0].ObjectivesComplete {
			t.Fatalf("progress%d: %+v %v", i, states, err)
		}
		claims, err := store.ListQuestRewardClaims(t.Context(), character)
		if err != nil || len(claims) != 0 {
			t.Fatal("first brother retired the quest before both objectives completed", claims, err)
		}
	}
	before, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(before) != 1 {
		t.Fatal("unexpected successor state", before, err)
	}
	beforeClaim := assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
	for _, command := range []game.Command{melee, mortar} {
		if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "brothers", command); err != nil || applied {
			t.Fatal("brother retry repeated a retired-step award", applied, err)
		}
	}
	after, err := store.ListQuestProgress(t.Context(), character)
	afterClaim := assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
	if err != nil || !reflect.DeepEqual(before, after) || !reflect.DeepEqual(beforeClaim, afterClaim) {
		t.Fatal("brother retry changed the successor or completed receipt", err)
	}
}

func TestStrikeQuestCommandIdentityIsScopedToActivityInstance(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, store, 38986)
	initializeMissionQuest(t, store, character, key, 38986)
	for _, trial := range []struct{ instance, credit string }{
		{"first-run", "shield.valus-mauual"},
		{"second-run", "shield.valus-tluurn"},
	} {
		command := game.Command{ID: "terminal/0", Type: "strike.quest.credit", Objective: trial.credit}
		pendingStrikeQuest(t, store, account, character, trial.instance, "shield-brothers", 0xd51e1dca, command)
		if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, trial.instance, command); err != nil || !applied {
			t.Fatalf("%s credit: applied=%v error=%v", trial.instance, applied, err)
		}
	}
	assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
}

func TestOrdinaryStrikeQuestRequiresEarnedCompletion(t *testing.T) {
	for _, trial := range []struct {
		activity, credit    string
		hash                uint32
		kind, successorKind uint16
		successorHash       uint32
	}{
		{"sunless-cell", "sunless.complete", 0x920d685b, 39066, 39067, 49392834},
		{"shield-brothers", "shield.complete", 0xbdbb8a41, 39060, 39061, 1722579380},
		{"fallen-saber", "saber.complete", 0x020bca3c, 39069, 39070, 3132582128},
	} {
		t.Run(trial.activity, func(t *testing.T) {
			store, account, character, _ := missionQuestStore(t)
			_, _, key, _ := rewardQuest(t, store, trial.kind)
			initializeMissionQuest(t, store, character, key, trial.kind)
			xp := missionQuestXP(t, store, character)
			command := game.Command{ID: "finish/0", Type: "strike.quest.credit", Objective: trial.credit}
			for _, completed := range []bool{false, true} {
				instance := "unfinished"
				if completed {
					instance = "completed"
				}
				snapshot := game.Snapshot{
					ID: instance, Owner: account + "/" + character, Activity: trial.activity, ActivityHash: trial.hash,
					State: map[string]any{"completed": completed}, Pending: []game.Command{command},
				}
				raw, err := json.Marshal(snapshot)
				if err != nil {
					t.Fatal(err)
				}
				if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
					t.Fatal(err)
				}
				_, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, instance, command)
				if completed && (err != nil || !applied) || !completed && (err == nil || applied) {
					t.Fatalf("completed=%v applied=%v error=%v", completed, applied, err)
				}
				if completed {
					assertQuestStepAdvanced(t, store, character, key, trial.kind, [8]int32{1}, trial.successorKind, trial.successorHash)
					if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, instance, command); err != nil || applied {
						t.Fatal("completed strike retry repeated credit", applied, err)
					}
					assertQuestStepAdvanced(t, store, character, key, trial.kind, [8]int32{1}, trial.successorKind, trial.successorHash)
					continue
				}
				states, err := store.ListQuestProgress(t.Context(), character)
				if err != nil || len(states) != 1 || states[0].RuntimeKeyHex != key || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
					t.Fatalf("unfinished strike changed quest progress: %+v error=%v", states, err)
				}
			}
			if !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
				t.Fatal("completion credit inferred quest XP")
			}
		})
	}
}
