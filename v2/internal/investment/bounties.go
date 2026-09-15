package investment

// Reward amounts come from the package catalog. Claim-history indices and
// wire progression slots below are separately capture-validated mappings.
const (
	BountyKindInvincible     uint16 = 0x96fe
	BountyKindEliksniHunting uint16 = 0x96f3
	RewardExperience         uint32 = 3006793116
	RewardVanguardReputation uint32 = 3110575382
)

type BountyReward struct {
	Hash            uint32 `json:"hash"`
	Amount          int32  `json:"amount"`
	ProgressionSlot int    `json:"progression_slot"`
}
type BountyDefinition struct {
	RawKind      uint16         `json:"raw_kind"`
	HistoryIndex int            `json:"history_index"`
	Rewards      []BountyReward `json:"rewards"`
}

func BountyByRawKind(kind uint16) (BountyDefinition, bool) {
	declaration, ok := BountyRewardsByRawKind(kind)
	if !ok {
		return BountyDefinition{}, false
	}
	return supportedBountyDefinition(declaration)
}

func supportedBountyDefinition(declaration BountyRewardDeclaration) (BountyDefinition, bool) {
	d := BountyDefinition{RawKind: declaration.RawKind}
	// These are history-array indices, not reward policies. Having a reward
	// declaration alone does not establish correct redemption for a new kind.
	kind := declaration.RawKind
	switch kind {
	case BountyKindInvincible: // Invincible!
		d.HistoryIndex = 1491
	case BountyKindEliksniHunting: // Eliksni Hunting
		d.HistoryIndex = 1480
	default:
		return d, false
	}
	quest, ok := QuestByRawKind(kind)
	if !ok || quest.PublicHash != declaration.PublicHash || len(declaration.Rewards) == 0 {
		return BountyDefinition{}, false
	}
	for _, reward := range declaration.Rewards {
		if reward.Amount <= 0 {
			return BountyDefinition{}, false
		}
		var slot int
		switch reward.Hash {
		case RewardExperience: // Experience
			slot = 3
		case RewardVanguardReputation: // Vanguard Reputation
			slot = 17
		default:
			return BountyDefinition{}, false // Never partially grant a reward list.
		}
		d.Rewards = append(d.Rewards, BountyReward{reward.Hash, reward.Amount, slot})
	}
	return d, true
}
