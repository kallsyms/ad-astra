package db

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestNewAccountStartsEmptyAndPreservesBungieImport(t *testing.T) {
	for _, seed := range []string{"", "none", "tower-solo-gold"} {
		t.Run("seed="+seed, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "new-account.sqlite")
			root, err := openBackendStore(t, ctx, path, seed)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if seed != "tower-solo-gold" {
				accounts, err := root.ListAccounts(ctx)
				if err != nil || len(accounts) != 0 {
					t.Fatalf("default created accounts: %v %v", accounts, err)
				}
				chars, err := root.ListCharacters(ctx)
				if err != nil || len(chars) != 0 {
					t.Fatalf("default created characters: %v %v", chars, err)
				}
			}
			login := func(user string) *Store {
				t.Helper()
				// Deliberately match the demo's display name: names must not claim it.
				token, err := root.IssueLogin(ctx, "issuer", user, "User_1", time.Now().Add(time.Hour))
				if err != nil {
					t.Fatal(err)
				}
				id, err := root.AuthenticateLogin(ctx, token)
				if err != nil {
					t.Fatal(err)
				}
				view, err := root.WithAccount(ctx, id)
				if err != nil {
					t.Fatal(err)
				}
				return view
			}
			assertEmpty := func(view *Store) {
				t.Helper()
				account, err := view.EnsureDefaultAccount(ctx)
				if err != nil || account.ID == "local-account" || account.SelectedCharacterID != "" {
					t.Fatalf("unexpected assignment: %+v %v", account, err)
				}
				chars, err := view.ListCharacters(ctx)
				if err != nil || len(chars) != 0 {
					t.Fatalf("new account characters: %v %v", chars, err)
				}
				items, err := view.ListItems(ctx)
				if err != nil || len(items) != 0 {
					t.Fatalf("new account items: %v %v", items, err)
				}
			}
			first := login("first")
			assertEmpty(first)
			assertEmpty(login("first"))
			imported, err := first.ImportBungieCharacter(ctx, accountImportSnapshot(t))
			if err != nil {
				t.Fatal(err)
			}
			root.Close()
			root, err = openBackendStore(t, ctx, path, "")
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			chars, err := login("first").ListCharacters(ctx)
			if err != nil || len(chars) != 1 || chars[0].ID != imported.CharacterID {
				t.Fatalf("login lost or added to import: %v %v", chars, err)
			}
			assertEmpty(login("second"))
		})
	}
}

func TestUnknownSeedRejected(t *testing.T) {
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "bad-seed.sqlite"), "non")
	if err == nil {
		s.Close()
		t.Fatal("misspelled seed silently created demo data")
	}
}
