package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

const (
	defaultAccountParentKey                   = 0x4000000007bad13f
	runtimeItemChildToken                     = BAP7BTokenRuntimeItem
	accountSummaryChildToken                  = BAP7BTokenAccountContainer
	selectedCharacterSummaryChildToken        = BAP7BTokenSelectedActivity
	itemRowBodyLen                            = 155
	itemKindBitOffset                         = 217
	itemKindBitWidth                          = 16
	itemReferenceKindBeforeKey                = 17
	DefaultCharacterInventoryFixtureName      = "tower-solo-gold-character-select-inventory"
	defaultCharacterInventoryFixtureSource    = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	defaultCharacterInventoryFixtureFrame     = 152
	BootstrapResourceFixtureName              = "tower-solo-gold-bootstrap-resource"
	bootstrapResourceFixtureSource            = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	bootstrapResourceFixtureFrame             = 118
	ResourceFixtureTowerSolo02BEFirst         = "tower-solo-gold-generated-0x02be-first-resource"
	ResourceFixtureTowerSoloAckGateOne        = "tower-solo-gold-generated-ack-gate-resource-1"
	ResourceFixtureTowerSoloAckGateTwo        = "tower-solo-gold-generated-ack-gate-resource-2"
	ResourceFixtureTowerSolo02BEDeferredOne   = "tower-solo-gold-generated-0x02be-deferred-resource-1"
	ResourceFixtureTowerSolo02BEDeferredTwo   = "tower-solo-gold-generated-0x02be-deferred-resource-2"
	ResourceFixtureTowerSolo0068Director      = "tower-solo-gold-generated-0x0068-director-resource"
	ResourceFixtureTowerSoloPostDirectorOne   = "tower-solo-gold-post-director-0x02be-resource-1"
	ResourceFixtureTowerSoloPostDirectorTwo   = "tower-solo-gold-post-director-0x02be-resource-2"
	ResourceFixtureTowerSoloActivityPrepOne   = "tower-solo-gold-activity-prep-resource-1"
	ResourceFixtureTowerSoloActivityPrepTwo   = "tower-solo-gold-activity-prep-resource-2"
	ResourceFixtureTowerSoloActivityPrepThree = "tower-solo-gold-activity-prep-resource-3"
	ResourceFixtureTowerSoloActivityPrepFour  = "tower-solo-gold-activity-prep-resource-4"
	ResourceFixtureMoonUnlockedInventory      = "moon-unlocked-selected-character-inventory"
	ResourceFixtureCreateInitialLoadout       = "create-warlock-0x01f5-initial-loadout"
	ResourceFixtureCreate02BEFirst            = "create-warlock-0x02be-first-resource"
	ResourceFixtureCreate0069                 = "create-warlock-0x0069-resource"
	ResourceFixtureCreate0068                 = "create-warlock-0x0068-resource"
	ResourceFixtureCreate02BESecond           = "create-warlock-0x02be-second-resource"
	ResourceFixtureCreateAckGateOne           = "create-warlock-ack-gate-resource-1"
	ResourceFixtureCreateAckGateTwo           = "create-warlock-ack-gate-resource-2"
	fallbackCharacterInventoryFixtureName     = "hardware-20260609-character-select-inventory"
	fallbackCharacterInventoryFixtureSource   = "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"
	fallbackCharacterInventoryFixtureFrame    = 153
	moonUnlockedInventoryFixtureSource        = "captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl"
	moonUnlockedInventoryFixtureFrame         = 153
	createCharacterFixtureSource              = "captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl"
	capturedCreateCharacterKey                = 0x200000000ef38648
)

type ProjectionOptions struct {
	UseFixture  bool
	FixtureName string
}

type ItemReceivedResourceUpdateInput struct {
	ParentKeyHex  string
	Sequence      uint32
	RuntimeKeyHex string
	RawBAPKind    uint16
}

type ResourceFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Context    uint32
	Payload    []byte
	List       ResourceList
}

type resourceFixtureDef struct {
	name       string
	sourcePath string
	frameOrder int
}

