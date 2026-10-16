package db

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func writeCompleteQuestSnapshot(t *testing.T, store *Store, cid, key string, kind uint16, version string) {
	t.Helper()
	definition, known := investment.QuestByRawKind(kind)
	if !known {
		t.Fatal("missing fixture objective definition")
	}
	values := [8]int32{}
	for index, objective := range definition.Objectives {
		values[index] = objective.Target
	}
	encodedDefinition, _ := json.Marshal(definition)
	encodedValues, _ := json.Marshal(values)
	if _, err := store.db.ExecContext(t.Context(), `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at,policy_version) VALUES(?,?,?,?,1,'2026-10-14T00:00:00Z',?) ON CONFLICT(runtime_key_hex) DO UPDATE SET definition_json=excluded.definition_json,values_json=excluded.values_json,policy_version=excluded.policy_version`, cid, key, string(encodedDefinition), string(encodedValues), version); err != nil {
		t.Fatal(err)
	}
}

func freshQuestCharacterStore(t *testing.T) (*Store, string, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fresh-quest-character.sqlite")
	store, err := openBackendStore(t, t.Context(), path, "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: "titan", Race: "human", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	return store, created.Character.AccountID, created.Character.ID, path
}

func TestQuestAutomaticRecoveryPreservesManualAndVersionFences(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	initial, _ := store.ListQuestProgress(t.Context(), cid)
	key := initial[0].RuntimeKeyHex
	writeCompleteQuestSnapshot(t, store, cid, key, 0x9755, "obsolete-definition")
	if _, _, err := store.ReconcileQuestTransitions(t.Context(), account, cid); err == nil || !strings.Contains(err.Error(), "explicit migration") {
		t.Fatal("changed policy interpreted old counters", err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), key); err != nil {
		t.Fatal("failed migration retired owned step", err)
	}
	// Legacy empty-version snapshots retain their exact numeric definition check.
	writeCompleteQuestSnapshot(t, store, cid, key, 0x9755, "")
	result, applied, err := store.ReconcileQuestTransitions(t.Context(), account, cid)
	if err != nil || !applied || len(result.Claims) != 1 || result.Claim == nil || len(result.GrantedKeys) != 1 || !result.NativeValuesUpdated {
		t.Fatal("complete owned step not recovered", result, applied, err)
	}
	next := result.Claim.SuccessorKey
	item, err := store.ItemByRuntimeKey(t.Context(), next)
	if err != nil || item.RawBAPKind != 0x9756 {
		t.Fatal("recovery skipped NPC step", item, err)
	}
	// Even persisted complete talk counters cannot perform the explicit NPC action.
	writeCompleteQuestSnapshot(t, store, cid, next, 0x9756, "")
	if again, changed, err := store.ReconcileQuestTransitions(t.Context(), account, cid); err != nil || changed || len(again.Claims) != 0 {
		t.Fatal("automatic recovery performed NPC turn-in", again, changed, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), next); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ReconcileQuestTransitions(t.Context(), "foreign-account", cid); err == nil {
		t.Fatal("foreign account reconciled quest")
	}
}

func TestQuestVendorDelayedContextAndConcurrentOnce(t *testing.T) {
	store, account, cid, path := freshQuestCharacterStore(t)
	// May/June native Zavala tutorial tuple; the first delayed request precedes
	// ownership of Speak to Zavala and must retain that original rejection.
	request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "native-session/41", Vendor: 9, Event: 25, Action: 0, Sale: -1}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("unowned vendor objective accepted")
	}
	initial, _ := store.ListQuestProgress(t.Context(), cid)
	key := initial[0].RuntimeKeyHex
	writeCompleteQuestSnapshot(t, store, cid, key, 0x9755, "")
	if _, _, err := store.ReconcileQuestTransitions(t.Context(), account, cid); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("delayed rejected context gained new ownership")
	}
	request.RequestID = "native-session/42"
	const contenders = 8
	errors := make(chan error, contenders)
	results := make(chan QuestVendorActionResult, contenders)
	var wait sync.WaitGroup
	for index := 0; index < contenders; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			result, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
			errors <- err
			results <- result
		}()
	}
	wait.Wait()
	close(errors)
	close(results)
	for err := range errors {
		if err != nil {
			t.Fatal("concurrent request failed", err)
		}
	}
	var original QuestVendorActionResult
	for result := range results {
		if original.Claim == nil {
			original = result
		} else if !reflect.DeepEqual(original, result) {
			t.Fatal("concurrent retries returned different mutation receipts")
		}
	}
	if original.Claim == nil || original.Claim.StepHash != 716349555 || len(original.RetiredKeys) != 1 || len(original.GrantedKeys) != 2 || len(original.Claim.Acquisitions) != 1 || original.Claim.Acquisitions[0].RawKind != 38771 {
		t.Fatal("tutorial turn-in receipt mismatch", original)
	}
	claims, err := store.ListQuestRewardClaims(t.Context(), cid)
	if err != nil || len(claims) != 2 {
		t.Fatal("concurrency duplicated step claim", claims, err)
	}
	changedRequest := request
	changedRequest.Sale = 99
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), changedRequest); err == nil {
		t.Fatal("request identity accepted changed tuple")
	}
	if _, err := store.ReplaceDebugItem(t.Context(), cid, original.GrantedKeys[0], nil); err != nil {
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
	retry, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || applied || !reflect.DeepEqual(retry, original) {
		t.Fatal("restart retry changed durable mutation", retry, applied, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), original.GrantedKeys[0]); err == nil {
		t.Fatal("retry resurrected later abandoned successor")
	}
}

