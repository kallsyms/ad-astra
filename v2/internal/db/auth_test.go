package db

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestLoginIdentityPersistence(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "auth.sqlite")
	a, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	token, err := a.IssueLogin(ctx, "issuer", "42", "Alice", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	account, err := a.AuthenticateLogin(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	b, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	got, err := b.AuthenticateLogin(ctx, token)
	if err != nil || got != account {
		t.Fatalf("cross-connection login %s %v", got, err)
	}
	renamed, err := b.IssueLogin(ctx, "issuer", "42", "Renamed", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	got, err = b.AuthenticateLogin(ctx, renamed)
	if err != nil || got != account {
		t.Fatal("name change changed account", err)
	}
	impostor, err := b.IssueLogin(ctx, "issuer", "43", "Renamed", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	got, err = b.AuthenticateLogin(ctx, impostor)
	if err != nil || got == account {
		t.Fatal("name impersonation", err)
	}
	expired, err := b.IssueLogin(ctx, "issuer", "42", "Renamed", time.Now().Add(-time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.AuthenticateLogin(ctx, expired); err == nil {
		t.Fatal("expired credential accepted")
	}
	token[0] ^= 1
	if _, err = b.AuthenticateLogin(ctx, token); err == nil {
		t.Fatal("forged credential accepted")
	}
	view, err := b.WithAccount(ctx, account)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := view.EnsureDefaultAccount(ctx)
	if err != nil || selected.ID != account {
		t.Fatal("authenticated empty account fell back to default")
	}
}
func TestCrossConnectionSequenceAllocation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sequences.sqlite")
	a, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	_, err = a.UpsertActivitySession(ctx, ActivitySessionInput{ID: "concurrent", AccountID: "local-account", Kind: "main"})
	if err != nil {
		t.Fatal(err)
	}
	// SQLite intentionally serializes per connection; PostgreSQL transactions
	// coordinate across independent Store pools/server processes via advisory lock.
	if !a.db.postgres {
		return
	}
	var wg sync.WaitGroup
	results := make(chan string, 32)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s := a
			if i%2 == 1 {
				s = b
			}
			n, e := s.NextResourceSequence(ctx, "concurrent", 4, "4000000007bad13f", 1)
			if e != nil {
				results <- fmt.Sprint(e)
			} else {
				results <- fmt.Sprint(n)
			}
		}(i)
	}
	wg.Wait()
	close(results)
	seen := map[string]bool{}
	for v := range results {
		if seen[v] {
			t.Errorf("duplicate sequence/error: %s", v)
		}
		seen[v] = true
	}
	for i := 1; i <= 32; i++ {
		if !seen[fmt.Sprint(i)] {
			t.Errorf("missing sequence %d", i)
		}
	}
}
