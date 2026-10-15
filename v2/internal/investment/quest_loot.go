package investment

// QuestLootDropPolicy describes a physical world drop. Item is its descriptor,
// not an automatic inventory grant or objective update. The source transaction
// retains the original unfinished quest, and only a real bound pickup can credit
// that same quest instance. Basis distinguishes reconstructed drop scheduling
// from the source-qualified item, victim and native pickup layouts.
type QuestLootDropPolicy struct {
	ID                string               `json:"id"`
	DefinitionVersion string               `json:"definitionVersion"`
	CombatBindings    []QuestCombatBinding `json:"combatBindings"`
	RawKind           uint16               `json:"rawKind"`
	ObjectiveHash     uint32               `json:"objectiveHash"`
	Item              QuestRewardItem      `json:"item"`
	DropRule          string               `json:"dropRule"`
	PickupRule        string               `json:"pickupRule"`
	Basis             string               `json:"basis"`
	Sources           []string             `json:"sources"`
}

func validateQuestLootDropPolicies(policies []QuestLootDropPolicy) {
	ids := make(map[string]bool)
	for _, policy := range policies {
		if policy.ID == "" || ids[policy.ID] || policy.DefinitionVersion == "" || policy.Basis == "" || len(policy.Sources) == 0 ||
			policy.DropRule != "every-qualified-kill" || policy.PickupRule != "quest-progress-only" || len(policy.CombatBindings) == 0 {
			panic("invalid quest world-loot source policy")
		}
		ids[policy.ID] = true
		validateQuestPolicyRewardItem(policy.Item, false)
		if len(policy.Item.Costs) != 0 {
			panic("world quest loot cannot debit an inventory price")
		}
		definition, known := QuestByRawKind(policy.RawKind)
		found := false
		for _, objective := range definition.Objectives {
			found = found || objective.Hash == policy.ObjectiveHash
		}
		if !known || !found {
			panic("quest world loot has no declared objective")
		}
		validateQuestCombatBindings(policy.CombatBindings)
	}
}

func QuestLootDropPolicies() []QuestLootDropPolicy {
	out := make([]QuestLootDropPolicy, len(questProgressionPolicies.LootDrops))
	for index, policy := range questProgressionPolicies.LootDrops {
		policy.CombatBindings = cloneQuestCombatBindings(policy.CombatBindings)
		policy.Item = cloneQuestRewardItem(policy.Item)
		policy.Sources = append([]string(nil), policy.Sources...)
		out[index] = policy
	}
	return out
}
