package db

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/testfixture"
)

func TestAccountHistoryIsOwnedDurableAndNotReseeded(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "history.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AccountHistory(ctx); err == nil {
		t.Fatal("unscoped history allowed")
	}
	own, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	want := testfixture.AccountHistory(false)
	if got, err := own.AccountHistory(ctx); err != nil || !bytes.Equal(got, want) {
		t.Fatal("seed", err)
	}
	if _, err := own.UpdateAccountHistory(ctx, map[int]uint8{1: 0, 378: 3, 1981: 3}); err != nil {
		t.Fatal(err)
	}
	want[1], want[378], want[1981] = 0, 3, 3
	for _, bad := range []map[int]uint8{{-1: 3}, {2560: 3}, {42: 4}} {
		if _, err := own.UpdateAccountHistory(ctx, bad); err == nil {
			t.Fatal("invalid history accepted")
		}
	}
	other, err := s.ResolveShadNetAccount(ctx, "account-history-test", "other", "other")
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.WithAccount(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := view.AccountHistory(ctx); err != nil || !bytes.Equal(got, make([]uint8, 2560)) {
		t.Fatal("other account inherited history", err)
	}
	if _, err := view.UpdateAccountHistory(ctx, map[int]uint8{378: 1}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	own, err = s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := own.AccountHistory(ctx); err != nil || !bytes.Equal(got, want) {
		t.Fatal("history lost or reseeded", err)
	}
	// An old demo with no stored account history is not automatically granted
	// history merely because its character resembles a captured seed.
	if _, err := s.db.ExecContext(ctx, `DELETE FROM account_history WHERE account_id='local-account'`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	own, err = s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := own.AccountHistory(ctx); err != nil || !bytes.Equal(got, make([]uint8, 2560)) {
		t.Fatal("legacy history guessed", err)
	}
}

func TestAccountHistorySurvivesDatabaseCopy(t *testing.T) {
	ctx := context.Background()
	source, err := openFixture(ctx, filepath.Join(t.TempDir(), "source.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	target, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "target.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	counts, err := source.CopyTo(ctx, target)
	if err != nil || counts["account_history"] != 1 {
		t.Fatal(counts, err)
	}
	view, err := target.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := view.AccountHistory(ctx); err != nil || !bytes.Equal(got, testfixture.AccountHistory(true)) {
		t.Fatal("copied history", err)
	}
}
