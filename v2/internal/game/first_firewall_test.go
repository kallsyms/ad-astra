package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFirstFirewallRequiresApproachEveryWaveAndCurrentBossDeath(t *testing.T) {
	run, send := authoredMissionTrial(t, game.FirstFirewallDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "console"})
	if run.Snapshot().State["phase"] != "approach" {
		t.Fatal("entering the last room bypassed the bunker approach")
	}
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	send("strike.trigger", map[string]any{"name": "bunker"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "console"})
	// The installed source divides each wave into indistinguishable Hive and
	// Taken wire identities. Neither an individual alias nor F1 quota exhaustion
	// proves which members of one such finite group died.
	counts := [][2]int{{4, 5}, {5, 3}, {4, 6}, {5, 3}}
	for wave, expected := range counts {
		groups := game.FirstFirewallWaveCohorts()[wave]
		for kind, group := range groups {
			if len(group.Actors) != expected[kind] {
				t.Fatal("installed Hive/Taken formation size changed", wave, kind, group)
			}
		}
		send("strike.squad", map[string]any{"name": groups[0].Actors[0], "sequence": 1,
			"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
		send("strike.actor", map[string]any{"name": groups[0].Actors[0], "sequence": 1,
			"generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
		send("strike.actor.killed", map[string]any{"name": groups[0].Actors[0], "authorityGeneration": 1,
			"killed": true, "requiresDeathWitness": true, "currentLifetimeSequence": 1, "terminalSerial": 90})
		for _, changes := range []map[string]any{
			{"trusted": false}, {"epoch": -1}, {"observationEpoch": -1},
			{"id": "another-wave"}, {"authorityGeneration": 0},
			{"terminalSerials": []int{1}}, {"actors": map[string]any{}},
		} {
			proof := firstFirewallCohortProof(wave, 0)
			for key, value := range changes {
				proof[key] = value
			}
			send("strike.actor.cohort.dead", proof)
		}
		if run.Snapshot().State["wave"] != float64(wave) ||
			run.Snapshot().State["clearedCohorts"].(map[string]any)[groups[0].ID] == true {
			t.Fatal("unqualified actor, quota or cohort evidence cleared the formation", wave)
		}
		send("strike.actor.cohort.dead", firstFirewallCohortProof(wave, 0))
		send("strike.actor.cohort.dead", firstFirewallCohortProof(wave, 0))
		if run.Snapshot().State["wave"] != float64(wave) {
			t.Fatal("one group or its duplicate cleared both Knight types", wave)
		}
		send("strike.actor.cohort.dead", firstFirewallCohortProof(wave, 1))
		if run.Snapshot().State["wave"] != float64(wave+1) {
			t.Fatal("both finite formation deaths failed to advance the wave", wave)
		}
	}
	if run.Snapshot().State["phase"] != "boss" || run.Snapshot().State["completed"] == true {
		t.Fatal("wave clear failed to release the boss or completed without it")
	}
	send("strike.actor", map[string]any{"name": "kandorak", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("an unbound retired getter completed the mission")
	}
	send("strike.actor", map[string]any{"name": "kandorak", "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 10, "retired": false})
	send("strike.actor", map[string]any{"name": "kandorak", "sequence": 3, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": false})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("quantized zero without a lethal report completed the mission")
	}
	send("strike.actor.killed", map[string]any{"name": "kandorak", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "currentLifetimeSequence": 3, "terminalSerial": 91})
	if run.Snapshot().State["completed"] != true {
		t.Fatal("current bound boss death did not complete the mission")
	}
}

func TestFirstFirewallWipeRearmsTheConsoleWithoutPartialWaveCredit(t *testing.T) {
	run, send := authoredMissionTrial(t, game.FirstFirewallDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	send("strike.trigger", map[string]any{"name": "bunker"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "console"})
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	before := run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": before["sceneEpoch"].(float64) + 1})
	after := run.Snapshot().State
	if after["interrupted"] == true || after["phase"] != "console" || after["wave"] != float64(0) {
		t.Fatal("wipe did not reset the incomplete defense", after)
	}
	send("strike.trigger", map[string]any{"name": "console"})
	if run.Snapshot().State["phase"] != "waves" {
		t.Fatal("console did not permit another attempt")
	}
}

func TestFirstFirewallOrdinaryRespawnRequiresFreshFormationDeathProof(t *testing.T) {
	run, send := authoredMissionTrial(t, game.FirstFirewallDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	send("strike.trigger", map[string]any{"name": "bunker"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "console"})
	send("strike.actor.cohort.dead", firstFirewallCohortProof(0, 0))
	old := run.Snapshot().State
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("player.respawned", nil)
	state := run.Snapshot().State
	if state["phase"] != "console" || state["wave"] != float64(0) ||
		len(state["actors"].(map[string]any)) != 0 || len(state["squads"].(map[string]any)) != 0 ||
		len(state["clearedCohorts"].(map[string]any)) != 0 {
		t.Fatal("ordinary respawn retained a partially killed formation", state)
	}
	send("strike.trigger", map[string]any{"name": "console"})
	proof := firstFirewallCohortProof(0, 0)
	proof["observationEpoch"] = old["observationEpoch"]
	send("strike.actor.cohort.dead", proof)
	if len(run.Snapshot().State["clearedCohorts"].(map[string]any)) != 0 {
		t.Fatal("previous observation epoch restored a cohort after respawn")
	}
}

func firstFirewallCohortProof(wave, kind int) map[string]any {
	group := game.FirstFirewallWaveCohorts()[wave][kind]
	actors := make(map[string]any, len(group.Actors))
	serials := make([]int, len(group.Actors))
	for index, name := range group.Actors {
		actors[name] = map[string]any{"generation": 1, "liveSequence": 1, "retiredZeroSequence": 2}
		serials[index] = 1 + wave*16 + kind*8 + index
	}
	return map[string]any{"id": group.ID, "trusted": true, "authorityGeneration": 1,
		"actors": actors, "terminalSerials": serials}
}