func TestQuestNativeScopesAndUnknownNegation(t *testing.T) {
	store, account, cid, _ := missionQuestStore(t)
	// Independent installed mappings: obtain an account-scoped and an offer-scoped
	// row, then prove scope/slot identity cannot be substituted by the writer.
	var history, offer investment.QuestNativeFlag
	for runtimeID := 1; runtimeID <= 65535; runtimeID++ {
		source, known := investment.QuestNativeFlagDefinitionByRuntimeID(uint16(runtimeID))
		if !known {
			continue
		}
		flag := investment.QuestNativeFlag{RuntimeID: uint16(runtimeID), Scope: source.Scope, SourceSlot: source.SourceSlot, Value: 3}
		if source.Scope == "account_history" && history.RuntimeID == 0 {
			history = flag
		}
		if source.Scope == "account_offer" && offer.RuntimeID == 0 {
			offer = flag
		}
	}
	if history.RuntimeID == 0 || offer.RuntimeID == 0 {
		t.Fatal("installed scoped definitions missing")
	}
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	character, err := lockQuestCharacterTx(t.Context(), tx, account, cid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `DELETE FROM account_offers WHERE account_id=?`, account); err != nil {
		t.Fatal(err)
	}
	predicate, err := questEligibilityTx(t.Context(), tx, account, cid, character, investment.QuestEligibility{Not: &investment.QuestEligibility{NativeFlags: []investment.QuestNativeFlag{offer}}}, 0)
	if err != nil || predicate.known || predicate.matches {
		t.Fatal("unknown offer baseline passed false predicate", predicate, err)
	}
	if err := applyQuestNativeFlagsTx(t.Context(), tx, account, cid, []investment.QuestNativeFlag{history}); err != nil {
		t.Fatal(err)
	}
	value, known, err := questNativeFlagValueTx(t.Context(), tx, account, character, history)
	if err != nil || !known || value != 3 {
		t.Fatal("account history effect not applied in its scope", value, known, err)
	}
	wrong := history
	wrong.Scope = "character_history"
	if err := applyQuestNativeFlagsTx(t.Context(), tx, account, cid, []investment.QuestNativeFlag{wrong}); err == nil {
		t.Fatal("account flag borrowed character scope")
	}
	if err := applyQuestNativeFlagsTx(t.Context(), tx, account, cid, []investment.QuestNativeFlag{offer}); err == nil {
		t.Fatal("missing account offer baseline synthesized")
	}
}

