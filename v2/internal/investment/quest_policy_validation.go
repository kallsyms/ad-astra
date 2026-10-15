package investment

import "fmt"

func validateQuestProgressionChains(catalog questProgressionCatalog) {
	steps := make(map[uint16]QuestChainStep)
	parents := make(map[uint16]uint32)
	starts := make(map[uint32]uint16)
	for _, chain := range catalog.Chains {
		if _, exists := APIItemByHash(chain.PublicHash); !exists || len(chain.Steps) == 0 {
			panic("quest progression chain has no active parent or steps")
		}
		if _, exists := starts[chain.PublicHash]; exists {
			panic("duplicate quest progression parent")
		}
		starts[chain.PublicHash] = chain.Steps[0].RawKind
		for index, step := range chain.Steps {
			definition, exists := APIItemByHash(step.PublicHash)
			if !exists || definition.RawKind != step.RawKind || definition.QuestlineHash != chain.PublicHash {
				panic("quest progression chain step identity mismatch")
			}
			if _, exists := steps[step.RawKind]; exists {
				panic("duplicate quest progression chain step")
			}
			expected := uint32(0)
			if index+1 < len(chain.Steps) {
				expected = chain.Steps[index+1].PublicHash
			}
			if step.SuccessorHash != expected {
				panic("quest successor does not match the declared ordered chain")
			}
			steps[step.RawKind], parents[step.RawKind] = step, chain.PublicHash
		}
	}
	stages := make(map[uint16]bool)
	for _, stage := range catalog.Stages {
		definition, exists := QuestNativeScalarDefinitionByRuntimeID(stage.NativeValue.RuntimeID)
		if !exists || parents[stage.RawKind] != definition.PublicHash || stages[stage.RawKind] || stage.NativeValue.Comparison != "" {
			panic("quest stage does not belong to its declared parent")
		}
		stages[stage.RawKind] = true
	}
	for _, transition := range catalog.Transitions {
		step, exists := steps[transition.RawKind]
		if !exists || step.PublicHash != transition.StepHash || parents[transition.RawKind] != transition.QuestHash || step.SuccessorHash != transition.SuccessorHash {
			panic("quest transition differs from its declared chain")
		}
		for _, value := range transition.NativeValues {
			if value.Comparison != "" {
				panic("quest transition scalar effect is not an assignment")
			}
		}
		if transition.Reward != nil {
			for _, reward := range append(append([]QuestRewardItem(nil), transition.Reward.Items...), transition.Reward.Choices...) {
				validateQuestPolicyRewardItem(reward, false)
			}
		}
	}
	for _, acquisition := range catalog.Acquisitions {
		if starts[acquisition.QuestHash] != acquisition.StartKind {
			panic("quest acquisition does not start its declared chain")
		}
		for _, value := range acquisition.NativeValues {
			if value.Comparison != "" {
				panic("quest acquisition scalar effect is not an assignment")
			}
		}
	}
}

func validateQuestPolicyRewardItem(reward QuestRewardItem, cost bool) {
	definition, exists := APIItemByHash(reward.Hash)
	if !exists || definition.RawKind != reward.RawKind || reward.Quantity <= 0 || reward.ItemLevel < 0 {
		panic(fmt.Sprintf("invalid quest policy reward item %08x", reward.Hash))
	}
	if reward.RequiredLevel != nil && (*reward.RequiredLevel < 0 || *reward.RequiredLevel > 40) {
		panic("invalid quest reward required level")
	}
	if reward.QualityLevel != nil && (*reward.QualityLevel < 0 || *reward.QualityLevel > 32767) {
		panic("invalid quest reward quality level")
	}
	if cost && len(reward.Costs) != 0 {
		panic("quest costs cannot contain nested exchange costs")
	}
	for _, requirement := range reward.Costs {
		validateQuestPolicyRewardItem(requirement, true)
	}
}
