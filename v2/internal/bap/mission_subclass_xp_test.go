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

func TestPositiveXPWithoutQuestMutationPublishesCurrentSubclassAndRetries(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var subclassKey uint64
	for _, item := range items {
		if item.Bucket == "quest" {
			if _, err := store.ReplaceDebugItem(ctx, character.ID, item.RuntimeKeyHex, nil); err != nil {
				t.Fatal(err)
			}
		}
		if item.Bucket == "subclass" && item.Container == "equipped" {
			subclassKey, err = parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if subclassKey == 0 {
		t.Fatal("fresh character lacks an equipped subclass")
	}
	const instance = "source-xp-without-owned-quest"
	state, _ := json.Marshal(game.Snapshot{ID: instance, Owner: account.ID + "/" + character.ID,
		Activity: "restoration", ActivityHash: restorationActivity.ActivityHash, State: map[string]any{}})
	if err := store.CommitGameState(ctx, instance, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := func(event string, amount int32) db.ActivityAward {
		t.Helper()
		input := db.ActivityAward{InstanceID: instance, EventID: event, AccountID: account.ID, CharacterID: character.ID}
		for _, definition := range investment.CharacterXPProgressions() {
			input.Progressions = append(input.Progressions, db.ActivityProgressionAward{Slot: definition.Slot, Amount: amount})
		}
		receipt, _, err := store.ApplyActivityAward(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		return receipt
	}
	main := &Session{id: "below-path-xp", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	publishInitialMissionLevelForTest(t, main, account, character)
	receipt := award("actual-positive-base-xp/1", 500)
	writeFailure := errors.New("subclass XP whole write failed")
	for index, writeError := range []error{writeFailure, nil} {
		if index == 1 {
			award("later-positive-base-xp/2", 100)
		}
		done := make(chan error, 1)
		go func() { done <- main.pushRewardProgressions(ctx, receipt) }()
		var batch outboundBatch
		select {
		case batch = <-main.outbound:
		case err := <-done:
			t.Fatal("XP handler returned before current publication", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if batch.done == nil || len(batch.messages) != 1 {
			t.Fatal("positive XP lost whole-write ownership")
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if parent.Type != ResourceParentInvestment || child.Token != runtimeItemChildToken || child.Key != subclassKey {
					continue
				}
				current, err := DecodeRuntimeItemState(child.Body)
				if err != nil || current.Talents.XP[0] != int32(500+index*100) || current.Talents.Nodes[20] != 0 {
					t.Fatal("XP publication omitted current subclass XP or purchased a node", current, err)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("positive XP without a quest mutation omitted the subclass item")
		}
		batch.done <- writeError
		if err := <-done; !errors.Is(err, writeError) {
			t.Fatal("XP delivery error was not retained", err)
		}
	}
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	acquisitions, acquisitionErr := store.ListQuestAcquisitions(ctx, character.ID)
	if err != nil || acquisitionErr != nil || len(claims) != 0 || len(acquisitions) != 0 {
		t.Fatal("below-threshold XP invented a quest transition", claims, acquisitions, err, acquisitionErr)
	}
}
