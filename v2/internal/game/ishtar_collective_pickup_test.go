package game_test

import "testing"

func ishtarPickup(trial *ishtarTrial, changes map[string]any) {
	trial.t.Helper()
	data := map[string]any{"name": "core_pickup", "trusted": true, "target": uint32(0x8c52c41d),
		"serial": uint32(0x534ddbcc), "mapBubble": 10,
		"position": []float64{-223.124755859375, -704.749755859375, 16.233062744140625}}
	for name, value := range changes {
		data[name] = value
	}
	trial.send("strike.pickup", data)
}

func ishtarCollectCoreTrial(t *testing.T) *ishtarTrial {
	t.Helper()
	trial := newIshtarTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	trial.clearCyclops()
	return trial
}

func TestIshtarCollectiveOwnedCorePickupReleasesTravelOnce(t *testing.T) {
	trial := ishtarCollectCoreTrial(t)
	before := len(trial.run.Snapshot().Pending)
	ishtarPickup(trial, nil)
	state := trial.run.Snapshot().State
	if state["coreRecovered"] != true || state["corePickupSerial"] != float64(0x534ddbcc) ||
		state["phase"] != "campus" || state["completed"] == true {
		t.Fatal("actual owned core pickup did not release Campus travel", state)
	}
	disabled, objective := false, false
	for _, command := range trial.run.Snapshot().Pending[before:] {
		disabled = disabled || command.Type == "encounter.activate" && command.Objective == "campus"
		objective = objective || command.Type == "objective.activate" && command.Objective == "campus"
		if command.Type == "activity.complete" || command.Objective == "clear_site" {
			t.Fatal("pickup skipped actual Campus entry", command)
		}
	}
	if !disabled || !objective {
		t.Fatal("recovery did not disable the drop and present Campus travel")
	}
	before = len(trial.run.Snapshot().Pending)
	ishtarPickup(trial, nil)
	ishtarPickup(trial, map[string]any{"serial": uint32(0x534ddbcd)})
	if len(trial.run.Snapshot().Pending) != before {
		t.Fatal("duplicate or later pickup released another phase")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	if trial.run.Snapshot().State["corePickupSerial"] != float64(0x534ddbcc) {
		t.Fatal("reentry lost the earned pickup identity")
	}
	before = len(trial.run.Snapshot().Pending)
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	for _, command := range trial.run.Snapshot().Pending[before:] {
		if command.Type == "encounter.activate" && command.Objective == "clear_site" {
			return
		}
	}
	t.Fatal("actual Campus entry did not release the Fallen clear")
}

func TestIshtarCollectiveCorePickupRejectsUntrustedAndWrongScope(t *testing.T) {
	for _, test := range []struct {
		name    string
		changes map[string]any
	}{
		{"untrusted", map[string]any{"trusted": false}},
		{"foreign_controller", map[string]any{"name": "ghost_pickup"}},
		{"other_drop_target", map[string]any{"target": uint32(0xda728072)}},
		{"wrong_map", map[string]any{"mapBubble": 0}},
		{"wrong_scene", map[string]any{"scene": "campus"}},
		{"stale_scene_epoch", map[string]any{"epoch": -1}},
		{"stale_observation_epoch", map[string]any{"observationEpoch": -1}},
		{"zero_serial", map[string]any{"serial": 0}},
		{"fractional_serial", map[string]any{"serial": 1.5}},
		{"oversized_serial", map[string]any{"serial": uint64(0x100000000)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := ishtarCollectCoreTrial(t)
			ishtarPickup(trial, test.changes)
			state := trial.run.Snapshot().State
			if state["coreRecovered"] != false || state["phase"] != "collect_core" {
				t.Fatal("unqualified pickup advanced core recovery", state)
			}
		})
	}
}

func TestIshtarCollectiveCorePickupWaitsForCyclopsAndFreshReadiness(t *testing.T) {
	trial := newIshtarTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	ishtarPickup(trial, nil)
	if trial.run.Snapshot().State["coreRecovered"] != false {
		t.Fatal("pickup bypassed the required Cyclops")
	}
	trial.clearCyclops()
	trial.send("strike.observation.restarted", nil)
	ishtarPickup(trial, nil)
	if trial.run.Snapshot().State["coreRecovered"] != false {
		t.Fatal("pickup borrowed readiness from an old observation")
	}
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	ishtarPickup(trial, nil)
	if trial.run.Snapshot().State["coreRecovered"] != true {
		t.Fatal("fresh owned pickup failed after current readiness")
	}
}
