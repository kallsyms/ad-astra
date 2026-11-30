package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestNativeSpecialVaultRoundTripUsesCapturedSelectors(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	item := grantSpecialStoreTestItem(t, ctx, store, account.ID, character.ID, 34786)
	main := &Session{id: "special-vault-store", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	// Retained frame9256 established the formerly unsupported Special Store
	// selector. Actual006 frames1942/2116 supply this exact instance's roundtrip.
	request, err := hex.DecodeString("01959a836000001ad457b33487e28000000100")
	if err != nil {
		t.Fatal(err)
	}
	batch := runGeneratedMutationRequest(t, ctx, main, 93, request, nil)
	after, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || after.Container != "vault" || after.CharacterID != "" || after.StackCount != 1 {
		t.Fatal("captured Special Store did not move the owned item", after, err)
	}
	if len(batch.messages) == 0 || batch.done == nil {
		t.Fatal("Special Store did not await inventory publication")
	}
	for _, message := range batch.messages {
		if message.msgID != MsgResourceList {
			t.Fatal("Special Store emitted completion before inventory publication")
		}
	}
	select {
	case completion := <-main.outbound:
		if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse || completion.messages[0].context != 93 {
			t.Fatal("Special Store lost its generated completion")
		}
		reader := newBubbleReader(completion.messages[0].payload)
		if reader.u(16) != StatusOK || reader.u(16) != uint64(GeneratedTokenVaultTransfer) || reader.u(4) != 1 {
			t.Fatal("Special Store did not report success")
		}
		reader.u(32)
		if !reader.padding() {
			t.Fatal("Special Store completion padding is invalid")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	retry := runGeneratedMutationRequest(t, ctx, main, 94, request, nil)
	if len(retry.messages) != 1 || retry.messages[0].msgID != MsgGeneratedResponse {
		t.Fatal("retried Special Store published inventory")
	}
	assertGeneratedFailure(t, retry.messages[0].payload, GeneratedTokenVaultTransfer)
	held, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || !reflect.DeepEqual(held, after) {
		t.Fatal("retried Special Store changed the stored item", held, after, err)
	}
	take, err := hex.DecodeString("01959a986000001ad457b33487e28000000100")
	if err != nil {
		t.Fatal(err)
	}
	batch = runGeneratedMutationRequest(t, ctx, main, 96, take, nil)
	carried, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || carried.Container != "backpack" || carried.CharacterID != character.ID || carried.StackCount != 1 {
		t.Fatal("captured shared9a98 Take did not restore the Special weapon", carried, err)
	}
	if len(batch.messages) == 0 || batch.done == nil {
		t.Fatal("Special Take did not await inventory publication")
	}
	for _, message := range batch.messages {
		if message.msgID != MsgResourceList {
			t.Fatal("Special Take emitted completion before inventory publication")
		}
	}
	select {
	case completion := <-main.outbound:
		if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse || completion.messages[0].context != 96 {
			t.Fatal("Special Take lost its generated completion")
		}
		reader := newBubbleReader(completion.messages[0].payload)
		if reader.u(16) != StatusOK || reader.u(16) != uint64(GeneratedTokenVaultTransfer) || reader.u(4) != 1 {
			t.Fatal("Special Take did not report success")
		}
		reader.u(32)
		if !reader.padding() {
			t.Fatal("Special Take completion padding is invalid")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestNativeSpecialVaultStoreRejectsWrongCategoryAndAmount(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		kind   uint16
		amount int32
	}{
		{name: "Primary category", kind: 36366, amount: 1},
		{name: "General category", kind: 34372, amount: 1},
		{name: "zero amount", kind: 34786},
		{name: "negative amount", kind: 34786, amount: -1},
		{name: "more than stack", kind: 34786, amount: 2},
	} {
		t.Run(trial.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			store, account, character := newQuestMutationTestStore(t, ctx)
			before := grantSpecialStoreTestItem(t, ctx, store, account.ID, character.ID, trial.kind)
			main := &Session{id: "special-vault-refusal", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			request := make([]byte, 19)
			binary.BigEndian.PutUint16(request, GeneratedTokenVaultTransfer)
			binary.BigEndian.PutUint16(request[2:], 0x9a83)
			binary.BigEndian.PutUint64(request[4:], 0x6000001ad457b334)
			binary.BigEndian.PutUint16(request[12:], trial.kind)
			binary.BigEndian.PutUint32(request[14:], uint32(trial.amount)^0x80000000)
			batch := runGeneratedMutationRequest(t, ctx, main, 95, request, nil)
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse {
				t.Fatal("refused Special Store published inventory")
			}
			assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenVaultTransfer)
			after, err := store.ItemByRuntimeKey(ctx, before.RuntimeKeyHex)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("refused Special Store changed the item", before, after, err)
			}
		})
	}
}

func grantSpecialStoreTestItem(t *testing.T, ctx context.Context, store *db.Store, owner, character string, kind uint16) db.Item {
	t.Helper()
	definition, ok := investment.APIItemByRawKind(kind)
	if !ok {
		t.Fatal("missing installed item definition", kind)
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: owner, CharacterID: character,
		RuntimeKeyHex: "6000001ad457b334", PublicHash: int64(definition.Hash), RawBAPKind: int(kind),
		Name: definition.Name, Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	return item
}