func TestNewCharacterQuestBaselineDoesNotBackfillExistingUnknown(t *testing.T) {
	store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "new.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: "titan", Race: "human", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.CharacterNativeValues(created.Character.ProgressionJSON)
	if err != nil || len(values) != 1024 || values[32] != 100 {
		t.Fatal("new character did not receive qualified starter stage", values, err)
	}
	progress, err := store.ListQuestProgress(t.Context(), created.Character.ID)
	if err != nil || len(progress) != 1 || progress[0].Definition.RawKind != 0x9755 || progress[0].Values != [8]int32{} || progress[0].Revision != 1 {
		t.Fatal("starter quest lacks known zero baseline", progress, err)
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE characters SET progression_json='{}' WHERE id=?`, created.Character.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestVendorAction(t.Context(), created.Character.AccountID, created.Character.ID, 9, 25, 0, -1); err == nil {
		t.Fatal("unowned later step accepted")
	}
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := lockQuestCharacterTx(t.Context(), tx, created.Character.AccountID, created.Character.ID); err != nil {
		t.Fatal(err)
	}
	if updated, err := applyQuestNativeValuesTx(t.Context(), tx, created.Character.ID, []investment.QuestNativeValue{{RuntimeID: 481, SourceSlot: 32, Value: 200}}); err != nil || updated {
		t.Fatal("unknown scalar overlay was invented or blocked independent progression", updated, err)
	}
	known, err := questNativeValuesKnownTx(t.Context(), tx, created.Character.ID)
	if err != nil || known {
		t.Fatal("unknown scalar baseline materialized", known, err)
	}
}

func TestQuestAcquisitionTransactionOnceAndRollback(t *testing.T) {
	store, account, cid, _ := missionQuestStore(t)
	step, parent, known := investment.QuestChainStepByKind(38889)
	if !known {
		t.Fatal("declared fixture chain missing")
	}
	class := investment.ClassTitan
	policy := investment.QuestAcquisitionPolicy{ID: "fixture-declared-source", QuestHash: parent, StartKind: step.RawKind, DefinitionVersion: "fixture-v1", Reacquire: investment.QuestReacquireNever, Eligibility: investment.QuestEligibility{MinLevel: 9, Class: &class}}
	acquire := func(policy investment.QuestAcquisitionPolicy) (QuestAcquisitionReceipt, bool, error) {
		return retryReceipt(t.Context(), func(_ context.Context) (QuestAcquisitionReceipt, bool, error) {
			tx, err := store.db.BeginTx(t.Context(), nil)
			if err != nil {
				return QuestAcquisitionReceipt{}, false, err
			}
			defer tx.Rollback()
			receipt, applied, err := acquireQuestTx(t.Context(), tx, account, cid, policy, "")
			if err != nil {
				return receipt, false, err
			}
			if err := tx.Commit(); err != nil {
				return receipt, false, err
			}
			return receipt, applied, nil
		})
	}
	if _, _, err := acquire(policy); err == nil {
		t.Fatal("level prerequisite bypassed")
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE characters SET level=9 WHERE id=?`, cid); err != nil {
		t.Fatal(err)
	}
	wrong := policy
	wrong.QuestHash++
	if _, _, err := acquire(wrong); err == nil {
		t.Fatal("source chain identity mismatch accepted")
	}
	receipt, applied, err := acquire(policy)
	if err != nil || !applied || receipt.RuntimeKeyHex == "" {
		t.Fatal("declared acquisition failed", receipt, applied, err)
	}
	if _, err := store.ReplaceDebugItem(t.Context(), cid, receipt.RuntimeKeyHex, nil); err != nil {
		t.Fatal(err)
	}
	retry, applied, err := acquire(policy)
	if err != nil || applied || !reflect.DeepEqual(receipt, retry) {
		t.Fatal("abandonment farmed initial acquisition", retry, applied, err)
	}
	policy.DefinitionVersion = "fixture-v2"
	if _, _, err := acquire(policy); err == nil || !strings.Contains(err.Error(), "explicit migration") {
		t.Fatal("acquisition definition changed silently", err)
	}
	var count int
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM quest_acquisitions WHERE character_id=?`, cid).Scan(&count); err != nil || count != 1 {
		t.Fatal(fmt.Sprint("acquisition receipt count ", count), err)
	}
}

func TestHouseWolvesNativeAcquisitionVisitsAndAbandonRetry(t *testing.T) {
	store, account, cid, _ := missionQuestStore(t)
	values := make([]int32, investment.NativeValueEntryCount)
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{investment.NativeValuesProgressionKey: values}); err != nil {
		t.Fatal(err)
	}
	request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "petra/1", Vendor: 39, Event: 18, Action: 0, Sale: -1}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("Petra acquisition ignored native prerequisite")
	}
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lockQuestCharacterTx(t.Context(), tx, account, cid); err != nil {
		t.Fatal(err)
	}
	if err := applyQuestNativeFlagsTx(t.Context(), tx, account, cid, []investment.QuestNativeFlag{{RuntimeID: 185, Scope: "character_history", SourceSlot: 70, Value: 3}, {RuntimeID: 5991, Scope: "character_history", SourceSlot: 1590, Value: 0}}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("old rejected acquisition context gained newly met prerequisite")
	}
	// A real fresh native request selects the first native ordered step, not the
	// following Petra talk step or a display-level parent reward.
	request.RequestID = "petra/2"
	result, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || !applied || result.AcquiredKey == "" || !result.NativeValuesUpdated {
		t.Fatal("qualified Petra acquisition failed", result, applied, err)
	}
	item, err := store.ItemByRuntimeKey(t.Context(), result.AcquiredKey)
	if err != nil || item.RawBAPKind != 39112 {
		t.Fatal("acquisition skipped Welcome to the Reef", item, err)
	}
	offers, err := store.ListQuestVendorActions(t.Context(), account, cid, 39)
	if err != nil {
		t.Fatal(err)
	}
	for _, offer := range offers {
		if offer.PolicyID == "native-vendor-39-18-quest-625511881" && offer.Eligible {
			t.Fatal("owned acquisition still advertised", offer)
		}
	}
	for index, visit := range [][2]int{{38, 10}, {37, 0}, {35, 2}} {
		visitRequest := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: fmt.Sprintf("reef-visit/%d", index), Vendor: visit[0], Event: visit[1], Action: 0, Sale: -1}
		changed, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), visitRequest)
		if err != nil || !applied {
			t.Fatal("exact source NPC visit rejected", changed, applied, err)
		}
		states, err := store.ListQuestProgress(t.Context(), cid)
		if err != nil || len(states) != 1 {
			t.Fatal(states, err)
		}
		if index < 2 {
			if states[0].RuntimeKeyHex != result.AcquiredKey || states[0].Values[index] != 1 || states[0].ObjectivesComplete || len(changed.Claims) != 0 {
				t.Fatal("partial NPC visit skipped remaining objectives", states, changed)
			}
		} else if len(changed.Claims) != 1 || states[0].Definition.RawKind != 39113 || states[0].Values != [8]int32{} {
			t.Fatal("all three visits did not advance to explicit Petra talk", states, changed)
		}
		if retry, reapplied, err := store.ApplyQuestVendorActionRequest(t.Context(), visitRequest); err != nil || reapplied || !reflect.DeepEqual(retry, changed) {
			t.Fatal("NPC visit retry changed decision", retry, reapplied, err)
		}
	}
	states, _ := store.ListQuestProgress(t.Context(), cid)
	if _, err := store.ReplaceDebugItem(t.Context(), cid, states[0].RuntimeKeyHex, nil); err != nil {
		t.Fatal(err)
	}
	request.RequestID = "petra/3"
	retry, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || applied || retry.AcquiredKey != result.AcquiredKey {
		t.Fatal("abandonment regranted one-time acquisition", retry, applied, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), result.AcquiredKey); err == nil {
		t.Fatal("abandoned/retired initial step resurrected")
	}
}

func TestTutorialCurrentEquipmentUsesExactGrantedIdentity(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	initial, _ := store.ListQuestProgress(t.Context(), cid)
	if _, err := store.ReplaceDebugItem(t.Context(), cid, initial[0].RuntimeKeyHex, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE characters SET level=2 WHERE id=?`, cid); err != nil {
		t.Fatal(err)
	}
	_, _, _, _ = rewardQuest(t, store, 0x9759)
	cache, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "tutorial-weapon/1", Vendor: 25, Event: 19, Action: 0, Sale: 249})
	if err != nil || !applied || cache.Claim == nil || len(cache.Claim.GrantedItems) != 1 {
		t.Fatal("native weapon reward missing", cache, applied, err)
	}
	if result, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid); err != nil || applied || len(result.Claims) != 0 {
		t.Fatal("existing primary weapon satisfied reward-specific tutorial", result, applied, err)
	}
	rewarded, err := store.ItemByRuntimeKey(t.Context(), cache.Claim.GrantedItems[0])
	if err != nil {
		t.Fatal(err)
	}
	unrelated := "6001ff0000000001"
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: unrelated, RawBAPKind: rewarded.RawBAPKind, PublicHash: rewarded.PublicHash, Bucket: rewarded.Bucket, Container: "backpack", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	if err := testInventoryMutation(t, store, APIMutation{Action: "EquipItem", CharacterID: cid, ItemKey: unrelated}); err != nil {
		t.Fatal(err)
	}
	if _, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid); err != nil || applied {
		t.Fatal("same item definition borrowed actual granted identity", applied, err)
	}
	if err := testInventoryMutation(t, store, APIMutation{Action: "EquipItem", CharacterID: cid, ItemKey: rewarded.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	// The live API reconciles equipped-item conditions in the same transaction.
	// A subsequent reconciliation must be a no-op, not another advancement.
	if _, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid); err != nil || applied {
		t.Fatal("equipment condition was not committed with the mutation", applied, err)
	}
	states, _ := store.ListQuestProgress(t.Context(), cid)
	if len(states) != 1 || states[0].Definition.RawKind != 0x975b {
		t.Fatal("equipment condition skipped Amanda NPC step", states)
	}
}

