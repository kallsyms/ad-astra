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

const vendorPurchasesSchema = `CREATE TABLE IF NOT EXISTS vendor_purchases (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 request_id TEXT NOT NULL,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 consumed_key TEXT NOT NULL UNIQUE,
 granted_key TEXT NOT NULL UNIQUE,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(account_id,request_id))`

type VendorPurchase struct {
	CharacterID  string `json:"character_id"`
	Vendor       int    `json:"vendor"`
	Sale         int    `json:"sale"`
	HasTimestamp bool   `json:"has_timestamp"`
	Timestamp    uint64 `json:"timestamp"`
	ConsumedKey  string `json:"consumed_key"`
	GrantedKey   string `json:"granted_key"`
	GrantedKind  uint16 `json:"granted_kind"`
}

// PurchaseEngram exchanges one owned, unlocked engram atomically. RequestID is
// the server session plus RPC context, not the client timestamp (several valid
// purchases can share a timestamp). A duplicate RPC returns its original receipt.
func (s *Store) PurchaseEngram(ctx context.Context, requestID string, request VendorPurchase) (VendorPurchase, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (VendorPurchase, bool, error) {
		return s.purchaseEngramAttempt(ctx, requestID, request)
	})
}

func (s *Store) purchaseEngramAttempt(ctx context.Context, requestID string, request VendorPurchase) (VendorPurchase, bool, error) {
	fail := func(err error) (VendorPurchase, bool, error) { return VendorPurchase{}, false, err }
	sale, supported := investment.CryptarchSaleByIndex(request.Vendor, request.Sale)
	if s.accountID == "" || requestID == "" || len(requestID) > 256 || !supported {
		return fail(errors.New("unsupported vendor purchase"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	character, err := lockQuestCharacterTx(ctx, tx, s.accountID, request.CharacterID)
	if err != nil {
		return fail(errors.New("purchase character not owned"))
	}
	owner, class, level := s.accountID, character.Class, character.Level
	var reserved int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM quest_purchase_requests WHERE account_id=? AND request_id=?`, owner, requestID).Scan(&reserved)
	if err == nil {
		return fail(errors.New("purchase request identity already belongs to another sale"))
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	var encoded string
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM vendor_purchases WHERE account_id=? AND request_id=?`, owner, requestID).Scan(&encoded)
	if err == nil {
		var stored VendorPurchase
		if err = json.Unmarshal([]byte(encoded), &stored); err != nil {
			return fail(err)
		}
		if stored.CharacterID != request.CharacterID || stored.Vendor != request.Vendor || stored.Sale != request.Sale || stored.HasTimestamp != request.HasTimestamp || stored.Timestamp != request.Timestamp {
			return fail(errors.New("purchase request identity reused"))
		}
		return stored, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	cost, _ := investment.APIItemByRawKind(sale.CostKind)
	// Engrams are individual runtime items. Refuse malformed stacks rather than
	// deleting several items or tombstoning an identity that still owns a balance.
	var consumed string
	err = tx.QueryRowContext(ctx, `SELECT runtime_key_hex FROM items WHERE owner_account_id=? AND character_id=? AND raw_bap_kind=? AND public_hash=? AND container IN ('inventory','backpack') AND locked=0 AND stack_count=1 ORDER BY runtime_key_hex LIMIT 1`, owner, request.CharacterID, sale.CostKind, cost.Hash).Scan(&consumed)
	if err != nil {
		return fail(fmt.Errorf("owned unlocked engram required: %w", err))
	}
	reward, err := investment.CryptarchReward(sale, class, consumed)
	if err != nil {
		return fail(err)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=?`, consumed); err != nil {
		return fail(err)
	}
	key, err := nextItemRuntimeKeyTx(ctx, tx)
	if err != nil {
		return fail(err)
	}
	granted := fmt.Sprintf("%016x", key)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	// The normal grant path initializes talent state, allocates reference order,
	// and checks bucket capacity. Any failure restores the consumed item as well.
	if err = insertItemTx(ctx, tx, GrantItemInput{OwnerAccountID: owner, CharacterID: request.CharacterID, RuntimeKeyHex: granted, RawBAPKind: int(reward.RawKind), PublicHash: int64(reward.Hash), Name: reward.Name, Bucket: investment.BucketName(reward.BucketHash), Container: "backpack", StackCount: 1, PowerLevel: level}, now); err != nil {
		return fail(err)
	}
	receipt := request
	receipt.ConsumedKey, receipt.GrantedKey, receipt.GrantedKind = consumed, granted, reward.RawKind
	data, err := json.Marshal(receipt)
	if err != nil {
		return fail(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO vendor_purchases(account_id,request_id,character_id,consumed_key,granted_key,receipt_json) VALUES(?,?,?,?,?,?)`, owner, requestID, request.CharacterID, consumed, granted, string(data)); err != nil {
		return fail(err)
	}
	if err = tx.Commit(); err != nil {
		return fail(err)
	}
	return receipt, true, nil
}
