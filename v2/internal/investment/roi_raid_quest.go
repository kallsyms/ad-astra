package investment

import (
	_ "embed"
	"encoding/json"
	"sync"
)

const ROIRaidQuestHash uint32 = 2601139673

//go:embed roi_raid_quest.json
var roiRaidQuestJSON []byte

var loadROIRaidQuest = sync.OnceValue(func() roiCampaignQuestCatalog {
	var catalog roiCampaignQuestCatalog
	if err := json.Unmarshal(roiRaidQuestJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.Version != 1 || catalog.Parent.Hash != ROIRaidQuestHash || catalog.Parent.RawKind != 0xa300 ||
		catalog.ScalarRuntime != 1468 || catalog.ScalarSlot != 158 || len(catalog.Steps) != 2 ||
		len(catalog.Steps[0].Objectives) != 3 || len(catalog.Steps[1].Objectives) != 1 {
		panic("invalid installed Metal and Flesh chain")
	}
	for index, step := range catalog.Steps {
		if step.Item.RawKind != 0xa301+uint16(index) || step.Item.QuestlineHash != ROIRaidQuestHash {
			panic("invalid raid quest canonical identity")
		}
		for ordinal, objective := range step.Objectives {
			expected := int16(1469 + ordinal)
			if index == 1 {
				expected = 1472
			}
			if objective.Target != 1 || objective.Selector != expected || objective.Hash != step.Item.ObjectiveHashes[ordinal] {
				panic("invalid native raid objective join")
			}
		}
	}
	return catalog
})

func roiRaidTransitions() []QuestStepTransition {
	catalog := loadROIRaidQuest()
	first, final := catalog.Steps[0], catalog.Steps[1]
	return []QuestStepTransition{
		{RawKind: first.Item.RawKind, StepHash: first.Item.Hash, QuestHash: ROIRaidQuestHash,
			SuccessorHash: final.Item.Hash, Trigger: QuestTransitionAutomatic,
			DefinitionVersion: ROICampaignQuestVersion, Sources: []string{"roi_raid_quest.json"}},
		{RawKind: final.Item.RawKind, StepHash: final.Item.Hash, QuestHash: ROIRaidQuestHash,
			Trigger: QuestTransitionVendor, VendorBindings: []QuestVendorBinding{*final.Vendor},
			DefinitionVersion: ROICampaignQuestVersion, Sources: []string{"roi_raid_quest.json"},
			Reward: &QuestRewardPolicy{RawKind: final.Item.RawKind, StepHash: final.Item.Hash, QuestHash: ROIRaidQuestHash,
				Name: final.Item.Name, VendorTurnIn: true, Basis: "installed 80a65e61 child80801908 declares two actual Cache Keys",
				Items: []QuestRewardItem{{Hash: 3815757277, RawKind: 0xa10f, Quantity: 2}}}},
	}
}

// Each command credits exactly one earned encounter, never the raid's generic
// completion flag. The DB freezes even an empty owned-step decision in its
// existing participant/outbox receipt transaction. Acquisition remains absent.
func roiRaidQuestCredit(name string) (StrikeQuestCredit, bool) {
	var objective uint32
	switch name {
	case "roi-raid.vosik":
		objective = 158750103
	case "roi-raid.siege":
		objective = 2520300583
	case "roi-raid.aksis":
		objective = 3096025290
	default:
		return StrikeQuestCredit{}, false
	}
	return StrikeQuestCredit{Activity: "wrath-of-the-machine", ActivityHashes: []uint32{260765522},
		RawKind: 0xa301, Objectives: []uint32{objective}, RequiresCompletion: name == "roi-raid.aksis"}, true
}
