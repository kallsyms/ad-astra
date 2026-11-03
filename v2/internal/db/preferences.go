package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// AccountPreferences contains only the client-writable 80801716 settings
// schema. Inventory, progression, and other account fields never enter it.
func (s *Store) AccountPreferences(ctx context.Context) ([]byte, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("preferences require an account view")
	}
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT state_hex FROM account_preferences WHERE account_id=?`, s.accountID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(raw)
}

// UpdateAccountPreferences atomically transforms the account settings. The
// callback must be pure: a concurrent PostgreSQL mutation can cause it to run
// again with the latest committed settings.
func (s *Store) UpdateAccountPreferences(ctx context.Context, update func([]byte) ([]byte, error), helmetMode ...uint8) ([]byte, error) {
	return retryValue(ctx, func(ctx context.Context) ([]byte, error) {
		return s.updateAccountPreferencesAttempt(ctx, update, helmetMode...)
	})
}

func (s *Store) updateAccountPreferencesAttempt(ctx context.Context, update func([]byte) ([]byte, error), helmetMode ...uint8) ([]byte, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("preferences require an account view")
	}
	if len(helmetMode) > 1 || (len(helmetMode) == 1 && helmetMode[0] != investment.HelmetOffInNonCombat && helmetMode[0] != investment.HelmetAlwaysOn) {
		return nil, fmt.Errorf("invalid helmet mode")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at=updated_at WHERE id=?`, s.accountID)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return nil, fmt.Errorf("preferences account unavailable")
	}
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT state_hex FROM account_preferences WHERE account_id=?`, s.accountID).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	previous, err := hex.DecodeString(raw)
	if err != nil {
		return nil, err
	}
	next, err := update(previous)
	if err != nil {
		return nil, err
	}
	if len(next) > 1090 {
		return nil, fmt.Errorf("preferences exceed wire capacity")
	}
	var mode any
	if len(helmetMode) > 0 {
		mode = int(helmetMode[0])
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO account_preferences(account_id,state_hex,helmet_mode) VALUES(?,?,?) ON CONFLICT(account_id) DO UPDATE SET state_hex=excluded.state_hex,helmet_mode=COALESCE(excluded.helmet_mode,account_preferences.helmet_mode)`, s.accountID, hex.EncodeToString(next), mode)
	if err != nil {
		return nil, err
	}
	if len(helmetMode) > 0 {
		rows, err := tx.QueryContext(ctx, `SELECT id,appearance_json FROM characters WHERE account_id=?`, s.accountID)
		if err != nil {
			return nil, err
		}
		profiles := map[string]string{}
		for rows.Next() {
			var id, profile string
			if err = rows.Scan(&id, &profile); err != nil {
				rows.Close()
				return nil, err
			}
			profiles[id] = profile
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		for id, profile := range profiles {
			updated, err := appearanceWithHelmet(profile, helmetMode[0])
			if err != nil {
				return nil, err
			}
			if _, err = tx.ExecContext(ctx, `UPDATE characters SET appearance_json=? WHERE id=? AND account_id=?`, updated, id, s.accountID); err != nil {
				return nil, err
			}
		}
	}
	return next, tx.Commit()
}
