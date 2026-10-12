package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestLastArrayArrivalEnablesDropButUnknownPickupsAndKillsEarnNothing(t *testing.T) {
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.LastArrayDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := run.Snapshot().State
		for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
			"observationEpoch": state["observationEpoch"], "sequence": serial} {
			if _, ok := data[key]; !ok {
				data[key] = value
			}
		}
		if err := run.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("strike.trigger", map[string]any{"name": "find_ghosts"})
	if run.Snapshot().State["phase"] != "loading" {
		t.Fatal("pre-ready trigger started recovery")
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "skywatch"})
	send("strike.trigger", map[string]any{"name": "find_ghosts", "observationEpoch": -1})
	if run.Snapshot().State["phase"] != "reach_ghosts" {
		t.Fatal("stale observation started recovery")
	}
	send("strike.trigger", map[string]any{"name": "find_ghosts"})
	if run.Snapshot().State["phase"] != "recover_ghosts" {
		t.Fatal("actual owned arrival did not activate drops")
	}
	for i := 0; i < 3; i++ {
		send("combat.report", map[string]any{"kind": "kill", "serial": i + 1, "character": "guardian"})
		send("strike.collectible", map[string]any{"name": "ghost", "count": i + 1})
		send("last-array.ghost.recovered", map[string]any{"count": i + 1})
	}
	send("strike.scene.ready", map[string]any{"id": "array"})
	send("strike.interaction", map[string]any{"name": "terminal"})
	send("strike.interaction", map[string]any{"name": "finish"})
	send("strike.trigger", map[string]any{"name": "finish_approach"})
	state := run.Snapshot().State
	if state["phase"] != "recover_ghosts" || state["recoveredGhosts"] != float64(0) || state["completed"] == true {
		t.Fatal("unknown input, kill count or future scene fabricated recovery", state)
	}
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Objective == "station" || command.Objective == "wave_1" {
			t.Fatal("unqualified pickup released future mission commands", command)
		}
	}
	send("strike.observation.restarted", nil)
	send("strike.trigger", map[string]any{"name": "find_ghosts"})
	if run.Snapshot().State["ready"] != false || run.Snapshot().State["recoveredGhosts"] != float64(0) {
		t.Fatal("reconnect fabricated readiness or retained pickup credit")
	}
}
