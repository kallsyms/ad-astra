package db

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/testfixture"
)

func openFixture(ctx context.Context, path, seed string) (*Store, error) {
	store, err := Open(ctx, path)
	if err != nil {
		return nil, err
	}
	if err := testfixture.Load(ctx, store.db.DB, store.db.postgres, seed); err != nil {
		store.Close()
		return nil, err
	}
	return store, nil
}
