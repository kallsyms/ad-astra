package bap

import (
	"encoding/hex"
	"testing"
)

func TestAKeyAwaitsAutomaticSelectionResolvesExactResource(t *testing.T) {
	// Actual post-Gate Lord main0x2a frame2004 requests this installed node192 pair.
	// The safe exit chronology retains the selector, without peer/account data.
	raw, err := hex.DecodeString("088690a9e50f10ae90e2eb04")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != keyAwaitsSelection {
		t.Fatalf("automatic cinematic selector=%+v err=%v", selection, err)
	}
	definition, registered := activityDefinitions[selection]
	if !registered || definition.Kind != "key-awaits" || definition.Catalog != "key-awaits" ||
		definition.Adapter == nil || !definition.StoryProtocol || definition.Completes || len(definition.RewardItems) != 0 {
		t.Fatal("automatic successor lacks its own cinematic resource policy")
	}
	resource, err := activityResourceDefinition(selection)
	if err != nil || resource.ActivityIndex != 192 || resource.Activated || resource.ServiceToken != 0 {
		t.Fatal("automatic successor did not resolve an unadmitted node192 resource", resource, err)
	}
	global, err := activityGlobalDefinition(selection)
	if err != nil || global.ActivityIdentifier != "act_cinematic_queen_102" || global.PrimaryChecksum != 0xa3198561 ||
		global.WorldChecksum != 0x8a286828 || global.InitialInsertion != 1 ||
		global.HasGameplayStatistics || !global.GameplayClockInitiallyPaused {
		t.Fatal("A Key Awaits inherited another resource or gameplay category", global, err)
	}
	for _, foreign := range []DirectorSelection{
		{ActivityHash: selection.ActivityHash, ActivityType: directorActivityTypeHangarCinematic},
		{ActivityHash: selection.ActivityHash, ActivityType: directorActivityTypeStory},
		{ActivityHash: selection.ActivityHash + 1, ActivityType: selection.ActivityType},
	} {
		if _, err := activityResourceDefinition(foreign); err == nil {
			t.Fatal("foreign hash/category acquired the cinematic resource", foreign)
		}
	}
}

func TestAKeyAwaitsCategoryPreservesStoryIntroStatistics(t *testing.T) {
	for _, trial := range []struct {
		selection DirectorSelection
		gameplay  bool
	}{
		{keyAwaitsSelection, false},
		{cityArrivalActivity, false},
		{guardianActivity, true},
		{caydeStashSelection, true},
	} {
		global, err := activityGlobalDefinition(trial.selection)
		if err != nil || global.HasGameplayStatistics != trial.gameplay || !global.GameplayClockInitiallyPaused {
			t.Fatalf("statistics/clock for %+v differ: %+v err=%v", trial.selection, global, err)
		}
	}
	if isCinematicActivityType(directorActivityTypeStory) || isCinematicActivityType(0x833234ae) {
		t.Fatal("unqualified category acquired cinematic-only statistics")
	}
}
