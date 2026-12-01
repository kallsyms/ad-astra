package investment

import (
	_ "embed"
	"sync"
)

// Objective order is the order in the public item's objectiveHashes array.
// It addresses 80801732.root.6; hashes are API identifiers, not wire selectors.
type QuestObjective struct {
	Hash     uint32 `json:"hash"`
	Target   int32  `json:"target"`
	Selector int16  `json:"selector"`
}
type QuestDefinition struct {
	RawKind    uint16           `json:"raw_kind"`
	PublicHash uint32           `json:"public_hash"`
	Name       string           `json:"name"`
	Objectives []QuestObjective `json:"objectives"`
}

//go:embed quest_objectives.json.gz
var questObjectiveCatalogGzip []byte

var loadQuestDefinitions = sync.OnceValue(func() map[uint16]QuestDefinition {
	catalog := decodeEmbeddedGzipJSON[struct {
		Quests []QuestDefinition `json:"quests"`
	}](questObjectiveCatalogGzip)
	out := make(map[uint16]QuestDefinition, len(catalog.Quests))
	for _, q := range catalog.Quests {
		if _, exists := out[q.RawKind]; exists {
			panic("duplicate quest kind")
		}
		if len(q.Objectives) == 0 || len(q.Objectives) > 8 {
			panic("invalid quest objective count")
		}
		seen := map[uint32]bool{}
		for _, o := range q.Objectives {
			if o.Hash == 0 || o.Target <= 0 || o.Selector < 0 || seen[o.Hash] {
				panic("invalid quest objective definition")
			}
			seen[o.Hash] = true
		}
		out[q.RawKind] = q
	}
	return out
})

func QuestByRawKind(kind uint16) (QuestDefinition, bool) {
	q, ok := loadQuestDefinitions()[kind]
	if !ok {
		if item, known := roiCampaignItemByKind(kind); known {
			return OrbisQuestByPublicHash(item.Hash)
		}
	}
	q.Objectives = append([]QuestObjective(nil), q.Objectives...)
	return q, ok
}
