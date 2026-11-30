package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestNativeTutorialCacheClaimAndExactRewardEquipmentAdvance(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	// The explicit trial starts at Accept the Cache, rather than retaining the
	// earlier Escape step alongside a later stage of the same parent quest.
	for _, item := range items {
		if item.RawBAPKind == 0x9755 {
			if _, err := store.ReplaceDebugItem(ctx, character.ID, item.RuntimeKeyHex, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	const key = "60000019f9999757"
	grantKnownBAPQuest(t, store, account, character, 0x9757, key)
	main := &Session{id: "native-tutorial-cache", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	request, err := hex.DecodeString("038889801d80008000007000") // Captured Zavala9/event29/action0/sale112.
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedMutationRequest(t, ctx, main, 501, request, nil)
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key || len(claims[0].GrantedItems) != 1 {
		t.Fatal("native cache did not produce its exact once receipt", claims, err)
	}
	claim := claims[0]
	armor, err := store.ItemByRuntimeKey(ctx, claim.GrantedItems[0])
	if err != nil || armor.RawBAPKind != 0x80d3 || armor.Bucket != "chest" || armor.StackCount != 1 {
		t.Fatal("native cache was not resolved to captured Scoutmail armor", armor, err)
	}
	currencies, err := store.AccountCurrencies(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if claim.Glimmer != 50 {
		t.Fatal("Titan cache lost its source-qualified fifty Glimmer", claim.Glimmer)
	}
	// The source-qualified cache grants fifty Glimmer; ordinary retry must
	// preserve the complete current account balance rather than grant it again.
	runGeneratedMutationRequest(t, ctx, main, 502, request, nil)
	afterCurrencies, err := store.AccountCurrencies(ctx)
	if err != nil || !reflect.DeepEqual(afterCurrencies, currencies) {
		t.Fatal("cache retry changed current account currency", afterCurrencies, currencies, err)
	}
	const unrelated = "60000019f99980d3"
	if _, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: unrelated,
		PublicHash: armor.PublicHash, RawBAPKind: armor.RawBAPKind, Bucket: armor.Bucket,
		Container: "backpack", StackCount: 1,
	}); err != nil {
		t.Fatal(err)
	}
	equip := func(key string, contextID uint32) {
		t.Helper()
		runtimeKey, err := parseHexUint64(key)
		if err != nil {
			t.Fatal(err)
		}
		body := make([]byte, 11)
		binary.BigEndian.PutUint16(body, GeneratedTokenEquipItem)
		binary.BigEndian.PutUint64(body[2:], runtimeKey)
		runGeneratedMutationRequest(t, ctx, main, contextID, body, nil)
		select {
		case status := <-main.outbound:
			if len(status.messages) != 1 || status.messages[0].msgID != MsgGeneratedResponse {
				t.Fatal("normal equipment status missing")
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	equip(unrelated, 503)
	claims, err = store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 {
		t.Fatal("same-kind unrelated armor completed the tutorial", claims, err)
	}
	equip(armor.RuntimeKeyHex, 504)
	claims, err = store.ListQuestRewardClaims(ctx, character.ID)
	advanced := false
	for _, receipt := range claims {
		advanced = advanced || receipt.RuntimeKeyHex == claim.SuccessorKey && receipt.SuccessorKey != ""
	}
	if err != nil || len(claims) != 2 || !advanced {
		t.Fatal("actual granted armor equipment did not advance its owned step", claims, err)
	}
	equip(armor.RuntimeKeyHex, 505)
	final, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(final) != 2 {
		t.Fatal("equipment retry duplicated a tutorial transition", final, err)
	}
}
