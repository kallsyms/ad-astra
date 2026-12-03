package bap

import (
	"fmt"
	"math/bits"
)

// OrbisCombatAttackTags retains the compact classification of one build-56578
// hit. These indices belong to installed dictionary80aacb82, not the PS3 attack
// dictionary. They do not establish weapon ownership, charge time or impact.
type OrbisCombatAttackTags struct {
	Flags     uint16
	Selectors [12]uint8
}

// Native317ba0/317e50 use fourteen low-index flags and these twelve ranges.
// All 56 storage bits are meaningful. The source and hit-to-C12 copy are in
// progress_logs/ps4-port/roi-raid-aksis-projectile-source-v3.json.gz.
var orbisCombatAttackRanges = [...]combatTagRange{
	{14, 107},
	{121, 15},
	{136, 39},
	{175, 6},
	{181, 2},
	{183, 5},
	{188, 3},
	{191, 15},
	{206, 2},
	{208, 8},
	{216, 6},
	{222, 3},
}

// DecodeOrbisCombatAttackTags decodes the unchanged seven-byte native hit set.
// It rejects an out-of-range selector rather than accepting a partial set for
// eligibility. The native inverse skips that selector; neither interpretation
// supplies a positive witness for a malformed report.
func DecodeOrbisCombatAttackTags(compact [7]byte) (OrbisCombatAttackTags, error) {
	reader := newBubbleReader(compact[:])
	tags := OrbisCombatAttackTags{Flags: uint16(reader.u(14))}
	for index, group := range orbisCombatAttackRanges {
		selector := reader.u(bits.Len8(group.count))
		if selector > uint64(group.count) {
			return OrbisCombatAttackTags{}, fmt.Errorf("native attack selector %d exceeds range %d", selector, index)
		}
		tags.Selectors[index] = uint8(selector)
	}
	if reader.err != nil {
		return OrbisCombatAttackTags{}, reader.err
	}
	return tags, nil
}

func (tags OrbisCombatAttackTags) Contains(index uint8) bool {
	if index < 14 {
		return tags.Flags&(uint16(1)<<index) != 0
	}
	for position, group := range orbisCombatAttackRanges {
		selector := tags.Selectors[position]
		if selector != 0 && selector <= group.count && uint16(index) == uint16(group.first)+uint16(selector)-1 {
			return true
		}
	}
	return false
}
