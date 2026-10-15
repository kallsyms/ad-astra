package investment

// RelicActivityReward is a mission-material policy, not a quest-journal step.
// Only the trusted persisted activity-completion transaction evaluates it.
// Item identities and repair flags are installed PS3 definitions; reward
// conditions are reconstructed from the retail Sleeper guide.
type RelicActivityReward struct {
	ActivityKind   string
	ActivityHash   uint32 // Zero admits implemented difficulties of this exact kind.
	RequiredItem   uint16
	ConsumeItem    bool
	RequiredFlags  []uint16
	BlockedFlags   []uint16
	ExcludedItems  []uint16
	AwardKind      uint16
	CompletionFlag uint16
}

func RelicActivityRewardFor(kind string, hash uint32) (RelicActivityReward, bool) {
	switch {
	case kind == "first-firewall" && hash == 0x3bf1dac0:
		return RelicActivityReward{
			ActivityKind: kind, ActivityHash: hash, AwardKind: 37361,
			// Director's installed availability history, distinct from the
			// completion history the activity award writes for Firewall itself.
			RequiredFlags: []uint16{4803}, BlockedFlags: []uint16{338, 5080, 5978},
			ExcludedItems: []uint16{37361, 37362, 37363, 37364, 37365, 37366, 37372, 37374},
		}, true
	case kind == "shadow-call" && hash == 0xdd6fb356:
		return RelicActivityReward{ActivityKind: kind, ActivityHash: hash,
			RequiredItem: 37365, ConsumeItem: true, AwardKind: 37366,
			BlockedFlags: []uint16{5080, 5978}, ExcludedItems: []uint16{37366, 37372, 37374}}, true
	case kind == "the-archive":
		return RelicActivityReward{ActivityKind: kind, RequiredItem: 37366,
			AwardKind: 37367, CompletionFlag: 5094, BlockedFlags: []uint16{5094}}, true
	default:
		return RelicActivityReward{}, false
	}
}
