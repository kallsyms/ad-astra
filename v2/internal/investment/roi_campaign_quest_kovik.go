package investment

import (
	_ "embed"
	"encoding/json"
	"sync"
)

const ROIKovikQuestHash uint32 = 1977789875

//go:embed roi_campaign_quest_kovik.json
var roiKovikQuestJSON []byte

var loadROIKovikQuest = sync.OnceValue(func() roiCampaignQuestCatalog {
	var catalog roiCampaignQuestCatalog
	if err := json.Unmarshal(roiKovikQuestJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.Version != 1 || catalog.Parent.Hash != ROIKovikQuestHash || catalog.ScalarRuntime != 1448 || catalog.ScalarSlot != 156 || len(catalog.Steps) != 3 {
		panic("invalid installed Kovik's Sin quest contract")
	}
	for index, step := range catalog.Steps {
		if step.Item.RawKind != 0xa201+uint16(index) || step.Item.QuestlineHash != ROIKovikQuestHash || step.Objective.Selector != 1449+int16(index) || step.Objective.Target != 1 {
			panic("invalid Kovik's Sin step identity")
		}
	}
	return catalog
})

func orbisQuestCatalogs() []roiCampaignQuestCatalog {
	return []roiCampaignQuestCatalog{loadROICampaignQuest(), loadROIKovikQuest(), loadROIRaidQuest()}
}

func roiKovikTransitions() []QuestStepTransition {
	catalog := loadROIKovikQuest()
	var transitions []QuestStepTransition
	// Bad Blood's real activity producer is outside the requested strike. Keep
	// its source definition readable without inventing an acquisition or credit.
	for index := 1; index < len(catalog.Steps); index++ {
		step := catalog.Steps[index]
		policy := QuestStepTransition{RawKind: step.Item.RawKind, StepHash: step.Item.Hash, QuestHash: ROIKovikQuestHash,
			Trigger: QuestTransitionAutomatic, DefinitionVersion: ROICampaignQuestVersion, Sources: []string{"roi_campaign_quest_kovik.json"}}
		if index+1 < len(catalog.Steps) {
			policy.SuccessorHash = catalog.Steps[index+1].Item.Hash
		}
		if step.Vendor != nil {
			policy.Trigger = QuestTransitionVendor
			policy.VendorBindings = []QuestVendorBinding{*step.Vendor}
		}
		transitions = append(transitions, policy)
	}
	return transitions
}

func OrbisQuestScalarByParentHash(hash uint32) (int, bool) {
	for _, catalog := range orbisQuestCatalogs() {
		if catalog.Parent.Hash == hash {
			return catalog.ScalarSlot, true
		}
	}
	return 0, false
}

func OrbisQuestStageByPublicHash(hash uint32) (int, int32, bool) {
	for _, catalog := range orbisQuestCatalogs() {
		for _, step := range catalog.Steps {
			if step.Item.Hash == hash {
				return catalog.ScalarSlot, step.Stage, true
			}
		}
	}
	return 0, 0, false
}
