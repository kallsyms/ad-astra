package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const questAcquisitionsSchema = `CREATE TABLE IF NOT EXISTS quest_acquisitions (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 quest_hash BIGINT NOT NULL,
 policy_id TEXT NOT NULL,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(character_id,quest_hash))`

const questVendorRequestsSchema = `CREATE TABLE IF NOT EXISTS quest_vendor_requests (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 request_id TEXT NOT NULL,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 request_json TEXT NOT NULL,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(account_id,request_id))`

type QuestAcquisitionReceipt struct {
	CharacterID         string `json:"character_id"`
	PolicyID            string `json:"policy_id"`
	QuestHash           uint32 `json:"quest_hash"`
	StepHash            uint32 `json:"step_hash"`
	RawKind             uint16 `json:"raw_kind"`
	RuntimeKeyHex       string `json:"runtime_key_hex"`
	DefinitionVersion   string `json:"definition_version"`
	AcquiredAt          string `json:"acquired_at"`
	NativeValuesUpdated bool   `json:"native_values_updated,omitempty"`
}

func (s *Store) ListQuestAcquisitions(ctx context.Context, cid string) ([]QuestAcquisitionReceipt, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT q.receipt_json FROM quest_acquisitions q JOIN characters c ON c.id=q.character_id WHERE q.character_id=? AND (?='' OR c.account_id=?) ORDER BY q.quest_hash`, cid, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var receipts []QuestAcquisitionReceipt
	for rows.Next() {
		var raw string
		var receipt QuestAcquisitionReceipt
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
			return nil, err
		}
		receipts = append(receipts, receipt)
	}
	return receipts, rows.Err()
}

func questAcquisitionEligibilityTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, policy investment.QuestAcquisitionPolicy, requestID string) (bool, string, error) {
	step, parent, known := investment.QuestChainStepByKind(policy.StartKind)
	if !known || parent != policy.QuestHash || policy.DefinitionVersion == "" || policy.ID == "" || step.PublicHash == 0 {
		return false, "", fmt.Errorf("quest acquisition has no matching declared chain")
	}
	completed, err := questCompletedTx(ctx, tx, cid, parent)
	if err != nil {
		return false, "", err
	}
	if completed {
		return false, "quest already completed", nil
	}
	active, err := activeQuestParentTx(ctx, tx, account, cid, parent)
	if err != nil {
		return false, "", err
	}
	if active {
		return false, "quest already owned", nil
	}
	var previous QuestAcquisitionReceipt
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_acquisitions WHERE character_id=? AND quest_hash=?`, cid, parent).Scan(&raw)
	if err == nil {
		if err := json.Unmarshal([]byte(raw), &previous); err != nil {
			return false, "", err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return false, "", err
	}
	switch policy.Reacquire {
	case investment.QuestReacquireNever:
		if err == nil {
			return false, "quest already acquired", nil
		}
	case investment.QuestReacquireAbandoned:
		if requestID == "" {
			return false, "reacquisition requires a native request identity", nil
		}
		if err != nil || previous.PolicyID == policy.ID {
			return false, "separate initial acquisition required", nil
		}
	default:
		return false, "", fmt.Errorf("unsupported quest reacquisition policy")
	}
	predicate, err := questEligibilityTx(ctx, tx, account, cid, character, policy.Eligibility, 0)
	if err != nil {
		return false, "", err
	}
	if !predicate.known {
		return false, "trusted quest prerequisite baseline unavailable", nil
	}
	if !predicate.matches {
		return false, "quest prerequisites not met", nil
	}
	return true, "", nil
}

