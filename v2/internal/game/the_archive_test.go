package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var archiveHallQuotas = map[string][]int{
	"sq_downstairs_shanks": {1}, "sq_downstairs01": {1, 1}, "sq_downstairs02": {1, 1},
	"sq_back_mc": {1}, "sq_anchor_vault01": {0, 1}, "sq_anchor_vault02": {1}, "sq_upper_sniper": {1},
}

var archiveDefenseQuotas = []map[string][]int{
	{"sq_wave0_f1": {1}, "sq_wave0_f2": {1}, "sq_wave1_f1": {1}, "sq_wave1_f2": {1}, "sq_wave1_f3": {1}, "sq_wave1_f4": {1}},
	{"sq_wave2_f1": {1, 1}, "sq_wave2_f2": {1}, "sq_wave2_f3": {1, 1}, "sq_wave2_f4": {1, 1}, "sq_int1_f1": {1}, "sq_int1_f2": {1}, "sq_int1_f3": {1}, "sq_int1_f4": {1}, "sq_int1_f5": {1}},
	{"sq_wave3_f1": {1}, "sq_wave3_f2": {1}, "sq_wave3_f3": {1}, "sq_wave3_f4": {1}, "sq_wave3_f5": {1}, "sq_int2_f1": {1}, "sq_int2_f2": {1}, "sq_int2_f3": {1}, "sq_int2_f4": {1}, "sq_int2_f6": {1}},
	{"sq_wave4_f1": {0, 1, 1}, "sq_wave4_f2": {1, 1}, "sq_wave4_f3": {1}, "sq_wave4_f4": {1, 1}, "sq_wave4_f5": {1}, "sq_wave4_f6": {1}},
}

func archiveClear(send func(string, map[string]any), groups map[string][]int) {
	for name, quota := range groups {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
	}
}

func archiveKill(send func(string, map[string]any), name string) {
	send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func archiveHallTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.TheArchiveDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hall"})
	return run, send
}

func archiveVaultTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := archiveHallTrial(t)
	archiveClear(send, archiveHallQuotas)
	archiveKill(send, "hall-captain")
	send("strike.interaction", map[string]any{"name": "access"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.interaction", map[string]any{"name": "core"})
	return run, send
}

func TestTheArchiveHallRequiresCurrentFixedCaptainAndActualAccess(t *testing.T) {
	run, send := archiveHallTrial(t)
	send("strike.interaction", map[string]any{"name": "access"})
	archiveClear(send, archiveHallQuotas)
	send("strike.actor", map[string]any{"name": "hall-captain", "sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	send("strike.actor.killed", map[string]any{"name": "hall-captain", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true})
	if run.Snapshot().State["hallCleared"] == true || run.Snapshot().State["accessOpened"] == true {
		t.Fatal("default unbound zero or premature interaction skipped the fixed captain")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "hall"})
	archiveKill(send, "hall-captain")
	if run.Snapshot().State["phase"] != "access" || run.Snapshot().State["accessOpened"] == true {
		t.Fatal("corroborated captain death did not expose the actual access interaction")
	}
	send("strike.interaction", map[string]any{"name": "access", "epoch": -1})
	if run.Snapshot().State["accessOpened"] == true {
		t.Fatal("stale interaction opened access")
	}
	send("strike.interaction", map[string]any{"name": "access"})
	if run.Snapshot().State["phase"] != "reach-vault" || run.Snapshot().State["accessOpened"] != true {
		t.Fatal("current owned access did not release Vault travel")
	}
}

func TestTheArchiveBothRepairsFixedActorsAndExtractionCompleteOnce(t *testing.T) {
	run, send := archiveVaultTrial(t)
	for _, name := range []string{"repair-1", "repair-2", "extract"} {
		send("strike.interaction", map[string]any{"name": name})
	}
	archiveClear(send, archiveDefenseQuotas[0])
	if run.Snapshot().State["phase"] != "repair-1" {
		t.Fatal("first cohort did not stop at the first repair")
	}
	send("strike.interaction", map[string]any{"name": "repair-2"})
	send("strike.interaction", map[string]any{"name": "repair-1"})
	archiveClear(send, archiveDefenseQuotas[1])
	if run.Snapshot().State["phase"] != "repair-2" {
		t.Fatal("second cohort did not stop at the second repair")
	}
	send("strike.interaction", map[string]any{"name": "repair-2"})
	archiveClear(send, archiveDefenseQuotas[2])
	archiveKill(send, "vault-vandal-1")
	if run.Snapshot().State["defenseWave"] != float64(3) {
		t.Fatal("one fixed Vandal or quotas skipped the other fixed actor")
	}
	archiveKill(send, "vault-vandal-2")
	archiveClear(send, archiveDefenseQuotas[3])
	if run.Snapshot().State["defenseComplete"] == true {
		t.Fatal("final quotas substituted for the fixed servitor")
	}
	archiveKill(send, "vault-servitor")
	if run.Snapshot().State["phase"] != "extract" || run.Snapshot().State["completed"] == true {
		t.Fatal("last death bypassed actual extraction")
	}
	send("strike.interaction", map[string]any{"name": "core"})
	send("strike.interaction", map[string]any{"name": "extract"})
	send("strike.interaction", map[string]any{"name": "extract"})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
		if command.Type == "strike.quest.credit" || command.Type == "activity.xp" {
			t.Fatal("unbound quest or per-kill XP was manufactured", command)
		}
	}
	if run.Snapshot().State["phase"] != "postgame" || counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("extraction/countdown duplicated completion", counts)
	}
}

func TestTheArchiveReentryPreservesRepairsAndClearedCohorts(t *testing.T) {
	run, send := archiveVaultTrial(t)
	archiveClear(send, archiveDefenseQuotas[0])
	send("strike.interaction", map[string]any{"name": "repair-1"})
	archiveClear(send, archiveDefenseQuotas[1])
	send("strike.scene.ready", map[string]any{"id": "hall"})
	send("strike.observation.restarted", nil)
	send("strike.interaction", map[string]any{"name": "repair-2"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	state := run.Snapshot().State
	if state["phase"] != "repair-2" || state["hallCleared"] != true || state["accessOpened"] != true || state["ghostDeployed"] != true {
		t.Fatal("scene travel/reentry lost the earned second repair boundary", state)
	}
	before := len(run.Snapshot().Pending)
	send("strike.interaction", map[string]any{"name": "repair-2", "observationEpoch": -1})
	if len(run.Snapshot().Pending) != before {
		t.Fatal("stale repair advanced the resumed mission")
	}
	send("strike.interaction", map[string]any{"name": "repair-2"})
	if run.Snapshot().State["defenseWave"] != float64(3) {
		t.Fatal("fresh repair did not resume the correct later cohort")
	}
}

func TestTheArchiveSoloRetryKeepsEarnedAccessAndEarlierWaves(t *testing.T) {
	run, send := archiveVaultTrial(t)
	archiveClear(send, archiveDefenseQuotas[0])
	send("strike.interaction", map[string]any{"name": "repair-1"})
	send("combat.report", map[string]any{"kind": "death", "solo": true, "serial": 17, "character": "guardian"})
	state := run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	if after := run.Snapshot().State; after["defenseWave"] != float64(2) || after["accessOpened"] != true || after["stats"].(map[string]any)["deaths"] != float64(1) {
		t.Fatal("retry discarded earned access or replayed the first cohort", after)
	}
}
