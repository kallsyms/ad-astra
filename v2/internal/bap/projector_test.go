package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/investment"
)

func TestNormalizeCharacterInventoryFixtureName(t *testing.T) {
	tests := map[string]string{
		"":               "",
		"tower":          DefaultCharacterInventoryFixtureName,
		"moon-unlocked":  ResourceFixtureMoonUnlockedInventory,
		"VENUS":          ResourceFixtureVenusMissionInventory,
		"mars-exclusion": ResourceFixtureMarsExclusionInventory,
		"reef":           ResourceFixtureReefUnlockedInventory,
		"reef-preunlock": ResourceFixtureReefPreUnlockInventory,
	}
	for input, want := range tests {
		got, err := NormalizeCharacterInventoryFixtureName(input)
		if err != nil {
			t.Fatalf("normalize %q: %v", input, err)
		}
		if got != want {
			t.Fatalf("normalize %q = %q, want %q", input, got, want)
		}
	}
	if _, err := NormalizeCharacterInventoryFixtureName("unknown"); err == nil {
		t.Fatal("unknown fixture alias was accepted")
	}
}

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

func TestProjectCharacterInventoryAppliesInvestmentUnlockFlagOverrides(t *testing.T) {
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
	writeMSBUintBits(want, reefSelectedBodyUnlockFlagAnchor+62*3, 3, 7)
	writeMSBUintBits(want, reefSelectedBodyUnlockFlagAnchor+70*3, 3, 5)
	writeMSBUintBits(want, reefSelectedBodyUnlockFlagAnchor+879*3, 3, 3)
	if !bytes.Equal(projected.Body, want) {
		t.Fatal("unlock-flag projection changed selected-character bytes outside the requested source slots")
	}
}

func TestProjectCharacterInventoryAppliesUnlockFlagsToShortLayout(t *testing.T) {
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

func TestLoadVenusMissionBootstrapFixture(t *testing.T) {
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionBootstrap)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Venus mission bootstrap fixture not loaded")
	}
	if fixture.SourcePath != venusMissionInventoryFixtureSource ||
		fixture.FrameOrder != 574 ||
		fixture.Context != 1 ||
		fixture.List.ParentCount() != 1 ||
		len(fixture.Payload) != 17285 {
		t.Fatalf("Venus mission bootstrap fixture = %+v parents=%d len=%d",
			fixture, fixture.List.ParentCount(), len(fixture.Payload))
	}
	parent := fixture.List.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x02 {
		t.Fatalf("Venus bootstrap parent = type %d key %#x sequence %#x", parent.Type, parent.Key, parent.Sequence)
	}
	session := &Session{nextResourceSequence: defaultResourceSequenceStart}
	session.resetAccountResourceSequenceAfter(fixture.List)
	if got := session.peekResourceSequence(); got != 0x03 {
		t.Fatalf("next Venus resource sequence = %#x, want 0x03", got)
	}
}

func TestCapturedVenusLateResourceFixturesPreserveSequences(t *testing.T) {
	messages, err := capturedResourceFixtureMessages(
		ResourceFixtureVenusMissionLatePeerStateOne,
		ResourceFixtureVenusMissionLatePeerStateTwo,
		ResourceFixtureVenusMissionLatePeerStateThree,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 3 {
		t.Fatalf("late resource message count = %d, want 3", len(messages))
	}
	want := []uint32{0x36, 0x0d, 0x37}
	for i, message := range messages {
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatalf("parse late resource %d: %v", i, err)
		}
		if len(list.Parents) != 1 || list.Parents[0].Sequence != want[i] {
			t.Fatalf("late resource %d sequence = %#v, want %#x", i, list.Parents, want[i])
		}
	}
}

func TestLoadVenusMissionInventoryFixture(t *testing.T) {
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
			expected := append([]byte(nil), capturedWeaponTemplate...)
			rewriteRuntimeItemRow(expected, 0x60000019d4000001, 0x8825)
			if !bytes.Equal(child.Body, expected) {
				t.Fatal("appended weapon did not preserve the captured weapon row template")
			}
		}
	}
	if !found {
		t.Fatal("fixture-backed projection did not append DB-only item")
	}
}

