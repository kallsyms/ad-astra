package investment

import (
	"slices"
	"testing"
)

func TestNativeQuestSelectorsMatchHardware(t *testing.T) {
	// Full runtime item rows: May 28 fresh Warlock, the intro Titan,
	// July 30 bounty redemption and multi-destination survey quest.
	for kind, want := range map[uint16][]int16{
		0x975d: {490}, 0x9755: {482}, 0x96fe: {388},
		0x9887: {814, 815, 816, 817, 818, 819},
	} {
		d, ok := QuestByRawKind(kind)
		var got []int16
		for _, o := range d.Objectives {
			got = append(got, o.Selector)
		}
		if !ok || !slices.Equal(got, want) {
			t.Fatalf("%04x: %v, want %v", kind, got, want)
		}
	}
}
