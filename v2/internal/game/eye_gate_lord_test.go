package game_test

import (
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func gateLordTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.EyeGateLordDefinition())
	send("activity.ready", nil)
	return run, send
}

func gateLordQuota(send func(string, map[string]any), name string, quota []int) {
	send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
}

func gateLordKill(send func(string, map[string]any), name string) {
	send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func gateLordScanTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := gateLordTrial(t)
	send("strike.scene.ready", map[string]any{"id": "citadel"})
	gateLordQuota(send, "conflux-guards", []int{1, 2})
	send("strike.interaction", map[string]any{"name": "scan-node", "token": 0xaf82b1e0, "serial": 1, "authorityGeneration": 1})
	return run, send
}

func gateLordGateProof() map[string]any {
	actors := map[string]any{}
	for _, name := range []string{"gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06"} {
		actors[name] = map[string]any{"generation": 1, "liveSequence": 2, "retiredZeroSequence": 3}
	}
	return map[string]any{"id": "transfer-gates", "trusted": true, "authorityGeneration": 1,
		"terminalSerials": []int{10, 11, 12, 13, 14, 15}, "actors": actors}
}

func gateLordSummonTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := gateLordScanTrial(t)
	send("strike.scene.ready", map[string]any{"id": "campus"})
	send("strike.actor.cohort.dead", gateLordGateProof())
	gateLordQuota(send, "hydra", []int{1})
	send("strike.scene.ready", map[string]any{"id": "steps"})
	send("strike.trigger", map[string]any{"name": "top-stairs", "serial": 2})
	return run, send
}

func TestEyeGateLordConfluxNeedsGuardsCurrentSceneAndExactInteraction(t *testing.T) {
	run, send := gateLordTrial(t)
	send("strike.interaction", map[string]any{"name": "scan-node", "token": 0xaf82b1e0, "serial": 1, "authorityGeneration": 1})
	send("strike.scene.ready", map[string]any{"id": "citadel"})
	send("strike.interaction", map[string]any{"name": "scan-node", "token": 0xaf82b1e0, "serial": 1, "authorityGeneration": 1})
	if run.Snapshot().State["scanned"] == true {
		t.Fatal("scan bypassed current guards")
	}
	gateLordQuota(send, "conflux-guards", []int{1, 2})
	for _, data := range []map[string]any{
		{"token": 0xaf82b1e1, "serial": 1, "authorityGeneration": 1},
		{"token": 0xaf82b1e0, "serial": 0, "authorityGeneration": 1},
		{"token": 0xaf82b1e0, "serial": 1, "authorityGeneration": 0},
		{"token": 0xaf82b1e0, "serial": 1, "authorityGeneration": 1, "observationEpoch": -1},
	} {
		data["name"] = "scan-node"
		send("strike.interaction", data)
		if run.Snapshot().State["scanned"] == true {
			t.Fatal("invalid scan admitted", data)
		}
	}
	send("strike.interaction", map[string]any{"name": "scan-node", "token": 0xaf82b1e0, "serial": 2, "authorityGeneration": 1})
	if run.Snapshot().State["scanned"] != true || run.Snapshot().State["phase"] != "find-steps" {
		t.Fatal("actual scoped scan did not release travel")
	}
}

func TestEyeGateLordSixCurrentGateTerminalsAndHydraAreSeparate(t *testing.T) {
	run, send := gateLordScanTrial(t)
	send("strike.scene.ready", map[string]any{"id": "campus"})
	gateLordQuota(send, "hydra", []int{1})
	bad := gateLordGateProof()
	bad["terminalSerials"] = []int{10, 11, 12, 13, 14, 14}
	send("strike.actor.cohort.dead", bad)
	if run.Snapshot().State["campusCleared"] == true {
		t.Fatal("duplicate serial substituted for sixth gate")
	}
	bad = gateLordGateProof()
	bad["actors"].(map[string]any)["gate-06"] = map[string]any{"generation": 1, "liveSequence": 2, "retiredZeroSequence": 2}
	send("strike.actor.cohort.dead", bad)
	if run.Snapshot().State["campusCleared"] == true {
		t.Fatal("retirement without newer getter substituted for gate terminal")
	}
	send("strike.actor.cohort.dead", gateLordGateProof())
	if run.Snapshot().State["campusCleared"] != true {
		t.Fatal("six source-scoped gate terminals and Hydra did not clear Campus")
	}
	run, send = gateLordScanTrial(t)
	send("strike.scene.ready", map[string]any{"id": "campus"})
	send("strike.actor.cohort.dead", gateLordGateProof())
	if run.Snapshot().State["campusCleared"] == true {
		t.Fatal("gate proof skipped Hydra")
	}
}

func TestEyeGateLordSummonNeedsSummitThenNonemptyPillarOccupancy(t *testing.T) {
	run, send := gateLordScanTrial(t)
	send("strike.scene.ready", map[string]any{"id": "steps"})
	send("strike.trigger", map[string]any{"name": "top-stairs", "serial": 2})
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 1, "count": 1})
	if run.Snapshot().State["summoned"] == true {
		t.Fatal("distant scene skipped Campus")
	}
	run, send = gateLordSummonTrial(t)
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 1, "count": 0, "all": true})
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 1, "count": 1})
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 2, "count": 1, "observationEpoch": -1})
	if run.Snapshot().State["summoned"] == true {
		t.Fatal("empty, repeated or stale monitor summoned the boss")
	}
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 2, "count": 1})
	if run.Snapshot().State["summoned"] != true || run.Snapshot().State["phase"] != "kill-gate-lord" {
		t.Fatal("fresh pillar occupancy did not summon")
	}
}