func TestProjectD1ShowcaseSeedIncludesIconicWeaponsAndQuests(t *testing.T) {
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
	if childCount := list.ChildCount(); childCount != 42 {
		t.Fatalf("showcase projected child count = %d, want 42", childCount)
	}

	want := map[uint64]struct {
		kind uint16
		tail uint16
	}{
		0x60000019d4579372: {kind: 0x88ad},
		0x60000019d4484597: {kind: 0x881d},
		0x60000019d600000d: {kind: 0x8825},
		0x60000019d6000012: {kind: 0x98e5, tail: 0x1d8b},
		0x60000019d6000015: {kind: 0x98e6, tail: 0x1d8b},
		0x60000019d6000016: {kind: 0x980e, tail: 0x0000},
	}
	for _, child := range list.Parents[0].Children {
		expected, ok := want[child.Key]
		if !ok || child.Token != runtimeItemChildToken {
			continue
		}
		if got := uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth)); got != expected.kind {
			t.Fatalf("showcase key %#x kind = %#x, want %#x", child.Key, got, expected.kind)
		}
		if expected.kind >= 0x9700 {
			if got := binary.BigEndian.Uint16(child.Body[questRuntimeTailSelectorOffset : questRuntimeTailSelectorOffset+2]); got != expected.tail {
				t.Fatalf("showcase key %#x tail = %#x, want %#x", child.Key, got, expected.tail)
			}
		}
		delete(want, child.Key)
	}
	if len(want) != 0 {
		t.Fatalf("showcase projection missing runtime keys: %#v", want)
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

func TestLoadMoonUnlockedCompanionResourceFixtures(t *testing.T) {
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
	if values[70] != 7 || values[555] != 3 || values[556] != 3 {
		t.Fatalf("Mars visibility/node statuses 70/555/556 = %d/%d/%d, want 7/3/3", values[70], values[555], values[556])
	}
}

func TestLoadVenusMissionCompanionResourceFixtures(t *testing.T) {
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

func TestDestinationProjectionResourceFixtureNames(t *testing.T) {
	tests := []struct {
		mode string
		name string
		want []string
	}{
		{DestinationProjectionModeMoonInventory, ResourceFixtureTowerSoloAckGateTwo, []string{ResourceFixtureTowerSoloAckGateTwo}},
		{DestinationProjectionModeMoonP0, ResourceFixtureTowerSoloAckGateTwo, []string{ResourceFixtureMoonUnlockedAckGateTwo}},
		{DestinationProjectionModeMoonP0, ResourceFixtureTowerSoloAckGateOne, []string{ResourceFixtureTowerSoloAckGateOne}},
		{DestinationProjectionModeMoonP0P2, ResourceFixtureTowerSoloAckGateOne, []string{ResourceFixtureMoonUnlockedAckGateOne}},
		{DestinationProjectionModeMoonP0P2, ResourceFixtureTowerSolo02BEDeferredOne, []string{ResourceFixtureMoonUnlocked02BEDeferredOne}},
		{DestinationProjectionModeMoonP0P2P4, ResourceFixtureTowerSolo02BEDeferredTwo, []string{ResourceFixtureMoonUnlocked02BEDeferredTwo}},
		{DestinationProjectionModeMoonP0P2P4, ResourceFixtureTowerSolo0068Director, []string{ResourceFixtureMoonUnlocked0068Director}},
		{DestinationProjectionModeMoonPre2A, ResourceFixtureTowerSoloPostDirectorOne, []string{ResourceFixtureMoonUnlockedPre2ASelected}},
		{DestinationProjectionModeMoonPre2A, ResourceFixtureTowerSoloPostDirectorTwo, nil},
		{DestinationProjectionModeMoonFullCompanions, ResourceFixtureTowerSoloPostDirectorOne, []string{ResourceFixtureMoonUnlockedPre2ASelected, ResourceFixtureMoonUnlockedPost2ACompact}},
		{DestinationProjectionModeMoonFullCompanions, ResourceFixtureTowerSoloPostDirectorTwo, []string{ResourceFixtureMoonUnlockedPost2ASelected}},
		{DestinationProjectionModeMoonFullCompanions, ResourceFixtureTowerSoloActivityPrepFour, []string{ResourceFixtureMoonUnlockedActivityPrepFour}},
		{DestinationProjectionModeMarsExclusionZoneFullCompanions, ResourceFixtureTowerSolo0068Director, []string{ResourceFixtureMarsExclusionProgressionCatchup}},
		{DestinationProjectionModeMarsExclusionZoneFullCompanions, ResourceFixtureTowerSoloPostDirectorOne, []string{ResourceFixtureMarsExclusionPostDirectorOne}},
		{DestinationProjectionModeMarsExclusionZoneFullCompanions, ResourceFixtureTowerSoloPostDirectorTwo, []string{ResourceFixtureMarsExclusionPostDirectorTwo}},
		{DestinationProjectionModeMarsExclusionZoneFullCompanions, ResourceFixtureTowerSoloActivityPrepOne, []string{ResourceFixtureMarsExclusionActivityPrepZero, ResourceFixtureMarsExclusionActivityPrepOne}},
		{DestinationProjectionModeMarsExclusionZoneFullCompanions, ResourceFixtureTowerSoloActivityPrepFour, []string{ResourceFixtureMarsExclusionActivityPrepFour}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSolo02BEFirst, []string{ResourceFixtureVenusMission02BEFirst}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSoloAckGateOne, []string{ResourceFixtureVenusMissionAckGateOne}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSoloAckGateTwo, []string{ResourceFixtureVenusMissionAckGateTwo}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSolo02BEDeferredOne, []string{ResourceFixtureVenusMission02BEDeferredOne}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSolo02BEDeferredTwo, []string{ResourceFixtureVenusMission02BEDeferredTwo}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSolo0068Director, []string{ResourceFixtureVenusMission0068Director}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSoloPostDirectorOne, []string{ResourceFixtureTowerSoloPostDirectorOne}},
		{DestinationProjectionModeVenusMission, ResourceFixtureTowerSoloActivityPrepOne, []string{ResourceFixtureTowerSoloActivityPrepOne}},
	}
	for _, tt := range tests {
		t.Run(tt.mode+"/"+tt.name, func(t *testing.T) {
			got := DestinationProjectionResourceFixtureNames(tt.mode, tt.name)
			if !sameStrings(got, tt.want) {
				t.Fatalf("fixture names = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestLoadMarsExclusionProgressionResourceFixtures(t *testing.T) {
	fixtures, err := LoadMarsExclusionProgressionResourceFixtures()
	if err != nil {
		t.Fatal(err)
	}
	if len(fixtures) != marsExclusionProgressionFrameCount {
		t.Fatalf("Mars progression fixture count = %d, want %d", len(fixtures), marsExclusionProgressionFrameCount)
	}
	if first, last := fixtures[0], fixtures[len(fixtures)-1]; first.FrameOrder != 10888 || first.Context != 3 || last.FrameOrder != 37888 || last.Context != 531 {
		t.Fatalf("Mars progression boundaries = first order/context %d/%d, last %d/%d", first.FrameOrder, first.Context, last.FrameOrder, last.Context)
	}
	for i := 1; i < len(fixtures); i++ {
		if fixtures[i].FrameOrder <= fixtures[i-1].FrameOrder {
			t.Fatalf("Mars progression fixtures are not ordered at %d: %d <= %d", i, fixtures[i].FrameOrder, fixtures[i-1].FrameOrder)
		}
	}
}

func TestLoadMoonWorldsGraveInventoryFixture(t *testing.T) {
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonWorldsGraveInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("World's Grave fixture was not loaded")
	}
	if fixture.Name != ResourceFixtureMoonWorldsGraveInventory ||
		fixture.SourcePath != moonWorldsGraveInventoryFixtureSource ||
		fixture.FrameOrder != moonWorldsGraveInventoryFixtureFrame ||
		fixture.Context != 2 ||
		len(fixture.Payload) != 27329 {
		t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != 42 {
		t.Fatalf("fixture counts = parents %d children %d, want 1/42", fixture.List.ParentCount(), fixture.List.ChildCount())
	}
	selected, ok := findResourceChild(fixture.List, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok || len(selected.Body) != 20416 {
		t.Fatalf("selected child missing or wrong size")
	}
	if _, ok := findRuntimeKind(fixture.List, 0x98c3); !ok {
		t.Fatal("missing World's Grave runtime kind 0x98c3")
	}
	if !hasItemReferenceKind(selected.Body, moonWorldsGraveRuntimeKey, moonWorldsGraveRawKind) {
		t.Fatal("missing World's Grave selected reference")
	}
	if hasItemReferenceKind(selected.Body, moonDarkBeyondRuntimeKey, 0x98c1) {
		t.Fatal("post-Dark-Beyond fixture still has selected Dark Beyond reference")
	}
}

func TestApplyDebugRuntimeItemPatches(t *testing.T) {
	const key = uint64(0x60000019d616e836)
	list := ResourceList{Parents: []ResourceParent{{
		Children: []ResourceChild{{
			Token: BAP7BTokenRuntimeItem,
			Key:   key,
			Body:  []byte{0x00, 0x11, 0x22, 0x33, 0x44},
		}},
	}}}
	if err := applyDebugRuntimeItemPatches(&list, "60000019d616e836@0x1=aabb;0x60000019d616e836@3=ccdd"); err != nil {
		t.Fatal(err)
	}
	if got, want := list.Parents[0].Children[0].Body, []byte{0x00, 0xaa, 0xbb, 0xcc, 0xdd}; !bytes.Equal(got, want) {
		t.Fatalf("patched body = %x, want %x", got, want)
	}
}

func TestApplyDebugRuntimeItemPatchesRejectsInvalidPatch(t *testing.T) {
	list := ResourceList{}
	if err := applyDebugRuntimeItemPatches(&list, "0x60000019d616e836@0x1=aabb"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing-key error = %v", err)
	}
}

func TestProjectMixedDestinationInventoryFixture(t *testing.T) {
	payload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeMoonSelectedDestRows, 0x222)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.Parents[0].Sequence != 0x222 {
		t.Fatalf("list parent metadata = parents %d seq %#x", list.ParentCount(), list.Parents[0].Sequence)
	}
	if list.ChildCount() != 30 {
		t.Fatalf("mixed destination rows child count = %d, want 30", list.ChildCount())
	}
	selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok || len(selected.Body) != 20416 {
		t.Fatalf("selected child missing or wrong size")
	}
	baseSelected := mustFixtureChild(t, DefaultCharacterInventoryFixtureName, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	moonSelected := mustFixtureChild(t, ResourceFixtureMoonUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if bytes.Equal(selected.Body, moonSelected.Body) {
		t.Fatal("destination-row subset unexpectedly replaced the whole selected activity body")
	}
	for _, slot := range moonDestinationSelectedReferenceSlots {
		if !selectedReferenceSlotMatches(selected.Body, moonSelected.Body, slot) {
			t.Fatalf("selected reference slot %d was not copied from Moon fixture", slot)
		}
	}
	for _, slot := range moonQuestSelectedReferenceSlots {
		if !selectedReferenceSlotMatches(selected.Body, baseSelected.Body, slot) {
			t.Fatalf("quest selected reference slot %d was unexpectedly changed", slot)
		}
	}
	if !hasItemReferenceKind(selected.Body, 0x60000019d5b18090, 0x8dbe) {
		t.Fatal("missing Moon 0x8dbe selected reference")
	}
	if hasItemReferenceKind(selected.Body, 0x60000019d4579597, 0x8dbd) {
		t.Fatal("old 0x8dbd selected reference was not replaced")
	}
	if _, ok := findRuntimeKind(list, 0x8dbd); ok {
		t.Fatal("old 0x8dbd runtime row was not removed")
	}
	for _, rawKind := range []uint16{0x87e2, 0x87e7, 0x87ea, 0x87ee, 0x87f0, 0x87f1, 0x8dbe, 0x8dc9} {
		if _, ok := findRuntimeKind(list, rawKind); !ok {
			t.Fatalf("missing destination runtime kind 0x%04x", rawKind)
		}
	}
	if _, ok := findRuntimeKind(list, 0x98ba); ok {
		t.Fatal("quest row unexpectedly included in destination-row subset")
	}
}

func TestProjectReefQuest98E6InventoryFixture(t *testing.T) {
	payload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeReefQuest98E6, 0x345)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.Parents[0].Sequence != 0x345 {
		t.Fatalf("list parent metadata = parents %d seq %#x", list.ParentCount(), list.Parents[0].Sequence)
	}
	selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("missing selected activity child")
	}
	baseSelected := mustFixtureChild(t, DefaultCharacterInventoryFixtureName, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	reefSelected := mustFixtureChild(t, ResourceFixtureReefUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !selectedReferenceSlotMatches(selected.Body, reefSelected.Body, 279) {
		t.Fatal("selected reference slot 279 was not copied from Reef-unlocked fixture")
	}
	if !selectedReferenceSlotMatches(selected.Body, baseSelected.Body, 280) {
		t.Fatal("neighboring selected reference slot 280 unexpectedly changed")
	}
	if !hasItemReferenceKind(selected.Body, 0x60000019d7ceb518, 0x98e6) {
		t.Fatal("missing exact captured 0x98e6 selected reference")
	}
	if _, ok := findRuntimeKind(list, 0x98e6); !ok {
		t.Fatal("missing exact captured 0x98e6 runtime row")
	}
	if _, ok := findRuntimeKind(list, 0x9773); ok {
		t.Fatal("stale Tower quest row 0x9773 was not removed")
	}
}

func TestProjectReefQuestBlockBisectionFixtures(t *testing.T) {
	postSelected := mustFixtureChild(t, ResourceFixtureReefUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	preSelected := mustFixtureChild(t, ResourceFixtureReefPreUnlockInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	tests := []struct {
		mode          string
		source        ResourceChild
		wantKinds     []uint16
		denyKinds     []uint16
		wantReference map[uint64]uint16
	}{
		{
			mode:      DestinationProjectionModeReefQuestBlock,
			source:    postSelected,
			wantKinds: []uint16{0x9779, 0x97c8, 0x9887, 0x98bd, 0x98ca, 0x98e6, 0x98f3},
			denyKinds: []uint16{0x975b, 0x9773, 0x98e0},
			wantReference: map[uint64]uint16{
				0x60000019d7ceb518: 0x98e6,
				0x60000019d7cec268: 0x9779,
			},
		},
		{
			mode:      DestinationProjectionModeReefWithoutLateQuest,
			source:    preSelected,
			wantKinds: []uint16{0x972c, 0x9777, 0x97c4, 0x9887, 0x98bd, 0x98e0, 0x98f3},
			denyKinds: []uint16{0x9779, 0x97c8, 0x98ca, 0x98e6},
			wantReference: map[uint64]uint16{
				0x60000019d7afb182: 0x98e0,
				0x60000019d7afaa24: 0x9777,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			payload, err := projectMixedDestinationInventoryFixture(tt.mode, 0x346)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("missing selected activity child")
			}
			for _, slot := range reefQuestSelectedReferenceSlots {
				if !selectedReferenceSlotMatches(selected.Body, tt.source.Body, slot) {
					t.Fatalf("selected reference slot %d was not copied from source fixture", slot)
				}
			}
			for _, rawKind := range tt.wantKinds {
				if _, ok := findRuntimeKind(list, rawKind); !ok {
					t.Fatalf("missing runtime kind 0x%04x", rawKind)
				}
			}
			for _, rawKind := range tt.denyKinds {
				if _, ok := findRuntimeKind(list, rawKind); ok {
					t.Fatalf("unexpected runtime kind 0x%04x", rawKind)
				}
			}
			for key, rawKind := range tt.wantReference {
				if !hasItemReferenceKind(selected.Body, key, rawKind) {
					t.Fatalf("missing selected reference key %#x kind 0x%04x", key, rawKind)
				}
			}
		})
	}
}

func TestProjectReefPreUnlockInventoryFixture(t *testing.T) {
	payload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeReefPreUnlock, 0x347)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Parents) != 1 || list.Parents[0].Sequence != 0x347 {
		t.Fatalf("pre-unlock list metadata = %+v", list.Parents)
	}
	selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("pre-unlock projection missing selected activity")
	}
	want := mustFixtureChild(t, ResourceFixtureReefPreUnlockInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !bytes.Equal(selected.Body, want.Body) {
		t.Fatal("pre-unlock projection selected body differs from capture fixture")
	}
}

func TestProjectReefRevertAllChangedReferences(t *testing.T) {
	payload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeReefRevertRefsAll, 0x348)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("reverted projection missing selected activity")
	}
	preSelected := mustFixtureChild(t, ResourceFixtureReefPreUnlockInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	postSelected := mustFixtureChild(t, ResourceFixtureReefUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	seen := map[int]bool{}
	for _, slot := range reefChangedReferenceSlotsAll {
		if seen[slot] {
			t.Fatalf("duplicate changed reference slot %d", slot)
		}
		seen[slot] = true
		if !selectedReferenceSlotMatches(selected.Body, preSelected.Body, slot) {
			t.Fatalf("selected reference slot %d was not reverted", slot)
		}
		postKey, postPresent, err := selectedReferenceSlotRuntimeKey(postSelected.Body, slot)
		if err != nil {
			t.Fatal(err)
		}
		preKey, prePresent, err := selectedReferenceSlotRuntimeKey(preSelected.Body, slot)
		if err != nil {
			t.Fatal(err)
		}
		if postPresent && (!prePresent || postKey != preKey) {
			if _, ok := findResourceChild(list, runtimeItemChildToken, postKey); ok {
				t.Fatalf("post-unlock runtime key %#x for slot %d was not removed", postKey, slot)
			}
		}
		if prePresent {
			if _, ok := findResourceChild(list, runtimeItemChildToken, preKey); !ok {
				t.Fatalf("pre-unlock runtime key %#x for slot %d was not restored", preKey, slot)
			}
		}
	}
	if len(seen) != 45 {
		t.Fatalf("changed reference slots = %d, want 45", len(seen))
	}
	if !selectedReferenceSlotMatches(selected.Body, postSelected.Body, 45) {
		t.Fatal("unchanged neighboring slot 45 was modified")
	}
}

func TestProjectReefTowerAddAllChangedReferences(t *testing.T) {
	payload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeReefTowerAddRefsAll, 0x349)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("Tower-plus-Reef projection missing selected activity")
	}
	towerSelected := mustFixtureChild(t, DefaultCharacterInventoryFixtureName, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	reefSelected := mustFixtureChild(t, ResourceFixtureReefUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	seen := map[int]bool{}
	for _, slot := range reefTowerChangedReferenceSlotsAll {
		if seen[slot] {
			t.Fatalf("duplicate Tower-to-Reef changed reference slot %d", slot)
		}
		seen[slot] = true
		if !selectedReferenceSlotMatches(selected.Body, reefSelected.Body, slot) {
			t.Fatalf("selected reference slot %d was not copied from Reef", slot)
		}
		reefKey, reefPresent, err := selectedReferenceSlotRuntimeKey(reefSelected.Body, slot)
		if err != nil {
			t.Fatal(err)
		}
		if reefPresent {
			if _, found := findResourceChild(list, runtimeItemChildToken, reefKey); !found {
				t.Fatalf("Reef runtime key %#x for slot %d was not added", reefKey, slot)
			}
		}
	}
	if len(seen) != 68 {
		t.Fatalf("Tower-to-Reef changed reference slots = %d, want 68", len(seen))
	}
	if !selectedReferenceSlotMatches(selected.Body, towerSelected.Body, 46) {
		t.Fatal("unchanged neighboring slot 46 was modified")
	}
}

func TestLogReefFullVersusTowerAddAllChildren(t *testing.T) {
	payload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeReefTowerAddRefsAll, 0x264)
	if err != nil {
		t.Fatal(err)
	}
	projected, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureReefUnlockedInventory)
	if err != nil || !ok {
		t.Fatalf("load Reef fixture: ok=%v err=%v", ok, err)
	}
	if len(projected.Parents) != 1 || len(fixture.List.Parents) != 1 {
		t.Fatalf("parent counts projected=%d Reef=%d", len(projected.Parents), len(fixture.List.Parents))
	}
	t.Logf("payload lengths projected=%d Reef=%d child counts projected=%d Reef=%d", len(payload), len(fixture.Payload), len(projected.Parents[0].Children), len(fixture.List.Parents[0].Children))
	type childID struct {
		token uint32
		key   uint64
	}
	projectedChildren := map[childID]ResourceChild{}
	reefChildren := map[childID]ResourceChild{}
	for _, child := range projected.Parents[0].Children {
		projectedChildren[childID{child.Token, child.Key}] = child
	}
	for _, child := range fixture.List.Parents[0].Children {
		reefChildren[childID{child.Token, child.Key}] = child
	}
	for id, child := range projectedChildren {
		want, found := reefChildren[id]
		if !found {
			t.Logf("projected-only child token=%#x key=%#x len=%d sha=%x", id.token, id.key, len(child.Body), sha256.Sum256(child.Body))
			continue
		}
		if !bytes.Equal(child.Body, want.Body) {
			t.Logf("different child token=%#x key=%#x projected_len=%d Reef_len=%d projected_sha=%x Reef_sha=%x", id.token, id.key, len(child.Body), len(want.Body), sha256.Sum256(child.Body), sha256.Sum256(want.Body))
			if id.token == BAP7BTokenSelectedActivity && id.key == selectedCharacterResourceKey {
				t.Logf("selected head Tower-plus-refs[0x3818:0x3840]=%x", child.Body[0x3818:0x3840])
				t.Logf("selected head Reef[0x3818:0x3840]=%x", want.Body[0x3818:0x3840])
				start := -1
				for i := 0; i <= len(child.Body); i++ {
					different := i < len(child.Body) && child.Body[i] != want.Body[i]
					if different && start < 0 {
						start = i
					}
					if !different && start >= 0 {
						t.Logf("selected byte-diff span %#x..%#x (%d bytes)", start, i-1, i-start)
						start = -1
					}
				}
			}
		}
	}
	for id, child := range reefChildren {
		if _, found := projectedChildren[id]; !found {
			t.Logf("Reef-only child token=%#x key=%#x len=%d sha=%x", id.token, id.key, len(child.Body), sha256.Sum256(child.Body))
		}
	}
}

func TestDestinationGateEntry57CaptureValues(t *testing.T) {
	threeBitAt := func(body []byte, bit int) uint8 {
		var value uint8
		for i := 0; i < 3; i++ {
			absolute := bit + i
			value = value<<1 | (body[absolute/8] >> (7 - absolute%8) & 1)
		}
		return value
	}

	tests := []struct {
		name       string
		fixture    string
		anchorBit  int
		wantLength int
		wantValue  uint8
	}{
		{"Tower", DefaultCharacterInventoryFixtureName, reefSelectedBodyThreeBitEntryAnchor, 20416, 3},
		{"Moon", ResourceFixtureMoonUnlockedInventory, reefSelectedBodyThreeBitEntryAnchor, 20416, 3},
		{"Venus", ResourceFixtureVenusMissionInventory, reefSelectedBodyThreeBitEntryShortAnchor, 20338, 7},
		{"20260730 Reef-positive", ResourceFixtureReefPreUnlockInventory, reefSelectedBodyThreeBitEntryShortAnchor, 20338, 7},
		{"20260731 Reef-positive", ResourceFixtureReefUnlockedInventory, reefSelectedBodyThreeBitEntryAnchor, 20416, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := mustFixtureChild(t, tt.fixture, BAP7BTokenSelectedActivity, selectedCharacterResourceKey).Body
			if len(body) != tt.wantLength {
				t.Fatalf("selected body len=%d, want %d", len(body), tt.wantLength)
			}
			if got := threeBitAt(body, tt.anchorBit+57*3); got != tt.wantValue {
				t.Fatalf("aligned entry 57=%d, want %d", got, tt.wantValue)
			}
		})
	}

	if got, want := reefSelectedBodyThreeBitEntryAnchor+57*3, 0x1c18b; got != want {
		t.Fatalf("long-body entry 57 bit=%#x, want %#x", got, want)
	}
	if got, want := reefSelectedBodyThreeBitEntryShortAnchor+57*3, 0x1bf1b; got != want {
		t.Fatalf("short-body entry 57 bit=%#x, want %#x", got, want)
	}
}

func TestProjectReefTowerAddAllRefsRemainingChildModes(t *testing.T) {
	tests := []struct {
		mode        string
		token       uint32
		key         uint64
		wantFixture string
	}{
		{DestinationProjectionModeReefTowerAddRefsSelected, BAP7BTokenSelectedActivity, selectedCharacterResourceKey, ResourceFixtureReefUnlockedInventory},
		{DestinationProjectionModeReefTowerAddRefsRuntime82C6, runtimeItemChildToken, 0x60000019d42416a9, ResourceFixtureReefUnlockedInventory},
		{DestinationProjectionModeReefTowerAddRefsAccount, BAP7BTokenAccountContainer, defaultAccountParentKey, ResourceFixtureReefUnlockedInventory},
		{DestinationProjectionModeReefTowerAccountOnly, BAP7BTokenAccountContainer, defaultAccountParentKey, ResourceFixtureReefUnlockedInventory},
		{DestinationProjectionModeReefWithoutAccountField, BAP7BTokenAccountContainer, defaultAccountParentKey, DefaultCharacterInventoryFixtureName},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			payload, err := projectMixedDestinationInventoryFixture(tt.mode, 0x34a)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := findResourceChild(list, tt.token, tt.key)
			if !ok {
				t.Fatalf("projection missing replaced child token=%#x key=%#x", tt.token, tt.key)
			}
			want := mustFixtureChild(t, tt.wantFixture, tt.token, tt.key)
			if !bytes.Equal(got.Body, want.Body) {
				t.Fatalf("replaced child token=%#x key=%#x differs from Reef fixture", tt.token, tt.key)
			}
		})
	}
}

func TestProjectReefTowerAddRefsSelectedBodyBands(t *testing.T) {
	basePayload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeReefTowerAddRefsAll, 0x34b)
	if err != nil {
		t.Fatal(err)
	}
	baseList, err := ParseResourceListPayload(basePayload)
	if err != nil {
		t.Fatal(err)
	}
	baseSelected, ok := findResourceChild(baseList, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("Tower-plus-Reef-reference projection missing selected activity")
	}
	reefSelected := mustFixtureChild(t, ResourceFixtureReefUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)

	tests := []struct {
		mode   string
		ranges []selectedBodyByteRange
	}{
		{DestinationProjectionModeReefTowerAddRefsSelectedLow, reefSelectedBodyByteRangesLow},
		{DestinationProjectionModeReefTowerAddRefsSelectedMid, reefSelectedBodyByteRangesMid},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidA, reefSelectedBodyByteRangesMidA},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidB, reefSelectedBodyByteRangesMidB},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidB1, reefSelectedBodyByteRangesMidB1},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidB2, reefSelectedBodyByteRangesMidB2},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidB1A, reefSelectedBodyByteRangesMidB1A},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidB1B, reefSelectedBodyByteRangesMidB1B},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead, reefSelectedBodyByteRangesMidB1AHead},
		{DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail, reefSelectedBodyByteRangesMidB1ATail},
		{DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly, reefSelectedBodyByteRangesHeadEarly},
		{DestinationProjectionModeReefTowerAddRefsSelectedHeadLate, reefSelectedBodyByteRangesHeadLate},
		{DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D, reefSelectedBodyByteRanges3829To382D},
		{DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832, reefSelectedBodyByteRanges382FTo3832},
		{DestinationProjectionModeReefTowerAddRefsSelectedByte3834, reefSelectedBodyByteRangesByte3834},
		{DestinationProjectionModeReefTowerAddRefsSelectedHigh, reefSelectedBodyByteRangesHigh},
		{DestinationProjectionModeReefTowerAddRefsSelectedLowMid, append(append([]selectedBodyByteRange{}, reefSelectedBodyByteRangesLow...), reefSelectedBodyByteRangesMid...)},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			payload, err := projectMixedDestinationInventoryFixture(tt.mode, 0x34b)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("selected-body band projection missing selected activity")
			}
			want := append([]byte(nil), baseSelected.Body...)
			for _, byteRange := range tt.ranges {
				copy(want[byteRange.start:byteRange.end], reefSelected.Body[byteRange.start:byteRange.end])
			}
			if !bytes.Equal(got.Body, want) {
				t.Fatal("selected-body band projection differs outside requested ranges")
			}
		})
	}

	reconstructed := append([]byte(nil), baseSelected.Body...)
	for _, ranges := range [][]selectedBodyByteRange{
		reefSelectedBodyByteRangesLow,
		reefSelectedBodyByteRangesMid,
		reefSelectedBodyByteRangesHigh,
	} {
		for _, byteRange := range ranges {
			copy(reconstructed[byteRange.start:byteRange.end], reefSelected.Body[byteRange.start:byteRange.end])
		}
	}
	if !bytes.Equal(reconstructed, reefSelected.Body) {
		t.Fatal("selected-body coarse bands do not cover the full Tower-plus-Reef-refs to Reef delta")
	}
}

