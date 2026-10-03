package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func decodeAccountOffers(raw string) ([]uint8, error) {
	if raw == "" {
		// No trusted baseline: distinguish absence from every packed enum value.
		return nil, nil
	}
	offers, err := hex.DecodeString(raw)
	if err != nil || len(offers) != investment.AccountOfferEntryCount {
		return nil, fmt.Errorf("invalid account offers length")
	}
	for _, v := range offers {
		if v > 3 {
			return nil, fmt.Errorf("invalid account offer value")
		}
	}
	return offers, nil
}

func (s *Store) AccountOffers(ctx context.Context) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("account offers require an account view")
	}
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT state_hex FROM account_offers WHERE account_id=?`, s.accountID).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	return decodeAccountOffers(raw)
}

// UpdateAccountOffers accepts trusted server facts only. No client settings,
// generated request, HTTP handler or level-based policy invokes this method.
func (s *Store) UpdateAccountOffers(ctx context.Context, changes map[int]uint8) ([]uint8, error) {
	return retryValue(ctx, func(ctx context.Context) ([]uint8, error) {
		return s.updateAccountOffersAttempt(ctx, changes)
	})
}

func (s *Store) updateAccountOffersAttempt(ctx context.Context, changes map[int]uint8) ([]uint8, error) {
	if s.accountID == "" {
		return nil, fmt.Errorf("account offers require an account view")
	}
	for slot, value := range changes {
		if slot < 0 || slot >= investment.AccountOfferEntryCount || value > 3 {
			return nil, fmt.Errorf("invalid account offer change")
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
		return nil, fmt.Errorf("account offers owner unavailable")
	}
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT state_hex FROM account_offers WHERE account_id=?`, s.accountID).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	offers, err := decodeAccountOffers(raw)
	if err != nil {
		return nil, err
	}
	if offers == nil {
		if len(changes) != investment.AccountOfferEntryCount {
			return nil, fmt.Errorf("initial account offers require a complete trusted baseline")
		}
		offers = make([]uint8, investment.AccountOfferEntryCount)
	}
	for slot, value := range changes {
		offers[slot] = value
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO account_offers(account_id,state_hex) VALUES(?,?) ON CONFLICT(account_id) DO UPDATE SET state_hex=excluded.state_hex`, s.accountID, hex.EncodeToString(offers))
	if err != nil {
		return nil, err
	}
	return offers, tx.Commit()
}
