package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type ishtarTrial struct {
	t      *testing.T
	run    *game.Instance
	serial int
}

func newIshtarTrial(t *testing.T) *ishtarTrial {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.IshtarCollectiveDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &ishtarTrial{t: t, run: run}
	trial.send("activity.created", nil)
	return trial
}

func (trial *ishtarTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.run.Snapshot().State
	for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": trial.serial} {
		if _, ok := data[key]; !ok {
			data[key] = value
		}
	}
	if err := trial.run.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *ishtarTrial) clearCyclops() {
	trial.t.Helper()
	trial.send("strike.squad", map[string]any{"name": "cyclops", "authorityGeneration": 1,
		"generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
}

func TestIshtarCollectiveDeathAndUnknownPickupCannotSkipActualCore(t *testing.T) {
	trial := newIshtarTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	trial.clearCyclops()
	if trial.run.Snapshot().State["phase"] != "collect_core" {
		t.Fatal("cleared Cyclops did not expose the actual pickup objective")
	}
	for _, kind := range []string{"strike.collectible", "ishtar.core.recovered", "strike.loot", "investment.loot"} {
		trial.send(kind, map[string]any{"name": "core", "count": 1, "entity": "80fe13bf"})
	}
	trial.send("combat.report", map[string]any{"kind": "kill", "serial": 17, "character": "guardian"})
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	trial.send("strike.interaction", map[string]any{"name": "analyze"})
	trial.send("strike.trigger", map[string]any{"name": "return_ghost"})
	state := trial.run.Snapshot().State
	if state["coreRecovered"] != false || state["phase"] != "collect_core" || state["completed"] == true {
		t.Fatal("kill/quota/unknown pickup fabricated recovery or future objectives", state)
	}
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Objective == "clear_site" || command.Objective == "wave_1" {
			t.Fatal("unqualified pickup released Campus", command)
		}
	}
}

func TestIshtarCollectiveReconnectKeepsClearedCyclopsWithoutRecoveryCredit(t *testing.T) {
	trial := newIshtarTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	trial.clearCyclops()
	before := len(trial.run.Snapshot().Pending)
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.squad", map[string]any{"name": "cyclops", "authorityGeneration": 1,
		"generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}, "observationEpoch": 0})
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	state := trial.run.Snapshot().State
	if state["phase"] != "collect_core" || state["coreRecovered"] != false || state["cyclopsCleared"] != true {
		t.Fatal("reentry replayed Cyclops or earned a core", state)
	}
	for _, command := range trial.run.Snapshot().Pending[before:] {
		if command.Type == "encounter.activate" && command.Objective == "cyclops" {
			t.Fatal("reentry re-admitted the cleared Cyclops", command)
		}
	}
}
