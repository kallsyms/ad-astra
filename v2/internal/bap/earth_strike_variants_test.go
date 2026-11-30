package bap

import "testing"

// Levels are independently corroborated by earth-variant-descriptions.json;
// activity-matrix.json supplies the installed identities and scenario joins.
func TestEarthSameScenarioAliasesRetainLaunchAndCheckpointIdentity(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		node       int16
		level      uint8
		catalog    string
		checkpoint string
	}{
		{78, 42, "devils-lair", "refinery"},
		{308, 20, "devils-lair", "lair"},
		{79, 42, "will-of-crota", "terrestrial"},
		{279, 36, "will-of-crota", "jovian"},
		{300, 16, "will-of-crota", "terrestrial"},
		{309, 20, "will-of-crota", "jovian"},
		{318, 41, "will-of-crota", "jovian"},
	} {
		installed := installedStrikeActivities[trial.node]
		definition, ok := activityDefinitions[installed.Selection]
		if !ok || definition.Catalog != trial.catalog || definition.MissionLevel != trial.level {
			t.Fatalf("node %d has missing or incorrect scenario/level", trial.node)
		}
		session := &Session{id: "earth-variant"}
		if err := session.selectMissionInstance(t.Context(), true, 1, installed.Selection); err != nil {
			t.Fatalf("node %d admission: %v", trial.node, err)
		}
		instance := session.missionInstance()
		if instance.game.Snapshot().ActivityHash != installed.Selection.ActivityHash {
			t.Fatalf("node %d borrowed another activity hash", trial.node)
		}
		completion, ok := instance.completionPolicy()
		if !ok || completion.activity != uint16(trial.node) || completion.statusValue != uint32(trial.level) {
			t.Fatalf("node %d has incorrect completion metadata %+v", trial.node, completion)
		}
		core := &selectedAccountCore{Catalog: trial.catalog, Selection: installed.Selection,
			Role: SelectedAccountPrimaryStream, Definition: definition.Global}
		if err := definition.Checkpoints.Reset(core, trial.checkpoint); err != nil {
			t.Fatalf("node %d checkpoint reset: %v", trial.node, err)
		}
		if core.Selection != installed.Selection || core.Definition.ActivityIndex != trial.node {
			t.Fatalf("node %d checkpoint changed launch identity", trial.node)
		}
		if _, err := definition.Checkpoints.Generate(trial.checkpoint); err != nil {
			t.Fatalf("node %d checkpoint projection: %v", trial.node, err)
		}
	}
}
