package db

import (
	"context"
	"fmt"
)

func (s *Store) AccountByParentKey(ctx context.Context, key uint64) (Account, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM accounts WHERE parent_key_hex=? AND (?='' OR id=?)`, fmt.Sprintf("%016x", key), s.accountID, s.accountID).Scan(&id)
	if err != nil {
		return Account{}, err
	}
	return s.Account(ctx, id)
}
