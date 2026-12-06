package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// API mutations recheck ownership inside the same transaction as the write.
// Research helpers intentionally accept more inputs than these live operations.
type APIMutation struct {
	Action, CharacterID, ItemKey string
	ItemHash                     uint32
	ExpectedRawBAPKind           uint16
	Amount                       int
	ToVault, State               bool
	ItemKeys                     []string
}

func (s *Store) APIMutate(ctx context.Context, in APIMutation) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		return s.aPIMutateAttempt(ctx, in)
	})
}

func (s *Store) aPIMutateAttempt(ctx context.Context, in APIMutation) error {
	if s.accountID == "" {
		return errors.New("authenticated account required")
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	character, e := lockQuestCharacterTx(ctx, tx, s.accountID, in.CharacterID)
	if e != nil {
		return errors.New("character not owned")
	}
	owner, class, level := s.accountID, character.Class, character.Level
	keys := in.ItemKeys
	if len(keys) == 0 {
		keys = []string{in.ItemKey}
	}
	if len(keys) > 20 {
		return errors.New("too many items")
	}
	seen := map[string]bool{}
	buckets := map[string]bool{}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, key := range keys {
		if seen[key] {
			return errors.New("duplicate item")
		}
		seen[key] = true
		var item Item
		var locked int
		if e = tx.QueryRowContext(ctx, `SELECT id,owner_account_id,COALESCE(character_id,''),public_hash,raw_bap_kind,bucket,container,stack_count,locked FROM items WHERE runtime_key_hex=?`, key).Scan(&item.ID, &item.OwnerAccountID, &item.CharacterID, &item.PublicHash, &item.RawBAPKind, &item.Bucket, &item.Container, &item.StackCount, &locked); e != nil || item.OwnerAccountID != owner {
			return errors.New("item not owned")
		}
		if in.ExpectedRawBAPKind != 0 && item.RawBAPKind != int(in.ExpectedRawBAPKind) {
			return errors.New("item kind mismatch")
		}
		effectiveHash, def, known := investment.ResolveAPIItem(uint32(item.PublicHash), uint16(item.RawBAPKind))
		if in.ItemHash != 0 && in.ItemHash != effectiveHash {
			return errors.New("item hash mismatch")
		}
		switch in.Action {
		case "PullFromPostmaster":
			if !known || item.CharacterID != in.CharacterID || in.ToVault || in.Amount != item.StackCount || in.Amount < 1 {
				return errors.New("whole owned Postmaster item required")
			}
			if item.Container == "backpack" {
				// An already retrieved instance is an idempotent retry. Its
				// unchanged key, owner and quantity were checked above.
				continue
			}
			if item.Container != "postmaster" {
				return errors.New("item is not in this character's Postmaster")
			}
			if _, e = tx.ExecContext(ctx, `UPDATE items SET container='backpack',updated_at=? WHERE id=?`, now, item.ID); e != nil {
				return e
			}
		case "EquipItem", "EquipItems":
			eligibility, err := itemEquipEligibility(ctx, tx, item, Character{ID: in.CharacterID, AccountID: owner, Class: class, Level: level})
			if err != nil {
				return err
			}
			if err = eligibility.Err(); err != nil {
				return err
			}
			// The alternate starter's internal inventory alias is the same
			// native subclass equipment slot, not a second active ability build.
			if item.Bucket == "class_ability" && known && def.BucketHash == investment.BucketHash("subclass") {
				item.Bucket = "subclass"
			}

			if buckets[item.Bucket] {
				return errors.New("multiple items for one equipment slot")
			}
			buckets[item.Bucket] = true
			if item.Bucket == "subclass" {
				if _, e = tx.ExecContext(ctx, `UPDATE items SET container='backpack',updated_at=? WHERE character_id=? AND bucket IN ('subclass','class_ability') AND container='equipped'`, now, in.CharacterID); e != nil {
					return e
				}
				if _, e = tx.ExecContext(ctx, `DELETE FROM character_equipment WHERE character_id=? AND bucket='class_ability'`, in.CharacterID); e != nil {
					return e
				}
			} else if _, e = tx.ExecContext(ctx, `UPDATE items SET container='backpack',updated_at=? WHERE character_id=? AND bucket=? AND container='equipped'`, now, in.CharacterID, item.Bucket); e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, `UPDATE items SET bucket=?,container='equipped',updated_at=? WHERE id=?`, item.Bucket, now, item.ID); e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, `INSERT INTO character_equipment(character_id,bucket,item_id,created_at,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(character_id,bucket) DO UPDATE SET item_id=excluded.item_id,updated_at=excluded.updated_at`, in.CharacterID, item.Bucket, item.ID, now, now); e != nil {
				return e
			}
		case "TransferItem":
			if !known || def.NonTransferable || item.Bucket == "quest" || item.Bucket == "bounty" || item.Container == "equipped" {
				return errors.New("item cannot be transferred")
			}
			if in.Amount < 1 || in.Amount > item.StackCount {
				return errors.New("invalid stack size")
			}
			dest := "backpack"
			if in.ToVault {
				if item.CharacterID != in.CharacterID || (item.Container != "backpack" && item.Container != "inventory") {
					return errors.New("item is not in source character inventory")
				}
				dest = "vault"
			} else if item.Container != "vault" {
				return errors.New("item is not in the vault")
			}
			var count int
			if dest == "vault" {
				hash := investment.VaultBucketHash(item.Bucket)
				layout, ok := investment.InventoryLayout(hash)
				if !ok {
					return errors.New("unknown vault bucket")
				}
				count, e = vaultBucketCountTx(ctx, tx, owner, hash)
				if e != nil {
					return e
				}
				if count >= layout.Capacity {
					return errors.New("vault full")
				}
			} else {
				layout, ok := investment.InventoryLayout(investment.BucketHash(item.Bucket))
				if !ok {
					return errors.New("unknown inventory bucket")
				}
				e = tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND bucket=? AND container IN ('backpack','inventory','equipped')`, in.CharacterID, item.Bucket).Scan(&count)
				if e != nil {
					return e
				}
				if count >= layout.Capacity {
					return errors.New("inventory bucket full")
				}
			}
			if e != nil {
				return e
			}
			destinationCharacter := in.CharacterID
			if in.ToVault {
				destinationCharacter = ""
			}
			if in.Amount == item.StackCount {
				_, e = tx.ExecContext(ctx, `UPDATE items SET character_id=NULLIF(?,''),container=?,updated_at=? WHERE id=?`, destinationCharacter, dest, now, item.ID)
			} else {
				var rawKind, power int
				var name string
				if e = tx.QueryRowContext(ctx, `SELECT raw_bap_kind,power_level,name FROM items WHERE id=?`, item.ID).Scan(&rawKind, &power, &name); e != nil {
					return e
				}
				k, err := nextItemRuntimeKeyTx(ctx, tx)
				if err != nil {
					return err
				}
				e = grantItemTx(ctx, tx, GrantItemInput{OwnerAccountID: owner, CharacterID: destinationCharacter, RuntimeKeyHex: fmt.Sprintf("%016x", k), PublicHash: item.PublicHash, RawBAPKind: rawKind, Name: name, Bucket: item.Bucket, Container: dest, StackCount: in.Amount, PowerLevel: power, Locked: locked != 0}, now)
				if e == nil {
					_, e = tx.ExecContext(ctx, `UPDATE items SET stack_count=stack_count-?,updated_at=? WHERE id=?`, in.Amount, now, item.ID)
				}
			}
			if e != nil {
				return e
			}
		case "SetLockState":
			if item.CharacterID != in.CharacterID && item.Container != "vault" {
				return errors.New("item is not on character")
			}
			_, e = tx.ExecContext(ctx, `UPDATE items SET locked=?,updated_at=? WHERE id=?`, in.State, now, item.ID)
			if e != nil {
				return e
			}
		case "SetQuestTrackedState":
			if item.CharacterID != in.CharacterID || item.Bucket != "quest" {
				return errors.New("quest is not on character")
			}
			_, e = tx.ExecContext(ctx, `INSERT INTO api_item_state(item_id,tracked) VALUES(?,?) ON CONFLICT(item_id) DO UPDATE SET tracked=excluded.tracked`, item.ID, in.State)
			if e != nil {
				return e
			}
		default:
			return errors.New("unsupported mutation")
		}
	}

	if in.Action == "EquipItem" || in.Action == "EquipItems" {
		equipped, err := equippedItems(ctx, tx, in.CharacterID)
		if err != nil {
			return err
		}
		if err = exoticEquipEligibility(equipped).Err(); err != nil {
			return err
		}
		if e = s.updateCharacterLightTx(ctx, tx, in.CharacterID, now); e != nil {
			return e
		}
	}
	if in.Action == "TransferItem" || in.Action == "PullFromPostmaster" {
		if e := rebuildCharacterReferencesTx(ctx, tx, in.CharacterID, now); e != nil {
			return e
		}
		for _, runtimeKey := range keys {
			if err := discoverOwnedInventoryItemTx(ctx, tx, owner, in.CharacterID, runtimeKey); err != nil {
				return err
			}
		}
	}

	if in.Action == "EquipItem" || in.Action == "EquipItems" {
		if _, _, err := s.reconcileQuestConditionsTx(ctx, tx, owner, in.CharacterID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *Store) updateCharacterLightTx(ctx context.Context, tx *transaction, characterID, now string) error {
	rows, err := tx.QueryContext(ctx, `SELECT bucket,power_level FROM items WHERE character_id=? AND container='equipped'`, characterID)
	if err != nil {
		return err
	}
	powers := map[string]int{}
	for rows.Next() {
		var bucket string
		var power int
		if err = rows.Scan(&bucket, &power); err != nil {
			rows.Close()
			return err
		}
		powers[bucket] = power
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	light := investment.EquippedLight(powers)
	_, err = tx.ExecContext(ctx, `UPDATE characters SET light=?,power=?,updated_at=? WHERE id=?`, light, light, now, characterID)
	return err
}

func (s *Store) APIItemTracked(ctx context.Context, id string) (bool, error) {
	var v int
	// Explicit API/native preferences win. An older imported quest may only
	// have the native reference bit, which is also the projection's fallback.
	e := s.db.QueryRowContext(ctx, `SELECT COALESCE(a.tracked,
CASE WHEN i.bucket='quest' AND (r.meta2 & 2)<>0 THEN 1 ELSE 0 END)
FROM items i LEFT JOIN api_item_state a ON a.item_id=i.id
LEFT JOIN selected_item_references r ON r.character_id=i.character_id AND r.runtime_key_hex=i.runtime_key_hex
WHERE i.id=? AND (?='' OR i.owner_account_id=?)`, id, s.accountID, s.accountID).Scan(&v)
	if errors.Is(e, sql.ErrNoRows) {
		return false, nil
	}
	return v != 0, e
}

// ItemTrackedStates returns explicit quest-tracking preferences for a character.
// Missing rows stay absent so older imported native reference flags are not
// mistaken for an explicit request to clear tracking.
func (s *Store) ItemTrackedStates(ctx context.Context, characterID string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT i.runtime_key_hex,a.tracked
FROM api_item_state a JOIN items i ON i.id=a.item_id
WHERE i.character_id=? AND i.bucket='quest' AND (?='' OR i.owner_account_id=?)`, characterID, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	states := map[string]bool{}
	for rows.Next() {
		var key string
		var tracked bool
		if err := rows.Scan(&key, &tracked); err != nil {
			return nil, err
		}
		states[key] = tracked
	}
	return states, rows.Err()
}

func (s *Store) APIItemSource(ctx context.Context, id string) (string, error) {
	var source string
	e := s.db.QueryRowContext(ctx, `SELECT m.source_json FROM api_imported_items m JOIN items i ON i.id=m.item_id WHERE m.item_id=? AND i.owner_account_id=?`, id, s.accountID).Scan(&source)
	if errors.Is(e, sql.ErrNoRows) {
		return "", nil
	}
	return source, e
}

// APIEquippedItemSources batches provider metadata by the exact equipped item
// instance. Replacing an item with another copy of its definition changes its ID.
func (s *Store) APIEquippedItemSources(ctx context.Context, characterID string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT i.id, m.source_json FROM items i JOIN api_imported_items m ON m.item_id=i.id WHERE i.owner_account_id=? AND i.character_id=? AND i.container='equipped'`, s.accountID, characterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sources := make(map[string]string)
	for rows.Next() {
		var id, source string
		if err := rows.Scan(&id, &source); err != nil {
			return nil, err
		}
		sources[id] = source
	}
	return sources, rows.Err()
}
