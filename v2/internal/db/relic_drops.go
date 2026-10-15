package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// A one-percent personal PvE-kill roll is reconstruction policy, not a claim
// about Bungie's unrecovered loot server. The normalized native source makes
// service aliases and delivery retries use the same draw. No new dev flag or
// trial-specific multiplier changes this production policy.
const dvalinDropDenominator = 100

func applyDvalinDropTx(ctx context.Context, tx *transaction, request QuestCombatFactRequest, character questCharacter, result *QuestVendorActionResult) error {
	if !investment.DvalinDropDestination(request.Destination) || request.SourceCharacter == 0 || request.LifetimeID == "" {
		return nil
	}
	source := fmt.Sprintf("dvalin-v1/%s/%s/%016x/%08x", request.InstanceID, request.LifetimeID, request.SourceCharacter, uint32(request.SourceSerial))
	digest := sha256.Sum256([]byte(source))
	if binary.BigEndian.Uint64(digest[:8])%dvalinDropDenominator != 0 {
		return nil
	}
	identity := fmt.Sprintf("relic-drop/%x", digest)
	var previous string
	err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, identity).Scan(&previous)
	if err == nil {
		return nil
	} // Another authenticated service already decided this occurrence.
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	granted, err := eligibleDvalinDropTx(ctx, tx, request.AccountID, request.CharacterID, character)
	if err != nil {
		return err
	}
	var key string
	if granted != 0 {
		key, err = grantQuestRelicTx(ctx, tx, request.AccountID, request.CharacterID, granted)
		if err != nil {
			return err
		}
		result.GrantedKeys = append(result.GrantedKeys, key)
	}
	receipt, _ := json.Marshal(struct {
		RawKind    uint16 `json:"raw_kind"`
		RuntimeKey string `json:"runtime_key,omitempty"`
	}{granted, key})
	_, err = tx.ExecContext(ctx, `INSERT INTO quest_fact_receipts(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)`, request.CharacterID, identity, `{}`, string(receipt))
	return err
}

func eligibleDvalinDropTx(ctx context.Context, tx *transaction, account, cid string, character questCharacter) (uint16, error) {
	items, err := ownedQuestRelicsTx(ctx, tx, account, cid)
	if err != nil {
		return 0, err
	}
	for _, kind := range []uint16{37353, 37355, 37357, 37359, 37361, 37362, 37363, 37364, 37365, 37366, 37372, 37374} {
		if len(items[kind]) != 0 {
			return 0, nil
		}
	}
	for _, runtime := range []uint16{4803, 5080, 5978} {
		flag, err := relicHistoryFlag(runtime)
		if err != nil {
			return 0, err
		}
		value, known, err := questNativeFlagValueTx(ctx, tx, account, character, flag)
		if err != nil {
			return 0, err
		}
		if !known || value == 3 {
			return 0, nil
		}
	}
	// Retail relic order is FR002, FR001, FR004, FR003. Returned history,
	// rather than acquisition history, permits a discarded relic to drop again.
	for _, policy := range investment.RelicTurnInPolicies() {
		if policy.WaitForDailyReset {
			continue
		}
		flag, err := relicHistoryFlag(policy.CompletionFlag)
		if err != nil {
			return 0, err
		}
		value, known, err := questNativeFlagValueTx(ctx, tx, account, character, flag)
		if err != nil {
			return 0, err
		}
		if !known {
			return 0, nil
		}
		if value != 3 {
			return policy.RawKind, nil
		}
	}
	return 0, nil
}
