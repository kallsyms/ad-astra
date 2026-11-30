package bap

import (
	"fmt"
	"sort"
	"testing"
)

func TestRegisteredStoryInitialLifetimeUsesDeclaredScene(t *testing.T) {
	t.Parallel()
	stories := []struct {
		name       string
		selection  DirectorSelection
		definition activityDefinition
		spec       authoredStrikeSpec
	}{
		{"dark-beyond", moonDarkBeyondActivity, darkBeyondDefinition(), darkBeyondSpec()},
		{"a-strangers-call", DirectorSelection{ActivityHash: 0xcaa57e48, ActivityType: directorActivityTypeStory}, aStrangersCallDefinitionFor(181, 10), aStrangersCallSpec()},
		{"coming-war", comingWarSelection, comingWarDefinition(), comingWarSpec()},
		{"last-array", lastArraySelection, lastArrayDefinition(), lastArraySpec()},
		{"cayde-stash", caydeStashSelection, caydeStashDefinition(), caydeStashSpec()},
		{"ishtar-collective", ishtarCollectiveSelection, ishtarCollectiveDefinition(), ishtarCollectiveSpec()},
		{"worlds-grave", worldsGraveSelection, worldsGraveDefinition(), worldsGraveSpec()},
		{"sword-crota", swordCrotaSelection, swordCrotaDefinition(), swordCrotaSpec()},
		{"chamber-night", chamberNightSelection, chamberNightDefinition(), chamberNightSpec()},
		{"shrine-oryx", shrineOryxSelection, shrineOryxDefinition(), shrineOryxSpec()},
		{"the-archive", theArchiveSelection, theArchiveDefinition(), theArchiveSpec()},
		{"scourge-of-winter", scourgeOfWinterSelection, scourgeOfWinterDefinition(), scourgeOfWinterSpec()},
		{"eye-of-a-gate-lord", eyeGateLordSelection, eyeGateLordDefinition(), eyeGateLordSpec()},
		{"fist-of-crota", fistOfCrotaSelection, fistOfCrotaDefinition(), fistOfCrotaSpec()},
		{"siege-of-the-warmind", siegeOfTheWarmindSelection, siegeOfTheWarmindDefinition(), siegeOfTheWarmindSpec()},
		{"the-wakening", theWakeningSelection, theWakeningDefinition(), theWakeningSpec()},
		{"exclusion-zone", marsExclusionZoneActivity, exclusionZoneDefinition(), exclusionZoneSpec()},
		{"buried-city", marsBuriedCityActivity, buriedCityDefinition(), buriedCitySpec()},
		{"gardens-spire", marsGardensSpireActivity, gardensSpireDefinition(), gardensSpireSpec()},
		{"rising-tide", marsRisingTideActivity, risingTideDefinition(), risingTideSpec()},
		{"black-garden", marsBlackGardenActivity, blackGardenDefinition(), blackGardenSpec()},
		{"ruling-house", rulingHouseSelection, rulingHouseDefinition(), rulingHouseSpec()},
		{"queens-ransom", queensRansomSelection, queensRansomDefinition(), queensRansomSpec()},
		{"wolves-gambit", wolvesGambitSelection, wolvesGambitDefinition(), wolvesGambitSpec()},
		{"a-kell-rising", aKellRisingSelection, aKellRisingDefinition(), aKellRisingSpec()},
		{"the-silent-fang", silentFangSelection, silentFangDefinition(), silentFangSpec()},
		{"the-dreadnaught", theDreadnaughtSelection, theDreadnaughtDefinition(), theDreadnaughtSpec()},
		{"enemy-of-my-enemy", enemyOfMyEnemySelection, enemyOfMyEnemyDefinition(), enemyOfMyEnemySpec()},
		{"promethean-code", prometheanCodeSelection, prometheanCodeDefinition(), prometheanCodeSpec()},
		{"last-rites", lastRitesSelection, lastRitesDefinition(), lastRitesSpec()},
		{"regicide", regicideSelection, regicideDefinition(), regicideSpec()},
		{"lost-to-light", lostToLightSelection, lostToLightDefinition(), lostToLightSpec()},
	}
	for _, story := range stories {
		t.Run(story.name, func(t *testing.T) {
			scenes, err := story.spec.resolve()
			if err != nil || len(scenes) == 0 {
				t.Fatal("declared story scenes", err)
			}
			indices := make([]int, 0, len(scenes))
			for index := range scenes {
				indices = append(indices, int(index))
			}
			sort.Ints(indices)
			for _, index := range indices {
				t.Run(fmt.Sprint(index), func(t *testing.T) {
					scene, err := destinationPackageScene(story.definition.Catalog, int32(index))
					if err != nil {
						t.Fatal(err)
					}
					core := &selectedAccountCore{Catalog: story.definition.Catalog, Selection: story.selection,
						Definition: story.definition.Global, Role: SelectedAccountPrimaryStream}
					if err := story.definition.Adapter.InitializeScene(core, scene); err != nil {
						t.Fatal("actual cold constructor", err)
					}
					body, err := core.destinationSensorSnapshot(int32(index), true)
					if err != nil {
						t.Fatal("whole cold publication", err)
					}
					stream, err := parseSensorInitializationRecords(body)
					if err != nil {
						t.Fatal(err)
					}
					lifetimes := 0
					for _, record := range stream.Records {
						if record.Key.Variant != 16 {
							continue
						}
						lifetimes++
						life, err := readActivityLifetimeRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal("complete native lifetime", err)
						}
						if life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial ||
							life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
							t.Fatalf("cold scene%d/map%d borrowed a phase map or advanced admission: %+v", index, scene.MapBubble, life)
						}
						if core.Story != nil && (core.Story.Ready || core.Story.Started) {
							t.Fatal("constructor manufactured native readiness")
						}
					}
					if lifetimes != 1 {
						t.Fatal("one declared lifetime required", lifetimes)
					}
				})
			}
		})
	}
}
