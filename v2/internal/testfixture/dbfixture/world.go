// Package dbfixture opens disposable worlds for tests outside the db package.
package dbfixture

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture"
)

// Open creates an isolated SQLite world and applies the requested test rows.
func Open(ctx context.Context, path, seed string) (*db.Store, error) {
	store, err := db.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	if err := testfixture.Load(ctx, store.DB().DB, false, seed); err != nil {
		store.Close()
		return nil, err
	}
	return store, nil
}