func TestProjectReefTowerAddRefsSelectedThreeBitEntries(t *testing.T) {
	basePayload, err := projectMixedDestinationInventoryFixture(DestinationProjectionModeReefTowerAddRefsAll, 0x34c)
	if err != nil {
		t.Fatal(err)
	}
	baseList, err := ParseResourceListPayload(basePayload)
	if err != nil {
		t.Fatal(err)
	}
	baseSelected, ok := findResourceChild(baseList, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("Tower-plus-Reef-reference projection missing selected activity")
	}
	reefSelected := mustFixtureChild(t, ResourceFixtureReefUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)

	tests := []struct {
		mode    string
		entries []int
	}{
		{DestinationProjectionModeReefTowerAddRefsSelectedEntries515254, []int{51, 52, 54}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntries575859, []int{57, 58, 59}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntries5859, []int{58, 59}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntry51, []int{51}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntry52, []int{52}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntry54, []int{54}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntry57, []int{57}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntry58, []int{58}},
		{DestinationProjectionModeReefTowerAddRefsSelectedEntry59, []int{59}},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			payload, err := projectMixedDestinationInventoryFixture(tt.mode, 0x34c)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("3-bit-entry projection missing selected activity")
			}
			want := append([]byte(nil), baseSelected.Body...)
			for _, entry := range tt.entries {
				startBit := reefSelectedBodyThreeBitEntryAnchor + entry*3
				for bitOffset := 0; bitOffset < 3; bitOffset++ {
					bit := startBit + bitOffset
					mask := byte(1 << (7 - bit%8))
					if reefSelected.Body[bit/8]&mask != 0 {
						want[bit/8] |= mask
					} else {
						want[bit/8] &^= mask
					}
				}
			}
			if !bytes.Equal(got.Body, want) {
				t.Fatal("3-bit-entry projection differs outside requested entries")
			}
		})
	}
}

