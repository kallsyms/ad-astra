package investment

// A purchase is the native 0x0385 sale operation. Its item, costs and factual
// objective credit commit together; it is distinct from a 0x0388 NPC turn-in.
type QuestPurchaseObjective struct {
	RawKind       uint16 `json:"rawKind"`
	ObjectiveHash uint32 `json:"objectiveHash"`
}

type QuestVendorPurchasePolicy struct {
	ID                string                   `json:"id"`
	VendorIndex       int                      `json:"vendorIndex"`
	SaleIndex         int                      `json:"saleIndex"`
	DefinitionVersion string                   `json:"definitionVersion"`
	Eligibility       QuestEligibility         `json:"eligibility"`
	Item              QuestRewardItem          `json:"item"`
	Objectives        []QuestPurchaseObjective `json:"objectives"`
	Sources           []string                 `json:"sources"`
}

func validateQuestVendorPurchasePolicies(policies []QuestVendorPurchasePolicy) {
	seen := make(map[[2]int]bool)
	for _, policy := range policies {
		key := [2]int{policy.VendorIndex, policy.SaleIndex}
		if policy.ID == "" || policy.DefinitionVersion == "" || policy.VendorIndex < 0 || policy.SaleIndex < 0 || seen[key] || len(policy.Sources) == 0 {
			panic("invalid quest vendor purchase identity")
		}
		seen[key] = true
		validateQuestEligibility(policy.Eligibility, 0)
		validateQuestPolicyRewardItem(policy.Item, false)
		objectives := make(map[QuestPurchaseObjective]bool)
		for _, binding := range policy.Objectives {
			definition, exists := QuestByRawKind(binding.RawKind)
			found := false
			for _, objective := range definition.Objectives {
				found = found || objective.Hash == binding.ObjectiveHash
			}
			if !exists || !found || objectives[binding] {
				panic("quest purchase has no unique source objective")
			}
			objectives[binding] = true
		}
	}
}

func QuestVendorPurchasePolicyBySale(vendor, sale int) (QuestVendorPurchasePolicy, bool) {
	for _, policy := range loadQuestProgressionPolicies().Purchases {
		if policy.VendorIndex == vendor && policy.SaleIndex == sale {
			return cloneQuestVendorPurchasePolicy(policy), true
		}
	}
	return QuestVendorPurchasePolicy{}, false
}

func QuestVendorPurchasePolicies() []QuestVendorPurchasePolicy {
	purchases := loadQuestProgressionPolicies().Purchases
	out := make([]QuestVendorPurchasePolicy, len(purchases))
	for index, policy := range purchases {
		out[index] = cloneQuestVendorPurchasePolicy(policy)
	}
	return out
}

func cloneQuestVendorPurchasePolicy(policy QuestVendorPurchasePolicy) QuestVendorPurchasePolicy {
	policy.Eligibility = cloneQuestEligibility(policy.Eligibility)
	policy.Item = cloneQuestRewardItem(policy.Item)
	policy.Objectives = append([]QuestPurchaseObjective(nil), policy.Objectives...)
	policy.Sources = append([]string(nil), policy.Sources...)
	return policy
}
