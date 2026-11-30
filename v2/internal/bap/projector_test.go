package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Identity of the explicitly seeded local fixture account.
const defaultAccountParentKey = 0x4000000007bad13f

func TestProjectCharacterInventoryRetainsOrderBeyondReferenceCapacity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	order := 5000
	item, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account", CharacterID: "titan-light8",
		RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1,
		SelectedRef: &db.SelectedItemReferenceInput{Slot: 95, ItemOrder: &order},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []bool{false, true} {
		if removed {
			if _, err := store.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
				t.Fatal(err)
			}
		}
		payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 1)
		if err != nil {
			t.Fatal(err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		child, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
		if !ok {
			t.Fatal("selected-character snapshot missing")
		}
		fields, err := selectedFieldSpans(child.Body)
		if err != nil {
			t.Fatal(err)
		}
		// Native +0x30 is a biased signed order, independent of the 320 slots.
		start := fields[3].Start
		if readMSBUintBits(child.Body, start, 2) != 3 {
			t.Fatal("snapshot omitted the shared order")
		}
		if got := readMSBUintBits(child.Body, start+2, 32); got != 0x80000000+5001 {
			t.Fatalf("removed=%v: wire next order = %#x, want biased 5001", removed, got)
		}
	}
}

func TestProjectCharacterInventoryAppliesInvestmentUnlockFlagOverrides(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	baselinePayload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x62)
	if err != nil {
		t.Fatal(err)
	}
	baselineList, err := ParseResourceListPayload(baselinePayload)
	if err != nil {
		t.Fatal(err)
	}
	baseline, ok := findResourceChild(baselineList, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("baseline selected-character body missing")
	}
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		investment.UnlockFlagProgressionKey: map[string]uint8{"62": 7, "70": 5, "879": 3},
	}); err != nil {
		t.Fatal(err)
	}

	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x63)
	if err != nil {
		t.Fatal(err)
	}
	values, err := CharacterUnlockFlagValues(payload)
	if err != nil {
		t.Fatal(err)
	}
	if values[62] != 7 || values[70] != 5 || values[879] != 3 {
		t.Fatalf("projected values 62/70/879 = %d/%d/%d", values[62], values[70], values[879])
	}
	projectedList, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	projected, ok := findResourceChild(projectedList, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("projected selected-character body missing")
	}
	want := append([]byte(nil), baseline.Body...)
	spans, err := selectedFieldSpans(want)
	if err != nil {
		t.Fatal(err)
	}
	anchor := spans[11].Start + 2
	writeMSBUintBits(want, anchor+62*3, 2, 3)
	writeMSBUintBits(want, anchor+70*3, 2, 2)
	writeMSBUintBits(want, anchor+879*3, 2, 1)
	if !bytes.Equal(projected.Body, want) {
		t.Fatal("unlock-flag projection changed selected-character bytes outside the requested source slots")
	}
}

func TestProjectCharacterInventoryAppliesUnlockFlagsToShortLayout(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination":                  "venus",
		investment.UnlockFlagProgressionKey: map[string]uint8{"70": 7, "879": 5},
	}); err != nil {
		t.Fatal(err)
	}

	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x64)
	if err != nil {
		t.Fatal(err)
	}
	values, err := CharacterUnlockFlagValues(payload)
	if err != nil {
		t.Fatal(err)
	}
	if values[70] != 7 || values[879] != 5 {
		t.Fatalf("short-layout values 70/879 = %d/%d", values[70], values[879])
	}
}

func TestLoadVenusMissionInventoryFixture(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Venus mission inventory fixture not loaded")
	}
	if fixture.SourcePath != venusMissionInventoryFixtureSource ||
		fixture.FrameOrder != venusMissionInventoryFixtureFrame ||
		fixture.Context != 2 ||
		fixture.List.ParentCount() != 1 ||
		fixture.List.ChildCount() != 68 ||
		len(fixture.Payload) != 32274 {
		t.Fatalf("Venus mission inventory fixture = %+v parents=%d children=%d len=%d",
			fixture, fixture.List.ParentCount(), fixture.List.ChildCount(), len(fixture.Payload))
	}
}

