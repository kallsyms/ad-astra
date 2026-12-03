package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
)

const ROICampaignQuestHash uint32 = 408185636
const ROICampaignScalarSlot = 159
const ROICampaignQuestVersion = "orbis-56578-roi-quest-v1"
const roiCampaignAcquisitionID = "orbis-56578-rise-of-iron-admission"

// These are stable server identities for definitions absent from the PS3
// catalog. They are never compact wire indices. Orbis projection resolves the
// persisted public hash against its own installed item order.
const roiCampaignCanonicalBase uint16 = 0xa100

//go:embed roi_campaign_quest.json
var roiCampaignQuestJSON []byte

type ROICampaignQuestStep struct {
	Item         APIItemDefinition   `json:"item"`
	NativeIndex  int16               `json:"nativeIndex"`
	Stage        int32               `json:"stage"`
	Tag          uint32              `json:"tag"`
	Objective    QuestObjective      `json:"objective"`
	Objectives   []QuestObjective    `json:"objectives,omitempty"`
	Vendor       *QuestVendorBinding `json:"vendor,omitempty"`
	ActivityKind string              `json:"activityKind,omitempty"`
	ActivityHash uint32              `json:"activityHash,omitempty"`
}

type roiCampaignQuestCatalog struct {
	Version       int                    `json:"version"`
	Parent        APIItemDefinition      `json:"parent"`
	ScalarRuntime uint16                 `json:"scalarRuntime"`
	ScalarSlot    int                    `json:"scalarSlot"`
	Steps         []ROICampaignQuestStep `json:"steps"`
	CacheKey      APIItemDefinition      `json:"cacheKey"`
	Sword         APIItemDefinition      `json:"sword"`
	Sources       map[string]string      `json:"sources"`
}

