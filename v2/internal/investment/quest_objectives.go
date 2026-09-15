package investment

import (
	_ "embed"
	"encoding/json"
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

//go:embed quest_objectives.json
var questObjectiveCatalog []byte

var questDefinitions = func() map[uint16]QuestDefinition {
	var catalog struct {
		Quests []QuestDefinition `json:"quests"`
	}
	if err := json.Unmarshal(questObjectiveCatalog, &catalog); err != nil {
		panic(err)
	}
	out := make(map[uint16]QuestDefinition)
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
}()

func QuestByRawKind(kind uint16) (QuestDefinition, bool) {
	q, ok := questDefinitions[kind]
	q.Objectives = append([]QuestObjective(nil), q.Objectives...)
	return q, ok
}
