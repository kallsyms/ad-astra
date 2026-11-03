package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func shrineOryxTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.ShrineOryxDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	return run, send
}

func shrineOryxReachBoss(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := shrineOryxTrial(t)
	worldsGraveDestroy(send, "frigoris", false)
	// Retain the authored onward route through the Circle and Hall of Wisdom.
	// Jumping directly to the Shrine omits the scene that owns the earned gate
	// restoration; scene admission alone does not prove an open endpoint.
	send("strike.scene.ready", map[string]any{"id": "route-14"})
	send("strike.scene.ready", map[string]any{"id": "wisdom"})
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.trigger", map[string]any{"name": "shrine-approach"})
	for _, name := range []string{"sq_chamber_trooper_a", "sq_chamber_trooper_b"} {
		chamberNightQuota(send, name, 1, 1, []int{1, 1, 1})
	}
	if run.Snapshot().State["phase"] != "weaken-shrine" {
		t.Fatal("finite current chamber clear did not enable Ghost")
	}
	send("strike.interaction", map[string]any{"name": "ghost"})
	if run.Snapshot().State["phase"] != "kill-sardok" {
		t.Fatal("actual owned Ghost did not enable the distinct boss")
	}
	return run, send
}

func TestShrineOryxBaronDeathNeedsCurrentCorroboration(t *testing.T) {
	run, send := shrineOryxTrial(t)
	send("strike.actor.killed", map[string]any{"name": "frigoris", "authorityGeneration": 1})
	send("strike.actor", map[string]any{"name": "frigoris", "generation": 1,
		"authorityGeneration": 1, "sequence": 1, "retired": true, "vitality": 0})
	if run.Snapshot().State["frigorisDefeated"] == true {
		t.Fatal("dead-first or unqualified terminal became a Baron clear")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	worldsGraveDestroy(send, "frigoris", false)
	if run.Snapshot().State["frigorisDefeated"] != true || run.Snapshot().State["phase"] != "find-shrine" {
		t.Fatal("fresh actual lifetime did not earn the Baron transition")
	}
}

func TestShrineOryxGhostRequiresArrivalAndTwoCurrentCohorts(t *testing.T) {
	run, send := shrineOryxTrial(t)
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.trigger", map[string]any{"name": "shrine-approach"})
	send("strike.interaction", map[string]any{"name": "ghost"})
	if run.Snapshot().State["shrineReached"] == true || run.Snapshot().State["ghostDeployed"] == true {
		t.Fatal("future scene borrowed an absent Baron prerequisite")
	}
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	worldsGraveDestroy(send, "frigoris", false)
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.trigger", map[string]any{"name": "shrine-approach", "observationEpoch": -1})
	send("strike.interaction", map[string]any{"name": "ghost"})
	if run.Snapshot().State["ghostDeployed"] == true {
		t.Fatal("old observation or unearned quota exposed Ghost")
	}
	send("strike.trigger", map[string]any{"name": "shrine-approach"})
	chamberNightQuota(send, "sq_chamber_trooper_a", 1, 1, []int{1, 1, 1})
	chamberNightQuota(send, "sq_chamber_trooper_a", 1, 1, []int{1, 1, 1})
	send("strike.interaction", map[string]any{"name": "ghost"})
	if run.Snapshot().State["chamberCleared"] == true || run.Snapshot().State["ghostDeployed"] == true {
		t.Fatal("duplicate first cohort replaced the distinct second clear")
	}
	chamberNightQuota(send, "sq_chamber_trooper_b", 1, 1, []int{1, 1, 1})
	send("strike.interaction", map[string]any{"name": "ghost"})
	if run.Snapshot().State["ghostDeployed"] != true {
		t.Fatal("ordered current prerequisites did not accept Ghost")
	}
}

func TestShrineOryxSardokAndCoreRemovalNeverInventCompletion(t *testing.T) {
	run, send := shrineOryxReachBoss(t)
	worldsGraveDestroy(send, "sardok", false)
	if run.Snapshot().State["phase"] != "destroy-shrine" || run.Snapshot().State["sardokDefeated"] != true {
		t.Fatal("Sardok did not expose the distinct final core objective")
	}
	send("strike.object", map[string]any{"name": "core", "generation": 1,
		"authorityGeneration": 1, "sequence": 1, "hasLiveEntity": true, "boundDead": false})
	send("strike.object", map[string]any{"name": "core", "generation": 1,
		"authorityGeneration": 1, "sequence": 2, "hasLiveEntity": false, "boundDead": true})
	if run.Snapshot().State["coreRemovalObserved"] != true {
		t.Fatal("fresh same-generation removal diagnostic was not retained")
	}
	if run.Snapshot().State["completed"] == true {
		t.Fatal("allocation disappearance completed the Shrine")
	}
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "strike.quest.credit" {
			t.Fatal("unqualified final terminal emitted an earned effect", command.Type)
		}
	}
}

func TestShrineOryxResumePreservesEarnedStepsAndInvalidatesCoreWitness(t *testing.T) {
	run, send := shrineOryxReachBoss(t)
	worldsGraveDestroy(send, "sardok", false)
	send("strike.object", map[string]any{"name": "core", "generation": 1,
		"authorityGeneration": 1, "sequence": 5, "hasLiveEntity": true, "boundDead": false})
	send("strike.observation.restarted", nil)
	send("strike.object", map[string]any{"name": "core", "generation": 1,
		"authorityGeneration": 1, "sequence": 6, "hasLiveEntity": false, "boundDead": true})
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.object", map[string]any{"name": "core", "generation": 2,
		"authorityGeneration": 2, "sequence": 7, "hasLiveEntity": false, "boundDead": true})
	state := run.Snapshot().State
	if state["frigorisDefeated"] != true || state["ghostDeployed"] != true || state["sardokDefeated"] != true ||
		state["phase"] != "destroy-shrine" || state["coreLive"] != nil || state["coreRemovalObserved"] == true || state["completed"] == true {
		t.Fatal("Resume imported old core proof or discarded earned steps")
	}
}
