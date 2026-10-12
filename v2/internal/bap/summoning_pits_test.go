package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSummoningPitsAuthoredProjectionAndCheckpoint(t *testing.T) {
	spec := summoningPitsSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range game.SummoningPitsDefinition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := summoningPitsEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey("summoning-pits"); err != nil {
					t.Fatalf("%s: %v", name, err)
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
	definition := summoningPitsDefinition()
	for name := range definition.Checkpoints.Scenes {
		if _, err := definition.Checkpoints.Generate(name); err != nil {
			t.Fatalf("checkpoint %s: %v", name, err)
		}
	}
	commands, err := summoningPitsBoss()
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 2 || (*commands[0].State.(SquadSensorState).DesiredMemberCounts)[0] != 0 || !commands[1].State.(ActorSensorState).Enabled {
		t.Fatal("Phogoth must have one fixed actor, with no dynamic duplicate")
	}
}

func TestSummoningPitsGateReentryDoesNotResurrectEarnedClears(t *testing.T) {
	commands, err := summoningPitsRestoreGate(1, map[string]any{
		"clearedGroups": map[string]any{"sq_wave_right01": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, command := range commands {
		if command.Family != 1 {
			continue
		}
		seen[command.Name] = true
		demand := command.State.(SquadSensorState)
		active := command.Name == "sq_wave_right_sustain01"
		for _, count := range *demand.DesiredMemberCounts {
			if (count > 0) != active {
				t.Fatalf("reentry demand %s=%v, active=%v", command.Name, *demand.DesiredMemberCounts, active)
			}
		}
		if command.Restart != active {
			t.Fatalf("earned/other wave cohort generation changed: %s restart=%v", command.Name, command.Restart)
		}
	}
	if len(seen) != 8 || !seen["sq_wave_right_sustain01"] {
		t.Fatal("restoration omitted authored wave controllers", seen)
	}
}

func TestSummoningPitsEarnedGateMovesPhysicalChannelAndRetainsActivation(t *testing.T) {
	scene, err := destinationPackageScene("summoning-pits", 96)
	if err != nil {
		t.Fatal(err)
	}
	_, initial, err := summoningPitsInitial(scene)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{summoningPitsGate, 4, 4}
	core := &selectedAccountCore{Catalog: "summoning-pits", MissionAuthority: map[StorySensorKey]missionSensorState{}}
	for _, command := range initial {
		if command.Name == "o_door_dummy" {
			core.MissionAuthority[key] = command.State
		}
	}
	commands, err := summoningPitsEffects(game.Command{Type: "encounter.activate", Objective: "gate-open"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name != "o_door_dummy" {
			continue
		}
		state, err := core.deviceTargetState(key, command.DeviceTargets)
		if err != nil {
			t.Fatal(err)
		}
		object := state.(ObjectInitialState)
		fields := object.Arguments[0].Fields
		// Native 005ba408 routes channel2 to physical005e4840; channel0
		// controls activation. Changing only activation left the real gate shut.
		if !object.Enabled || fields.Channel0Target != 1 || fields.Channel0Revision != 1 ||
			fields.Channel2Target != 1 || fields.Channel2Revision != 2 {
			t.Fatal("earned gate failed to move its retained physical device", fields)
		}
		return
	}
	t.Fatal("earned gate omitted its named map device")
}
