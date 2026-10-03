package db

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Rebuild character membership from owned items. Preserve valid occupied slots
// so quest/bounty references remain stable; remove transferred/deleted entries.
func rebuildCharacterReferencesTx(ctx context.Context, tx *transaction, cid, now string) error {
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
	old := map[string]int{}
	type metadata struct {
		count, order, extra sql.NullInt64
		source              string
	}
	prior := map[string]metadata{}
	oldRows, err := tx.QueryContext(ctx, `SELECT runtime_key_hex,slot,meta0,meta1,meta2,source FROM selected_item_references WHERE character_id=?`, cid)
	if err != nil {
		return err
	}
	for oldRows.Next() {
		var key string
		var slot int
		var m metadata
		if err = oldRows.Scan(&key, &slot, &m.count, &m.order, &m.extra, &m.source); err != nil {
			oldRows.Close()
			return err
		}
		old[key] = slot
		prior[key] = m
	}
	err = oldRows.Err()
	oldRows.Close()
	if err != nil {
		return err
	}
	pending := map[string]bool{}
	pendingRows, err := tx.QueryContext(ctx, `SELECT runtime_key_hex FROM activity_pending_rewards WHERE character_id=?`, cid)
	if err != nil {
		return err
	}
	for pendingRows.Next() {
		var key string
		if err := pendingRows.Scan(&key); err != nil {
			pendingRows.Close()
			return err
		}
		pending[key] = true
	}
	err = pendingRows.Err()
	pendingRows.Close()
	if err != nil {
		return err
	}
	reserved := map[int]string{}
	for _, i := range items {
		if pending[i.key] {
			continue
		}
		hash := characterReferenceBucket(i.bucket, i.container)
		layout, ok := investment.InventoryLayout(hash)
		if !ok || layout.Shared {
			continue
		}
		if slot, ok := old[i.key]; ok && slot >= layout.Start && slot < layout.Start+layout.Capacity {
			reserved[slot] = i.key
		}
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM selected_item_references WHERE character_id=? AND runtime_key_hex NOT IN (SELECT runtime_key_hex FROM activity_pending_rewards)`, cid); err != nil {
		return err
	}
	used := map[uint32]int{}
	for _, i := range items {
		if pending[i.key] {
			continue
		}
		hash := characterReferenceBucket(i.bucket, i.container)
		layout, ok := investment.InventoryLayout(hash)
		if !ok || layout.Shared {
			continue
		}
		if used[hash] >= layout.Capacity {
			return fmt.Errorf("%s inventory exceeds capacity", i.bucket)
		}
		slot, found := old[i.key]
		if !found || reserved[slot] != i.key {
			slot = layout.Start
			for reserved[slot] != "" && slot < layout.Start+layout.Capacity {
				slot++
			}
		}
		if slot >= layout.Start+layout.Capacity {
			return fmt.Errorf("%s inventory exceeds capacity", i.bucket)
		}
		reserved[slot] = i.key
		used[hash]++
		zero := 0
		ref := SelectedItemReferenceInput{CharacterID: cid, RuntimeKeyHex: i.key, RawBAPKind: i.kind, Slot: slot, Meta0: &i.count, Meta2: &zero, Source: "stored-inventory"}
		if m, exists := prior[i.key]; exists {
			if m.order.Valid && (!m.count.Valid || i.count <= int(m.count.Int64)) {
				v := int(m.order.Int64)
				ref.ItemOrder = &v
			}
			if m.extra.Valid {
				v := int(m.extra.Int64)
				ref.Meta2 = &v
			}
			ref.Source = m.source
		}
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

func characterReferenceBucket(bucket, container string) uint32 {
	if container == "postmaster" {
		return investment.BucketLostItems
	}
	if bucket == "class_ability" {
		return investment.BucketHashes["subclass"]
	}
	return investment.BucketHash(bucket)
}
