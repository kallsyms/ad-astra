package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

type runtimeKeySpace struct {
	resourceType int
	first        uint64
	step         uint64
	last         uint64
}

// Starting suffixes and the character stride are retained server allocation
// policy, not recovered retail identity subfields. The client transports and
// compares the full keys; imports and durable watermarks remain authoritative.
// Captures use different account suffixes, and projection also works with newly
// allocated identities. Uniqueness, type domains and references are required;
// this evidence does not justify deleting migration aliases or changing stride.
var (
	characterRuntimeKeys = runtimeKeySpace{2, 0x200000000ef38648, 0x100, 0x2fffffffffffffff}
	itemRuntimeKeys      = runtimeKeySpace{6, 0x60000019d457b198, 1, 0x6fffffffffffffff}
)

// Account-scoped explicit keys cannot jump near the end of the shared type-6
// namespace and exhaust server allocation for other accounts.
const maxScopedExplicitItemRuntimeKey uint64 = 0x6fefffffffffffff

// Runtime identity belongs to the database, not to the lifetime of its current
// rows. The watermark is committed with the mutation and survives deletion.
// Explicit imports/upserts may retain their supplied identities; they only move
// this allocation boundary forward. All values fit in a signed SQL BIGINT.
func observeRuntimeKeyTx(ctx context.Context, tx *transaction, space runtimeKeySpace, text string) error {
	key, err := strconv.ParseUint(text, 16, 64)
	if err != nil || key>>60 != uint64(space.resourceType) {
		return fmt.Errorf("invalid type %d runtime key %q", space.resourceType, text)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO runtime_key_high_water(resource_type,last_key) VALUES(?,?)
ON CONFLICT(resource_type) DO UPDATE SET last_key=CASE
WHEN runtime_key_high_water.last_key < excluded.last_key THEN excluded.last_key
ELSE runtime_key_high_water.last_key END`, space.resourceType, key)
	return err
}

func allocateRuntimeKeyTx(ctx context.Context, tx *transaction, space runtimeKeySpace, minimum uint64) (uint64, error) {
	minimum = max(minimum, space.first)
	if minimum > space.last {
		return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
	}
	var key uint64
	err := tx.QueryRowContext(ctx, `INSERT INTO runtime_key_high_water(resource_type,last_key) VALUES(?,?)
ON CONFLICT(resource_type) DO UPDATE SET last_key=CASE
WHEN runtime_key_high_water.last_key < ? THEN ? ELSE runtime_key_high_water.last_key+? END
WHERE runtime_key_high_water.last_key <= ? RETURNING last_key`,
		space.resourceType, minimum, minimum-space.step, minimum, space.step, space.last-space.step).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
	}
	return key, err
}

func nextCharacterRuntimeKeyTx(ctx context.Context, tx *transaction) (uint64, error) {
	return allocateRuntimeKeyTx(ctx, tx, characterRuntimeKeys, characterRuntimeKeys.first)
}

func nextItemRuntimeKeyTx(ctx context.Context, tx *transaction) (uint64, error) {
	return allocateRuntimeKeyTx(ctx, tx, itemRuntimeKeys, itemRuntimeKeys.first)
}

// Recover the boundary from legacy rows before startup repairs can delete any.
// Later imports/upserts observe their keys in their own write transaction.
// Already-deleted legacy identities without a retained row/receipt cannot be
// reconstructed by this migration.
func initializeRuntimeKeysTx(ctx context.Context, tx *transaction) error {
	if _, err := tx.ExecContext(ctx, vendorPurchasesSchema); err != nil {
		return err
	}
	for _, source := range []struct {
		space runtimeKeySpace
		query string
		keys  func(string) []string
	}{
		{characterRuntimeKeys, `SELECT runtime_key_hex FROM characters
UNION SELECT substr(character_id,11) FROM bungie_imports WHERE character_id LIKE 'character-%'`, nil},
		{itemRuntimeKeys, `SELECT runtime_key_hex FROM items
UNION SELECT runtime_key_hex FROM bounty_claims
UNION SELECT runtime_key_hex FROM quest_reward_claims
UNION SELECT consumed_key FROM vendor_purchases
UNION SELECT granted_key FROM vendor_purchases
UNION SELECT runtime_key_hex FROM bungie_item_receipts`, nil},
		{itemRuntimeKeys, `SELECT receipt_json FROM quest_reward_claims`, legacyQuestRewardKeys},
		{itemRuntimeKeys, `SELECT receipt_json FROM activity_awards`, legacyActivityRewardKeys},
		{itemRuntimeKeys, `SELECT progression_json FROM characters`, legacyMissionGrantKeys},
	} {
		rows, err := tx.QueryContext(ctx, source.query)
		if err != nil {
			return err
		}
		var highest uint64
		for rows.Next() {
			var text string
			if err := rows.Scan(&text); err != nil {
				rows.Close()
				return err
			}
			keys := []string{text}
			if source.keys != nil {
				keys = source.keys(text)
			}
			for _, text := range keys {
				key, err := strconv.ParseUint(text, 16, 64)
				if err == nil && key>>60 == uint64(source.space.resourceType) {
					highest = max(highest, key)
				}
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if highest != 0 {
			if err := observeRuntimeKeyTx(ctx, tx, source.space, fmt.Sprintf("%016x", highest)); err != nil {
				return err
			}
		}
	}
	return nil
}

// These durable receipts can outlive their awarded inventory. Read only known
// identity fields, never arbitrary hex-looking text. Sparse older records simply
// contribute the fields they have; malformed legacy JSON is left untouched.
func legacyQuestRewardKeys(raw string) []string {
	var claim QuestRewardClaim
	if json.Unmarshal([]byte(raw), &claim) != nil {
		return nil
	}
	return append(claim.GrantedItems, claim.RuntimeKeyHex, claim.SuccessorKey)
}

func legacyActivityRewardKeys(raw string) []string {
	var award ActivityAward
	if json.Unmarshal([]byte(raw), &award) != nil {
		return nil
	}
	keys := make([]string, 0, len(award.Items))
	for _, item := range award.Items {
		keys = append(keys, item.RuntimeKeyHex)
	}
	return keys
}

func legacyMissionGrantKeys(raw string) []string {
	var profile struct {
		MissionItemGrants map[string]bool `json:"mission_item_grants"`
	}
	if json.Unmarshal([]byte(raw), &profile) != nil {
		return nil
	}
	keys := make([]string, 0, len(profile.MissionItemGrants))
	for key, granted := range profile.MissionItemGrants {
		if granted {
			keys = append(keys, key)
		}
	}
	return keys
}
