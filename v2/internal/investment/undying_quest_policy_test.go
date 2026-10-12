package investment

import (
	"reflect"
	"testing"
)

func TestHungerPangsCreditBindsExactVariantAndOwnedObjective(t *testing.T) {
	credit, ok := StrikeQuestCreditByName("undying.morgath")
	if !ok || !credit.AllowsActivity("undying-mind-taken", 0xf9988d64) ||
		credit.AllowsActivity("undying-mind-taken", 0x030ef564) ||
		credit.AllowsActivity("undying-mind", 0xf9988d64) || credit.RequiresCompletion {
		t.Fatalf("wrong named-knight credit policy: %+v", credit)
	}
	quest, ok := QuestByRawKind(credit.RawKind)
	if !ok || quest.RawKind != 38955 || quest.PublicHash != 951387322 ||
		!reflect.DeepEqual(credit.Objectives, []uint32{2970726348}) ||
		!reflect.DeepEqual(quest.Objectives, []QuestObjective{{Hash: 2970726348, Target: 1, Selector: 713}}) {
		t.Fatalf("credit disagrees with installed quest catalog: %+v %+v", credit, quest)
	}
}
