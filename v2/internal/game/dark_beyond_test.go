package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var darkBeyondResidents = []string{"interior-back-1", "interior-back-2", "interior-back-3", "interior-melee",
	"interior-front-1", "interior-front-2", "interior-front-3", "interior-captain"}
var darkBeyondHive = []string{"gate-knight", "gate-acolyte-a", "gate-acolyte-b", "gate-acolyte-c",
	"gate-thrall-a", "gate-thrall-b", "gate-thrall-c"}

func darkBeyondKill(send func(string, map[string]any), name string, generation int) {
	send("strike.actor", map[string]any{"name": name, "sequence": 1, "authorityGeneration": generation,
		"generation": generation, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": generation,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": name, "sequence": 2, "authorityGeneration": generation,
		"generation": generation, "bodyVitality": 0, "retired": true})
}

func TestDarkBeyondOrderedInteractionsMovieDeathAndCompletion(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.DarkBeyondDefinition())
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want %s", got, want)
		}
	}
	clear := func(name string, counts []int) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "authorityGeneration": 1,
			"generation": 1, "quota": counts, "consumedByTemplate": counts})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.interaction", map[string]any{"name": "final-ghost"})
	send("dark-beyond.guardian-cinematic-retired", nil)
	phase("reach-accelerator")
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	phase("scan-accelerator")
	if len(runtime.Snapshot().State["clearedActors"].(map[string]any)) != 0 {
		t.Fatal("scan availability fabricated resident deaths")
	}
	for _, name := range darkBeyondResidents {
		darkBeyondKill(send, name, 1)
	}
	phase("scan-accelerator")
	if len(runtime.Snapshot().State["clearedActors"].(map[string]any)) != 0 {
		t.Fatal("unallocated pre-scan actors earned historical deaths")
	}
	send("strike.interaction", map[string]any{"name": "accelerator-scan"})
	send("strike.interaction", map[string]any{"name": "accelerator-scan"})
	phase("accelerator-defense")
	clear("sq_drop_d", []int{3, 1, 1, 1})
	if runtime.Snapshot().State["defenseWave"] != float64(1) {
		t.Fatal("later cohort skipped first defense")
	}
	clear("sq_drop_initial", []int{3, 1})
	clear("sq_drop_d", []int{3, 1, 1, 1})
	phase("reach-anchor")
	send("strike.interaction", map[string]any{"name": "anchor-scan"})
	if runtime.Snapshot().State["anchorScanned"] == true {
		t.Fatal("foreign scene accepted anchor interaction")
	}
	send("strike.scene.ready", map[string]any{"id": "anchor"})
	send("strike.interaction", map[string]any{"name": "anchor-scan"})
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.interaction", map[string]any{"name": "dead-guardian"})
	phase("guardian-cinematic")
	for _, name := range darkBeyondHive {
		darkBeyondKill(send, name, 1)
	}
	phase("guardian-cinematic")
	send("dark-beyond.guardian-cinematic-retired", nil)
	send("dark-beyond.guardian-cinematic-retired", nil)
	phase("temple-hive")
	for _, name := range darkBeyondHive {
		darkBeyondKill(send, name, 1)
	}
	phase("temple-court")
	send("strike.interaction", map[string]any{"name": "final-ghost"})
	clear("sq_court_low_b", []int{3, 1})
	send("strike.actor", map[string]any{"name": "vurok", "sequence": 1, "authorityGeneration": 1,
		"generation": 1, "bodyVitality": 0, "retired": true})
	phase("temple-court") // Default retirement and quota cannot replace Wizard death.
	send("strike.actor", map[string]any{"name": "vurok", "sequence": 2, "authorityGeneration": 1,
		"generation": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "vurok", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	phase("temple-court")
	send("strike.actor", map[string]any{"name": "vurok", "sequence": 3, "authorityGeneration": 1,
		"generation": 1, "bodyVitality": 0, "retired": true})
	phase("collect-ghost")
	send("strike.interaction", map[string]any{"name": "wrong-ghost"})
	phase("collect-ghost")
	send("strike.interaction", map[string]any{"name": "final-ghost"})
	send("strike.interaction", map[string]any{"name": "final-ghost"})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "strike.quest.credit" || command.Type == "cinematic.activate" {
			counts[command.Type]++
		}
		if command.Type == "activity.xp" {
			t.Fatal("unproved per-kill XP was emitted")
		}
	}
	for _, kind := range []string{"activity.complete", "activity.results", "strike.quest.credit", "cinematic.activate"} {
		if counts[kind] != 1 {
			t.Fatalf("%s emitted %d times", kind, counts[kind])
		}
	}
}

