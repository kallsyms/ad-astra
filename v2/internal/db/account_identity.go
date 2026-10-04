package db

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strconv"
	"time"
)

// Legacy schemas assigned the captured local membership to every account.
// Preserve unique identities, reserve the demo identity for local-account,
// and repair duplicates before installing the uniqueness constraint.
func repairAccountIdentitiesTx(ctx context.Context, tx *transaction) error {
	rows, err := tx.QueryContext(ctx, `SELECT id,parent_key_hex FROM accounts ORDER BY id`)
	if err != nil {
		return err
	}
	type identity struct{ id, original, key string }
	var accounts []identity
	used := map[string]bool{"4000000007bad13f": true}
	for rows.Next() {
		var a identity
		if err = rows.Scan(&a.id, &a.original); err != nil {
			rows.Close()
			return err
		}
		if a.original == "" {
			// Only the legacy demo account has a reserved identity. Accounts
			// adopted without this column receive independent memberships.
			if a.id == "local-account" {
				a.key = "4000000007bad13f"
			}
		}
		key, parseErr := strconv.ParseUint(a.original, 16, 64)
		if parseErr != nil && a.original != "" {
			rows.Close()
			return fmt.Errorf("invalid account parent key for %s: %w", a.id, parseErr)
		}
		if a.original != "" {
			a.key = fmt.Sprintf("%016x", key)
		}
		used[a.key] = true
		accounts = append(accounts, a)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	owners := map[string]string{"4000000007bad13f": "local-account"}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, a := range accounts {
		if owner, occupied := owners[a.key]; a.key == "" || occupied && owner != a.id {
			for attempt := 0; ; attempt++ {
				sum := sha256.Sum256([]byte(fmt.Sprintf("account-parent/%s/%d", a.id, attempt)))
				sum[0] = (sum[0] & 15) | 0x40
				candidate := fmt.Sprintf("%x", sum[:8])
				if !used[candidate] {
					a.key = candidate
					used[candidate] = true
					break
				}
			}
		}
		owners[a.key] = a.id
		if a.key != a.original {
			if _, err = tx.ExecContext(ctx, `UPDATE accounts SET parent_key_hex=?,updated_at=? WHERE id=?`, a.key, now, a.id); err != nil {
				return err
			}
		}
	}
	if _, err = tx.ExecContext(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS accounts_parent_key_unique ON accounts(parent_key_hex)`); err != nil {
		return err
	}
	return nil
}

func (s *Store) AccountByParentKey(ctx context.Context, key uint64) (Account, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM accounts WHERE parent_key_hex=? AND (?='' OR id=?)`, fmt.Sprintf("%016x", key), s.accountID, s.accountID).Scan(&id)
	if err != nil {
		return Account{}, err
	}
	return s.Account(ctx, id)
}
