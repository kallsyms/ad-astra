package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func decodeAccountHistory(raw string) ([]uint8, error) {
	if raw == "" {
		// Absent server knowledge is represented as raw0, not captured
		// progress. Fresh-client eligibility with this state is unverified.
		return make([]uint8, investment.AccountHistoryEntryCount), nil
	}
	history, err := hex.DecodeString(raw)
	if err != nil || len(history) != investment.AccountHistoryEntryCount {
		return nil, fmt.Errorf("invalid account history length")
	}
	for _, v := range history {
		if v > 3 {
			return nil, fmt.Errorf("invalid account history value")
		}
	}
	return history, nil
}

func (s *Store) AccountHistory(ctx context.Context) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("account history requires an account view")
	}
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT state_hex FROM account_history WHERE account_id=?`, s.accountID).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	return decodeAccountHistory(raw)
}

// UpdateAccountHistory applies only trusted server facts in the scoped
// account's source array. It is not a client-writable settings operation.
func (s *Store) UpdateAccountHistory(ctx context.Context, changes map[int]uint8) ([]uint8, error) {
	return retryValue(ctx, func(ctx context.Context) ([]uint8, error) {
		return s.updateAccountHistoryAttempt(ctx, changes)
	})
}

func (s *Store) updateAccountHistoryAttempt(ctx context.Context, changes map[int]uint8) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("account history requires an account view")
	}
	for slot, value := range changes {
		if slot < 0 || slot >= investment.AccountHistoryEntryCount || value > 3 {
			return nil, fmt.Errorf("invalid account history change")
		}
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
		return nil, fmt.Errorf("account history owner unavailable")
	}
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT state_hex FROM account_history WHERE account_id=?`, s.accountID).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	history, err := decodeAccountHistory(raw)
	if err != nil {
		return nil, err
	}
	for slot, value := range changes {
		history[slot] = value
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO account_history(account_id,state_hex) VALUES(?,?) ON CONFLICT(account_id) DO UPDATE SET state_hex=excluded.state_hex`, s.accountID, hex.EncodeToString(history))
	if err != nil {
		return nil, err
	}
	return history, tx.Commit()
}
