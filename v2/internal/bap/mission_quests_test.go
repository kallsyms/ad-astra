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

func TestMissionQuestPublishesRetirementAgainAfterTransportFailure(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	key := "60000019f90098b5"
	definition, _ := investment.APIItemByRawKind(0x98b5)
	if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.Hash), Bucket: "quest", Container: "inventory"}); err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{id: "mission-quest-publication", kind: "restoration", owner: account.ID + "/" + character.ID}
	state, _ := json.Marshal(game.Snapshot{Owner: a.owner, Activity: a.kind, ActivityHash: restorationActivity.ActivityHash, State: map[string]any{"completed": true}})
	if err := store.CommitGameState(ctx, a.id, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: "mission-complete", AccountID: account.ID, CharacterID: character.ID, ActivityHash: restorationActivity.ActivityHash, CompletionCommandID: "owned-completion-command"}); err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "owned-main", role: "main", server: &Server{Store: store}, activity: a, outbound: make(chan outboundBatch, 1)}
	publishInitialMissionLevelForTest(t, main, account, character)
	for _, deliveryError := range []error{errors.New("transport failed"), nil} {
		result := make(chan error, 1)
		go func() { result <- a.advanceMissionQuests(ctx, main) }()
		var batch outboundBatch
		select {
		case batch = <-main.outbound:
		case err := <-result:
			t.Fatal("failed before publication", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if len(batch.messages) != 1 || batch.messages[0].msgID != MsgResourceList {
			t.Fatal("missing retirement on delivery/retry")
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil || len(list.Parents) == 0 {
			t.Fatal("invalid current inventory projection", err)
		}
		claims, err := store.ListQuestRewardClaims(ctx, character.ID)
		if err != nil || len(claims) != 1 {
			t.Fatal("missing committed quest claim", claims, err)
		}
		progressionUpdate, retired, native := false, false, false
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token == runtimeItemChildToken && child.Key == 0x60000019f90098b5 && len(child.Body) == 0 {
					retired = true
				}
				if child.Token != selectedCharacterSummaryChildToken {
					continue
				}
				spans, err := selectedFieldSpans(child.Body)
				if err != nil {
					t.Fatal(err)
				}
				if spans[6].Present || spans[7].Present {
					t.Fatal("quest advancement reinitialized the running activity")
				}
				native = native || spans[12].Present
				progressionUpdate = progressionUpdate || spans[8].Present
			}
		}
		if !progressionUpdate {
			t.Fatal("quest XP was not published")
		}
		if !retired {
			t.Fatal("missing retirement on delivery/retry")
		}
		if native != claims[0].NativeValuesUpdated {
			t.Fatal("native scalar publication differs from committed qualified change", native, claims[0].NativeValuesUpdated)
		}
		batch.done <- deliveryError
		if err := <-result; !errors.Is(err, deliveryError) {
			t.Fatal("delivery failure not propagated", err)
		}
	}
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 || claims[0].SuccessorKey == "" {
		t.Fatal("retry duplicated/lost claim", claims, err)
	}
	other := &Session{role: "main", server: main.server, activity: &activityInstance{}}
	if err := a.advanceMissionQuests(ctx, other); err == nil {
		t.Fatal("published to a different activity's main session")
	}
}
