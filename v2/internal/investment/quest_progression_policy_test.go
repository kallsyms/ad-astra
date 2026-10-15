package investment

import (
	"reflect"
	"testing"
)

func TestNativeQuestLevelFlagBoundaries(t *testing.T) {
	definition, ok := ProgressionByHash(ProgressionCharacterLevel)
	if !ok {
		t.Fatal("character level progression missing")
	}
	// Independent values from pristine native source8 and active0130_4 step
	// offsets, recorded in computed-flag-proof.json, rather than the compiler.
	for _, fixture := range []struct {
		flag uint16
		rank int
		xp   int64
	}{{2567, 4, 10000}, {2569, 5, 16000}, {2564, 37, 301000}, {2565, 38, 311000}, {2566, 39, 326000}, {2568, 40, 346000}} {
		rules := QuestComputedFlagProgressions(fixture.flag)
		if len(rules) != 1 || rules[0].Hash != ProgressionCharacterLevel || rules[0].MinRank != fixture.rank {
			t.Fatalf("flag%d has incorrect producer: %+v", fixture.flag, rules)
		}
		below, _, _ := definition.Rank(fixture.xp - 1)
		at, _, _ := definition.Rank(fixture.xp)
		if below != fixture.rank-1 || at != fixture.rank {
			t.Fatalf("flag%d boundary below=%d at=%d", fixture.flag, below, at)
		}
	}
}

func TestNativeHouseWolvesAcquisitionDoesNotAcceptOtherActions(t *testing.T) {
	policies := QuestAcquisitionsByVendorEvent(39, 18, 0, -1)
	if len(policies) != 1 || policies[0].StartKind != 39112 || policies[0].QuestHash != 625511881 {
		t.Fatalf("native Petra offer has wrong start policy: %+v", policies)
	}
	definition, ok := QuestByRawKind(policies[0].StartKind)
	if !ok || len(definition.Objectives) != 3 {
		t.Fatal("Welcome to the Reef must retain three independent NPC visits")
	}
	for _, tuple := range [][4]int{{39, 18, 1, -1}, {38, 18, 0, -1}, {39, 18, 0, 0}} {
		for _, found := range QuestAcquisitionsByVendorEvent(tuple[0], tuple[1], tuple[2], tuple[3]) {
			if found.QuestHash == policies[0].QuestHash {
				t.Fatalf("another native tuple acquired House of Wolves: %v %+v", tuple, found)
			}
		}
	}
}

func TestQuestPolicyCallerCannotChangeNestedRewardOrPredicate(t *testing.T) {
	before, ok := QuestStepTransitionByKind(38743)
	if !ok || before.Reward == nil || len(before.Reward.Items) != 1 || before.Reward.Items[0].RequiredLevel == nil {
		t.Fatal("captured Titan cache recipe missing")
	}
	copy, _ := QuestStepTransitionByKind(38743)
	*copy.Reward.Items[0].RequiredLevel = 40
	copy.Reward.Items[0].Hash = 1
	copy.VendorBindings[0].Eligibility.Not.NativeFlags[0].Value = 0
	copy.NativeValues[0].Value = 999
	after, _ := QuestStepTransitionByKind(38743)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("mutating a returned quest policy changed subsequent authorization")
	}
}
