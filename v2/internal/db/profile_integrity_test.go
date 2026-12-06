package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestIndependentUnlockEditsPreserveOtherSlotsAndMetadata(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "flags.sqlite")
	first, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	const cid = "titan-light8"
	const metadata = `{"instanceId":18446744073709551615,"nested":[9007199254740993]}`
	if _, err = first.UpdateCharacterProgression(ctx, cid, map[string]any{"metadata": json.RawMessage(metadata)}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	failures := make(chan error, 8)
	for slot := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			value := uint8(slot)
			_, _, err := []*Store{first, second}[slot%2].UpdateCharacterUnlockFlag(ctx, cid, slot, &value)
			failures <- err
		}()
	}
	close(start)
	wg.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	c, err := first.UpdateCharacterProgression(ctx, cid, map[string]any{"guardian_intro": false})
	if err != nil {
		t.Fatal(err)
	}
	flags, err := investment.CharacterUnlockFlags(c.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	for slot := range 8 {
		if value, exists := flags[slot]; !exists || value != uint8(slot) {
			t.Fatalf("slot %d lost its independent edit: %v", slot, flags)
		}
	}
	var raw map[string]json.RawMessage
	if err = json.Unmarshal([]byte(c.ProgressionJSON), &raw); err != nil || string(raw["metadata"]) != metadata {
		t.Fatalf("unrelated metadata changed: %s %v", raw["metadata"], err)
	}
	cleared, old, err := second.UpdateCharacterUnlockFlag(ctx, cid, 3, nil)
	if err != nil || old == nil || *old != 3 {
		t.Fatal(old, err)
	}
	flags, err = investment.CharacterUnlockFlags(cleared.ProgressionJSON)
	if _, exists := flags[3]; err != nil || exists || flags[7] != 7 {
		t.Fatal("clear changed another override", flags, err)
	}
}

func TestRegrantRelocationReconcilesBothCharacters(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()
	a, first, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: a.ID, Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019d4484597"
	if err = testInventoryMutation(t, s, APIMutation{Action: "EquipItem", CharacterID: first.ID, ItemKey: key}); err != nil {
		t.Fatal(err)
	}
	item, err := s.ItemByRuntimeKey(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	input := GrantItemInput{OwnerAccountID: a.ID, CharacterID: second.Character.ID, RuntimeKeyHex: key, RawBAPKind: item.RawBAPKind, PublicHash: item.PublicHash, Bucket: item.Bucket, Container: "backpack", StackCount: item.StackCount}
	var order int
	for attempt := range 2 {
		if _, err = s.GrantItem(ctx, input); err != nil {
			t.Fatal(err)
		}
		var equipped int
		if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM character_equipment WHERE item_id=?`, item.ID).Scan(&equipped); err != nil || equipped != 0 {
			t.Fatal("regrant left equipment pointing at a backpack item", equipped, err)
		}
		if _, err := s.SelectedItemReference(ctx, first.ID, key); err == nil {
			t.Fatal("previous character retained selected reference")
		}
		ref, err := s.SelectedItemReference(ctx, second.Character.ID, key)
		if err != nil || ref.ItemOrder == nil {
			t.Fatal(ref, err)
		}
		if attempt == 0 {
			order = *ref.ItemOrder
		} else if *ref.ItemOrder != order {
			t.Fatal("idempotent regrant changed acquisition order")
		}
	}
	input.CharacterID, input.Container = first.ID, "equipped"
	if _, err = s.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	var equipped int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM character_equipment WHERE character_id=? AND item_id=?`, first.ID, item.ID).Scan(&equipped); err != nil || equipped != 1 {
		t.Fatal("equipped regrant lost its bucket index", equipped, err)
	}
	if _, err = s.SelectedItemReference(ctx, second.Character.ID, key); err == nil {
		t.Fatal("equipped regrant left previous character membership")
	}
}