var resourceFixtureDefs = map[string]resourceFixtureDef{
	BootstrapResourceFixtureName: {
		name:       BootstrapResourceFixtureName,
		sourcePath: bootstrapResourceFixtureSource,
		frameOrder: bootstrapResourceFixtureFrame,
	},
	ResourceFixtureTowerSolo02BEFirst: {
		name:       ResourceFixtureTowerSolo02BEFirst,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 190,
	},
	ResourceFixtureTowerSoloAckGateOne: {
		name:       ResourceFixtureTowerSoloAckGateOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 197,
	},
	ResourceFixtureTowerSoloAckGateTwo: {
		name:       ResourceFixtureTowerSoloAckGateTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 198,
	},
	ResourceFixtureTowerSolo02BEDeferredOne: {
		name:       ResourceFixtureTowerSolo02BEDeferredOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 205,
	},
	ResourceFixtureTowerSolo02BEDeferredTwo: {
		name:       ResourceFixtureTowerSolo02BEDeferredTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 206,
	},
	ResourceFixtureTowerSolo0068Director: {
		name:       ResourceFixtureTowerSolo0068Director,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 213,
	},
	ResourceFixtureTowerSoloPostDirectorOne: {
		name:       ResourceFixtureTowerSoloPostDirectorOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 237,
	},
	ResourceFixtureTowerSoloPostDirectorTwo: {
		name:       ResourceFixtureTowerSoloPostDirectorTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 238,
	},
	ResourceFixtureTowerSoloActivityPrepOne: {
		name:       ResourceFixtureTowerSoloActivityPrepOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 302,
	},
	ResourceFixtureTowerSoloActivityPrepTwo: {
		name:       ResourceFixtureTowerSoloActivityPrepTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 303,
	},
	ResourceFixtureTowerSoloActivityPrepThree: {
		name:       ResourceFixtureTowerSoloActivityPrepThree,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 305,
	},
	ResourceFixtureTowerSoloActivityPrepFour: {
		name:       ResourceFixtureTowerSoloActivityPrepFour,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 307,
	},
	ResourceFixtureMoonUnlockedInventory: {
		name:       ResourceFixtureMoonUnlockedInventory,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: moonUnlockedInventoryFixtureFrame,
	},
	ResourceFixtureCreateInitialLoadout: {
		name:       ResourceFixtureCreateInitialLoadout,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 364,
	},
	ResourceFixtureCreate02BEFirst: {
		name:       ResourceFixtureCreate02BEFirst,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 399,
	},
	ResourceFixtureCreate0069: {
		name:       ResourceFixtureCreate0069,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 408,
	},
	ResourceFixtureCreate0068: {
		name:       ResourceFixtureCreate0068,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 420,
	},
	ResourceFixtureCreate02BESecond: {
		name:       ResourceFixtureCreate02BESecond,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 428,
	},
	ResourceFixtureCreateAckGateOne: {
		name:       ResourceFixtureCreateAckGateOne,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 435,
	},
	ResourceFixtureCreateAckGateTwo: {
		name:       ResourceFixtureCreateAckGateTwo,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 436,
	},
}

func ProjectCharacterInventory(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return ProjectCharacterInventoryWithOptions(ctx, store, characterID, sequence, ProjectionOptions{
		UseFixture: true,
	})
}

func ProjectCharacterInventoryWithOptions(ctx context.Context, store *db.Store, characterID string, sequence uint32, opts ProjectionOptions) ([]byte, error) {
	if store == nil {
		return nil, fmt.Errorf("nil DB store")
	}
	items, err := store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	selectedRefs, err := store.ListSelectedItemReferences(ctx, characterID)
	if err != nil {
		return nil, err
	}
	if opts.UseFixture {
		name := opts.FixtureName
		if name == "" {
			name = characterInventoryFixtureName(ctx, store, characterID)
		}
		if fixture, ok, err := LoadNamedResourceFixture(name); err != nil {
			return nil, err
		} else if ok {
			payload, err := projectCharacterInventoryFromFixture(fixture, items, selectedRefs, sequence)
			if err != nil {
				return nil, err
			}
			return payload, nil
		}
	}
	parent := ResourceParent{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: sequence,
		Flags:    1,
	}
	for _, item := range items {
		runtimeKey, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
		}
		parent.Children = append(parent.Children, ResourceChild{
			Token: runtimeItemChildToken,
			Key:   runtimeKey,
			Body:  projectRuntimeItemRow(runtimeKey, uint16(item.RawBAPKind)),
		})
	}
	return ResourceList{Parents: []ResourceParent{parent}}.MarshalPayload()
}

