package bap

import "testing"

func TestDreadnaughtAliasesRetainLevelAndLaunchMetadata(t *testing.T) {
	for _, trial := range []struct {
		node       int16
		level      uint8
		checkpoint string
		definition activityDefinition
	}{
		{73, 42, "asylum", sunlessCellOrdinaryDefinition(73, 42)},
		{281, 36, "asylum", sunlessCellOrdinaryDefinition(281, 36)},
		{320, 41, "asylum", sunlessCellOrdinaryDefinition(320, 41)},
		{288, 36, "asylum", sunlessCellDefinition()},
		{290, 40, "asylum", sunlessCellLevel40Definition()},
		{289, 42, "asylum", sunlessCellSwordQuestDefinition()},
		{74, 42, "narthex", shieldBrothersOrdinaryDefinition(74, 42)},
		{282, 36, "narthex", shieldBrothersOrdinaryDefinition(282, 36)},
		{321, 41, "narthex", shieldBrothersOrdinaryDefinition(321, 41)},
		{291, 36, "narthex", shieldBrothersDefinition()},
		{293, 40, "narthex", shieldBrothersLevel40Definition()},
		{292, 42, "narthex", shieldBrothersShotgunQuestDefinition()},
	} {
		installed := installedStrikeActivities[trial.node]
		definitions := map[DirectorSelection]activityDefinition{}
		if err := registerInstalledStrike(definitions, trial.node, trial.definition); err != nil {
			t.Fatal(err)
		}
		definition := definitions[installed.Selection]
		previous, existed := activityDefinitions[installed.Selection]
		activityDefinitions[installed.Selection] = definition
		t.Cleanup(func() {
			if existed {
				activityDefinitions[installed.Selection] = previous
			} else {
				delete(activityDefinitions, installed.Selection)
			}
		})
		session := &Session{id: "dreadnaught-variant"}
		if err := session.selectMissionInstance(t.Context(), true, 1, installed.Selection); err != nil {
			t.Fatal(err)
		}
		instance := session.missionInstance()
		if instance.game.Snapshot().ActivityHash != installed.Selection.ActivityHash {
			t.Fatalf("node %d borrowed another activity hash", trial.node)
		}
		completion, ok := instance.completionPolicy()
		if !ok || completion.activity != uint16(trial.node) || completion.statusValue != uint32(trial.level) {
			t.Fatalf("node %d has completion policy %+v", trial.node, completion)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installed.Selection,
			Role: SelectedAccountPrimaryStream, Definition: definition.Global}
		if err := definition.Checkpoints.Reset(core, trial.checkpoint); err != nil {
			t.Fatalf("node %d retry: %v", trial.node, err)
		}
		if core.Selection != installed.Selection || core.Definition.ActivityIndex != trial.node {
			t.Fatalf("node %d retry changed launch identity", trial.node)
		}
		if _, err := definition.Checkpoints.Generate(trial.checkpoint); err != nil {
			t.Fatalf("node %d generated retry: %v", trial.node, err)
		}
	}
}

// Resolve policy through the adapter's real native Current identities. Labels
// such as "cell" or "brothers" are objective names, not checkpoint scene IDs.
func TestDreadnaughtCheckpointsResolveLiveAdapterScenes(t *testing.T) {
	for _, trial := range []struct {
		name       string
		definition activityDefinition
		spec       authoredStrikeSpec
		phases     map[int32][]string
	}{
		{"sunless", sunlessCellDefinition(), sunlessCellSpec(), map[int32][]string{
			136: {"runes", "defense", "travel"},
			24:  {"cell_intro", "darkblade"},
		}},
		{"shield", shieldBrothersDefinition(), shieldBrothersSpec(), map[int32][]string{
			96: {"tank", "travel"},
			80: {"arena", "scan", "melee", "intermission_1", "mortar", "intermission_2", "joint"},
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			scenes, err := trial.spec.resolve()
			if err != nil {
				t.Fatal(err)
			}
			for current, phases := range trial.phases {
				scene, exists := scenes[current]
				if !exists {
					t.Fatalf("Current%d has no live adapter scene", current)
				}
				for _, phase := range phases {
					if !trial.definition.Checkpoints.supports(scene.ID, phase) {
						t.Fatalf("live scene %s/%s rejects checkpoint", scene.ID, phase)
					}
					definition, err := checkpointDefinitionFor(trial.definition, scene.ID, phase)
					if err != nil {
						t.Fatal(err)
					}
					if definition.Scene.Index != current {
						t.Fatalf("checkpoint restored Current%d, want%d", definition.Scene.Index, current)
					}
					body, err := trial.definition.Checkpoints.Generate(scene.ID)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := definition.lifecycle(body, true); err != nil {
						t.Fatal(err)
					}
				}
			}
			for _, alias := range []string{"cell", "tank", "brothers"} {
				if _, exists := trial.definition.Checkpoints.Scenes[alias]; exists {
					t.Fatalf("objective alias %q remains a checkpoint scene", alias)
				}
			}
		})
	}
}
