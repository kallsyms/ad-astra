package bap

import "testing"

func TestMainStoryRegistrationRejectsExistingSelection(t *testing.T) {
	definitions := builtinActivityDefinitions()
	definitions[moonDarkBeyondActivity] = activityDefinition{Kind: "existing-policy"}
	if err := registerMainStoryActivities(definitions); err == nil || definitions[moonDarkBeyondActivity].Kind != "existing-policy" {
		t.Fatal("registration silently replaced an existing activity", err)
	}
}

func TestMainStoryRegistrationKeepsExactOrdinaryAdaptersAndStartup(t *testing.T) {
	definitions := builtinActivityDefinitions()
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
		{chamberNightSelection, "chamber-night", 177, 9},
		{shrineOryxSelection, "shrine-oryx", 179, 9},
		{theArchiveSelection, "the-archive", 186, 12},
		{scourgeOfWinterSelection, "scourge-of-winter", 188, 14},
		{eyeGateLordSelection, "eye-of-a-gate-lord", 190, 12},
		{fistOfCrotaSelection, "fist-of-crota", 204, 10},
		{siegeOfTheWarmindSelection, "siege-warmind", 206, 12},
		{theWakeningSelection, "the-wakening", 208, 14},
		{marsExclusionZoneActivity, "exclusion-zone", 193, 15},
		{marsBuriedCityActivity, "buried-city", 195, 17},
		{marsGardensSpireActivity, "gardens-spire", 197, 16},
		{marsRisingTideActivity, "rising-tide", 199, 17},
		{marsBlackGardenActivity, "black-garden", 201, 18},
		{aKellRisingSelection, "a-kell-rising", 211, 16},
		{silentFangSelection, "the-silent-fang", 217, 18},
		{rulingHouseSelection, "ruling-house", 213, 20},
		{queensRansomSelection, "queens-ransom", 215, 24},
		{wolvesGambitSelection, "wolves-gambit", 220, 22},
		{theDreadnaughtSelection, "the-dreadnaught", 272, 28},
		{enemyOfMyEnemySelection, "enemy-of-my-enemy", 251, 30},
		{prometheanCodeSelection, "promethean-code", 274, 32},
		{lastRitesSelection, "last-rites", 265, 33},
		{regicideSelection, "regicide", 270, 34},
		{lostToLightSelection, "lost-to-light", 235, 31},
	} {
		registeredSelections[test.Selection] = true
		definition, ok := definitions[test.Selection]
		if !ok || definition.Kind != test.Kind || definition.Global.ActivityIndex != test.Node || definition.MissionLevel != test.Level ||
			!definition.StoryProtocol || !definition.Completes || definition.Adapter == nil || definition.Adapter.Definition == nil || definition.Adapter.Startup == nil {
			t.Fatal("ordinary story adapter is missing", test.Kind, definition)
		}
		gameDefinition, ok := definition.gameDefinition()
		if !ok || gameDefinition.Activity != test.Kind {
			t.Fatal("registered story uses legacy or unrelated game definition")
		}
	}
	moon := definitions[moonDarkBeyondActivity]
	if moon.Catalog != "moon" || moon.WorldCatalog != "moon_world" || moon.Global.InitialInsertion != 9 ||
		moon.Global.InitialSpawnHash != 0x87875158 || moon.Global.PrimaryChecksum != 0xde8eb9b4 ||
		moon.Global.WorldChecksum != 0x4776b394 || moon.Global.InitialLoad != InitialActivityLoadCinematic || moon.Adapter.Startup.Playable.Index != 8 {
		t.Fatal("Dark Beyond registration replaced authored startup identity")
	}
	for selection, definition := range builtinActivityDefinitions() {
		if !registeredSelections[selection] && definitions[selection].Kind != definition.Kind {
			t.Fatal("registration changed unrelated survey/mission", selection)
		}
	}
}

func TestShrineOryxOrdinaryRegistrationHasQualifiedCompletionAuthority(t *testing.T) {
	definitions := builtinActivityDefinitions()
	if err := registerMainStoryActivities(definitions); err != nil {
		t.Fatal(err)
	}
	definition, ok := definitions[shrineOryxSelection]
	if !ok || shrineOryxSelection.ActivityHash != 0xdd37b123 || shrineOryxSelection.ActivityType != directorActivityTypeStory ||
		definition.Global.ActivityIndex != 179 || definition.MissionLevel != 9 || definition.Catalog != "shrine-oryx" ||
		!definition.StoryProtocol || !definition.Completes || len(definition.RewardItems) != 0 ||
		definition.Adapter == nil || definition.Adapter.Startup == nil {
		t.Fatal("ordinary Shrine registration lacks qualified completion or infers items", definition)
	}
	gameDefinition, ok := definition.gameDefinition()
	if !ok || gameDefinition.Activity != "shrine-oryx" {
		t.Fatal("ordinary Shrine registration selected another mission")
	}
	completion, results := false, false
	for _, capability := range gameDefinition.Commands {
		if capability.Type == "activity.complete" || capability.Type == "activity.results" {
			if len(capability.Names) != 1 || capability.Names[0] != "shrine-oryx" {
				t.Fatal("completion capability changed mission identity", capability)
			}
			completion = completion || capability.Type == "activity.complete"
			results = results || capability.Type == "activity.results"
		}
		switch capability.Type {
		case "objective.activate", "encounter.activate", "activity.stats", "activity.complete", "activity.results":
		default:
			t.Fatal("ordinary Shrine registration grants an unqualified operation", capability.Type)
		}
	}
	if !completion || !results {
		t.Fatal("ordinary Shrine omitted normal completion/results capability")
	}
	for selection, other := range definitions {
		if selection != shrineOryxSelection && (other.Catalog == "shrine-oryx" || other.Global.ActivityIndex == 180) {
			t.Fatal("ordinary Shrine registration enabled a difficulty alias", selection)
		}
	}
}
