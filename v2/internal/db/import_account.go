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
	// The unique membership and destination account constraints serialize racing
	// imports on PostgreSQL too. The reservation rolls back with the whole import.
	res, err := tx.ExecContext(ctx, `INSERT INTO bungie_account_imports(membership_type,membership_id,account_id) VALUES(?,?,?) ON CONFLICT(membership_type,membership_id) DO NOTHING`, snapshot.MembershipType, snapshot.MembershipID, s.accountID)
	if err != nil {
		return fmt.Errorf("reserve account import: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	var owner string
	if err = tx.QueryRowContext(ctx, `SELECT account_id FROM bungie_account_imports WHERE membership_type=? AND membership_id=?`, snapshot.MembershipType, snapshot.MembershipID).Scan(&owner); err != nil {
		return err
	}
	if owner != s.accountID {
		return fmt.Errorf("membership was imported to another RPCN account in this environment")
	}
	if n == 0 {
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
		if _, ok := investment.APIItemByHash(currency.Hash); !ok {
			result.Skipped = append(result.Skipped, currency.Hash)
			result.Warnings = append(result.Warnings, fmt.Sprintf("Currency %d skipped: unavailable in the PS3 Taken King item catalog", currency.Hash))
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
	// Older receipts predate the per-item ledger. Their source IDs remain
	// consumed even when the local item has since moved or been dismantled.
	rows, err := tx.QueryContext(ctx, `SELECT snapshot_json FROM bungie_imports WHERE membership_type=? AND membership_id=?`, snapshot.MembershipType, snapshot.MembershipID)
	if err != nil {
		return err
	}
	var old []identity.Snapshot
	for rows.Next() {
		var raw string
		var previous identity.Snapshot
		if err = rows.Scan(&raw); err != nil {
			rows.Close()
			return err
		}
		if err = json.Unmarshal([]byte(raw), &previous); err != nil {
			rows.Close()
			return err
		}
		old = append(old, previous)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, previous := range old {
		for _, buckets := range previous.Inventory.Buckets {
			for _, bucket := range buckets {
				for _, item := range bucket.Items {
					if item.ID == "" || item.ID == "0" {
						continue
					}
					if _, err = tx.ExecContext(ctx, `INSERT INTO bungie_item_receipts(membership_type,membership_id,source_item_id,runtime_key_hex) VALUES(?,?,?,'') ON CONFLICT(membership_type,membership_id,source_item_id) DO NOTHING`, snapshot.MembershipType, snapshot.MembershipID, item.ID); err != nil {
						return err
					}
				}
			}
		}
	}
	// Vault/account-wide items have no character owner; existing shared-item
	// queries expose them to all of this account's characters.
	if err = s.importItemsTx(ctx, tx, snapshot, snapshot.Account.Inventory, "", true, now, result); err != nil {
		return err
	}
	vault := identity.Inventory{Buckets: map[string][]identity.Bucket{"Item": snapshot.Account.Vault}}
	if err = s.importItemsTx(ctx, tx, snapshot, vault, "", true, now, result); err != nil {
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
	_, err = tx.ExecContext(ctx, `UPDATE bungie_account_imports SET snapshot_json=?,result_json=? WHERE membership_type=? AND membership_id=?`, string(raw), string(encoded), snapshot.MembershipType, snapshot.MembershipID)
	return err
}

func (s *Store) AccountCurrencies(ctx context.Context) ([]identity.Currency, error) {
	if s.accountID == "" {
		a, err := s.EnsureDefaultAccount(ctx)
		if err != nil {
			return nil, err
		}
		view, err := s.WithAccount(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		return view.AccountCurrencies(ctx)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT public_hash,value FROM account_currencies WHERE account_id=? ORDER BY public_hash`, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []identity.Currency{}
	for rows.Next() {
		var c identity.Currency
		if err = rows.Scan(&c.Hash, &c.Value); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) HasAccountImport(ctx context.Context) (bool, error) {
	if s.accountID == "" {
		return false, errors.New("authenticated account required")
	}
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM bungie_account_imports WHERE account_id=?`, s.accountID).Scan(&n)
	return n > 0, err
}
