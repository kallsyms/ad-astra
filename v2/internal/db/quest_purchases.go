package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const questPurchasesSchema = `CREATE TABLE IF NOT EXISTS quest_purchase_requests (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 request_id TEXT NOT NULL,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 request_json TEXT NOT NULL,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(account_id,request_id))`

type QuestVendorPurchaseRequest struct {
	AccountID    string `json:"account_id"`
	CharacterID  string `json:"character_id"`
	RequestID    string `json:"request_id"`
	Vendor       int    `json:"vendor"`
	Sale         int    `json:"sale"`
	HasTimestamp bool   `json:"has_timestamp"`
	Timestamp    uint64 `json:"timestamp"`
}

type questPurchaseDecision struct {
	PolicyID          string                  `json:"policy_id"`
	DefinitionVersion string                  `json:"definition_version"`
	CurrencyCosts     []QuestCurrencyCost     `json:"currency_costs,omitempty"`
	Result            QuestVendorActionResult `json:"result"`
	Rejection         string                  `json:"rejection,omitempty"`
}

func questPurchaseEligibilityTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, policy investment.QuestVendorPurchasePolicy) (bool, string, error) {
	predicate, err := questEligibilityTx(ctx, tx, account, cid, character, policy.Eligibility, 0)
	if err != nil {
		return false, "", err
	}
	if !predicate.known || !predicate.matches {
		return false, "native purchase prerequisites not met", nil
	}
	item, known := investment.APIItemByHash(policy.Item.Hash)
	if !known || item.RawKind != policy.Item.RawKind || policy.Item.Quantity < 1 || policy.Item.Quantity > item.MaxStack || policy.ID == "" || policy.DefinitionVersion == "" {
		return false, "", fmt.Errorf("invalid quest purchase source policy")
	}
	if item.ClassType < 0 || item.ClassType > 3 || item.ClassType != 3 && []string{"titan", "hunter", "warlock"}[item.ClassType] != character.Class {
		return false, "purchase item class mismatch", nil
	}
	totals := map[uint32]int{}
	for _, cost := range policy.Item.Costs {
		if cost.Quantity < 1 {
			return false, "", fmt.Errorf("invalid quest purchase cost")
		}
		totals[cost.Hash] += cost.Quantity
	}
	for hash, quantity := range totals {
		balance, err := questCostBalanceTx(ctx, tx, account, cid, hash)
		if err != nil {
			return false, "", err
		}
		if balance < quantity {
			return false, "insufficient purchase cost", nil
		}
	}
	return true, "", nil
}

