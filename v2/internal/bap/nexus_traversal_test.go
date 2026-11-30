package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestNexusTraversalClearSurvivesReloadAndCompletionRetiresCave(t *testing.T) {
	t.Parallel()
	cleared := map[string]any{"optional:sq_floor2_fallen05": true, "optional:sq_ruins_ledge01": true}
	for _, effect := range []string{"nexus_engineering_clear", "nexus_guards"} {
		commands, err := nexusEffects(game.Command{Type: "encounter.activate", Objective: effect}, map[string]any{"clearedApproachGroups": cleared})
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family != 1 || command.Registry != nexusUpperRegistry && command.Registry != nexusEntranceRegistry {
				continue
			}
			state := command.State.(SquadSensorState)
			for _, count := range *state.DesiredMemberCounts {
				if (cleared["optional:"+command.Name] == true) != (count == 0) {
					t.Fatal("reload resurrected cleared traversal or removed an unfinished cohort", command.Name)
				}
			}
		}
	}
	commands, err := nexusPopulation("nexus_finished")
	if err != nil {
		t.Fatal(err)
	}
	retired := 0
	for _, command := range commands {
		if command.Registry != nexusEntranceRegistry || command.Family != 1 {
			continue
		}
		state := command.State.(SquadSensorState)
		if !command.Restart || state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 0 {
			t.Fatal("completion left optional cave demand alive", command.Name)
		}
		retired++
	}
	if retired != 4 {
		t.Fatal("completion did not retire the source cave cohorts", retired)
	}
}

func TestNexusTraversalRemainsScopedToInstalledNexusAliases(t *testing.T) {
	t.Parallel()
	for selection, definition := range activityDefinitions {
		gameDefinition, exists := definition.gameDefinition()
		if !exists {
			continue
		}
		hasUpper := false
		for _, capability := range gameDefinition.Commands {
			for _, name := range capability.Names {
				if capability.Type == "encounter.activate" && name == "nexus_engineering_clear" {
					hasUpper = true
				}
			}
		}
		if definition.Catalog != "nexus" {
			if hasUpper {
				t.Fatal("foreign or alternate population script gained Nexus traversal", definition.Kind, selection)
			}
			continue
		}
		if !hasUpper || definition.Adapter == nil || definition.Adapter.inventorySpec == nil {
			t.Fatal("installed Nexus alias lost its traversal adapter", selection)
		}
		node := definition.Global.ActivityIndex
		if node != 306 && node != 85 && node != 315 {
			t.Fatal("unqualified Nexus mode gained traversal policy", node)
		}
		spec := definition.Adapter.inventorySpec
		for _, sceneIndex := range []int32{nexusEngineeringScene, nexusRuinsScene} {
			scene, err := destinationPackageScene(definition.Catalog, sceneIndex)
			if err != nil {
				t.Fatal(err)
			}
			annotations, _, err := spec.Initialize(scene)
			if err != nil {
				t.Fatal(err)
			}
			registry := "97438d09"
			if sceneIndex == nexusRuinsScene {
				registry = "9cf47ad5"
			}
			initialized := false
			for _, annotation := range annotations {
				if annotation.Registry == registry && annotation.Family == 3 && annotation.State.AIObjective != nil {
					initialized = true
				}
			}
			if !initialized {
				t.Fatal("cold Nexus scene omitted traversal AI initialization", node, sceneIndex)
			}
		}
	}
}