func TestProjectReefSelectedEntryExactControls(t *testing.T) {
	const sequence = 0x34d
	tower, ok, err := LoadNamedResourceFixture(DefaultCharacterInventoryFixtureName)
	if err != nil || !ok {
		t.Fatalf("load Tower fixture: ok=%v err=%v", ok, err)
	}
	reef, ok, err := LoadNamedResourceFixture(ResourceFixtureReefUnlockedInventory)
	if err != nil || !ok {
		t.Fatalf("load Reef fixture: ok=%v err=%v", ok, err)
	}
	tests := []struct {
		name                 string
		mode                 string
		baseFixture          ResourceFixture
		sourceFixture        ResourceFixture
		destinationAnchorBit int
		sourceAnchorBit      int
		entry                int
		diffByte             int
	}{
		{
			name:                 "Tower with entry 57 from Reef",
			mode:                 DestinationProjectionModeReefTowerSelectedEntry57,
			baseFixture:          tower,
			sourceFixture:        reef,
			destinationAnchorBit: reefSelectedBodyThreeBitEntryAnchor,
			sourceAnchorBit:      reefSelectedBodyThreeBitEntryAnchor,
			entry:                57,
			diffByte:             0x3831,
		},
		{
			name:                 "Reef with entry 57 reverted to Tower",
			mode:                 DestinationProjectionModeReefRevertSelectedEntry57,
			baseFixture:          reef,
			sourceFixture:        tower,
			destinationAnchorBit: reefSelectedBodyThreeBitEntryAnchor,
			sourceAnchorBit:      reefSelectedBodyThreeBitEntryAnchor,
			entry:                57,
			diffByte:             0x3831,
		},
		{
			name:                 "Reef with entry 65 reverted to Tower",
			mode:                 DestinationProjectionModeReefRevertSelectedEntry65,
			baseFixture:          reef,
			sourceFixture:        tower,
			destinationAnchorBit: reefSelectedBodyThreeBitEntryAnchor,
			sourceAnchorBit:      reefSelectedBodyThreeBitEntryAnchor,
			entry:                65,
			diffByte:             0x3834,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := projectMixedDestinationInventoryFixture(tt.mode, sequence)
			if err != nil {
				t.Fatal(err)
			}

			wantList := tt.baseFixture.List.Clone()
			wantList.Parents[0].Sequence = sequence
			wantSelected, ok := findResourceChild(wantList, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("base fixture missing selected activity")
			}
			sourceSelected, ok := findResourceChild(tt.sourceFixture.List, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("source fixture missing selected activity")
			}
			destinationStartBit := tt.destinationAnchorBit + tt.entry*3
			sourceStartBit := tt.sourceAnchorBit + tt.entry*3
			for bitOffset := 0; bitOffset < 3; bitOffset++ {
				destinationBit := destinationStartBit + bitOffset
				sourceBit := sourceStartBit + bitOffset
				destinationMask := byte(1 << (7 - destinationBit%8))
				sourceMask := byte(1 << (7 - sourceBit%8))
				if sourceSelected.Body[sourceBit/8]&sourceMask != 0 {
					wantSelected.Body[destinationBit/8] |= destinationMask
				} else {
					wantSelected.Body[destinationBit/8] &^= destinationMask
				}
			}
			want, err := wantList.MarshalPayload()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("projection changed bytes outside selected-character entry %d", tt.entry)
			}

			gotList, err := ParseResourceListPayload(got)
			if err != nil {
				t.Fatal(err)
			}
			gotSelected, ok := findResourceChild(gotList, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("projected fixture missing selected activity")
			}
			baseSelected, ok := findResourceChild(tt.baseFixture.List, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("base fixture missing selected activity")
			}
			diffCount := 0
			diffByte := -1
			var diffMask byte
			for i := range baseSelected.Body {
				if baseSelected.Body[i] == gotSelected.Body[i] {
					continue
				}
				diffCount++
				diffByte = i
				diffMask = baseSelected.Body[i] ^ gotSelected.Body[i]
			}
			if diffCount != 1 || diffByte != tt.diffByte || diffMask != 0x10 {
				t.Fatalf("selected-body delta count=%d byte=%#x mask=%#x, want one bit at byte %#x mask 0x10", diffCount, diffByte, diffMask, tt.diffByte)
			}
		})
	}
}

