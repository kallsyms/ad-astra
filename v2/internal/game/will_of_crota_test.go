package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWillOfCrotaDefenseDoorAndFinalIncarnation(t *testing.T) {
	runtime, send := willTrial(t)
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want %s", got, want)
		}
	}
	clear := func(name string, generation int) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": generation,
			"authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "jovian"})
	send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	phase("reach_terrestrial") // A premature arena visit cannot skip defense.
	send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	clear("sq_objective_endsquad", 2) // Future waves cannot be banked early.
	clear("sq_fallen_initial01", 2)
	send("strike.scene.ready", map[string]any{"id": "route-11"})
	send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	clear("sq_fallen_initial02", 2)
	clear("sq_fallen_initial03", 2)
	clear("sq_fallen_shanks", 1)
	if runtime.Snapshot().State["stage"] != "indoor_initial" {
		t.Fatal("old cohort advanced current defense")
	}
	send("strike.observation.restarted", nil)
	clear("sq_fallen_shanks", 2)
	if runtime.Snapshot().State["stage"] != "indoor_hive" {
		t.Fatal("ordinary re-entry or observer replacement lost earned defense clears")
	}
	for _, name := range []string{
		"sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05",
		"sq_fallen_captain02", "sq_fallen_stealth", "sq_hive_trash06",
		"sq_phase02_initial01", "sq_phase02_initial02", "sq_fallen_sniper01", "sq_fallen_sniper02",
		"sq_phase02_reinforce01", "sq_phase02_reinforce01_1", "sq_phase02_reinforce02", "sq_phase02_reinforce02_1",
	} {
		clear(name, 2)
	}
	phase("outdoor")
	clear("sq_objective_endsquad", 2)
	phase("reach_jovian")
	send("strike.scene.ready", map[string]any{"id": "jovian"})
	send("strike.trigger", map[string]any{"name": "final_chamber"})
	phase("jovian_door")
	send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	phase("pursuit")
	send("strike.actor.killed", map[string]any{"name": "omnigul_intro", "killed": true, "authorityGeneration": 2})
	phase("pursuit")
	send("strike.trigger", map[string]any{"name": "final_chamber"})
	phase("omnigul") // Surviving pursuit adds do not trap the route.
	finalKill := map[string]any{"name": "omnigul_final", "killed": true, "authorityGeneration": 4, "requiresDeathWitness": true}
	send("strike.actor.killed", finalKill)
	send("strike.actor", map[string]any{"name": "omnigul_final", "sequence": 1,
		"generation": 4, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
	phase("omnigul") // A delayed intro identity report cannot kill a healthy final actor.
	send("strike.actor", map[string]any{"name": "omnigul_final", "sequence": 2,
		"authorityGeneration": 4, "bodyVitality": 0, "retired": false})
	phase("mission_complete") // A genuine one-shot needs no intermediate health report.
	send("strike.actor.killed", finalKill)
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatalf("completion/results must be exactly once: %v", counts)
	}
}

func TestWillOfCrotaWipeRejectsPriorAttemptObservations(t *testing.T) {
	runtime, send := willTrial(t)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	oldEpoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one fireteam death interrupted the shared encounter")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
	for _, name := range []string{"sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks"} {
		send("strike.squad", map[string]any{"name": name, "epoch": oldEpoch, "sequence": 1,
			"generation": 2, "authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	state := runtime.Snapshot().State
	if state["stage"] != "indoor_initial" || state["sceneEpoch"] != oldEpoch+1 || state["interrupted"] != false {
		t.Fatal("checkpoint did not recover fresh defense or accepted old attempt", state)
	}
}

func willTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.WillOfCrotaDefinition(), nil)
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
