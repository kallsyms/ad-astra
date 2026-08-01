package investment

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	UnlockFlagProgressionKey = "unlock_flags"
	UnlockFlagCount          = 1628
	UnlockFlagCapacity       = 2048

	UnlockFlagPackageName    = "ps3_investment_globals_012f_4"
	UnlockFlagTag            = uint32(0x80a5f249)
	UnlockFlagReference      = uint32(0x8080189f)
	UnlockFlagTableOffset    = 0x51d0
	UnlockFlagRecordWidth    = 8
	UnlockFlagRowSHA256      = "c94b217f8b694a821863a0bfb18df2889437d2621bc225627d92c6470eb32a95"
	UnlockFlagRegistrySHA256 = unlockFlagRegistryNormalizedSHA256
)

// UnlockFlagUsage is one evidence-qualified consumer of an unlock flag. These
// descriptions are reverse-engineering joins; they are not canonical names
// stored in the investment source-map row.
type UnlockFlagUsage struct {
	Kind        string `json:"kind"`
	Description string `json:"description"`
	Evidence    string `json:"evidence"`
}

type unlockFlagCatalogEntry struct {
	Name   string
	Usages []UnlockFlagUsage
}

// UnlockFlagDefinition is one record from the selected-character source table.
// SourceSlot is implicit in the package row as the record index. Name and
// Usages are derived joins because the row does not contain display names.
type UnlockFlagDefinition struct {
	SourceSlot int
	PublicHash uint32
	RuntimeID  uint16
	Name       string
	Annotation string
	Usages     []UnlockFlagUsage
}

var unlockFlagAnnotations = map[int]string{
	62:  "Venus / Reef exposure (live-proven)",
	70:  "Mars exposure (live-proven)",
	879: "Dreadnaught direct simple requirement (static join; insufficient alone)",
}

var (
	unlockFlagDefinitions = mustDecodeUnlockFlagDefinitions()
	unlockFlagsByHash     = indexUnlockFlagsByHash(unlockFlagDefinitions)
	unlockFlagsByRuntime  = indexUnlockFlagsByRuntime(unlockFlagDefinitions)
)

func Definitions() []UnlockFlagDefinition {
	out := make([]UnlockFlagDefinition, len(unlockFlagDefinitions))
	for index, definition := range unlockFlagDefinitions {
		out[index] = cloneUnlockFlagDefinition(definition)
	}
	return out
}

func NamedDefinitionCount() int {
	return len(unlockFlagUsageCatalog)
}

func DefinitionBySourceSlot(sourceSlot int) (UnlockFlagDefinition, bool) {
	if sourceSlot < 0 || sourceSlot >= len(unlockFlagDefinitions) {
		return UnlockFlagDefinition{}, false
	}
	return cloneUnlockFlagDefinition(unlockFlagDefinitions[sourceSlot]), true
}

func DefinitionByPublicHash(publicHash uint32) (UnlockFlagDefinition, bool) {
	definition, ok := unlockFlagsByHash[publicHash]
	return cloneUnlockFlagDefinition(definition), ok
}

func DefinitionByRuntimeID(runtimeID uint16) (UnlockFlagDefinition, bool) {
	definition, ok := unlockFlagsByRuntime[runtimeID]
	return cloneUnlockFlagDefinition(definition), ok
}

func cloneUnlockFlagDefinition(definition UnlockFlagDefinition) UnlockFlagDefinition {
	definition.Usages = append([]UnlockFlagUsage(nil), definition.Usages...)
	return definition
}

// CharacterUnlockFlags decodes explicit per-character overrides from the
// progression document. Missing unlock_flags means no overrides.
func CharacterUnlockFlags(progressionJSON string) (map[int]uint8, error) {
	values := make(map[int]uint8)
	if strings.TrimSpace(progressionJSON) == "" {
		return values, nil
	}
	var progression map[string]json.RawMessage
	if err := json.Unmarshal([]byte(progressionJSON), &progression); err != nil {
		return nil, fmt.Errorf("decode character progression: %w", err)
	}
	raw, ok := progression[UnlockFlagProgressionKey]
	if !ok || string(raw) == "null" {
		return values, nil
	}
	var encoded map[string]json.RawMessage
	if err := json.Unmarshal(raw, &encoded); err != nil {
		return nil, fmt.Errorf("decode %s: %w", UnlockFlagProgressionKey, err)
	}
	for key, rawValue := range encoded {
		sourceSlot, err := strconv.Atoi(key)
		if err != nil {
			return nil, fmt.Errorf("decode %s source slot %q: %w", UnlockFlagProgressionKey, key, err)
		}
		if strconv.Itoa(sourceSlot) != key {
			return nil, fmt.Errorf("decode %s: source slot key %q is not canonical decimal", UnlockFlagProgressionKey, key)
		}
		if _, ok := DefinitionBySourceSlot(sourceSlot); !ok {
			return nil, fmt.Errorf("decode %s: source slot %d is not in the active investment table", UnlockFlagProgressionKey, sourceSlot)
		}
		var value int
		if err := json.Unmarshal(rawValue, &value); err != nil {
			return nil, fmt.Errorf("decode %s source slot %d: %w", UnlockFlagProgressionKey, sourceSlot, err)
		}
		if value < 0 || value > 7 {
			return nil, fmt.Errorf("decode %s source slot %d: value %d exceeds three bits", UnlockFlagProgressionKey, sourceSlot, value)
		}
		values[sourceSlot] = uint8(value)
	}
	return values, nil
}

