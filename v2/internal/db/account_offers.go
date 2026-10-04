package db

import "context"

func (s *Store) AccountOffers(ctx context.Context) ([]uint8, error) {
	return s.accountEnumState(ctx, offersState)
}

// UpdateAccountOffers accepts trusted server facts, never client settings.
func (s *Store) UpdateAccountOffers(ctx context.Context, changes map[int]uint8) ([]uint8, error) {
	return s.updateAccountEnumState(ctx, offersState, changes)
}
