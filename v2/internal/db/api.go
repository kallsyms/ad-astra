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

// API mutations recheck ownership inside the same transaction as the write.
// Research helpers intentionally accept more inputs than these live operations.
type APIMutation struct {
	Action, CharacterID, ItemKey string
	ItemHash                     uint32
	Amount                       int
	ToVault, State               bool
	ItemKeys                     []string
}

func (s *Store) APIMutate(ctx context.Context, in APIMutation) error {
	if s.accountID == "" {
		return errors.New("authenticated account required")
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if err := s.apiMutateTx(ctx, tx, in); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) apiMutateTx(ctx context.Context, tx *transaction, in APIMutation) error {
	var e error
	var owner, class string
	var level int
	if e = tx.QueryRowContext(ctx, `SELECT account_id,class,level FROM characters WHERE id=?`, in.CharacterID).Scan(&owner, &class, &level); e != nil || owner != s.accountID {
		return errors.New("character not owned")
	}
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
		def, known := investment.APIItemByHash(uint32(item.PublicHash))
		if item.PublicHash == 0 {
			def, known = investment.APIItemByRawKind(uint16(item.RawBAPKind))
		}
		effectiveHash := uint32(item.PublicHash)
		if effectiveHash == 0 && known {
			effectiveHash = def.Hash
		}
		if in.ItemHash != 0 && in.ItemHash != effectiveHash {
			return errors.New("item hash mismatch")
		}
		switch in.Action {
		case "EquipItem", "EquipItems":
			var talentJSON string
			var talent investment.TalentState
			e = tx.QueryRowContext(ctx, `SELECT state_json FROM item_talent_state WHERE item_id=?`, item.ID).Scan(&talentJSON)
			if e != nil && !errors.Is(e, sql.ErrNoRows) {
				return e
			}
			if e == nil {
				if e = json.Unmarshal([]byte(talentJSON), &talent); e != nil {
					return e
				}
			}
			if level < talent.RequiredLevel {
				return errors.New("character level is too low for this item")
			}

			if !known || !def.Equippable || item.Container == "vault" || item.CharacterID != in.CharacterID {
				return errors.New("item cannot be equipped by this character")
			}
			classType, validClass := investment.ParseClass(class)
			if !validClass {
				return errors.New("invalid character class")
			}
			if def.ClassType != int(investment.ClassAny) && def.ClassType != int(classType) {
				return errors.New("wrong item class")
			}
			if item.Container != "backpack" && item.Container != "inventory" && item.Container != "equipped" {
				return errors.New("item not in character inventory")
			}
			if buckets[item.Bucket] {
				return errors.New("multiple items for one equipment slot")
			}
			buckets[item.Bucket] = true
			if _, e = tx.ExecContext(ctx, `UPDATE items SET container='backpack',updated_at=? WHERE character_id=? AND bucket=? AND container='equipped'`, now, in.CharacterID, item.Bucket); e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, `UPDATE items SET container='equipped',updated_at=? WHERE id=?`, now, item.ID); e != nil {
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
				layout, _ := investment.InventoryLayout(hash)
				count, e = vaultBucketCountTx(ctx, tx, owner, hash)
				if count >= layout.Capacity {
					return errors.New("vault full")
				}
			} else {
				e = tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND bucket=? AND container IN ('backpack','inventory')`, in.CharacterID, item.Bucket).Scan(&count)
				if count >= 9 {
					return errors.New("inventory bucket full")
				}
			}
			if e != nil {
				return e
			}
			if in.Amount == item.StackCount {
				_, e = tx.ExecContext(ctx, `UPDATE items SET character_id=?,container=?,updated_at=? WHERE id=?`, in.CharacterID, dest, now, item.ID)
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
				e = grantItemTx(ctx, tx, GrantItemInput{OwnerAccountID: owner, CharacterID: in.CharacterID, RuntimeKeyHex: fmt.Sprintf("%016x", k), PublicHash: item.PublicHash, RawBAPKind: rawKind, Name: name, Bucket: item.Bucket, Container: dest, StackCount: in.Amount, PowerLevel: power, Locked: locked != 0}, now)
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
		rows, e := tx.QueryContext(ctx, `SELECT public_hash,raw_bap_kind,bucket FROM items WHERE character_id=? AND container='equipped'`, in.CharacterID)
		if e != nil {
			return e
		}
		groups := map[int]int{}
		for rows.Next() {
			var hash uint32
			var kind uint16
			var bucket string
			if e = rows.Scan(&hash, &kind, &bucket); e != nil {
				rows.Close()
				return e
			}
			d, ok := investment.APIItemByHash(hash)
			if hash == 0 {
				d, ok = investment.APIItemByRawKind(kind)
			}
			if ok && d.TierType == investment.TierExotic && bucket != "class_item" && (d.ItemType == investment.ItemTypeArmor || d.ItemType == investment.ItemTypeWeapon) {
				groups[d.ItemType]++
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		if groups[2] > 1 || groups[3] > 1 {
			return errors.New("only one exotic weapon and one exotic armor item can be equipped")
		}
		rows, e = tx.QueryContext(ctx, `SELECT bucket,power_level FROM items WHERE character_id=? AND container='equipped'`, in.CharacterID)
		if e != nil {
			return e
		}
		powers := map[string]int{}
		for rows.Next() {
			var bucket string
			var power int
			if e = rows.Scan(&bucket, &power); e != nil {
				rows.Close()
				return e
			}
			powers[bucket] = power
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		light := investment.EquippedLight(powers)
		if _, e = tx.ExecContext(ctx, `UPDATE characters SET light=?,power=?,updated_at=? WHERE id=?`, light, light, now, in.CharacterID); e != nil {
			return e
		}
	}
	if in.Action == "TransferItem" || in.Action == "PullFromPostmaster" {
		if e := rebuildCharacterReferencesTx(ctx, tx, in.CharacterID, now); e != nil {
			return e
		}
	}

	return nil
}
func (s *Store) APIItemTracked(ctx context.Context, id string) (bool, error) {
	var v int
	e := s.db.QueryRowContext(ctx, `SELECT tracked FROM api_item_state WHERE item_id=?`, id).Scan(&v)
	if errors.Is(e, sql.ErrNoRows) {
		return false, nil
	}
	return v != 0, e
}

func (s *Store) APIItemSource(ctx context.Context, id string) (string, error) {
	var source string
	e := s.db.QueryRowContext(ctx, `SELECT m.source_json FROM api_imported_items m JOIN items i ON i.id=m.item_id WHERE m.item_id=? AND (?='' OR i.owner_account_id=?)`, id, s.accountID, s.accountID).Scan(&source)
	if errors.Is(e, sql.ErrNoRows) {
		return "", nil
	}
	return source, e
}
