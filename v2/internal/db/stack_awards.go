package db

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// StackAward describes a quantity to add, independently of inventory identity.
// The transaction merges compatible carried stacks before allocating new keys.
type StackAward struct {
	ItemHash   uint32 `json:"item_hash"`
	Quantity   int    `json:"quantity"`
	PowerLevel int    `json:"power_level,omitempty"`
}

// Caller holds the character mutation lock and commits its receipt in this
// transaction. Reference rebuilding enforces bucket capacity and updates stack
// metadata; any overflow failure rolls back the entire grant.
func grantStacksTx(ctx context.Context, tx *transaction, accountID, characterID string, awards []StackAward, now string) error {
	for _, award := range awards {
		definition, ok := investment.APIItemByHash(award.ItemHash)
		if !ok || definition.RawKind == 0 || definition.MaxStack < 1 || award.Quantity < 1 || award.Quantity > 10000 || award.PowerLevel < 0 {
			return fmt.Errorf("invalid stack award")
		}
		remaining := award.Quantity
		if definition.MaxStack > 1 {
			rows, err := tx.QueryContext(ctx, `
SELECT runtime_key_hex,stack_count FROM items
WHERE owner_account_id=? AND character_id=? AND public_hash=? AND raw_bap_kind=?
 AND container IN ('backpack','inventory')
 AND runtime_key_hex NOT IN (SELECT runtime_key_hex FROM activity_pending_rewards)
 AND power_level=? AND stack_count>0 AND stack_count<?
ORDER BY runtime_key_hex`, accountID, characterID, award.ItemHash, definition.RawKind, award.PowerLevel, definition.MaxStack)
			if err != nil {
				return err
			}
			type stack struct {
				key   string
				count int
			}
			var stacks []stack
			for rows.Next() {
				var item stack
				if err = rows.Scan(&item.key, &item.count); err != nil {
					rows.Close()
					return err
				}
				stacks = append(stacks, item)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return err
			}
			for _, item := range stacks {
				quantity := min(remaining, definition.MaxStack-item.count)
				if quantity == 0 {
					break
				}
				if _, err = tx.ExecContext(ctx, `UPDATE items SET stack_count=stack_count+?,updated_at=? WHERE runtime_key_hex=?`, quantity, now, item.key); err != nil {
					return err
				}
				remaining -= quantity
			}
		}
		for remaining > 0 {
			key, err := nextItemRuntimeKeyTx(ctx, tx)
			if err != nil {
				return err
			}
			quantity := min(remaining, definition.MaxStack)
			item := GrantItemInput{OwnerAccountID: accountID, CharacterID: characterID, RuntimeKeyHex: fmt.Sprintf("%016x", key), PublicHash: int64(definition.Hash), RawBAPKind: int(definition.RawKind), Name: definition.Name, Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: quantity, PowerLevel: award.PowerLevel}
			if err := grantItemWithPoliciesTx(ctx, tx, item, now, false, false, grantDeliveryImmediate); err != nil {
				return err
			}
			remaining -= quantity
		}
	}
	return rebuildCharacterReferencesTx(ctx, tx, characterID, now)
}
