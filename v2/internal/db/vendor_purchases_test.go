package db

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func cryptarchFixture(t *testing.T) (*Store, string, func() Item) {
	t.Helper()
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "cryptarch.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	account, err := root.ResolveRPCNAccount(ctx, "test", "cryptarch", "Cryptarch")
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
	return store, created.Character.ID, func() Item {
		d, _ := investment.APIItemByRawKind(0x87af)
		item, err := store.GrantItem(ctx, GrantItemInput{CharacterID: created.Character.ID, RawBAPKind: int(d.RawKind), PublicHash: int64(d.Hash), Name: d.Name, Bucket: "legs", Container: "backpack", StackCount: 1})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
}

func TestCryptarchExchangeRetriesAndSeparatePurchases(t *testing.T) {
	s, cid, grant := cryptarchFixture(t)
	first, second := grant(), grant()
	ctx := context.Background()
	request := VendorPurchase{CharacterID: cid, Vendor: 17, Sale: 113, HasTimestamp: true, Timestamp: 100}
	receipt, applied, err := s.PurchaseEngram(ctx, "session/1", request)
	if err != nil || !applied || receipt.ConsumedKey != first.RuntimeKeyHex {
		t.Fatal(receipt, applied, err)
	}
	reward, err := s.ItemByRuntimeKey(ctx, receipt.GrantedKey)
	d, _ := investment.APIItemByRawKind(uint16(reward.RawBAPKind))
	if err != nil || d.ItemType != 2 || d.ClassType != 0 || d.TierType != 3 || reward.Bucket != "legs" || reward.RuntimeKeyHex == first.RuntimeKeyHex {
		t.Fatal(reward, err)
	}
	if _, err = s.ItemByRuntimeKey(ctx, first.RuntimeKeyHex); err == nil {
		t.Fatal("consumed engram remains")
	}
	retry, applied, err := s.PurchaseEngram(ctx, "session/1", request)
	if err != nil || applied || retry != receipt {
		t.Fatal(retry, applied, err)
	}
	request.Sale++
	if _, _, err = s.PurchaseEngram(ctx, "session/1", request); err == nil {
		t.Fatal("changed retry accepted")
	}
	request.Sale--
	next, applied, err := s.PurchaseEngram(ctx, "session/2", request)
	if err != nil || !applied || next.ConsumedKey != second.RuntimeKeyHex || next.GrantedKey == receipt.GrantedKey {
		t.Fatal(next, applied, err)
	}
}

func TestCryptarchRejectsUnavailableCostsWithoutMutating(t *testing.T) {
	for _, state := range []string{"locked", "vault", "equipped", "foreign", "malformed-stack"} {
		t.Run(state, func(t *testing.T) {
			s, cid, grant := cryptarchFixture(t)
			item := grant()
			ctx := context.Background()
			var err error
			switch state {
			case "locked":
				_, err = s.db.Exec(`UPDATE items SET locked=1 WHERE id=?`, item.ID)
			case "vault":
				_, err = s.db.Exec(`UPDATE items SET container='vault',character_id=NULL WHERE id=?`, item.ID)
			case "equipped":
				_, err = s.db.Exec(`UPDATE items SET container='equipped' WHERE id=?`, item.ID)
			case "foreign":
				cid = "another-character"
			case "malformed-stack":
				_, err = s.db.Exec(`UPDATE items SET stack_count=2 WHERE id=?`, item.ID)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err = s.PurchaseEngram(ctx, "session/1", VendorPurchase{CharacterID: cid, Vendor: 17, Sale: 113}); err == nil {
				t.Fatal("invalid cost accepted")
			}
			if _, err = s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
				t.Fatal("rejected purchase lost cost", err)
			}
		})
	}
}

func TestCryptarchConcurrentLastEngram(t *testing.T) {
	s, cid, grant := cryptarchFixture(t)
	grant()
	var wg sync.WaitGroup
	results := make(chan bool, 2)
	for _, id := range []string{"session/1", "session/2"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, applied, err := s.PurchaseEngram(context.Background(), id, VendorPurchase{CharacterID: cid, Vendor: 17, Sale: 113})
			results <- err == nil && applied
		}(id)
	}
	wg.Wait()
	close(results)
	successes := 0
	for applied := range results {
		if applied {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("%d successful exchanges for one cost", successes)
	}
}

func TestCryptarchFullBucketExchange(t *testing.T) {
	s, cid, grant := cryptarchFixture(t)
	cost := grant()
	ctx := context.Background()
	// Fill the ordinary carried bucket; one-for-one decryption still fits.
	definition, _ := investment.APIItemByRawKind(0x8149)
	layout, _ := investment.InventoryLayout(definition.BucketHash)
	var count int
	if err := s.db.QueryRow(`SELECT count(*) FROM items WHERE character_id=? AND bucket='legs'`, cid).Scan(&count); err != nil {
		t.Fatal(err)
	}
	for ; count < layout.Capacity; count++ {
		if _, err := s.GrantItem(ctx, GrantItemInput{CharacterID: cid, RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.Hash), Bucket: "legs", Container: "backpack", StackCount: 1}); err != nil {
			t.Fatal(err)
		}
	}
	receipt, applied, err := s.PurchaseEngram(ctx, "full/1", VendorPurchase{CharacterID: cid, Vendor: 17, Sale: 113})
	if err != nil || !applied || receipt.ConsumedKey != cost.RuntimeKeyHex {
		t.Fatal(receipt, applied, err)
	}
}

func TestCryptarchGrantFailureRestoresCost(t *testing.T) {
	s, cid, grant := cryptarchFixture(t)
	cost := grant()
	if _, err := s.db.Exec(`UPDATE runtime_key_high_water SET last_key=? WHERE resource_type=6`, uint64(0x6fffffffffffffff)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.PurchaseEngram(context.Background(), "exhausted/1", VendorPurchase{CharacterID: cid, Vendor: 17, Sale: 113}); err == nil {
		t.Fatal("exhausted allocator accepted purchase")
	}
	if _, err := s.ItemByRuntimeKey(context.Background(), cost.RuntimeKeyHex); err != nil {
		t.Fatal("failed grant lost engram", err)
	}
	var count int
	if err := s.db.QueryRow(`SELECT count(*) FROM vendor_purchases`).Scan(&count); err != nil || count != 0 {
		t.Fatal("failed grant left receipt", count, err)
	}
}

func TestCryptarchUpgradeWithPendingInventoryRepairs(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "upgrade.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a previously deployed database that has not run its legacy
	// inventory repairs and cannot yet contain vendor purchase receipts.
	for _, statement := range []string{`DROP TABLE vendor_purchases`, `DELETE FROM schema_migrations WHERE version>=8`} {
		if _, err = s.db.Exec(statement); err != nil {
			s.Close()
			t.Fatal(err)
		}
	}
	s.Close()
	upgraded, err := openBackendStore(t, ctx, path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	var count int
	if err = upgraded.db.QueryRow(`SELECT count(*) FROM vendor_purchases`).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
