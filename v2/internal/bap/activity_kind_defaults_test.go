package bap

import "testing"

func TestKindDefaultDoesNotSelectStrikeAlias(t *testing.T) {
	for range 20 {
		selection, definition, found := activityCatalogEntryByKind("devils-lair")
		if !found || selection != devilsLairActivity || definition.MissionLevel != 8 {
			t.Fatalf("ordinary default drifted to %+v level%d", selection, definition.MissionLevel)
		}
	}
	// A bound launch remains authoritative even when its kind has a different
	// ordinary default. The alias's level and reset selection must survive.
	selection := installedStrikeActivities[308].Selection
	definition := activityDefinitions[selection]
	activity := &activityInstance{kind: "devils-lair", selection: selection, policy: &definition}
	completion, found := activity.completionPolicy()
	if !found || completion.activity != 308 || completion.statusValue != 20 {
		t.Fatalf("bound playlist lost its policy: %+v", completion)
	}
}

func TestKindLookupRejectsAmbiguousUnlistedVariants(t *testing.T) {
	const kind = "test-ambiguous-activity"
	first := DirectorSelection{ActivityHash: 0x10000001, ActivityType: 0x10000001}
	second := DirectorSelection{ActivityHash: 0x10000002, ActivityType: 0x10000001}
	for _, selection := range []DirectorSelection{first, second} {
		if _, exists := activityDefinitions[selection]; exists {
			t.Fatal("test selection already exists")
		}
		activityDefinitions[selection] = activityDefinition{Kind: kind}
		t.Cleanup(func() { delete(activityDefinitions, selection) })
	}
	if _, found := activityDefinitionByKind(kind); found {
		t.Fatal("kind-only lookup chose an arbitrary variant")
	}
}
