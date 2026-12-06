package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestDebugItemReplacementRejectsCollisionAndForeignOwnerAtomically(t *testing.T) {
	ctx := context.Background()
	store, err := openFixture(ctx, filepath.Join(t.TempDir(), "mutation.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	old := GrantItemInput{OwnerAccountID: "local-account", CharacterID: "titan-light8", RuntimeKeyHex: "6000000000001234", RawBAPKind: 0x954b, Bucket: "materials", Container: "backpack", StackCount: 3}
	next := old
	next.RuntimeKeyHex = "6000000000001235"
	for _, item := range []GrantItemInput{old, next} {
		if _, err = store.GrantItem(ctx, item); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = store.ReplaceDebugItem(ctx, old.CharacterID, old.RuntimeKeyHex, &next); err == nil {
		t.Fatal("occupied replacement accepted")
	}
	unchanged, err := store.ItemByRuntimeKey(ctx, old.RuntimeKeyHex)
	if err != nil || unchanged.StackCount != 3 {
		t.Fatal("failed replacement consumed old item", err)
	}
	next.RuntimeKeyHex = "6000000000001236"
	next.OwnerAccountID = "foreign"
	if _, err = store.ReplaceDebugItem(ctx, old.CharacterID, old.RuntimeKeyHex, &next); err == nil {
		t.Fatal("foreign replacement accepted")
	}
	if _, err = store.ItemByRuntimeKey(ctx, old.RuntimeKeyHex); err != nil {
		t.Fatal("ownership failure consumed old item")
	}
	next.OwnerAccountID = old.OwnerAccountID
	if _, err = store.ReplaceDebugItem(ctx, old.CharacterID, old.RuntimeKeyHex, &next); err != nil {
		t.Fatal(err)
	}
	if _, err = store.ItemByRuntimeKey(ctx, old.RuntimeKeyHex); err == nil {
		t.Fatal("old item still present")
	}
	retry := next
	retry.RuntimeKeyHex = "6000000000001237"
	if _, err = store.ReplaceDebugItem(ctx, old.CharacterID, old.RuntimeKeyHex, &retry); err == nil {
		t.Fatal("duplicate consumed-item replacement accepted")
	}
	if _, err = store.ItemByRuntimeKey(ctx, retry.RuntimeKeyHex); err == nil {
		t.Fatal("duplicate replacement minted item")
	}
}