func TestLoadReefUnlockedInventoryFixture(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureReefUnlockedInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Reef-unlocked inventory fixture not loaded")
	}
	if fixture.SourcePath != reefUnlockedInventoryFixtureSource ||
		fixture.FrameOrder != reefUnlockedInventoryFixtureFrame ||
		fixture.Context != 2 ||
		fixture.List.ParentCount() != 1 ||
		fixture.List.ChildCount() != 60 ||
		len(fixture.Payload) != 30407 {
		t.Fatalf("Reef-unlocked inventory fixture = %+v parents=%d children=%d len=%d",
			fixture, fixture.List.ParentCount(), fixture.List.ChildCount(), len(fixture.Payload))
	}
	selected, ok := findResourceChild(fixture.List, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok || len(selected.Body) != 20416 {
		t.Fatalf("Reef-unlocked selected child missing or wrong size")
	}
	if !hasItemReferenceKind(selected.Body, 0x60000019d7ceb518, 0x98e6) {
		t.Fatal("Reef-unlocked fixture is missing the captured 0x98e6 selected reference")
	}
	if _, ok := findRuntimeKind(fixture.List, 0x98e6); !ok {
		t.Fatal("Reef-unlocked fixture is missing the captured 0x98e6 runtime row")
	}
}

func TestLoadReefPreUnlockInventoryFixture(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureReefPreUnlockInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Reef pre-unlock inventory fixture not loaded")
	}
	if fixture.SourcePath != reefPreUnlockInventoryFixtureSource ||
		fixture.FrameOrder != reefPreUnlockInventoryFixtureFrame ||
		fixture.Context != 2 ||
		fixture.List.ParentCount() != 1 ||
		len(fixture.Payload) != 31868 {
		t.Fatalf("Reef pre-unlock inventory fixture = %+v parents=%d children=%d len=%d",
			fixture, fixture.List.ParentCount(), fixture.List.ChildCount(), len(fixture.Payload))
	}
	selected, ok := findResourceChild(fixture.List, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok || len(selected.Body) != 20338 {
		t.Fatalf("Reef pre-unlock selected child missing or wrong size")
	}
	if !hasItemReferenceKind(selected.Body, 0x60000019d7afb182, 0x98e0) {
		t.Fatal("Reef pre-unlock fixture is missing Eye of a Gate Lord 0x98e0")
	}
}

func countItemReference(body []byte, key uint64, kind uint16) int {
	bitLen := len(body) * 8
	count := 0
	for keyBit := itemReferenceKindBeforeKey; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != key {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		if readMSBUintBits(body, kindBit, itemKindBitWidth) == uint64(kind) {
			count++
		}
	}
	return count
}

func TestProjectCharacterInventoryReflectsChangedItemDefinition(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture(DefaultCharacterInventoryFixtureName)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("default character inventory fixture was not loaded")
	}
	if fixture.Name != DefaultCharacterInventoryFixtureName ||
		fixture.SourcePath != defaultCharacterInventoryFixtureSource ||
		fixture.FrameOrder != defaultCharacterInventoryFixtureFrame {
		t.Fatalf("fixture metadata = %+v", fixture)
	}
	if fixture.List.ChildCount() != 22 {
		t.Fatalf("fixture child count = %d, want 22", fixture.List.ChildCount())
	}

	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	baselinePayload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x37)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredInventory(t, store, "titan-light8", baselinePayload)
	if _, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RuntimeKeyHex:  "60000019d4579372",
		PublicHash:     0x1cba8a98,
		RawBAPKind:     0x8e0f,
		Name:           "KHVOSTOV 7G-02 rewrite probe",
		Bucket:         "primary",
		Container:      "backpack",
		PowerLevel:     8,
		StackCount:     1,
	}); err != nil {
		t.Fatal(err)
	}
	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x90)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	if parent.Sequence != 0x90 || parent.Flags != 0 {
		t.Fatalf("owned parent sequence/flags = %#x/%#x", parent.Sequence, parent.Flags)
	}
	if childCount := len(parent.Children); childCount != 22 {
		t.Fatalf("owned child count = %d, want 22", childCount)
	}
	foundRuntime := false
	foundReference := false
	for _, child := range parent.Children {
		if child.Token == runtimeItemChildToken && child.Key == 0x60000019d4579372 {
			foundRuntime = true
			if bytes.Count(child.Body, []byte{0}) == len(child.Body) {
				t.Fatal("owned runtime item row is all zeroes")
			}
			if got := readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth); got != 0x8e0f {
				t.Fatalf("rewritten runtime item kind = %#x, want 0x8e0f", got)
			}
		}
		if child.Token != runtimeItemChildToken && hasItemReferenceKind(child.Body, 0x60000019d4579372, 0x8e0f) {
			foundReference = true
		}
	}
	if !foundRuntime {
		t.Fatal("owned projection did not include rewritten Khvostov runtime row")
	}
	if !foundReference {
		t.Fatal("owned projection did not rewrite any non-item Khvostov references")
	}
}

