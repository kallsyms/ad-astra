package game

import (
	"fmt"
	"testing"
)

type enemyOfMyEnemyTrial struct {
	t       *testing.T
	runtime *Instance
	serial  int
}

func newEnemyOfMyEnemyTrial(t *testing.T) *enemyOfMyEnemyTrial {
	t.Helper()
	runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", EnemyOfMyEnemyDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &enemyOfMyEnemyTrial{t: t, runtime: runtime}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	return trial
}

func (trial *enemyOfMyEnemyTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	state := trial.runtime.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	if err := trial.runtime.Dispatch(trial.t.Context(), Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *enemyOfMyEnemyTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.runtime.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *enemyOfMyEnemyTrial) quota(name string, counts []int, extra map[string]any) {
	trial.t.Helper()
	data := map[string]any{"name": name, "quota": counts, "consumedByTemplate": counts, "authorityGeneration": 3, "generation": 3}
	for key, value := range extra {
		data[key] = value
	}
	trial.send("strike.squad", data)
}

func (trial *enemyOfMyEnemyTrial) scan(name string, extra map[string]any) {
	trial.t.Helper()
	revision := trial.runtime.Snapshot().State["scanRevision"]
	data := map[string]any{"name": name, "authorityRevision": revision, "restartRevision": revision, "scanning": false, "normalizedProgress": 1}
	for key, value := range extra {
		data[key] = value
	}
	trial.send("strike.ghost-link", data)
}

func (trial *enemyOfMyEnemyTrial) enterMausoleum() {
	trial.t.Helper()
	for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
		trial.quota(name, []int{1, 1}, nil)
	}
	trial.quota("sq_cabal_miniboss", []int{1}, nil)
	trial.phase("enter-hold")
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	trial.quota("_sq_front_room_floor_fodder", []int{1}, nil)
	trial.send("strike.trigger", map[string]any{"name": "terminal-fight"})
	trial.quota("_sq_final_room_terminal_core", []int{1, 1}, nil)
	trial.phase("terminal")
	trial.scan("terminal", nil)
	trial.phase("wall")
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.send("strike.trigger", map[string]any{"name": "wall"})
	trial.send("strike.trigger", map[string]any{"name": "gate"})
	trial.phase("first-statue")
}

func TestEnemyOfMyEnemyRequiresDistinctScansContainmentAndOwnedEchoDeath(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	trial.enterMausoleum()
	trial.scan("statue:first", nil)
	trial.phase("other-statues")
	trial.scan("statue:0", nil)
	trial.scan("statue:0", nil)
	trial.phase("other-statues")
	trial.send("strike.trigger", map[string]any{"name": "enter-gate"})
	trial.phase("other-statues")
	trial.scan("statue:8", nil)
	trial.phase("approach")
	trial.send("strike.trigger", map[string]any{"name": "enter-gate"})
	trial.phase("contain")
	for _, name := range []string{"_sq_hive_portal_thrall_bot", "_sq_hive_portal_thrall_mid", "_sq_hive_portal_thrall_top"} {
		trial.quota(name, []int{1}, nil)
	}
	trial.phase("enter-rupture")
	trial.send("strike.trigger", map[string]any{"name": "contain-enter-gate"})
	trial.phase("echo")
	trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 5, "requiresDeathWitness": true, "killed": true})
	trial.send("strike.actor", map[string]any{"name": "echo", "authorityGeneration": 5, "generation": 4, "retired": false, "bodyVitality": 0})
	trial.phase("echo")
	trial.send("strike.actor", map[string]any{"name": "echo", "authorityGeneration": 5, "generation": 5, "retired": false, "bodyVitality": 0})
	trial.phase("mission_complete")
	trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 5, "requiresDeathWitness": true, "killed": true})
	trial.send("mission.countdown.elapsed", nil)
	trial.send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range trial.runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.results"] != 1 || counts["activity.xp"] != 0 {
		t.Fatal("completion duplicated or invented XP", counts)
	}
}

func TestEnemyOfMyEnemyEarlyScenesQuotasAndScansCannotAdvanceFuturePhase(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	trial.scan("terminal", map[string]any{"authorityRevision": 1, "restartRevision": 1})
	trial.quota("sq_cabal_miniboss", []int{1}, map[string]any{"generation": 2})
	trial.phase("weaken")
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.scan("statue:first", map[string]any{"authorityRevision": 1, "restartRevision": 1})
	trial.send("strike.trigger", map[string]any{"name": "enter-gate"})
	trial.send("strike.actor.killed", map[string]any{"name": "echo", "killed": true})
	trial.phase("weaken")
	if state := trial.runtime.Snapshot().State; state["hullCleared"] == true || state["terminalScanned"] == true || state["completed"] == true {
		t.Fatal("future scene credited gameplay", state)
	}
}

