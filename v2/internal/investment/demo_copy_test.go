package investment

import (
	"reflect"
	"testing"
)

func TestDemoCatalogReturnsIndependentMutableState(t *testing.T) {
	for _, intro := range []bool{false, true} {
		original := DemoInventory(intro)
		changed := DemoInventory(intro)
		changed.UnlockFlags[99999] = 3
		changed.History[0] ^= 1
		changed.Progressions[0][0]++
		changed.Items[0].Key = "caller-owned"
		changed.Items[0].Talents.Nodes[0]++
		changed.Items[0].Talents.Abilities[0][0]++
		if got := DemoInventory(intro); !reflect.DeepEqual(got, original) {
			t.Fatal("caller mutated cached inventory or nested talents")
		}
		for _, load := range []func(bool) []uint8{DemoAccountHistory, DemoAccountOffers} {
			original := load(intro)
			changed := load(intro)
			changed[0] ^= 1
			if got := load(intro); !reflect.DeepEqual(got, original) {
				t.Fatal("caller mutated cached account state")
			}
		}
		originalValues := DemoNativeValues(intro)
		changedValues := DemoNativeValues(intro)
		changedValues[0]++
		if got := DemoNativeValues(intro); !reflect.DeepEqual(got, originalValues) {
			t.Fatal("caller mutated cached native values")
		}
	}
}
