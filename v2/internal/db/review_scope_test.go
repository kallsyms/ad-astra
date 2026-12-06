package db

import (
	"context"
	"errors"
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
	if _, err := store.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"}); !errors.Is(err, ErrAmbiguousAccount) {
		t.Fatal(err)
	}

}

func TestLoginEnvelopeKeysAreIndependentAndExpire(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t, ctx)
	defer store.Close()
	token, err := store.IssueLogin(ctx, "test", "42", "Guardian", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	first, err := store.LoginTokenKeys(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	next, err := store.IssueLogin(ctx, "test", "42", "Guardian", time.Now().Add(time.Hour))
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