func TestDarkBeyondResumeAndSceneReentryRetainEarnedActorsOnly(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.DarkBeyondDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	send("strike.interaction", map[string]any{"name": "accelerator-scan"})
	darkBeyondKill(send, darkBeyondResidents[0], 1)
	send("combat.report", map[string]any{"kind": "kill", "primary": true, "xp": 100})
	old := runtime.Snapshot().State
	send("strike.observation.restarted", nil)
	send("strike.actor.killed", map[string]any{"name": darkBeyondResidents[1], "authorityGeneration": 1,
		"killed": true, "epoch": old["sceneEpoch"], "observationEpoch": old["observationEpoch"]})
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	state := runtime.Snapshot().State
	if state["sceneEpoch"] != old["sceneEpoch"] || state["observationEpoch"] != float64(1) ||
		state["clearedActors"].(map[string]any)[darkBeyondResidents[0]] != true ||
		state["clearedActors"].(map[string]any)[darkBeyondResidents[1]] == true ||
		state["stats"].(map[string]any)["kills"] != float64(1) {
		t.Fatal("Resume lost earnings or imported old actor evidence", state)
	}
	send("strike.scene.ready", map[string]any{"id": "route-2"})
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	if runtime.Snapshot().State["clearedActors"].(map[string]any)[darkBeyondResidents[0]] != true {
		t.Fatal("ordinary scene reentry erased earned actor death")
	}
	for _, name := range darkBeyondResidents[1:] {
		darkBeyondKill(send, name, 2)
	}
	if runtime.Snapshot().State["phase"] != "accelerator-defense" {
		t.Fatal("resident combat skipped the current defense")
	}
}

func TestDarkBeyondScanBeforeResidentDeathAndReentry(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.DarkBeyondDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	before := runtime.Snapshot().State
	if before["phase"] != "scan-accelerator" || before["defenseWave"] != float64(0) {
		t.Fatal("fresh arrival did not offer the scan before combat", before)
	}
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "defense-1" {
			t.Fatal("arrival started defense without an owned scan")
		}
	}
	send("strike.interaction", map[string]any{"name": "accelerator-scan", "scene": "temple"})
	send("strike.interaction", map[string]any{"name": "wrong-console"})
	send("strike.interaction", map[string]any{"name": "accelerator-scan", "epoch": float64(-1)})
	if runtime.Snapshot().State["defenseWave"] != float64(0) {
		t.Fatal("foreign, wrong or stale scan started defense")
	}
	send("strike.observation.restarted", nil)
	send("strike.interaction", map[string]any{"name": "accelerator-scan", "scene": "accelerator",
		"epoch": before["sceneEpoch"], "observationEpoch": before["observationEpoch"]})
	if runtime.Snapshot().State["defenseWave"] != float64(0) {
		t.Fatal("old observation scanned while awaiting fresh admission")
	}
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	send("strike.scene.ready", map[string]any{"id": "route-2"})
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	if runtime.Snapshot().State["phase"] != "scan-accelerator" ||
		len(runtime.Snapshot().State["clearedActors"].(map[string]any)) != 0 {
		t.Fatal("reentry required or fabricated resident deaths")
	}
	send("strike.interaction", map[string]any{"name": "accelerator-scan"})
	send("strike.interaction", map[string]any{"name": "accelerator-scan"})
	state := runtime.Snapshot().State
	if state["phase"] != "accelerator-defense" || state["defenseWave"] != float64(1) {
		t.Fatal("owned scan did not start exactly the first defense", state)
	}
	defenses := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "defense-1" {
			defenses++
		}
	}
	if defenses != 1 {
		t.Fatal("duplicate scan repeated first defense", defenses)
	}
}