func TestQuestComputedProgressionBoundaryIgnoresRosterCache(t *testing.T) {
	store, account, cid, _ := missionQuestStore(t)
	definition, _ := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	for _, threshold := range []int{4, 5, 37, 38, 39, 40} {
		var boundary int64
		for index := 0; index < threshold; index++ {
			boundary += definition.Steps[index]
		}
		for _, offset := range []int64{-1, 0} {
			if _, err := store.db.ExecContext(t.Context(), `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,0,0) ON CONFLICT(character_id,slot) DO UPDATE SET value0=excluded.value0`, cid, definition.Slot, boundary+offset); err != nil {
				t.Fatal(err)
			}
			if _, err := store.db.ExecContext(t.Context(), `UPDATE characters SET level=40 WHERE id=?`, cid); err != nil {
				t.Fatal(err)
			}
			tx, err := store.db.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			character, err := lockQuestCharacterTx(t.Context(), tx, account, cid)
			if err != nil {
				t.Fatal(err)
			}
			result, err := questEligibilityTx(t.Context(), tx, account, cid, character, investment.QuestEligibility{Progressions: []investment.QuestProgressionRequirement{{Hash: investment.ProgressionCharacterLevel, MinRank: threshold}}}, 0)
			tx.Rollback()
			if err != nil || !result.known || result.matches != (offset == 0) {
				t.Fatalf("rank%d boundary%d offset%d: %+v %v", threshold, boundary, offset, result, err)
			}
		}
	}
	if _, _, err := store.ReconcileQuestConditions(t.Context(), "foreign-account", cid); err == nil {
		t.Fatal("foreign account accessed computed conditions")
	}
}

