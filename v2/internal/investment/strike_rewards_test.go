package investment

import (
	"fmt"
	"reflect"
	"testing"
)

func TestDevilsLairRewardsStableVariedAndClassScoped(t *testing.T) {
	for class := ClassTitan; class <= ClassWarlock; class++ {
		seen := map[uint16]bool{}
		for _, level := range []int{8, 40} {
			tiers := map[int]bool{}
			for i := range 512 {
				id := fmt.Sprintf("strike-%d", i)
				got, err := DevilsLairRewards(id, "guardian", class.String(), level)
				if err != nil || len(got) != 2 {
					t.Fatal(got, err)
				}
				again, err := DevilsLairRewards(id, "guardian", class.String(), level)
				if err != nil || !reflect.DeepEqual(got, again) {
					t.Fatal("retry rerolled", err)
				}
				for slot, kind := range got {
					d, ok := APIItemByRawKind(kind)
					if !ok || d.TierType < 3 || d.TierType > 4 || (level < 20 && d.TierType != 3) {
						t.Fatal("invalid rarity", d)
					}
					if slot == 0 && d.ItemType != 3 || slot == 1 && (d.ItemType != 2 || d.ClassType != int(class)) {
						t.Fatal("wrong type/class", d)
					}
					seen[kind] = true
					tiers[d.TierType] = true
				}
			}
			if level == 40 && len(tiers) != 2 {
				t.Fatal("missing rarity variation")
			}
		}
		if len(seen) < 2 {
			t.Fatal("insufficient pool coverage", class, len(seen))
		}
	}
	if _, err := DevilsLairRewards("strike", "guardian", "bogus", 40); err == nil {
		t.Fatal("invalid class accepted")
	}
}
