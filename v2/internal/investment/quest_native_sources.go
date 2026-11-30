package investment

import (
	_ "embed"
	"sync"
)

// These identities come from the active PS3 source mapping rows, not from
// vendor display text. Source slots belong to their stated scope only.
type QuestNativeSourceDefinition struct {
	RuntimeID  uint16 `json:"runtimeID"`
	Scope      string `json:"scope"`
	SourceSlot int    `json:"sourceSlot"`
	PublicHash uint32 `json:"publicHash"`
}

//go:embed quest_native_sources.json.gz
var questNativeSourcesGzip []byte

type questNativeSourceCatalog struct {
	Flags   map[uint16]QuestNativeSourceDefinition
	Scalars map[uint16]QuestNativeSourceDefinition
}

var loadQuestNativeSources = sync.OnceValue(func() questNativeSourceCatalog {
	catalog := decodeEmbeddedGzipJSON[struct {
		Version      int                           `json:"version"`
		SourceSHA256 string                        `json:"sourceSHA256"`
		Flags        []QuestNativeSourceDefinition `json:"flags"`
		Scalars      []QuestNativeSourceDefinition `json:"scalars"`
	}](questNativeSourcesGzip)
	if catalog.Version != 1 || catalog.SourceSHA256 != UnlockFlagRowSHA256 {
		panic("quest native source mapping version mismatch")
	}
	flags := make(map[uint16]QuestNativeSourceDefinition, len(catalog.Flags))
	for _, definition := range catalog.Flags {
		if _, exists := flags[definition.RuntimeID]; exists {
			panic("duplicate quest native flag runtime ID")
		}
		flags[definition.RuntimeID] = definition
	}
	scalars := make(map[uint16]QuestNativeSourceDefinition, len(catalog.Scalars))
	for _, definition := range catalog.Scalars {
		if _, exists := scalars[definition.RuntimeID]; exists {
			panic("duplicate quest native scalar runtime ID")
		}
		scalars[definition.RuntimeID] = definition
	}
	return questNativeSourceCatalog{Flags: flags, Scalars: scalars}
})

func QuestNativeFlagDefinitionByRuntimeID(runtimeID uint16) (QuestNativeSourceDefinition, bool) {
	definition, ok := loadQuestNativeSources().Flags[runtimeID]
	return definition, ok
}

func QuestNativeScalarDefinitionByRuntimeID(runtimeID uint16) (QuestNativeSourceDefinition, bool) {
	definition, ok := loadQuestNativeSources().Scalars[runtimeID]
	return definition, ok
}
