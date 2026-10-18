package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDreadPatrolScoutSkirmishClearCannotReplaceTimerAndSurvivesRestore(t *testing.T) {
	store := &definitionStore{}
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.DreadPatrolDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial := &dreadPatrolTrial{t: t, run: run}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	const name = "scout:sp_enc_ca_plateau_e._squad[0]"
	quota := func(extra map[string]any) {
		data := map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": []int{1}, "consumedByTemplate": []int{1}}
		for key, value := range extra {
			data[key] = value
		}
		trial.send("strike.squad", data)
	}
	quota(nil)
	trial.phase("plant0")
	trial.beacon(0)
	trial.phase("scout")
	quota(map[string]any{"generation": 3})
	quota(map[string]any{"observationEpoch": -1})
	if len(trial.run.Snapshot().State["scoutClears"].(map[string]any)) != 0 {
		t.Fatal("pre-beacon or stale cohort earned optional clear")
	}
	quota(nil)
	trial.phase("scout")
	trial.scout(1, 100000)
	deadline := trial.run.Snapshot().State["scoutDeadline"]
	trial.scout(1, 101000)
	if trial.run.Snapshot().State["scoutDeadline"] != deadline {
		t.Fatal("presence postponed the existing scout deadline")
	}
	trial.run, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", game.DreadPatrolDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	if trial.run.Snapshot().State["scoutClears"].(map[string]any)[name] != true {
		t.Fatal("durable restore replenished a finite cleared skirmish")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("player.respawned", nil)
	trial.phase("scout")
	if trial.run.Snapshot().State["scoutClears"].(map[string]any)[name] != true {
		t.Fatal("wipe discarded earned optional clear")
	}
	trial.scout(1, 200000)
	trial.timer(200000 + game.DreadPatrolScoutDurationMillis)
	trial.phase("plant1")
	if trial.run.Snapshot().State["scoutComplete"] != true {
		t.Fatal("untouched Hive quota became a scout completion gate")
	}
}
