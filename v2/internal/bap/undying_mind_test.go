package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestUndyingMindVariantBindingsAndEffects(t *testing.T) {
	t.Parallel()
	for _, policy := range []undyingMindPolicy{ordinaryUndyingMindPolicy(), takenUndyingMindPolicy(false), takenUndyingMindPolicy(true)} {
		t.Run(policy.catalog, func(t *testing.T) {
			spec := policy.spec()
			if _, err := spec.resolve(); err != nil {
				t.Fatal(err)
			}
			for _, capability := range spec.Definition().Commands {
				if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
					continue
				}
				for _, name := range capability.Names {
					if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
						continue
					}
					commands, err := policy.effects(game.Command{Type: capability.Type, Objective: name}, nil)
					if err != nil {
						t.Fatalf("%s/%s: %v", capability.Type, name, err)
					}
					for _, command := range commands {
						if _, err := command.sensorKey(policy.catalog); err != nil {
							t.Fatalf("%s/%s: %v", name, command.Name, err)
						}
						if command.DeviceTargets != nil {
							continue
						}
						if _, err := command.State.record(false); err != nil {
							t.Fatalf("%s/%s: %v", name, command.Name, err)
						}
					}
				}
			}
			for _, name := range []string{"lower", "upper", "boss-room"} {
				node, level := int16(303), uint8(20)
				if policy.taken {
					node, level = 297, 40
				}
				if _, err := policy.definition(node, level).Checkpoints.Generate(name); err != nil {
					t.Fatalf("checkpoint %s: %v", name, err)
				}
			}
		})
	}
}

func TestUndyingMindFixedActorsKeepZeroDynamicDemand(t *testing.T) {
	t.Parallel()
	for _, policy := range []undyingMindPolicy{ordinaryUndyingMindPolicy(), takenUndyingMindPolicy(false)} {
		for _, actor := range policy.fixedActors() {
			commands, err := policy.fixedActorCommands(actor.ID)
			if err != nil {
				t.Fatal(err)
			}
			live := 0
			for _, command := range commands {
				switch state := command.State.(type) {
				case ActorSensorState:
					if state.Enabled {
						live++
					}
				case SquadSensorState:
					if state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 0 {
						t.Fatal("fixed actor also requested a dynamic member", actor.ID)
					}
				}
			}
			if live != 1 {
				t.Fatal("fixed actor has duplicate or missing enabled controller", actor.ID, live)
			}
		}
	}
}

func TestUndyingMindDoorMotionAndTakenWaypointIndices(t *testing.T) {
	t.Parallel()
	initial := undyingMindDoorInitial(0x66dc83e1, "o_door_hypogeum", false).State.(ObjectInitialState)
	opened, err := initial.withDeviceChannelTargets(objectDeviceMotion(0x66dc83e1, "o_door_hypogeum", true).DeviceTargets)
	if err != nil {
		t.Fatal(err)
	}
	fields := opened.Arguments[0].Fields
	if !opened.Enabled || fields.Channel0Target != 1 || fields.Channel0Revision != 1 ||
		fields.Channel2Target != 1 || fields.Channel2Revision != 2 {
		t.Fatal("door open did not retain allocation and move physical channel", opened)
	}
	// Independent paired scoped/activity-point rows in config80d0b993.
	policy := takenUndyingMindPolicy(false)
	for name, index := range map[string]int16{"lower": 72, "upper": 67, "upper-polyps": 51, "upper-necro": 53, "cyclops": 56, "hypogeum": 63, "boss": 65} {
		if point := policy.waypoint(name); point.Target.Index != index || point.Target.Registry != 0x0423ef61 {
			t.Fatal("Taken marker reused the original registry/index", name, point)
		}
	}
}
