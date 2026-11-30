package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDustPalaceAuthoredProjectionAndCheckpoints(t *testing.T) {
	t.Parallel()
	spec := dustPalaceSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range game.DustPalaceDefinition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := dustPalaceEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey("dust-palace"); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
				if command.PlayerTokens != nil || command.DeviceTargets != nil {
					continue
				}
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
			}
		}
	}
	definition := dustPalaceDefinition()
	for name := range definition.Checkpoints.Scenes {
		if _, err := definition.Checkpoints.Generate(name); err != nil {
			t.Fatalf("%s checkpoint: %v", name, err)
		}
	}
}

func TestDustPalaceFlayersHaveSeparateFixedAuthority(t *testing.T) {
	t.Parallel()
	commands, err := dustPalaceBosses()
	if err != nil {
		t.Fatal(err)
	}
	actors := map[string]bool{}
	squads := 0
	for _, command := range commands {
		switch state := command.State.(type) {
		case ActorSensorState:
			if !state.Enabled || actors[command.Name] {
				t.Fatal("duplicate or disabled fixed Flayer", command.Name)
			}
			actors[command.Name] = true
		case SquadSensorState:
			squads++
			if state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != 0 {
				t.Fatal("Flayer squad requested a dynamic duplicate")
			}
		}
	}
	if len(actors) != 3 || squads != 3 {
		t.Fatal("three independent Flayers required", actors, squads)
	}
}
