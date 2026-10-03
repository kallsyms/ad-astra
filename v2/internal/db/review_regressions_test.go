package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAutomaticItemKeySkipsRetiredQuest(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "keys.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	account, cid, key, completion := rewardQuest(t, s, 38889)
	if _, _, err = s.ApplyQuestProgress(ctx, completion); err != nil {
		t.Fatal(err)
	}
	// A player may delete the successor, leaving the redeemed key above every
	// live item. It must remain retired for all subsequent allocations.
	claims, err := s.ListQuestRewardClaims(ctx, cid)
	if err != nil || len(claims) != 1 {
		t.Fatalf("claims: %v %v", claims, err)
	}
	if _, err = s.DeleteItemByRuntimeKey(ctx, claims[0].SuccessorKey); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		item, err := s.GrantItem(ctx, GrantItemInput{OwnerAccountID: account, CharacterID: cid, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1})
		if err != nil {
			t.Fatal(err)
		}
		if item.RuntimeKeyHex <= key {
			t.Fatalf("allocated retired or older identity %s", item.RuntimeKeyHex)
		}
	}
}

func TestResearchEquipMovesEquipmentAndReferencesTogether(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "equip.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, first, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: a.ID, Class: "warlock"})
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019d4484597"
	if err = s.EquipItem(ctx, second.Character.ID, key, "helmet"); err == nil {
		t.Fatal("bucket rewrite accepted")
	}
	original, err := s.ItemByRuntimeKey(ctx, key)
	if err != nil || original.CharacterID != first.ID || original.Bucket != "primary" {
		t.Fatalf("failed equip mutated item: %+v %v", original, err)
	}
	if err = s.EquipItem(ctx, second.Character.ID, key, "primary"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM character_equipment WHERE item_id=? AND character_id=?`, original.ID, second.Character.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("destination equipment: %d %v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM character_equipment WHERE item_id=? AND character_id<>?`, original.ID, second.Character.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("stale equipment: %d %v", count, err)
	}
	if _, err = s.SelectedItemReference(ctx, first.ID, key); err == nil {
		t.Fatal("old character retained reference")
	}
	if _, err = s.SelectedItemReference(ctx, second.Character.ID, key); err != nil {
		t.Fatal("destination missing reference", err)
	}
}

func TestLegacyMembershipRepairIsUniqueAndStable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "accounts.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	makeGameStoreUnversioned(t, s)
	// Recreate a database from before the identity constraint existed.
	if _, err = s.db.ExecContext(ctx, `DROP INDEX accounts_parent_key_unique`); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"legacy-a", "legacy-b"} {
		if _, err = s.db.ExecContext(ctx, `INSERT INTO accounts SELECT ?,?,parent_key_hex,NULL,service_token_hex,created_at,updated_at FROM accounts WHERE id='local-account'`, id, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.db.ExecContext(ctx, `ALTER TABLE accounts DROP COLUMN parent_key_hex`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := s.ListAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{}
	for _, a := range accounts {
		if keys[a.ParentKeyHex] != "" {
			t.Fatal("ambiguous membership", a.ParentKeyHex)
		}
		keys[a.ParentKeyHex] = a.ID
		if a.ID == "local-account" && a.ParentKeyHex != "4000000007bad13f" {
			t.Fatal("changed demo membership")
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE accounts SET parent_key_hex='4000000007bad13f' WHERE id='legacy-a'`); err == nil {
		t.Fatal("duplicate membership accepted")
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for key, account := range keys {
		a, err := s.Account(ctx, account)
		if err != nil || a.ParentKeyHex != key {
			t.Fatalf("identity changed after reopen: %+v %v", a, err)
		}
	}
}