func TestProjectMixedDestinationInventoryBisectionModes(t *testing.T) {
	tests := []struct {
		mode             string
		moonSlots        []int
		baseSlots        []int
		wantRuntimeKinds []uint16
		denyRuntimeKinds []uint16
		wantRefs         map[uint64]uint16
		denyRefs         map[uint64]uint16
	}{
		{
			mode:             DestinationProjectionModeMoonSelected8DBE,
			moonSlots:        moon8DBESelectedReferenceSlots,
			baseSlots:        []int{95, 143, 278},
			wantRuntimeKinds: []uint16{0x8dbe},
			denyRuntimeKinds: []uint16{0x8dbd, 0x87e2, 0x8dc9, 0x98ba},
			wantRefs:         map[uint64]uint16{0x60000019d5b18090: 0x8dbe},
			denyRefs:         map[uint64]uint16{0x60000019d4579597: 0x8dbd},
		},
		{
			mode:             DestinationProjectionModeMoonSelectedSupport87,
			moonSlots:        moonSupport87SelectedReferenceSlots,
			baseSlots:        []int{123, 143, 278},
			wantRuntimeKinds: []uint16{0x87e2, 0x87e7, 0x87ea, 0x87ee, 0x87f0, 0x87f1},
			denyRuntimeKinds: []uint16{0x8dbe, 0x8dc9, 0x98ba},
			wantRefs:         map[uint64]uint16{0x60000019d5aab357: 0x87e2},
			denyRefs:         map[uint64]uint16{0x60000019d5b18090: 0x8dbe},
		},
		{
			mode:             DestinationProjectionModeMoonSelected8DC9,
			moonSlots:        moon8DC9SelectedReferenceSlots,
			baseSlots:        []int{95, 123, 278},
			wantRuntimeKinds: []uint16{0x8dc9},
			denyRuntimeKinds: []uint16{0x8dbe, 0x87e2, 0x98ba},
			wantRefs:         map[uint64]uint16{0x60000019d5b1a0a4: 0x8dc9},
			denyRefs:         map[uint64]uint16{0x60000019d5b18090: 0x8dbe},
		},
		{
			mode:             DestinationProjectionModeMoonSelected98C1,
			moonSlots:        moon98C1SelectedReferenceSlots,
			baseSlots:        []int{95, 123, 278, 279, 281},
			wantRuntimeKinds: []uint16{0x98c1},
			denyRuntimeKinds: []uint16{0x8dbe, 0x87e2, 0x8dc9, 0x98ba},
			wantRefs:         map[uint64]uint16{0x60000019d5b18597: 0x98c1},
			denyRefs:         map[uint64]uint16{0x60000019d5b18090: 0x8dbe},
		},
		{
			mode:             DestinationProjectionModeMoonSelectedDest98C1,
			moonSlots:        moonDestination98C1SelectedReferenceSlots,
			baseSlots:        []int{278, 279, 281},
			wantRuntimeKinds: []uint16{0x87e2, 0x87e7, 0x87ea, 0x87ee, 0x87f0, 0x87f1, 0x8dbe, 0x8dc9, 0x98c1},
			denyRuntimeKinds: []uint16{0x8dbd, 0x98ba},
			wantRefs: map[uint64]uint16{
				0x60000019d5b18090: 0x8dbe,
				0x60000019d5b18597: 0x98c1,
			},
			denyRefs: map[uint64]uint16{0x60000019d4579597: 0x8dbd},
		},
		{
			mode:             DestinationProjectionModeMoonSelectedDest98C3,
			moonSlots:        moonDestinationSelectedReferenceSlots,
			baseSlots:        []int{278, 279, 281},
			wantRuntimeKinds: []uint16{0x87e2, 0x87e7, 0x87ea, 0x87ee, 0x87f0, 0x87f1, 0x8dbe, 0x8dc9, 0x98c3},
			denyRuntimeKinds: []uint16{0x8dbd, 0x98c1},
			wantRefs: map[uint64]uint16{
				0x60000019d5b18090: 0x8dbe,
				0x60000019d60feaba: 0x98c3,
			},
			denyRefs: map[uint64]uint16{
				0x60000019d4579597: 0x8dbd,
				0x60000019d5b18597: 0x98c1,
			},
		},
	}

	baseSelected := mustFixtureChild(t, DefaultCharacterInventoryFixtureName, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	moonSelected := mustFixtureChild(t, ResourceFixtureMoonUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			payload, err := projectMixedDestinationInventoryFixture(tt.mode, 0x333)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("missing selected activity child")
			}
			for _, slot := range tt.moonSlots {
				if !selectedReferenceSlotMatches(selected.Body, moonSelected.Body, slot) {
					t.Fatalf("slot %d was not copied from Moon fixture", slot)
				}
			}
			for _, slot := range tt.baseSlots {
				if !selectedReferenceSlotMatches(selected.Body, baseSelected.Body, slot) {
					t.Fatalf("slot %d unexpectedly differs from Tower fixture", slot)
				}
			}
			for _, rawKind := range tt.wantRuntimeKinds {
				if _, ok := findRuntimeKind(list, rawKind); !ok {
					t.Fatalf("missing runtime kind 0x%04x", rawKind)
				}
			}
			for _, rawKind := range tt.denyRuntimeKinds {
				if _, ok := findRuntimeKind(list, rawKind); ok {
					t.Fatalf("unexpected runtime kind 0x%04x", rawKind)
				}
			}
			for key, rawKind := range tt.wantRefs {
				if !hasItemReferenceKind(selected.Body, key, rawKind) {
					t.Fatalf("missing selected reference key %#x kind 0x%04x", key, rawKind)
				}
			}
			for key, rawKind := range tt.denyRefs {
				if hasItemReferenceKind(selected.Body, key, rawKind) {
					t.Fatalf("unexpected selected reference key %#x kind 0x%04x", key, rawKind)
				}
			}
		})
	}
}

