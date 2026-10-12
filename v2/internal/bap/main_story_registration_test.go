package bap

import "testing"

func TestMainStoryRegistrationKeepsExactOrdinaryAdaptersAndStartup(t *testing.T) {
	definitions := builtinActivityDefinitions()
	moonSurvey := definitions[moonDarkBeyondActivity]
	if err := registerMainStoryActivities(definitions); err != nil {
		t.Fatal(err)
	}
	registeredSelections := make(map[DirectorSelection]bool)
	for _, test := range []struct {
		Selection DirectorSelection
		Kind      string
		Node      int16
		Level     uint8
	}{
		{moonDarkBeyondActivity, "dark-beyond", 171, 7},
		{DirectorSelection{ActivityHash: 0xcaa57e48, ActivityType: directorActivityTypeStory}, "a-strangers-call", 181, 10},
		{comingWarSelection, "coming-war", 232, 25},
		{lastArraySelection, "last-array", 169, 6},
		{caydeStashSelection, "cayde-stash", 238, 26},
		{ishtarCollectiveSelection, "ishtar-collective", 184, 11},
		{worldsGraveSelection, "worlds-grave", 173, 8},
		{swordCrotaSelection, "sword-crota", 175, 8},
		{theArchiveSelection, "the-archive", 186, 12},
		{scourgeOfWinterSelection, "scourge-of-winter", 188, 14},
		{fistOfCrotaSelection, "fist-of-crota", 204, 10},
		{siegeOfTheWarmindSelection, "siege-warmind", 206, 12},
		{theWakeningSelection, "the-wakening", 208, 14},
		{theDreadnaughtSelection, "the-dreadnaught", 272, 28},
	} {
		registeredSelections[test.Selection] = true
		definition, ok := definitions[test.Selection]
		if !ok || definition.Kind != test.Kind || definition.Global.ActivityIndex != test.Node || definition.MissionLevel != test.Level ||
			!definition.StoryProtocol || !definition.Completes || definition.Mission == nil || definition.Mission.Definition == nil || definition.Mission.Startup == nil {
			t.Fatal("ordinary story adapter is missing", test.Kind, definition)
		}
		gameDefinition, ok := definition.gameDefinition()
		if !ok || gameDefinition.Activity != test.Kind {
			t.Fatal("registered story uses legacy or unrelated game definition")
		}
	}
	moon := definitions[moonDarkBeyondActivity]
	if moon.Catalog != moonSurvey.Catalog || moon.WorldCatalog != moonSurvey.WorldCatalog || moon.Global.InitialInsertion != 9 ||
		moon.Global.InitialSpawnHash != moonSurvey.Global.InitialSpawnHash || moon.Global.PrimaryChecksum != moonSurvey.Global.PrimaryChecksum ||
		moon.Global.WorldChecksum != moonSurvey.Global.WorldChecksum || moon.Global.InitialLoad != InitialActivityLoadCinematic || moon.Mission.Startup.Playable.Index != 8 {
		t.Fatal("Dark Beyond registration replaced authored startup identity")
	}
	for selection, definition := range builtinActivityDefinitions() {
		if !registeredSelections[selection] && definitions[selection].Kind != definition.Kind {
			t.Fatal("registration changed unrelated survey/mission", selection)
		}
	}
}