func TestProjectCharacterInventoryRewritesPersistedQuestProgress(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	itemOrder := 100
	meta2 := 0
	if _, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RuntimeKeyHex:  "60000019d45798ec",
		PublicHash:     0x311c2f0e,
		RawBAPKind:     0x98ba,
		Name:           "Nothing Left but the Fall / The Last Array",
		Bucket:         "quest",
		Container:      "inventory",
		StackCount:     1,
		SelectedRef: &db.SelectedItemReferenceInput{
			CharacterID:   "titan-light8",
			RuntimeKeyHex: "60000019d45798ec",
			RawBAPKind:    0x98ba,
			Slot:          278,
			NextItemOrder: 101,
			ItemOrder:     &itemOrder,
			Meta2:         &meta2,
			Source:        "projector-test",
		},
	}); err != nil {
		t.Fatal(err)
	}

	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x3c)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	if parent.Sequence != 0x3c {
		t.Fatalf("projected sequence = %#x, want 0x3c", parent.Sequence)
	}
	if childCount := len(parent.Children); childCount != 22 {
		t.Fatalf("owned child count with selected quest overlay = %d, want 22", childCount)
	}

	foundRuntime := false
	foundSelected := false
	oldSelectedRefs := 0
	for _, child := range parent.Children {
		if child.Token == runtimeItemChildToken && child.Key == 0x60000019d45798ec {
			foundRuntime = true
			if got := readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth); got != 0x98ba {
				t.Fatalf("rewritten quest kind = %#x, want 0x98ba", got)
			}
			if got := binary.BigEndian.Uint16(child.Body[questRuntimeTailSelectorOffset : questRuntimeTailSelectorOffset+2]); got != 0x1b6b {
				t.Fatalf("rewritten quest tail selector = %#x, want 0x1b6b", got)
			}
		}
		if child.Token != runtimeItemChildToken && hasItemReferenceKind(child.Body, 0x60000019d45798ec, 0x98ba) {
			foundSelected = true
		}
		if child.Token != runtimeItemChildToken {
			oldSelectedRefs += countItemReference(child.Body, 0x60000019d45798ec, 0x975b)
		}
	}
	if !foundRuntime {
		t.Fatal("owned projection did not include rewritten quest runtime row")
	}
	if !foundSelected {
		t.Fatal("owned projection did not include selected reference for rewritten quest")
	}
	if oldSelectedRefs != 0 {
		t.Fatalf("old 0x975b selected references remained: %d", oldSelectedRefs)
	}
	assertStoredInventory(t, store, "titan-light8", payload)
}

func TestProjectCharacterInventoryUsesMoonFixtureForLastDestination(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonUnlockedInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("moon unlocked inventory fixture was not loaded")
	}
	if fixture.Name != ResourceFixtureMoonUnlockedInventory ||
		fixture.SourcePath != moonUnlockedInventoryFixtureSource ||
		fixture.FrameOrder != moonUnlockedInventoryFixtureFrame {
		t.Fatalf("moon fixture metadata = %+v", fixture)
	}
	if fixture.List.ChildCount() != 47 {
		t.Fatalf("moon fixture child count = %d, want 47", fixture.List.ChildCount())
	}

	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination": "moon",
		"orbit_background": "moon",
	}); err != nil {
		t.Fatal(err)
	}
	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x1af)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredInventory(t, store, "titan-light8", payload)
}

