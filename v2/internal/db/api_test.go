package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAPITransferAtomicityAndGrantOwnership(t *testing.T) {
	ctx := context.Background()
	root, e := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "api.sqlite"), "none")
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	a, e := root.ResolveShadNetAccount(ctx, "issuer", "alice", "Alice")
	if e != nil {
		t.Fatal(e)
	}
	s, _ := root.WithAccount(ctx, a.ID)
	created, e := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if e != nil {
		t.Fatal(e)
	}
	c := created.Character
	item, e := s.GrantItem(ctx, GrantItemInput{CharacterID: c.ID, PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack"})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "EquipItems", CharacterID: c.ID, ItemKeys: []string{item.RuntimeKeyHex, "600000deadbeef00"}}); e == nil {
		t.Fatal("accepted unknown item")
	}
	i, _ := s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if i.Container != "backpack" {
		t.Fatal("partial equipment transaction persisted")
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); e != nil {
		t.Fatal(e)
	}
	i, _ = s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if i.Container != "vault" {
		t.Fatal("transfer not persisted")
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex}); e == nil {
		t.Fatal("equipped directly from vault")
	}
	if e = s.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex, Amount: 1}); e != nil {
		t.Fatal(e)
	}
	other, e := root.ResolveShadNetAccount(ctx, "issuer", "bob", "Bob")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := root.WithAccount(ctx, other.ID)
	foreign, _ := b.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if _, e = s.GrantItem(ctx, GrantItemInput{CharacterID: foreign.Character.ID, RuntimeKeyHex: item.RuntimeKeyHex, RawBAPKind: 1, Bucket: "primary", Container: "backpack"}); e == nil {
		t.Fatal("foreign grant")
	}
}

func TestMaterialTransferUsesTwentySlots(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "capacity.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "capacity", "owner", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	cid := created.Character.ID
	for index := 0; index < 21; index++ {
		item, err := store.GrantItem(ctx, GrantItemInput{CharacterID: cid, PublicHash: 1738186005, RawBAPKind: 33640, Bucket: "material", Container: "vault", StackCount: 1})
		if err != nil {
			t.Fatal(err)
		}
		err = store.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: cid, ItemKey: item.RuntimeKeyHex, Amount: 1})
		if index < 20 && err != nil {
			t.Fatalf("slot %d rejected: %v", index+1, err)
		}
		if index == 20 {
			if err == nil {
				t.Fatal("twenty-first material accepted")
			}
			after, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
			if err != nil || after.Container != "vault" {
				t.Fatalf("rejected transfer moved item: %+v %v", after, err)
			}
		}
	}
}
