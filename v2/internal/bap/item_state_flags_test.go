package bap

import (
	"context"
	"encoding/hex"
	"errors"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestParseNativeItemStateFlagsCaptures(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name, payload string
		key           uint64
		kind          uint16
		flags         int32
	}{
		// October31 live main0/frame3850, ordinary R3 on Marshal-A.
		{"lock", "0196b000000cea2422cbc70bc000000080", 0x60000019d4484597, 36375, 1},
		// Same native61/main0/frame2182, ordinary Track on Retrieve Your Ship.
		{"track", "0196b000000cea2bcc764badc000000100", 0x60000019d45798ec, 38747, 2},
		// Retained eq-weapon-dismantle-001 actual R3 Unlock, frame1174.
		{"unlock", "0196b000000cea2bd99844734000000000", 0x60000019d457b330, 35046, 0},
	} {
		t.Run(trial.name, func(t *testing.T) {
			payload, err := hex.DecodeString(trial.payload)
			if err != nil {
				t.Fatal(err)
			}
			request, ok := ParseItemStateFlagsRequest(payload)
			if !ok || !request.HasKey || request.ItemKey != trial.key || request.RawKind != trial.kind || request.Flags != trial.flags {
				t.Fatal("actual native request decoded incorrectly", request, ok)
			}
			for _, invalid := range [][]byte{payload[:16], append(append([]byte(nil), payload...), 0)} {
				if _, ok := ParseItemStateFlagsRequest(invalid); ok {
					t.Fatal("accepted wrong request length")
				}
			}
			payload[16] |= 1
			if _, ok := ParseItemStateFlagsRequest(payload); ok {
				t.Fatal("accepted nonzero trailing padding")
			}
		})
	}
}

func TestNativeItemStateFlagsPersistAndPublishLockAndTrack(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name, key, bucket, capture string
		kind                       int
		set                        int32
	}{
		{"lock", "60000019d4484597", "primary", "0196b000000cea2422cbc70bc000000080", 36375, 1},
		{"track", "60000019d45798ec", "quest", "0196b000000cea2bcc764badc000000100", 38747, 2},
	} {
		t.Run(trial.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			store, account, character := newQuestMutationTestStore(t, ctx)
			item, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: trial.key, RawBAPKind: trial.kind, Bucket: trial.bucket, Container: "backpack", StackCount: 1})
			if err != nil {
				t.Fatal(err)
			}
			main := &Session{id: "native-flags", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			actual, err := hex.DecodeString(trial.capture)
			if err != nil {
				t.Fatal(err)
			}
			for index, flags := range []int32{trial.set, trial.set, 0, 0} {
				request := actual
				if flags == 0 {
					key, _ := parseHexUint64(item.RuntimeKeyHex)
					request = testItemStateFlagsPayload(key, uint16(trial.kind), 0)
				}
				batch := runGeneratedMutationRequest(t, ctx, main, uint32(80+index), request, nil)
				assertPublishedItemFlags(t, batch, item.RuntimeKeyHex, flags)
				completion := <-main.outbound
				if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse || completion.messages[0].context != uint32(80+index) {
					t.Fatal("missing completion after written inventory")
				}
				assertItemFlagsSuccess(t, completion.messages[0].payload)
				current, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
				if err != nil || current.Locked != (flags&1 != 0) {
					t.Fatal("lock state was not persisted", current, err)
				}
				tracked, err := store.APIItemTracked(ctx, item.ID)
				if err != nil || tracked != (flags&2 != 0) {
					t.Fatal("track state was not persisted", tracked, err)
				}
				// Full character projection on reselection reads the committed
				// preference rather than relying on the prior menu's local icon.
				payload, err := ProjectCharacterInventory(ctx, store, character.ID, 99)
				if err != nil {
					t.Fatal(err)
				}
				assertPublishedItemFlags(t, outboundBatch{messages: []outboundMessage{{msgID: MsgResourceList, payload: payload}}, done: make(chan error)}, item.RuntimeKeyHex, flags)
			}
		})
	}
}

