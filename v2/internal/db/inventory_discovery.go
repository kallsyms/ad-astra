package db

import (
	"context"
	"database/sql"
	"errors"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// discoverOwnedInventoryItemTx records the installed bucket discovery only
// after delivery to this character. Vault, Postmaster and pending Results
// identities do not establish a carried item on an arbitrary character.
func discoverOwnedInventoryItemTx(ctx context.Context, tx *transaction, account, character, runtimeKey string) error {
	if character == "" {
		return nil
	}
	var owner, cid, bucket, container string
	var kind, count int
	var hash int64
	var pending bool
	err := tx.QueryRowContext(ctx, `SELECT i.owner_account_id,coalesce(i.character_id,''),i.raw_bap_kind,i.public_hash,i.bucket,i.container,i.stack_count,
EXISTS(SELECT 1 FROM activity_pending_rewards p WHERE p.runtime_key_hex=i.runtime_key_hex)
FROM items i WHERE i.runtime_key_hex=?`, runtimeKey).Scan(&owner, &cid, &kind, &hash, &bucket, &container, &count, &pending)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // A replay must never resurrect a previously consumed item.
	}
	if err != nil {
		return err
	}
	if owner != account || cid != character || pending || count <= 0 {
		return nil
	}
	switch container {
	case "backpack", "inventory", "equipped":
	default:
		return nil
	}
	if kind < 0 || kind > 0xffff {
		return nil
	}
	_, definition, known := investment.ResolveAPIItem(uint32(hash), uint16(kind))
	if !known || definition.RawKind != uint16(kind) || definition.BucketHash != investment.BucketHash(bucket) {
		return nil
	}
	flag, known := investment.InventoryDiscoveryFlag(definition.BucketHash)
	if !known {
		return nil
	}
	var profile string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=? AND account_id=?`, character, account).Scan(&profile); err != nil {
		return err
	}
	history, err := investment.StoredCharacterHistory(profile)
	if err != nil {
		return err
	}
	if history[flag.SourceSlot] == investment.HistoryTrue {
		return nil
	}
	return completeNativeHistoryTx(ctx, tx, character, []int{flag.SourceSlot})
}
