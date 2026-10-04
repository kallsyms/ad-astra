package db

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestScopedRewardOperationsCannotReadOrMutateForeignCharacter(t *testing.T) {
	ctx := context.Background()
	root := openTestStore(t, ctx)
	defer root.Close()
	owner, character, err := root.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foreign, _ := foreignAccountView(t, root)
	own, err := root.WithAccount(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": owner.ID + "/" + character.ID})
	if err = root.CommitGameState(ctx, "scoped-award", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := ActivityAward{InstanceID: "scoped-award", EventID: "xp", AccountID: owner.ID, CharacterID: character.ID, Progressions: []ActivityProgressionAward{{Slot: 3, Amount: 100}}}
	if _, applied, err := foreign.ApplyActivityAward(ctx, award); err == nil || applied {
		t.Fatal("foreign award accepted", applied, err)
	}
	if _, applied, err := own.ApplyActivityAward(ctx, award); err != nil || !applied {
		t.Fatal("owned award rejected", applied, err)
	}
	if _, found, err := foreign.ActivityAwardReceipt(ctx, award.InstanceID, award.EventID, character.ID); err != nil || found {
		t.Fatal("foreign receipt exposed", found, err)
	}
	if _, found, err := own.ActivityAwardReceipt(ctx, award.InstanceID, award.EventID, character.ID); err != nil || !found {
		t.Fatal("owned receipt missing", found, err)
	}
	if err = foreign.InitializeRewardProgression(ctx, character.ID, RewardProgression{EntryCount: 37, Slot: 17}); err == nil {
		t.Fatal("foreign progression initialization accepted")
	}
	if _, _, err = foreign.ClaimBounty(ctx, owner.ID, character.ID, "6000000000000001", investment.BountyKindInvincible); err == nil {
		t.Fatal("foreign bounty claim accepted")
	}
	if _, err = foreign.DeliverActivityAward(ctx, award.InstanceID, award.EventID, character.ID, nil); err == nil {
		t.Fatal("foreign delivery accepted")
	}
	// Persist independent positive fixtures so filtering is tested against real
	// foreign receipts and pending entries, rather than an empty database.
	_, cid, _, complete := rewardQuest(t, own, 38889)
	if _, _, err = root.ApplyQuestProgress(ctx, complete); err != nil {
		t.Fatal(err)
	}
	if claims, err := own.ListQuestRewardClaims(ctx, cid); err != nil || len(claims) == 0 {
		t.Fatal("owned claims missing", err)
	}
	if claims, err := foreign.ListQuestRewardClaims(ctx, cid); err != nil || len(claims) != 0 {
		t.Fatal("foreign claims exposed", claims, err)
	}
	const pendingKey = "6000000010000001"
	pending := award
	pending.EventID, pending.Progressions = "pending", nil
	pending.DeferItemsUntilReturn = true
	pending.Items = []GrantItemInput{{OwnerAccountID: owner.ID, CharacterID: character.ID, RuntimeKeyHex: pendingKey, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "inventory", StackCount: 1, SelectedRef: &SelectedItemReferenceInput{CharacterID: character.ID, RuntimeKeyHex: pendingKey, RawBAPKind: 0x8e0e, Slot: 310}}}
	if _, applied, err := own.ApplyActivityAward(ctx, pending); err != nil || !applied {
		t.Fatal("owned pending reward rejected", applied, err)
	}
	if awards, err := own.PendingActivityAwards(ctx, character.ID); err != nil || len(awards) != 1 {
		t.Fatal("owned pending rewards missing", awards, err)
	}
	if awards, err := foreign.PendingActivityAwards(ctx, character.ID); err != nil || len(awards) != 0 {
		t.Fatal("foreign pending rewards exposed", awards, err)
	}
}