// A trusted caller has already resolved this exact source-owned policy. This
// does not accept a client supplied quest kind or manufacture objective credit.
func acquireQuestTx(ctx context.Context, tx *transaction, account, cid string, policy investment.QuestAcquisitionPolicy, requestID string) (QuestAcquisitionReceipt, bool, error) {
	character, err := lockQuestCharacterTx(ctx, tx, account, cid)
	if err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_acquisitions WHERE character_id=? AND quest_hash=?`, cid, policy.QuestHash).Scan(&raw)
	if err == nil && policy.Reacquire == investment.QuestReacquireNever {
		var previous QuestAcquisitionReceipt
		if err := json.Unmarshal([]byte(raw), &previous); err != nil {
			return QuestAcquisitionReceipt{}, false, err
		}
		if previous.PolicyID != policy.ID || previous.DefinitionVersion != policy.DefinitionVersion {
			return QuestAcquisitionReceipt{}, false, fmt.Errorf("stored quest acquisition policy changed; explicit migration required")
		}
		return previous, false, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return QuestAcquisitionReceipt{}, false, err
	}
	eligible, reason, err := questAcquisitionEligibilityTx(ctx, tx, account, cid, character, policy, requestID)
	if err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	if !eligible {
		return QuestAcquisitionReceipt{}, false, fmt.Errorf("%s", reason)
	}
	step, parent, _ := investment.QuestChainStepByKind(policy.StartKind)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	key, err := insertQuestStepTx(ctx, tx, account, cid, step, parent, now)
	if err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	// An acquired step keeps the acquisition's definition version even when its
	// independent completion policy is not yet executable.
	version := policy.DefinitionVersion
	if transition, known := investment.QuestStepTransitionByKind(step.RawKind); known {
		version = transition.DefinitionVersion
	}
	if _, err := tx.ExecContext(ctx, `UPDATE quest_progress SET policy_version=? WHERE runtime_key_hex=?`, version, key); err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	if err := completeQuestFlagsTx(ctx, tx, cid, policy.CompletionFlags); err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	if err := applyQuestNativeFlagsTx(ctx, tx, account, cid, policy.NativeFlags); err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	nativeValuesUpdated, err := applyQuestNativeValuesTx(ctx, tx, cid, policy.NativeValues)
	if err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	_, stageKnown := investment.QuestStageByKind(step.RawKind)
	baselineKnown, err := questNativeValuesKnownTx(ctx, tx, cid)
	if err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	nativeValuesUpdated = nativeValuesUpdated || stageKnown && baselineKnown
	orbisValuesUpdated, err := applyROICampaignQuestStageTx(ctx, tx, cid, parent, step.PublicHash, false)
	if err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	nativeValuesUpdated = nativeValuesUpdated || orbisValuesUpdated
	receipt := QuestAcquisitionReceipt{CharacterID: cid, PolicyID: policy.ID, QuestHash: parent, StepHash: step.PublicHash, RawKind: step.RawKind, RuntimeKeyHex: key, DefinitionVersion: policy.DefinitionVersion, AcquiredAt: now, NativeValuesUpdated: nativeValuesUpdated}
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO quest_acquisitions(character_id,quest_hash,policy_id,receipt_json) VALUES(?,?,?,?) ON CONFLICT(character_id,quest_hash) DO NOTHING`, cid, parent, policy.ID, string(encoded)); err != nil {
		return QuestAcquisitionReceipt{}, false, err
	}
	return receipt, true, nil
}

// Only catalog-declared condition acquisitions run here. Vendor and activity
// offers retain their explicit native action boundaries.
func reconcileQuestAcquisitionsTx(ctx context.Context, tx *transaction, account, cid string) (QuestVendorActionResult, bool, error) {
	result := QuestVendorActionResult{CharacterID: cid, Outcome: "acquired"}
	applied := false
	for _, policy := range investment.QuestAcquisitions() {
		if !policy.ConditionTriggered {
			continue
		}
		if policy.Reacquire != investment.QuestReacquireNever {
			return QuestVendorActionResult{}, false, fmt.Errorf("condition acquisition cannot repeat an abandoned quest")
		}
		character, err := lockQuestCharacterTx(ctx, tx, account, cid)
		if err != nil {
			return QuestVendorActionResult{}, false, err
		}
		eligible, _, err := questAcquisitionEligibilityTx(ctx, tx, account, cid, character, policy, "")
		if err != nil {
			return QuestVendorActionResult{}, false, err
		}
		if !eligible {
			continue
		}
		receipt, changed, err := acquireQuestTx(ctx, tx, account, cid, policy, "")
		if err != nil {
			return QuestVendorActionResult{}, false, err
		}
		if changed {
			applied = true
			result.Acquisitions = append(result.Acquisitions, receipt)
			result.GrantedKeys = append(result.GrantedKeys, receipt.RuntimeKeyHex)
			result.NativeValuesUpdated = result.NativeValuesUpdated || receipt.NativeValuesUpdated
		}
	}
	return result, applied, nil
}
