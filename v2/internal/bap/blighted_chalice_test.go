package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestBlightedChaliceProjectionResolvesAgainstInstalledControllers(t *testing.T) {
	t.Parallel()
	spec := blightedChaliceSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, definition := range spec.Scenes {
		scene, err := destinationPackageScene(spec.Catalog, definition.Index)
		if err != nil {
			t.Fatal(err)
		}
		scene, err = spec.SceneGlobals(scene)
		if err != nil {
			t.Fatal(err)
		}
		annotations, commands, err := spec.Initialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			t.Fatalf("scene %s: %v", definition.ID, err)
		}
	}
	for _, capability := range spec.Definition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := spec.Effects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey(spec.Catalog); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
				if command.State != nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatalf("%s/%s: %v", name, command.Name, err)
					}
				}
			}
		}
	}
}
