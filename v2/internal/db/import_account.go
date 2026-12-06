package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (s *Store) importAccountTx(ctx context.Context, tx *transaction, snapshot identity.Snapshot, now string, result *ImportResult) error {
	if snapshot.Account == nil {
		return nil
	}
	var imported bool
	if err := tx.QueryRowContext(ctx, `SELECT shared_imported FROM bungie_account_imports WHERE membership_type=? AND membership_id=? AND account_id=?`, snapshot.MembershipType, snapshot.MembershipID, s.accountID).Scan(&imported); err != nil {
		return err
	}
	if imported {
		result.AccountAlreadyImported = true
		return nil
	}
	seen := map[uint32]int64{}
	for _, currency := range snapshot.Account.Inventory.Currencies {
		if v, ok := seen[currency.Hash]; ok {
			if v != currency.Value {
				return fmt.Errorf("conflicting currency values")
			}
			continue
		}
		seen[currency.Hash] = currency.Value
		if currency.Hash == 0 || currency.Value < 0 || currency.Value > math.MaxInt32 {
			return fmt.Errorf("invalid imported currency")
		}
		definition, known := investment.APIItemByHash(currency.Hash)
		layout, installed := investment.OrbisInventoryLayout(definition.BucketHash)
		if !known || definition.TypeName != "Currency" || !installed || !layout.Shared || layout.Capacity != 1 {
			result.Skipped = append(result.Skipped, currency.Hash)
			result.Warnings = append(result.Warnings, fmt.Sprintf("Currency %d skipped: no installed shared currency slot", currency.Hash))
			continue
		}
		inserted, err := tx.ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,?) ON CONFLICT(account_id,public_hash) DO NOTHING`, s.accountID, currency.Hash, currency.Value)
		if err != nil {
			return err
		}
		added, err := inserted.RowsAffected()
		if err != nil {
			return err
		}
		if added == 0 {
			// A balance already earned on this server is authoritative; no merge
			// rule (sum, cap or replace) is established for imported balances.
			result.Warnings = append(result.Warnings, fmt.Sprintf("Currency %d kept its existing local balance; imported balance %d was not applied", currency.Hash, currency.Value))
			continue
		}
		result.ImportedCurrencies++
	}
	// Vault/account-wide items have no character owner; existing shared-item
	// queries expose them to all of this account's characters.
	if err := s.importItemsTx(ctx, tx, snapshot, snapshot.Account.Inventory, "", true, now, result); err != nil {
		return err
	}
	vault := identity.Inventory{Buckets: map[string][]identity.Bucket{"Item": snapshot.Account.Vault}}
	if err := s.importItemsTx(ctx, tx, snapshot, vault, "", true, now, result); err != nil {
		return err
	}
	raw, err := json.Marshal(snapshot.Account)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE bungie_account_imports SET snapshot_json=?,result_json=?,shared_imported=1 WHERE membership_type=? AND membership_id=?`, string(raw), string(encoded), snapshot.MembershipType, snapshot.MembershipID)
	return err
}

func (s *Store) HasAccountImport(ctx context.Context) (bool, error) {
	if s.accountID == "" {
		return false, errors.New("authenticated account required")
	}
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM bungie_account_imports WHERE account_id=? AND shared_imported=1`, s.accountID).Scan(&n)
	return n > 0, err
}