func TestQuestBountyFactOriginalOwnedDecision(t *testing.T) {
	for _, ownedBefore := range []bool{true, false} {
		t.Run(fmt.Sprint(ownedBefore), func(t *testing.T) {
			store, account, cid, _ := missionQuestStore(t)
			var questKey string
			grantQuest := func() {
				_, _, questKey, _ = rewardQuest(t, store, 38700)
				initializeMissionQuest(t, store, cid, questKey, 38700)
			}
			if ownedBefore {
				grantQuest()
			}
			bountyKey := "6001ff0000000100"
			if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: bountyKey, RawBAPKind: 0x96fe, Bucket: "bounty", Container: "inventory", StackCount: 1}); err != nil {
				t.Fatal(err)
			}
			if _, _, err := store.ApplyQuestProgress(t.Context(), change(cid, bountyKey, "fixture-earned-bounty", "set", QuestObjectiveChange{Hash: 1730759188, Value: 30})); err != nil {
				t.Fatal(err)
			}
			receipt, applied, err := store.ClaimBounty(t.Context(), account, cid, bountyKey, 0x96fe)
			if err != nil || !applied || receipt.QuestChanges == nil {
				t.Fatal("bounty lacked atomic quest decision", receipt, applied, err)
			}
			if len(receipt.QuestChanges.Claims) != boolCount(ownedBefore) {
				t.Fatal("bounty used wrong ownership boundary", receipt.QuestChanges)
			}
			if !ownedBefore {
				grantQuest()
			}
			retry, applied, err := store.ClaimBounty(t.Context(), account, cid, bountyKey, 0x96fe)
			if err != nil || applied || !reflect.DeepEqual(receipt, retry) {
				t.Fatal("bounty retry changed quest owned-set decision", retry, applied, err)
			}
			decision, applied, err := store.ApplyQuestFact(t.Context(), QuestFactRequest{AccountID: account, CharacterID: cid, EventID: "delivery-alias", Kind: "bounty-claimed", BountyKey: bountyKey})
			if err != nil || applied || !reflect.DeepEqual(decision, *receipt.QuestChanges) {
				t.Fatal("fact delivery reevaluated bounty ownership", decision, applied, err)
			}
			if !ownedBefore {
				states, _ := store.ListQuestProgress(t.Context(), cid)
				if len(states) != 1 || states[0].RuntimeKeyHex != questKey || states[0].Values != [8]int32{} {
					t.Fatal("old bounty credited later acquisition", states)
				}
			}
		})
	}
}

func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestQuestActivityFactOriginalOwnedDecision(t *testing.T) {
	for _, ownedBefore := range []bool{true, false} {
		t.Run(fmt.Sprint(ownedBefore), func(t *testing.T) {
			store, account, cid, _ := missionQuestStore(t)
			// The demo seed owns a later class-intro child. This test declares
			// either an absent parent or its initial child, never both at once.
			items, err := store.ItemsForCharacter(t.Context(), cid)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range items {
				definition, known := investment.APIItemByRawKind(uint16(item.RawBAPKind))
				if item.Bucket == "quest" && known && definition.QuestlineHash == 2843507888 {
					if _, err := store.ReplaceDebugItem(t.Context(), cid, item.RuntimeKeyHex, nil); err != nil {
						t.Fatal(err)
					}
				}
			}
			var questKey string
			grantQuest := func() {
				_, _, questKey, _ = rewardQuest(t, store, 0x9755)
				initializeMissionQuest(t, store, cid, questKey, 0x9755)
			}
			if ownedBefore {
				grantQuest()
			}
			state, _ := json.Marshal(map[string]any{"owner": account + "/" + cid, "activity": "guardian-intro", "state": map[string]any{"completed": true}})
			if err := store.CommitGameState(t.Context(), "source-guardian", 0, state, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			award := ActivityAward{InstanceID: "source-guardian", EventID: "mission-complete", AccountID: account, CharacterID: cid, CompletionCommandID: "genuine-persisted-completion", CompletedHistory: []int{40}}
			receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
			if err != nil || !applied || receipt.QuestChanges == nil || len(receipt.QuestChanges.Claims) != boolCount(ownedBefore) {
				t.Fatal("activity did not atomically decide owned quest", receipt, applied, err)
			}
			if !ownedBefore {
				grantQuest()
			}
			decision, applied, err := store.ApplyQuestFact(t.Context(), QuestFactRequest{AccountID: account, CharacterID: cid, EventID: "delivery-alias", Kind: "activity-completed", InstanceID: "source-guardian", AwardEventID: "mission-complete"})
			if err != nil || applied || !reflect.DeepEqual(decision, *receipt.QuestChanges) {
				t.Fatal("old activity fact changed eligible ownership", decision, applied, err)
			}
			if !ownedBefore {
				states, _ := store.ListQuestProgress(t.Context(), cid)
				if len(states) != 1 || states[0].RuntimeKeyHex != questKey || states[0].Values != [8]int32{} {
					t.Fatal("old activity credited later quest", states)
				}
			}
		})
	}
}

func TestQuestStageRepairPreservesUnknownAndSourceIdentity(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	initial, _ := store.ListQuestProgress(t.Context(), cid)
	if _, err := store.ReplaceDebugItem(t.Context(), cid, initial[0].RuntimeKeyHex, nil); err != nil {
		t.Fatal(err)
	}
	_, _, key, _ := rewardQuest(t, store, 0x9756)
	result, applied, err := store.ReconcileQuestTransitions(t.Context(), account, cid)
	if err != nil || !applied || !result.NativeValuesUpdated || len(result.Claims) != 0 {
		t.Fatal("owned stage repair missing", result, applied, err)
	}
	character, _ := store.Character(t.Context(), cid)
	values, _ := investment.CharacterNativeValues(character.ProgressionJSON)
	if values[32] != 200 {
		t.Fatal("stage repair inferred stage from counters", values[32])
	}
	if _, applied, err := store.ReconcileQuestTransitions(t.Context(), account, cid); err != nil || applied {
		t.Fatal("unchanged stage repair was not idempotent", applied, err)
	}
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{investment.NativeValuesProgressionKey: nil}); err != nil {
		t.Fatal(err)
	}
	if result, applied, err := store.ReconcileQuestTransitions(t.Context(), account, cid); err != nil || applied || result.NativeValuesUpdated {
		t.Fatal("unknown baseline became a zero stage vector", result, applied, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), key); err != nil {
		t.Fatal("stage-only reconciliation retired NPC step", err)
	}
}

