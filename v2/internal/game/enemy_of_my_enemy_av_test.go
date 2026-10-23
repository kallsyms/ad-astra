package game

import "testing"

func enemyAVEffects(trial *enemyOfMyEnemyTrial, from int) []string {
	var ids []string
	for _, command := range trial.runtime.Snapshot().Pending[from:] {
		if command.Type == "encounter.activate" {
			ids = append(ids, command.Objective)
		}
	}
	return ids
}

func enemyAVCount(ids []string, want string) int {
	count := 0
	for _, id := range ids {
		if id == want {
			count++
		}
	}
	return count
}

func TestEnemyOfMyEnemyAVDoorPrecedesLivingReinforcement(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	if enemyAVCount(enemyAVEffects(trial, 0), "wave/hull-reinforcements") != 0 {
		t.Fatal("reinforcements were allocated before Cabal weakening")
	}
	for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
		trial.quota(name, []int{1, 1}, nil)
	}
	trial.phase("enter-hold")
	if trial.runtime.Snapshot().State["hullCleared"] != true ||
		enemyAVCount(enemyAVEffects(trial, 0), "wave/hull-reinforcements") != 1 {
		t.Fatal("door waited for the reinforcement Centurion instead of the original three cohorts")
	}
	trial.quota("optional:sq_cabal_miniboss", []int{1}, nil)
	trial.phase("enter-hold")
}

func TestEnemyOfMyEnemyAVTerminalFightWaitsForSourceRoom(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
		trial.quota(name, []int{1, 1}, nil)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	trial.quota("_sq_front_room_floor_fodder", []int{1}, nil)
	trial.quota("_sq_final_room_terminal_core", []int{1, 1}, nil)
	trial.phase("hold")
	trial.send("strike.trigger", map[string]any{"name": "terminal-fight", "observationEpoch": -1})
	if trial.runtime.Snapshot().State["terminalFightStarted"] != false {
		t.Fatal("stale terminal trigger allocated the final room")
	}
	trial.send("strike.trigger", map[string]any{"name": "terminal-fight"})
	trial.quota("_sq_final_room_terminal_core", []int{1, 1}, nil)
	trial.phase("terminal")
}

func TestEnemyOfMyEnemyAVSecondEntryAndQualifiedEchoArrival(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	trial.enterMausoleum()
	trial.scan("statue:first", nil)
	trial.scan("statue:0", nil)
	trial.scan("statue:1", nil)
	trial.send("strike.trigger", map[string]any{"name": "enter-gate"})
	trial.send("strike.trigger", map[string]any{"name": "contain-enter-gate"})
	trial.phase("contain")
	for _, name := range []string{"_sq_hive_portal_thrall_bot", "_sq_hive_portal_thrall_mid", "_sq_hive_portal_thrall_top"} {
		trial.quota(name, []int{4}, nil)
	}
	trial.phase("enter-rupture")
	if enemyAVCount(enemyAVEffects(trial, 0), "echo") != 0 {
		t.Fatal("Thrall clearance allocated Echo before the second entry")
	}
	trial.send("strike.trigger", map[string]any{"name": "enter-gate"})
	trial.send("strike.trigger", map[string]any{"name": "contain-enter-gate", "observationEpoch": -1})
	trial.phase("enter-rupture")
	trial.send("strike.trigger", map[string]any{"name": "contain-enter-gate"})
	trial.phase("echo")
	for _, extra := range []map[string]any{{}, {"bodyVitality": 15}, {"generation": 2}, {"retired": true}, {"bodyVitality": 0}, {"observationEpoch": -1}} {
		data := map[string]any{"name": "echo", "generation": 4, "authorityGeneration": 4, "bodyVitality": 100, "retired": false}
		for key, value := range extra {
			data[key] = value
		}
		trial.send("strike.actor", data)
	}
	if enemyAVCount(enemyAVEffects(trial, 0), "presentation/echo-arrived") != 0 {
		t.Fatal("unqualified Echo getter started the arrival sequence")
	}
	live := map[string]any{"name": "echo", "generation": 4, "authorityGeneration": 4, "bodyVitality": 8, "retired": false}
	trial.send("strike.actor", live)
	trial.send("strike.actor", live)
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.send("strike.actor", live)
	if enemyAVCount(enemyAVEffects(trial, 0), "presentation/echo-arrived") != 1 {
		t.Fatal("duplicate/reconnect replayed an already earned Echo arrival")
	}
}

func TestEnemyOfMyEnemyAVMusicKeepsPendingWipeAndRestoresCommittedAttempt(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	trial.enterEcho()
	trial.send("strike.actor", map[string]any{"name": "echo", "generation": 4, "authorityGeneration": 4, "bodyVitality": 100, "retired": false})
	from := len(trial.runtime.Snapshot().Pending)
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	if enemyAVCount(enemyAVEffects(trial, from), "music/stopped") != 0 {
		t.Fatal("cancelled wipe stopped retained encounter music")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	epoch := trial.runtime.Snapshot().State["sceneEpoch"].(float64)
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	ids := enemyAVEffects(trial, from)
	if enemyAVCount(ids, "music/stopped") != 1 || enemyAVCount(ids, "music/rupture-battle") != 1 ||
		enemyAVCount(ids, "echo-arrival-reset") != 1 || trial.runtime.Snapshot().State["echoArrivalPending"] != true {
		t.Fatal("committed retry failed stop/rearm or invented finite arrival music", ids)
	}
}