func TestNativeItemStateFlagsRefuseUnsupportedChanges(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name, bucket, role string
		key                uint64
		kind               uint16
		flags              int32
	}{
		{"wrong kind", "primary", "main", 0x60000019d4484597, 36366, 1},
		{"missing item", "primary", "main", 0x6000000000000001, 36375, 1},
		{"non-item key", "primary", "main", 0x20000019d4484597, 36375, 1},
		{"non-quest track", "primary", "main", 0x60000019d4484597, 36375, 2},
		{"compound change", "quest", "main", 0x60000019d4484597, 36375, 3},
		{"unknown flag", "primary", "main", 0x60000019d4484597, 36375, 4},
		{"negative flags", "primary", "main", 0x60000019d4484597, 36375, -1},
		{"high flags", "primary", "main", 0x60000019d4484597, 36375, 256},
		{"activity stream", "primary", "activity", 0x60000019d4484597, 36375, 1},
	} {
		t.Run(trial.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			store, account, character := newQuestMutationTestStore(t, ctx)
			before, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: "60000019d4484597", RawBAPKind: 36375, Bucket: trial.bucket, Container: "backpack", StackCount: 1})
			if err != nil {
				t.Fatal(err)
			}
			main := &Session{id: "native-flags-refusal", role: trial.role, server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			batch := runGeneratedMutationRequest(t, ctx, main, 81, testItemStateFlagsPayload(trial.key, trial.kind, trial.flags), nil)
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse || batch.done != nil {
				t.Fatal("refused flag request published inventory")
			}
			assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenItemStateFlags)
			after, err := store.ItemByRuntimeKey(ctx, before.RuntimeKeyHex)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("refused request mutated item", before, after, err)
			}
			states, err := store.ItemTrackedStates(ctx, character.ID)
			if err != nil || len(states) != 0 {
				t.Fatal("refused request wrote tracking preference", states, err)
			}
		})
	}
}

func TestNativeItemStateFlagsDoNotSucceedBeforePublication(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	const key = "60000019d4484597"
	if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: 36375, Bucket: "primary", Container: "backpack", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "native-flags-write", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	request, _ := hex.DecodeString("0196b000000cea2422cbc70bc000000080")
	writeError := errors.New("inventory write failed")
	batch := runGeneratedMutationRequest(t, ctx, main, 82, request, writeError)
	assertPublishedItemFlags(t, batch, key, 1)
	select {
	case <-main.outbound:
		t.Fatal("reported success after failed publication")
	default:
	}
	// The committed desired value is safe to resend. It is a set, not a toggle.
	batch = runGeneratedMutationRequest(t, ctx, main, 83, request, nil)
	assertPublishedItemFlags(t, batch, key, 1)
	assertItemFlagsSuccess(t, (<-main.outbound).messages[0].payload)
}

func TestNativeItemStateFlagsRefuseOtherCharacterAndAccount(t *testing.T) {
	t.Parallel()
	for _, foreignAccount := range []bool{false, true} {
		name := "other character"
		if foreignAccount {
			name = "other account"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			root, err := db.Open(ctx, filepath.Join(t.TempDir(), "ownership.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			account, err := root.ResolveShadNetAccount(ctx, "flags", "owner", "Owner")
			if err != nil {
				t.Fatal(err)
			}
			store, err := root.WithAccount(ctx, account.ID)
			if err != nil {
				t.Fatal(err)
			}
			initial, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"})
			if err != nil {
				t.Fatal(err)
			}
			character := initial.Character
			source := store
			owner := account.ID
			if foreignAccount {
				other, err := root.ResolveShadNetAccount(ctx, "flags", "foreign", "Foreign")
				if err != nil {
					t.Fatal(err)
				}
				owner = other.ID
				source, err = root.WithAccount(ctx, other.ID)
				if err != nil {
					t.Fatal(err)
				}
			}
			created, err := source.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter"})
			if err != nil {
				t.Fatal(err)
			}
			if !foreignAccount {
				if err := store.SelectCharacter(ctx, character.ID); err != nil {
					t.Fatal(err)
				}
			}
			const key = "60000019d4484597"
			before, err := source.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: owner, CharacterID: created.Character.ID, RuntimeKeyHex: key, RawBAPKind: 36375, Bucket: "primary", Container: "backpack", StackCount: 1})
			if err != nil {
				t.Fatal(err)
			}
			main := &Session{id: "foreign-flags", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			request, _ := hex.DecodeString("0196b000000cea2422cbc70bc000000080")
			batch := runGeneratedMutationRequest(t, ctx, main, 84, request, nil)
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse || batch.done != nil {
				t.Fatal("foreign item flags published inventory")
			}
			assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenItemStateFlags)
			after, err := source.ItemByRuntimeKey(ctx, key)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("foreign item changed", before, after, err)
			}
		})
	}
}

func TestNativeItemStateFlagsPreserveImportedMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	meta0, order, rawFlags := 1, 24, 0x144
	const key = "60000019d4484597"
	item, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: 36375, Bucket: "primary", Container: "backpack", StackCount: 1, SelectedRef: &db.SelectedItemReferenceInput{Slot: 93, Meta0: &meta0, ItemOrder: &order, Meta2: &rawFlags, Source: "legacy-flags-test"}})
	if err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "legacy-flags", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	itemKey, _ := parseHexUint64(item.RuntimeKeyHex)
	// The native sender carries only the low byte. It preserves unknown bits2
	// and6 while the persistent projection also retains the imported high bits.
	batch := runGeneratedMutationRequest(t, ctx, main, 85, testItemStateFlagsPayload(itemKey, 36375, 0x45), nil)
	assertPublishedItemFlags(t, batch, key, 0x145)
	assertItemFlagsSuccess(t, (<-main.outbound).messages[0].payload)
	ref, err := store.SelectedItemReference(ctx, character.ID, key)
	if err != nil || ref.Meta2 == nil || *ref.Meta2 != rawFlags || *ref.Meta0 != meta0 || *ref.ItemOrder != order {
		t.Fatal("native lock replaced unrelated imported reference metadata", ref, err)
	}
}

func TestTrackedProjectionPreservesAbsentAndUnrelatedFlags(t *testing.T) {
	t.Parallel()
	meta0, order, flags := 4, 27, 0x142
	refs := []db.SelectedItemReference{{RuntimeKeyHex: "6000000000000001", RawBAPKind: 38747, Slot: 278, Meta0: &meta0, ItemOrder: &order, Meta2: &flags}}
	items := []db.Item{{RuntimeKeyHex: refs[0].RuntimeKeyHex, Locked: true}}
	for _, trial := range []struct {
		states map[string]bool
		want   int32
	}{
		{nil, 0x143},
		{map[string]bool{refs[0].RuntimeKeyHex: false}, 0x141},
		{map[string]bool{refs[0].RuntimeKeyHex: true}, 0x143},
	} {
		entries, err := storedReferenceEntries(items, refs, trial.states, investment.SelectedReferenceCapacity)
		if err != nil || entries[278].Meta[2] == nil || *entries[278].Meta[2] != trial.want || *entries[278].Meta[0] != 4 || *entries[278].Meta[1] != 27 || flags != 0x142 {
			t.Fatal("tracking projection changed unrelated or source metadata", entries[278], err)
		}
	}
}

func testItemStateFlagsPayload(key uint64, kind uint16, flags int32) []byte {
	var writer SchemaBitWriter
	writer.WriteUint(uint64(GeneratedTokenItemStateFlags), 16)
	writer.WriteBit(true)
	writer.WriteUint(key, 64)
	writer.WriteUint(uint64(kind), 16)
	writer.WriteUint(uint64(uint32(flags)^0x80000000), 32)
	return writer.Bytes()
}

func assertPublishedItemFlags(t *testing.T, batch outboundBatch, key string, want int32) {
	t.Helper()
	if batch.done == nil {
		t.Fatal("inventory publication was not awaited")
	}
	itemKey, err := parseHexUint64(key)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, message := range batch.messages {
		if message.msgID != MsgResourceList {
			t.Fatal("unexpected pre-publication response", message.msgID)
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
				_, refs, _, err := decodeSelectedReferencePrefix(child.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, ref := range refs {
					if ref.Key != nil && *ref.Key == itemKey {
						found = true
						if ref.Meta[2] == nil || *ref.Meta[2] != want {
							t.Fatal("published flags do not match committed desired state", ref, want)
						}
					}
				}
			}
		}
	}
	if !found {
		t.Fatal("publication omitted exact owned item")
	}
}

func assertItemFlagsSuccess(t *testing.T, payload []byte) {
	t.Helper()
	reader := newBubbleReader(payload)
	if reader.u(16) != StatusOK || reader.u(16) != uint64(GeneratedTokenItemStateFlags) || reader.u(4) != 1 {
		t.Fatal("invalid item flags success")
	}
	reader.u(32)
	if !reader.padding() {
		t.Fatal("invalid success padding")
	}
}

func TestOrbisLockUsesPublishedItemIdentity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	const key = 0x60000019d4484597
	// Raze-Lighter's PS4 compact index is 0x1418. Its shared definition
	// retains the inventory-rule identity 0x9421.
	item, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: "60000019d4484597", PublicHash: 4100639365, RawBAPKind: 0x9421, Bucket: "heavy", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "orbis-lock", role: "main", server: &Server{Store: store, clientBuild: bapwire.ClientBuildOrbis56578}, outbound: make(chan outboundBatch, 2)}
	batch := runGeneratedMutationRequest(t, ctx, main, 42, testItemStateFlagsPayload(key, 0x9418, 1), nil)
	assertItemFlagsSuccess(t, (<-main.outbound).messages[0].payload)
	if batch.messages[0].msgID != MsgResourceList {
		t.Fatal("missing inventory publication")
	}
	updated, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || !updated.Locked {
		t.Fatal("native item lock did not persist", err)
	}
}