func TestEnemyOfMyEnemyStatueRevisionScopeAndProgressRejectInvalidReports(t *testing.T) {
	for _, test := range []struct {
		name   string
		change map[string]any
	}{
		{"old revision", map[string]any{"authorityRevision": 0, "restartRevision": 0}},
		{"unacknowledged revision", map[string]any{"restartRevision": 0}},
		{"old scene", map[string]any{"scene": "hold"}},
		{"old observation", map[string]any{"observationEpoch": -1}},
		{"zero sequence", map[string]any{"sequence": 0}},
		{"invalid progress", map[string]any{"normalizedProgress": -1}},
		{"incomplete progress", map[string]any{"normalizedProgress": 0.9}},
		{"other statue before first", map[string]any{"name": "statue:0"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newEnemyOfMyEnemyTrial(t)
			trial.enterMausoleum()
			trial.scan("statue:first", test.change)
			trial.phase("first-statue")
		})
	}
}

func TestEnemyOfMyEnemyReconnectRestoresEarnedStatuesAndFreshInteraction(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	trial.enterMausoleum()
	trial.scan("statue:first", nil)
	trial.scan("statue:1", nil)
	oldRevision := trial.runtime.Snapshot().State["scanRevision"]
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.phase("other-statues")
	if trial.runtime.Snapshot().State["scanRevision"] == oldRevision {
		t.Fatal("re-entry retained old scan authority")
	}
	trial.scan("statue:2", map[string]any{"authorityRevision": oldRevision, "restartRevision": oldRevision})
	trial.phase("other-statues")
	trial.scan("statue:1", nil)
	trial.phase("other-statues")
	trial.scan("statue:2", nil)
	trial.phase("approach")
	if trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("re-entry bypassed containment/Echo")
	}
	cues := map[string]int{}
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" {
			cues[command.Objective]++
		}
	}
	for _, id := range []string{"terminal-scanned", "statue-1", "statue-2", "statue-3"} {
		if cues["presentation/"+id] != 1 {
			t.Fatal("re-entry or a duplicate/stale scan changed once-only narrative intent", id, cues)
		}
	}
	if cues["presentation/echo-arrived"] != 0 || cues["presentation/echo-defeated"] != 0 {
		t.Fatal("statue completion invented a future Echo narrative event", cues)
	}
}

func TestEnemyOfMyEnemyDeathRetainsEarnedQuotaAndCountsRealDeath(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	trial.quota("sq_cabal_initial_center", []int{1, 1}, nil)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.quota("sq_cabal_initial_left", []int{1, 1}, nil)
	trial.phase("weaken")
	trial.send("player.respawned", nil)
	state := trial.runtime.Snapshot().State
	if state["cleared"].(map[string]any)["hull:sq_cabal_initial_center"] != true || state["stats"].(map[string]any)["deaths"] != float64(1) {
		t.Fatal("recovery lost earned clear/death", state)
	}
	trial.quota("sq_cabal_initial_left", []int{1, 1}, nil)
	trial.quota("sq_cabal_initial_right", []int{1, 1}, nil)
	trial.quota("sq_cabal_miniboss", []int{1}, nil)
	trial.phase("enter-hold")
}

func TestEnemyOfMyEnemyTerminalRetryRetainsClearAndRequiresFreshScan(t *testing.T) {
	for _, solo := range []bool{false, true} {
		t.Run(fmt.Sprintf("solo=%v", solo), func(t *testing.T) {
			trial := newEnemyOfMyEnemyTrial(t)
			for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
				trial.quota(name, []int{1, 1}, nil)
			}
			trial.quota("sq_cabal_miniboss", []int{1}, nil)
			trial.send("strike.scene.ready", map[string]any{"id": "hold"})
			trial.quota("_sq_front_room_floor_fodder", []int{1}, nil)
			trial.send("strike.trigger", map[string]any{"name": "terminal-fight"})
			trial.quota("_sq_final_room_terminal_core", []int{1, 1}, nil)
			trial.phase("terminal")
			before := trial.runtime.Snapshot().State
			oldEpoch, oldRevision := before["sceneEpoch"].(float64), before["scanRevision"].(float64)
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "teamWipe": false, "checkpointWipe": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("ordinary solo death interrupted terminal work despite checkpointWipe=false")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("new recovery phase changed an undefined-field historical death")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": solo, "teamWipe": !solo, "checkpointWipe": true})
			if trial.runtime.Snapshot().State["interrupted"] != true {
				t.Fatal("terminal recovery eligibility had no interruption producer")
			}
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
			state := trial.runtime.Snapshot().State
			if state["interrupted"] != false || state["hullCleared"] != true || state["holdCleared"] != true ||
				state["terminalScanned"] != false || state["scanRevision"] != oldRevision+1 {
				t.Fatal("terminal retry lost clear or reused old scanner", state)
			}
			trial.scan("terminal", map[string]any{"authorityRevision": oldRevision, "restartRevision": oldRevision})
			trial.phase("terminal")
			trial.scan("terminal", nil)
			trial.phase("wall")
		})
	}
}