func TestProjectCharacterInventoryAppendsDBOnlyItems(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RuntimeKeyHex:  "60000019d4000001",
		PublicHash:     0x4bf4be3f,
		RawBAPKind:     0x8825,
		Name:           "Debug Heavy",
		Bucket:         "heavy",
		Container:      "vault",
		PowerLevel:     160,
		StackCount:     1,
	}); err != nil {
		t.Fatal(err)
	}

	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x91)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if childCount := list.ChildCount(); childCount != 23 {
		t.Fatalf("owned child count with DB-only item = %d, want 23", childCount)
	}
	found := false
	var capturedWeaponTemplate []byte
	fixture, ok, err := LoadNamedResourceFixture(DefaultCharacterInventoryFixtureName)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("default character inventory fixture was not loaded")
	}
	for _, child := range fixture.List.Parents[0].Children {
		if child.Token == runtimeItemChildToken && child.Key == 0x60000019d4579372 {
			capturedWeaponTemplate = append([]byte(nil), child.Body...)
			break
		}
	}
	if capturedWeaponTemplate == nil {
		t.Fatal("default fixture is missing captured Khvostov weapon template")
	}
	for _, child := range list.Parents[0].Children {
		if child.Token == runtimeItemChildToken && child.Key == 0x60000019d4000001 {
			found = true
			if got := readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth); got != 0x8825 {
				t.Fatalf("appended item kind = %#x, want 0x8825", got)
			}
			state, e := DecodeRuntimeItemState(child.Body)
			if e != nil || state.Talents.XP != ([3]int32{}) || state.RawKind != 0x8825 {
				t.Fatal("new weapon borrowed captured state", e)
			}
		}
	}
	if !found {
		t.Fatal("owned projection did not append DB-only item")
	}
}

func TestProjectD1ShowcaseSeedIncludesIconicWeaponsAndQuests(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "d1-showcase")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x92)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if childCount := list.ChildCount(); childCount != 41 {
		t.Fatalf("showcase projected child count = %d, want 41", childCount)
	}

	want := map[uint64]struct {
		kind     uint16
		selector int16
	}{
		0x60000019d4579372: {kind: 0x88ad},
		0x60000019d4484597: {kind: 0x881d},
		0x60000019d600000d: {kind: 0x8825},
		0x60000019d6000012: {kind: 0x98e5, selector: 922},
		0x60000019d6000015: {kind: 0x98e6, selector: 923},
		0x60000019d6000016: {kind: 0x980e, selector: 682},
	}
	for _, child := range list.Parents[0].Children {
		expected, ok := want[child.Key]
		if !ok || child.Token != runtimeItemChildToken {
			continue
		}
		if got := uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth)); got != expected.kind {
			t.Fatalf("showcase key %#x kind = %#x, want %#x", child.Key, got, expected.kind)
		}
		if expected.kind >= 0x9700 && expected.selector != 0 {
			state, err := DecodeRuntimeItemState(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			if got := state.ValueSelectors[0]; got != expected.selector {
				t.Fatalf("showcase key %#x selector = %d, want %d", child.Key, got, expected.selector)
			}
		}
		delete(want, child.Key)
	}
	if len(want) != 0 {
		t.Fatalf("showcase projection missing runtime keys: %#v", want)
	}
}

