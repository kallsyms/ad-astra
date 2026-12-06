package bap

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestCommittedInventoryMutationUsesOwnedStateAfterEnqueue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "mutation.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "mutation", "1456", "Inventory")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan", Race: "human", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	c := created.Character
	if err = store.SelectCharacter(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	// This real item happens to have the Sterling trial's key. Old alias code
	// must not relabel it to a different instance in generated or queued state.
	const retained = "60000019d5b18807"
	const consumed = "6000000000012345"
	const replacement = "6000000000012346"
	for _, key := range []string{retained, consumed} {
		_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x954b, Bucket: "materials", Container: "backpack", StackCount: 3})
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = store.UpdateCharacterProgression(ctx, c.ID, map[string]any{"fixture_runtime_key_aliases": map[string]string{retained: replacement}, "last_destination": "venus"})
	if err != nil {
		t.Fatal(err)
	}
	next := db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: c.ID, RuntimeKeyHex: replacement, RawBAPKind: 0x8149, Bucket: "legs", Container: "backpack", StackCount: 1}
	if _, err = store.ReplaceDebugItem(ctx, c.ID, consumed, &next); err != nil {
		t.Fatal(err)
	}
	session := &Session{id: "mutation", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2), nextAppSequence: 10}
	mutation := InventoryMutation{CharacterID: c.ID, ParentKeyHex: account.ParentKeyHex, OldRuntimeKeyHex: consumed, RuntimeKeyHex: replacement, RawBAPKind: 0x8149, Sequence: 17}
	raw, _ := json.Marshal(mutation)
	if err = session.dispatchDebugEvent(ctx, DebugEvent{Type: "item_received_bundle", Payload: raw}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 1 || batch.messages[0].msgID != MsgResourceList {
		t.Fatal("admin mutation must publish owned state without an unsolicited request completion")
	}
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	parentKey, charKey, err := ownedInvestmentKeys(ctx, store, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if parentKey == defaultAccountParentKey || charKey == selectedCharacterResourceKey {
		t.Fatal("test requires nondefault identities")
	}
	parent := list.Parents[0]
	if parent.Key != parentKey || parent.Sequence != 17 {
		t.Fatalf("foreign parent: %+v", parent)
	}
	seen := map[uint64]ResourceChild{}
	for _, child := range parent.Children {
		if child.Token == runtimeItemChildToken {
			seen[child.Key] = child
		}
		if child.Token == selectedCharacterSummaryChildToken {
			if child.Key != charKey {
				t.Fatal("historical character identity")
			}
			fields, err := selectedFieldSpans(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			if fields[6].Present || fields[7].Present {
				t.Fatal("inventory mutation resets activity preparation or participation")
			}
			if !fields[11].Present {
				t.Fatal("owned history omitted")
			}
		}
	}
	for _, key := range []string{retained, replacement} {
		k, _ := parseHexUint64(key)
		state, err := DecodeRuntimeItemState(seen[k].Body)
		if err != nil || state.Key != k {
			t.Fatalf("owned item changed: %s %v", key, err)
		}
	}
	old, _ := parseHexUint64(consumed)
	if row, ok := seen[old]; !ok || len(row.Body) != 0 {
		t.Fatal("consumed item tombstone missing")
	}
	// Reordered notification for an item already consumed must not resurrect it.
	mutation.RuntimeKeyHex = consumed
	if _, _, err = BuildInventoryMutationResourcesForBuild(ctx, store, mutation, bapwire.ClientBuildOrbis56578); err == nil {
		t.Fatal("stale creation accepted")
	}
	mutation.RuntimeKeyHex = replacement
	mutation.OldRuntimeKeyHex = retained
	if _, _, err = BuildInventoryMutationResourcesForBuild(ctx, store, mutation, bapwire.ClientBuildOrbis56578); err == nil {
		t.Fatal("existing item tombstoned")
	}
	mutation.OldRuntimeKeyHex = consumed
	mutation.ParentKeyHex = "4000000000000001"
	if _, _, err = BuildInventoryMutationResourcesForBuild(ctx, store, mutation, bapwire.ClientBuildOrbis56578); err == nil {
		t.Fatal("foreign parent accepted")
	}
}

func TestEnqueuePreservesExplicitSiblingResourceIdentity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "siblings.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "warlock", Race: "human", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	if err = store.SelectCharacter(ctx, created.Character.ID); err != nil {
		t.Fatal(err)
	}
	account, err := store.Account(ctx, created.Character.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	key, _ := parseHexUint64(created.Character.RuntimeKeyHex)
	body, err := fixtureAccountInvestmentResources(ctx, store, account, key, 1)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	if err = session.enqueue(ctx, outboundEncryptedMessage(MsgResourceList, 1, body)); err != nil {
		t.Fatal(err)
	}
	sent := (<-session.outbound).messages[0].payload
	if !bytes.Equal(body, sent) {
		t.Fatal("queue aliased a real sibling matching the historical character key")
	}
	list, _ := ParseResourceListPayload(sent)
	fields, err := scanSelectedSchemaState(newBubbleReader(list.Parents[0].Children[0].Body), SchemaAccountInvestment, -1, 0, true)
	if err != nil || fields[1].Children[0].Value != 2 {
		t.Fatal("owned siblings missing", err)
	}
}
