package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCerberusAuthoredProjectionAndCheckpoints(t *testing.T) {
	t.Parallel()
	spec := cerberusSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range game.CerberusVaeIIIDefinition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := cerberusEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				catalog := "cerberus-vae-iii"
				if command.Role == 2 {
					catalog = "mars_world"
				}
				if _, err := command.sensorKey(catalog); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
				if command.PlayerTokens == nil && command.DeviceTargets == nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatalf("%s/%s: %v", name, command.Name, err)
					}
				}
			}
		}
	}
	definition := cerberusVaeIIIDefinition()
	for name := range definition.Checkpoints.Scenes {
		if _, err := definition.Checkpoints.Generate(name); err != nil {
			t.Fatalf("%s checkpoint: %v", name, err)
		}
	}
}

func TestCerberusGuardRestorationDoesNotResurrectEarnedDeaths(t *testing.T) {
	t.Parallel()
	commands, err := cerberusEffects(game.Command{Type: "encounter.activate", Objective: "restore-guards"},
		map[string]any{"guardsDead": map[string]any{"guard-1": true, "guard-2": true}})
	if err != nil {
		t.Fatal(err)
	}
	actors := map[string]storySensorCommand{}
	for _, command := range commands {
		if state, ok := command.State.(SquadSensorState); ok {
			if state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 0 {
				t.Fatal("fixed guard acquired duplicate squad demand")
			}
		} else if command.Family == 2 {
			actors[command.Name] = command
		}
	}
	dead := actors[cerberusFixedActors[0].Actor]
	live := actors[cerberusFixedActors[1].Actor]
	if dead.State.(ActorSensorState).Enabled || dead.Restart || !live.State.(ActorSensorState).Enabled || !live.Restart {
		t.Fatal("restoration resurrected cleared guard or failed to restore unfinished guard")
	}
}
