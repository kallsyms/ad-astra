package db

import (
	"context"
	"testing"
	"time"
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

func TestBoundInventoryCannotMutateAnotherAccount(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()
	token, err := s.IssueLogin(ctx, "issuer", "second", "Second", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	account, err := s.AuthenticateLogin(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.WithAccount(ctx, account)
	if err != nil {
		t.Fatal(err)
	}
	created, err := view.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	originalView, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	_, original, err := originalView.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	items, err := s.ItemsForCharacter(ctx, original.ID)
	if err != nil || len(items) == 0 {
		t.Fatal(err)
	}
	var item Item
	for _, candidate := range items {
		if candidate.Container == "backpack" && candidate.Bucket == "primary" {
			item = candidate
			break
		}
	}
	if item.ID == "" {
		t.Fatal("missing transferable fixture")
	}
	if _, err := view.ItemByRuntimeKey(ctx, item.RuntimeKeyHex); err == nil {
		t.Fatal("read another account item")
	}
	if err = testInventoryMutation(t, view, APIMutation{Action: "EquipItem", CharacterID: created.Character.ID, ItemKey: item.RuntimeKeyHex}); err == nil {
		t.Fatal("stole another account's item")
	}
	if removed, err := view.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil || removed {
		t.Fatal("deleted another account's item", err)
	}
	if err = view.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: created.Character.ID, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); err == nil {
		t.Fatal("moving an unowned item should fail")
	}
	after, err := s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || after.Container != item.Container {
		t.Fatal("moved another account's item", err)
	}
	if err = testInventoryMutation(t, s, APIMutation{Action: "TransferItem", CharacterID: original.ID, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); err != nil {
		t.Fatal(err)
	}
	visible, err := view.ItemsForCharacter(ctx, created.Character.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range visible {
		if i.OwnerAccountID != account {
			t.Fatal("vault leaked another account")
		}
	}
}
