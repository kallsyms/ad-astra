package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// Story reward declarations describe content, not permission to award it.
// In particular, a zero DeclaredValue is unresolved display metadata, never an
// implicit quantity of one. Mission loot rolls and vendor eligibility require
// separate, evidence-backed policies and durable claim receipts.
type StoryRewardItem struct {
	Hash       uint32 `json:"hash"`
	RawKind    uint16 `json:"rawKind"`
	Name       string `json:"name"`
	Class      Class  `json:"classType"`
	ItemType   int    `json:"itemType"`
	BucketHash uint32 `json:"bucketHash"`
	TierType   int    `json:"tierType"`
}

type StoryRewardDeclaration struct {
	Item          StoryRewardItem `json:"item"`
	DeclaredValue int32           `json:"declaredValue"`
}

type StoryPackageSource struct {
	DefinitionTag uint32 `json:"definitionTag"`
	SHA256        string `json:"sha256"`
}

type StoryQuestStep struct {
	Item          StoryRewardItem          `json:"item"`
	SuccessorHash uint32                   `json:"successorHash"`
	Declarations  []StoryRewardDeclaration `json:"declarations"`
	Package       StoryPackageSource       `json:"package"`
}

type StoryQuestChain struct {
	Item    StoryRewardItem    `json:"item"`
	Package StoryPackageSource `json:"package"`
	Steps   []StoryQuestStep   `json:"steps"`
}

type StoryActivityRewards struct {
	Hash               uint32                   `json:"hash"`
	Name               string                   `json:"name"`
	Level              int                      `json:"level"`
	CompletionFlagHash uint32                   `json:"completionFlagHash"`
	Declarations       []StoryRewardDeclaration `json:"declarations"`
}

type StoryRewardCost struct {
	Item     StoryRewardItem `json:"item"`
	Quantity int32           `json:"quantity"`
}

// SourceSaleIndex is the position in the public manifest's sales array, NOT a
// native vendor operation selector. CreationLevel/SeedOverride zeroes are kept
// as declared; they do not specify how to roll a level-scaled item.
type StoryVendorOffer struct {
	SourceSaleIndex int               `json:"sourceSaleIndex"`
	Item            StoryRewardItem   `json:"item"`
	Quantity        int32             `json:"quantity"`
	RequiredLevel   int               `json:"requiredLevel"`
	CreationLevel   int               `json:"creationLevel"`
	SeedOverride    uint32            `json:"seedOverride"`
	Costs           []StoryRewardCost `json:"costs"`
}

type StoryVendorRewardGroup struct {
	VendorHash          uint32             `json:"vendorHash"`
	VendorName          string             `json:"vendorName"`
	CategoryHash        uint32             `json:"categoryHash"`
	SourceCategoryIndex int                `json:"sourceCategoryIndex"`
	TokenHash           uint32             `json:"tokenHash"`
	Hidden              bool               `json:"hidden"`
	Offers              []StoryVendorOffer `json:"offers"`
}

// DocumentedStoryReward is a web-corroborated campaign reward whose exact
// claim event is unresolved. This evidence must not be executed as an activity
// completion grant (in particular, not on every replay of The Black Garden).
type DocumentedStoryReward struct {
	QuestHash uint32          `json:"questHash"`
	Item      StoryRewardItem `json:"item"`
	Quantity  int32           `json:"quantity"`
	Status    string          `json:"status"`
	Sources   []string        `json:"sources"`
	Note      string          `json:"note"`
}

type StoryRewardCatalog struct {
	ReferenceSHA256        string                   `json:"referenceSHA256"`
	DocumentedChainRewards []DocumentedStoryReward  `json:"documentedChainRewards"`
	Version                int                      `json:"version"`
	ManifestSHA256         string                   `json:"manifestSHA256"`
	KindTableSHA256        string                   `json:"kindTableSHA256"`
	Scope                  string                   `json:"scope"`
	Chains                 []StoryQuestChain        `json:"chains"`
	Activities             []StoryActivityRewards   `json:"activities"`
	VendorGroups           []StoryVendorRewardGroup `json:"vendorGroups"`
}

//go:embed story_rewards.json.gz
var storyRewardsGzip []byte

var loadStoryRewardsCatalog = sync.OnceValue(func() StoryRewardCatalog {
	c, err := loadStoryRewards(mustGunzipBytes(storyRewardsGzip))
	if err != nil {
		panic(err)
	}
	return c
})

