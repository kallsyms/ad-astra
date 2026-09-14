package db

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/investment"
)

func TestStarterBucketsMatchDefinitions(t *testing.T) {
	for _, class := range []string{"titan", "hunter", "warlock"} {
		for _, item := range starterLoadoutForClass(class) {
			d, ok := investment.APIItemByRawKind(uint16(item.RawBAPKind))
			if !ok {
				t.Fatalf("unknown starter %04x", item.RawBAPKind)
			}
			bucket := item.Bucket
			if bucket == "class_ability" {
				bucket = "subclass"
			}
			if d.BucketHash != investment.BucketHashes[bucket] {
				t.Fatalf("%s %s kind%04x belongs in %s", class, item.Bucket, item.RawBAPKind, investment.BucketName(d.BucketHash))
			}
		}
	}
}

func TestLegacyStarterBucketRepairOnReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	s, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "warlock", Race: "human", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	legacy := map[string]string{"emblem": "ship", "shader": "emblem", "emote": "shader", "quest": "emote"}
	keys := map[string]string{}
	for _, item := range created.Items {
		old, ok := legacy[item.Bucket]
		if !ok {
			continue
		}
		keys[item.Bucket] = item.RuntimeKeyHex
		if _, err = s.DB().ExecContext(ctx, `DELETE FROM character_equipment WHERE item_id=?`, item.ID); err != nil {
			t.Fatal(err)
		}
		container := "inventory"
		if item.Bucket == "emblem" || item.Bucket == "shader" {
			container = "equipped"
		}
		if _, err = s.DB().ExecContext(ctx, `UPDATE items SET bucket=?,container=? WHERE id=?`, old, container, item.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 { // Startup repair is idempotent, including equipment references.
		s, err = openBackendStore(t, ctx, path, "none")
		if err != nil {
			t.Fatal(err)
		}
		for bucket, key := range keys {
			item, err := s.ItemByRuntimeKey(ctx, key)
			if err != nil {
				t.Fatal(err)
			}
			if item.Bucket != bucket || item.CharacterID != created.Character.ID {
				t.Fatalf("repaired item=%+v", item)
			}
			var n int
			if err = s.DB().QueryRowContext(ctx, `SELECT count(*) FROM character_equipment WHERE item_id=? AND bucket=?`, item.ID, bucket).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if (item.Container == "equipped") != (n == 1) {
				t.Fatalf("equipment reference for %s: %d", bucket, n)
			}
		}
		items, err := s.ListItems(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != len(created.Items) {
			t.Fatal("repair granted or removed items")
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStarterRepairPreservesOtherProfilesAndLaterEquipment(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "db.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan", Race: "exo", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	c := created.Character
	legacy, err := s.GrantItem(ctx, GrantItemInput{OwnerAccountID: c.AccountID, CharacterID: c.ID, RuntimeKeyHex: "6001000000100000", RawBAPKind: 0x833d, Bucket: "ship", Container: "equipped", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.repairLegacyStarterBuckets(ctx); err != nil {
		t.Fatal(err)
	}
	item, err := s.ItemByRuntimeKey(ctx, legacy.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if item.Bucket != "emblem" || item.Container != "inventory" {
		t.Fatal("repair displaced existing valid emblem")
	}
	if _, err = s.DB().ExecContext(ctx, `UPDATE characters SET progression_json='{}' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB().ExecContext(ctx, `UPDATE items SET bucket='ship' WHERE id=?`, item.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.repairLegacyStarterBuckets(ctx); err != nil {
		t.Fatal(err)
	}
	item, err = s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if item.Bucket != "ship" {
		t.Fatal("repair touched unrelated profile")
	}
}
