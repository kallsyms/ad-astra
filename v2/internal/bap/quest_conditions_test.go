package bap

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestNormalXPUpdateAdvancesOwnedLevelQuestAndRetriesPublication(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	const key = "60000019f9009773"
	definition, ok := investment.QuestByRawKind(0x9773)
	if !ok || len(definition.Objectives) != 1 {
		t.Fatal("Titan Early Days definition missing")
	}
	if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.PublicHash), Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: key, EventID: "known-level-step-acquisition", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: definition.Objectives[0].Hash, Value: 0}}}); err != nil {
		t.Fatal(err)
	}
	progression, ok := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !ok || len(progression.Steps) < 4 {
		t.Fatal("character rank definition unavailable")
	}
	var xp int32
	for _, amount := range progression.Steps[:4] {
		xp += int32(amount)
	}
	state, err := json.Marshal(game.Snapshot{Owner: account.ID + "/" + character.ID, Activity: "restoration", State: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	const instance = "owned-level-award"
	if err := store.CommitGameState(ctx, instance, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := db.ActivityAward{InstanceID: instance, EventID: "earned-xp-fixture", AccountID: account.ID, CharacterID: character.ID}
	for _, definition := range investment.CharacterXPProgressions() {
		award.Progressions = append(award.Progressions, db.ActivityProgressionAward{Slot: definition.Slot, Amount: xp})
	}
	receipt, _, err := store.ApplyActivityAward(ctx, award)
	if err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "normal-level-publication", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	publishInitialMissionLevelForTest(t, main, account, character)
	writeFailure := errors.New("level quest publication failed")
	for _, writeError := range []error{writeFailure, nil} {
		result := make(chan error, 1)
		go func() { result <- main.pushRewardProgressions(ctx, receipt) }()
		var batch outboundBatch
		select {
		case batch = <-main.outbound:
		case err := <-result:
			t.Fatal("failed before current level/quest publication", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if len(batch.messages) != 1 || batch.done == nil {
			t.Fatal("quest advancement did not await its complete resource write")
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		retired := false
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if parent.Type == ResourceParentInvestment && child.Token == runtimeItemChildToken && child.Key == 0x60000019f9009773 && len(child.Body) == 0 {
					retired = true
				}
			}
		}
		if !retired {
			t.Fatal("committed level quest removal missing on publication/retry")
		}
		batch.done <- writeError
		if err := <-result; !errors.Is(err, writeError) {
			t.Fatal("whole resource error not propagated", err)
		}
	}
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key || claims[0].SuccessorKey == "" {
		t.Fatal("level condition did not advance exactly once", claims, err)
	}
	current, err := store.Character(ctx, character.ID)
	if err != nil || current.Level != 4 {
		t.Fatal("quest condition changed the earned level", current.Level, err)
	}
}

func TestQuestStageOnlyPublicationRetriesCurrentQualifiedValues(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	values, err := investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil || values == nil {
		t.Fatal("new server character lost its known scalar baseline", err)
	}
	values[32] = 0 // Explicit stale known stage; the owned Escape step is100.
	if _, err := store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"native_values": values}); err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "stage-only-publication", role: "main", authenticatedAccountID: account.ID, server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	writeFailure := errors.New("stage-only whole write failed")
	for _, writeError := range []error{writeFailure, nil} {
		done := make(chan error, 1)
		go func() { done <- main.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync"}) }()
		var batch outboundBatch
		select {
		case batch = <-main.outbound:
		case err := <-done:
			t.Fatal("stage repair returned before publication", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if batch.done == nil || len(batch.messages) == 0 {
			t.Fatal("stage repair did not retain whole-write ownership")
		}
		found := false
		for _, message := range batch.messages {
			list, err := ParseResourceListPayload(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			for _, parent := range list.Parents {
				if parent.Type != ResourceParentInvestment {
					continue
				}
				for _, child := range parent.Children {
					if child.Token != selectedCharacterSummaryChildToken {
						continue
					}
					spans, err := selectedFieldSpans(child.Body)
					if err != nil {
						t.Fatal(err)
					}
					if !spans[12].Present {
						continue
					}
					found = true
					reader := newBubbleReader(child.Body)
					reader.Position = spans[12].Start
					reader.bit()
					for slot := range investment.NativeValueEntryCount {
						value := int32(uint32(reader.u(32)) ^ 0x80000000)
						if slot == 32 && value != 100 {
							t.Fatal("stage retry did not publish the current owned stage", value)
						}
					}
					if reader.err != nil {
						t.Fatal(reader.err)
					}
				}
			}
		}
		if !found {
			t.Fatal("stage-only retry lost its qualified current scalar publication")
		}
		batch.done <- writeError
		if err := <-done; !errors.Is(err, writeError) {
			t.Fatal("stage-only transport error changed", err)
		}
	}
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	acquisitions, acquisitionErr := store.ListQuestAcquisitions(ctx, character.ID)
	if err != nil || acquisitionErr != nil || len(claims) != 0 || len(acquisitions) != 0 {
		t.Fatal("stage-only repair invented a reward or acquisition receipt", claims, acquisitions, err, acquisitionErr)
	}
}