func loadStoryRewards(data []byte) (StoryRewardCatalog, error) {
	var c StoryRewardCatalog
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	if c.Version != 1 || len(c.Chains) == 0 || len(c.Activities) == 0 || len(c.VendorGroups) == 0 {
		return c, fmt.Errorf("invalid story reward catalog")
	}
	validItem := func(i StoryRewardItem) bool {
		return i.Hash != 0 && i.RawKind >= 0x8000 && i.RawKind < 0xffff && i.Class <= ClassAny
	}
	validDeclarations := func(ds []StoryRewardDeclaration) bool {
		seen := map[uint32]bool{}
		for _, d := range ds {
			if !validItem(d.Item) || d.DeclaredValue < 0 || seen[d.Item.Hash] {
				return false
			}
			seen[d.Item.Hash] = true
		}
		return true
	}
	seenSteps, seenChains := map[uint16]bool{}, map[uint16]bool{}
	for _, chain := range c.Chains {
		if !validItem(chain.Item) || seenChains[chain.Item.RawKind] || len(chain.Steps) == 0 || len(chain.Package.SHA256) != 64 {
			return c, fmt.Errorf("invalid story quest chain")
		}
		seenChains[chain.Item.RawKind] = true
		for n, step := range chain.Steps {
			next := uint32(0)
			if n+1 < len(chain.Steps) {
				next = chain.Steps[n+1].Item.Hash
			}
			if !validItem(step.Item) || seenSteps[step.Item.RawKind] || step.SuccessorHash != next || len(step.Package.SHA256) != 64 || !validDeclarations(step.Declarations) {
				return c, fmt.Errorf("invalid story quest step")
			}
			seenSteps[step.Item.RawKind] = true
		}
	}
	seenActivities := map[uint32]bool{}
	for _, a := range c.Activities {
		if a.Hash == 0 || seenActivities[a.Hash] || !validDeclarations(a.Declarations) {
			return c, fmt.Errorf("invalid story activity")
		}
		seenActivities[a.Hash] = true
	}
	seenGroups := map[[2]uint32]bool{}
	for _, g := range c.VendorGroups {
		key := [2]uint32{g.VendorHash, g.CategoryHash}
		if g.VendorHash == 0 || g.CategoryHash == 0 || seenGroups[key] || len(g.Offers) == 0 {
			return c, fmt.Errorf("invalid story vendor group")
		}
		seenGroups[key] = true
		seenOffers := map[int]bool{}
		for _, o := range g.Offers {
			if !validItem(o.Item) || o.Quantity <= 0 || o.SourceSaleIndex < 0 || seenOffers[o.SourceSaleIndex] {
				return c, fmt.Errorf("invalid story vendor offer")
			}
			seenOffers[o.SourceSaleIndex] = true
			for _, cost := range o.Costs {
				if !validItem(cost.Item) || cost.Quantity < 0 {
					return c, fmt.Errorf("invalid story vendor cost")
				}
			}
		}
	}
	for _, r := range c.DocumentedChainRewards {
		found := false
		for _, chain := range c.Chains {
			found = found || chain.Item.Hash == r.QuestHash
		}
		if !found || !validItem(r.Item) || r.Quantity <= 0 || r.Status != "documented-reward; claim-event-unresolved" || len(r.Sources) == 0 {
			return c, fmt.Errorf("invalid documented story reward")
		}
	}
	return c, nil
}

func StoryQuestStepByRawKind(kind uint16) (StoryQuestStep, bool) {
	entry, ok := loadQuestChainsByKind()[kind]
	if !ok || entry.Story == nil {
		return StoryQuestStep{}, false
	}
	step := *entry.Story
	step.Declarations = append([]StoryRewardDeclaration(nil), step.Declarations...)
	return step, true
}

func StoryActivityRewardsByHash(hash uint32) (StoryActivityRewards, bool) {
	for _, a := range loadStoryRewardsCatalog().Activities {
		if a.Hash == hash {
			a.Declarations = append([]StoryRewardDeclaration(nil), a.Declarations...)
			return a, true
		}
	}
	return StoryActivityRewards{}, false
}

// StoryVendorOffers returns class-compatible definitions only. It does not
// authorize a purchase, pick a random item, or equate a hidden category with a
// particular quest. Category hashes are scoped to their vendor.
func StoryVendorOffers(vendorHash, categoryHash uint32, class Class) []StoryVendorOffer {
	if class > ClassWarlock {
		return nil
	}
	var out []StoryVendorOffer
	for _, g := range loadStoryRewardsCatalog().VendorGroups {
		if g.VendorHash != vendorHash || g.CategoryHash != categoryHash {
			continue
		}
		for _, offer := range g.Offers {
			if offer.Item.Class != ClassAny && offer.Item.Class != class {
				continue
			}
			offer.Costs = append([]StoryRewardCost(nil), offer.Costs...)
			out = append(out, offer)
		}
	}
	return out
}

// DocumentedStoryRewardsByQuestHash returns evidence, not an authorized award.
func DocumentedStoryRewardsByQuestHash(hash uint32) []DocumentedStoryReward {
	var out []DocumentedStoryReward
	for _, r := range loadStoryRewardsCatalog().DocumentedChainRewards {
		if r.QuestHash == hash {
			r.Sources = append([]string(nil), r.Sources...)
			out = append(out, r)
		}
	}
	return out
}
