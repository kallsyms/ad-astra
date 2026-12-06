package db

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

func (s *Store) AccountCurrencies(ctx context.Context) ([]identity.Currency, error) {
	if s.accountID == "" {
		a, err := s.CurrentAccount(ctx)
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