func characterInventoryFixtureName(ctx context.Context, store *db.Store, characterID string) string {
	if store == nil || strings.TrimSpace(characterID) == "" {
		return DefaultCharacterInventoryFixtureName
	}
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return DefaultCharacterInventoryFixtureName
	}
	progression := map[string]any{}
	if character.ProgressionJSON != "" {
		if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
			return DefaultCharacterInventoryFixtureName
		}
	}
	if normalizeProjectedDestination(progression["last_destination"]) == "moon" ||
		normalizeProjectedDestination(progression["orbit_background"]) == "moon" {
		return ResourceFixtureMoonUnlockedInventory
	}
	return DefaultCharacterInventoryFixtureName
}

func normalizeProjectedDestination(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "moon", "luna", "the_moon":
		return "moon"
	default:
		return text
	}
}

func BuildItemReceivedResourceUpdate(input ItemReceivedResourceUpdateInput) ([]byte, error) {
	parentKey := uint64(defaultAccountParentKey)
	if strings.TrimSpace(input.ParentKeyHex) != "" {
		parsed, err := parseHexUint64(input.ParentKeyHex)
		if err != nil {
			return nil, fmt.Errorf("parent key: %w", err)
		}
		parentKey = parsed
	}
	runtimeKey, err := parseHexUint64(input.RuntimeKeyHex)
	if err != nil {
		return nil, fmt.Errorf("runtime key: %w", err)
	}
	if input.RawBAPKind == 0 {
		return nil, fmt.Errorf("raw BAP kind is required")
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      parentKey,
		Sequence: input.Sequence,
		Flags:    1,
		Children: []ResourceChild{{
			Token: runtimeItemChildToken,
			Key:   runtimeKey,
			Body:  projectRuntimeItemRow(runtimeKey, input.RawBAPKind),
		}},
	}}}
	return list.MarshalPayload()
}

func ProjectCreatedCharacterInitialResources(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return ProjectCharacterResourceFixture(ctx, store, characterID, sequence, ResourceFixtureCreateInitialLoadout)
}

func ProjectCharacterResourceFixture(ctx context.Context, store *db.Store, characterID string, sequence uint32, fixtureName string) ([]byte, error) {
	if store == nil {
		return nil, fmt.Errorf("nil DB store")
	}
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return nil, err
	}
	items, err := store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	fixture, ok, err := LoadNamedResourceFixture(fixtureName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", fixtureName)
	}
	return projectCharacterResourceFixture(fixture, character, items, sequence)
}

func LoadNamedResourceFixture(name string) (ResourceFixture, bool, error) {
	switch name {
	case "", DefaultCharacterInventoryFixtureName:
		fixture, err := loadResourceFixtureFromCapture(DefaultCharacterInventoryFixtureName, defaultCharacterInventoryFixtureSource, defaultCharacterInventoryFixtureFrame)
		if err == nil {
			return fixture, true, nil
		}
		if !os.IsNotExist(err) {
			return ResourceFixture{}, false, err
		}
		fixture, err = loadResourceFixtureFromCapture(fallbackCharacterInventoryFixtureName, fallbackCharacterInventoryFixtureSource, fallbackCharacterInventoryFixtureFrame)
		if err == nil {
			return fixture, true, nil
		}
		if os.IsNotExist(err) {
			return ResourceFixture{}, false, nil
		}
		return ResourceFixture{}, false, err
	case fallbackCharacterInventoryFixtureName:
		fixture, err := loadResourceFixtureFromCapture(fallbackCharacterInventoryFixtureName, fallbackCharacterInventoryFixtureSource, fallbackCharacterInventoryFixtureFrame)
		if os.IsNotExist(err) {
			return ResourceFixture{}, false, nil
		}
		return fixture, err == nil, err
	default:
		def, ok := resourceFixtureDefs[name]
		if !ok {
			return ResourceFixture{}, false, fmt.Errorf("unknown resource fixture %q", name)
		}
		fixture, err := loadResourceFixtureFromCapture(def.name, def.sourcePath, def.frameOrder)
		if os.IsNotExist(err) {
			return ResourceFixture{}, false, nil
		}
		return fixture, err == nil, err
	}
}

