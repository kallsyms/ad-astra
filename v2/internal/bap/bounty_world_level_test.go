package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestNativeBountyClaimPublishesCurrentWorldRankAfterFailedWrite(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	for _, progression := range investment.CharacterXPProgressions() {
		if err := store.InitializeRewardProgression(ctx, character.ID, db.RewardProgression{
			EntryCount: len(investment.ProgressionDefinitions()), Slot: progression.Slot,
			Values: [3]int32{9000, 9000, 9000},
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.DB().ExecContext(ctx, `UPDATE characters SET level=3 WHERE id=?`, character.ID); err != nil {
		t.Fatal(err)
	}
	character.Level = 3
	const bountyKey = "6001ff000000096f"
	definition, _ := investment.QuestByRawKind(investment.BountyKindInvincible)
	if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID,
		RuntimeKeyHex: bountyKey, RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.PublicHash),
		Bucket: "bounty", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: character.ID,
		RuntimeKeyHex: bountyKey, EventID: "explicit-completed-bounty", Mode: "set",
		Objectives: []db.QuestObjectiveChange{{Hash: definition.Objectives[0].Hash, Value: 30}}}); err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "bounty-rank", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	publishInitialMissionLevelForTest(t, main, account, character)
	request, _ := hex.DecodeString("0192b000000cebebdd84cb7f4000000080")
	key, _ := parseHexUint64(bountyKey)
	writeMSBUintBits(request, 17, 64, key)
	failedWrite := errors.New("native bounty award whole write failed")
	for index, writeError := range []error{failedWrite, nil} {
		if index == 1 {
			// A different genuine source advances the character after the failed
			// bounty delivery. Its old receipt must publish current rank5.
			const instance = "later-earned-xp-before-bounty-retry"
			raw, _ := json.Marshal(game.Snapshot{ID: instance, Owner: account.ID + "/" + character.ID,
				Activity: "restoration", ActivityHash: restorationActivity.ActivityHash, State: map[string]any{}})
			if err := store.CommitGameState(ctx, instance, 0, raw, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			award := db.ActivityAward{InstanceID: instance, EventID: "actual-positive-xp", AccountID: account.ID, CharacterID: character.ID}
			for _, progression := range investment.CharacterXPProgressions() {
				award.Progressions = append(award.Progressions, db.ActivityProgressionAward{Slot: progression.Slot, Amount: 4500})
			}
			if _, _, err := store.ApplyActivityAward(ctx, award); err != nil {
				t.Fatal(err)
			}
		}
		batch := runGeneratedMutationRequest(t, ctx, main, 134, request, writeError)
		if len(batch.messages) != 2 {
			t.Fatal("bounty award must retain one whole state write and completion")
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, parent := range list.Parents {
			if parent.Type != ResourceParentWorld {
				continue
			}
			for _, child := range parent.Children {
				if child.Token != BAP7BTokenCharacterState {
					continue
				}
				level, present := missionWorldIntegerLevel(child.Body)
				fractional, effective, fraction := missionWorldLevels(t, child.Body, true)
				wantedLevel, wantedFractional, wantedFraction := 4, float32(4.25), float32(0.25)
				if index == 1 {
					wantedLevel, wantedFractional, wantedFraction = 5, 5, 0
				}
				if !present || level != wantedLevel || fractional != wantedFractional || effective != wantedFractional || fraction != wantedFraction {
					t.Fatal("bounty delivery/retry restored stale native card rank", level, fractional, effective, fraction)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("earned bounty XP omitted its native world/card rank update")
		}
	}
	claims, err := store.ListBountyClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 {
		t.Fatal("delivery retry redeemed bounty twice", claims, err)
	}
	progress, err := store.ListRewardProgressions(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range progress {
		if (state.Slot == 3 || state.Slot == 5) && state.Values[0] != 16000 {
			t.Fatal("delivery retry changed current earned XP", state)
		}
	}
}
