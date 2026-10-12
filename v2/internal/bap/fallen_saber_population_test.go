package bap

import "testing"

func TestFallenSaberPopulationBindingsAndBossPhasePreserveAllocation(t *testing.T) {
	for name := range fallenSaberPopulations {
		commands, err := fallenSaberPopulationCommands(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("fallen-saber"); err != nil {
				t.Fatal(err)
			}
			if _, err := command.State.record(false); err != nil {
				t.Fatal(err)
			}
		}
	}
	core := selectedAccountCore{}
	actorKey := StorySensorKey{saberArena, 2, 56}
	for phase := int32(0); phase <= 2; phase++ {
		commands, err := fallenSaberBossCommands(phase, phase == 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			key, err := command.sensorKey("fallen-saber")
			if err != nil {
				t.Fatal(err)
			}
			state := command.State
			if command.ActorArguments != nil {
				state, err = core.actorNamedArgumentState(key, command.ActorArguments)
				if err != nil {
					t.Fatal(err)
				}
			}
			if squad, ok := state.(SquadSensorState); ok && (*squad.DesiredMemberCounts)[0] != 0 {
				t.Fatal("SABER acquired both dynamic and fixed allocation demand")
			}
			if _, _, err := core.applyMissionSensorCommand(key, state, command.Restart, uint32(phase+1)); err != nil {
				t.Fatal(err)
			}
		}
		actor := core.MissionAuthority[actorKey].(ActorSensorState)
		if !actor.Enabled || *actor.Generation != 1 || len(actor.Route.Arguments) != 1 || actor.Route.Arguments[0].Values[0] != float32(phase) {
			t.Fatalf("phase%d reallocated the boss or omitted native phase: %+v", phase, actor)
		}
	}
}
