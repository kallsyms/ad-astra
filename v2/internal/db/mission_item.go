package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// GrantMissionWeaponOnce persists the grant and equipment change together.
// Retried mission events cannot duplicate the item or re-equip it after the
// player has subsequently changed equipment. The caller validates the event.
func (s *Store) GrantMissionWeaponOnce(ctx context.Context, item GrantItemInput) (bool, error) {
	return retryValue(ctx, func(ctx context.Context) (bool, error) {
		return s.grantMissionWeaponOnceAttempt(ctx, item)
	})
}

func (s *Store) grantMissionWeaponOnceAttempt(ctx context.Context, item GrantItemInput) (bool, error) {
	if (s.accountID != "" && s.accountID != item.OwnerAccountID) || item.CharacterID == "" || item.RuntimeKeyHex == "" || item.Bucket != "primary" {
		return false, fmt.Errorf("invalid mission weapon")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	// Lock account then character before testing the durable receipt (PostgreSQL too).
	if _, err := lockQuestCharacterTx(ctx, tx, item.OwnerAccountID, item.CharacterID); err != nil {
		return false, fmt.Errorf("mission character ownership mismatch")
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, item.CharacterID).Scan(&raw); err != nil {
		return false, err
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return false, err
	}
	receipts := map[string]bool{}
	if len(profile["mission_item_grants"]) > 0 {
		if err := json.Unmarshal(profile["mission_item_grants"], &receipts); err != nil {
			return false, err
		}
	}
	if receipts[item.RuntimeKeyHex] {
		if err := discoverOwnedInventoryItemTx(ctx, tx, item.OwnerAccountID, item.CharacterID, item.RuntimeKeyHex); err != nil {
			return false, err
		}
		return false, tx.Commit()
	}
	record := func() error {
		// The grant may have completed bucket discovery inside this transaction.
		// Merge only the receipt into that current profile, not the old snapshot.
		if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, item.CharacterID).Scan(&raw); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(raw), &profile); err != nil {
			return err
		}
		if profile == nil {
			profile = make(map[string]json.RawMessage)
		}
		receipts[item.RuntimeKeyHex] = true
		profile["mission_item_grants"], _ = json.Marshal(receipts)
		data, err := json.Marshal(profile)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(data), item.CharacterID)
		return err
	}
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
		if err := discoverOwnedInventoryItemTx(ctx, tx, item.OwnerAccountID, item.CharacterID, item.RuntimeKeyHex); err != nil {
			return false, err
		}
		if err := record(); err != nil {
			return false, err
		}
		return false, tx.Commit()
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	item.Container = "equipped"
	if err := grantItemWithReferencePolicyTx(ctx, tx, item, now, false, grantDeliveryImmediate); err != nil {
		return false, err
	}
	if err := setCharacterEquipmentTx(ctx, tx, item.CharacterID, item.RuntimeKeyHex, item.Bucket, now); err != nil {
		return false, err
	}
	if err := rebuildCharacterReferencesTx(ctx, tx, item.CharacterID, now); err != nil {
		return false, err
	}
	if err := s.updateCharacterLightTx(ctx, tx, item.CharacterID, now); err != nil {
		return false, err
	}
	if err := record(); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
