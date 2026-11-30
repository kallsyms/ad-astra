package bap

import "testing"

// Independent installed activity rows in activity-matrix.json distinguish
// launch identities even when they use the same authored scenario.
func TestMoonMarsSameScenarioAliasesRetainLaunchAndCheckpointIdentity(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		node       int16
		level      uint8
		catalog    string
		checkpoint string
	}{
		{80, 42, "dust-palace", "palace"},
		{81, 42, "cerberus-vae-iii", "trenchworks"},
		{82, 42, "undying-mind", "lower"},
		{83, 42, "summoning-pits", "gatehouse"},
		{84, 42, "shadow-thief", "warrens"},
		{87, 42, "blighted-chalice", "pits"},
		{284, 36, "shadow-thief", "warrens"},
		{301, 20, "dust-palace", "palace"},
		{302, 20, "cerberus-vae-iii", "trenchworks"},
		{304, 10, "summoning-pits", "gatehouse"},
		{305, 20, "shadow-thief", "warrens"},
		{310, 20, "dust-palace", "palace"},
		{311, 20, "cerberus-vae-iii", "trenchworks"},
		{312, 20, "undying-mind", "lower"},
		{313, 20, "summoning-pits", "gatehouse"},
		{314, 20, "shadow-thief", "warrens"},
		{325, 41, "undying-mind-taken", "lower"},
		{326, 41, "shadow-thief", "warrens"},
		{327, 41, "blighted-chalice", "pits"},
		{335, 36, "blighted-chalice", "pits"},
		{336, 40, "blighted-chalice", "pits"},
	} {
		installed := installedStrikeActivities[trial.node]
		definition, ok := activityDefinitions[installed.Selection]
		if !ok || definition.Catalog != trial.catalog || definition.MissionLevel != trial.level {
			t.Fatalf("node %d has missing or incorrect scenario/level", trial.node)
		}
		session := &Session{id: "moon-mars-variant"}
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