func loadResourceFixtureFromCapture(name string, sourcePath string, frameOrder int) (ResourceFixture, error) {
	resolvedPath, err := resolveRepoRelativePath(sourcePath)
	if err != nil {
		return ResourceFixture{}, err
	}
	file, err := os.Open(resolvedPath)
	if err != nil {
		return ResourceFixture{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		var row struct {
			Kind       string `json:"kind"`
			ID         int    `json:"id"`
			Context    uint32 `json:"context"`
			FrameOrder int    `json:"frame_order"`
			PayloadHex string `json:"payload_hex"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return ResourceFixture{}, fmt.Errorf("%s:%d: %w", sourcePath, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgResourceList) || row.FrameOrder != frameOrder {
			continue
		}
		payload, err := hex.DecodeString(row.PayloadHex)
		if err != nil {
			return ResourceFixture{}, fmt.Errorf("%s:%d payload: %w", sourcePath, lineNo, err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			return ResourceFixture{}, fmt.Errorf("%s:%d resource payload: %w", sourcePath, lineNo, err)
		}
		return ResourceFixture{
			Name:       name,
			SourcePath: sourcePath,
			FrameOrder: frameOrder,
			Context:    row.Context,
			Payload:    append([]byte(nil), payload...),
			List:       list,
		}, nil
	}
	if err := scanner.Err(); err != nil {
		return ResourceFixture{}, err
	}
	return ResourceFixture{}, fmt.Errorf("resource fixture %q frame_order=%d not found in %s", name, frameOrder, sourcePath)
}

func resolveRepoRelativePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return candidate, os.ErrNotExist
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return path, os.ErrNotExist
		}
		dir = parent
	}
}

func projectCharacterInventoryFromFixture(fixture ResourceFixture, items []db.Item, selectedRefs []db.SelectedItemReference, sequence uint32) ([]byte, error) {
	if len(fixture.List.Parents) == 0 {
		return nil, fmt.Errorf("resource fixture %q has no parents", fixture.Name)
	}
	if fixture.Name == ResourceFixtureMoonUnlockedInventory {
		return projectResourceFixtureListOnly(fixture, sequence)
	}
	list := fixture.List.Clone()
	parent := &list.Parents[0]
	parent.Type = 4
	parent.Key = defaultAccountParentKey
	parent.Sequence = sequence

	itemsByKey := make(map[uint64]db.Item, len(items))
	for _, item := range items {
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
		}
		itemsByKey[key] = item
	}
	selectedRefsByKey := make(map[uint64]db.SelectedItemReference, len(selectedRefs))
	for _, ref := range selectedRefs {
		key, err := parseHexUint64(ref.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("selected reference %s runtime key: %w", ref.RuntimeKeyHex, err)
		}
		selectedRefsByKey[key] = ref
	}

	fixtureKinds := make(map[uint64]uint16)
	var itemTemplate []byte
	existing := make(map[uint64]bool)
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != runtimeItemChildToken {
			continue
		}
		if len(child.Body) >= itemRowBodyLen && itemTemplate == nil {
			itemTemplate = append([]byte(nil), child.Body...)
		}
		if len(child.Body)*8 >= itemKindBitOffset+itemKindBitWidth {
			fixtureKinds[child.Key] = uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth))
		}
		if item, ok := itemsByKey[child.Key]; ok {
			rewriteRuntimeItemRowForDBItem(child.Body, child.Key, item)
			existing[child.Key] = true
		}
	}
	if itemTemplate == nil {
		itemTemplate = projectRuntimeItemRow(0, 0)
	}

	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token == runtimeItemChildToken {
			continue
		}
		for key, item := range itemsByKey {
			sourceKind, ok := fixtureKinds[key]
			if !ok || sourceKind == 0 || sourceKind == uint16(item.RawBAPKind) {
				continue
			}
			if ref, ok := selectedRefsByKey[key]; ok {
				rewriteResourceListSelectedReference(child.Body, key, sourceKind, uint16(item.RawBAPKind), ref)
			}
			rewriteResourceListItemReferences(child.Body, key, sourceKind, uint16(item.RawBAPKind))
		}
	}

	for key, item := range itemsByKey {
		if existing[key] {
			continue
		}
		body := append([]byte(nil), itemTemplate...)
		rewriteRuntimeItemRowForDBItem(body, key, item)
		parent.Children = append(parent.Children, ResourceChild{
			Token: runtimeItemChildToken,
			Key:   key,
			Body:  body,
		})
	}
	if child, ok, err := buildSelectedReferenceOverlayChild(selectedRefs); err != nil {
		return nil, err
	} else if ok {
		parent.Children = append(parent.Children, child)
	}
	return list.MarshalPayload()
}

func projectResourceFixtureListOnly(fixture ResourceFixture, sequence uint32) ([]byte, error) {
	list := fixture.List.Clone()
	if len(list.Parents) == 0 {
		return nil, fmt.Errorf("resource fixture %q has no parents", fixture.Name)
	}
	for i := range list.Parents {
		list.Parents[i].Sequence = sequence
	}
	return list.MarshalPayload()
}

func projectCharacterResourceFixture(fixture ResourceFixture, character db.Character, items []db.Item, sequence uint32) ([]byte, error) {
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return nil, fmt.Errorf("character %s runtime key: %w", character.ID, err)
	}
	list := fixture.List.Clone()
	itemsByRawKind := make(map[uint16]db.Item, len(items))
	itemKeysByCaptured := make(map[uint64]uint64)
	for _, item := range items {
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
		}
		itemsByRawKind[uint16(item.RawBAPKind)] = item
		if capturedKey, ok := capturedItemKeyForRawKind(uint16(item.RawBAPKind)); ok {
			itemKeysByCaptured[capturedKey] = key
		}
	}

	for pi := range list.Parents {
		parent := &list.Parents[pi]
		parent.Key = replaceParentKey(parent.Key, characterKey)
		parent.Sequence = sequence
		for ci := range parent.Children {
			child := &parent.Children[ci]
			if child.Key == capturedCreateCharacterKey {
				child.Key = characterKey
			} else if replacement, ok := itemKeysByCaptured[child.Key]; ok {
				child.Key = replacement
			}
			replaceAllU64(child.Body, capturedCreateCharacterKey, characterKey)
			for capturedKey, replacement := range itemKeysByCaptured {
				replaceAllU64(child.Body, capturedKey, replacement)
			}
			if child.Token != runtimeItemChildToken || len(child.Body)*8 < itemKindBitOffset+itemKindBitWidth {
				continue
			}
			rawKind := uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth))
			item, ok := itemsByRawKind[rawKind]
			if !ok {
				continue
			}
			itemKey, err := parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
			}
			child.Key = itemKey
			rewriteRuntimeItemRow(child.Body, itemKey, rawKind)
		}
	}
	return list.MarshalPayload()
}

func replaceParentKey(key uint64, characterKey uint64) uint64 {
	if key == capturedCreateCharacterKey {
		return characterKey
	}
	return key
}

func capturedItemKeyForRawKind(rawKind uint16) (uint64, bool) {
	switch rawKind {
	case 0x82c9:
		return 0x60000019d457b198, true
	case 0x82c8:
		return 0x60000019d457b199, true
	case 0x8188:
		return 0x60000019d457b193, true
	case 0x8182:
		return 0x60000019d457b194, true
	case 0x8184:
		return 0x60000019d457b195, true
	case 0x818a:
		return 0x60000019d457b196, true
	case 0x8186:
		return 0x60000019d457b197, true
	case 0x835e:
		return 0x60000019d457b19a, true
	case 0x833d:
		return 0x60000019d457b19b, true
	case 0x8d70:
		return 0x60000019d457b15c, true
	case 0x9176:
		return 0x60000019d457b15d, true
	case 0x975d:
		return 0x60000019d457b15e, true
	default:
		return 0, false
	}
}

func replaceAllU64(buf []byte, oldValue uint64, newValue uint64) int {
	if oldValue == newValue || len(buf) < 8 {
		return 0
	}
	var oldBytes [8]byte
	var newBytes [8]byte
	binary.BigEndian.PutUint64(oldBytes[:], oldValue)
	binary.BigEndian.PutUint64(newBytes[:], newValue)
	count := 0
	for offset := 0; ; {
		index := bytes.Index(buf[offset:], oldBytes[:])
		if index < 0 {
			return count
		}
		start := offset + index
		copy(buf[start:start+8], newBytes[:])
		count++
		offset = start + 8
		if offset >= len(buf) {
			return count
		}
	}
}

func projectRuntimeItemRow(runtimeKey uint64, rawKind uint16) []byte {
	body := make([]byte, itemRowBodyLen)
	rewriteRuntimeItemRow(body, runtimeKey, rawKind)
	return body
}

func rewriteRuntimeItemRow(body []byte, runtimeKey uint64, rawKind uint16) {
	writeMSBUintBits(body, 0, 1, 1)
	writeMSBUintBits(body, 1, 64, runtimeKey)
	writeMSBUintBits(body, itemKindBitOffset, itemKindBitWidth, uint64(rawKind))
}

func rewriteRuntimeItemRowForDBItem(body []byte, runtimeKey uint64, item db.Item) {
	rawKind := uint16(item.RawBAPKind)
	rewriteRuntimeItemRow(body, runtimeKey, rawKind)
	if !isQuestDBItem(item) || len(body) < questRuntimeTailSelectorOffset+2 {
		return
	}
	if def, ok := KnownQuestKindByRawKind(rawKind); ok {
		binary.BigEndian.PutUint16(body[questRuntimeTailSelectorOffset:questRuntimeTailSelectorOffset+2], def.TailSelector)
	}
}

func isQuestDBItem(item db.Item) bool {
	if strings.EqualFold(item.Bucket, "quest") {
		return true
	}
	_, ok := KnownQuestKindByRawKind(uint16(item.RawBAPKind))
	return ok
}

func buildSelectedReferenceOverlayChild(selectedRefs []db.SelectedItemReference) (ResourceChild, bool, error) {
	if len(selectedRefs) == 0 {
		return ResourceChild{}, false, nil
	}
	entries := make([]SelectedReferenceEntry, 0, len(selectedRefs))
	count := uint32(0)
	for _, ref := range selectedRefs {
		key, err := parseHexUint64(ref.RuntimeKeyHex)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference %s runtime key: %w", ref.RuntimeKeyHex, err)
		}
		if ref.SelectedCount > 0 && uint32(ref.SelectedCount) > count {
			count = uint32(ref.SelectedCount)
		}
		kind := uint16(ref.RawBAPKind)
		meta0, err := selectedReferenceMetaInt32(ref.Meta0)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference slot %d meta0: %w", ref.Slot, err)
		}
		meta1, err := selectedReferenceMetaInt32(ref.Meta1)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference slot %d meta1: %w", ref.Slot, err)
		}
		meta2, err := selectedReferenceMetaInt32(ref.Meta2)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference slot %d meta2: %w", ref.Slot, err)
		}
		entries = append(entries, SelectedReferenceEntry{
			Slot: ref.Slot,
			Kind: &kind,
			Key:  &key,
			Meta: [3]*int32{meta0, meta1, meta2},
		})
	}
	body, err := BuildSelectedReferenceDeltaBody(count, entries)
	if err != nil {
		return ResourceChild{}, false, err
	}
	return ResourceChild{
		Token: selectedCharacterSummaryChildToken,
		Key:   selectedCharacterResourceKey,
		Body:  body,
	}, true, nil
}

func selectedReferenceMetaInt32(value *int) (*int32, error) {
	if value == nil {
		return nil, nil
	}
	if *value < -selectedReferenceCountBias || *value > selectedReferenceCountBias-1 {
		return nil, fmt.Errorf("value %d outside biased i32 range", *value)
	}
	out := int32(*value)
	return &out, nil
}

func rewriteResourceListItemReferences(body []byte, targetKey uint64, sourceKind uint16, overrideKind uint16) int {
	bitLen := len(body) * 8
	if bitLen < 64+itemReferenceKindBeforeKey {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != targetKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		if kindBit < 0 || kindBit+itemKindBitWidth > bitLen {
			continue
		}
		if current := readMSBUintBits(body, kindBit, itemKindBitWidth); current != uint64(sourceKind) {
			continue
		}
		writeMSBUintBits(body, kindBit, itemKindBitWidth, uint64(overrideKind))
		rewrites++
	}
	return rewrites
}

func rewriteResourceListSelectedReference(body []byte, targetKey uint64, sourceKind uint16, overrideKind uint16, ref db.SelectedItemReference) int {
	bitLen := len(body) * 8
	if bitLen < 64+itemReferenceKindBeforeKey+1 {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != targetKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		kindPresentBit := kindBit - 1
		keyPresentBit := keyBit - 1
		if kindPresentBit < 0 || keyPresentBit < 0 || kindBit+itemKindBitWidth > bitLen {
			continue
		}
		if readMSBUintBits(body, kindPresentBit, 1) != 1 || readMSBUintBits(body, keyPresentBit, 1) != 1 {
			continue
		}
		if current := readMSBUintBits(body, kindBit, itemKindBitWidth); current != uint64(sourceKind) {
			continue
		}
		writeMSBUintBits(body, kindBit, itemKindBitWidth, uint64(overrideKind))
		metaBit := keyBit + 64
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta0)
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta1)
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta2)
		rewrites++
	}
	return rewrites
}

func rewriteOptionalSelectedReferenceMeta(body []byte, bitLen int, bit *int, value *int) {
	if *bit >= bitLen {
		return
	}
	present := readMSBUintBits(body, *bit, 1)
	*bit++
	if present == 0 {
		return
	}
	if *bit+32 > bitLen {
		return
	}
	if value != nil {
		writeMSBUintBits(body, *bit, 32, uint64(uint32(int64(*value)+selectedReferenceCountBias)))
	}
	*bit += 32
}

func rewriteResourceListItemReferenceKeyAndKind(body []byte, sourceKey uint64, targetKey uint64, sourceKind uint16, targetKind uint16) int {
	bitLen := len(body) * 8
	if bitLen < 64+itemReferenceKindBeforeKey {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != sourceKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		if kindBit < 0 || kindBit+itemKindBitWidth > bitLen {
			continue
		}
		if current := readMSBUintBits(body, kindBit, itemKindBitWidth); current != uint64(sourceKind) {
			continue
		}
		writeMSBUintBits(body, kindBit, itemKindBitWidth, uint64(targetKind))
		writeMSBUintBits(body, keyBit, 64, targetKey)
		rewrites++
	}
	return rewrites
}

func writeMSBUintBits(buf []byte, bitOffset int, width int, value uint64) {
	for i := 0; i < width; i++ {
		shift := width - 1 - i
		bit := (value >> shift) & 1
		setMSBBit(buf, bitOffset+i, bit == 1)
	}
}

func setMSBBit(buf []byte, bitOffset int, value bool) {
	byteIndex := bitOffset / 8
	if byteIndex < 0 || byteIndex >= len(buf) {
		return
	}
	mask := byte(1 << uint(7-(bitOffset%8)))
	if value {
		buf[byteIndex] |= mask
		return
	}
	buf[byteIndex] &^= mask
}

func readMSBUintBits(buf []byte, bitOffset int, width int) uint64 {
	var out uint64
	for i := 0; i < width; i++ {
		byteIndex := (bitOffset + i) / 8
		if byteIndex < 0 || byteIndex >= len(buf) {
			return out
		}
		mask := byte(1 << uint(7-((bitOffset+i)%8)))
		out <<= 1
		if buf[byteIndex]&mask != 0 {
			out |= 1
		}
	}
	return out
}

func parseHexUint64(text string) (uint64, error) {
	if len(text) == 16 {
		return strconv.ParseUint(text, 16, 64)
	}
	if _, err := hex.DecodeString(text); err != nil {
		return 0, err
	}
	return strconv.ParseUint(text, 16, 64)
}
