package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestQuestVendorRequestCaptureAndBounds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		hex  string
		want QuestVendorRequest
	}{{"038889802380007fffffff00", QuestVendorRequest{9, 35, 0, -1}}, {"038896800180008000004400", QuestVendorRequest{22, 1, 0, 68}}} {
		p, _ := hex.DecodeString(tc.hex)
		got, ok := ParseQuestVendorRequest(p)
		if !ok || got != tc.want {
			t.Fatalf("%x: %+v %v", p, got, ok)
		}
		for n := 0; n < len(p); n++ {
			if _, ok := ParseQuestVendorRequest(p[:n]); ok {
				t.Fatal("accepted truncation")
			}
		}
		p[len(p)-1] = 1
		if _, ok := ParseQuestVendorRequest(p); ok {
			t.Fatal("accepted trailing bits")
		}
	}
}

func TestQuestVendorNativeClaimRetriesCurrentStateAndRetiredCosts(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	const questKey = "60000019f9009731"
	definition, ok := investment.APIItemByRawKind(38705)
	if !ok {
		t.Fatal("sword step definition missing")
	}
	grantKnownBAPQuest(t, store, account, character, definition.RawKind, questKey)
	policy, binding, ok := investment.QuestRewardByVendorEvent(21, 3, 0, 95)
	if !ok {
		t.Fatal("source-qualified Shaxx binding missing")
	}
	var costKeys []string
	for _, choice := range policy.Choices {
		if choice.Hash != binding.ChoiceHash {
			continue
		}
		for i, cost := range choice.Costs {
			material, ok := investment.APIItemByHash(cost.Hash)
			if !ok {
				t.Fatal("material definition missing")
			}
			key := fmt.Sprintf("60000019f999%04x", i)
			costKeys = append(costKeys, key)
			if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key, PublicHash: int64(material.Hash), RawBAPKind: int(material.RawKind), Bucket: investment.BucketName(material.BucketHash), Container: "backpack", StackCount: cost.Quantity}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(costKeys) == 0 {
		t.Fatal("sword fixture lost its material costs")
	}
	main := &Session{id: "native-vendor", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1), generatedTokenCounts: map[uint16]int{}}
	// This is the real 0388 selector: native vendor21/event3/action0/sale95.
	request, err := hex.DecodeString("038895800380008000005f00")
	if err != nil {
		t.Fatal(err)
	}
	wrongNPC := append([]byte(nil), request...)
	wrongNPC[2]++
	batch := runGeneratedMutationRequest(t, ctx, main, 901, wrongNPC, nil)
	if len(batch.messages) != 1 {
		t.Fatal("wrong NPC accepted")
	}
	assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenQuestProgression)
	if claims, err := store.ListQuestRewardClaims(ctx, character.ID); err != nil || len(claims) != 0 {
		t.Fatal("rejected NPC changed quest", claims, err)
	}
	failedWrite := errors.New("whole vendor resource write failed")
	batch = runGeneratedMutationRequest(t, ctx, main, 902, request, failedWrite)
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 || len(claims[0].GrantedItems) != 1 {
		t.Fatal("claim did not commit exactly once", claims, err)
	}
	assertQuestVendorUpdate(t, batch, append([]string{questKey}, costKeys...), claims[0].NativeValuesUpdated)
	batch = runGeneratedMutationRequest(t, ctx, main, 902, wrongNPC, nil)
	if len(batch.messages) != 1 {
		t.Fatal("old transport identity accepted a different NPC action")
	}
	assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenQuestProgression)
	award := claims[0].GrantedItems[0]
	// A later legitimate inventory change must survive an old request retry.
	if _, err := store.ReplaceDebugItem(ctx, character.ID, award, nil); err != nil {
		t.Fatal(err)
	}
	for _, contextID := range []uint32{902, 903} {
		batch = runGeneratedMutationRequest(t, ctx, main, contextID, request, nil)
		assertQuestVendorUpdate(t, batch, append([]string{questKey}, costKeys...), claims[0].NativeValuesUpdated)
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		awardKey, err := parseHexUint64(award)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token == runtimeItemChildToken && child.Key == awardKey && len(child.Body) > 0 {
					t.Fatal("retry resurrected an old granted item")
				}
			}
		}
	}
	claims, err = store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 {
		t.Fatal("retry changed once receipt count", claims, err)
	}
}

func runGeneratedMutationRequest(t *testing.T, ctx context.Context, main *Session, contextID uint32, payload []byte, writeError error) outboundBatch {
	t.Helper()
	result := make(chan error, 1)
	go func() {
		result <- main.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: contextID, Payload: payload})
	}()
	var batch outboundBatch
	returned := false
	select {
	case batch = <-main.outbound:
	case err := <-result:
		if err != nil {
			t.Fatal("handler failed before its response", err)
		}
		returned = true
		select {
		case batch = <-main.outbound:
		default:
			t.Fatal("handler returned without a response")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if batch.done != nil {
		batch.done <- writeError
	} else if writeError != nil {
		t.Fatal("accepted action did not await whole publication")
	}
	if !returned {
		if err := <-result; !errors.Is(err, writeError) {
			t.Fatal("publication failure not propagated", err)
		}
	}
	return batch
}

func assertQuestVendorUpdate(t *testing.T, batch outboundBatch, retiredKeys []string, nativeValuesUpdated bool) {
	t.Helper()
	if len(batch.messages) != 2 || batch.messages[0].msgID != MsgResourceList || !bytes.Equal(batch.messages[1].payload, NewGeneratedStatus(GeneratedTokenQuestProgression, 0).Marshal()) {
		t.Fatal("missing current resources before ordinary success response")
	}
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	retired := map[uint64]int{}
	history, native := false, false
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token == runtimeItemChildToken && len(child.Body) == 0 {
				retired[child.Key]++
			}
			if child.Token != selectedCharacterSummaryChildToken {
				continue
			}
			spans, err := selectedFieldSpans(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, field := range []int{6, 7} {
				if spans[field].Present {
					t.Fatalf("vendor action replayed initialization field%d", field)
				}
			}
			history = history || spans[11].Present
			native = native || spans[12].Present
		}
	}
	for _, key := range retiredKeys {
		value, err := parseHexUint64(key)
		if err != nil || retired[value] != 1 {
			t.Fatal("committed item removal missing/duplicated", key, retired[value], err)
		}
	}
	if !history {
		t.Fatal("current native offer history was not published")
	}
	if native != nativeValuesUpdated {
		t.Fatal("native scalar publication differs from committed qualified change", native, nativeValuesUpdated)
	}
}
