package investment

import (
	"encoding/json"
	"testing"
)

func TestStoryRewardsPreserveUnresolvedDeclarations(t *testing.T) {
	step, ok := StoryQuestStepByRawKind(0x98c1) // The Dark Beyond, active PS3 table.
	if !ok || step.SuccessorHash != 2905391641 || len(step.Declarations) != 2 {
		t.Fatalf("missing Moon quest definition: %+v", step)
	}
	for _, d := range step.Declarations {
		if d.DeclaredValue != 0 {
			t.Fatalf("unresolved value became a quantity: %+v", d)
		}
	}
	if step.Declarations[0].Item.Hash != 1233219281 {
		t.Fatal("missing Speaker's Writ")
	}
	step.Declarations[0].DeclaredValue = 99
	original, _ := StoryQuestStepByRawKind(0x98c1)
	if original.Declarations[0].DeclaredValue != 0 {
		t.Fatal("lookup aliases catalog")
	}
	activity, ok := StoryActivityRewardsByHash(3120351937) // Normal Warmind.
	if !ok || len(activity.Declarations) != 1 || activity.Declarations[0].DeclaredValue != 0 {
		t.Fatalf("normal Warmind declaration: %+v", activity)
	}
	activity.Declarations[0].DeclaredValue = 99
	activity, _ = StoryActivityRewardsByHash(3120351937)
	if activity.Declarations[0].DeclaredValue != 0 {
		t.Fatal("activity lookup aliases catalog")
	}
	if _, ok := StoryQuestStepByRawKind(0xffff); ok {
		t.Fatal("accepted unknown quest")
	}
}

func TestStoryVendorRewardsKeepChoicesAndClassScope(t *testing.T) {
	const gunsmith, writChoices = 570929315, 3414827906
	offers := StoryVendorOffers(gunsmith, writChoices, ClassTitan)
	if len(offers) != 3 {
		t.Fatalf("wanted three weapon choices, got %d", len(offers))
	}
	for _, o := range offers {
		if o.Quantity != 1 || len(o.Costs) != 1 || o.Costs[0].Item.Hash != 1233219281 || o.Costs[0].Quantity != 1 {
			t.Fatalf("incorrect Writ exchange: %+v", o)
		}
	}
	offers[0].Costs[0].Quantity = 99
	if StoryVendorOffers(gunsmith, writChoices, ClassTitan)[0].Costs[0].Quantity != 1 {
		t.Fatal("cost aliases catalog")
	}
	if len(StoryVendorOffers(1990950, writChoices, ClassTitan)) != 0 {
		t.Fatal("category crossed vendor scope")
	}
	if len(StoryVendorOffers(gunsmith, writChoices, ClassAny)) != 0 {
		t.Fatal("accepted nonplayable class")
	}
	for class := ClassTitan; class <= ClassWarlock; class++ {
		armor := StoryVendorOffers(1990950, 330922264, class)
		if len(armor) != 3 {
			t.Fatalf("class %d: got %d armor choices", class, len(armor))
		}
		for _, o := range armor {
			if o.Item.Class != class {
				t.Fatal("wrong class armor")
			}
		}
	}
}

func TestDocumentedCampaignRewardIsSeparateFromMissionDrops(t *testing.T) {
	rewards := DocumentedStoryRewardsByQuestHash(1072035740)
	if len(rewards) != 1 || rewards[0].Item.Hash != 261727865 || rewards[0].Quantity != 1 || rewards[0].Item.TierType != 5 {
		t.Fatalf("missing active Legendary Stranger's Rifle evidence: %+v", rewards)
	}
	rewards[0].Sources[0] = "changed"
	if DocumentedStoryRewardsByQuestHash(1072035740)[0].Sources[0] == "changed" {
		t.Fatal("source aliases catalog")
	}
	activity, _ := StoryActivityRewardsByHash(1403880578)
	for _, d := range activity.Declarations {
		if d.Item.Hash == 261727865 {
			t.Fatal("campaign evidence became a repeatable activity drop")
		}
	}
}

func TestMalformedStoryRewardCatalogRejected(t *testing.T) {
	for name, mutate := range map[string]func(*StoryRewardCatalog){
		"successor":                func(c *StoryRewardCatalog) { c.Chains[0].Steps[0].SuccessorHash = 0 },
		"duplicate step":           func(c *StoryRewardCatalog) { c.Chains[1].Steps[0].Item = c.Chains[0].Steps[0].Item },
		"negative declaration":     func(c *StoryRewardCatalog) { c.Chains[0].Steps[0].Declarations[0].DeclaredValue = -1 },
		"inactive item":            func(c *StoryRewardCatalog) { c.VendorGroups[0].Offers[0].Item.RawKind = 0 },
		"zero offer":               func(c *StoryRewardCatalog) { c.VendorGroups[0].Offers[0].Quantity = 0 },
		"negative cost":            func(c *StoryRewardCatalog) { c.VendorGroups[0].Offers[0].Costs[0].Quantity = -1 },
		"duplicate group":          func(c *StoryRewardCatalog) { c.VendorGroups = append(c.VendorGroups, c.VendorGroups[0]) },
		"unknown documented quest": func(c *StoryRewardCatalog) { c.DocumentedChainRewards[0].QuestHash = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			c, err := loadStoryRewards(mustGunzipBytes(storyRewardsGzip))
			if err != nil {
				t.Fatal(err)
			}
			mutate(&c)
			data, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := loadStoryRewards(data); err == nil {
				t.Fatal("accepted malformed catalog")
			}
		})
	}
}
