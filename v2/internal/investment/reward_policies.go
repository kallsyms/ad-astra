package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// MissionRewardPolicy is a completion bonus, separate from progressive combat
// XP. Guide-derived amounts are preservation defaults, not claims of retail RNG.
type MissionRewardPolicy struct {
	QuestObjective *MissionQuestObjective `json:"questObjective,omitempty"`
	Kind           string                 `json:"kind"`
	ActivityHash   uint32                 `json:"activityHash"`
	Name           string                 `json:"name"`
	XP             int32                  `json:"xp"`
	Basis          string                 `json:"basis"`
	Sources        []string               `json:"sources"`
}
type QuestRewardItem struct {
	RequiredLevel *int              `json:"requiredLevel,omitempty"`
	QualityLevel  *int              `json:"qualityLevel,omitempty"`
	ItemLevel     int               `json:"itemLevel,omitempty"`
	Hash          uint32            `json:"hash"`
	RawKind       uint16            `json:"rawKind"`
	Quantity      int               `json:"quantity"`
	Costs         []QuestRewardItem `json:"costs,omitempty"`
}
type QuestRewardPolicy struct {
	Basis          string               `json:"basis,omitempty"`
	SaleItemHash   uint32               `json:"saleItemHash,omitempty"`
	SaleRawKind    uint16               `json:"saleRawKind,omitempty"`
	VendorBindings []QuestVendorBinding `json:"vendorBindings"`
	StepHash       uint32               `json:"stepHash"`
	RawKind        uint16               `json:"rawKind"`
	QuestHash      uint32               `json:"questHash"`
	Name           string               `json:"name"`
	VendorTurnIn   bool                 `json:"vendorTurnIn"`
	VendorHash     uint32               `json:"vendorHash"`
	Glimmer        int                  `json:"glimmer,omitempty"`
	Marks          int                  `json:"marks"`
	Items          []QuestRewardItem    `json:"items"`
	Choices        []QuestRewardItem    `json:"choices"`
	Sources        []string             `json:"sources"`
}
type QuestChainStep struct {
	PublicHash    uint32 `json:"public_hash"`
	Name          string `json:"name"`
	RawKind       uint16 `json:"raw_kind"`
	SuccessorHash uint32 `json:"successor_hash"`
}
type QuestChain struct {
	PublicHash uint32           `json:"public_hash"`
	Steps      []QuestChainStep `json:"steps"`
}

//go:embed reward_policies.json
var rewardPoliciesJSON []byte
var rewardPolicies = func() struct {
	Activities []MissionRewardPolicy `json:"activities"`
	Steps      []QuestRewardPolicy   `json:"steps"`
	Chains     []QuestChain          `json:"chains"`
} {
	var c struct {
		Activities []MissionRewardPolicy `json:"activities"`
		Steps      []QuestRewardPolicy   `json:"steps"`
		Chains     []QuestChain          `json:"chains"`
	}
	if err := json.Unmarshal(rewardPoliciesJSON, &c); err != nil {
		panic(err)
	}
	for _, p := range c.Steps {
		d, ok := APIItemByHash(p.StepHash)
		if !ok || d.RawKind != p.RawKind || d.QuestlineHash != p.QuestHash {
			panic(fmt.Sprintf("invalid quest reward identity %d", p.StepHash))
		}
		for _, r := range append(append([]QuestRewardItem{}, p.Items...), p.Choices...) {
			d, ok := APIItemByHash(r.Hash)
			if !ok || d.RawKind != r.RawKind || r.Quantity <= 0 {
				panic("invalid quest reward item")
			}
		}
	}
	return c
}()

func MissionRewardByActivity(hash uint32) (MissionRewardPolicy, bool) {
	for _, p := range rewardPolicies.Activities {
		if p.ActivityHash == hash {
			p.Sources = append([]string(nil), p.Sources...)
			if p.QuestObjective != nil {
				objective := *p.QuestObjective
				p.QuestObjective = &objective
			}
			return p, true
		}
	}
	return MissionRewardPolicy{}, false
}
func QuestRewardByKind(kind uint16) (QuestRewardPolicy, bool) {
	for _, p := range rewardPolicies.Steps {
		if p.RawKind == kind {
			return cloneQuestRewardPolicy(p), true
		}
	}
	return QuestRewardPolicy{}, false
}
func QuestChainStepByKind(kind uint16) (QuestChainStep, uint32, bool) {
	entry, ok := questChainsByKind[kind]
	return entry.Step, entry.Parent, ok
}

// Native vendor events use indices from the PS3 vendor table and event/action
// arrays. SaleIndex is the native sale row, not the public API sales position.
type QuestVendorBinding struct {
	Eligibility    *QuestEligibility `json:"eligibility,omitempty"`
	VendorIndex    int               `json:"vendorIndex"`
	EventIndex     int               `json:"eventIndex"`
	ActionIndex    int               `json:"actionIndex"`
	SaleIndex      int               `json:"saleIndex"`
	ChoiceHash     uint32            `json:"choiceHash"`
	CompletionFlag uint16            `json:"completionFlag"`
	PackageTag     uint32            `json:"packageTag"`
	PackageSHA256  string            `json:"packageSHA256"`
}

func QuestRewardByVendorEvent(vendor, event, action, sale int) (QuestRewardPolicy, QuestVendorBinding, bool) {
	for _, p := range rewardPolicies.Steps {
		for _, b := range p.VendorBindings {
			if b.VendorIndex == vendor && b.EventIndex == event && b.ActionIndex == action && b.SaleIndex == sale {
				return cloneQuestRewardPolicy(p), cloneQuestVendorBindings([]QuestVendorBinding{b})[0], true
			}
		}
	}
	return QuestRewardPolicy{}, QuestVendorBinding{}, false
}

func MissionRewardByKind(kind string) (MissionRewardPolicy, bool) {
	for _, p := range rewardPolicies.Activities {
		if p.Kind == kind {
			p.Sources = append([]string(nil), p.Sources...)
			if p.QuestObjective != nil {
				objective := *p.QuestObjective
				p.QuestObjective = &objective
			}
			return p, true
		}
	}
	return MissionRewardPolicy{}, false
}

func cloneQuestRewardPolicy(p QuestRewardPolicy) QuestRewardPolicy {
	p.Sources = append([]string(nil), p.Sources...)
	p.VendorBindings = cloneQuestVendorBindings(p.VendorBindings)
	p.Items = append([]QuestRewardItem(nil), p.Items...)
	p.Choices = append([]QuestRewardItem(nil), p.Choices...)
	for i := range p.Items {
		p.Items[i] = cloneQuestRewardItem(p.Items[i])
	}
	for i := range p.Choices {
		p.Choices[i] = cloneQuestRewardItem(p.Choices[i])
	}
	return p
}

func cloneQuestVendorBindings(bindings []QuestVendorBinding) []QuestVendorBinding {
	out := append([]QuestVendorBinding(nil), bindings...)
	for i := range out {
		if out[i].Eligibility != nil {
			requirement := cloneQuestEligibility(*out[i].Eligibility)
			out[i].Eligibility = &requirement
		}
	}
	return out
}

func cloneQuestRewardItem(item QuestRewardItem) QuestRewardItem {
	if item.RequiredLevel != nil {
		value := *item.RequiredLevel
		item.RequiredLevel = &value
	}
	if item.QualityLevel != nil {
		value := *item.QualityLevel
		item.QualityLevel = &value
	}
	item.Costs = append([]QuestRewardItem(nil), item.Costs...)
	for i := range item.Costs {
		item.Costs[i] = cloneQuestRewardItem(item.Costs[i])
	}
	return item
}
