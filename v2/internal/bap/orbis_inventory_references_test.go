package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisReferenceProjectionRetainsBucketPositionAndMetadata(t *testing.T) {
	items := []db.Item{
		{RuntimeKeyHex: "6000000000000001", Bucket: "quest", Container: "inventory", Locked: true},
		{RuntimeKeyHex: "6000000000000002", Bucket: "artifact", Container: "inventory"},
		{RuntimeKeyHex: "6000000000000003", Bucket: "bounty", Container: "inventory"},
		{RuntimeKeyHex: "6000000000000004", Bucket: "primary", Container: "postmaster"},
	}
	quantity, order, flags := 1, 57, 0
	refs := []db.SelectedItemReference{
		{RuntimeKeyHex: items[0].RuntimeKeyHex, RawBAPKind: 0xa202, Slot: 280, Meta0: &quantity, ItemOrder: &order, Meta2: &flags},
		{RuntimeKeyHex: items[1].RuntimeKeyHex, RawBAPKind: 0x90b4, Slot: 277},
		{RuntimeKeyHex: items[2].RuntimeKeyHex, RawBAPKind: 0x9000, Slot: 265},
		{RuntimeKeyHex: items[3].RuntimeKeyHex, RawBAPKind: 0x93f1, Slot: 190},
	}
	canonical, err := storedReferenceEntries(items, refs, map[string]bool{items[0].RuntimeKeyHex: true}, investment.SelectedReferenceCapacity)
	if err != nil {
		t.Fatal(err)
	}
	native, err := orbisStoredReferenceEntries(items, refs, map[string]bool{items[0].RuntimeKeyHex: true}, nil)
	if err != nil || len(native) != 340 {
		t.Fatal("native character references", err)
	}
	for source, target := range map[int]int{280: 292, 277: 289, 265: 277, 190: 190} {
		got := native[target]
		got.Slot = source
		if !reflect.DeepEqual(got, canonical[source]) {
			t.Fatal("native projection changed owned identity, order, lock or tracking", source, target)
		}
	}
	for _, slot := range []int{280, 320, 321, 339} {
		if native[slot].Key == nil || *native[slot].Key != 0 || native[slot].Kind == nil || *native[slot].Kind != 0x7fff {
			t.Fatal("full native refresh failed to explicitly clear a reference", slot)
		}
	}
	if refs[0].Slot != 280 || *refs[0].ItemOrder != order || *refs[0].Meta2 != flags {
		t.Fatal("wire projection mutated canonical references")
	}
	refs[0].Slot = 268 // Quest identity cannot borrow the Artifact source range.
	if _, err := orbisStoredReferenceEntries(items, refs, nil, nil); err == nil {
		t.Fatal("wrong canonical bucket was silently reinterpreted")
	}
}

func TestOrbisResultsReserveRequiresExactPendingAwardReference(t *testing.T) {
	const key = "6000000000000001"
	items := []db.Item{{RuntimeKeyHex: key, Bucket: "primary", Container: "inventory"}}
	refs := []db.SelectedItemReference{{RuntimeKeyHex: key, Slot: 163, RawBAPKind: 0x93f1}}
	award := db.ActivityAward{DeferItemsUntilReturn: true, Items: []db.GrantItemInput{{RuntimeKeyHex: key,
		SelectedRef: &db.SelectedItemReferenceInput{RuntimeKeyHex: key, Slot: 163}}}}
	entries, err := orbisStoredReferenceEntries(items, refs, nil, []db.ActivityAward{award})
	if err != nil || entries[163].Key == nil || *entries[163].Key != 0x6000000000000001 {
		t.Fatal("actual deferred Results reward lost its installed reserve", err)
	}
	if _, err := orbisStoredReferenceEntries(items, refs, nil, nil); err == nil {
		t.Fatal("ordinary item borrowed the reward reserve without a pending receipt")
	}
	award.Items[0].SelectedRef.Slot = 164
	if _, err := orbisStoredReferenceEntries(items, refs, nil, []db.ActivityAward{award}); err == nil {
		t.Fatal("pending award authorized a different reserved slot")
	}
	award.Items[0].SelectedRef.Slot = 163
	refs[0].Slot = 93
	entries, err = orbisStoredReferenceEntries(items, refs, nil, nil)
	if err != nil || entries[163].Key == nil || *entries[163].Key != 0 || entries[93].Key == nil || *entries[93].Key == 0 {
		t.Fatal("ordinary return did not clear Results and retain the item", err)
	}
}

