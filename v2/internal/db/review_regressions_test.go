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