func TestEyeGateLordCurrentFixedZydronCompletionAndResultsOnce(t *testing.T) {
	run, send := gateLordSummonTrial(t)
	send("strike.actor.killed", map[string]any{"name": "zydron", "authorityGeneration": 1, "killed": true})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("premature boss report skipped summon")
	}
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 1, "count": 1})
	gateLordKill(send, "zydron")
	gateLordKill(send, "zydron")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
		if command.Type == "activity.complete" && command.Objective != "eye-of-a-gate-lord" {
			t.Fatal("noncanonical completion kind")
		}
	}
	if run.Snapshot().State["phase"] != "postgame" || counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("repeat terminal/countdown duplicated completion", counts)
	}
}

func TestEyeGateLordRejoinPreservesEarnedScanAndGateGroup(t *testing.T) {
	run, send := gateLordSummonTrial(t)
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 7, "count": 0})
	send("strike.observation.restarted", nil)
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 1, "count": 1})
	send("strike.scene.ready", map[string]any{"id": "steps"})
	state := run.Snapshot().State
	if state["scanned"] != true || state["gatesCleared"] != true || state["campusCleared"] != true || state["topReached"] != true || state["summoned"] == true || state["phase"] != "summon" {
		t.Fatal("rejoin lost earned boundaries or admitted stale occupancy", state)
	}
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 1, "count": 1})
	if run.Snapshot().State["summoned"] != true {
		t.Fatal("fresh observation retained the previous monitor sequence")
	}
}

func gateLordApproachTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := gateLordScanTrial(t)
	send("strike.scene.ready", map[string]any{"id": "campus"})
	send("strike.actor.cohort.dead", gateLordGateProof())
	gateLordQuota(send, "hydra", []int{1})
	send("strike.scene.ready", map[string]any{"id": "steps"})
	return run, send
}

func gateLordApproachActivations(run *game.Instance, id string) int {
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && strings.TrimPrefix(strings.TrimPrefix(command.Objective, "resume/"), "restart/") == id {
			count++
		}
	}
	return count
}

func TestEyeGateLordOptionalAscentNeedsOwnCurrentVolumeAndAcceptsReorderedOverlap(t *testing.T) {
	run, send := gateLordTrial(t)
	send("strike.scene.ready", map[string]any{"id": "steps"})
	send("strike.trigger", map[string]any{"name": "steps-top", "serial": 1})
	if run.Snapshot().State["stepsTopReached"] == true {
		t.Fatal("a distant steps report skipped the earned Campus prerequisite")
	}
	run, send = gateLordApproachTrial(t)
	send("strike.trigger", map[string]any{"name": "steps-mid", "serial": 2, "observationEpoch": -1})
	send("strike.squad", map[string]any{"name": "optional:sq_mid_hill_snipers", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	if run.Snapshot().State["stepsMidReached"] == true || run.Snapshot().State["clearedGroups"].(map[string]any)["sq_mid_hill_snipers"] == true {
		t.Fatal("stale volume or quota before its own entry earned support")
	}
	// The source volumes overlap. Top can arrive first in one client frame;
	// its accepted entry must not need a second edge after the mid report.
	send("strike.trigger", map[string]any{"name": "steps-top", "serial": 3})
	send("strike.trigger", map[string]any{"name": "steps-top", "serial": 4})
	send("strike.trigger", map[string]any{"name": "steps-mid", "serial": 5})
	send("strike.trigger", map[string]any{"name": "steps-mid", "serial": 6})
	if state := run.Snapshot().State; state["stepsTopReached"] != true || state["stepsMidReached"] != true || state["phase"] != "ascend-steps" ||
		gateLordApproachActivations(run, "steps-top") != 1 || gateLordApproachActivations(run, "steps-mid") != 1 {
		t.Fatal("reordered overlapping entry was lost or repeated entry restarted support", state)
	}
	send("strike.trigger", map[string]any{"name": "top-stairs", "serial": 7})
	if run.Snapshot().State["phase"] != "summon" || run.Snapshot().State["summoned"] == true {
		t.Fatal("optional approach altered the mandatory summit/pillar gate")
	}
	send("strike.monitor", map[string]any{"name": "pillar", "sequence": 1, "count": 1})
	send("strike.trigger", map[string]any{"name": "steps-top", "serial": 8})
	if run.Snapshot().State["phase"] != "kill-gate-lord" || gateLordApproachActivations(run, "steps-top") != 2 {
		t.Fatal("optional deaths became mandatory or a post-summon report restarted support")
	}
}

func TestEyeGateLordOptionalAscentPartialClearRestoresWithoutReearning(t *testing.T) {
	run, send := gateLordApproachTrial(t)
	send("strike.trigger", map[string]any{"name": "steps-mid", "serial": 11})
	gateLordQuota(send, "optional:sq_mid_hill_snipers", []int{1})
	send("strike.trigger", map[string]any{"name": "steps-top", "serial": 12})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "steps"})
	send("strike.squad", map[string]any{"name": "optional:sq_top_hill01", "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "observationEpoch": -1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("combat.report", map[string]any{"kind": "death", "solo": true, "serial": 41, "character": "guardian"})
	state := run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	state = run.Snapshot().State
	cleared := state["clearedGroups"].(map[string]any)
	if state["stepsMidReached"] != true || state["stepsTopReached"] != true || cleared["sq_mid_hill_snipers"] != true || cleared["sq_top_hill01"] == true || state["summoned"] == true {
		t.Fatal("partial optional clear was lost or stale progress accepted after restore", state)
	}
}