func TestQuestActivityStartExactBindingAndOriginalDecision(t *testing.T) {
	store, account, cid, _ := missionQuestStore(t)
	level, _ := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	var rank25 int64
	for index := 0; index < 25; index++ {
		rank25 += level.Steps[index]
	}
	createInstance := func(id, kind string, hash uint32) {
		state, _ := json.Marshal(map[string]any{"instance_id": id, "owner": account + "/" + cid, "activity": kind, "activity_hash": hash})
		if err := store.CommitGameState(t.Context(), id, 0, state, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	createInstance("coming-war-low-rank", "coming-war", 0x8c78c021)
	if result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "coming-war-low-rank"); err != nil || applied || len(result.GrantedKeys) != 0 {
		t.Fatal("admission borrowed roster rank", result, applied, err)
	}
	if _, err := store.db.ExecContext(t.Context(), `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,0,0) ON CONFLICT(character_id,slot) DO UPDATE SET value0=excluded.value0`, cid, level.Slot, rank25); err != nil {
		t.Fatal(err)
	}
	if result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "coming-war-low-rank"); err != nil || applied || len(result.GrantedKeys) != 0 {
		t.Fatal("old admission gained later eligibility", result, applied, err)
	}
	createInstance("coming-war-wrong-definition", "coming-war", 0x8c78c020)
	if result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "coming-war-wrong-definition"); err != nil || applied || len(result.GrantedKeys) != 0 {
		t.Fatal("activity kind borrowed another definition", result, applied, err)
	}
	createInstance("coming-war-qualified", "coming-war", 0x8c78c021)
	result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "coming-war-qualified")
	if err != nil || !applied || len(result.GrantedKeys) != 1 || !result.NativeValuesUpdated {
		t.Fatal("source-qualified retail activity acquisition failed", result, applied, err)
	}
	item, err := store.ItemByRuntimeKey(t.Context(), result.GrantedKeys[0])
	if err != nil || item.RawBAPKind != 38913 {
		t.Fatal("activity acquisition skipped first owned step", item, err)
	}
	if _, err := store.ReplaceDebugItem(t.Context(), cid, item.RuntimeKeyHex, nil); err != nil {
		t.Fatal(err)
	}
	retry, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "coming-war-qualified")
	if err != nil || applied || !reflect.DeepEqual(result, retry) {
		t.Fatal("activity admission retry changed original decision", retry, applied, err)
	}
	createInstance("coming-war-after-abandon", "coming-war", 0x8c78c021)
	if result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "coming-war-after-abandon"); err != nil || applied || len(result.GrantedKeys) != 0 {
		t.Fatal("new activity restart farmed one-time quest", result, applied, err)
	}
	if _, _, err := store.ApplyQuestActivityStart(t.Context(), "foreign-account", cid, "coming-war-qualified"); err == nil {
		t.Fatal("foreign account replayed activity acquisition")
	}
}