var loadROICampaignQuest = sync.OnceValue(func() roiCampaignQuestCatalog {
	var catalog roiCampaignQuestCatalog
	if err := json.Unmarshal(roiCampaignQuestJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.Version != 1 || catalog.Parent.Hash != ROICampaignQuestHash || catalog.Parent.RawKind != roiCampaignCanonicalBase || catalog.ScalarSlot != ROICampaignScalarSlot || catalog.ScalarRuntime != 1473 || len(catalog.Steps) != 13 {
		panic("invalid installed Rise of Iron quest contract")
	}
	for index, step := range catalog.Steps {
		if step.Item.RawKind != roiCampaignCanonicalBase+uint16(index)+1 || step.Item.QuestlineHash != ROICampaignQuestHash || step.Objective.Selector != int16(1474+index) || step.Objective.Target <= 0 || len(step.Item.ObjectiveHashes) != 1 || step.Item.ObjectiveHashes[0] != step.Objective.Hash {
			panic("invalid Rise of Iron step identity")
		}
		if step.Vendor != nil {
			binding := step.Vendor
			if binding.VendorIndex < 120 || binding.VendorIndex > 122 || binding.EventIndex < 0 || binding.ActionIndex != 0 || binding.SaleIndex != -1 || binding.PackageTag == 0 || len(binding.PackageSHA256) != 64 {
				panic("invalid Rise of Iron native dialog binding")
			}
		}
		if step.ActivityHash != 0 && step.Vendor != nil {
			panic("Rise of Iron step has conflicting producers")
		}
	}
	return catalog
})

func roiCampaignItemByHash(hash uint32) (APIItemDefinition, bool) {
	for _, catalog := range orbisQuestCatalogs() {
		for _, item := range []APIItemDefinition{catalog.Parent, catalog.Sword, catalog.CacheKey} {
			if hash != 0 && item.Hash == hash {
				return item, true
			}
		}
		for _, step := range catalog.Steps {
			if step.Item.Hash == hash {
				return step.Item, true
			}
		}
	}
	return APIItemDefinition{}, false
}

func roiCampaignItemByKind(kind uint16) (APIItemDefinition, bool) {
	if (kind < roiCampaignCanonicalBase || kind > roiCampaignCanonicalBase+15) && (kind < 0xa200 || kind > 0xa203) && (kind < 0xa300 || kind > 0xa302) {
		return APIItemDefinition{}, false
	}
	for _, catalog := range orbisQuestCatalogs() {
		for _, item := range []APIItemDefinition{catalog.Parent, catalog.Sword, catalog.CacheKey} {
			if item.RawKind == kind {
				return item, true
			}
		}
		for _, step := range catalog.Steps {
			if step.Item.RawKind == kind {
				return step.Item, true
			}
		}
	}
	return APIItemDefinition{}, false
}

func ROICampaignQuestSteps() []ROICampaignQuestStep {
	steps := slices.Clone(loadROICampaignQuest().Steps)
	for index := range steps {
		if steps[index].Vendor != nil {
			binding := *steps[index].Vendor
			steps[index].Vendor = &binding
		}
		steps[index].Item.ObjectiveHashes = slices.Clone(steps[index].Item.ObjectiveHashes)
		steps[index].Objectives = slices.Clone(steps[index].Objectives)
	}
	return steps
}

// OrbisQuestByPublicHash retains installed selectors independently of the
// server's canonical item kind. An unknown native definition stays absent.
func OrbisQuestByPublicHash(hash uint32) (QuestDefinition, bool) {
	for _, catalog := range orbisQuestCatalogs() {
		for _, step := range catalog.Steps {
			if step.Item.Hash == hash {
				objectives := slices.Clone(step.Objectives)
				if len(objectives) == 0 {
					objectives = []QuestObjective{step.Objective}
				}
				return QuestDefinition{RawKind: step.Item.RawKind, PublicHash: hash, Name: step.Item.Name, Objectives: objectives}, true
			}
		}
	}
	return QuestDefinition{}, false
}

func ROICampaignQuestStage(hash uint32) (int32, bool) {
	for _, step := range loadROICampaignQuest().Steps {
		if step.Item.Hash == hash {
			return step.Stage, true
		}
	}
	return 0, false
}

func QuestStepRequiresNativeInteraction(kind uint16) bool {
	definition, known := OrbisQuestByPublicHash(1484598280)
	return known && definition.RawKind == kind
}

func ROICampaignActivityObjective(kind uint16) (QuestObjectiveEventBinding, bool) {
	for _, binding := range roiCampaignEventBindings() {
		if binding.RawKind == kind {
			return binding, true
		}
	}
	return QuestObjectiveEventBinding{}, false
}

func ROICampaignActivity(kind string, hash uint32) bool {
	for _, catalog := range orbisQuestCatalogs() {
		for _, step := range catalog.Steps {
			if step.ActivityKind == kind && step.ActivityHash == hash && hash != 0 {
				return true
			}
		}
	}
	return false
}

func roiCampaignChainStep(kind uint16) (QuestChainStep, uint32, bool) {
	for _, catalog := range orbisQuestCatalogs() {
		steps := catalog.Steps
		for index, step := range steps {
			if step.Item.RawKind != kind {
				continue
			}
			var successor uint32
			if index+1 < len(steps) {
				successor = steps[index+1].Item.Hash
			}
			return QuestChainStep{PublicHash: step.Item.Hash, Name: step.Item.Name, RawKind: kind, SuccessorHash: successor}, catalog.Parent.Hash, true
		}
	}
	return QuestChainStep{}, 0, false
}

func roiCampaignTransitions() []QuestStepTransition {
	catalog := loadROICampaignQuest()
	policies := make([]QuestStepTransition, len(catalog.Steps))
	for index, step := range catalog.Steps {
		chain, _, _ := roiCampaignChainStep(step.Item.RawKind)
		policy := QuestStepTransition{RawKind: step.Item.RawKind, StepHash: step.Item.Hash, QuestHash: ROICampaignQuestHash,
			SuccessorHash: chain.SuccessorHash, Trigger: QuestTransitionAutomatic, DefinitionVersion: ROICampaignQuestVersion,
			Eligibility: QuestEligibility{Progressions: []QuestProgressionRequirement{{Hash: ProgressionCharacterLevel, MinRank: 40}}}, Sources: []string{"roi_campaign_quest.json"}}
		if index > 0 {
			policy.Eligibility.CompletedSteps = []uint32{catalog.Steps[index-1].Item.Hash}
		}
		if step.Vendor != nil {
			policy.Trigger = QuestTransitionVendor
			policy.VendorBindings = []QuestVendorBinding{*step.Vendor}
		}
		if step.ActivityKind == "the-iron-tomb" {
			// The mission terminal establishes eligibility. The separate peace
			// film delivers the sword after its own native retirement, before
			// Shiro's next conversation and Tyra's separate Cache Key.
			// Level52/required40 is the installed public source's 320 variant;
			// selecting its lower declared variant is preservation policy.
			required := 40
			policy.Reward = &QuestRewardPolicy{RawKind: step.Item.RawKind, StepHash: step.Item.Hash, QuestHash: ROICampaignQuestHash,
				Name: step.Item.Name, Basis: "ending-cinematic reward; installed public source level52 variant",
				Cinematic: &QuestActivityBinding{Kind: "orbis56578_roi_cinematic_peace", ActivityHash: 2839046506},
				Items:     []QuestRewardItem{{Hash: catalog.Sword.Hash, RawKind: catalog.Sword.RawKind, Quantity: 1, ItemLevel: 52, RequiredLevel: &required, PostmasterOverflow: true}},
				Sources:   []string{"https://www.psu.com/news/destiny-rise-of-iron-guide-how-to-get-young-wolfs-howl-exotic-sword/", "https://www.destinypedia.com/Rise_of_Iron_(Quest)"}}
		}
		if index == len(catalog.Steps)-1 {
			// Original child80801908 declares one Cache Key. The cinematic
			// sword is delivered by the separate peace ceremony.
			policy.Reward = &QuestRewardPolicy{RawKind: step.Item.RawKind, StepHash: step.Item.Hash, QuestHash: ROICampaignQuestHash,
				Name: step.Item.Name, VendorTurnIn: true, Basis: "installed final step 80801908",
				Items: []QuestRewardItem{{Hash: catalog.CacheKey.Hash, RawKind: catalog.CacheKey.RawKind, Quantity: 1}}}
		}
		policies[index] = policy
	}
	policies = append(policies, roiKovikTransitions()...)
	return append(policies, roiRaidTransitions()...)
}

func roiCampaignAcquisition() QuestAcquisitionPolicy {
	first := loadROICampaignQuest().Steps[0]
	return QuestAcquisitionPolicy{ID: roiCampaignAcquisitionID, QuestHash: ROICampaignQuestHash, StartKind: first.Item.RawKind,
		DefinitionVersion: ROICampaignQuestVersion, Reacquire: QuestReacquireNever,
		Eligibility: QuestEligibility{Progressions: []QuestProgressionRequirement{{Hash: ProgressionCharacterLevel, MinRank: 40}}}, ActivityBindings: []QuestActivityBinding{{Kind: first.ActivityKind, ActivityHash: first.ActivityHash}},
		Basis: "owned normal King of the Mountain admission; does not grant platform ownership", Sources: []string{"roi_campaign_quest.json"}}
}

func roiCampaignEventBindings() []QuestObjectiveEventBinding {
	var bindings []QuestObjectiveEventBinding
	for _, catalog := range orbisQuestCatalogs() {
		for _, step := range catalog.Steps {
			if step.ActivityHash != 0 {
				bindings = append(bindings, QuestObjectiveEventBinding{RawKind: step.Item.RawKind, ObjectiveHash: step.Objective.Hash,
					EventKind: "activity-completed", ActivityKind: step.ActivityKind, ActivityHash: step.ActivityHash, Sources: []string{"roi_campaign_quest.json", "roi_campaign_quest_kovik.json"}})
			}
		}
	}
	return bindings
}

// OrbisCharacterNativeValues accepts a separately qualified native vector.
// A legacy PS3 vector and an absent imported baseline do not establish all
// 1,024 Orbis values. Fresh native creation uses its qualified zero constructor;
// existing unknown profiles are never implicitly backfilled by this reader.
func OrbisCharacterNativeValues(profile string) ([]int32, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(profile), &fields); err != nil {
		return nil, err
	}
	raw, present := fields["orbis_native_values"]
	if !present {
		return nil, nil
	}
	var values []int32
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	if len(values) != NativeValueEntryCount {
		return nil, fmt.Errorf("invalid Orbis native scalar baseline")
	}
	return values, nil
}
