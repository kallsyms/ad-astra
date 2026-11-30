package bap

import (
	"testing"
	"time"
)

func TestCrotasOversoulFreshAttackAndOwnedDamageTarget(t *testing.T) {
	t.Parallel()
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{
		crotasEndOversoulKey: ObjectInitialState{Generation: 7, Enabled: true},
	}}
	commands, ok := crotasEndOversoulCommands("finale-oversoul-start")
	if !ok {
		t.Fatal("missing attack")
	}
	var stages missionPublicationStages
	for _, command := range commands {
		key, err := command.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		_, result, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 100)
		if err != nil {
			t.Fatal(err)
		}
		record, err := missionCommandRecord(result.Publication, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := stages.add(key, record); err != nil {
			t.Fatal(err)
		}
	}
	built, err := stages.build()
	if err != nil || len(built) != 2 {
		t.Fatal("fresh creation did not separate disabled/enabled native apply passes", err)
	}
	attack := core.MissionAuthority[crotasEndOversoulKey].(ObjectInitialState)
	if !attack.Enabled || attack.Generation != 8 {
		t.Fatal("attack reused a native generation", attack)
	}
	if attack.Arguments[0].Timer.Timer.RemainingTicks != 100 {
		t.Fatal("ten seconds was not expressed in scene ticks")
	}
	impact, ok := crotasEndOversoulCommands("finale-oversoul-impact")
	if !ok || len(impact) != 2 {
		t.Fatal("missing native damage projection")
	}
	key, err := impact[1].sensorKey("crotas-end")
	if err != nil || key != (StorySensorKey{0xcbf226c5, 24, 40}) {
		t.Fatal("wrong authored damage holder", key, err)
	}
	holder := impact[1].State.(HolderSensorState)
	if _, ok := holder.Targets.(AllPlayerHolderTargets); !ok {
		t.Fatal("impact did not target players")
	}
	clear, _ := crotasEndOversoulCommands("finale-oversoul-clear")
	if clear[0].State.(ObjectInitialState).Enabled || clear[1].State.(HolderSensorState).Targets != nil {
		t.Fatal("cleanup retained attack or damage demand")
	}
}

func TestObjectTimerDelayedPublicationKeepsDeadlineAndRecoveryAge(t *testing.T) {
	t.Parallel()
	started := time.UnixMilli(1700000000000)
	deadline := started.Add(10 * time.Second)
	commands, _ := crotasEndOversoulCommands("finale-oversoul-start")
	initial := commands[2].State.(ObjectInitialState)
	initial.Generation = 8
	record, err := missionCommandRecord(initial, false)
	if err != nil {
		t.Fatal(err)
	}
	stage := missionPublicationStage{objectTimers: []missionObjectTimerPublication{{index: 0, state: initial, deadlineUnixMilli: deadline.UnixMilli()}}}
	for _, trial := range []struct {
		name               string
		delay              time.Duration
		publication        uint32
		elapsed, remaining int32
	}{
		{"delayed initial outbox", 3 * time.Second, 703, 30, 70},
		{"replacement connection", 8 * time.Second, 1000, 80, 20},
		{"already expired outbox", 12 * time.Second, 2000, 100, 0},
	} {
		t.Run(trial.name, func(t *testing.T) {
			records := []orderedInitialSensorRecord{{Key: crotasEndOversoulKey, initialSensorRecord: record}}
			bound, err := stage.bindObjectTimerPublications(records, trial.publication, started.Add(trial.delay))
			if err != nil {
				t.Fatal(err)
			}
			actual := bound[crotasEndOversoulKey].(ObjectInitialState)
			timer := actual.Arguments[0].Timer.Timer
			if timer.SampleTick != int32(trial.publication) || timer.ElapsedTicks != trial.elapsed || timer.RemainingTicks != trial.remaining {
				t.Fatal("publication restarted or mis-sampled timer", timer)
			}
			if actual.Generation != 8 {
				t.Fatal("sampling changed attack identity")
			}
		})
	}
	if initial.Arguments[0].Timer.Timer.ElapsedTicks != 0 || initial.Arguments[0].Timer.Timer.RemainingTicks != 100 {
		t.Fatal("late sampling mutated reusable command or retained snapshot")
	}
}
