package bap

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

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
	fallbackCharacterInventoryFixtureName     = "hardware-20260609-character-select-inventory"
	fallbackCharacterInventoryFixtureSource   = "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"
	fallbackCharacterInventoryFixtureFrame    = 153
)

type ProjectionOptions struct {
	UseFixture  bool
	FixtureName string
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
}

func ProjectCharacterInventory(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return ProjectCharacterInventoryWithOptions(ctx, store, characterID, sequence, ProjectionOptions{
		UseFixture:  true,
		FixtureName: DefaultCharacterInventoryFixtureName,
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
	if opts.UseFixture {
		name := opts.FixtureName
		if name == "" {
			name = DefaultCharacterInventoryFixtureName
		}
		if fixture, ok, err := LoadNamedResourceFixture(name); err != nil {
			return nil, err
		} else if ok {
			payload, err := projectCharacterInventoryFromFixture(fixture, items, sequence)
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

func projectCharacterInventoryFromFixture(fixture ResourceFixture, items []db.Item, sequence uint32) ([]byte, error) {
	if len(fixture.List.Parents) == 0 {
		return nil, fmt.Errorf("resource fixture %q has no parents", fixture.Name)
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
			rewriteRuntimeItemRow(child.Body, child.Key, uint16(item.RawBAPKind))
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
			rewriteResourceListItemReferences(child.Body, key, sourceKind, uint16(item.RawBAPKind))
		}
	}

	for key, item := range itemsByKey {
		if existing[key] {
			continue
		}
		body := append([]byte(nil), itemTemplate...)
		rewriteRuntimeItemRow(body, key, uint16(item.RawBAPKind))
		parent.Children = append(parent.Children, ResourceChild{
			Token: runtimeItemChildToken,
			Key:   key,
			Body:  body,
		})
	}
	return list.MarshalPayload()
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
