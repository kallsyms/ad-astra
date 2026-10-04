package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// These descriptors are private, trusted schema identifiers, never user input.
// History has a known all-unset baseline; offers must retain absence until a
// complete trusted baseline arrives. Both store native two-bit enum values.
type accountEnumState struct {
	table         string
	count         int
	absentIsUnset bool
}

var historyState = accountEnumState{"account_history", investment.AccountHistoryEntryCount, true}
var offersState = accountEnumState{"account_offers", investment.AccountOfferEntryCount, false}

func (d accountEnumState) decode(raw string) ([]uint8, error) {
	if raw == "" {
		if d.absentIsUnset {
			return make([]uint8, d.count), nil
		}
		return nil, nil
	}
	values, err := hex.DecodeString(raw)
	if err != nil || len(values) != d.count {
		return nil, fmt.Errorf("invalid %s length", d.table)
	}
	for _, value := range values {
		if value > 3 {
			return nil, fmt.Errorf("invalid %s value", d.table)
		}
	}
	return values, nil
}

func (s *Store) accountEnumState(ctx context.Context, d accountEnumState) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("%s requires an account view", d.table)
	}
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT state_hex FROM `+d.table+` WHERE account_id=?`, s.accountID).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	return d.decode(raw)
}

func (s *Store) updateAccountEnumState(ctx context.Context, d accountEnumState, changes map[int]uint8) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("%s requires an account view", d.table)
	}
	for slot, value := range changes {
		if slot < 0 || slot >= d.count || value > 3 {
			return nil, fmt.Errorf("invalid %s change", d.table)
		}
	}
	return retryValue(ctx, func(ctx context.Context) ([]uint8, error) {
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
		if err != nil {
			return nil, err
		}
		if n != 1 {
			return nil, fmt.Errorf("%s owner unavailable", d.table)
		}
		var raw string
		err = tx.QueryRowContext(ctx, `SELECT state_hex FROM `+d.table+` WHERE account_id=?`, s.accountID).Scan(&raw)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		values, err := d.decode(raw)
		if err != nil {
			return nil, err
		}
		if values == nil {
			if len(changes) != d.count {
				return nil, fmt.Errorf("initial %s requires a complete trusted baseline", d.table)
			}
			values = make([]uint8, d.count)
		}
		for slot, value := range changes {
			values[slot] = value
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO `+d.table+`(account_id,state_hex) VALUES(?,?) ON CONFLICT(account_id) DO UPDATE SET state_hex=excluded.state_hex`, s.accountID, hex.EncodeToString(values))
		if err != nil {
			return nil, err
		}
		return values, tx.Commit()
	})
}
