package bap

import "fmt"

// Main story adapters register exact ordinary selections. Survey profiles and
// difficulty aliases remain separate until their own policy is implemented.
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
		{ishtarCollectiveSelection, ishtarCollectiveDefinition()},
		{worldsGraveSelection, worldsGraveDefinition()},
		{swordCrotaSelection, swordCrotaDefinition()},
		{theArchiveSelection, theArchiveDefinition()},
		{scourgeOfWinterSelection, scourgeOfWinterDefinition()},
		{fistOfCrotaSelection, fistOfCrotaDefinition()},
		{siegeOfTheWarmindSelection, siegeOfTheWarmindDefinition()},
		{theWakeningSelection, theWakeningDefinition()},
		{theDreadnaughtSelection, theDreadnaughtDefinition()},
	} {
		definition := mission.definition
		if !definition.StoryProtocol || !definition.Completes || definition.Mission == nil ||
			definition.Mission.Definition == nil || definition.Global.ActivityIndex == 0 || definition.Global.ActivityIdentifier == "" {
			return fmt.Errorf("main story adapter has incomplete ordinary registration: %s", definition.Kind)
		}
		definitions[mission.selection] = definition
	}
	return nil
}
