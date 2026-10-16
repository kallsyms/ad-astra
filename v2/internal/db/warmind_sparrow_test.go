package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestWarmindSparrowAtomicOnceAndExistingVehicle(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(map[bool]string{false: "new", true: "existing"}[existing], func(t *testing.T) {
			ctx := context.Background()
			s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "sparrow.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			a, c, err := s.SelectedAccount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			def, _ := investment.APIItemByRawKind(0x8dc9)
			bucket := investment.BucketName(def.BucketHash)
			if existing {
				_, err = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: "60010000000abcde", RawBAPKind: 0x8dc9, PublicHash: int64(def.Hash), Name: def.Name, Bucket: bucket, Container: "backpack", StackCount: 1})
				if err != nil {
					t.Fatal(err)
				}
				if err = testInventoryMutation(t, s, APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: "60010000000abcde"}); err != nil {
					t.Fatal(err)
				}
			}
			for _, kind := range []string{"restoration", "warmind"} {
				state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": kind})
				if err = s.CommitGameState(ctx, kind, 0, state, []byte(`{}`)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err = s.GrantWarmindSparrow(ctx, "restoration", a.ID, c.ID); err == nil {
				t.Fatal("wrong mission accepted")
			}
			for n := 0; n < 2; n++ {
				applied, err := s.GrantWarmindSparrow(ctx, "warmind", a.ID, c.ID)
				if err != nil || applied != (n == 0) {
					t.Fatalf("grant%d %v %v", n, applied, err)
				}
			}
			var count int
			var key string
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND bucket=?`, c.ID, bucket).Scan(&count); err != nil || count != 1 {
				t.Fatal(count, err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT item_id FROM character_equipment WHERE character_id=? AND bucket=?`, c.ID, bucket).Scan(&key); err != nil {
				t.Fatal(err)
			}
			if existing && key != "60010000000abcde" {
				t.Fatal("existing vehicle replaced")
			}
			receipt, found, err := s.ActivityAwardReceipt(ctx, "warmind", "sparrow-link", c.ID)
			if err != nil || !found {
				t.Fatal(found, err)
			}
			if len(receipt.Items) != map[bool]int{false: 1, true: 0}[existing] {
				t.Fatal("wrong receipt items")
			}
			c, err = s.Character(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			var p struct {
				History []uint8 `json:"native_history"`
			}
			if err = json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
				t.Fatal(err)
			}
			for _, slot := range []int{530, 613, 617, 708} {
				if p.History[slot] != investment.HistoryTrue {
					t.Errorf("history%d", slot)
				}
			}
			if _, err = s.DeleteItemByRuntimeKey(ctx, key); err != nil {
				t.Fatal(err)
			}
			state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "warmind"})
			if err = s.CommitGameState(ctx, "replay", 0, state, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			if applied, err := s.GrantWarmindSparrow(ctx, "replay", a.ID, c.ID); err != nil || applied {
				t.Fatal("resurrected Sparrow", err)
			}
		})
	}
}