func TestProjectWorldsGraveBisectionModes(t *testing.T) {
	tests := []struct {
		mode             string
		worldsSlots      []int
		moonSlots        []int
		wantRuntimeKinds []uint16
		denyRuntimeKinds []uint16
		wantRefs         map[uint64]uint16
		denyRefs         map[uint64]uint16
	}{
		{
			mode:             DestinationProjectionModeMoonWorldsGraveDest,
			worldsSlots:      moonWorldsGraveDestinationSelectedReferenceSlots,
			moonSlots:        []int{280},
			wantRuntimeKinds: []uint16{0x87eb, 0x88fd, 0x98c1},
			denyRuntimeKinds: []uint16{0x98c3},
			wantRefs: map[uint64]uint16{
				0x60000019d616d8a6: 0x87eb,
				0x60000019d60fd532: 0x88fd,
				0x60000019d5b18597: 0x98c1,
			},
			denyRefs: map[uint64]uint16{0x60000019d60feaba: 0x98c3},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveQuest,
			worldsSlots:      moonWorldsGraveQuestSelectedReferenceSlots,
			moonSlots:        []int{98, 99, 100, 105, 106, 107},
			wantRuntimeKinds: []uint16{0x98c3},
			denyRuntimeKinds: []uint16{0x87eb, 0x88fd, 0x98c1},
			wantRefs:         map[uint64]uint16{0x60000019d60feaba: 0x98c3},
			denyRefs: map[uint64]uint16{
				0x60000019d616d8a6: 0x87eb,
				0x60000019d60fd532: 0x88fd,
				0x60000019d5b18597: 0x98c1,
			},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveMinimal,
			worldsSlots:      append(append([]int{}, moonWorldsGraveDestinationSelectedReferenceSlots...), moonWorldsGraveQuestSelectedReferenceSlots...),
			moonSlots:        nil,
			wantRuntimeKinds: []uint16{0x87eb, 0x88fd, 0x98c3},
			denyRuntimeKinds: []uint16{0x98c1},
			wantRefs: map[uint64]uint16{
				0x60000019d616d8a6: 0x87eb,
				0x60000019d60fd532: 0x88fd,
				0x60000019d60feaba: 0x98c3,
			},
			denyRefs: map[uint64]uint16{0x60000019d5b18597: 0x98c1},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertQuest,
			worldsSlots:      []int{98, 99, 100, 105, 106, 107},
			moonSlots:        moonWorldsGraveQuestSelectedReferenceSlots,
			wantRuntimeKinds: []uint16{0x87eb, 0x88fd, 0x98c1},
			denyRuntimeKinds: []uint16{0x98c3},
			wantRefs: map[uint64]uint16{
				0x60000019d616d8a6: 0x87eb,
				0x60000019d60fd532: 0x88fd,
				0x60000019d5b18597: 0x98c1,
			},
			denyRefs: map[uint64]uint16{0x60000019d60feaba: 0x98c3},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveWithStaleOther,
			worldsSlots:      moonWorldsGraveQuestSelectedReferenceSlots,
			moonSlots:        moonWorldsGraveOldOtherSelectedReferenceSlots,
			wantRuntimeKinds: []uint16{0x80c6, 0x8145, 0x87eb, 0x88fd, 0x98c3},
			denyRuntimeKinds: []uint16{0x98c1},
			wantRefs: map[uint64]uint16{
				0x60000019d42416a5: 0x80c6,
				0x60000019d5aac2d8: 0x8145,
				0x60000019d616d8a6: 0x87eb,
				0x60000019d60feaba: 0x98c3,
			},
			denyRefs: map[uint64]uint16{0x60000019d5b18597: 0x98c1},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertOther,
			worldsSlots:      moonWorldsGraveQuestSelectedReferenceSlots,
			moonSlots:        moonWorldsGraveOtherSelectedReferenceSlots,
			wantRuntimeKinds: []uint16{0x80ca, 0x80e8, 0x8145, 0x87eb, 0x88fd, 0x98c3},
			denyRuntimeKinds: []uint16{0x8150, 0x8158, 0x954e, 0x9558, 0x98c1},
			wantRefs: map[uint64]uint16{
				0x60000019d42416a8: 0x80ca,
				0x60000019d5b191fc: 0x80e8,
				0x60000019d60feaba: 0x98c3,
			},
			denyRefs: map[uint64]uint16{
				0x60000019d616e836: 0x8150,
				0x60000019d616da15: 0x8158,
				0x60000019d60fcee5: 0x954e,
				0x60000019d616edd2: 0x9558,
				0x60000019d5b18597: 0x98c1,
			},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertOther81,
			worldsSlots:      append(append([]int{}, moonWorldsGraveQuestSelectedReferenceSlots...), moonWorldsGraveNew81SelectedReferenceSlots...),
			moonSlots:        moonWorldsGraveNew95SelectedReferenceSlots,
			wantRuntimeKinds: []uint16{0x8150, 0x8158, 0x87eb, 0x88fd, 0x98c3},
			denyRuntimeKinds: []uint16{0x954e, 0x9558, 0x98c1},
			wantRefs: map[uint64]uint16{
				0x60000019d616da15: 0x8158,
				0x60000019d616e836: 0x8150,
				0x60000019d60feaba: 0x98c3,
			},
			denyRefs: map[uint64]uint16{
				0x60000019d616edd2: 0x9558,
				0x60000019d60fcee5: 0x954e,
				0x60000019d5b18597: 0x98c1,
			},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertOther95,
			worldsSlots:      append(append([]int{}, moonWorldsGraveQuestSelectedReferenceSlots...), moonWorldsGraveNew95SelectedReferenceSlots...),
			moonSlots:        moonWorldsGraveNew81SelectedReferenceSlots,
			wantRuntimeKinds: []uint16{0x87eb, 0x88fd, 0x954e, 0x9558, 0x98c3},
			denyRuntimeKinds: []uint16{0x8150, 0x8158, 0x98c1},
			wantRefs: map[uint64]uint16{
				0x60000019d616edd2: 0x9558,
				0x60000019d60fcee5: 0x954e,
				0x60000019d60feaba: 0x98c3,
			},
			denyRefs: map[uint64]uint16{
				0x60000019d616da15: 0x8158,
				0x60000019d616e836: 0x8150,
				0x60000019d5b18597: 0x98c1,
			},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertOther8150,
			worldsSlots:      moonWorldsGraveNew8150SelectedReferenceSlots,
			moonSlots:        append(append([]int{}, moonWorldsGraveNew8158SelectedReferenceSlots...), moonWorldsGraveNew95SelectedReferenceSlots...),
			wantRuntimeKinds: []uint16{0x8150, 0x87eb, 0x88fd, 0x98c3},
			denyRuntimeKinds: []uint16{0x8158, 0x954e, 0x9558, 0x98c1},
			wantRefs:         map[uint64]uint16{0x60000019d616e836: 0x8150},
			denyRefs: map[uint64]uint16{
				0x60000019d616da15: 0x8158,
				0x60000019d616edd2: 0x9558,
				0x60000019d60fcee5: 0x954e,
			},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertOther8158,
			worldsSlots:      moonWorldsGraveNew8158SelectedReferenceSlots,
			moonSlots:        append(append([]int{}, moonWorldsGraveNew8150SelectedReferenceSlots...), moonWorldsGraveNew95SelectedReferenceSlots...),
			wantRuntimeKinds: []uint16{0x8158, 0x87eb, 0x88fd, 0x98c3},
			denyRuntimeKinds: []uint16{0x8150, 0x954e, 0x9558, 0x98c1},
			wantRefs:         map[uint64]uint16{0x60000019d616da15: 0x8158},
			denyRefs: map[uint64]uint16{
				0x60000019d616e836: 0x8150,
				0x60000019d616edd2: 0x9558,
				0x60000019d60fcee5: 0x954e,
			},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertOther954E,
			worldsSlots:      moonWorldsGraveNew954ESelectedReferenceSlots,
			moonSlots:        append(append([]int{}, moonWorldsGraveNew81SelectedReferenceSlots...), moonWorldsGraveNew9558SelectedReferenceSlots...),
			wantRuntimeKinds: []uint16{0x87eb, 0x88fd, 0x954e, 0x98c3},
			denyRuntimeKinds: []uint16{0x8150, 0x8158, 0x9558, 0x98c1},
			wantRefs:         map[uint64]uint16{0x60000019d60fcee5: 0x954e},
			denyRefs: map[uint64]uint16{
				0x60000019d616da15: 0x8158,
				0x60000019d616e836: 0x8150,
				0x60000019d616edd2: 0x9558,
			},
		},
		{
			mode:             DestinationProjectionModeMoonWorldsGraveRevertOther9558,
			worldsSlots:      moonWorldsGraveNew9558SelectedReferenceSlots,
			moonSlots:        append(append([]int{}, moonWorldsGraveNew81SelectedReferenceSlots...), moonWorldsGraveNew954ESelectedReferenceSlots...),
			wantRuntimeKinds: []uint16{0x87eb, 0x88fd, 0x9558, 0x98c3},
			denyRuntimeKinds: []uint16{0x8150, 0x8158, 0x954e, 0x98c1},
			wantRefs:         map[uint64]uint16{0x60000019d616edd2: 0x9558},
			denyRefs: map[uint64]uint16{
				0x60000019d616da15: 0x8158,
				0x60000019d616e836: 0x8150,
				0x60000019d60fcee5: 0x954e,
			},
		},
	}

	moonSelected := mustFixtureChild(t, ResourceFixtureMoonUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	worldsSelected := mustFixtureChild(t, ResourceFixtureMoonWorldsGraveInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			payload, err := projectMixedDestinationInventoryFixture(tt.mode, 0x444)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			selected, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("missing selected activity child")
			}
			for _, slot := range tt.worldsSlots {
				if !selectedReferenceSlotMatches(selected.Body, worldsSelected.Body, slot) {
					t.Fatalf("slot %d was not copied from World's Grave fixture", slot)
				}
			}
			for _, slot := range tt.moonSlots {
				if !selectedReferenceSlotMatches(selected.Body, moonSelected.Body, slot) {
					t.Fatalf("slot %d unexpectedly differs from Moon fixture", slot)
				}
			}
			for _, rawKind := range tt.wantRuntimeKinds {
				if _, ok := findRuntimeKind(list, rawKind); !ok {
					t.Fatalf("missing runtime kind 0x%04x", rawKind)
				}
			}
			for _, rawKind := range tt.denyRuntimeKinds {
				if _, ok := findRuntimeKind(list, rawKind); ok {
					t.Fatalf("unexpected runtime kind 0x%04x", rawKind)
				}
			}
			for key, rawKind := range tt.wantRefs {
				if !hasItemReferenceKind(selected.Body, key, rawKind) {
					t.Fatalf("missing selected reference key %#x kind 0x%04x", key, rawKind)
				}
			}
			for key, rawKind := range tt.denyRefs {
				if hasItemReferenceKind(selected.Body, key, rawKind) {
					t.Fatalf("unexpected selected reference key %#x kind 0x%04x", key, rawKind)
				}
			}
		})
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

