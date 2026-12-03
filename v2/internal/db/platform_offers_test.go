package db

import (
	"bytes"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestPlatformOffersUpgradePreservesVersion25History(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "version25.sqlite")
	store, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	var name, appliedAt string
	if err := store.db.QueryRowContext(ctx, `SELECT name, applied_at FROM schema_migrations WHERE version=25`).Scan(&name, &appliedAt); err != nil || name != "login-client-build" {
		t.Fatal("existing version 25 migration changed", name, err)
	}
	own, err := store.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := own.AccountOffers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Reconstruct the supported pre-feature store: preserve all 25 existing
	// receipts and the login build column, but remove the new table and receipt.
	for _, statement := range []string{`DROP TABLE platform_offers`, `DELETE FROM schema_migrations WHERE version>25`} {
		if _, err := store.db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal("upgrade from existing version 25", err)
	}
	defer store.Close()
	var afterName, afterAppliedAt string
	if err := store.db.QueryRowContext(ctx, `SELECT name, applied_at FROM schema_migrations WHERE version=25`).Scan(&afterName, &afterAppliedAt); err != nil || afterName != name || afterAppliedAt != appliedAt {
		t.Fatal("upgrade rewrote existing version 25 receipt", afterName, afterAppliedAt, err)
	}
	if err := store.db.QueryRowContext(ctx, `SELECT name FROM schema_migrations WHERE version=26`).Scan(&afterName); err != nil || afterName != "native-platform-offers" {
		t.Fatal("native offer migration was not appended", afterName, err)
	}
	own, err = store.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if after, err := own.AccountOffers(ctx); err != nil || !bytes.Equal(legacy, after) {
		t.Fatal("upgrade changed legacy ownership", err)
	}
	if keys, changed, err := own.RecordPlatformOffers(ctx, bapwire.ClientBuildOrbis56578, []uint32{0xe010002e}); err != nil || !changed || !reflect.DeepEqual(keys, []uint32{0xe010002e}) {
		t.Fatal("upgraded store cannot persist verified platform ownership", keys, changed, err)
	}
}

func TestPlatformOffersArePositiveDurableAndAccountScoped(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "platform.sqlite")
	store, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	build := bapwire.ClientBuildOrbis56578
	if _, _, err := store.RecordPlatformOffers(ctx, build, []uint32{0xe010002e}); err == nil {
		t.Fatal("unscoped platform report accepted")
	}
	own, err := store.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := own.AccountOffers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if offers, err := own.PlatformOffers(ctx, build); err != nil || offers != nil {
		t.Fatal("unreported platform offers were synthesized", offers, err)
	}
	keys := []uint32{0xe010002e, 0xe0000001}
	want := []uint32{0xe0000001, 0xe010002e}
	if offers, changed, err := own.RecordPlatformOffers(ctx, build, keys); err != nil || !changed || !reflect.DeepEqual(offers, want) {
		t.Fatal("positive authenticated report", offers, changed, err)
	}
	for _, replay := range [][]uint32{want, keys, {}, nil} {
		if offers, changed, err := own.RecordPlatformOffers(ctx, build, replay); err != nil || changed || !reflect.DeepEqual(offers, want) {
			t.Fatal("replay/absent key revoked or remutated state", offers, changed, err)
		}
	}
	for _, bad := range [][]uint32{{0xe010002e, 0xe010002e}, {0xe0100032}, {0xe0000002}, {0}, {0xffffffff}} {
		if _, _, err := own.RecordPlatformOffers(ctx, build, bad); err == nil {
			t.Fatal("duplicate or unqualified platform key accepted", bad)
		}
	}
	if _, _, err := own.RecordPlatformOffers(ctx, bapwire.ClientBuildPS3, want); err == nil {
		t.Fatal("PS3 acquired native platform authority")
	}
	if after, err := own.AccountOffers(ctx); err != nil || !bytes.Equal(legacy, after) {
		t.Fatal("native platform report mutated legacy offers", err)
	}
	other, err := store.ResolveRPCNAccount(ctx, "platform-offer-test", "other", "other")
	if err != nil {
		t.Fatal(err)
	}
	view, err := store.WithAccount(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if offers, err := view.PlatformOffers(ctx, build); err != nil || offers != nil {
		t.Fatal("another account inherited platform ownership", offers, err)
	}
	if offers, changed, err := view.RecordPlatformOffers(ctx, build, []uint32{0xe0000001}); err != nil || !changed || len(offers) != 1 {
		t.Fatal("separate account report failed", offers, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	own, err = store.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if offers, err := own.PlatformOffers(ctx, build); err != nil || !reflect.DeepEqual(offers, want) {
		t.Fatal("platform report did not survive reopen", offers, err)
	}
	target, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "copy.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	counts, err := store.CopyTo(ctx, target)
	if err != nil || counts["platform_offers"] != 2 {
		t.Fatal("platform ownership missing from durable copy", counts, err)
	}
	copied, err := target.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if offers, err := copied.PlatformOffers(ctx, build); err != nil || !reflect.DeepEqual(offers, want) {
		t.Fatal("copied platform ownership changed", offers, err)
	}
}
