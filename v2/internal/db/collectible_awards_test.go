package db

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestConcurrentDiscoveryGrantsOnlyOnce(t *testing.T) {
	ctx := t.Context()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "discovery.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "cosmodrome-patrol"})
	if err := s.CommitGameState(ctx, "patrol", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	flag, _ := investment.DefinitionByPublicHash(0xfb1bae95)
	material, _ := investment.WorldMaterialHash("patrol_world")
	discovery := &DiscoveryAward{Slot: flag.SourceSlot, Group: []int{flag.SourceSlot}, Rewards: [][]StackAward{{{ItemHash: material, Quantity: 1}}}}
	const attempts = 4
	results := make(chan bool, attempts)
	errors := make(chan error, attempts)
	start := make(chan struct{})
	var group sync.WaitGroup
	for i := range attempts {
		group.Go(func() {
			<-start
			_, applied, err := s.ApplyActivityAward(ctx, ActivityAward{InstanceID: "patrol", EventID: fmt.Sprintf("interaction-%d", i), AccountID: a.ID, CharacterID: c.ID, Discovery: discovery})
			results <- applied
			errors <- err
		})
	}
	close(start)
	group.Wait()
	grants := 0
	for range attempts {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
		if <-results {
			grants++
		}
	}
	if grants != 1 {
		t.Fatalf("concurrent discovery granted %d rewards", grants)
	}
	items, err := s.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	quantity := 0
	for _, item := range items {
		if item.PublicHash == int64(material) {
			quantity += item.StackCount
		}
	}
	if quantity != 1 {
		t.Fatalf("concurrent discovery credited %d materials", quantity)
	}
}

func TestCollectibleStacksAndDiscoveryAreAtomicAndCharacterScoped(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "collectibles.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	material, _ := investment.WorldMaterialHash("patrol_world")
	newInstance := func(id, character string) {
		t.Helper()
		state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + character, "activity": "cosmodrome-patrol"})
		if err := s.CommitGameState(ctx, id, 0, state, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	newInstance("patrol", c.ID)
	award := ActivityAward{InstanceID: "patrol", EventID: "node-a", AccountID: a.ID, CharacterID: c.ID, Glimmer: 50, Stacks: []StackAward{{ItemHash: material, Quantity: 199}}}
	if _, applied, err := s.ApplyActivityAward(ctx, award); err != nil || !applied {
		t.Fatalf("initial stack: %v %v", applied, err)
	}
	award.EventID, award.Stacks[0].Quantity = "node-b", 3
	award.Glimmer = 25000
	if _, applied, err := s.ApplyActivityAward(ctx, award); err != nil || !applied {
		t.Fatalf("overflow stack: %v %v", applied, err)
	}
	award.Stacks[0].Quantity = 99
	if receipt, applied, err := s.ApplyActivityAward(ctx, award); err != nil || applied || receipt.Stacks[0].Quantity != 3 {
		t.Fatalf("replay rerolled quantity: %+v %v %v", receipt, applied, err)
	}
	var glimmer int
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, a.ID, 3159615086).Scan(&glimmer); err != nil || glimmer != 25000 {
		t.Fatalf("Glimmer cap after award/retry: %d %v", glimmer, err)
	}
	counts := func(character string) []int {
		t.Helper()
		items, err := s.ItemsForCharacter(ctx, character)
		if err != nil {
			t.Fatal(err)
		}
		var result []int
		for _, item := range items {
			if item.PublicHash == int64(material) {
				result = append(result, item.StackCount)
				ref, err := s.SelectedItemReference(ctx, character, item.RuntimeKeyHex)
				if err != nil || ref.Meta0 == nil || *ref.Meta0 != item.StackCount {
					t.Fatalf("stack reference did not follow balance: %+v %v", ref, err)
				}
			}
		}
		sort.Ints(result)
		return result
	}
	if got := counts(c.ID); len(got) != 2 || got[0] != 2 || got[1] != 200 {
		t.Fatal("incorrect merged stacks", got)
	}
	first, _ := investment.DefinitionByPublicHash(0xfb1bae96)
	second, _ := investment.DefinitionByPublicHash(0xfb1bae97)
	discovery := &DiscoveryAward{Slot: first.SourceSlot, Group: []int{first.SourceSlot, second.SourceSlot}, Rewards: [][]StackAward{{{ItemHash: material, Quantity: 1}}, {{ItemHash: material, Quantity: 2}}}}
	gold := ActivityAward{InstanceID: "patrol", EventID: "gold-a", AccountID: a.ID, CharacterID: c.ID, Discovery: discovery}
	if _, applied, err := s.ApplyActivityAward(ctx, gold); err != nil || !applied {
		t.Fatalf("discovery: %v %v", applied, err)
	}
	newInstance("reconnect", c.ID)
	gold.InstanceID, gold.EventID = "reconnect", "new-serial"
	if _, applied, err := s.ApplyActivityAward(ctx, gold); err != nil || applied {
		t.Fatalf("discovery regranted in new launch: %v %v", applied, err)
	}
	discovery.Slot = second.SourceSlot
	gold.EventID = "gold-b"
	if receipt, applied, err := s.ApplyActivityAward(ctx, gold); err != nil || !applied || receipt.Stacks[0].Quantity != 2 {
		t.Fatalf("discovery sequence ignored history: %+v %v %v", receipt, applied, err)
	}
	if got := counts(c.ID); len(got) != 2 || got[0] != 5 || got[1] != 200 {
		t.Fatal("discovery balances", got)
	}
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: a.ID, Class: "warlock"})
	if err != nil {
		t.Fatal(err)
	}
	newInstance("second-character", created.Character.ID)
	gold.InstanceID, gold.CharacterID, gold.EventID = "second-character", created.Character.ID, "gold-b"
	if receipt, applied, err := s.ApplyActivityAward(ctx, gold); err != nil || !applied || receipt.Stacks[0].Quantity != 1 {
		t.Fatalf("second character inherited discovery: %+v %v %v", receipt, applied, err)
	}
	// A failed item definition must roll back both the history flag and earlier
	// item mutations, leaving the same discovery available for a later retry.
	discovery.Slot = first.SourceSlot
	discovery.Rewards[1] = []StackAward{{ItemHash: material, Quantity: 7}, {ItemHash: 0, Quantity: 1}}
	gold.EventID = "invalid-reward"
	if _, _, err := s.ApplyActivityAward(ctx, gold); err == nil {
		t.Fatal("invalid item awarded")
	}
	if got := counts(created.Character.ID); len(got) != 1 || got[0] != 1 {
		t.Fatal("failed discovery leaked inventory", got)
	}
	updated, err := s.Character(ctx, created.Character.ID)
	if err != nil {
		t.Fatal(err)
	}
	history, err := investment.StoredCharacterHistory(updated.ProgressionJSON)
	if err != nil || history[first.SourceSlot] == investment.HistoryTrue {
		t.Fatal("failed discovery marked collected", err)
	}
	discovery.Rewards[1] = []StackAward{{ItemHash: material, Quantity: 2}}
	if _, applied, err := s.ApplyActivityAward(ctx, gold); err != nil || !applied {
		t.Fatalf("failed discovery could not retry: %v %v", applied, err)
	}
	// Imported discovery is authoritative even when this server has never
	// granted that chest. A legacy override has the same projection precedence.
	third, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: a.ID, Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	profile := map[string]any{"unlock_flags": map[int]uint8{first.SourceSlot: investment.LegacyHistoryTrue}}
	raw, _ := json.Marshal(profile)
	if _, err := s.db.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(raw), third.Character.ID); err != nil {
		t.Fatal(err)
	}
	newInstance("imported", third.Character.ID)
	gold.InstanceID, gold.CharacterID = "imported", third.Character.ID
	if _, applied, err := s.ApplyActivityAward(ctx, gold); err != nil || applied {
		t.Fatalf("imported discovery granted again: %v %v", applied, err)
	}
	if got := counts(third.Character.ID); len(got) != 0 {
		t.Fatal("imported discovery added inventory", got)
	}
	// Imported balances above the cap must not lose money when opening a chest.
	if _, err := s.db.ExecContext(ctx, `UPDATE account_currencies SET value=30000 WHERE account_id=? AND public_hash=?`, a.ID, 3159615086); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ApplyActivityAward(ctx, ActivityAward{InstanceID: "patrol", EventID: "glimmer-only", AccountID: a.ID, CharacterID: c.ID, Glimmer: 50}); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, a.ID, 3159615086).Scan(&glimmer); err != nil || glimmer != 30000 {
		t.Fatalf("award reduced imported balance: %d %v", glimmer, err)
	}
}
