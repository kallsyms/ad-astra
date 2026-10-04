package db

import "context"

func (s *Store) AccountHistory(ctx context.Context) ([]uint8, error) {
	return s.accountEnumState(ctx, historyState)
}

// UpdateAccountHistory accepts trusted server facts, never client settings.
func (s *Store) UpdateAccountHistory(ctx context.Context, changes map[int]uint8) ([]uint8, error) {
	return s.updateAccountEnumState(ctx, historyState, changes)
}
