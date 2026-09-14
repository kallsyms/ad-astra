package db

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
)

func TestBountyClaimAtomicOwnedCompleteAndDurable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "bounties.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	key := "60000019f0001234"
	_, err = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x96fe, Bucket: "bounty", Container: "inventory", SelectedRef: &SelectedItemReferenceInput{Slot: 256, SelectedCount: 294}})
	if err != nil {
		t.Fatal(err)
	}
	mutation := change(c.ID, key, "init", "set", QuestObjectiveChange{1730759188, 29})
	if _, _, err = s.ApplyQuestProgress(ctx, mutation); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.ClaimBounty(ctx, a.ID, c.ID, key, 0x96fe); err == nil {
		t.Fatal("redeemed incomplete bounty")
	}
	mutation = change(c.ID, key, "kill", "increment", QuestObjectiveChange{1730759188, 1})
	if _, _, err = s.ApplyQuestProgress(ctx, mutation); err != nil {
		t.Fatal(err)
	}
	if err = s.InitializeRewardProgression(ctx, c.ID, RewardProgression{37, 3, [3]int32{351, 4351, 12970}}); err != nil {
		t.Fatal(err)
	}
	// Missing the second reward must roll back the first reward as well.
	if _, _, err = s.ClaimBounty(ctx, a.ID, c.ID, key, 0x96fe); err == nil {
		t.Fatal("redeemed without all reward baselines")
	}
	ps, _ := s.ListRewardProgressions(ctx, c.ID)
	if ps[0].Values[0] != 351 {
		t.Fatal("partial reward committed")
	}
	if _, err = s.ItemByRuntimeKey(ctx, key); err != nil {
		t.Fatal("failed claim removed item")
	}
	if err = s.InitializeRewardProgression(ctx, c.ID, RewardProgression{37, 17, [3]int32{65, 65, 65}}); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.ClaimBounty(ctx, "other-account", c.ID, key, 0x96fe); err == nil {
		t.Fatal("wrong owner accepted")
	}
	if _, _, err = s.ClaimBounty(ctx, a.ID, c.ID, key, 0x96f3); err == nil {
		t.Fatal("wrong kind accepted")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	applied := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, ok, e := s.ClaimBounty(ctx, a.ID, c.ID, key, 0x96fe)
			if e != nil {
				t.Error(e)
			}
			if ok {
				mu.Lock()
				applied++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if applied != 1 {
		t.Fatalf("committed %d claims", applied)
	}
	if _, err = s.ItemByRuntimeKey(ctx, key); err == nil {
		t.Fatal("bounty remains")
	}
	progress, _ := s.ListQuestProgress(ctx, c.ID)
	if len(progress) != 0 {
		t.Fatal("objective rows remain")
	}
	ps, _ = s.ListRewardProgressions(ctx, c.ID)
	if ps[0].Values != [3]int32{2851, 6851, 15470} || ps[1].Values != [3]int32{115, 115, 115} {
		t.Fatalf("rewards %+v", ps)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	claim, ok, err := s.ClaimBounty(ctx, a.ID, c.ID, key, 0x96fe)
	if err != nil || ok || claim.Slot != 256 {
		t.Fatalf("restart claim %+v %v %v", claim, ok, err)
	}
	if _, _, err = s.ClaimBounty(ctx, a.ID, c.ID, "60000019f0005555", 0x96fe); err == nil {
		t.Fatal("unknown key accepted")
	}
	if _, err = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x96fe, Bucket: "bounty", Container: "inventory"}); err == nil {
		t.Fatal("reused retired key")
	}
	next, err := s.NextItemRuntimeKey(ctx)
	if err != nil || next != "60000019f0001235" {
		t.Fatalf("allocator forgot deleted key: %s %v", next, err)
	}
}
