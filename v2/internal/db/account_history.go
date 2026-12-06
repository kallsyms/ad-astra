package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

const selectAccountHistory = `SELECT state_hex FROM account_history WHERE account_id=?`

func readAccountHistory(row persistence.Scanner) ([]uint8, error) {
	var raw string
	if err := row.Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return make([]uint8, investment.AccountHistoryEntryCount), nil
		}
		return nil, err
	}
	values, err := hex.DecodeString(raw)
	if err != nil || len(values) != investment.AccountHistoryEntryCount {
		return nil, fmt.Errorf("invalid account history length")
	}
	for _, value := range values {
		if value > 3 {
			return nil, fmt.Errorf("invalid account history value")
		}
	}
	return values, nil
}

func (s *Store) AccountHistory(ctx context.Context) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("account history requires an account view")
	}
	return readAccountHistory(s.db.QueryRowContext(ctx, selectAccountHistory, s.accountID))
}

func updateAccountHistoryTx(ctx context.Context, tx *transaction, account string, changes map[int]uint8) ([]uint8, error) {
	values, err := readAccountHistory(tx.QueryRowContext(ctx, selectAccountHistory, account))
	if err != nil {
		return nil, err
	}
	for slot, value := range changes {
		if slot < 0 || slot >= len(values) || value > 3 {
			return nil, fmt.Errorf("invalid account history change")
		}
		values[slot] = value
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO account_history(account_id,state_hex) VALUES(?,?)
		ON CONFLICT(account_id) DO UPDATE SET state_hex=excluded.state_hex`, account, hex.EncodeToString(values))
	return values, err
}

// UpdateAccountHistory accepts trusted server facts.
func (s *Store) UpdateAccountHistory(ctx context.Context, changes map[int]uint8) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("account history requires an account view")
	}
	return retryValue(ctx, func(ctx context.Context) ([]uint8, error) {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		if err := lockAccountTx(ctx, tx, s.accountID); err != nil {
			return nil, err
		}
		values, err := updateAccountHistoryTx(ctx, tx, s.accountID, changes)
		if err != nil {
			return nil, err
		}
		return values, tx.Commit()
	})
}
