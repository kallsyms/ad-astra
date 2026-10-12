package bap

import "math/bits"

const nativeShotgunAttackTagIndex = 80

type combatTagRange struct {
	first uint8
	count uint8
}

// Installed 80aac384/808006ba supplies these exact compact-tag ranges. Native
// 0027f630 writes 13 independent flags followed by one selector per range;
// selector 0 means absent and selector 1 means the range's first tag. Width is
// ceil(log2(count+1)). The final bit of the seven-byte storage is padding.
var nativeCombatTagRanges = [...]combatTagRange{
	{13, 106},
	{119, 15},
	{134, 37},
	{171, 6},
	{177, 2},
	{179, 5},
	{184, 3},
	{187, 15},
	{202, 2},
	{204, 8},
	{212, 6},
	{218, 3},
}

func combatTagSetContains(compact [7]byte, index uint8) bool {
	reader := newBubbleReader(compact[:])
	flags := reader.u(13)
	matched := index < 13 && flags&(uint64(1)<<index) != 0
	for _, group := range nativeCombatTagRanges {
		selector := reader.u(bits.Len8(group.count))
		if selector > uint64(group.count) {
			return false
		}
		if selector != 0 && uint64(index) == uint64(group.first)+selector-1 {
			matched = true
		}
	}
	return reader.err == nil && reader.u(1) == 0 && matched
}

// Native applied-hit processing 00463180 decompresses hit+28 and copies its
// classification into context+2e4. Serializers00e5a008/00e59c50 publish that
// same set at fixed 80803024+4b, independently of ambiguous combat tails.
// Installed tag 80 is 0314a289, FNV1("shotgun"), in the authored weapon set.
// See captures/ps3/analysis/20261008-strike-inventory/combat-attack-tags.json.
func missionShotgunWeaponKill(in StoryIncident) bool {
	kind, _, _ := classifyMissionCombat(in)
	if kind != "kill" {
		return false
	}
	report, err := DecodeCombatIncident(in)
	if err != nil {
		return false
	}
	return combatTagSetContains(report.Context.AppliedHitTags, nativeShotgunAttackTagIndex)
}
