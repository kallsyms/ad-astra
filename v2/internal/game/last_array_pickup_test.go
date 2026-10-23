package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type lastArrayPickupTrial struct {
	t      *testing.T
	run    *game.Instance
	events int
}

func newLastArrayPickupTrial(t *testing.T) *lastArrayPickupTrial {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.LastArrayDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &lastArrayPickupTrial{t: t, run: run}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "skywatch"})
	trial.send("strike.trigger", map[string]any{"name": "find_ghosts"})
	return trial
}

func (trial *lastArrayPickupTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.events++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.run.Snapshot().State
	for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": trial.events} {
		if _, exists := data[key]; !exists {
			data[key] = value
		}
	}
	if err := trial.run.Dispatch(trial.t.Context(), game.Event{
		ID: fmt.Sprint(trial.events), Type: kind, Data: data,
	}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *lastArrayPickupTrial) pickup(serial int, changes map[string]any) {
	trial.t.Helper()
	data := map[string]any{"name": "ghost_pickup", "trusted": true, "target": uint32(0xda728072),
		"serial": serial, "mapBubble": 0}
	for key, value := range changes {
		data[key] = value
	}
	trial.send("strike.pickup", data)
}

func TestLastArrayPickupRejectsUntrustedWrongTargetAndStaleScope(t *testing.T) {
	for _, test := range []struct {
		name    string
		changes map[string]any
	}{
		{"untrusted", map[string]any{"trusted": false}},
		{"foreign_name", map[string]any{"name": "core_pickup"}},
		{"different_drop_target", map[string]any{"target": uint32(0x8c52c41d)}},
		{"different_map", map[string]any{"mapBubble": 9}},
		{"different_scene", map[string]any{"scene": "array"}},
		{"stale_scene_epoch", map[string]any{"epoch": -1}},
		{"stale_observation_epoch", map[string]any{"observationEpoch": -1}},
		{"zero_serial", map[string]any{"serial": 0}},
		{"fractional_serial", map[string]any{"serial": 1.5}},
		{"oversized_serial", map[string]any{"serial": uint64(0x100000000)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newLastArrayPickupTrial(t)
			trial.pickup(17, test.changes)
			state := trial.run.Snapshot().State
			if state["recoveredGhosts"] != float64(0) || state["phase"] != "recover_ghosts" {
				t.Fatal("unqualified pickup advanced recovery", state)
			}
		})
	}
}

func TestLastArrayThreeDistinctPickupsRetainDedupAcrossObservationRestart(t *testing.T) {
	trial := newLastArrayPickupTrial(t)
	trial.pickup(0x0aefecb1, nil) // The independently captured first pickup serial.
	trial.pickup(0x0aefecb1, nil)
	if trial.run.Snapshot().State["recoveredGhosts"] != float64(1) {
		t.Fatal("duplicate incident earned another Ghost")
	}
	trial.send("strike.observation.restarted", nil)
	trial.pickup(0x0aefecb2, nil)
	if trial.run.Snapshot().State["recoveredGhosts"] != float64(1) {
		t.Fatal("pickup before fresh readiness advanced recovery")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "skywatch"})
	trial.pickup(0x0aefecb1, nil)
	trial.pickup(0x0aefecb2, nil)
	if trial.run.Snapshot().State["recoveredGhosts"] != float64(2) {
		t.Fatal("observation restart lost earned count or serial dedup")
	}
	before := len(trial.run.Snapshot().Pending)
	trial.pickup(0x0aefecb3, nil)
	state := trial.run.Snapshot().State
	if state["recoveredGhosts"] != float64(3) || state["phase"] != "station" || state["completed"] == true {
		t.Fatal("three owned pickups did not release the station objective", state)
	}
	disabled, objective := false, false
	for _, command := range trial.run.Snapshot().Pending[before:] {
		disabled = disabled || command.Type == "encounter.activate" && command.Objective == "ghosts_recovered"
		objective = objective || command.Type == "objective.activate" && command.Objective == "station"
		if command.Type == "encounter.activate" && command.Objective == "station" {
			t.Fatal("pickup started station combat before actual array entry")
		}
	}
	if !disabled || !objective {
		t.Fatal("recovery did not disable drops and present the station objective")
	}
	trial.pickup(0x0aefecb4, nil)
	if trial.run.Snapshot().State["recoveredGhosts"] != float64(3) {
		t.Fatal("later pickup changed the completed recovery count")
	}
	before = len(trial.run.Snapshot().Pending)
	trial.send("strike.scene.ready", map[string]any{"id": "array"})
	for _, command := range trial.run.Snapshot().Pending[before:] {
		if command.Type == "encounter.activate" && command.Objective == "route" {
			return
		}
	}
	t.Fatal("actual array entry did not start the source corridor cohort")
}