func TestProjectCreatedCharacterInitialResourcesRewritesRuntimeKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.CreateCharacter(ctx, db.CreateCharacterInput{
		Class:          "warlock",
		Race:           "human",
		Gender:         "masculine",
		AppearanceJSON: `{"source":"first"}`,
	}); err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateCharacter(ctx, db.CreateCharacterInput{
		Class:          "hunter",
		Race:           "human",
		Gender:         "masculine",
		AppearanceJSON: `{"source":"second"}`,
	})
	if err != nil {
		t.Fatal(err)
	}

	payload, err := ProjectCreatedCharacterInitialResources(ctx, store, second.Character.ID, 0x44)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 14 {
		t.Fatalf("create resource counts = parents %d children %d, want 1/14", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Sequence != 0x44 || parent.Key != defaultAccountParentKey {
		t.Fatalf("create resource parent = %+v", parent)
	}
	newCharacterKey, err := parseHexUint64(second.Character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	var oldCharacterKey [8]byte
	binary.BigEndian.PutUint64(oldCharacterKey[:], capturedCreateCharacterKey)
	if bytes.Contains(payload, oldCharacterKey[:]) {
		t.Fatal("projected create resources still contain captured character key")
	}
	foundSelected := false
	itemRows := 0
	for _, child := range parent.Children {
		if child.Key == newCharacterKey {
			foundSelected = true
		}
		if child.Token == runtimeItemChildToken {
			itemRows++
		}
	}
	if !foundSelected {
		t.Fatal("projected create resources did not target the new character key")
	}
	if itemRows != len(second.Items) {
		t.Fatalf("runtime item rows = %d, want %d", itemRows, len(second.Items))
	}
}

func TestLoadBootstrapResourceFixture(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture(BootstrapResourceFixtureName)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("bootstrap resource fixture was not loaded")
	}
	if fixture.Name != BootstrapResourceFixtureName ||
		fixture.SourcePath != bootstrapResourceFixtureSource ||
		fixture.FrameOrder != bootstrapResourceFixtureFrame ||
		fixture.Context != 1 {
		t.Fatalf("bootstrap fixture metadata = %+v", fixture)
	}
	if len(fixture.Payload) != 17285 {
		t.Fatalf("bootstrap fixture payload len = %d, want 17285", len(fixture.Payload))
	}
	if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != 1 {
		t.Fatalf("bootstrap fixture counts = parents %d children %d, want 1/1", fixture.List.ParentCount(), fixture.List.ChildCount())
	}
	parent := fixture.List.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x36 || parent.Flags != 1 {
		t.Fatalf("bootstrap fixture parent = %+v", parent)
	}
	child := parent.Children[0]
	if child.Token != accountSummaryChildToken || child.Key != defaultAccountParentKey || len(child.Body) != 17244 {
		t.Fatalf("bootstrap fixture child = token 0x%x key 0x%x len %d", child.Token, child.Key, len(child.Body))
	}
}

func TestLoadGeneratedResourceSideEffectFixtures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		payloadLen int
		children   int
	}{
		{ResourceFixtureTowerSolo02BEFirst, 190, 3, 179, 1},
		{ResourceFixtureTowerSoloAckGateOne, 197, 4, 177, 2},
		{ResourceFixtureTowerSoloAckGateTwo, 198, 5, 2092, 2},
		{ResourceFixtureTowerSolo02BEDeferredOne, 205, 6, 46, 1},
		{ResourceFixtureTowerSolo02BEDeferredTwo, 206, 7, 128, 1},
		{ResourceFixtureTowerSolo0068Director, 213, 8, 61, 1},
		{ResourceFixtureTowerSoloPostDirectorOne, 237, 9, 45, 1},
		{ResourceFixtureTowerSoloPostDirectorTwo, 238, 10, 103, 1},
		{ResourceFixtureTowerSoloActivityPrepOne, 302, 11, 44, 1},
		{ResourceFixtureTowerSoloActivityPrepTwo, 303, 12, 89, 1},
		{ResourceFixtureTowerSoloActivityPrepThree, 305, 13, 71, 1},
		{ResourceFixtureTowerSoloActivityPrepFour, 307, 14, 49, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatal("generated resource fixture was not loaded")
			}
			if fixture.Name != tt.name ||
				fixture.SourcePath != towerSoloGoldFixtureSource ||
				fixture.FrameOrder != tt.frameOrder ||
				fixture.Context != tt.context ||
				len(fixture.Payload) != tt.payloadLen {
				t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
			}
			if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != tt.children {
				t.Fatalf("fixture counts = parents %d children %d, want 1/%d", fixture.List.ParentCount(), fixture.List.ChildCount(), tt.children)
			}
		})
	}
}

