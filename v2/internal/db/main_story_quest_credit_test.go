package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestMainStoryQuestCreditRequiresOwnedCompletedOrdinaryMission(t *testing.T) {
	for _, trial := range []struct {
		Activity, Command   string
		Hash                uint32
		Kind, SuccessorKind uint16
		SuccessorHash       uint32
	}{
		{"regicide", "regicide.complete", 0xc280b997, 38926, 38927, 3339677238},
		{"a-kell-rising", "a-kell-rising.complete", 0xaec1f80e, 39116, 39117, 1754795744},
		{"the-silent-fang", "the-silent-fang.complete", 0x22915411, 39121, 39122, 895412665},
		{"black-garden", "black-garden.complete", 0x53ad8482, 39142, 39143, 125491408},
		{"ruling-house", "ruling-house.complete", 0xa64dc3f8, 39123, 39124, 1754795751},
		{"queens-ransom", "queens-ransom.complete", 0x60391bdf, 39128, 39129, 1754795748},
		{"wolves-gambit", "wolves-gambit.complete", 0xd5230014, 39126, 39127, 1754795749},
		{"eye-of-a-gate-lord", "eye-of-a-gate-lord.complete", 0xcaa57e4e, 39136, 39137, 2134204356},
		{"enemy-of-my-enemy", "enemy-of-my-enemy.complete", 0xece80ead, 38919, 38920, 3433529836},
		{"lost-to-light", "lost-to-light.complete", 0x4f2ca5ee, 38921, 38922, 3488003837},
		{"promethean-code", "promethean-code.complete", 0xfcc4b6bb, 38924, 38925, 536491215},
		{"chamber-night", "chamber-night.complete", 0xdd37b120, 39109, 39110, 2905391643},
		{"scourge-of-winter", "scourge-of-winter.complete", 0xcaa57e4f, 39114, 39115, 1754795745},
		{"sword-crota", "sword-crota.complete", 0xdd37b121, 39081, 39082, 1589234007},
		{"worlds-grave", "worlds-grave.complete", 0xdd37b126, 39107, 39108, 2905391642},
		{"dark-beyond", "dark-beyond.complete", 0xdd37b124, 39105, 39106, 2905391641},
		{"coming-war", "coming-war.complete", 0x8c78c021, 38913, 38914, 1392201709},
		{"a-strangers-call", "a-strangers-call.complete", 0xcaa57e48, 39132, 39133, 4123137946},
	} {
		t.Run(trial.Activity, func(t *testing.T) {
			store, account, character, _ := missionQuestStore(t)
			_, _, questKey, _ := rewardQuest(t, store, trial.Kind)
			initializeMissionQuest(t, store, character, questKey, trial.Kind)
			beforeCharacter, err := store.Character(t.Context(), character)
			if err != nil {
				t.Fatal(err)
			}
			xp := missionQuestXP(t, store, character)
			var itemCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&itemCount); err != nil {
				t.Fatal(err)
			}
			command := game.Command{ID: "earned-completion/0", Type: "strike.quest.credit", Objective: trial.Command}
			for _, state := range []struct {
				Name, Activity               string
				Hash                         uint32
				Completed, Pending, Accepted bool
			}{
				{"unfinished", trial.Activity, trial.Hash, false, true, false},
				{"foreign-activity", "foreign", trial.Hash, true, true, false},
				{"foreign-difficulty", trial.Activity, 0, true, true, false},
				{"missing-outbox", trial.Activity, trial.Hash, true, false, false},
				{"earned", trial.Activity, trial.Hash, true, true, true},
			} {
				snapshot := game.Snapshot{ID: state.Name, Owner: account + "/" + character, Activity: state.Activity, ActivityHash: state.Hash, State: map[string]any{"completed": state.Completed}}
				if state.Pending {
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
					t.Fatal("foreign owner received story credit")
				}
				receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command)
				if !state.Accepted {
					if err == nil || applied {
						t.Fatal("unearned story credit accepted", state.Name, receipt)
					}
					continue
				}
				if err != nil || !applied || !reflect.DeepEqual(receipt.RuntimeKeys, []string{questKey}) {
					t.Fatal("earned story objective not credited", receipt, applied, err)
				}
				if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
					t.Fatal("delivery retry repeated story credit", err)
				}
			}
			assertQuestStepAdvanced(t, store, character, questKey, trial.Kind, [8]int32{1}, trial.SuccessorKind, trial.SuccessorHash)
			states, err := store.ListQuestProgress(t.Context(), character)
			if err != nil || len(states) != 1 {
				t.Fatal("unexpected active quest state", states, err)
			}
			var afterCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&afterCount); err != nil || afterCount != itemCount {
				t.Fatal("story objective credit granted an item", err)
			}
			if !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
				t.Fatal("story transition changed XP")
			}
			assertQuestCreditPreservesCharacter(t, store, beforeCharacter)
		})
	}
}

func TestMainStoryEmptyCreditDoesNotApplyToLaterQuestAcquisition(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	command := game.Command{ID: "earned-completion/0", Type: "strike.quest.credit", Objective: "dark-beyond.complete"}
	snapshot := game.Snapshot{ID: "unowned-story-quest", Owner: account + "/" + character, Activity: "dark-beyond", ActivityHash: 0xdd37b124,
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
		t.Fatal("empty quest applicability decision failed", receipt, err)
	}
	_, _, key, _ := rewardQuest(t, store, 39105)
	initializeMissionQuest(t, store, character, key, 39105)
	if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
		t.Fatal("retry invented retrospective quest applicability", err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(states) != 1 || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
		t.Fatal("later quest acquisition received old mission credit", states, err)
	}
}

