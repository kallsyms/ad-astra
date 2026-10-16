package db

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
)

func TestInventoryOrderSurvivesRebuildDeletionAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "inventory.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	cid := "titan-light8"
	order := 1200
	input := GrantItemInput{OwnerAccountID: "local-account", CharacterID: cid, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1,
		SelectedRef: &SelectedItemReferenceInput{Slot: 95, ItemOrder: &order}}
	item, err := s.GrantItem(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	assertNext := func(want int) {
		t.Helper()
		if got, err := s.NextItemOrder(ctx, cid); err != nil || got != want {
			t.Fatalf("next order = %d, %v; want %d", got, err, want)
		}
	}
	assertNext(1201)
	// An ordinary same-character equip rebuilds membership without reacquiring.
	if err := testInventoryMutation(t, s, APIMutation{Action: "EquipItem", CharacterID: cid, ItemKey: item.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	assertNext(1201)
	input.RuntimeKeyHex, input.SelectedRef, input.StackCount = item.RuntimeKeyHex, nil, 2
	if _, err := s.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	ref, err := s.SelectedItemReference(ctx, cid, item.RuntimeKeyHex)
	if err != nil || ref.ItemOrder == nil || *ref.ItemOrder != 1201 {
		t.Fatalf("stack growth didn't touch order: %+v %v", ref, err)
	}
	assertNext(1202)
	// Replaying the same absolute state is not a second stack acquisition.
	if _, err := s.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	assertNext(1202)
	items, err := s.ItemsForCharacter(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if _, err := s.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	assertNext(1202)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	assertNext(1202)
	input.RuntimeKeyHex, input.StackCount = "", 1
	item, err = s.GrantItem(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	ref, err = s.SelectedItemReference(ctx, cid, item.RuntimeKeyHex)
	if err != nil || ref.ItemOrder == nil || *ref.ItemOrder != 1202 {
		t.Fatalf("reopened inventory reused order: %+v %v", ref, err)
	}
	assertNext(1203)
}

func TestInventoryOrderExplicitReferenceRetryAndStackGrowth(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "inventory.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cid := "titan-light8"
	before, err := s.NextItemOrder(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	initialCount := 1
	input := GrantItemInput{OwnerAccountID: "local-account", CharacterID: cid,
		RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1,
		SelectedRef: &SelectedItemReferenceInput{Slot: 95, Meta0: &initialCount}}
	for _, trial := range []struct{ count, order int }{{1, before}, {1, before}, {2, before + 1}, {2, before + 1}, {1, before + 1}} {
		input.StackCount = trial.count
		item, err := s.GrantItem(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		input.RuntimeKeyHex = item.RuntimeKeyHex
		ref, err := s.SelectedItemReference(ctx, cid, item.RuntimeKeyHex)
		if err != nil || ref.ItemOrder == nil || *ref.ItemOrder != trial.order || ref.NextItemOrder != trial.order+1 || ref.Meta0 == nil || *ref.Meta0 != trial.count {
			t.Fatalf("count %d: reference = %+v, error %v; want order %d", trial.count, ref, err, trial.order)
		}
	}
	// A stale caller cannot evict another item's order by naming its slot.
	originalKey := input.RuntimeKeyHex
	input.RuntimeKeyHex = ""
	if _, err := s.GrantItem(ctx, input); err == nil {
		t.Fatal("occupied reference slot was silently displaced")
	}
	ref, err := s.SelectedItemReference(ctx, cid, originalKey)
	if err != nil || ref.ItemOrder == nil || *ref.ItemOrder != before+1 || ref.NextItemOrder != before+2 {
		t.Fatalf("slot collision changed existing order or counter: %+v, %v", ref, err)
	}

}

func TestInventoryOrderConcurrentGrantsAndRollback(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "inventory.sqlite")
	a, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	cid := "titan-light8"
	before, err := a.NextItemOrder(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	const workers = 4
	var wg sync.WaitGroup
	items := make(chan Item, workers)
	failures := make(chan error, workers)
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := []*Store{a, b}[i%2]
			item, err := s.GrantItem(ctx, GrantItemInput{OwnerAccountID: "local-account", CharacterID: cid, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1})
			if err != nil {
				failures <- err
				return
			}
			items <- item
		}()
	}
	wg.Wait()
	close(items)
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for item := range items {
		ref, err := a.SelectedItemReference(ctx, cid, item.RuntimeKeyHex)
		if err != nil || ref.ItemOrder == nil {
			t.Fatalf("missing reference: %+v %v", ref, err)
		}
		order := *ref.ItemOrder
		if seen[order] || order < before || order >= before+workers {
			t.Fatalf("invalid allocated order %d", order)
		}
		seen[order] = true
	}
	if len(seen) != workers {
		t.Fatalf("only %d committed orders", len(seen))
	}
	// Fail after taking an order, proving transaction rollback returns it.
	err = retryWrite(ctx, func(ctx context.Context) error {
		tx, err := a.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err = allocateItemOrderTx(ctx, tx, cid); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if next, err := a.NextItemOrder(ctx, cid); err != nil || next != before+workers {
		t.Fatalf("rolled-back allocation changed counter: %d %v", next, err)
	}
	// Imported high-water at the representable limit must fail closed, not wrap.
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := observeItemOrderTx(ctx, tx, cid, maxItemOrder); err != nil {
		t.Fatal(err)
	}
	if _, err := allocateItemOrderTx(ctx, tx, cid); err == nil {
		t.Fatal("exhausted inventory counter wrapped")
	}
}

func TestInventoryOrderMigrationRecoversHeadersEntriesAndReceipts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	cid := "titan-light8"
	// Emulate the previous schema, including a consumed item whose only
	// surviving order is in its immutable reward receipt.
	for _, statement := range []string{
		`UPDATE selected_item_references SET selected_count=1200,meta1=1300 WHERE character_id='titan-light8'`,
		`INSERT INTO bounty_claims(character_id,runtime_key_hex,receipt_json) VALUES('titan-light8','600000000000feed','{"selected_count":1700}')`,
		`DROP TABLE character_inventory_state`,
		`DELETE FROM schema_migrations WHERE version>=9`,
	} {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			s.Close()
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if next, err := s.NextItemOrder(ctx, cid); err != nil || next != 1700 {
		t.Fatalf("migration next order=%d %v", next, err)
	}
	refs, err := s.ListSelectedItemReferences(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range refs {
		if ref.NextItemOrder != 1700 || ref.ItemOrder == nil || *ref.ItemOrder != 1300 {
			t.Fatalf("migration changed explicit order or retained stale header: %+v", ref)
		}
	}
	// Copying an empty inventory must retain its allocation boundary too.
	items, err := s.ItemsForCharacter(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if _, err := s.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	dest, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "copy.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer dest.Close()
	if _, err := s.CopyTo(ctx, dest); err != nil {
		t.Fatal(err)
	}
	if next, err := dest.NextItemOrder(ctx, cid); err != nil || next != 1700 {
		t.Fatalf("copy lost empty inventory counter: %d %v", next, err)
	}
}
