package investment

// These subclass grids were joined to installed 56578 by public hash,
// then checked against the independent legacy node order, property/ability
// bindings and progression thresholds. No gear grid is qualified by this map.
// Regenerate the evidence with tools/ps4/talent_index.py.
func OrbisTalentIndices(publicGridHash uint32) (grid, progression int16, ok bool) {
	var indices struct{ grid, progression int16 }
	switch publicGridHash {
	case 1354605290:
		indices.grid, indices.progression = 130, 106
	case 4105408709:
		indices.grid, indices.progression = 131, 107
	case 4027063972:
		indices.grid, indices.progression = 132, 109
	case 1457455054:
		indices.grid, indices.progression = 133, 111
	case 329013260:
		indices.grid, indices.progression = 134, 113
	case 2164667995:
		indices.grid, indices.progression = 135, 114
	case OrbisSunbreakerGridHash:
		indices.grid, indices.progression = 889, 110
	default:
		return 0, 0, false
	}
	return indices.grid, indices.progression, true
}

const OrbisSunbreakerGridHash uint32 = 875143769

const (
	OrbisSunbreakerLiftNode           = 0
	OrbisIncreasedControlNode         = 5
	OrbisIncreasedHeightNode          = 6
	OrbisCatapultNode                 = 10
	OrbisSunbreakerHammerNode         = 9
	OrbisSunchargeNode                = 11
	OrbisScorchedEarthNode            = 12
	OrbisForgemasterNode              = 13
	OrbisSunbreakerLiftSlot           = 3
	OrbisSunbreakerLiftPattern   int8 = 9
	OrbisSunbreakerHammerSlot         = 1
	OrbisSunbreakerHammerPattern int8 = 14
	OrbisTakenKingOfferSlot           = 249
)

// OrbisSunbreakerUpgradePolicy qualifies Lift, Fusion Grenade, Hammer of Sol
// and the movement and Hammer modifiers with matched installed prerequisites.
func OrbisSunbreakerUpgradePolicy(node int) (TalentNodeUpgradePolicy, bool) {
	policy := TalentNodeUpgradePolicy{
		GridHash: OrbisSunbreakerGridHash, NodeIndex: node,
		RequiredNodeSetHash: NoRequiredTalentNodeSet,
		DefinitionVersion:   "orbis56578-sunbreaker-upgrade-v1",
		Sources:             []string{"progress_logs/ps4-port/roi-raid-sunbreaker-talents.json"},
	}
	switch node {
	case OrbisSunbreakerLiftNode, 1, OrbisSunbreakerHammerNode:
		return policy, true
	case OrbisIncreasedControlNode, OrbisIncreasedHeightNode, OrbisCatapultNode:
		switch node {
		case OrbisIncreasedControlNode:
			policy.MinimumXP = 150000
		case OrbisIncreasedHeightNode:
			policy.MinimumXP = 24000
		case OrbisCatapultNode:
			policy.MinimumXP = 294000
		}
		policy.RequiredNodeSetHash = 0xcef1391d
		policy.RequiredAnyNodes = []int{OrbisSunbreakerLiftNode}
		policy.DefinitionVersion = "orbis56578-sunbreaker-lift-upgrade-v1"
		policy.Sources = []string{"progress_logs/ps4-port/roi-raid-sunbreaker-lift.json"}
		return policy, true
	case OrbisSunchargeNode:
		policy.MinimumXP = 174000
	case OrbisScorchedEarthNode:
		policy.MinimumXP = 339000
	default:
		return TalentNodeUpgradePolicy{}, false
	}
	policy.RequiredNodeSetHash = 0x099c922f
	policy.RequiredAnyNodes = []int{OrbisSunbreakerHammerNode}
	return policy, true
}

// The two 808018e8 modifier operands target the installed Hammer pattern.
// They don't replace the base ability selection or use field 9's perk IDs.
func OrbisSunbreakerHammerModifier(node int) uint32 {
	switch node {
	case OrbisSunchargeNode:
		return 0xa4bf3841
	case OrbisScorchedEarthNode:
		return 0xd18a18c0
	default:
		return 0
	}
}

// These installed 808018e8 operands target base Lift pattern 9.
func OrbisSunbreakerLiftModifier(node int) uint32 {
	switch node {
	case OrbisIncreasedControlNode:
		return 0xe28c7188
	case OrbisIncreasedHeightNode:
		return 0x7f96b2d9
	case OrbisCatapultNode:
		return 0x54993ffe
	default:
		return 0
	}
}

func OrbisSunbreakerRequiresTakenKing(node int) bool {
	return OrbisSunbreakerHammerModifier(node) != 0 ||
		node == OrbisIncreasedControlNode || node == OrbisCatapultNode
}

func OrbisSunbreakerSwitchPolicy(node int) (TalentNodeSwitchPolicy, bool) {
	policy, supported := OrbisSunbreakerUpgradePolicy(node)
	if !supported {
		return TalentNodeSwitchPolicy{}, false
	}
	switch {
	case OrbisSunbreakerLiftModifier(node) != 0:
		policy.DefinitionVersion = "orbis56578-sunbreaker-lift-switch-v1"
		return TalentNodeSwitchPolicy{TalentNodeUpgradePolicy: policy, NodeSetHash: 0x01180874,
			SameSetNodes: []int{OrbisIncreasedControlNode, OrbisIncreasedHeightNode, OrbisCatapultNode}}, true
	case OrbisSunbreakerHammerModifier(node) != 0:
		policy.DefinitionVersion = "orbis56578-sunbreaker-switch-v1"
		return TalentNodeSwitchPolicy{TalentNodeUpgradePolicy: policy, NodeSetHash: 0x4b6b535e,
			SameSetNodes: []int{OrbisSunchargeNode, OrbisScorchedEarthNode, OrbisForgemasterNode}}, true
	default:
		return TalentNodeSwitchPolicy{}, false
	}
}
