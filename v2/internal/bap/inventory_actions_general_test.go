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

func TestNativeGeneralVaultTakeMovesOwnedMaterialAndPublishesMembership(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	item := grantGeneralVaultTestItem(t, ctx, store, account.ID, character.ID, 34372, true)
	main := &Session{id: "general-vault-take", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	// October31 conn3/frame5460: actual Cross on Weapon Parts / Take in
	// General Vault. The unchanged old handler refused selector9a97.
	request, err := hex.DecodeString("01959a976000001ad457b33286448000000100")
	if err != nil {
		t.Fatal(err)
	}
	batch := runGeneratedMutationRequest(t, ctx, main, 284, request, nil)
	carried, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || carried.Container != "backpack" || carried.CharacterID != character.ID || carried.StackCount != 1 {
		t.Fatal("General Take did not move the exact owned stack", carried, err)
	}
	key, err := parseHexUint64(item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, message := range batch.messages {
		if message.msgID != MsgResourceList {
			t.Fatal("inventory publication contains an unexpected message", message.msgID)
		}
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != selectedCharacterSummaryChildToken {
					continue
				}
				_, entries, present, err := decodeSelectedReferencePrefix(child.Body)
				if err != nil {
					t.Fatal(err)
				}
				if !present {
					continue
				}
				for _, entry := range entries {
					if entry.Key == nil || *entry.Key != key {
						continue
					}
					if entry.Kind == nil || *entry.Kind != 34372 || entry.Meta[0] == nil || *entry.Meta[0] != 1 || entry.Slot < 0 || entry.Slot >= 20 {
						t.Fatal("material membership publication is incorrect", entry)
					}
					found = true
				}
			}
		}
	}
	if !found || batch.done == nil {
		t.Fatal("General Take did not await the current material membership publication")
	}
	select {
	case completion := <-main.outbound:
		if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse || completion.messages[0].context != 284 {
			t.Fatal("General Take lost its request completion")
		}
		reader := newBubbleReader(completion.messages[0].payload)
		if reader.u(16) != StatusOK || reader.u(16) != uint64(GeneratedTokenVaultTransfer) || reader.u(4) != 1 {
			t.Fatal("General Take did not report application success")
		}
		reader.u(32)
		if !reader.padding() {
			t.Fatal("General Take completion has invalid padding")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestNativeGeneralVaultTransfersRefuseInvalidSourceAndAmount(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name      string
		kind      uint16
		inVault   bool
		amount    int32
		operation uint16
		wireKind  uint16
	}{
		{name: "already carried", kind: 34372, amount: 1, operation: 0x9a97, wireKind: 34372},
		{name: "zero amount", kind: 34372, inVault: true, operation: 0x9a97, wireKind: 34372},
		{name: "negative amount", kind: 34372, inVault: true, amount: -1, operation: 0x9a97, wireKind: 34372},
		{name: "more than stack", kind: 34372, inVault: true, amount: 2, operation: 0x9a97, wireKind: 34372},
		{name: "weapon category", kind: 36366, inVault: true, amount: 1, operation: 0x9a97, wireKind: 36366},
		{name: "wrong item kind", kind: 34372, inVault: true, amount: 1, operation: 0x9a97, wireKind: 34377},
		{name: "Store already vaulted", kind: 34372, inVault: true, amount: 1, operation: 0x9a85, wireKind: 34372},
		{name: "Store zero amount", kind: 34372, operation: 0x9a85, wireKind: 34372},
		{name: "Store negative amount", kind: 34372, amount: -1, operation: 0x9a85, wireKind: 34372},
		{name: "Store more than stack", kind: 34372, amount: 2, operation: 0x9a85, wireKind: 34372},
		{name: "Store weapon category", kind: 36366, amount: 1, operation: 0x9a85, wireKind: 36366},
		{name: "Store wrong item kind", kind: 34372, amount: 1, operation: 0x9a85, wireKind: 34377},
		{name: "unmapped selector", kind: 34372, inVault: true, amount: 1, operation: 0xffff, wireKind: 34372},
	} {
		t.Run(trial.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			store, account, character := newQuestMutationTestStore(t, ctx)
			before := grantGeneralVaultTestItem(t, ctx, store, account.ID, character.ID, trial.kind, trial.inVault)
			main := &Session{id: "general-vault-refusal", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			request := make([]byte, 19)
			binary.BigEndian.PutUint16(request, GeneratedTokenVaultTransfer)
			binary.BigEndian.PutUint16(request[2:], trial.operation)
			key, err := parseHexUint64(before.RuntimeKeyHex)
			if err != nil {
				t.Fatal(err)
			}
			binary.BigEndian.PutUint64(request[4:], key)
			binary.BigEndian.PutUint16(request[12:], trial.wireKind)
			binary.BigEndian.PutUint32(request[14:], uint32(trial.amount)^0x80000000)
			batch := runGeneratedMutationRequest(t, ctx, main, 285, request, nil)
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse || batch.messages[0].context != 285 {
				t.Fatal("invalid General Take published inventory")
			}
			assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenVaultTransfer)
			after, err := store.ItemByRuntimeKey(ctx, before.RuntimeKeyHex)
			if err != nil || !reflect.DeepEqual(after, before) {
				t.Fatal("refused General Take changed the item", before, after, err)
			}
		})
	}
}

func TestNativeGeneralVaultStorePublishesRemovalAndDoesNotReverseOnRetry(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	item := grantGeneralVaultTestItem(t, ctx, store, account.ID, character.ID, 34372, false)
	main := &Session{id: "general-vault-store", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	// October31 conn0/frame1530: actual Cross on the carried material's
	// Store action while the native Vault context remains open.
	request, err := hex.DecodeString("01959a856000001ad457b33286448000000100")
	if err != nil {
		t.Fatal(err)
	}
	batch := runGeneratedMutationRequest(t, ctx, main, 330, request, nil)
	vaulted, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || vaulted.Container != "vault" || vaulted.CharacterID != "" || vaulted.StackCount != 1 {
		t.Fatal("General Store did not move the exact owned stack", vaulted, err)
	}
	removed := false
	for _, message := range batch.messages {
		if message.msgID != MsgResourceList {
			t.Fatal("inventory publication contains an unexpected message", message.msgID)
		}
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != selectedCharacterSummaryChildToken {
					continue
				}
				_, entries, present, err := decodeSelectedReferencePrefix(child.Body)
				if err != nil {
					t.Fatal(err)
				}
				if !present {
					continue
				}
				for _, entry := range entries {
					if entry.Slot == 0 && entry.Key != nil && *entry.Key == 0 && entry.Kind != nil && *entry.Kind == 0x7fff && entry.Meta[0] != nil && *entry.Meta[0] == 0 {
						removed = true
					}
				}
			}
		}
	}
	if !removed || batch.done == nil {
		t.Fatal("General Store omitted the current carried-membership removal")
	}
	select {
	case completion := <-main.outbound:
		if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse || completion.messages[0].context != 330 {
			t.Fatal("General Store lost its request completion")
		}
		reader := newBubbleReader(completion.messages[0].payload)
		if reader.u(16) != StatusOK || reader.u(16) != uint64(GeneratedTokenVaultTransfer) || reader.u(4) != 1 {
			t.Fatal("General Store did not report application success")
		}
		reader.u(32)
		if !reader.padding() {
			t.Fatal("General Store completion has invalid padding")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	denial := runGeneratedMutationRequest(t, ctx, main, 331, request, nil)
	if len(denial.messages) != 1 || denial.messages[0].msgID != MsgGeneratedResponse {
		t.Fatal("repeated General Store published a second mutation")
	}
	assertGeneratedFailure(t, denial.messages[0].payload, GeneratedTokenVaultTransfer)
	after, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || !reflect.DeepEqual(after, vaulted) {
		t.Fatal("repeated General Store reversed or changed the first transfer", vaulted, after, err)
	}
}

func grantGeneralVaultTestItem(t *testing.T, ctx context.Context, store *db.Store, owner, character string, kind uint16, inVault bool) db.Item {
	t.Helper()
	definition, ok := investment.APIItemByRawKind(kind)
	if !ok {
		t.Fatal("missing installed fixture definition", kind)
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: owner, CharacterID: character, RuntimeKeyHex: "6000001ad457b332",
		PublicHash: int64(definition.Hash), RawBAPKind: int(kind), Name: definition.Name,
		Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if inVault {
		if err := store.APIMutate(ctx, db.APIMutation{Action: "TransferItem", CharacterID: character, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); err != nil {
			t.Fatal(err)
		}
		item, err = store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
		if err != nil {
			t.Fatal(err)
		}
	}
	return item
}