func TestQueensRansomUnownedCreditCannotApplyAfterLaterAcquisition(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	command := game.Command{ID: "earned215/0", Type: "strike.quest.credit", Objective: "queens-ransom.complete"}
	snapshot := game.Snapshot{ID: "unowned215", Owner: account + "/" + character, Activity: "queens-ransom", ActivityHash: 0x60391bdf,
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
		t.Fatal("unowned215 applicability decision failed", receipt, err)
	}
	_, _, key, _ := rewardQuest(t, store, 39128)
	initializeMissionQuest(t, store, character, key, 39128)
	if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
		t.Fatal("retry invented retrospective215 applicability", err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(states) != 1 || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
		t.Fatal("later39128 acquisition received old215 credit", states, err)
	}
}

// Successor kinds and hashes in these tests are fixed from the installed parent
// step arrays in captures/ps3/analysis/20260912-quest-rules/catalog.json. They
// intentionally do not derive expectations from the runtime transition policy.
func assertQuestStepAdvanced(t *testing.T, store *Store, character, oldKey string, oldKind uint16, completedValues [8]int32, successorKind uint16, successorHash uint32, rewardKinds ...uint16) QuestRewardClaim {
	t.Helper()
	claims, err := store.ListQuestRewardClaims(t.Context(), character)
	if err != nil || len(claims) != 1 {
		t.Fatalf("expected one completed-step receipt: %+v error=%v", claims, err)
	}
	claim := claims[0]
	completed := claim.CompletedProgress
	if claim.CharacterID != character || claim.RuntimeKeyHex != oldKey || completed.RuntimeKeyHex != oldKey || completed.CharacterID != character {
		t.Fatalf("completed-step receipt has the wrong owner or instance: %+v", claim)
	}
	if completed.Definition.RawKind != oldKind || claim.StepHash != completed.Definition.PublicHash || completed.Values != completedValues || !completed.ObjectivesComplete {
		t.Fatalf("completed-step receipt lost the earned objective snapshot: %+v", claim)
	}
	if claim.SuccessorKey == "" || claim.SuccessorKey == oldKey || !reflect.DeepEqual(claim.RetiredKeys, []string{oldKey}) {
		t.Fatalf("transition retired an unexpected item or omitted its successor: %+v", claim)
	}
	if claim.Marks != 0 || len(claim.GrantedItems) != len(rewardKinds) || len(claim.Acquisitions) != 0 {
		t.Fatalf("transition granted an unexpected reward: %+v", claim)
	}
	for index, kind := range rewardKinds {
		item, err := store.ItemByRuntimeKey(t.Context(), claim.GrantedItems[index])
		if err != nil || item.RawBAPKind != int(kind) || item.CharacterID != character {
			t.Fatal("transition granted the wrong reward", item, err)
		}
	}
	if len(claim.ProgressRequests) == 0 || claim.DefinitionVersion == "" {
		t.Fatalf("transition omitted durable request or definition provenance: %+v", claim)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), oldKey); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("completed quest item remains: error=%v", err)
	}
	item, err := store.ItemByRuntimeKey(t.Context(), claim.SuccessorKey)
	if err != nil || item.CharacterID != character || item.RawBAPKind != int(successorKind) || item.PublicHash != int64(successorHash) {
		t.Fatalf("wrong successor item: %+v error=%v", item, err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, state := range states {
		if state.RuntimeKeyHex == oldKey {
			t.Fatal("retired quest counter remains active", state)
		}
		if state.RuntimeKeyHex == claim.SuccessorKey {
			found = true
			if state.Definition.RawKind != successorKind || state.Definition.PublicHash != successorHash || state.Values != [8]int32{} || state.Revision != 1 || state.ObjectivesComplete {
				t.Fatal("successor did not begin with fresh objective counters", state)
			}
		}
	}
	if !found {
		t.Fatal("successor has no persisted objective state", claim)
	}
	return claim
}

func assertQuestCreditPreservesCharacter(t *testing.T, store *Store, before Character) {
	t.Helper()
	after, err := store.Character(t.Context(), before.ID)
	if err != nil {
		t.Fatal(err)
	}
	var beforeProfile, afterProfile map[string]any
	if err := json.Unmarshal([]byte(before.ProgressionJSON), &beforeProfile); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(after.ProgressionJSON), &afterProfile); err != nil {
		t.Fatal(err)
	}
	// Source-qualified parent stage publication is allowed. All other character
	// progression and appearance must survive the quest item replacement.
	delete(beforeProfile, investment.NativeValuesProgressionKey)
	delete(afterProfile, investment.NativeValuesProgressionKey)
	if !reflect.DeepEqual(beforeProfile, afterProfile) {
		t.Fatal("quest transition changed unrelated character progression")
	}
	before.ProgressionJSON, after.ProgressionJSON = "", ""
	if before != after {
		t.Fatal("quest transition changed character metadata", before, after)
	}
}
