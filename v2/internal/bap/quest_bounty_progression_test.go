package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestNativeBountyClaimCreditsOnlyAnAlreadyOwnedQuest(t *testing.T) {
	t.Parallel()
	for _, ownedBefore := range []bool{true, false} {
		name := "owned-before-claim"
		if !ownedBefore {
			name = "acquired-after-claim"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			store, account, character := newQuestMutationTestStore(t, ctx)
			const questKey = "60000019f900972c"
			const bountyKey = "60000019f90096fe"
			grantQuest := func() {
				t.Helper()
				definition, ok := investment.QuestByRawKind(0x972c)
				if !ok {
					t.Fatal("Bounty Hunter objective definition missing")
				}
				if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: questKey, RawBAPKind: 0x972c, PublicHash: int64(definition.PublicHash), Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
					t.Fatal(err)
				}
				baseline := db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: questKey, EventID: "known-acquisition-baseline", Mode: "set"}
				for _, objective := range definition.Objectives {
					baseline.Objectives = append(baseline.Objectives, db.QuestObjectiveChange{Hash: objective.Hash, Value: 0})
				}
				if _, _, err := store.ApplyQuestProgress(ctx, baseline); err != nil {
					t.Fatal(err)
				}
			}
			if ownedBefore {
				grantQuest()
			}
			definition, ok := investment.QuestByRawKind(investment.BountyKindInvincible)
			if !ok {
				t.Fatal("source-qualified bounty missing")
			}
			if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: bountyKey, RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.PublicHash), Bucket: "bounty", Container: "inventory", StackCount: 1}); err != nil {
				t.Fatal(err)
			}
			complete := db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: bountyKey, EventID: "actual-bounty-completion-fixture", Mode: "set"}
			for _, objective := range definition.Objectives {
				complete.Objectives = append(complete.Objectives, db.QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
			}
			if _, _, err := store.ApplyQuestProgress(ctx, complete); err != nil {
				t.Fatal(err)
			}
			main := &Session{id: "bounty-quest", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1), generatedTokenCounts: map[uint16]int{}}
			publishInitialMissionLevelForTest(t, main, account, character)
			request, _ := hex.DecodeString("0192b000000cebebdd84cb7f4000000080")
			writeMSBUintBits(request, 17, 64, 0x60000019f90096fe)
			batch := runGeneratedMutationRequest(t, ctx, main, 301, request, nil)
			if len(batch.messages) != 2 || !bytes.Equal(batch.messages[1].payload, NewGeneratedStatus(GeneratedTokenUseItem, 0).Marshal()) {
				t.Fatal("ordinary bounty redemption did not complete")
			}
			if !ownedBefore {
				grantQuest()
			}
			// A changed request context still names the same persisted bounty.
			// Its earlier empty decision cannot credit a later acquisition.
			runGeneratedMutationRequest(t, ctx, main, 302, request, nil)
			claims, err := store.ListQuestRewardClaims(ctx, character.ID)
			if err != nil {
				t.Fatal(err)
			}
			claimed := false
			for _, claim := range claims {
				if claim.RuntimeKeyHex == questKey {
					claimed = true
					if claim.SuccessorKey == "" {
						t.Fatal("earned bounty objective did not advance to Xander")
					}
				}
			}
			if claimed != ownedBefore {
				t.Fatal("bounty credit ignored acquisition order", claimed, ownedBefore)
			}
			if !ownedBefore {
				progress, err := store.ListQuestProgress(ctx, character.ID)
				if err != nil {
					t.Fatal(err)
				}
				for _, state := range progress {
					if state.RuntimeKeyHex == questKey && state.Values != [8]int32{} {
						t.Fatal("old bounty changed a later quest's counters", state.Values)
					}
				}
			}
		})
	}
}
