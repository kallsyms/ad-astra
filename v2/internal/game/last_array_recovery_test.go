package game_test

import "testing"

func TestLastArrayRecoveryExhaustionAndReconnectEarnNoPickups(t *testing.T) {
	trial := newLastArrayPickupTrial(t)
	trial.pickup(31, nil)
	trial.pickup(32, nil)
	if trial.run.Snapshot().State["recoveryQuota"] != float64(3) {
		t.Fatal("pickups changed the current occurrence's total quota")
	}
	trial.send("strike.squad", map[string]any{"name": "recovery_vandals", "authorityGeneration": 1,
		"generation": 1, "quota": []int{3}, "consumedByTemplate": []int{3}})
	state := trial.run.Snapshot().State
	if state["recoveredGhosts"] != float64(2) || state["phase"] != "recover_ghosts" || state["recoveryExhausted"] != true {
		t.Fatal("quota exhaustion earned a pickup or silently restarted supply", state)
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "skywatch"})
	state = trial.run.Snapshot().State
	if state["recoveryExhausted"] != true || state["recoveryQuota"] != float64(3) || state["recoveredGhosts"] != float64(2) {
		t.Fatal("reconnect replaced the exhausted occurrence or lost pickups", state)
	}
	for _, command := range trial.run.Snapshot().Pending {
		if command.Objective == "recover_ghosts_retry" {
			t.Fatal("ordinary observation replacement replenished supply")
		}
	}
	trial.pickup(31, nil)
	trial.pickup(33, nil) // An actual remaining dropped Ghost can still be collected.
	if state := trial.run.Snapshot().State; state["recoveredGhosts"] != float64(3) || state["phase"] != "station" {
		t.Fatal("exhausted supply disabled a genuine pending drop", state)
	}
}

func TestLastArrayOnlyCurrentInterruptedRespawnRestartsRemainingSupply(t *testing.T) {
	trial := newLastArrayPickupTrial(t)
	trial.pickup(31, nil)
	trial.pickup(32, nil)
	trial.send("player.respawned", nil)
	if trial.run.Snapshot().State["recoveryQuota"] != float64(3) {
		t.Fatal("uninterrupted respawn reset supply")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("player.respawned", map[string]any{"scene": "array"})
	if trial.run.Snapshot().State["interrupted"] != true {
		t.Fatal("foreign-scene respawn resumed recovery")
	}
	before := len(trial.run.Snapshot().Pending)
	trial.send("player.respawned", nil)
	state := trial.run.Snapshot().State
	if state["interrupted"] != false || state["recoveryQuota"] != float64(1) || state["recoveredGhosts"] != float64(2) {
		t.Fatal("owned personal respawn failed to preserve earned pickups and remaining demand", state)
	}
	restarts := 0
	for _, command := range trial.run.Snapshot().Pending[before:] {
		if command.Objective == "recover_ghosts_retry" {
			restarts++
		}
	}
	trial.send("player.respawned", nil)
	if restarts != 1 || trial.run.Snapshot().State["recoveryQuota"] != float64(1) {
		t.Fatal("personal respawn did not request exactly one finite occurrence")
	}
	trial.pickup(31, nil)
	if trial.run.Snapshot().State["recoveredGhosts"] != float64(2) {
		t.Fatal("personal respawn lost durable pickup serial deduplication")
	}
}
