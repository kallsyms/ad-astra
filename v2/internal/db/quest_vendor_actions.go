package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type QuestVendorActionRequest struct {
	AccountID   string `json:"account_id"`
	CharacterID string `json:"character_id"`
	RequestID   string `json:"request_id,omitempty"`
	Vendor      int    `json:"vendor"`
	Event       int    `json:"event"`
	Action      int    `json:"action"`
	Sale        int    `json:"sale"`
}

// QuestVendorActionResult describes the committed inventory changes. Retired
// identities remain in the receipt after deletion so delivery retries can send
// tombstones without inferring them from today's inventory.
type QuestVendorActionResult struct {
	CharacterID         string                    `json:"character_id"`
	Outcome             string                    `json:"outcome"`
	RetiredKeys         []string                  `json:"retired_keys,omitempty"`
	GrantedKeys         []string                  `json:"granted_keys,omitempty"`
	Claim               *QuestRewardClaim         `json:"claim,omitempty"`
	AcquiredKey         string                    `json:"acquired_key,omitempty"`
	Claims              []QuestRewardClaim        `json:"claims,omitempty"`
	Acquisitions        []QuestAcquisitionReceipt `json:"acquisitions,omitempty"`
	NativeValuesUpdated bool                      `json:"native_values_updated,omitempty"`
	LootUpdated         bool                      `json:"loot_updated,omitempty"`
}

// Eligibility is read from the same catalog and transaction predicate as the
// mutation. These signed native indices are not public vendor sale positions.
type QuestVendorActionEligibility struct {
	PolicyID  string `json:"policy_id"`
	Kind      string `json:"kind"`
	QuestHash uint32 `json:"quest_hash"`
	StepHash  uint32 `json:"step_hash"`
	RawKind   uint16 `json:"raw_kind"`
	Vendor    int    `json:"vendor"`
	Event     int    `json:"event"`
	Action    int    `json:"action"`
	Sale      int    `json:"sale"`
	Eligible  bool   `json:"eligible"`
	Reason    string `json:"reason,omitempty"`
}

type questVendorDecision struct {
	Result    QuestVendorActionResult `json:"result"`
	Rejection string                  `json:"rejection,omitempty"`
}

func (result *QuestVendorActionResult) appendClaim(claim QuestRewardClaim) {
	result.Claims = append(result.Claims, claim)
	result.RetiredKeys = append(result.RetiredKeys, claim.RetiredKeys...)
	// Old receipts predate RetiredKeys but still identify their retired step.
	if len(claim.RetiredKeys) == 0 {
		result.RetiredKeys = append(result.RetiredKeys, claim.RuntimeKeyHex)
	}
	result.GrantedKeys = append(result.GrantedKeys, claim.GrantedItems...)
	if claim.SuccessorKey != "" {
		result.GrantedKeys = append(result.GrantedKeys, claim.SuccessorKey)
	}
	for _, acquisition := range claim.Acquisitions {
		result.GrantedKeys = append(result.GrantedKeys, acquisition.RuntimeKeyHex)
	}
	result.NativeValuesUpdated = result.NativeValuesUpdated || claim.NativeValuesUpdated
	if len(result.Claims) == 1 {
		result.Claim = &result.Claims[0]
	} else {
		result.Claim = nil
	}
}

func matchingQuestVendorBinding(bindings []investment.QuestVendorBinding, request QuestVendorActionRequest) (investment.QuestVendorBinding, bool) {
	for _, binding := range bindings {
		if binding.VendorIndex == request.Vendor && binding.EventIndex == request.Event && binding.ActionIndex == request.Action && binding.SaleIndex == request.Sale {
			return binding, true
		}
	}
	return investment.QuestVendorBinding{}, false
}

func vendorQuestEligibilityTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, transition investment.QuestStepTransition, binding investment.QuestVendorBinding) (string, bool, string, error) {
	var claimed int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, transition.StepHash).Scan(&claimed)
	if err == nil {
		return "", false, "quest step already redeemed", nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", false, "", err
	}
	if err := requireUnambiguousQuestParentTx(ctx, tx, account, cid, transition.QuestHash); err != nil {
		var conflict *questParentConflictError
		if errors.As(err, &conflict) {
			return "", false, err.Error(), nil
		}
		return "", false, "", err
	}
	completed, err := questCompletedTx(ctx, tx, cid, transition.QuestHash)
	if err != nil {
		return "", false, "", err
	}
	if completed {
		return "", false, "quest already completed", nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT i.runtime_key_hex FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.character_id=? AND i.owner_account_id=? AND i.raw_bap_kind=? AND i.bucket='quest' AND (i.public_hash=0 OR i.public_hash=?) ORDER BY i.runtime_key_hex`, cid, account, transition.RawKind, transition.StepHash)
	if err != nil {
		return "", false, "", err
	}
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return "", false, "", err
		}
		keys = append(keys, key)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return "", false, "", err
	}
	if len(keys) != 1 {
		return "", false, "one active vendor quest step required", nil
	}
	predicate, err := questEligibilityTx(ctx, tx, account, cid, character, transition.Eligibility, 0)
	if err != nil {
		return "", false, "", err
	}
	if !predicate.known || !predicate.matches {
		return "", false, "quest transition prerequisites not met", nil
	}
	if binding.Eligibility != nil {
		predicate, err = questEligibilityTx(ctx, tx, account, cid, character, *binding.Eligibility, 0)
		if err != nil {
			return "", false, "", err
		}
		if !predicate.known || !predicate.matches {
			return "", false, "native vendor action prerequisites not met", nil
		}
	}
	definition, known := investment.QuestByRawKind(transition.RawKind)
	if !known || len(definition.Objectives) != 1 || definition.Objectives[0].Target != 1 {
		return "", false, "unsupported vendor objective", nil
	}
	progress, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE runtime_key_hex=?`, keys[0]))
	if err == nil {
		if !reflect.DeepEqual(progress.Definition, definition) {
			return "", false, "stored quest definition changed; explicit migration required", nil
		}
		if err := validateQuestPolicyVersion(progress, transition); err != nil {
			return "", false, err.Error(), nil
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", false, "", err
	}
	rewards := []investment.QuestRewardItem{}
	if transition.Reward != nil {
		rewards = append(rewards, transition.Reward.Items...)
		if len(transition.Reward.Choices) != 0 {
			found := false
			for _, choice := range transition.Reward.Choices {
				if choice.Hash == binding.ChoiceHash {
					rewards = append(rewards, choice)
					found = true
					break
				}
			}
			if !found {
				return "", false, "listed quest reward choice required", nil
			}
		} else if binding.ChoiceHash != 0 {
			return "", false, "quest has no reward choice", nil
		}
	} else if binding.ChoiceHash != 0 {
		return "", false, "quest has no reward choice", nil
	}
	costs := map[uint32]int{}
	for _, reward := range rewards {
		item, known := investment.APIItemByHash(reward.Hash)
		if !known || item.ClassType < 0 || item.ClassType > 3 || item.ClassType != 3 && []string{"titan", "hunter", "warlock"}[item.ClassType] != character.Class {
			return "", false, "quest reward class mismatch", nil
		}
		for _, cost := range reward.Costs {
			costs[cost.Hash] += cost.Quantity
		}
	}
	for hash, quantity := range costs {
		var owned int
		definition, known := investment.APIItemByHash(hash)
		if !known {
			return "", false, "", fmt.Errorf("quest cost source identity unavailable")
		}
		if definition.TypeName == "Currency" {
			err := tx.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account, hash).Scan(&owned)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return "", false, "", err
			}
		} else {
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(stack_count),0) FROM items WHERE owner_account_id=? AND character_id=? AND public_hash=? AND container IN ('inventory','backpack') AND locked=0 AND stack_count>0 AND runtime_key_hex NOT IN (SELECT runtime_key_hex FROM activity_pending_rewards)`, account, cid, hash).Scan(&owned); err != nil {
				return "", false, "", err
			}
		}
		if quantity <= 0 || owned < quantity {
			return "", false, "insufficient quest material cost", nil
		}
	}
	return keys[0], true, "", nil
}

func completeVendorQuestStepTx(ctx context.Context, tx *transaction, account, cid string, transition investment.QuestStepTransition, binding investment.QuestVendorBinding) (QuestRewardClaim, bool, error) {
	character, err := lockQuestCharacterTx(ctx, tx, account, cid)
	if err != nil {
		return QuestRewardClaim{}, false, err
	}
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, transition.StepHash).Scan(&raw)
	if err == nil {
		var previous QuestRewardClaim
		if err := json.Unmarshal([]byte(raw), &previous); err != nil {
			return QuestRewardClaim{}, false, err
		}
		if previous.ChoiceHash != binding.ChoiceHash {
			return QuestRewardClaim{}, false, fmt.Errorf("quest already redeemed with another choice")
		}
		return previous, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return QuestRewardClaim{}, false, err
	}
	key, eligible, reason, err := vendorQuestEligibilityTx(ctx, tx, account, cid, character, transition, binding)
	if err != nil {
		return QuestRewardClaim{}, false, err
	}
	if !eligible {
		return QuestRewardClaim{}, false, fmt.Errorf("%s", reason)
	}
	definition, _ := investment.QuestByRawKind(transition.RawKind)
	values := [8]int32{1}
	encodedDefinition, _ := json.Marshal(definition)
	encodedValues, _ := json.Marshal(values)
	if _, err := tx.ExecContext(ctx, `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at,policy_version) VALUES(?,?,?,?,1,?,?) ON CONFLICT(runtime_key_hex) DO UPDATE SET values_json=excluded.values_json,revision=quest_progress.revision+1,updated_at=excluded.updated_at,policy_version=excluded.policy_version`, cid, key, string(encodedDefinition), string(encodedValues), time.Now().UTC().Format(time.RFC3339Nano), transition.DefinitionVersion); err != nil {
		return QuestRewardClaim{}, false, err
	}
	claim, applied, err := claimQuestStepTx(ctx, tx, account, cid, key, transition, binding.ChoiceHash, true)
	if err != nil {
		return QuestRewardClaim{}, false, err
	}
	if binding.CompletionFlag != 0 {
		definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(binding.CompletionFlag)
		// Unmapped legacy binding flags remain evidence only. The exact native
		// tuple still authorizes the turn-in; explicit NativeFlags stay strict.
		if known {
			if err := applyQuestNativeFlagsTx(ctx, tx, account, cid, []investment.QuestNativeFlag{{RuntimeID: binding.CompletionFlag, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3}}); err != nil {
				return QuestRewardClaim{}, false, err
			}
		}
	}
	return claim, applied, nil
}

func (s *Store) ApplyQuestVendorAction(ctx context.Context, account, cid string, vendor, event, action, sale int) (QuestVendorActionResult, bool, error) {
	return s.ApplyQuestVendorActionRequest(ctx, QuestVendorActionRequest{AccountID: account, CharacterID: cid, Vendor: vendor, Event: event, Action: action, Sale: sale})
}

func (s *Store) ApplyQuestVendorActionRequest(ctx context.Context, request QuestVendorActionRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		return s.applyQuestVendorActionAttempt(ctx, request)
	})
}

func (s *Store) applyQuestVendorActionAttempt(ctx context.Context, request QuestVendorActionRequest) (QuestVendorActionResult, bool, error) {
	fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
	if request.AccountID == "" || request.CharacterID == "" || s.accountID != "" && s.accountID != request.AccountID || request.Vendor < 0 || request.Event < 0 || request.Action < 0 || request.Sale < -1 || len(request.RequestID) > 200 || request.RequestID != "" && strings.TrimSpace(request.RequestID) == "" {
		return fail(fmt.Errorf("invalid quest vendor request"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	character, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID)
	if err != nil {
		return fail(err)
	}
	encodedRequest, _ := json.Marshal(request)
	if request.RequestID != "" {
		var oldRequest, raw string
		err := tx.QueryRowContext(ctx, `SELECT request_json,receipt_json FROM quest_vendor_requests WHERE account_id=? AND request_id=?`, request.AccountID, request.RequestID).Scan(&oldRequest, &raw)
		if err == nil {
			if oldRequest != string(encodedRequest) {
				return fail(fmt.Errorf("quest request identity reused with different action"))
			}
			var decision questVendorDecision
			if err := json.Unmarshal([]byte(raw), &decision); err != nil {
				return fail(err)
			}
			if decision.Rejection != "" {
				return fail(fmt.Errorf("%s", decision.Rejection))
			}
			return decision.Result, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fail(err)
		}
	}
	if policy, known := investment.RelicTurnInFor(request.Vendor, request.Event, request.Action, request.Sale); known {
		decision, applied, err := applyRelicTurnInTx(ctx, tx, request, character, policy, time.Now().UTC())
		if err != nil {
			return fail(err)
		}
		return finishQuestVendorDecisionTx(ctx, tx, request, encodedRequest, decision, applied)
	}

	type candidate struct {
		transition  *investment.QuestStepTransition
		acquisition *investment.QuestAcquisitionPolicy
		binding     investment.QuestVendorBinding
	}
	var eligible, retained []candidate
	supported := false
	rejection := "quest prerequisites not met"
	for _, transition := range investment.QuestStepTransitions() {
		binding, match := matchingQuestVendorBinding(transition.VendorBindings, request)
		if !match || transition.Trigger != investment.QuestTransitionVendor {
			continue
		}
		supported = true
		_, ok, reason, err := vendorQuestEligibilityTx(ctx, tx, request.AccountID, request.CharacterID, character, transition, binding)
		if err != nil {
			return fail(err)
		}
		if ok {
			copy := transition
			eligible = append(eligible, candidate{transition: &copy, binding: binding})
		} else {
			rejection = reason
			var raw string
			err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, request.CharacterID, transition.StepHash).Scan(&raw)
			if err == nil {
				var claim QuestRewardClaim
				if err := json.Unmarshal([]byte(raw), &claim); err != nil {
					return fail(err)
				}
				if claim.ChoiceHash == binding.ChoiceHash {
					copy := transition
					retained = append(retained, candidate{transition: &copy, binding: binding})
				}
			} else if !errors.Is(err, sql.ErrNoRows) {
				return fail(err)
			}
		}
	}
	for _, policy := range investment.QuestAcquisitionsByVendorEvent(request.Vendor, request.Event, request.Action, request.Sale) {
		supported = true
		ok, reason, err := questAcquisitionEligibilityTx(ctx, tx, request.AccountID, request.CharacterID, character, policy, request.RequestID)
		if err != nil {
			return fail(err)
		}
		binding, _ := matchingQuestVendorBinding(policy.VendorBindings, request)
		if ok && binding.Eligibility != nil {
			predicate, err := questEligibilityTx(ctx, tx, request.AccountID, request.CharacterID, character, *binding.Eligibility, 0)
			if err != nil {
				return fail(err)
			}
			ok = predicate.known && predicate.matches
			if !ok {
				reason = "native acquisition action prerequisites not met"
			}
		}
		if ok {
			copy := policy
			eligible = append(eligible, candidate{acquisition: &copy, binding: binding})
		} else {
			rejection = reason
			if policy.Reacquire == investment.QuestReacquireNever {
				var raw string
				err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_acquisitions WHERE character_id=? AND quest_hash=?`, request.CharacterID, policy.QuestHash).Scan(&raw)
				if err == nil {
					var receipt QuestAcquisitionReceipt
					if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
						return fail(err)
					}
					if receipt.PolicyID == policy.ID {
						copy := policy
						retained = append(retained, candidate{acquisition: &copy})
					}
				} else if !errors.Is(err, sql.ErrNoRows) {
					return fail(err)
				}
			}
		}
	}
	visitSupported := false
	for _, binding := range investment.QuestObjectiveEventBindings() {
		if binding.EventKind != "vendor-visited" {
			continue
		}
		if _, matched := matchingQuestVendorBinding(binding.VendorBindings, request); matched {
			visitSupported = true
			break
		}
	}
	if !supported && !visitSupported {
		return fail(fmt.Errorf("unsupported quest vendor event"))
	}

	if len(eligible) > 1 || len(eligible) == 0 && len(retained) > 1 {
		return fail(fmt.Errorf("ambiguous quest vendor policy"))
	}
	result := QuestVendorActionResult{CharacterID: request.CharacterID}
	applied := false
	decision := questVendorDecision{}
	if len(eligible) == 0 && len(retained) == 0 {
		if !visitSupported {
			decision.Rejection = rejection
		}
	} else {
		chosen := retained
		if len(eligible) != 0 {
			chosen = eligible
		}
		if chosen[0].transition != nil {
			claim, changed, err := completeVendorQuestStepTx(ctx, tx, request.AccountID, request.CharacterID, *chosen[0].transition, chosen[0].binding)
			if err != nil {
				return fail(err)
			}
			applied = changed
			result.Outcome = "completed"
			result.appendClaim(claim)
		} else {
			receipt, changed, err := acquireQuestTx(ctx, tx, request.AccountID, request.CharacterID, *chosen[0].acquisition, request.RequestID)
			if err != nil {
				return fail(err)
			}
			applied = changed
			if flag := chosen[0].binding.CompletionFlag; changed && flag != 0 {
				if definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(flag); known {
					if err := applyQuestNativeFlagsTx(ctx, tx, request.AccountID, request.CharacterID, []investment.QuestNativeFlag{{RuntimeID: flag, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3}}); err != nil {
						return fail(err)
					}
				}
			}
			result.Outcome = "acquired"
			result.AcquiredKey = receipt.RuntimeKeyHex
			result.Acquisitions = append(result.Acquisitions, receipt)
			result.NativeValuesUpdated = receipt.NativeValuesUpdated
			result.GrantedKeys = []string{receipt.RuntimeKeyHex}
		}
		decision.Result = result
	}
	if visitSupported && decision.Rejection == "" {
		if request.RequestID == "" {
			return fail(fmt.Errorf("native visit request identity required"))
		}
		visit, changed, err := s.applyQuestFactTx(ctx, tx, QuestFactRequest{AccountID: request.AccountID, CharacterID: request.CharacterID, Kind: "vendor-visited", EventID: request.RequestID, VendorIndex: request.Vendor, Event: request.Event, Action: request.Action, Sale: request.Sale}, true)
		if err != nil {
			return fail(err)
		}
		applied = applied || changed
		if result.Outcome == "" {
			result.Outcome = "credited"
		}
		for _, claim := range visit.Claims {
			result.appendClaim(claim)
		}
		decision.Result = result
	}
	return finishQuestVendorDecisionTx(ctx, tx, request, encodedRequest, decision, applied)
}