func TestClassIntroductionCacheAndOfflineEquipment(t *testing.T) {
	for _, fixture := range []struct {
		class                     string
		start, armor, weaponNPC   uint16
		vendor, talk, cache, sale int
		rewardKind                int
		rewardHash                int64
	}{
		{"titan", 0x9755, 0x9758, 0x9759, 9, 25, 29, 112, 0x80d3, 248874959},
		{"hunter", 0x974d, 0x9750, 0x9751, 10, 25, 20, 114, 0x8017, 3459525417},
		{"warlock", 0x975d, 0x9760, 0x9761, 11, 22, 23, 112, 0x818f, 4068236668},
	} {
		t.Run(fixture.class, func(t *testing.T) {
			store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "class-introduction.sqlite"), "none")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: fixture.class, Race: "human", Gender: "masculine"})
			if err != nil {
				t.Fatal(err)
			}
			account, cid := created.Character.AccountID, created.Character.ID
			initial, _ := store.ListQuestProgress(t.Context(), cid)
			if len(initial) != 1 || initial[0].Definition.RawKind != fixture.start {
				t.Fatal("constructor omitted class source firststep", initial)
			}
			state, _ := json.Marshal(map[string]any{"instance_id": "class-guardian", "owner": account + "/" + cid, "activity": "guardian-intro", "state": map[string]any{"completed": true}, "pending": []map[string]string{{"id": "class-guardian-completion", "type": "mission.complete"}}})
			if err := store.CommitGameState(t.Context(), "class-guardian", 0, state, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			award, _, err := store.ApplyActivityAward(t.Context(), ActivityAward{InstanceID: "class-guardian", EventID: "mission-complete", AccountID: account, CharacterID: cid, CompletionCommandID: "class-guardian-completion", CompletedHistory: []int{40}})
			if err != nil || award.QuestChanges == nil || len(award.QuestChanges.Claims) != 1 {
				t.Fatal("ordinary class Guardian did not auto replace firststep", award, err)
			}
			if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "class-talk/1", Vendor: fixture.vendor, Event: fixture.talk, Action: 0, Sale: -1}); err != nil {
				t.Fatal(err)
			}
			cacheRequest := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "class-cache/1", Vendor: fixture.vendor, Event: fixture.cache, Action: 0, Sale: fixture.sale}
			cache, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), cacheRequest)
			if err != nil || !applied || cache.Claim == nil || len(cache.Claim.GrantedItems) != 1 {
				t.Fatal("class cache did not resolve normal armor grant", cache, applied, err)
			}
			reward, err := store.ItemByRuntimeKey(t.Context(), cache.Claim.GrantedItems[0])
			if err != nil || reward.RawBAPKind != fixture.rewardKind || reward.PublicHash != fixture.rewardHash || reward.Bucket != "chest" {
				t.Fatal("cache published package instead of qualified armor recipe", reward, err)
			}
			if _, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid); err != nil || applied {
				t.Fatal("starter armor borrowed cache identity", applied, err)
			}
			talents, err := store.ItemTalents(t.Context(), reward.ID)
			if err != nil || talents.ItemLevel != 3 || talents.RequiredLevel != 1 || talents.QualityLevel != 5 {
				t.Fatal("cache armor lost qualified functional talent metadata", talents, err)
			}
			expectedGlimmer := 0
			if fixture.class == "titan" || fixture.class == "warlock" {
				expectedGlimmer = 50
			}
			if cache.Claim.Glimmer != expectedGlimmer {
				t.Fatal("cache currency differed from captured/default policy", cache.Claim.Glimmer, expectedGlimmer)
			}
			unrelated := "6001ff0000000200"
			if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: unrelated, RawBAPKind: reward.RawBAPKind, PublicHash: reward.PublicHash, Bucket: reward.Bucket, Container: "backpack", StackCount: 1}); err != nil {
				t.Fatal(err)
			}
			own, err := store.WithAccount(t.Context(), account)
			if err != nil {
				t.Fatal(err)
			}
			if err := own.APIMutate(t.Context(), APIMutation{Action: "EquipItem", CharacterID: cid, ItemKey: unrelated}); err != nil {
				t.Fatal(err)
			}
			before, _ := store.ListQuestProgress(t.Context(), cid)
			beforeArmor := findQuestProgressKind(t, before, fixture.armor)
			if len(before) != 2 || beforeArmor.Values != [8]int32{} {
				t.Fatal("unrelated runtime armor satisfied tutorial", before)
			}
			if err := own.APIMutate(t.Context(), APIMutation{Action: "EquipItem", CharacterID: cid, ItemKey: reward.RuntimeKeyHex}); err != nil {
				t.Fatal(err)
			}
			after, _ := store.ListQuestProgress(t.Context(), cid)
			afterNPC := findQuestProgressKind(t, after, fixture.weaponNPC)
			if len(after) != 2 || afterNPC.Values != [8]int32{} {
				t.Fatal("offline authenticated equipment did not atomically advance", after)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), beforeArmor.RuntimeKeyHex); err == nil {
				t.Fatal("equipment left retired tutorial step alive")
			}
			retry, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), cacheRequest)
			if err != nil || applied || !reflect.DeepEqual(cache, retry) {
				t.Fatal("cache retry regranted armor or changed receipt", retry, applied, err)
			}
		})
	}
}