func TestOrbisOrdinaryOwnedWretchedQuestPublishesInNativeQuestRange(t *testing.T) {
	ctx := t.Context()
	store, account, character := newQuestMutationTestStore(t, ctx)
	const key = "60000000000000ee"
	const public = uint32(16529350)
	definition, known := investment.APIItemByHash(public)
	if !known {
		t.Fatal("source-qualified Wretched step unavailable")
	}
	if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID,
		RuntimeKeyHex: key, PublicHash: int64(public), RawBAPKind: int(definition.RawKind), Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: key,
		EventID: "source-fixture-owned-step-zero", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: 1409124754, Value: 0}}}); err != nil {
		t.Fatal(err)
	}
	before, err := store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	canonicalSlot := -1
	for _, reference := range before {
		if reference.RuntimeKeyHex == key {
			canonicalSlot = reference.Slot
		}
	}
	if canonicalSlot < 278 || canonicalSlot >= 310 {
		t.Fatal("ordinary Store fixture has no canonical quest membership")
	}
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	rows, err := orbisCharacterRows(ctx, store, characterKey)
	if err != nil {
		t.Fatal(err)
	}
	assertProfile := func(body []byte) {
		t.Helper()
		spans := orbisInvestmentSpans(t, body, SchemaSelectedCharacter)
		members := spans[3].Children[1].Children
		if len(members) != 340 || !spans[12].Present {
			t.Fatalf("native membership children=%d, scalar vector present=%v", len(members), spans[12].Present)
		}
		target := canonicalSlot - 278 + 290
		if members[target].Children[0].Value != uint64(uint16(8445)^0x8000) || members[target].Children[1].Value != 0x60000000000000ee {
			t.Fatal("owned Wretched step is outside its native quest range", target)
		}
	}
	assertProfile(rows[0].Body)
	// The same normal mutation publication must use the same native range.
	payload, err := BuildQuestInventoryUpdateForBuild(ctx, store, character.ID, 8, nil, false, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, child := range list.Parents[0].Children {
		if child.Token == orbisProfileChecksum {
			assertProfile(child.Body)
		}
	}
	after, err := store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("Orbis projection changed persisted canonical references", err)
	}
}

func TestOrbisImportedOrnamentKeepsItsCharacterBucket(t *testing.T) {
	dust, known := investment.APIItemByHash(110672197)
	if !known || dust.BucketHash != investment.OrbisOrnamentBucket {
		t.Fatal("Silver Dust has no installed ornament definition")
	}
	item := db.Item{RuntimeKeyHex: "6000000000000042", RawBAPKind: int(dust.RawKind),
		PublicHash: int64(dust.Hash), Bucket: investment.BucketName(dust.BucketHash), Container: "backpack"}
	count := 125
	ref := db.SelectedItemReference{RuntimeKeyHex: item.RuntimeKeyHex, RawBAPKind: item.RawBAPKind,
		Slot: 331, Meta0: &count}
	entries, err := orbisStoredReferenceEntries([]db.Item{item}, []db.SelectedItemReference{ref}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	entry := entries[261]
	if entry.Key == nil || *entry.Key != 0x6000000000000042 || entry.Meta[0] == nil || *entry.Meta[0] != 125 {
		t.Fatal("last ornament slot lost imported stack or instance identity", entry)
	}
	if entries[262].Key == nil || *entries[262].Key != 0 {
		t.Fatal("ornament entered adjacent bounty range")
	}
}
