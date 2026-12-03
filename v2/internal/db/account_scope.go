package db

import (
	"context"
	"database/sql"
	"errors"
)

// WithAccount binds default account/roster selection to one connection without
// changing another connection's selected character. Callers authenticate before
// creating the view; its inventory/research APIs enforce explicit-ID ownership.
// A scoped view cannot rebind to another account.
// Only the original Store owns Close.
func (s *Store) WithAccount(ctx context.Context, id string) (*Store, error) {
	if _, err := s.Account(ctx, id); err != nil {
		return nil, err
	}
	view := *s
	view.accountID = id
	return &view, nil
}

// CurrentAccount resolves the explicit view, or the only account in a local
// database. An unscoped multi-account database is never a player identity.
func (s *Store) CurrentAccount(ctx context.Context) (Account, error) {
	if s.accountID != "" {
		return s.Account(ctx, s.accountID)
	}
	id, err := singleAccountID(ctx, s.db)
	if err != nil {
		return Account{}, err
	}
	return s.Account(ctx, id)
}

var ErrAmbiguousAccount = errors.New("multiple accounts require explicit account selection")

func singleAccountID(ctx context.Context, q equipQuery) (string, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM accounts LIMIT 2`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var id string
	count := 0
	for rows.Next() {
		if err := rows.Scan(&id); err != nil {
			return "", err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if count == 0 {
		return "", sql.ErrNoRows
	}
	if count != 1 {
		return "", ErrAmbiguousAccount
	}
	return id, nil
}