// EncodeCharacterUnlockFlags returns the stable JSON object stored at
// progression_json.unlock_flags. The decimal source-slot keys are sorted by
// encoding/json when the outer progression document is persisted.
func EncodeCharacterUnlockFlags(values map[int]uint8) (map[string]uint8, error) {
	encoded := make(map[string]uint8, len(values))
	for sourceSlot, value := range values {
		if _, ok := DefinitionBySourceSlot(sourceSlot); !ok {
			return nil, fmt.Errorf("source slot %d is not in the active investment table", sourceSlot)
		}
		if value > 7 {
			return nil, fmt.Errorf("source slot %d value %d exceeds three bits", sourceSlot, value)
		}
		encoded[strconv.Itoa(sourceSlot)] = value
	}
	return encoded, nil
}

func SortedSourceSlots(values map[int]uint8) []int {
	slots := make([]int, 0, len(values))
	for sourceSlot := range values {
		slots = append(slots, sourceSlot)
	}
	sort.Ints(slots)
	return slots
}

func mustDecodeUnlockFlagDefinitions() []UnlockFlagDefinition {
	raw, err := hex.DecodeString(unlockFlagRegistryHex)
	if err != nil {
		panic(fmt.Sprintf("decode generated investment unlock flags: %v", err))
	}
	if len(raw) != UnlockFlagCount*6 {
		panic(fmt.Sprintf("generated investment unlock flags have %d bytes, want %d", len(raw), UnlockFlagCount*6))
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != unlockFlagRegistryNormalizedSHA256 {
		panic("generated investment unlock-flag checksum mismatch")
	}
	definitions := make([]UnlockFlagDefinition, UnlockFlagCount)
	seenHashes := make(map[uint32]struct{}, UnlockFlagCount)
	seenRuntimeIDs := make(map[uint16]struct{}, UnlockFlagCount)
	for sourceSlot := 0; sourceSlot < UnlockFlagCount; sourceSlot++ {
		offset := sourceSlot * 6
		publicHash := binary.BigEndian.Uint32(raw[offset : offset+4])
		runtimeID := binary.BigEndian.Uint16(raw[offset+4 : offset+6])
		if _, ok := seenHashes[publicHash]; ok {
			panic(fmt.Sprintf("duplicate investment unlock-flag public hash 0x%08x", publicHash))
		}
		if _, ok := seenRuntimeIDs[runtimeID]; ok {
			panic(fmt.Sprintf("duplicate investment unlock-flag runtime ID 0x%04x", runtimeID))
		}
		seenHashes[publicHash] = struct{}{}
		seenRuntimeIDs[runtimeID] = struct{}{}
		catalog := unlockFlagUsageCatalog[sourceSlot]
		definitions[sourceSlot] = UnlockFlagDefinition{
			SourceSlot: sourceSlot,
			PublicHash: publicHash,
			RuntimeID:  runtimeID,
			Name:       catalog.Name,
			Annotation: unlockFlagAnnotations[sourceSlot],
			Usages:     append([]UnlockFlagUsage(nil), catalog.Usages...),
		}
	}
	return definitions
}

func indexUnlockFlagsByHash(definitions []UnlockFlagDefinition) map[uint32]UnlockFlagDefinition {
	index := make(map[uint32]UnlockFlagDefinition, len(definitions))
	for _, definition := range definitions {
		index[definition.PublicHash] = definition
	}
	return index
}

func indexUnlockFlagsByRuntime(definitions []UnlockFlagDefinition) map[uint16]UnlockFlagDefinition {
	index := make(map[uint16]UnlockFlagDefinition, len(definitions))
	for _, definition := range definitions {
		index[definition.RuntimeID] = definition
	}
	return index
}