func TestLoadMoonUnlockedCompanionResourceFixtures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		payloadLen int
		children   int
	}{
		{ResourceFixtureMoonUnlockedAckGateOne, 202, 4, 177, 2},
		{ResourceFixtureMoonUnlockedAckGateTwo, 203, 5, 2092, 2},
		{ResourceFixtureMoonUnlocked02BEDeferredOne, 210, 6, 46, 1},
		{ResourceFixtureMoonUnlocked02BEDeferredTwo, 211, 7, 184, 1},
		{ResourceFixtureMoonUnlocked0068Director, 217, 8, 61, 1},
		{ResourceFixtureMoonUnlockedPre2ASelected, 240, 9, 57, 1},
		{ResourceFixtureMoonUnlockedPost2ACompact, 259, 10, 45, 1},
		{ResourceFixtureMoonUnlockedPost2ASelected, 260, 11, 59, 1},
		{ResourceFixtureMoonUnlockedActivityPrepOne, 308, 12, 44, 1},
		{ResourceFixtureMoonUnlockedActivityPrepTwo, 309, 13, 89, 1},
		{ResourceFixtureMoonUnlockedActivityPrepThree, 311, 14, 71, 1},
		{ResourceFixtureMoonUnlockedActivityPrepFour, 313, 15, 49, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatal("moon companion fixture was not loaded")
			}
			if fixture.Name != tt.name ||
				fixture.SourcePath != moonUnlockedInventoryFixtureSource ||
				fixture.FrameOrder != tt.frameOrder ||
				fixture.Context != tt.context ||
				len(fixture.Payload) != tt.payloadLen {
				t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
			}
			if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != tt.children {
				t.Fatalf("fixture counts = parents %d children %d, want 1/%d", fixture.List.ParentCount(), fixture.List.ChildCount(), tt.children)
			}
		})
	}
}

func TestLoadMarsExclusionZoneInventoryFixture(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureMarsExclusionInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Mars Exclusion Zone inventory fixture was not loaded")
	}
	if fixture.Name != ResourceFixtureMarsExclusionInventory ||
		fixture.SourcePath != marsExclusionFixtureSource ||
		fixture.FrameOrder != 10848 ||
		fixture.Context != 2 ||
		len(fixture.Payload) != 31868 {
		t.Fatalf("Mars inventory fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() == 0 {
		t.Fatalf("Mars inventory fixture counts = parents %d children %d", fixture.List.ParentCount(), fixture.List.ChildCount())
	}
}

func TestProjectCharacterInventoryUsesMarsFixtureAndNodeRequirements(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination":            "mars",
		"destination_projection_mode": DestinationProjectionModeMarsExclusionZoneFullCompanions,
	}); err != nil {
		t.Fatal(err)
	}
	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x1af)
	if err != nil {
		t.Fatal(err)
	}
	values, err := CharacterUnlockFlagValues(payload)
	if err != nil {
		t.Fatal(err)
	}
	if values[70] != 3 || values[555] != 3 || values[556] != 3 {
		t.Fatalf("Mars visibility/node statuses 70/555/556 = %d/%d/%d, want 3/3/3", values[70], values[555], values[556])
	}
}

func TestLoadVenusMissionCompanionResourceFixtures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		payloadLen int
		children   int
	}{
		{ResourceFixtureVenusMission02BEFirst, 645, 3, 132, 1},
		{ResourceFixtureVenusMission02BESecond, 656, 4, 53, 1},
		{ResourceFixtureVenusMissionAckGateOne, 663, 5, 177, 2},
		{ResourceFixtureVenusMissionAckGateTwo, 664, 6, 2092, 2},
		{ResourceFixtureVenusMission02BEDeferredOne, 672, 7, 46, 1},
		{ResourceFixtureVenusMission02BEDeferredTwo, 673, 8, 128, 1},
		{ResourceFixtureVenusMission0068Director, 680, 9, 333, 1},
		{ResourceFixtureVenusMissionSelectionPrelude, 13625, 63, 71, 1},
		{ResourceFixtureVenusMissionSelectionOne, 13720, 64, 45, 1},
		{ResourceFixtureVenusMissionSelectionTwo, 13721, 65, 93, 1},
		{ResourceFixtureVenusMissionSelectionThree, 13754, 66, 53, 1},
		{ResourceFixtureVenusMissionSelectionFour, 13755, 67, 114, 2},
		{ResourceFixtureVenusMissionSelectionFive, 13765, 68, 45, 1},
		{ResourceFixtureVenusMissionSelectionSix, 13766, 69, 68, 1},
		{ResourceFixtureVenusMissionPostDirectorOne, 13798, 70, 45, 1},
		{ResourceFixtureVenusMissionPostDirectorTwo, 13799, 71, 48, 1},
		{ResourceFixtureVenusMissionActivityPrepOne, 13841, 72, 44, 1},
		{ResourceFixtureVenusMissionActivityPrepTwo, 13842, 73, 112, 1},
		{ResourceFixtureVenusMissionActivityPrepThree, 13844, 74, 71, 1},
		{ResourceFixtureVenusMissionActivityPrepFour, 13846, 75, 49, 1},
		{ResourceFixtureVenusMissionPreLatePeerState, 13865, 76, 65, 1},
		{ResourceFixtureVenusMissionLatePeerStateOne, 14086, 78, 61, 1},
		{ResourceFixtureVenusMissionLatePeerStateTwo, 14090, 79, 45, 1},
		{ResourceFixtureVenusMissionLatePeerStateThree, 14091, 80, 63, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatal("Venus mission companion fixture was not loaded")
			}
			if fixture.Name != tt.name ||
				fixture.SourcePath != venusMissionInventoryFixtureSource ||
				fixture.FrameOrder != tt.frameOrder ||
				fixture.Context != tt.context ||
				len(fixture.Payload) != tt.payloadLen {
				t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
			}
			if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != tt.children {
				t.Fatalf("fixture counts = parents %d children %d, want 1/%d", fixture.List.ParentCount(), fixture.List.ChildCount(), tt.children)
			}
		})
	}
}

