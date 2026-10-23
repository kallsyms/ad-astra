package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type strangerTrial struct {
	t      *testing.T
	run    *game.Instance
	serial int
}

func newStrangerTrial(t *testing.T) *strangerTrial {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.AStrangersCallDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &strangerTrial{t: t, run: run}
	trial.send("activity.created", nil)
	return trial
}

func (trial *strangerTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.run.Snapshot().State
	for name, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": trial.serial} {
		if _, exists := data[name]; !exists {
			data[name] = value
		}
	}
	if err := trial.run.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *strangerTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.run.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *strangerTrial) clear(names ...string) {
	trial.t.Helper()
	for _, name := range names {
		trial.send("strike.squad", map[string]any{"name": name, "authorityGeneration": 2,
			"generation": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *strangerTrial) reachDefense() {
	trial.t.Helper()
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "coast"})
	trial.send("strike.interaction", map[string]any{"name": "sensor_1"})
	trial.send("strike.interaction", map[string]any{"name": "sensor_2"})
	trial.send("strike.scene.ready", map[string]any{"id": "academy"})
	trial.send("strike.interaction", map[string]any{"name": "conflux"})
	trial.phase("defense")
}

func TestAStrangersCallRequiresBothConsolesThreeWavesAndRetiredOutro(t *testing.T) {
	trial := newStrangerTrial(t)
	trial.send("stranger.outro.retired", nil)
	trial.phase("loading")
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "coast"})
	trial.send("strike.interaction", map[string]any{"name": "sensor_2"})
	trial.phase("sensor_1")
	trial.send("strike.interaction", map[string]any{"name": "sensor_1", "observationEpoch": -1})
	trial.phase("sensor_1")
	trial.send("strike.interaction", map[string]any{"name": "sensor_1"})
	trial.phase("sensor_2")
	trial.send("strike.interaction", map[string]any{"name": "sensor_1"})
	trial.phase("sensor_2")
	trial.send("strike.interaction", map[string]any{"name": "sensor_2"})
	trial.send("strike.scene.ready", map[string]any{"id": "academy"})
	trial.phase("conflux")
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == "encounter.activate" && (command.Objective == "entry_clear" || command.Objective == "wave_1") {
			t.Fatal("empty Academy demanded Vex before the actual scan", command)
		}
	}
	trial.send("strike.interaction", map[string]any{"name": "conflux"})
	trial.clear("sq_def_anchor01")
	if trial.run.Snapshot().State["wave"] != float64(1) {
		t.Fatal("future cohort skipped the first defense")
	}
	trial.send("strike.squad", map[string]any{"name": "sq_def_center01", "authorityGeneration": 2,
		"generation": 1, "quota": []int{4}, "consumedByTemplate": []int{4}})
	if trial.run.Snapshot().State["wave"] != float64(1) {
		t.Fatal("stale generation cleared the defense")
	}
	trial.clear("sq_def_center01")
	trial.clear("sq_def_center02")
	if trial.run.Snapshot().State["wave"] != float64(2) {
		t.Fatal("one group cleared a two-group wave")
	}
	trial.clear("sq_mid_snipers")
	trial.clear("sq_def_anchor01")
	trial.phase("outro")
	if trial.run.Snapshot().State["completed"] == true {
		t.Fatal("defense fabricated cinematic retirement/completion")
	}
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Type == "strike.quest.credit" {
			t.Fatal("defense credited completion before actual outro retirement")
		}
	}
	trial.send("stranger.outro.retired", nil)
	trial.send("stranger.outro.retired", nil)
	trial.phase("mission_complete")
	complete, movies, credit := 0, 0, 0
	completionIndex, creditIndex := -1, -1
	for index, command := range trial.run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			complete++
			completionIndex = index
		}
		if command.Type == "strike.quest.credit" {
			if command.Objective != "a-strangers-call.complete" {
				t.Fatal("Stranger credited another quest declaration")
			}
			credit++
			creditIndex = index
		}
		if command.Type == "cinematic.activate" {
			movies++
		}
		if command.Type == "activity.xp" {
			t.Fatal("unknown combat XP became a grant")
		}
	}
	if complete != 1 || movies != 1 || credit != 1 || creditIndex <= completionIndex {
		t.Fatalf("completion=%d movies=%d quest=%d, want one each with award before quest", complete, movies, credit)
	}
	trial.send("mission.countdown.elapsed", nil)
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("postgame")
}

func TestAStrangersCallRecoveryKeepsEarnedConsolesAndEarlierWave(t *testing.T) {
	trial := newStrangerTrial(t)
	trial.reachDefense()
	trial.clear("sq_def_center01")
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false})
	if trial.run.Snapshot().State["interrupted"] == true {
		t.Fatal("one fireteam death armed solo retry")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.clear("sq_def_center02", "sq_mid_snipers")
	if trial.run.Snapshot().State["wave"] != float64(2) {
		t.Fatal("interrupted feedback skipped a defense")
	}
	state := trial.run.Snapshot().State
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	trial.phase("defense")
	trial.clear("sq_def_center02", "sq_mid_snipers")
	if trial.run.Snapshot().State["wave"] != float64(3) {
		t.Fatal("retry lost the earlier completed wave")
	}
	trial.send("strike.observation.restarted", nil)
	trial.clear("sq_def_anchor01")
	trial.phase("defense")
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "academy"})
	state = trial.run.Snapshot().State
	if state["sensor1Complete"] != true || state["sensor2Complete"] != true || state["confluxComplete"] != true ||
		state["wave"] != float64(3) {
		t.Fatal("normal reentry replayed earned consoles or earlier waves")
	}
	trial.clear("sq_def_anchor01")
	trial.phase("outro")
}
