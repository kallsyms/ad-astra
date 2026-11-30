package bap

import (
	"fmt"
	"sort"
	"testing"
)

// Checkpoint dispatch uses the live adapter scene ID, not an objective or phase
// label. Derive the allowed IDs and slice indices from the authored specs so a
// policy alias typo fails without maintaining another list of expected scenes.
func TestAuthoredStrikeCheckpointScenesMatchAdapter(t *testing.T) {
	t.Parallel()
	specs := authoredStrikeSpecsForBindingTests()
	scenesByCatalog := make(map[string]map[string]int32, len(specs))
	for _, spec := range specs {
		if _, exists := scenesByCatalog[spec.Catalog]; exists {
			t.Fatalf("duplicate authored strike catalog %q", spec.Catalog)
		}
		scenes := make(map[string]int32, len(spec.Scenes))
		for _, scene := range spec.Scenes {
			if _, exists := scenes[scene.ID]; exists || scene.ID == "" {
				t.Fatalf("%s has a duplicate or empty scene ID %q", spec.Catalog, scene.ID)
			}
			scenes[scene.ID] = scene.Index
		}
		scenesByCatalog[spec.Catalog] = scenes
	}

	checked := make(map[string]bool, len(specs))
	check := func(t *testing.T, definition activityDefinition) {
		t.Helper()
		scenes, supported := scenesByCatalog[definition.Catalog]
		if !supported {
			t.Fatalf("missing authored spec for catalog %q", definition.Catalog)
		}
		checked[definition.Catalog] = true
		if definition.Checkpoints == nil || len(definition.Checkpoints.Scenes) == 0 {
			t.Fatalf("%s has no checkpoint scenes", definition.Catalog)
		}
		var checkpointIDs []string
		for id := range definition.Checkpoints.Scenes {
			checkpointIDs = append(checkpointIDs, id)
		}
		sort.Strings(checkpointIDs)
		for _, id := range checkpointIDs {
			encounter := definition.Checkpoints.Scenes[id]
			index, found := scenes[id]
			if !found {
				t.Errorf("checkpoint scene %q is not a live %s adapter scene", id, definition.Catalog)
				continue
			}
			if encounter.Scene.Index != index {
				t.Errorf("checkpoint scene %q uses slice %d; adapter uses %d", id, encounter.Scene.Index, index)
			}
		}
	}

	// Each registered difficulty and quest alias has its own checkpoint policy.
	// Check the selected definitions rather than only the ordinary default.
	var selections []DirectorSelection
	for selection, definition := range activityDefinitions {
		if _, supported := scenesByCatalog[definition.Catalog]; supported {
			selections = append(selections, selection)
		}
	}
	sort.Slice(selections, func(i, j int) bool {
		if selections[i].ActivityHash != selections[j].ActivityHash {
			return selections[i].ActivityHash < selections[j].ActivityHash
		}
		return selections[i].ActivityType < selections[j].ActivityType
	})
	for _, selection := range selections {
		definition := activityDefinitions[selection]
		t.Run(fmt.Sprintf("registered/%s/%08x/%08x", definition.Catalog, selection.ActivityHash, selection.ActivityType), func(t *testing.T) {
			check(t, definition)
		})
	}

	// These authored factories remain deliberately unregistered pending native
	// acceptance; their policy must still address the scenes they actually emit.
	for _, definition := range []activityDefinition{
		fallenSaberDefinition(),
		echoChamberDefinition(),
		blightedChaliceDefinition(335, 36),
	} {
		t.Run("factory/"+definition.Catalog, func(t *testing.T) {
			check(t, definition)
		})
	}
	for _, spec := range specs {
		if !checked[spec.Catalog] {
			t.Errorf("no checkpoint factory checked for authored strike %s", spec.Catalog)
		}
	}
}

func authoredStrikeSpecsForBindingTests() []authoredStrikeSpec {
	return []authoredStrikeSpec{
		willOfCrotaSpec(),
		wintersRunSpec(),
		wintersRunTakenSpec(),
		nexusSpec(),
		summoningPitsSpec(),
		shadowThiefSpec(),
		blightedChaliceSpec(),
		cerberusSpec(),
		cerberusTakenSpec(),
		dustPalaceSpec(),
		dustPalaceTakenPolicy().spec(),
		ordinaryUndyingMindPolicy().spec(),
		takenUndyingMindPolicy(false).spec(),
		sunlessCellSpec(),
		shieldBrothersSpec(),
		fallenSaberSpec(),
		echoChamberSpec(),
	}
}
