package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSummoningPitsGateBossAndResults(t *testing.T) {
	runtime, send := pitsTrial(t)
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want %s", got, want)
		}
	}
	clear := func(name string, generation int) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": generation,
			"authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "pits"})
	send("strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	phase("reach-gate") // An out-of-order arena visit cannot skip the gate.
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.interaction", map[string]any{"name": "wrong-object"})
	phase("deploy-ghost")
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	clear("sq_wave_right01", 3) // A later wave cannot advance the first.
	clear("sq_wave_left01", 3)
	clear("sq_wave_left_sustain01", 2)
	if runtime.Snapshot().State["gateWave"] != float64(1) {
		t.Fatal("stale generation advanced gate wave")
	}
	send("strike.observation.restarted", nil)
	clear("sq_wave_left_sustain01", 3)
	if runtime.Snapshot().State["gateWave"] != float64(2) {
		t.Fatal("observer replacement lost earned first group")
	}
	for _, name := range []string{"sq_wave_right01", "sq_wave_right_sustain01", "sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss"} {
		clear(name, 3)
	}
	phase("reach-phogoth")
	send("strike.scene.ready", map[string]any{"id": "pits"})
	phase("phogoth-chained")
	send("strike.actor", map[string]any{"name": "phogoth", "sequence": 1, "generation": 3, "authorityGeneration": 3, "bodyVitality": 0, "retired": true})
	phase("phogoth-chained") // Failed allocation/retirement is not a kill.
	send("strike.actor", map[string]any{"name": "phogoth", "sequence": 2, "generation": 3, "authorityGeneration": 3, "bodyVitality": 14, "retired": false})
	phase("phogoth")
	send("strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	phase("mission_complete") // Optional reinforcements cannot trap boss completion.
	send("strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatalf("completion/results not exactly once: %v", counts)
	}
}

func TestSummoningPitsReentryAndCheckpointHaveDifferentLifetimes(t *testing.T) {
	runtime, send := pitsTrial(t)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	send("strike.squad", map[string]any{"name": "sq_wave_left01", "sequence": 1,
		"generation": 3, "authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.scene.ready", map[string]any{"id": "route-2"})
	beforeReturn := len(runtime.Snapshot().Pending)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	if runtime.Snapshot().State["phase"] != "gate-defense" || runtime.Snapshot().State["gateWave"] != float64(1) {
		t.Fatal("ordinary reentry restarted the scan or lost its wave")
	}
	cleared := runtime.Snapshot().State["clearedGroups"].(map[string]any)
	if cleared["sq_wave_left01"] != true {
		t.Fatal("reentry forgot an earned cohort clear")
	}
	restored := false
	for _, command := range runtime.Snapshot().Pending[beforeReturn:] {
		if command.Type == "encounter.activate" && command.Objective == "gate-restore-1" {
			restored = true
		}
	}
	if !restored {
		t.Fatal("reentry retained only its phase without reconstructing unfinished cohorts")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one fireteam death interrupted shared encounter")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	state := runtime.Snapshot().State
	if state["interrupted"] != true {
		t.Fatal("solo death did not allow checkpoint recovery")
	}
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	if runtime.Snapshot().State["phase"] != "deploy-ghost" || runtime.Snapshot().State["gateWave"] != float64(0) {
		t.Fatal("checkpoint did not restore fresh gate interaction")
	}
}

func pitsTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	return authoredMissionTrial(t, game.SummoningPitsDefinition())
}

func authoredMissionTrial(t *testing.T, definition game.Definition) (*game.Instance, func(string, map[string]any)) {
	return authoredMissionTrialWithID(t, definition, t.Name())
}

func authoredMissionTrialWithID(t *testing.T, definition game.Definition, instanceID string) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, err := game.OpenDefinition(t.Context(), instanceID, "guardian", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	serial := 0
	return runtime, func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		for _, key := range []string{"scene", "epoch", "observationEpoch"} {
			if _, exists := data[key]; !exists {
				stateKey := key
				if key == "epoch" {
					stateKey = "sceneEpoch"
				}
				data[key] = state[stateKey]
			}
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
}
