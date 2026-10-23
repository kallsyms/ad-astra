package game_test

import "testing"

func TestDreadPatrolSecondPassRejectsBackwardScoutTime(t *testing.T) {
	trial := newDreadPatrolTrial(t)
	trial.beacon(0)
	trial.scout(1, 100000)
	trial.scout(0, 103700)
	before := trial.run.Snapshot().State
	trial.scout(1, 103699)
	after := trial.run.Snapshot().State
	if before["scoutElapsed"] != after["scoutElapsed"] || after["scoutInside"] != false || after["scoutDeadline"] != float64(0) {
		t.Fatal("backward monitor time earned or restarted occupancy", after)
	}
}
