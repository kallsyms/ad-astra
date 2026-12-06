package db

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestPlatformOfferRefreshAndExpiry(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "platform.sqlite")
	root, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	account, err := root.ResolveShadNetAccount(ctx, "test", "101", "101")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	expiry := now.Add(time.Hour)
	const roi, ttk = investment.OrbisRiseOfIronOffer, investment.OrbisTakenKingOffer
	grants := PlatformOfferGrants{roi: expiry, ttk: expiry}
	if err := root.ReconcilePlatformOffers(ctx, now, []uint32{roi}, grants); err == nil {
		t.Fatal("accepted unscoped native report")
	}
	check := func(want ...uint32) {
		t.Helper()
		keys, err := store.PlatformOffers(ctx)
		if err != nil || !slices.Equal(keys, want) {
			t.Fatalf("effective grants = %x, want %x: %v", keys, want, err)
		}
	}
	reconcile := func(stamp time.Time, native []uint32, current PlatformOfferGrants) {
		t.Helper()
		if err := store.ReconcilePlatformOffers(ctx, stamp, native, current); err != nil {
			t.Fatal(err)
		}
	}
	check()
	if err := store.ReconcilePlatformOffers(ctx, now, []uint32{investment.OrbisPrivateMultiplayerOffer}, PlatformOfferGrants{investment.OrbisPrivateMultiplayerOffer: expiry}); err == nil {
		t.Fatal("session feature persisted as a commercial grant")
	}
	reconcile(now, []uint32{ttk}, grants)
	check(ttk)
	reconcile(now.Add(time.Second), []uint32{roi}, grants)
	check(ttk, roi)
	reconcile(now.Add(3*time.Second), []uint32{ttk, roi}, PlatformOfferGrants{roi: expiry})
	check(roi)
	// A slow request that started before the verified revocation returns last.
	reconcile(now.Add(2*time.Second), []uint32{ttk}, grants)
	check(roi)
	// Exercise the same read path as the talent gate without waiting on a timer.
	reconcile(now.Add(4*time.Second), []uint32{roi}, PlatformOfferGrants{roi: now.Add(-time.Second)})
	check()
	reconcile(now.Add(5*time.Second), []uint32{ttk}, PlatformOfferGrants{ttk: expiry})
	check(ttk)
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	root, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	store, err = root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	check(ttk)
	target, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "copy.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	counts, err := root.CopyTo(ctx, target)
	if err != nil || counts["platform_offers"] != 1 {
		t.Fatal("copy lost platform state", counts, err)
	}
	store, err = target.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	check(ttk)
}