func finishQuestVendorDecisionTx(ctx context.Context, tx *transaction, request QuestVendorActionRequest, encodedRequest []byte, decision questVendorDecision, applied bool) (QuestVendorActionResult, bool, error) {
	fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }

	if request.RequestID != "" {
		raw, _ := json.Marshal(decision)
		if _, err := tx.ExecContext(ctx, `INSERT INTO quest_vendor_requests(account_id,request_id,character_id,request_json,receipt_json) VALUES(?,?,?,?,?)`, request.AccountID, request.RequestID, request.CharacterID, string(encodedRequest), string(raw)); err != nil {
			return fail(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	if decision.Rejection != "" {
		return fail(fmt.Errorf("%s", decision.Rejection))
	}
	return decision.Result, applied, nil
}

func (s *Store) ListQuestVendorActions(ctx context.Context, account, cid string, vendor int) ([]QuestVendorActionEligibility, error) {
	if s.accountID != "" && s.accountID != account {
		return nil, fmt.Errorf("quest account ownership mismatch")
	}
	return retryValue(ctx, func(ctx context.Context) ([]QuestVendorActionEligibility, error) {
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		character, err := questCharacterTx(ctx, tx, account, cid, false)
		if err != nil {
			return nil, err
		}
		var result []QuestVendorActionEligibility
		if vendor == 25 {
			for _, policy := range investment.RelicTurnInPolicies() {
				_, eligible, reason, err := relicTurnInEligibilityTx(ctx, tx, account, cid, character, policy)
				if err != nil {
					return nil, err
				}
				result = append(result, QuestVendorActionEligibility{PolicyID: fmt.Sprintf("relic-turn-in/%d", policy.RawKind), Kind: "redeem", RawKind: policy.RawKind,
					Vendor: vendor, Event: policy.Event, Action: 0, Sale: policy.Sale, Eligible: eligible, Reason: reason})
			}
		}

		for _, transition := range investment.QuestStepTransitions() {
			if transition.Trigger != investment.QuestTransitionVendor {
				continue
			}
			for _, binding := range transition.VendorBindings {
				if binding.VendorIndex != vendor {
					continue
				}
				_, ok, reason, err := vendorQuestEligibilityTx(ctx, tx, account, cid, character, transition, binding)
				if err != nil {
					return nil, err
				}
				kind := "advance"
				if transition.Reward != nil {
					kind = "redeem"
				}
				result = append(result, QuestVendorActionEligibility{PolicyID: transition.DefinitionVersion, Kind: kind, QuestHash: transition.QuestHash, StepHash: transition.StepHash, RawKind: transition.RawKind, Vendor: vendor, Event: binding.EventIndex, Action: binding.ActionIndex, Sale: binding.SaleIndex, Eligible: ok, Reason: reason})
			}
		}
		for _, policy := range investment.QuestAcquisitions() {
			for _, binding := range policy.VendorBindings {
				if binding.VendorIndex != vendor {
					continue
				}
				// This read describes a potential new request; it never replays a receipt.
				ok, reason, err := questAcquisitionEligibilityTx(ctx, tx, account, cid, character, policy, "")
				if err != nil {
					return nil, err
				}
				if ok && binding.Eligibility != nil {
					predicate, err := questEligibilityTx(ctx, tx, account, cid, character, *binding.Eligibility, 0)
					if err != nil {
						return nil, err
					}
					ok = predicate.known && predicate.matches
					if !ok {
						reason = "native acquisition action prerequisites not met"
					}
				}
				step, _, _ := investment.QuestChainStepByKind(policy.StartKind)
				result = append(result, QuestVendorActionEligibility{PolicyID: policy.ID, Kind: "acquire", QuestHash: policy.QuestHash, StepHash: step.PublicHash, RawKind: policy.StartKind, Vendor: vendor, Event: binding.EventIndex, Action: binding.ActionIndex, Sale: binding.SaleIndex, Eligible: ok, Reason: reason})
			}
		}
		for _, policy := range investment.QuestVendorPurchasePolicies() {
			if policy.VendorIndex != vendor {
				continue
			}
			eligible, reason, err := questPurchaseEligibilityTx(ctx, tx, account, cid, character, policy)
			if err != nil {
				return nil, err
			}
			result = append(result, QuestVendorActionEligibility{PolicyID: policy.ID, Kind: "purchase", RawKind: policy.Item.RawKind, Vendor: vendor, Event: -1, Action: -1, Sale: policy.SaleIndex, Eligible: eligible, Reason: reason})
		}
		return result, nil
	})
}

func mergeQuestChanges(result *QuestVendorActionResult, current QuestVendorActionResult) {
	for _, claim := range current.Claims {
		result.appendClaim(claim)
	}
	result.RetiredKeys = appendUniqueQuestKeys(result.RetiredKeys, current.RetiredKeys)
	result.GrantedKeys = appendUniqueQuestKeys(result.GrantedKeys, current.GrantedKeys)
	result.Acquisitions = append(result.Acquisitions, current.Acquisitions...)
	result.NativeValuesUpdated = result.NativeValuesUpdated || current.NativeValuesUpdated
	result.LootUpdated = result.LootUpdated || current.LootUpdated
}

func appendUniqueQuestKeys(existing, added []string) []string {
	for _, key := range added {
		found := false
		for _, previous := range existing {
			found = found || previous == key
		}
		if !found {
			existing = append(existing, key)
		}
	}
	return existing
}
