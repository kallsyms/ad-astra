package db

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func grantLegacyConflictedQuest(t *testing.T, store *Store, account, cid, key string, kind uint16) {
	t.Helper()
	definition, known := investment.QuestByRawKind(kind)
	if !known {
		t.Fatal("fixture quest missing")
	}
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid,
		RuntimeKeyHex: key, RawBAPKind: int(kind), PublicHash: int64(definition.PublicHash),
		Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	// Legacy data can contain two independently complete steps from one parent.
	// Use a persisted fixture rather than asking the new mutation path to create it.
	writeCompleteQuestSnapshot(t, store, cid, key, kind, "")
}

func TestQuestConflictedParentPreservesLegacyStateAndHealthyReconciliation(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	initial, err := store.ListQuestProgress(t.Context(), cid)
	if err != nil || len(initial) != 1 {
		t.Fatal("starter fixture", initial, err)
	}
	healthyKey := initial[0].RuntimeKeyHex
	writeCompleteQuestSnapshot(t, store, cid, healthyKey, 0x9755, "")
	keys := []string{"6001ff0000000901", "6001ff0000000902", "6001ff0000000903"}
	kinds := []uint16{0x9809, 0x980e, 0x980a}
	for index, key := range keys {
		grantLegacyConflictedQuest(t, store, account, cid, key, kinds[index])
	}
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil || values == nil {
		t.Fatal("known scalar fixture", values, err)
	}
	stage, _ := investment.QuestStageByKind(0x9809)
	values[stage.SourceSlot] = stage.Value
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{"native_values": values}); err != nil {
		t.Fatal(err)
	}
	before := make(map[string]Item)
	for _, key := range keys {
		before[key], err = store.ItemByRuntimeKey(t.Context(), key)
		if err != nil {
			t.Fatal(err)
		}
	}
	progressBefore, err := store.ListQuestProgress(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ReconcileQuestConditions(t.Context(), account, cid); err != nil {
		t.Fatal("unrelated conditions/login blocked by legacy parent", err)
	}
	result, advanced, err := store.ReconcileQuestTransitions(t.Context(), account, cid)
	if err != nil || !advanced || len(result.Claims) != 1 || result.Claims[0].RuntimeKeyHex != healthyKey {
		t.Fatal("healthy parent did not advance independently", result, advanced, err)
	}
	for _, key := range keys {
		item, err := store.ItemByRuntimeKey(t.Context(), key)
		if err != nil || !reflect.DeepEqual(item, before[key]) {
			t.Fatal("quarantine changed earned legacy item", key, item, err)
		}
	}
	progressAfter, err := store.ListQuestProgress(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		var previous, current QuestProgress
		for _, state := range progressBefore {
			if state.RuntimeKeyHex == key {
				previous = state
			}
		}
		for _, state := range progressAfter {
			if state.RuntimeKeyHex == key {
				current = state
			}
		}
		if !reflect.DeepEqual(previous, current) {
			t.Fatal("quarantine changed legacy counters/version", key, previous, current)
		}
	}
	character, err = store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	afterValues, err := investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil || afterValues[stage.SourceSlot] != stage.Value {
		t.Fatal("quarantine rewrote ambiguous scalar", afterValues, err)
	}
	conflicts, err := store.ListQuestParentConflicts(t.Context(), account, cid)
	if err != nil || len(conflicts) != 1 || conflicts[0].ParentHash != 4195482834 || len(conflicts[0].Items) != 3 {
		t.Fatal("actionable scoped conflict missing", conflicts, err)
	}
	if _, err := store.ListQuestParentConflicts(t.Context(), "foreign-account", cid); err == nil {
		t.Fatal("foreign account inspected conflict")
	}
	definition, _ := investment.QuestByRawKind(0x9809)
	_, _, err = store.ApplyQuestProgress(t.Context(), QuestProgressMutation{CharacterID: cid,
		RuntimeKeyHex: keys[0], EventID: "fresh-ambiguous-credit", Mode: "increment",
		Objectives: []QuestObjectiveChange{{Hash: definition.Objectives[0].Hash, Value: 1}}})
	var conflict *questParentConflictError
	if !errors.As(err, &conflict) {
		t.Fatal("fresh ambiguous numeric mutation accepted", err)
	}
	_, _, err = store.ClaimQuestReward(t.Context(), account, cid, keys[2], 0x980a, 0, true)
	if !errors.As(err, &conflict) {
		t.Fatal("fresh ambiguous vendor claim accepted", err)
	}
	offers, err := store.ListQuestVendorActions(t.Context(), account, cid, 30)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, offer := range offers {
		if offer.RawKind == 0x980a {
			found = true
			if offer.Eligible || !strings.Contains(offer.Reason, "multiple active steps") {
				t.Fatal("listing disagrees with scoped mutation refusal", offer)
			}
		}
	}
	if !found {
		t.Fatal("conflicted vendor action absent from diagnostic listing")
	}
	// A retained successful receipt stays readable even if later imported items
	// make that parent ambiguous. This cannot mint another reward or successor.
	grantLegacyConflictedQuest(t, store, account, cid, "6001ff0000000904", 0x9755)
	retry, changed, err := store.ClaimQuestReward(t.Context(), account, cid, healthyKey, 0x9755, 0, false)
	if err != nil || changed || retry.SuccessorKey != result.Claims[0].SuccessorKey {
		t.Fatal("historical successful receipt retry changed", retry, changed, err)
	}
	claims, err := store.ListQuestRewardClaims(t.Context(), cid)
	if err != nil || len(claims) != 1 {
		t.Fatal("quarantine minted extra claims", claims, err)
	}
}
