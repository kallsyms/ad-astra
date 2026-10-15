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

type relicTurnInReceipt struct {
	RawKind              uint16                  `json:"raw_kind"`
	Result               QuestVendorActionResult `json:"result"`
	ClaimedAtUnixMilli   int64                   `json:"claimed_at_unix_milli"`
	AvailableAtUnixMilli int64                   `json:"available_at_unix_milli,omitempty"`
}

func relicTurnInReceiptTx(ctx context.Context, tx *transaction, cid string, kind uint16) (relicTurnInReceipt, bool, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, cid, fmt.Sprintf("relic-turn-in/%d", kind)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return relicTurnInReceipt{}, false, nil
	}
	if err != nil {
		return relicTurnInReceipt{}, false, err
	}
	var receipt relicTurnInReceipt
	if err = json.Unmarshal([]byte(raw), &receipt); err != nil {
		return receipt, false, err
	}
	if receipt.RawKind != kind || receipt.Result.CharacterID != cid || receipt.ClaimedAtUnixMilli <= 0 {
		return receipt, false, fmt.Errorf("invalid relic turn-in receipt")
	}
	return receipt, true, nil
}

func relicTurnInEligibilityTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter, policy investment.RelicTurnInPolicy) (string, bool, string, error) {
	flag, err := relicHistoryFlag(policy.CompletionFlag)
	if err != nil {
		return "", false, "", err
	}
	value, known, err := questNativeFlagValueTx(ctx, tx, account, character, flag)
	if err != nil {
		return "", false, "", err
	}
	if !known {
		return "", false, "relic turn-in history unavailable", nil
	}
	if value == 3 {
		return "", false, "relic already returned", nil
	}
	items, err := ownedQuestRelicsTx(ctx, tx, account, cid)
	if err != nil {
		return "", false, "", err
	}
	if len(items[policy.RawKind]) != 1 {
		return "", false, "one owned relic required", nil
	}
	return items[policy.RawKind][0], true, "", nil
}

func applyRelicTurnInTx(ctx context.Context, tx *transaction, request QuestVendorActionRequest, character questCharacter, policy investment.RelicTurnInPolicy, now time.Time) (questVendorDecision, bool, error) {
	prior, found, err := relicTurnInReceiptTx(ctx, tx, request.CharacterID, policy.RawKind)
	if err != nil {
		return questVendorDecision{}, false, err
	}
	if found {
		return questVendorDecision{Result: prior.Result}, false, nil
	}
	key, eligible, reason, err := relicTurnInEligibilityTx(ctx, tx, request.AccountID, request.CharacterID, character, policy)
	if err != nil {
		return questVendorDecision{}, false, err
	}
	if !eligible {
		return questVendorDecision{Rejection: reason}, false, nil
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=? AND character_id=? AND owner_account_id=?`, key, request.CharacterID, request.AccountID); err != nil {
		return questVendorDecision{}, false, err
	}
	flag, err := relicHistoryFlag(policy.CompletionFlag)
	if err != nil {
		return questVendorDecision{}, false, err
	}
	if err = applyQuestNativeFlagsTx(ctx, tx, request.AccountID, request.CharacterID, []investment.QuestNativeFlag{flag}); err != nil {
		return questVendorDecision{}, false, err
	}
	if policy.GunsmithReputation != 0 {
		// Installed progression2335631936, character slot27, runtime190.
		if err = addRewardProgressionTx(ctx, tx, request.CharacterID, 27, policy.GunsmithReputation); err != nil {
			return questVendorDecision{}, false, err
		}
	}
	result := QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "completed", RetiredKeys: []string{key}, NativeValuesUpdated: policy.GunsmithReputation != 0}
	receipt := relicTurnInReceipt{RawKind: policy.RawKind, Result: result, ClaimedAtUnixMilli: now.UnixMilli()}
	if policy.WaitForDailyReset {
		receipt.AvailableAtUnixMilli = investment.NextDailyReset(now).UnixMilli()
	}
	raw, err := json.Marshal(receipt)
	if err != nil {
		return questVendorDecision{}, false, err
	}
	source, _ := json.Marshal(request)
	if _, err = tx.ExecContext(ctx, `INSERT INTO quest_fact_receipts(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)`, request.CharacterID, fmt.Sprintf("relic-turn-in/%d", policy.RawKind), string(source), string(raw)); err != nil {
		return questVendorDecision{}, false, err
	}
	if _, err = reconcileRelicUnlocksTx(ctx, tx, request.AccountID, request.CharacterID, now); err != nil {
		return questVendorDecision{}, false, err
	}
	return questVendorDecision{Result: result}, true, nil
}

// Only persisted, earned history and a committed core hand-in can enable these
// Director/vendor flags. No character seed, login count or elapsed session time
// substitutes for them. Rechecking is safe after a reset or interrupted delivery.
func reconcileRelicUnlocksTx(ctx context.Context, tx *transaction, account, cid string, now time.Time) (bool, error) {
	character, err := questCharacterTx(ctx, tx, account, cid, false)
	if err != nil {
		return false, err
	}
	has := func(runtime uint16) (bool, error) {
		flag, e := relicHistoryFlag(runtime)
		if e != nil {
			return false, e
		}
		value, known, e := questNativeFlagValueTx(ctx, tx, account, character, flag)
		return known && value == 3, e
	}
	all := true
	for _, runtime := range []uint16{334, 335, 336, 337} {
		present, e := has(runtime)
		if e != nil {
			return false, e
		}
		all = all && present
	}
	var flags []investment.QuestNativeFlag
	appendMissing := func(runtime uint16, earned bool) error {
		present, e := has(runtime)
		if e != nil {
			return e
		}
		if earned && !present {
			flag, e := relicHistoryFlag(runtime)
			if e != nil {
				return e
			}
			flags = append(flags, flag)
		}
		return nil
	}
	if err = appendMissing(4803, all); err != nil {
		return false, err
	}
	ready, err := relicCoreReadyTx(ctx, tx, cid, now)
	if err != nil {
		return false, err
	}
	if err = appendMissing(5080, ready); err != nil {
		return false, err
	}
	if len(flags) == 0 {
		return false, nil
	}
	err = applyQuestNativeFlagsTx(ctx, tx, account, cid, flags)
	return err == nil, err
}

// Shared by native history reconciliation and read-only vendor eligibility.
func relicCoreReadyTx(ctx context.Context, tx *transaction, cid string, now time.Time) (bool, error) {
	receipt, found, err := relicTurnInReceiptTx(ctx, tx, cid, 37372)
	if err != nil || !found {
		return false, err
	}
	if receipt.AvailableAtUnixMilli <= receipt.ClaimedAtUnixMilli {
		return false, fmt.Errorf("core hand-in has invalid availability deadline")
	}
	return now.UnixMilli() >= receipt.AvailableAtUnixMilli, nil
}
