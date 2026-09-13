package db

import (
	"context"
	"fmt"
	"time"
)

// GrantMissionWeaponOnce persists the grant and equipment change together.
// Retried mission events cannot duplicate the item or re-equip it after the
// player has subsequently changed equipment. The caller validates the event.
func (s *Store) GrantMissionWeaponOnce(ctx context.Context, item GrantItemInput) (bool, error) {
	if item.CharacterID == "" || item.RuntimeKeyHex == "" || item.Bucket != "primary" {
		return false, fmt.Errorf("invalid mission weapon")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE runtime_key_hex = ?`, item.RuntimeKeyHex).Scan(&count); err != nil {
		return false, err
	}
	if count != 0 {
		var owner, character string
		if err := tx.QueryRowContext(ctx, `SELECT owner_account_id, character_id FROM items WHERE runtime_key_hex=?`, item.RuntimeKeyHex).Scan(&owner, &character); err != nil {
			return false, err
		}
		if owner != item.OwnerAccountID || character != item.CharacterID {
			return false, fmt.Errorf("mission item belongs to another character")
		}
		return false, nil
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	item.Container = "equipped"
	if err := grantItemTx(ctx, tx, item, now); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE items SET container='backpack', updated_at=? WHERE character_id=? AND bucket=? AND container='equipped' AND runtime_key_hex<>?`, now, item.CharacterID, item.Bucket, item.RuntimeKeyHex); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO character_equipment(character_id,bucket,item_id,created_at,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(character_id,bucket) DO UPDATE SET item_id=excluded.item_id,updated_at=excluded.updated_at`, item.CharacterID, item.Bucket, item.RuntimeKeyHex, now, now); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
