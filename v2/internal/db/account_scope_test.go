package db

import (
	"context"
	"testing"
)

func TestAccountViewsSelectIndependently(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()
	_, err := s.db.ExecContext(ctx, `INSERT INTO accounts SELECT 'second','Second','4000000007bad140',NULL,service_token_hex,created_at,updated_at FROM accounts WHERE id='local-account'`)
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.WithAccount(ctx, "second")
	if err != nil {
		t.Fatal(err)
	}
	created, err := second.CreateCharacter(ctx, CreateCharacterInput{Class: "titan", Race: "exo", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	a, c, err := first.SelectedAccount(ctx)
	if err != nil || a.ID != "local-account" || c.ID != "titan-light8" {
		t.Fatal(a, c, err)
	}
	a, c, err = second.SelectedAccount(ctx)
	if err != nil || a.ID != "second" || c.ID != created.Character.ID {
		t.Fatal(a, c, err)
	}
	if err := first.SelectCharacter(ctx, c.ID); err == nil {
		t.Fatal("selected another account's character")
	}
	for _, view := range []*Store{first, second} {
		a, _, _ := view.SelectedAccount(ctx)
		chars, err := view.ListCharacters(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range chars {
			if c.AccountID != a.ID {
				t.Fatal("roster leaked across views")
			}
		}
		items, err := view.ListItems(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range items {
			if item.OwnerAccountID != a.ID {
				t.Fatal("inventory leaked across views")
			}
		}
	}
	if _, err := s.WithAccount(ctx, "missing"); err == nil {
		t.Fatal("missing account accepted")
	}
}
