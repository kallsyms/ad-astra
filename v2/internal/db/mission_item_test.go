package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMissionWeaponGrantIsAtomicAndIdempotent(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "intro.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	item := GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: "60000019d4579372", PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Name: "KHVOSTOV 7G-02", Bucket: "primary", PowerLevel: 5, StackCount: 1}
	for i := 0; i < 2; i++ {
		created, err := s.GrantMissionWeaponOnce(ctx, item)
		if err != nil {
			t.Fatal(err)
		}
		if created != (i == 0) {
			t.Fatal("wrong dedupe result")
		}
	}
	var count int
	if err := s.DB().QueryRowContext(ctx, `SELECT count(*) FROM character_equipment e JOIN items i ON i.id=e.item_id WHERE e.character_id=? AND e.bucket='primary' AND i.container='equipped'`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("equipment=%d err=%v", count, err)
	}
	items, err := s.ItemsForCharacter(ctx, c.ID)
	if err != nil || len(items) != 14 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	if removed, err := s.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil || !removed {
		t.Fatal(removed, err)
	}
	if created, err := s.GrantMissionWeaponOnce(ctx, item); err != nil || created {
		t.Fatal("retry resurrected dismantled weapon", created, err)
	}
	// The foreign-key failure must leave neither the item nor equipment behind.
	item.CharacterID = "missing"
	item.RuntimeKeyHex = "60000019d4579373"
	if _, err := s.GrantMissionWeaponOnce(ctx, item); err == nil {
		t.Fatal("invalid owner accepted")
	}
	if err := s.DB().QueryRowContext(ctx, `SELECT count(*) FROM items`).Scan(&count); err != nil || count != 13 {
		t.Fatalf("rollback count=%d err=%v", count, err)
	}
}
