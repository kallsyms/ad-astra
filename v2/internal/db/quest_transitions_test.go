package db

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestQuestVendorRetiredCostReceiptSurvivesRetry(t *testing.T) {
	store, account, character, path := missionQuestStore(t)
	_, _, quest, _ := rewardQuest(t, store, 38705)
	policy, binding, known := investment.QuestRewardByVendorEvent(21, 3, 0, 95)
	if !known {
		t.Fatal("independent supported sword vendor binding missing")
	}
	var choice investment.QuestRewardItem
	for _, item := range policy.Choices {
		if item.Hash == binding.ChoiceHash {
			choice = item
		}
	}
	if len(choice.Costs) == 0 {
		t.Fatal("supported sword has no material cost")
	}
	expected := []string{quest}
	var partial string
	for index, cost := range choice.Costs {
		definition, known := investment.APIItemByHash(cost.Hash)
		if !known || cost.Quantity <= 1 {
			t.Fatal("supported material cost changed")
		}
		if _, err := store.db.ExecContext(t.Context(), `DELETE FROM items WHERE owner_account_id=? AND character_id=? AND public_hash=?`, account, character, cost.Hash); err != nil {
			t.Fatal(err)
		}
		whole := fmt.Sprintf("60000019ff01%04x", index*2)
		remaining := fmt.Sprintf("60000019ff01%04x", index*2+1)
		for _, stack := range []struct {
			key      string
			quantity int
		}{{whole, 1}, {remaining, cost.Quantity + 4}} {
			if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: character,
				RuntimeKeyHex: stack.key, PublicHash: int64(definition.Hash), RawBAPKind: int(definition.RawKind),
				Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: stack.quantity}); err != nil {
				t.Fatal(err)
			}
		}
		expected = append(expected, whole)
		partial = remaining
	}
	claim, applied, err := store.CompleteVendorQuestReward(t.Context(), account, character, 21, 3, 0, 95)
	if err != nil || !applied {
		t.Fatal("supported material-backed claim failed", claim, applied, err)
	}
	actual := slices.Clone(claim.RetiredKeys)
	slices.Sort(actual)
	slices.Sort(expected)
	if !slices.Equal(actual, expected) || slices.Contains(actual, partial) {
		t.Fatal("receipt omitted a retired cost or tombstoned a surviving stack", actual, expected)
	}
	remaining, err := store.ItemByRuntimeKey(t.Context(), partial)
	if err != nil || remaining.StackCount != 5 {
		t.Fatal("partial material stack did not survive", remaining, err)
	}
	// Later independent inventory changes do not change the original mutation
	// receipt, and retry must not re-create the consumed identities or reward.
	if _, err := store.ReplaceDebugItem(t.Context(), character, partial, nil); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	retry, applied, err := store.CompleteVendorQuestReward(t.Context(), account, character, 21, 3, 0, 95)
	if err != nil || applied || !reflect.DeepEqual(retry, claim) {
		t.Fatal("reopened retry changed the cost retirement receipt", retry, applied, err)
	}
	for _, key := range append(expected, partial) {
		if _, err := store.ItemByRuntimeKey(t.Context(), key); err == nil {
			t.Fatal("retry resurrected a consumed or later removed identity", key)
		}
	}
}

func TestQuestStepInsertUsesAllocatorAndKnownZeroBaseline(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	step, parent, known := investment.QuestChainStepByKind(38889)
	if !known {
		t.Fatal("supported quest chain missing")
	}
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := lockQuestCharacterTx(t.Context(), tx, account, character); err != nil {
		t.Fatal(err)
	}
	key, err := insertQuestStepTx(t.Context(), tx, account, character, step, parent, "2026-10-14T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	progress, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(progress) != 1 || progress[0].RuntimeKeyHex != key || progress[0].Values != [8]int32{} || progress[0].Revision != 1 {
		t.Fatal("new quest lacks its known objective baseline", progress, err)
	}
	item, err := store.ItemByRuntimeKey(t.Context(), key)
	if err != nil || item.RawBAPKind != int(step.RawKind) || item.CharacterID != character {
		t.Fatal("allocated quest identity mismatch", item, err)
	}
	copy, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "copied.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer copy.Close()
	if _, err := store.CopyTo(t.Context(), copy); err != nil {
		t.Fatal(err)
	}
	got, err := copy.ListQuestProgress(t.Context(), character)
	if err != nil || !reflect.DeepEqual(got, progress) {
		t.Fatal("durable copy lost quest baseline", got, err)
	}
}
