package bap

import (
	"encoding/hex"
	"testing"
)

func TestHangarStakesAutomaticSelectionResolvesExactResource(t *testing.T) {
	// Actual post-Cayde main0x2a frame3908 requests this installed node226 pair.
	// The safe exit chronology retains the selector, without peer/account data.
	raw, err := hex.DecodeString("08cb89aa7810ade9c89908")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != hangarStakesSelection {
		t.Fatalf("automatic cinematic selector=%+v err=%v", selection, err)
	}
	definition, registered := activityDefinitions[selection]
	if !registered || definition.Kind != "hangar-stakes" || definition.Catalog != "hangar-stakes" ||
		definition.Adapter == nil || !definition.StoryProtocol || definition.Completes || len(definition.RewardItems) != 0 {
		t.Fatal("automatic successor lacks its own cinematic resource policy")
	}
	resource, err := activityResourceDefinition(selection)
	if err != nil || resource.ActivityIndex != 226 || resource.Activated || resource.ServiceToken != 0 {
		t.Fatal("automatic successor did not resolve an unadmitted node226 resource", resource, err)
	}
	global, err := activityGlobalDefinition(selection)
	if err != nil || global.ActivityIdentifier != "cine_hangar" || global.PrimaryChecksum != 0xa3198561 ||
		global.WorldChecksum != 0xd56dca6e || global.InitialInsertion != 17 ||
		global.HasGameplayStatistics || !global.GameplayClockInitiallyPaused {
		t.Fatal("Hangar Stakes inherited another resource or gameplay category", global, err)
	}
	for _, foreign := range []DirectorSelection{
		{ActivityHash: selection.ActivityHash, ActivityType: directorActivityTypeCinematic},
		{ActivityHash: cityArrivalActivity.ActivityHash, ActivityType: selection.ActivityType},
		{ActivityHash: selection.ActivityHash + 1, ActivityType: selection.ActivityType},
	} {
		if _, err := activityResourceDefinition(foreign); err == nil {
			t.Fatal("foreign hash/category acquired the cinematic resource", foreign)
		}
	}
}

func TestHangarStakesCategoryPreservesStoryIntroStatistics(t *testing.T) {
	for _, trial := range []struct {
		selection DirectorSelection
		gameplay  bool
	}{
		{hangarStakesSelection, false},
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