func findRuntimeKind(list ResourceList, rawKind uint16) (ResourceChild, bool) {
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			got, ok := resourceChildRuntimeKind(child)
			if ok && got == rawKind {
				return child, true
			}
		}
	}
	return ResourceChild{}, false
}

func mustFixtureChild(t *testing.T, fixtureName string, token uint32, key uint64) ResourceChild {
	t.Helper()
	fixture, ok, err := LoadNamedResourceFixture(fixtureName)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("fixture %s not loaded", fixtureName)
	}
	child, ok := findResourceChild(fixture.List, token, key)
	if !ok {
		t.Fatalf("fixture %s missing child token %#x key %#x", fixtureName, token, key)
	}
	return child
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func selectedReferenceSlotMatches(a []byte, b []byte, slot int) bool {
	bitOffset := selectedInventoryReferenceKeyBaseBit + slot*selectedInventoryReferenceSlotWidthBit - selectedInventoryReferenceEntryBeforeKeyBit
	for bit := 0; bit < selectedInventoryReferenceSlotWidthBit; bit++ {
		if readMSBUintBits(a, bitOffset+bit, 1) != readMSBUintBits(b, bitOffset+bit, 1) {
			return false
		}
	}
	return true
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

func TestDestinationThreeBitEntryProgressionMatrix(t *testing.T) {
	fixtures := []struct {
		name   string
		anchor int
	}{
		{DefaultCharacterInventoryFixtureName, reefSelectedBodyThreeBitEntryAnchor},
		{ResourceFixtureMoonUnlockedInventory, reefSelectedBodyThreeBitEntryAnchor},
		{ResourceFixtureVenusMissionInventory, reefSelectedBodyThreeBitEntryShortAnchor},
		{ResourceFixtureReefPreUnlockInventory, reefSelectedBodyThreeBitEntryShortAnchor},
		{ResourceFixtureReefUnlockedInventory, reefSelectedBodyThreeBitEntryAnchor},
	}
	children := make([]ResourceChild, len(fixtures))
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			child := mustFixtureChild(t, fixture.name, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			for entry := 0; entry < reefSelectedBodyThreeBitEntryCount; entry++ {
				got := readMSBUintBits(child.Body, fixture.anchor+entry*3, 3)
				if got != 3 && got != 7 {
					t.Fatalf("entry %d = %d, want packed status 3 or 7", entry, got)
				}
			}
			if got := readMSBUintBits(child.Body, fixture.anchor+reefSelectedBodyThreeBitEntryCount*3, 3); got != 5 {
				t.Fatalf("first field after status run = %d, want 5", got)
			}
		})
	}
	for i, fixture := range fixtures {
		children[i] = mustFixtureChild(t, fixture.name, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	}
	wantMatrix := map[int][]uint64{
		13:  {3, 3, 3, 3, 7},
		18:  {3, 3, 3, 3, 7},
		37:  {3, 7, 7, 7, 7},
		41:  {3, 3, 7, 7, 7},
		43:  {3, 3, 3, 3, 7},
		47:  {3, 3, 3, 3, 7},
		51:  {3, 3, 7, 7, 7},
		57:  {3, 3, 7, 7, 7},
		59:  {3, 3, 3, 7, 7},
		64:  {3, 3, 3, 3, 7},
		65:  {3, 3, 3, 3, 7},
		149: {3, 7, 7, 7, 7},
		261: {3, 3, 7, 7, 7},
		262: {3, 3, 3, 3, 7},
		450: {3, 7, 7, 7, 7},
		586: {3, 3, 7, 3, 3},
		608: {3, 7, 7, 7, 7},
		609: {3, 3, 7, 7, 7},
		611: {3, 7, 7, 7, 7},
		613: {3, 3, 3, 3, 7},
		614: {3, 3, 7, 7, 7},
	}
	for entry, want := range wantMatrix {
		for i, fixture := range fixtures {
			if got := readMSBUintBits(children[i].Body, fixture.anchor+entry*3, 3); got != want[i] {
				t.Fatalf("entry %d fixture %s = %d, want %d", entry, fixture.name, got, want[i])
			}
		}
	}
}

