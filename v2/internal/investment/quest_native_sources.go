package investment

import (
	_ "embed"
	"encoding/json"
)

// These identities come from the active PS3 source mapping rows, not from
// vendor display text. Source slots belong to their stated scope only.
type QuestNativeSourceDefinition struct {
	RuntimeID  uint16 `json:"runtimeID"`
	Scope      string `json:"scope"`
	SourceSlot int    `json:"sourceSlot"`
	PublicHash uint32 `json:"publicHash"`
}

//go:embed quest_native_sources.json
var questNativeSourcesJSON []byte

var questNativeSources = func() struct {
	Flags   map[uint16]QuestNativeSourceDefinition
	Scalars map[uint16]QuestNativeSourceDefinition
} {
	var catalog struct {
		Version      int                           `json:"version"`
		SourceSHA256 string                        `json:"sourceSHA256"`
		Flags        []QuestNativeSourceDefinition `json:"flags"`
		Scalars      []QuestNativeSourceDefinition `json:"scalars"`
	}
	if err := json.Unmarshal(questNativeSourcesJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.Version != 1 || catalog.SourceSHA256 != UnlockFlagRowSHA256 {
		panic("quest native source mapping version mismatch")
	}
	flags := make(map[uint16]QuestNativeSourceDefinition)
	for _, definition := range catalog.Flags {
		if _, exists := flags[definition.RuntimeID]; exists {
			panic("duplicate quest native flag runtime ID")
		}
		flags[definition.RuntimeID] = definition
	}
	scalars := make(map[uint16]QuestNativeSourceDefinition)
	for _, definition := range catalog.Scalars {
		if _, exists := scalars[definition.RuntimeID]; exists {
			panic("duplicate quest native scalar runtime ID")
		}
		scalars[definition.RuntimeID] = definition
	}
	return struct {
		Flags   map[uint16]QuestNativeSourceDefinition
		Scalars map[uint16]QuestNativeSourceDefinition
	}{flags, scalars}
}()

func QuestNativeFlagDefinitionByRuntimeID(runtimeID uint16) (QuestNativeSourceDefinition, bool) {
	definition, ok := questNativeSources.Flags[runtimeID]
	return definition, ok
}

func QuestNativeScalarDefinitionByRuntimeID(runtimeID uint16) (QuestNativeSourceDefinition, bool) {
	definition, ok := questNativeSources.Scalars[runtimeID]
	return definition, ok
}