func TestLoadCosmodromePatrolCompanionResourceFixtures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		payloadLen int
	}{
		{ResourceFixtureCosmodromePatrolPostDirectorOne, 13464, 54, 45},
		{ResourceFixtureCosmodromePatrolPostDirectorTwo, 13465, 55, 48},
		{ResourceFixtureCosmodromePatrolActivityPrepOne, 13538, 56, 44},
		{ResourceFixtureCosmodromePatrolActivityPrepTwo, 13539, 57, 112},
		{ResourceFixtureCosmodromePatrolActivityPrepThree, 13541, 58, 71},
		{ResourceFixtureCosmodromePatrolActivityPrepFour, 13543, 59, 49},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatal("Cosmodrome patrol companion fixture was not loaded")
			}
			if fixture.SourcePath != marsExclusionFixtureSource ||
				fixture.FrameOrder != tt.frameOrder ||
				fixture.Context != tt.context || len(fixture.Payload) != tt.payloadLen {
				t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
			}
		})
	}
}

func TestResourceFixtureCacheReturnsIndependentClones(t *testing.T) {
	t.Parallel()

	first, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionLatePeerStateOne)
	if err != nil || !ok {
		t.Fatalf("load first resource fixture: ok=%t err=%v", ok, err)
	}
	if len(first.Payload) == 0 || len(first.List.Parents) == 0 || len(first.List.Parents[0].Children) == 0 || len(first.List.Parents[0].Children[0].Body) == 0 {
		t.Fatal("resource fixture lacks cloneable payload data")
	}
	wantPayload := first.Payload[0]
	wantSequence := first.List.Parents[0].Sequence
	wantBody := first.List.Parents[0].Children[0].Body[0]
	first.Payload[0] ^= 0xff
	first.List.Parents[0].Sequence++
	first.List.Parents[0].Children[0].Body[0] ^= 0xff

	second, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionLatePeerStateOne)
	if err != nil || !ok {
		t.Fatalf("load cached resource fixture: ok=%t err=%v", ok, err)
	}
	if second.Payload[0] != wantPayload || second.List.Parents[0].Sequence != wantSequence || second.List.Parents[0].Children[0].Body[0] != wantBody {
		t.Fatal("cached resource fixture leaked caller mutations")
	}
}

func findResourceChild(list ResourceList, token uint32, key uint64) (ResourceChild, bool) {
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token == token && child.Key == key {
				return child, true
			}
		}
	}
	return ResourceChild{}, false
}

func hasItemReferenceKind(body []byte, targetKey uint64, rawKind uint16) bool {
	bitLen := len(body) * 8
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != targetKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		if kindBit >= 0 && readMSBUintBits(body, kindBit, itemKindBitWidth) == uint64(rawKind) {
			return true
		}
	}
	return false
}

func findRuntimeKind(list ResourceList, kind uint16) (ResourceChild, bool) {
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token == runtimeItemChildToken && len(child.Body)*8 >= itemKindBitOffset+itemKindBitWidth && uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth)) == kind {
				return child, true
			}
		}
	}
	return ResourceChild{}, false
}
