package db

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Pausing both callbacks before either commits distinguishes independent
// transactions from a database-wide write lock. Reopening uses separate pools,
// as separate game-server replicas do.
func TestIndependentAccountsCanWriteConcurrently(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "concurrent.sqlite")
	first, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if !first.db.postgres {
		t.Skip("SQLite intentionally has a single writer")
	}
	second, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	stores := []*Store{first, second}
	for i, store := range stores {
		account, err := store.ResolveRPCNAccount(ctx, "test", string(rune('a'+i)), "Player")
		if err != nil {
			t.Fatal(err)
		}
		stores[i], err = store.WithAccount(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	errors := make(chan error, 2)
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseAll()
	for _, store := range stores {
		go func() {
			var once sync.Once
			_, err := store.UpdateAccountPreferences(ctx, func(previous []byte) ([]byte, error) {
				once.Do(func() {
					entered <- struct{}{}
					select {
					case <-release:
					case <-ctx.Done():
					}
				})
				return []byte{1}, ctx.Err()
			})
			errors <- err
		}()
	}
	for range stores {
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal("unrelated account transaction blocked", ctx.Err())
		}
	}
	// Let both commit, while keeping the defer safe on an earlier failure.
	releaseAll()
	for range stores {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcurrentFirstRPCNLoginKeepsOneIdentity(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "identity.sqlite")
	first, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	type result struct {
		account Account
		err     error
	}
	results := make(chan result, 8)
	start := make(chan struct{})
	for i := range 8 {
		store := []*Store{first, second}[i%2]
		go func() {
			<-start
			account, err := store.ResolveRPCNAccount(ctx, "test", "same-user", "Player")
			results <- result{account, err}
		}()
	}
	close(start)
	var id string
	for range 8 {
		result := <-results
		if result.err != nil {
			t.Fatal(result.err)
		}
		if id != "" && id != result.account.ID {
			t.Fatal("provider identity split across accounts")
		}
		id = result.account.ID
	}
	var count int
	if err := first.db.QueryRowContext(ctx, "SELECT count(*) FROM rpcn_identities WHERE issuer=? AND user_id=?", "test", "same-user").Scan(&count); err != nil || count != 1 {
		t.Fatal("identity count", count, err)
	}
}

func TestConcurrentPreferenceUpdatesKeepBothChanges(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "preferences.sqlite")
	first, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	errors := make(chan error, 16)
	start := make(chan struct{})
	for i := range 16 {
		view, err := []*Store{first, second}[i%2].WithAccount(ctx, "local-account")
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			<-start
			_, err := view.UpdateAccountPreferences(ctx, func(previous []byte) ([]byte, error) { return append(previous, byte(i)), nil })
			errors <- err
		}()
	}
	close(start)
	for range 16 {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
	}
	view, err := first.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	state, err := view.AccountPreferences(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[byte]bool{}
	for _, value := range state {
		seen[value] = true
	}
	if len(state) != 16 || len(seen) != 16 {
		t.Fatalf("lost or repeated update: %v", state)
	}
}

func TestConcurrentDemoSeedIsAtomic(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "seed.sqlite")
	first, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	start := make(chan struct{})
	errors := make(chan error, 2)
	for _, store := range []*Store{first, second} {
		go func() { <-start; errors <- store.SeedDefault(ctx) }()
	}
	close(start)
	for range 2 {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
	}
	characters, err := first.ListCharacters(ctx)
	if err != nil || len(characters) != 1 || characters[0].ID != "titan-light8" {
		t.Fatal("seed was partial or duplicated", characters, err)
	}
	items, err := first.ItemsForCharacter(ctx, "titan-light8")
	if err != nil || len(items) == 0 {
		t.Fatal("seed lost inventory", err)
	}
}
