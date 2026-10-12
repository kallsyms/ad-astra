package bap

import (
	"fmt"
	"testing"
)

func TestVenusAliasesRetainLaunchCompletionAndRetryIdentity(t *testing.T) {
	// The exact nodes and levels are independent manifest joins in the tracked
	// activity matrix. A shared scenario cannot borrow the ordinary node's
	// completion policy or change an alias during an in-run wipe recovery.
	for _, trial := range []struct {
		node       int16
		level      uint8
		checkpoint string
		definition activityDefinition
	}{
		{306, 14, "engineering", nexusDefinition()},
		{85, 42, "engineering", nexusActivityDefinition(85, 42)},
		{315, 20, "engineering", nexusActivityDefinition(315, 20)},
		{307, 14, "dock", wintersRunDefinition()},
		{86, 42, "dock", wintersRunActivityDefinition(86, 42)},
		{316, 20, "dock", wintersRunActivityDefinition(316, 20)},
		{294, 36, "campus", echoChamberDefinition()},
		{89, 42, "campus", echoChamberActivityDefinition(89, 42)},
		{283, 36, "campus", echoChamberActivityDefinition(283, 36)},
		{322, 41, "campus", echoChamberActivityDefinition(322, 41)},
	} {
		t.Run(fmt.Sprint(trial.node), func(t *testing.T) {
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
			session := &Session{id: "venus-variant"}
			if err := session.selectMissionInstance(t.Context(), true, 1, installed.Selection); err != nil {
				t.Fatal(err)
			}
			instance := session.missionInstance()
			if instance.game.Snapshot().ActivityHash != installed.Selection.ActivityHash {
				t.Fatal("mission borrowed a different Director hash")
			}
			completion, ok := instance.completionPolicy()
			if !ok || completion.activity != uint16(trial.node) || completion.statusValue != uint32(trial.level) {
				t.Fatalf("completion policy %+v does not match node %d level %d", completion, trial.node, trial.level)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installed.Selection,
				Role: SelectedAccountPrimaryStream, Definition: definition.Global}
			if err := definition.Checkpoints.Reset(core, trial.checkpoint); err != nil {
				t.Fatal(err)
			}
			if core.Selection != installed.Selection || core.Definition.ActivityIndex != trial.node {
				t.Fatal("in-run retry changed the admitted alias")
			}
			if _, err := definition.Checkpoints.Generate(trial.checkpoint); err != nil {
				t.Fatal(err)
			}
		})
	}
}
