package bap

import (
	"bytes"
	"context"
	"encoding/binary"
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

func TestProjectCharacterInventoryFixtureEnvOverride(t *testing.T) {
	defaultFixture, ok, err := LoadNamedResourceFixture(DefaultCharacterInventoryFixtureName)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("default character inventory fixture was not loaded")
	}
	overrideFixture, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonUnlockedSelectedInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("moon unlocked character inventory fixture was not loaded")
	}
	t.Setenv(characterInventoryFixtureEnv, ResourceFixtureMoonUnlockedSelectedInventory)

	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	payload, err := ProjectCharacterInventory(ctx, store, "titan-light8", 0x93)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	if parent.Sequence != 0x93 {
		t.Fatalf("fixture-backed parent sequence = %#x, want 0x93", parent.Sequence)
	}
	if len(parent.Children) < overrideFixture.List.ChildCount() || len(parent.Children) <= defaultFixture.List.ChildCount() {
		t.Fatalf("child count = %d, default fixture %d, override fixture %d", len(parent.Children), defaultFixture.List.ChildCount(), overrideFixture.List.ChildCount())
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

func TestLoadMay29Light8ProgressionResourceFixtures(t *testing.T) {
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		payloadLen int
		parentType uint32
		children   int
	}{
		{ResourceFixtureMay29Light8Bootstrap, 262, 1, 17285, 4, 1},
		{ResourceFixtureMay29Light8SelectedInventory, 291, 2, 23929, 4, 22},
		{ResourceFixtureMay29Light8EB4BDelta103, 323, 3, 188, 4, 1},
		{ResourceFixtureMay29Light8Type2State4A, 335, 4, 177, 2, 2},
		{ResourceFixtureMay29Light8Type0State54, 336, 5, 2092, 0, 2},
		{ResourceFixtureMay29Light8Type2E2744B, 343, 6, 46, 2, 1},
		{ResourceFixtureMay29Light8EB4BDelta104, 344, 7, 128, 4, 1},
		{ResourceFixtureMay29Light8EB4BDelta105, 351, 8, 61, 4, 1},
		{ResourceFixtureMay29Light8EB4BDelta106, 377, 9, 100, 4, 1},
		{ResourceFixtureMay29Light8Type0State55, 403, 10, 160, 0, 1},
		{ResourceFixtureMay29Light8EB4BDelta107, 404, 11, 429, 4, 1},
		{ResourceFixtureMay29Light8Type0State56, 415, 12, 160, 0, 1},
		{ResourceFixtureMay29Light8EB4BDelta108, 416, 13, 429, 4, 1},
		{ResourceFixtureMay29Light8Type0State57, 441, 14, 91, 0, 1},
		{ResourceFixtureMay29Light8EB4BDelta109, 442, 15, 429, 4, 1},
		{ResourceFixtureMay29Light8Type0State58, 453, 16, 91, 0, 1},
		{ResourceFixtureMay29Light8EB4BDelta10A, 454, 17, 429, 4, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatal("May 29 light8 resource fixture was not loaded")
			}
			if fixture.Name != tt.name ||
				fixture.SourcePath != may29Light8FixtureSource ||
				fixture.FrameOrder != tt.frameOrder ||
				fixture.Context != tt.context ||
				len(fixture.Payload) != tt.payloadLen {
				t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
			}
			if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != tt.children {
				t.Fatalf("fixture counts = parents %d children %d, want 1/%d", fixture.List.ParentCount(), fixture.List.ChildCount(), tt.children)
			}
			if got := fixture.List.Parents[0].Type; got != tt.parentType {
				t.Fatalf("parent type = %d, want %d", got, tt.parentType)
			}
		})
	}
}

func TestLoadJun04TowerPostmasterInventoryFixture(t *testing.T) {
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureJun04TowerPostmasterInventory)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("June 4 Tower/Postmaster resource fixture was not loaded")
	}
	if fixture.Name != ResourceFixtureJun04TowerPostmasterInventory ||
		fixture.SourcePath != jun04TowerPostmasterFixtureSource ||
		fixture.FrameOrder != 450 ||
		fixture.Context != 2 ||
		len(fixture.Payload) != 24384 {
		t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != 22 {
		t.Fatalf("fixture counts = parents %d children %d, want 1/22", fixture.List.ParentCount(), fixture.List.ChildCount())
	}
}

