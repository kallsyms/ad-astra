package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Rebuild only imported characters. Reference slots are bucket ranges, not a
// flat list; include retained starter equipment and remove transferred items.
func rebuildImportedReferencesTx(ctx context.Context, tx *transaction, cid, now string) error {
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&raw); err != nil {
		return err
	}
	var profile struct {
		CreatedBy string `json:"created_by"`
	}
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return err
	}
	if profile.CreatedBy != "bungie-import" {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT runtime_key_hex,raw_bap_kind,bucket,container,stack_count FROM items WHERE character_id=? AND container!='vault' ORDER BY CASE WHEN container='equipped' THEN 0 ELSE 1 END,runtime_key_hex`, cid)
	if err != nil {
		return err
	}
	type row struct {
		key, bucket, container string
		kind, count            int
	}
	var items []row
	for rows.Next() {
		var i row
		if err = rows.Scan(&i.key, &i.kind, &i.bucket, &i.container, &i.count); err != nil {
			rows.Close()
			return err
		}
		items = append(items, i)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM selected_item_references WHERE character_id=?`, cid); err != nil {
		return err
	}
	used := map[uint32]int{}
	for _, i := range items {
		hash := investment.BucketHashes[i.bucket]
		if i.container == "postmaster" {
			hash = 215593132
		}
		layout, ok := investment.InventoryLayout(hash)
		if !ok || layout.Shared {
			continue
		}
		if used[hash] >= layout.Capacity {
			return fmt.Errorf("imported %s inventory exceeds capacity", i.bucket)
		}
		slot := layout.Start + used[hash]
		used[hash]++
		zero := 0
		ref := SelectedItemReferenceInput{CharacterID: cid, RuntimeKeyHex: i.key, RawBAPKind: i.kind, Slot: slot, SelectedCount: 320, Meta0: &i.count, Meta1: &slot, Meta2: &zero, Source: "bungie-import"}
		if err = upsertSelectedItemReferenceTx(ctx, tx, ref, now); err != nil {
			return err
		}
	}
	return nil
}

func vaultBucketCountTx(ctx context.Context, tx *transaction, owner string, hash uint32) (int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT bucket FROM items WHERE owner_account_id=? AND container='vault'`, owner)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var bucket string
		if err = rows.Scan(&bucket); err != nil {
			return 0, err
		}
		if investment.VaultBucketHash(bucket) == hash {
			count++
		}
	}
	return count, rows.Err()
}
