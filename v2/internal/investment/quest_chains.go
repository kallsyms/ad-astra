package investment

import (
	"fmt"
	"sync"
)

type questChainEntry struct {
	Step   QuestChainStep
	Parent uint32
	Story  *StoryQuestStep
}

// The evidence documents may repeat an already established chain. Merge at the boundary so
// every successor lookup uses one catalog, without discarding story declarations
// or their package provenance. Duplicate identities are a content error.
var loadQuestChainsByKind = sync.OnceValue(func() map[uint16]questChainEntry {
	entries := make(map[uint16]questChainEntry)
	add := func(entry questChainEntry) {
		if _, exists := entries[entry.Step.RawKind]; exists {
			panic(fmt.Sprintf("duplicate quest chain kind %04x", entry.Step.RawKind))
		}
		entries[entry.Step.RawKind] = entry
	}
	for _, chain := range loadStoryRewardsCatalog().Chains {
		for _, step := range chain.Steps {
			add(questChainEntry{Step: QuestChainStep{PublicHash: step.Item.Hash, Name: step.Item.Name, RawKind: step.Item.RawKind, SuccessorHash: step.SuccessorHash}, Parent: chain.Item.Hash, Story: &step})
		}
	}
	for _, chain := range loadRewardPolicies().Chains {
		for _, step := range chain.Steps {
			add(questChainEntry{Step: step, Parent: chain.PublicHash})
		}
	}
	for _, chain := range loadQuestProgressionPolicies().Chains {
		for _, step := range chain.Steps {
			if previous, exists := entries[step.RawKind]; exists {
				if previous.Parent != chain.PublicHash || previous.Step.PublicHash != step.PublicHash || previous.Step.SuccessorHash != step.SuccessorHash {
					panic(fmt.Sprintf("conflicting quest chain kind %04x", step.RawKind))
				}
				continue
			}
			add(questChainEntry{Step: step, Parent: chain.PublicHash})
		}
	}
	return entries
})