func TestDestinationPackedSequenceBeyondHistoricalBoundary(t *testing.T) {
	fixtures := []string{
		DefaultCharacterInventoryFixtureName,
		ResourceFixtureMoonUnlockedInventory,
		ResourceFixtureReefUnlockedInventory,
	}
	wantCounts := []map[uint64]int{
		{0: 4, 3: 1755, 4: 1, 5: 258, 7: 30},
		{0: 4, 3: 1737, 4: 1, 5: 258, 7: 48},
		{0: 4, 3: 1716, 4: 1, 5: 251, 7: 76},
	}
	wantLaterDifferences := [][]int{
		{677, 682, 685, 686, 696, 703, 793},
		{677, 682, 685, 686, 696, 703, 704, 793, 896, 1473, 1475, 1486, 1487, 1490, 1498, 1501},
	}
	values := make([][]uint64, len(fixtures))
	for fixtureIndex, fixture := range fixtures {
		t.Run(fixture, func(t *testing.T) {
			child := mustFixtureChild(t, fixture, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			counts := make(map[uint64]int)
			values[fixtureIndex] = make([]uint64, reefSelectedBodyUnlockFlagCapacity)
			for entry := 0; entry < reefSelectedBodyUnlockFlagCapacity; entry++ {
				value := readMSBUintBits(child.Body, reefSelectedBodyThreeBitEntryAnchor+entry*3, 3)
				values[fixtureIndex][entry] = value
				counts[value]++
			}
			if !reflect.DeepEqual(counts, wantCounts[fixtureIndex]) {
				t.Fatalf("raw three-bit value counts = %#v, want %#v", counts, wantCounts[fixtureIndex])
			}
		})
	}
	for i := 1; i < len(values); i++ {
		var changed []int
		for entry := reefSelectedBodyThreeBitEntryCount; entry < reefSelectedBodyUnlockFlagCapacity; entry++ {
			if values[0][entry] != values[i][entry] {
				changed = append(changed, entry)
			}
		}
		if !reflect.DeepEqual(changed, wantLaterDifferences[i-1]) {
			t.Fatalf("post-%d differences Tower -> %s = %v, want %v", reefSelectedBodyThreeBitEntryCount, fixtures[i], changed, wantLaterDifferences[i-1])
		}
	}
}

func TestProjectDestinationThreeBitCandidateModes(t *testing.T) {
	tower := mustFixtureChild(t, DefaultCharacterInventoryFixtureName, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	reef := mustFixtureChild(t, ResourceFixtureReefUnlockedInventory, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	tests := []struct {
		mode              string
		copiedEntries     []int
		valueSevenEntries []int
		valueSevenSlots   []int
		setCount          int
	}{
		{mode: DestinationProjectionModeReefTowerSelectedMarsDelta, copiedEntries: []int{13, 18, 43, 47, 64, 65}},
		{mode: DestinationProjectionModeReefTowerSelectedMarsDeltaLow, copiedEntries: []int{13, 18, 43}},
		{mode: DestinationProjectionModeReefTowerSelectedMarsDeltaHigh, copiedEntries: []int{47, 64, 65}},
		{mode: DestinationProjectionModeReefTowerSelectedEntry47, copiedEntries: []int{47}},
		{mode: DestinationProjectionModeReefTowerSelectedEntries6465, copiedEntries: []int{64, 65}},
		{mode: DestinationProjectionModeReefTowerSelectedEntry64, copiedEntries: []int{64}},
		{mode: DestinationProjectionModeReefTowerSelectedEntry65, copiedEntries: []int{65}},
		{mode: DestinationProjectionModeReefTowerSelectedAllEntries7, setCount: reefSelectedBodyThreeBitEntryCount},
		{mode: DestinationProjectionModeReefTowerSelectedAll2048Entries7, setCount: reefSelectedBodyUnlockFlagCapacity},
		{mode: DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879, valueSevenSlots: []int{879}},
		{mode: DestinationProjectionModeReefTowerSelectedTakenKingCampaign7, valueSevenSlots: []int{469, 470, 871, 872, 873, 874, 875, 876, 877, 878, 879, 880}},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			payload, err := projectMixedDestinationInventoryFixture(tt.mode, 0x34e)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
			if !ok {
				t.Fatal("projection missing selected activity")
			}
			want := append([]byte(nil), tower.Body...)
			if tt.setCount > 0 {
				for entry := 0; entry < tt.setCount; entry++ {
					writeMSBUintBits(want, reefSelectedBodyThreeBitEntryAnchor+entry*3, 3, 7)
				}
			} else {
				for _, entry := range tt.copiedEntries {
					startBit := reefSelectedBodyThreeBitEntryAnchor + entry*3
					writeMSBUintBits(want, startBit, 3, readMSBUintBits(reef.Body, startBit, 3))
				}
				for _, entry := range tt.valueSevenEntries {
					writeMSBUintBits(want, reefSelectedBodyThreeBitEntryAnchor+entry*3, 3, 7)
				}
				for _, slot := range tt.valueSevenSlots {
					writeMSBUintBits(want, reefSelectedBodyUnlockFlagAnchor+slot*3, 3, 7)
				}
			}
			if !bytes.Equal(got.Body, want) {
				t.Fatal("candidate projection differs outside requested entries")
			}
		})
	}
}

func TestDreadnaughtProjectionTargetsCorrectedSourceSlot879(t *testing.T) {
	if got, want := reefSelectedBodyUnlockFlagAnchor+879*3, reefSelectedBodyThreeBitEntryAnchor+874*3; got != want {
		t.Fatalf("source slot 879 bit = %#x, want historical entry 874 bit %#x", got, want)
	}
	if got, want := reefSelectedBodyUnlockFlagAnchor+879*3, 0x1cb1e; got != want {
		t.Fatalf("source slot 879 bit = %#x, want %#x", got, want)
	}
}