func TestLastArrayPickupsStationAndThreeWavesRequireFreshReturnApproach(t *testing.T) {
	trial := newLastArrayPickupTrial(t)
	for serial := 1; serial <= 3; serial++ {
		trial.pickup(serial, nil)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "array"})
	monitor := func(name string) {
		trial.send("last-array.monitor", map[string]any{"name": name, "count": 1,
			"revision": trial.run.Snapshot().State["arrayMonitorRevision"]})
	}
	clear := func(name string, quota []int) {
		t.Helper()
		trial.send("strike.squad", map[string]any{"name": name, "authorityGeneration": 1,
			"generation": 1, "quota": quota, "consumedByTemplate": quota})
	}
	monitor("station")
	clear("sq_fallen_controlentrance01", []int{3, 2})
	clear("sq_fallen_controlentrance_shanks", []int{4})
	clear("sq_fallen_controlentrance_guards", []int{1, 1})
	if trial.run.Snapshot().State["phase"] != "terminal" {
		t.Fatal("station cohort completion did not enable terminal")
	}
	trial.send("strike.trigger", map[string]any{"name": "finish_approach", "serial": 1354288194})
	if trial.run.Snapshot().State["completed"] == true {
		t.Fatal("captured pre-defense console approach bypassed terminal and defense")
	}
	trial.send("strike.interaction", map[string]any{"name": "terminal"})
	if trial.run.Snapshot().State["wave"] != float64(0) {
		t.Fatal("console interaction released Hive before the owned outdoor monitor")
	}
	monitor("assault")
	waves := [][]string{
		{"sq_hive_assault_thrall_first1", "sq_hive_assault_thrall_first2", "sq_hive_assault_heavy01a"},
		{"sq_hive_assault_trooper02a", "sq_hive_assault_trooper02b", "sq_hive_assault_heavy02a"},
		{"sq_hive_assault_trooper03a", "sq_hive_assault_trooper03b", "sq_hive_assault_trooper03c", "sq_hive_assault_heavy03a"},
	}
	for index, wave := range waves {
		if state := trial.run.Snapshot().State; state["phase"] != "defense" || state["wave"] != float64(index+1) {
			t.Fatal("defense wave order changed", index, state)
		}
		for member, name := range wave {
			count := 2
			if index == 0 {
				count = 3
			}
			if member == len(wave)-1 {
				count = 1
			}
			clear(name, []int{count})
		}
	}
	state := trial.run.Snapshot().State
	if state["phase"] != "finish" || state["defenseComplete"] != true || state["completed"] == true {
		t.Fatal("wave completion bypassed a fresh return-console approach", state)
	}
	trial.send("strike.interaction", map[string]any{"name": "finish"})
	trial.send("strike.trigger", map[string]any{"name": "finish_approach", "observationEpoch": -1})
	if trial.run.Snapshot().State["completed"] == true {
		t.Fatal("interaction or stale final approach completed mission")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.trigger", map[string]any{"name": "finish_approach"})
	if trial.run.Snapshot().State["completed"] == true {
		t.Fatal("approach without fresh scene readiness completed mission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "array"})
	// The positive unit stimulus has a new serial; the old9639 fixture is
	// a pre-defense negative, never imported as current earned completion.
	trial.send("strike.trigger", map[string]any{"name": "finish_approach", "serial": 1354288195})
	trial.send("strike.trigger", map[string]any{"name": "finish_approach", "serial": 1354288195})
	trial.send("strike.scene.ready", map[string]any{"id": "array"})
	trial.send("strike.trigger", map[string]any{"name": "finish_approach", "serial": 1354288196})
	completions := 0
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			completions++
		}
	}
	if state := trial.run.Snapshot().State; state["completed"] != true || state["phase"] != "mission_complete" || completions != 1 {
		t.Fatal("fresh final approach did not complete exactly once", state, completions)
	}
}
