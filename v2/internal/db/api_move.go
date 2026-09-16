package db

import (
	"context"
	"errors"
	"fmt"
)

// MoveInventoryItem performs the vault hop and optional equip in one transaction.
// It uses the same eligibility, capacity and ownership checks as the Destiny API.
// A destination failure also rolls back any replacement equipped on the source.
func (s *Store) MoveInventoryItem(ctx context.Context, key, destination string, vault, equip bool) error {
	if s.accountID == "" || (vault && equip) {
		return errors.New("invalid inventory move")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var source, container, bucket string
	var amount int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(character_id,''),container,bucket,stack_count FROM items WHERE runtime_key_hex=? AND owner_account_id=?`, key, s.accountID).Scan(&source, &container, &bucket, &amount); err != nil {
		return errors.New("item not owned")
	}
	if !vault {
		var owner string
		if err := tx.QueryRowContext(ctx, `SELECT account_id FROM characters WHERE id=?`, destination).Scan(&owner); err != nil || owner != s.accountID {
			return errors.New("destination character not owned")
		}
	}
	if (vault && container == "vault") || (!vault && container != "vault" && source == destination) {
		if equip {
			if err := s.apiMutateTx(ctx, tx, APIMutation{Action: "EquipItem", CharacterID: destination, ItemKey: key}); err != nil {
				return err
			}
		}
		return tx.Commit()
	}
	if container == "equipped" {
		rows, err := tx.QueryContext(ctx, `SELECT runtime_key_hex FROM items WHERE owner_account_id=? AND character_id=? AND bucket=? AND container IN ('backpack','inventory') ORDER BY power_level DESC,runtime_key_hex`, s.accountID, source, bucket)
		if err != nil {
			return err
		}
		var candidates []string
		for rows.Next() {
			var candidate string
			if err := rows.Scan(&candidate); err != nil {
				rows.Close()
				return err
			}
			candidates = append(candidates, candidate)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		replaced := false
		for _, candidate := range candidates {
			if _, err := tx.ExecContext(ctx, `SAVEPOINT inventory_replacement`); err != nil {
				return err
			}
			err := s.apiMutateTx(ctx, tx, APIMutation{Action: "EquipItem", CharacterID: source, ItemKey: candidate})
			if err != nil {
				if _, rollbackErr := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT inventory_replacement`); rollbackErr != nil {
					return rollbackErr
				}
			}
			if _, releaseErr := tx.ExecContext(ctx, `RELEASE SAVEPOINT inventory_replacement`); releaseErr != nil {
				return releaseErr
			}
			if err == nil {
				replaced = true
				break
			}
		}
		if !replaced {
			return fmt.Errorf("equip or carry another usable %s item before moving this equipped item", bucket)
		}
	}
	if container != "vault" {
		if err := s.apiMutateTx(ctx, tx, APIMutation{Action: "TransferItem", CharacterID: source, ItemKey: key, ToVault: true, Amount: amount}); err != nil {
			return err
		}
	}
	if !vault {
		if err := s.apiMutateTx(ctx, tx, APIMutation{Action: "TransferItem", CharacterID: destination, ItemKey: key, Amount: amount}); err != nil {
			return err
		}
		if equip {
			if err := s.apiMutateTx(ctx, tx, APIMutation{Action: "EquipItem", CharacterID: destination, ItemKey: key}); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
