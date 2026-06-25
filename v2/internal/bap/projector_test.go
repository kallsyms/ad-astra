package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

func TestProjectRuntimeItemRowRewritesKnownBits(t *testing.T) {
	body := projectRuntimeItemRow(0x60000019d4579372, 0x8e0e)
	if len(body) != itemRowBodyLen {
		t.Fatalf("item row len = %d, want %d", len(body), itemRowBodyLen)
	}
	if got := readMSBUintBits(body, 0, 1); got != 1 {
		t.Fatalf("presence bit = %d, want 1", got)
	}
	if got := readMSBUintBits(body, 1, 64); got != 0x60000019d4579372 {
		t.Fatalf("runtime key bits = 0x%016x", got)
	}
	if got := readMSBUintBits(body, itemKindBitOffset, 16); got != 0x8e0e {
		t.Fatalf("item kind bits = 0x%04x, want 0x8e0e", got)
	}
}

func TestBuildItemReceivedResourceUpdate(t *testing.T) {
	payload, err := BuildItemReceivedResourceUpdate(ItemReceivedResourceUpdateInput{
		ParentKeyHex:  "4000000007bad13f",
		Sequence:      0x18b,
		RuntimeKeyHex: "60000019d5b18807",
		RawBAPKind:    0x954b,
	})
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 1 {
		t.Fatalf("resource counts = parents %d children %d, want 1/1", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x18b || parent.Flags != 1 {
		t.Fatalf("parent = %+v", parent)
	}
	child := parent.Children[0]
	if child.Token != runtimeItemChildToken || child.Key != 0x60000019d5b18807 || len(child.Body) != itemRowBodyLen {
		t.Fatalf("child = token 0x%x key 0x%x len %d", child.Token, child.Key, len(child.Body))
	}
	if got := readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth); got != 0x954b {
		t.Fatalf("item kind bits = 0x%04x, want 0x954b", got)
	}
}

func TestBuildItemReceivedBundleRewritesSelectedReference(t *testing.T) {
	payload, list, err := BuildItemReceivedBundle(ItemReceivedBundleInput{
		ParentKeyHex:  "4000000007bad13f",
		Sequence:      0x222,
		RuntimeKeyHex: "60000019d5beef00",
		RawBAPKind:    0x9550,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 518 {
		t.Fatalf("payload len = %d, want 518", len(payload))
	}
	sum := sha256.Sum256(payload)
	if got := hex.EncodeToString(sum[:]); got != "4c356d9670ba926b7fe9a60f90b6a76c7d57f0909eaa200bff055de12548b182" {
		t.Fatalf("payload sha256 = %s", got)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 2 {
		t.Fatalf("resource counts = parents %d children %d, want 1/2", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x222 {
		t.Fatalf("parent = %+v", parent)
	}
	selected := parent.Children[0]
	if selected.Token != selectedCharacterSummaryChildToken || selected.Key != 0x200000000ef35ec8 || len(selected.Body) != 306 {
		t.Fatalf("selected child = token 0x%x key 0x%x len %d", selected.Token, selected.Key, len(selected.Body))
	}
	if got := countItemReference(selected.Body, 0x60000019d5beef00, 0x9550); got != 1 {
		t.Fatalf("rewritten selected refs = %d, want 1", got)
	}
	if got := countItemReference(selected.Body, itemReceivedSterling954BSourceKey, itemReceivedSterling954BSourceKind); got != 0 {
		t.Fatalf("captured selected refs still present = %d", got)
	}
	runtime := parent.Children[1]
	if runtime.Token != runtimeItemChildToken || runtime.Key != 0x60000019d5beef00 || len(runtime.Body) != itemRowBodyLen {
		t.Fatalf("runtime child = token 0x%x key 0x%x len %d", runtime.Token, runtime.Key, len(runtime.Body))
	}
	if got := readMSBUintBits(runtime.Body, itemKindBitOffset, itemKindBitWidth); got != 0x9550 {
		t.Fatalf("runtime item kind = 0x%04x, want 0x9550", got)
	}
}

func TestBuildItemReceivedBundleTypedSelectedReference(t *testing.T) {
	slot := 59
	payload, list, err := BuildItemReceivedBundle(ItemReceivedBundleInput{
		ParentKeyHex:           "4000000007bad13f",
		Sequence:               0x333,
		RuntimeKeyHex:          "60000019d5beef01",
		RawBAPKind:             0x9551,
		SelectedReferenceMode:  "typed_sparse",
		SelectedReferenceCount: 112,
		SelectedReferenceSlot:  &slot,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) >= 518 {
		t.Fatalf("typed sparse payload len = %d, want smaller than embedded fixture", len(payload))
	}
	if list.ParentCount() != 1 || list.ChildCount() != 2 {
		t.Fatalf("resource counts = parents %d children %d, want 1/2", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Sequence != 0x333 {
		t.Fatalf("parent sequence = %#x, want 0x333", parent.Sequence)
	}
	selected := parent.Children[0]
	if selected.Token != selectedCharacterSummaryChildToken || selected.Key != selectedCharacterResourceKey {
		t.Fatalf("selected child = token %#x key %#x", selected.Token, selected.Key)
	}
	if len(selected.Body) == 306 {
		t.Fatal("typed selected reference reused embedded body length")
	}
	assertSelectedReferenceHeader(t, selected.Body, 112)
	if got := countItemReference(selected.Body, 0x60000019d5beef01, 0x9551); got != 1 {
		t.Fatalf("typed selected refs = %d, want 1", got)
	}
	runtime := parent.Children[1]
	if runtime.Token != runtimeItemChildToken || runtime.Key != 0x60000019d5beef01 {
		t.Fatalf("runtime child = token %#x key %#x", runtime.Token, runtime.Key)
	}
	if got := readMSBUintBits(runtime.Body, itemKindBitOffset, itemKindBitWidth); got != 0x9551 {
		t.Fatalf("runtime item kind = 0x%04x, want 0x9551", got)
	}
}

func TestProjectCharacterInventoryFromDB(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	payload, err := ProjectCharacterInventoryWithOptions(ctx, store, "titan-light8", 0x62, ProjectionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 2 {
		t.Fatalf("resource counts = parents %d children %d, want 1/2", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x62 || parent.Flags != 1 {
		t.Fatalf("parent = %+v", parent)
	}
	for _, child := range parent.Children {
		if child.Token != runtimeItemChildToken || len(child.Body) != itemRowBodyLen {
			t.Fatalf("child = token 0x%x body len %d", child.Token, len(child.Body))
		}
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

func TestProjectCharacterInventoryUsesNamedFixtureAndDBRewrites(t *testing.T) {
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
	if !bytes.Equal(baselinePayload, fixture.Payload) {
		t.Fatal("default seeded fixture projection differs from the capture-backed character inventory")
	}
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
		t.Fatalf("fixture-backed parent sequence/flags = %#x/%#x", parent.Sequence, parent.Flags)
	}
	if childCount := len(parent.Children); childCount != 22 {
		t.Fatalf("fixture-backed child count = %d, want 22", childCount)
	}
	foundRuntime := false
	foundReference := false
	for _, child := range parent.Children {
		if child.Token == runtimeItemChildToken && child.Key == 0x60000019d4579372 {
			foundRuntime = true
			if bytes.Count(child.Body, []byte{0}) == len(child.Body) {
				t.Fatal("fixture-backed runtime item row is all zeroes")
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
		t.Fatal("fixture-backed projection did not include rewritten Khvostov runtime row")
	}
	if !foundReference {
		t.Fatal("fixture-backed projection did not rewrite any non-item Khvostov references")
	}
}

func TestProjectCharacterInventoryRewritesPersistedQuestProgress(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	meta1 := 100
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
			SelectedCount: 101,
			Meta1:         &meta1,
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
	if childCount := len(parent.Children); childCount != 23 {
		t.Fatalf("fixture-backed child count with selected quest overlay = %d, want 23", childCount)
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
		t.Fatal("fixture-backed projection did not include rewritten quest runtime row")
	}
	if !foundSelected {
		t.Fatal("fixture-backed projection did not include selected reference for rewritten quest")
	}
	if oldSelectedRefs != 0 {
		t.Fatalf("old 0x975b selected references remained: %d", oldSelectedRefs)
	}
	overlay := parent.Children[len(parent.Children)-1]
	if overlay.Token != selectedCharacterSummaryChildToken || overlay.Key != selectedCharacterResourceKey {
		t.Fatalf("last child = token %#x key %#x, want selected-reference overlay", overlay.Token, overlay.Key)
	}
	assertSelectedReferenceHeader(t, overlay.Body, 101)
}

func TestProjectCharacterInventoryUsesMoonFixtureForLastDestination(t *testing.T) {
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
	if !bytes.Equal(payload, fixture.Payload) {
		t.Fatal("moon destination projection did not use the Moon-unlocked selected inventory fixture")
	}
}

func TestProjectCharacterInventoryAppendsDBOnlyItems(t *testing.T) {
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
		t.Fatalf("fixture-backed child count with DB-only item = %d, want 23", childCount)
	}
	found := false
	for _, child := range list.Parents[0].Children {
		if child.Token == runtimeItemChildToken && child.Key == 0x60000019d4000001 {
			found = true
			if got := readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth); got != 0x8825 {
				t.Fatalf("appended item kind = %#x, want 0x8825", got)
			}
		}
	}
	if !found {
		t.Fatal("fixture-backed projection did not append DB-only item")
	}
}

func TestProjectCreatedCharacterInitialResourcesRewritesRuntimeKeys(t *testing.T) {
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
