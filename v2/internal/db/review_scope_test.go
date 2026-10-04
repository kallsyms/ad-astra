package db

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestUnscopedAccountSelectionRejectsAmbiguity(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()
	if _, err := store.IssueLogin(ctx, "issuer", "second", "Second", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CurrentAccount(ctx); !errors.Is(err, ErrAmbiguousAccount) {
		t.Fatal(err)
	}
	if _, _, err := store.SelectedAccount(ctx); !errors.Is(err, ErrAmbiguousAccount) {
		t.Fatal(err)
	}
	if _, err := store.IssueLocalLogin(ctx, time.Now().Add(time.Hour)); !errors.Is(err, ErrAmbiguousAccount) {
		t.Fatal(err)
	}
	if _, err := store.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"}); !errors.Is(err, ErrAmbiguousAccount) {
		t.Fatal(err)
	}
	view, err := store.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.IssueLocalLogin(ctx, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
}

func TestLoginEnvelopeKeysAreIndependentAndExpire(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()
	token, err := store.IssueLocalLogin(ctx, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	first, err := store.LoginTokenKeys(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	next, err := store.IssueLocalLogin(ctx, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.LoginTokenKeys(ctx, next)
	if err != nil || first == second {
		t.Fatal("shared login keys", err)
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE login_sessions SET expires_ms=0 WHERE token_hash IS NOT NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoginTokenKeys(ctx, token); err == nil {
		t.Fatal("expired login keys returned")
	}
}

func TestLegacyAccountDefaultRemovedWithoutLosingRelations(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "membership.sqlite")
	store, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`DROP INDEX accounts_parent_key_unique`,
		`ALTER TABLE accounts DROP COLUMN parent_key_hex`,
		`ALTER TABLE accounts ADD COLUMN parent_key_hex TEXT NOT NULL DEFAULT '4000000007bad13f'`,
		`CREATE UNIQUE INDEX accounts_parent_key_unique ON accounts(parent_key_hex)`,
		`DELETE FROM schema_migrations WHERE version>=11`,
	} {
		if _, err := store.db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	store.Close()
	store, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	got, selected, err := store.SelectedAccount(ctx)
	if err != nil || got.ParentKeyHex != account.ParentKeyHex || selected.ID != character.ID {
		t.Fatalf("migration lost identity or selection: %+v %+v %v", got, selected, err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO accounts(id,display_name,service_token_hex,created_at,updated_at) VALUES('missing','Missing','0','now','now')`); err == nil {
		t.Fatal("missing membership acquired a default")
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE accounts SET parent_key_hex=NULL WHERE id=?`, account.ID); err == nil {
		t.Fatal("null membership accepted")
	}
}
