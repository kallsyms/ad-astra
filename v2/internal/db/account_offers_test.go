package db

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestAccountOffersAreDurableScopedAndExplicitlySeeded(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "offers.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateAccountOffers(ctx, map[int]uint8{16: 3}); err == nil {
		t.Fatal("unscoped offer grant accepted")
	}
	own, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	want := investment.DemoAccountOffers(false)
	if got, err := own.AccountOffers(ctx); err != nil || !bytes.Equal(got, want) {
		t.Fatal("seed", err)
	}
	want[14], want[16] = 1, 0
	if _, err := own.UpdateAccountOffers(ctx, map[int]uint8{14: 1, 16: 0}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []map[int]uint8{{-1: 3}, {256: 3}, {14: 4}} {
		if _, err := own.UpdateAccountOffers(ctx, bad); err == nil {
			t.Fatal("invalid offer accepted")
		}
	}
	other, err := s.ResolveRPCNAccount(ctx, "account-offer-test", "other", "other")
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.WithAccount(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := view.AccountOffers(ctx); err != nil || got != nil {
		t.Fatal("other account inherited offers", err)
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
	if got, err := own.AccountOffers(ctx); err != nil || !bytes.Equal(got, want) {
		t.Fatal("offers reseeded or lost", err)
	}
	target, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "copy.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	counts, err := s.CopyTo(ctx, target)
	if err != nil || counts["account_offers"] != 1 {
		t.Fatal(counts, err)
	}
	view, err = target.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := view.AccountOffers(ctx); err != nil || !bytes.Equal(got, want) {
		t.Fatal("offers lost on copy", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM account_offers WHERE account_id='local-account'`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	view, err = s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := view.AccountOffers(ctx); err != nil || got != nil {
		t.Fatal("old account guessed offers", err)
	}
}

func TestAccountOffersFirstUpdateRequiresCompleteTrustedBaseline(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "offers.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	account, err := s.ResolveRPCNAccount(ctx, "offer-baseline-test", "other", "other")
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, partial := range []map[int]uint8{nil, {16: 3}} {
		if _, err := view.UpdateAccountOffers(ctx, partial); err == nil {
			t.Fatal("incomplete baseline accepted")
		}
	}
	if got, err := view.AccountOffers(ctx); err != nil || got != nil {
		t.Fatal("failed update created state", err)
	}
	baseline := make(map[int]uint8, investment.AccountOfferEntryCount)
	for i, value := range investment.DemoAccountOffers(false) {
		baseline[i] = value
	}
	if _, err := view.UpdateAccountOffers(ctx, baseline); err != nil {
		t.Fatal(err)
	}
	if got, err := view.UpdateAccountOffers(ctx, map[int]uint8{16: 2}); err != nil || got[16] != 2 || got[14] != 3 {
		t.Fatal("partial established update", err)
	}
}