func TestLoadJun04TowerPostmasterDirectorResourceFixtures(t *testing.T) {
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		payloadLen int
		parentType uint32
		children   int
	}{
		{ResourceFixtureJun04TowerPostmaster02BEFirst, 481, 3, 132, 4, 1},
		{ResourceFixtureJun04TowerPostmaster02BESecond, 494, 4, 58, 4, 1},
		{ResourceFixtureJun04TowerPostmasterAckGateOne, 501, 5, 2092, 0, 2},
		{ResourceFixtureJun04TowerPostmasterAckGateTwo, 503, 6, 177, 2, 2},
		{ResourceFixtureJun04TowerPostmaster02BEDeferredOne, 509, 7, 46, 2, 1},
		{ResourceFixtureJun04TowerPostmaster02BEDeferredTwo, 510, 8, 128, 4, 1},
		{ResourceFixtureJun04TowerPostmaster0068Director, 517, 9, 317, 4, 1},
		{ResourceFixtureJun04TowerPostmasterPostDirector1, 540, 10, 45, 2, 1},
		{ResourceFixtureJun04TowerPostmasterPostDirector2, 541, 11, 103, 4, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatalf("%s was not loaded", tt.name)
			}
			if fixture.Name != tt.name ||
				fixture.SourcePath != jun04TowerPostmasterFixtureSource ||
				fixture.FrameOrder != tt.frameOrder ||
				fixture.Context != tt.context ||
				len(fixture.Payload) != tt.payloadLen {
				t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
			}
			if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != tt.children {
				t.Fatalf("fixture counts = parents %d children %d, want 1/%d", fixture.List.ParentCount(), fixture.List.ChildCount(), tt.children)
			}
			if got := fixture.List.Parents[0].Type; got != tt.parentType {
				t.Fatalf("parent type = %d, want %d", got, tt.parentType)
			}
		})
	}
}

func TestLoadMoonUnlockedResourceFixtures(t *testing.T) {
	tests := []struct {
		name       string
		sourcePath string
		frameOrder int
		context    uint32
		payloadLen int
		parentType uint32
		children   int
	}{
		{ResourceFixtureMoonUnlockedSelectedInventory, moonUnlockedFixtureSource, 153, 2, 28184, 4, 47},
		{ResourceFixtureMoonUnlocked02BEFirst, moonUnlockedFixtureSource, 188, 3, 179, 4, 1},
		{ResourceFixtureMoonUnlockedAckGateType2, moonUnlockedFixtureSource, 202, 4, 177, 2, 2},
		{ResourceFixtureMoonUnlockedAckGateType0, moonUnlockedFixtureSource, 203, 5, 2092, 0, 2},
		{ResourceFixtureMoonUnlocked02BEDeferredOne, moonUnlockedFixtureSource, 210, 6, 46, 2, 1},
		{ResourceFixtureMoonUnlocked02BEDeferredTwo, moonUnlockedFixtureSource, 211, 7, 184, 4, 1},
		{ResourceFixtureMoonUnlocked0068Director, moonUnlockedFixtureSource, 217, 8, 61, 4, 1},
		{ResourceFixtureMoonUnlockTransition0068Type2, moonUnlockTransitionFixtureSource, 61679, 614, 49, 2, 1},
		{ResourceFixtureMoonUnlockTransition0068Director, moonUnlockTransitionFixtureSource, 61680, 615, 110, 4, 2},
		{ResourceFixtureMoonUnlockTransition02BEType2, moonUnlockTransitionFixtureSource, 61687, 616, 45, 2, 1},
		{ResourceFixtureMoonUnlockTransition02BE, moonUnlockTransitionFixtureSource, 61688, 617, 59, 4, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatalf("%s was not loaded", tt.name)
			}
			if fixture.Name != tt.name ||
				fixture.SourcePath != tt.sourcePath ||
				fixture.FrameOrder != tt.frameOrder ||
				fixture.Context != tt.context ||
				len(fixture.Payload) != tt.payloadLen {
				t.Fatalf("fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
			}
			if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != tt.children {
				t.Fatalf("fixture counts = parents %d children %d, want 1/%d", fixture.List.ParentCount(), fixture.List.ChildCount(), tt.children)
			}
			if got := fixture.List.Parents[0].Type; got != tt.parentType {
				t.Fatalf("parent type = %d, want %d", got, tt.parentType)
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
