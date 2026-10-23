package game

import (
	"fmt"
	"testing"
)

type comingWarTrial struct {
	t        *testing.T
	runtime  *Instance
	sequence int
}

func newComingWarTrial(t *testing.T) *comingWarTrial {
	t.Helper()
	runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", ComingWarDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &comingWarTrial{t: t, runtime: runtime}
	trial.send("activity.created", nil)
	return trial
}

func (trial *comingWarTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	if fields == nil {
		fields = map[string]any{}
	}
	state := trial.runtime.Snapshot().State
	data := map[string]any{
		"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"sequence": trial.sequence + 1,
	}
	for key, value := range fields {
		data[key] = value
	}
	trial.sequence++
	if err := trial.runtime.Dispatch(trial.t.Context(), Event{ID: fmt.Sprint(trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *comingWarTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.runtime.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *comingWarTrial) arena() {
	trial.t.Helper()
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	trial.send("strike.trigger", map[string]any{"name": "enter-base"})
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	trial.send("strike.trigger", map[string]any{"name": "investigate"})
	trial.send("strike.trigger", map[string]any{"name": "reveal"})
	trial.phase("survive")
}

func (trial *comingWarTrial) actor(body int, retired bool) {
	trial.send("strike.actor", map[string]any{
		"name": "syrok", "authorityGeneration": 7, "generation": 7, "bodyVitality": body, "retired": retired,
	})
}

func (trial *comingWarTrial) kill() {
	trial.send("strike.actor.killed", map[string]any{
		"name": "syrok", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true,
	})
}

func (trial *comingWarTrial) clear(name string) {
	trial.send("strike.squad", map[string]any{
		"name": name, "authorityGeneration": 4, "generation": 4,
		"quota": []int{3}, "consumedByTemplate": []int{3},
	})
}

func TestComingWarRequiresArenaEscapeShipAndOutro(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.arena()
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.phase("survive")
	trial.clear("arena-psions-left")
	trial.phase("survive")
	trial.clear("arena-psions-right")
	trial.phase("escape")
	trial.send("coming-war.outro.retired", nil)
	trial.phase("escape")
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	trial.send("strike.trigger", map[string]any{"name": "exfil"})
	trial.phase("escape")
	trial.send("strike.trigger", map[string]any{"name": "airfield"})
	trial.phase("ship")
	trial.send("strike.trigger", map[string]any{"name": "exfil"})
	trial.phase("outro")
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("outro")
	trial.send("coming-war.outro.retired", nil)
	trial.phase("mission_complete")
	trial.send("coming-war.outro.retired", nil)
	counts := map[string]int{}
	for _, command := range trial.runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["cinematic.activate"] != 1 || counts["activity.xp"] != 0 {
		t.Fatalf("unexpected completion/cinematic/quest/XP counts: %v", counts)
	}
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("postgame")
}

func TestComingWarRejectsOutOfOrderAndForeignObjectiveReports(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	for _, fields := range []map[string]any{
		{"name": "exfil"}, {"name": "enter-base", "scene": "base"},
		{"name": "enter-base", "epoch": 0}, {"name": "enter-base", "observationEpoch": 9},
	} {
		trial.send("strike.trigger", fields)
		trial.phase("infiltrate")
	}
	trial.send("strike.trigger", map[string]any{"name": "enter-base"})
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	trial.send("strike.trigger", map[string]any{"name": "reveal"})
	trial.phase("investigate")
	trial.send("strike.trigger", map[string]any{"name": "investigate"})
	trial.send("strike.trigger", map[string]any{"name": "reveal"})
	trial.phase("survive")
	trial.clear("arena-psions-left")
	trial.clear("arena-psions-right")
	trial.actor(0, true)
	trial.kill()
	trial.phase("survive")
	trial.send("strike.actor", map[string]any{
		"name": "syrok", "generation": 6, "authorityGeneration": 7, "bodyVitality": 0, "retired": false,
	})
	trial.phase("survive")
	trial.actor(8, false)
	trial.actor(0, false)
	trial.phase("escape")
}

func TestComingWarRetryDropsPartialArenaAndPreservesEarnedEscape(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.arena()
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.clear("arena-psions-left")
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	state := trial.runtime.Snapshot().State
	epoch := state["sceneEpoch"].(float64)
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	trial.phase("survive")
	trial.clear("arena-psions-right")
	trial.phase("survive")
	trial.actor(0, false)
	trial.phase("survive")
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.clear("arena-psions-left")
	trial.phase("escape")
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	trial.phase("escape")
	if trial.runtime.Snapshot().State["syrokDead"] != true {
		t.Fatal("normal backtracking forgot the earned Syrok death")
	}
}

func TestComingWarReconnectWaitsForSceneAdmissionThenRestartsPartialArena(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.arena()
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.clear("arena-psions-left")
	before := trial.runtime.Snapshot()
	trial.send("strike.observation.restarted", nil)
	trial.phase("survive")
	state := trial.runtime.Snapshot().State
	if state["scene"] != "" || state["investigated"] != true || len(trial.runtime.Snapshot().Pending) != len(before.Pending) {
		t.Fatal("reconnect projected an encounter before new admission or discarded the earned investigation")
	}
	trial.send("strike.squad", map[string]any{
		"name": "arena-psions-right", "scene": "base", "epoch": before.State["sceneEpoch"],
		"observationEpoch": before.State["observationEpoch"], "generation": 4, "authorityGeneration": 4,
		"quota": []int{3}, "consumedByTemplate": []int{3},
	})
	trial.send("activity.ready", nil)
	if trial.runtime.Snapshot().State["scene"] != "" || len(trial.runtime.Snapshot().Pending) != len(before.Pending) {
		t.Fatal("stale observation or generic activity readiness resumed the old scene")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	state = trial.runtime.Snapshot().State
	if state["scene"] != "base" || state["syrokDead"] != false {
		t.Fatal("new admitted scene retained the partial arena death")
	}
	trial.clear("arena-psions-right")
	trial.phase("survive")
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.phase("survive")
	trial.clear("arena-psions-left")
	trial.phase("escape")
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	trial.phase("escape")
	if trial.runtime.Snapshot().State["syrokDead"] != true {
		t.Fatal("reconnect after earned escape reset the completed arena")
	}
}

func TestComingWarEarnedAirfieldReconnectWaitsForFreshAdmission(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.arena()
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.clear("arena-psions-left")
	trial.clear("arena-psions-right")
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	trial.phase("escape")
	before := trial.runtime.Snapshot()
	trial.send("strike.observation.restarted", nil)
	trial.send("activity.ready", nil)
	if len(trial.runtime.Snapshot().Pending) != len(before.Pending) || trial.runtime.Snapshot().State["scene"] != "" {
		t.Fatal("replacement connection projected the escape device before real scene admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	after := trial.runtime.Snapshot()
	trial.phase("escape")
	if after.State["syrokDead"] != true {
		t.Fatal("airfield reentry discarded the earned boss death")
	}
	clears := after.State["arenaClears"].(map[string]any)
	if clears["arena-psions-left"] != true || clears["arena-psions-right"] != true {
		t.Fatal("airfield reentry replayed the earned Psion cohorts")
	}
	newCommands := after.Pending[len(before.Pending):]
	want := []string{"airfield", "airfield-restore", "music/escape"}
	if len(newCommands) != len(want) {
		t.Fatalf("fresh airfield admission did not restore its earned door, cohorts and music: %+v", newCommands)
	}
	for index, name := range want {
		if newCommands[index].Type != "encounter.activate" || newCommands[index].Objective != name {
			t.Fatalf("unexpected replacement command: %+v", newCommands[index])
		}
	}
}
