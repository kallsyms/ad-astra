package bap

import "fmt"

// Main story adapters register exact ordinary selections without replacing an
// existing activity. Difficulty aliases have their own registrations.
func registerMainStoryActivities(definitions map[DirectorSelection]activityDefinition) error {
	for _, mission := range []struct {
		selection  DirectorSelection
		definition activityDefinition
	}{
		{moonDarkBeyondActivity, darkBeyondDefinition()},
		{DirectorSelection{ActivityHash: 0xcaa57e48, ActivityType: directorActivityTypeStory}, aStrangersCallDefinitionFor(181, 10)},
		{comingWarSelection, comingWarDefinition()},
		{lastArraySelection, lastArrayDefinition()},
		{caydeStashSelection, caydeStashDefinition()},
		{firstFirewallSelection, firstFirewallDefinition()},
		{shadowCallSelection, shadowCallDefinition()},
		{ishtarCollectiveSelection, ishtarCollectiveDefinition()},
		{worldsGraveSelection, worldsGraveDefinition()},
		{swordCrotaSelection, swordCrotaDefinition()},
		{chamberNightSelection, chamberNightDefinition()},
		{shrineOryxSelection, shrineOryxDefinition()},
		{theArchiveSelection, theArchiveDefinition()},
		{scourgeOfWinterSelection, scourgeOfWinterDefinition()},
		{eyeGateLordSelection, eyeGateLordDefinition()},
		{fistOfCrotaSelection, fistOfCrotaDefinition()},
		{siegeOfTheWarmindSelection, siegeOfTheWarmindDefinition()},
		{theWakeningSelection, theWakeningDefinition()},
		{marsExclusionZoneActivity, exclusionZoneDefinition()},
		{marsBuriedCityActivity, buriedCityDefinition()},
		{marsGardensSpireActivity, gardensSpireDefinition()},
		{marsRisingTideActivity, risingTideDefinition()},
		{marsBlackGardenActivity, blackGardenDefinition()},
		{aKellRisingSelection, aKellRisingDefinition()},
		{silentFangSelection, silentFangDefinition()},
		{rulingHouseSelection, rulingHouseDefinition()},
		{queensRansomSelection, queensRansomDefinition()},
		{wolvesGambitSelection, wolvesGambitDefinition()},
		{theDreadnaughtSelection, theDreadnaughtDefinition()},
		{enemyOfMyEnemySelection, enemyOfMyEnemyDefinition()},
		{prometheanCodeSelection, prometheanCodeDefinition()},
		{lastRitesSelection, lastRitesDefinition()},
		{regicideSelection, regicideDefinition()},
		{lostToLightSelection, lostToLightDefinition()},
	} {
		if _, exists := definitions[mission.selection]; exists {
			return fmt.Errorf("duplicate main story selection: %+v", mission.selection)
		}
		definition := mission.definition
		if !definition.StoryProtocol || !definition.Completes || definition.Mission == nil ||
			definition.Mission.Definition == nil || definition.Global.ActivityIndex == 0 || definition.Global.ActivityIdentifier == "" {
			return fmt.Errorf("main story adapter has incomplete ordinary registration: %s", definition.Kind)
		}
		definitions[mission.selection] = definition
	}
	return nil
}
