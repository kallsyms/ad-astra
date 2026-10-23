package game

import "testing"

func (trial *enemyOfMyEnemyTrial) enterEcho() {
	trial.t.Helper()
	trial.enterMausoleum()
	trial.scan("statue:first", nil)
	trial.scan("statue:0", nil)
	trial.scan("statue:1", nil)
	trial.send("strike.trigger", map[string]any{"name": "enter-gate"})
	for _, name := range []string{"_sq_hive_portal_thrall_bot", "_sq_hive_portal_thrall_mid", "_sq_hive_portal_thrall_top"} {
		trial.quota(name, []int{1}, nil)
	}
	trial.phase("enter-rupture")
	trial.send("strike.trigger", map[string]any{"name": "contain-enter-gate"})
	trial.phase("echo")
}

func TestEnemyOfMyEnemyEchoSupportRequiresContainmentAndNeverGatesBoss(t *testing.T) {
	trial := newEnemyOfMyEnemyTrial(t)
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Objective == "echo-adds" {
			t.Fatal("Echo support preceded containment")
		}
	}
	trial.enterEcho()
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "echo-adds" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("earned containment did not activate Echo support exactly once", count)
	}
	trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 5, "requiresDeathWitness": true, "killed": true})
	trial.send("strike.actor", map[string]any{"name": "echo", "authorityGeneration": 5, "generation": 5, "retired": false, "bodyVitality": 0})
	trial.phase("mission_complete")
	count = 0
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "echo-finished" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("Echo terminal did not retire optional support", count)
	}
}

func TestEnemyOfMyEnemyEchoSupportRetainsOnlyQualifiedFiniteClears(t *testing.T) {
	const support = "optional:_sq_hive_boss_fodder_taken_thrall_1"
	trial := newEnemyOfMyEnemyTrial(t)
	trial.quota(support, []int{1}, nil)
	trial.enterEcho()
	for _, extra := range []map[string]any{
		{"generation": 2},
		{"observationEpoch": -1},
		{"scene": "hold"},
		{"quota": []int{0}, "consumedByTemplate": []int{0}},
	} {
		trial.quota(support, []int{1}, extra)
	}
	if trial.runtime.Snapshot().State["clearedOptional"].(map[string]any)[support] == true {
		t.Fatal("invalid support report earned a durable clear")
	}
	trial.quota(support, []int{1}, nil)
	trial.quota("optional:_sq_hive_boss_fodder_taken_thrall_3_t2", []int{1}, nil)
	cleared := trial.runtime.Snapshot().State["clearedOptional"].(map[string]any)
	if len(cleared) != 1 || cleared[support] != true {
		t.Fatal("normal support clear lost scope", cleared)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("player.respawned", nil)
	trial.phase("echo")
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.phase("echo")
	if trial.runtime.Snapshot().State["clearedOptional"].(map[string]any)[support] != true {
		t.Fatal("wipe or reconnect replenished a completed finite support cohort")
	}
	trial.quota(support, []int{1}, nil)
	if len(trial.runtime.Snapshot().State["clearedOptional"].(map[string]any)) != 1 {
		t.Fatal("duplicate support clear expanded retained state")
	}
}
