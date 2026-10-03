package db

import "context"

// WithAccount binds default account/roster selection to one connection without
// changing another connection's selected character. Callers authenticate before
// creating the view; its inventory/research APIs enforce explicit-ID ownership.
// A scoped view cannot rebind to another account.
// Only the original Store owns Close.
func (s *Store) WithAccount(ctx context.Context, id string) (*Store, error) {
	if _, err := s.Account(ctx, id); err != nil {
		return nil, err
	}
	return &Store{db: s.db, accountID: id}, nil
}