func TestNativeActivityResultFreezesOwnedSetBeforeWholeWrite(t *testing.T) {
	for _, ownership := range []string{"owned", "later-acquired", "abandoned"} {
		t.Run(ownership, func(t *testing.T) {
			store, account, cid, path := missionQuestStore(t)
			var originalKey string
			grant := func() {
				_, _, originalKey, _ = rewardQuest(t, store, 0x98c0)
				initializeMissionQuest(t, store, cid, originalKey, 0x98c0)
			}
			if ownership != "later-acquired" {
				grant()
			}
			state, _ := json.Marshal(map[string]any{"instance_id": "speaker-native", "owner": account + "/" + cid, "activity": "tower-speaker-cinematic", "activity_hash": uint32(0xd8b2ad53)})
			if err := store.CommitGameState(t.Context(), "speaker-native", 0, state, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			request := NativeActivityResultRequest{AccountID: account, CharacterID: cid, InstanceID: "speaker-native", EventID: "native-producer/serial-1/admission-1", ActivityHash: 0xd8b2ad53, PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("typed-native-result-fixture")))}
			if _, _, err := store.CommitNativeActivityResult(t.Context(), request); err == nil {
				t.Fatal("native result committed without prepared owned set")
			}
			if err := store.PrepareNativeActivityResult(t.Context(), request); err != nil {
				t.Fatal(err)
			}
			claims, err := store.ListQuestRewardClaims(t.Context(), cid)
			if err != nil || len(claims) != 0 {
				t.Fatal("prepare credited before whole write", claims, err)
			}
			if ownership == "later-acquired" {
				grant()
			}
			if ownership == "abandoned" {
				if _, err := store.ReplaceDebugItem(t.Context(), cid, originalKey, nil); err != nil {
					t.Fatal(err)
				}
			}
			changed := request
			changed.PayloadSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("different-native-body")))
			if err := store.PrepareNativeActivityResult(t.Context(), changed); err == nil {
				t.Fatal("prepared native producer accepted changed payload")
			}
			changed = request
			changed.EventID = "another-serial"
			if _, _, err := store.CommitNativeActivityResult(t.Context(), changed); err == nil {
				t.Fatal("prepared native producer accepted changed identity")
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			store, err = openBackendStore(t, t.Context(), path, "")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.PrepareNativeActivityResult(t.Context(), request); err != nil {
				t.Fatal("restart failed exact prepared retry", err)
			}
			result, applied, err := store.CommitNativeActivityResult(t.Context(), request)
			if err != nil || !applied || len(result.Claims) != boolCount(ownership == "owned") {
				t.Fatal("native commit changed original owned set", result, applied, err)
			}
			retry, applied, err := store.CommitNativeActivityResult(t.Context(), request)
			if err != nil || applied || !reflect.DeepEqual(result, retry) {
				t.Fatal("native commit retry changed decision", retry, applied, err)
			}
			if ownership == "later-acquired" {
				states, _ := store.ListQuestProgress(t.Context(), cid)
				found := false
				for _, state := range states {
					if state.RuntimeKeyHex == originalKey {
						found = true
						if state.Values != [8]int32{} {
							t.Fatal("old native result credited later acquisition", state)
						}
					}
				}
				if !found {
					t.Fatal("later acquisition was retired by old result")
				}
			}
			if _, _, err := store.CommitNativeActivityResult(t.Context(), NativeActivityResultRequest{AccountID: "foreign", CharacterID: cid, InstanceID: request.InstanceID, EventID: request.EventID, ActivityHash: request.ActivityHash, PayloadSHA256: request.PayloadSHA256}); err == nil {
				t.Fatal("foreign account replayed native result")
			}
		})
	}
}

func TestQuestNativeAccountCurrencyCostIsAtomicAndOnce(t *testing.T) {
	store, account, cid, _ := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, store, 38982)
	request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "fiscal/1", Vendor: 17, Event: 1, Action: 0, Sale: 38}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("unfunded account price accepted")
	}
	if _, err := store.db.ExecContext(t.Context(), `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,20000) ON CONFLICT(account_id,public_hash) DO UPDATE SET value=20000`, account, questGlimmerHash); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("rejected oldcontext gained later currency balance")
	}
	request.RequestID = "fiscal/2"
	result, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || !applied || result.Claim == nil || !reflect.DeepEqual(result.Claim.CurrencyCosts, []QuestCurrencyCost{{Hash: 3159615086, Quantity: 15000}}) {
		t.Fatal("qualified account price was not consumed", result, applied, err)
	}
	var balance int
	if err := store.db.QueryRowContext(t.Context(), `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account, questGlimmerHash).Scan(&balance); err != nil || balance != 5000 {
		t.Fatal("wallet debit mismatch", balance, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), key); err == nil {
		t.Fatal("paid step was not retired")
	}
	request.RequestID = "fiscal/3"
	retry, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || applied || !reflect.DeepEqual(result, retry) {
		t.Fatal("new nativecontext recharged existing once claim", retry, applied, err)
	}
	if err := store.db.QueryRowContext(t.Context(), `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account, questGlimmerHash).Scan(&balance); err != nil || balance != 5000 {
		t.Fatal("retry charged wallet again", balance, err)
	}
}