func questCostBalanceTx(ctx context.Context, tx *transaction, account, cid string, hash uint32) (int, error) {
	definition, known := investment.APIItemByHash(hash)
	if !known {
		return 0, fmt.Errorf("quest cost source identity unavailable")
	}
	var balance int
	if definition.TypeName == "Currency" {
		err := tx.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account, hash).Scan(&balance)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return balance, err
	}
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(stack_count),0) FROM items WHERE owner_account_id=? AND character_id=? AND public_hash=? AND container IN ('inventory','backpack')`, account, cid, hash).Scan(&balance)
	return balance, err
}

// The native purchase's cost, item grant and original owned quest decision are
// one transaction. A later acquisition cannot inherit an older purchase.
func (s *Store) ApplyQuestVendorPurchase(ctx context.Context, request QuestVendorPurchaseRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		policy, known := investment.QuestVendorPurchasePolicyBySale(request.Vendor, request.Sale)
		if !known || request.AccountID == "" || request.CharacterID == "" || strings.TrimSpace(request.RequestID) == "" || len(request.RequestID) > 256 || !request.HasTimestamp && request.Timestamp != 0 || s.accountID != "" && s.accountID != request.AccountID {
			return fail(fmt.Errorf("unsupported quest vendor purchase"))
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
		var reserved int
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM vendor_purchases WHERE account_id=? AND request_id=?`, request.AccountID, request.RequestID).Scan(&reserved)
		if err == nil {
			return fail(fmt.Errorf("purchase request identity already belongs to another sale"))
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fail(err)
		}
		encodedRequest, _ := json.Marshal(request)
		var previous, raw string
		err = tx.QueryRowContext(ctx, `SELECT request_json,receipt_json FROM quest_purchase_requests WHERE account_id=? AND request_id=?`, request.AccountID, request.RequestID).Scan(&previous, &raw)
		if err == nil {
			if previous != string(encodedRequest) {
				return fail(fmt.Errorf("purchase request identity reused with different sale"))
			}
			var decision questPurchaseDecision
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
		decision := questPurchaseDecision{PolicyID: policy.ID, DefinitionVersion: policy.DefinitionVersion, Result: QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "purchased"}}
		eligible, reason, err := questPurchaseEligibilityTx(ctx, tx, request.AccountID, request.CharacterID, character, policy)
		if err != nil {
			return fail(err)
		}
		if !eligible {
			decision.Rejection = reason
		} else {
			// Capture membership before inserting the purchased item or replacing a step.
			owned, err := activeQuestItemsTx(ctx, tx, request.AccountID, request.CharacterID)
			if err != nil {
				return fail(err)
			}
			for _, cost := range policy.Item.Costs {
				retired, err := consumeQuestCostTx(ctx, tx, request.AccountID, request.CharacterID, cost)
				if err != nil {
					return fail(err)
				}
				decision.Result.RetiredKeys = append(decision.Result.RetiredKeys, retired...)
				if definition, known := investment.APIItemByHash(cost.Hash); known && definition.TypeName == "Currency" {
					decision.CurrencyCosts = append(decision.CurrencyCosts, QuestCurrencyCost{Hash: cost.Hash, Quantity: cost.Quantity})
				}
			}
			item, _ := investment.APIItemByHash(policy.Item.Hash)
			allocated, err := nextItemRuntimeKeyTx(ctx, tx)
			if err != nil {
				return fail(err)
			}
			key := fmt.Sprintf("%016x", allocated)
			if err := insertItemTx(ctx, tx, GrantItemInput{OwnerAccountID: request.AccountID, CharacterID: request.CharacterID, RuntimeKeyHex: key, RawBAPKind: int(item.RawKind), PublicHash: int64(item.Hash), Name: item.Name, Bucket: investment.BucketName(item.BucketHash), Container: "backpack", StackCount: policy.Item.Quantity, PowerLevel: policy.Item.ItemLevel}, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
				return fail(err)
			}
			if err := applyQuestRewardTalentsTx(ctx, tx, key, policy.Item); err != nil {
				return fail(err)
			}
			decision.Result.GrantedKeys = append(decision.Result.GrantedKeys, key)
			for _, ownedItem := range owned {
				completed, err := completedOwnedQuestItemTx(ctx, tx, request.CharacterID, ownedItem)
				if err != nil {
					return fail(err)
				}
				if completed {
					continue
				}
				var changes []QuestObjectiveChange
				definition, defined := investment.QuestByRawKind(ownedItem.kind)
				if !defined || ownedItem.publicHash != 0 && ownedItem.publicHash != definition.PublicHash {
					continue
				}
				for _, binding := range policy.Objectives {
					if binding.RawKind != ownedItem.kind {
						continue
					}
					for _, objective := range definition.Objectives {
						if objective.Hash == binding.ObjectiveHash {
							changes = append(changes, QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
						}
					}
				}
				if len(changes) == 0 {
					continue
				}
				var baseline int
				err = tx.QueryRowContext(ctx, `SELECT 1 FROM quest_progress WHERE runtime_key_hex=?`, ownedItem.key).Scan(&baseline)
				if errors.Is(err, sql.ErrNoRows) && len(changes) != len(definition.Objectives) {
					continue
				}
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return fail(err)
				}
				eventID := fmt.Sprintf("quest-purchase/%x", sha256.Sum256(encodedRequest))
				if _, _, err := s.applyQuestProgressTx(ctx, tx, QuestProgressMutation{CharacterID: request.CharacterID, RuntimeKeyHex: ownedItem.key, EventID: eventID, Mode: "set", Objectives: changes}); err != nil {
					return fail(err)
				}
				if err := appendQuestClaimByKeyTx(ctx, tx, request.CharacterID, ownedItem.key, &decision.Result); err != nil {
					return fail(err)
				}
			}
		}
		encoded, _ := json.Marshal(decision)
		if _, err := tx.ExecContext(ctx, `INSERT INTO quest_purchase_requests(account_id,request_id,character_id,request_json,receipt_json) VALUES(?,?,?,?,?)`, request.AccountID, request.RequestID, request.CharacterID, string(encodedRequest), string(encoded)); err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		if decision.Rejection != "" {
			return fail(fmt.Errorf("%s", decision.Rejection))
		}
		return decision.Result, true, nil
	})
}
