package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func chamberNightTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.ChamberNightDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hellmouth"})
	return run, send
}

func chamberNightReachRitual(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := chamberNightTrial(t)
	for _, name := range []string{"crack-b", "crack-a"} {
		send("strike.interaction", map[string]any{"name": name})
	}
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.trigger", map[string]any{"name": "gate-approach"})
	send("chamber-night.gate-cinematic-retired", nil)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	send("strike.trigger", map[string]any{"name": "ritual-approach"})
	if run.Snapshot().State["phase"] != "kill-witches" {
		t.Fatal("ordered real policy prerequisites did not enable Witches")
	}
	return run, send
}

func chamberNightQuota(send func(string, map[string]any), name string, generation, sequence int, counts []int) {
	send("strike.squad", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation,
		"sequence": sequence, "quota": counts, "consumedByTemplate": counts})
}

func chamberNightReachTelthor(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := chamberNightReachRitual(t)
	for _, name := range []string{"witch-c", "witch-a", "witch-b"} {
		worldsGraveDestroy(send, name, name == "witch-a")
	}
	for _, group := range []struct {
		name   string
		counts []int
	}{
		{"sq_thrall", []int{3}}, {"sq_knights_a", []int{1, 1, 1, 1}}, {"sq_troopers_a", []int{2}},
		{"sq_thrall_exploders_b1", []int{1, 1}}, {"sq_knights_b", []int{1, 1}}, {"sq_troopers_b", []int{2}},
	} {
		chamberNightQuota(send, group.name, 1, 1, group.counts)
	}
	if run.Snapshot().State["wave"] != float64(3) {
		t.Fatal("finite current cohorts did not reach Telthor")
	}
	return run, send
}

func TestChamberNightTwoDistinctCurrentCracksBeforeGateMovie(t *testing.T) {
	run, send := chamberNightTrial(t)
	send("strike.interaction", map[string]any{"name": "crack-a", "observationEpoch": -1})
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.trigger", map[string]any{"name": "gate-approach"})
	if run.Snapshot().State["movieRequested"] == true {
		t.Fatal("future Temple approach borrowed absent scans")
	}
	send("strike.scene.ready", map[string]any{"id": "hellmouth"})
	send("strike.interaction", map[string]any{"name": "crack-a"})
	send("strike.interaction", map[string]any{"name": "crack-a"})
	if run.Snapshot().State["phase"] != "scan-cracks" {
		t.Fatal("duplicate first crack replaced the distinct second scan")
	}
	send("strike.observation.restarted", nil)
	send("strike.interaction", map[string]any{"name": "crack-b"})
	send("strike.scene.ready", map[string]any{"id": "hellmouth"})
	if run.Snapshot().State["cracks"].(map[string]any)["crack-a"] != true {
		t.Fatal("Resume discarded a completed owned scan")
	}
	send("strike.interaction", map[string]any{"name": "crack-b"})
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.trigger", map[string]any{"name": "gate-approach"})
	if run.Snapshot().State["phase"] != "gate-cinematic" || run.Snapshot().State["movieRetired"] == true {
		t.Fatal("current approach did not request a still-unearned movie")
	}
	send("strike.scene.ready", map[string]any{"id": "gate-movie"})
	starts := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "cinematic.activate" {
			starts++
		}
	}
	if starts != 1 {
		t.Fatal("new movie manager duplicated its own activation", starts)
	}
	send("chamber-night.gate-cinematic-retired", nil)
	send("strike.scene.ready", map[string]any{"id": "temple"})
	if run.Snapshot().State["phase"] != "reach-grave" || run.Snapshot().State["movieRetired"] != true {
		t.Fatal("retirement did not earn the ordinary Temple return")
	}
}

func TestChamberNightThreeDistinctWitchesRequireQualifiedDestruction(t *testing.T) {
	run, send := chamberNightReachRitual(t)
	send("strike.actor", map[string]any{"name": "witch-a", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	if run.Snapshot().State["clearedActors"].(map[string]any)["witch-a"] == true {
		t.Fatal("default retired zero became a Witch death")
	}
	for _, name := range []string{"witch-b", "witch-c"} {
		worldsGraveDestroy(send, name, true)
	}
	worldsGraveDestroy(send, "witch-b", true)
	if run.Snapshot().State["witchesCleared"] == true {
		t.Fatal("two distinct members and a duplicate cleared all Witches")
	}
	// A fresh nonretired sequence followed by a legitimate current terminal
	// and newer retired zero covers the one-shot path without positive BODY.
	send("strike.actor", map[string]any{"name": "witch-a", "sequence": 3, "generation": 2,
		"authorityGeneration": 2, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "witch-a", "authorityGeneration": 2,
		"killed": true, "requiresDeathWitness": true, "currentLifetimeSequence": 3, "terminalSerial": 177})
	send("strike.actor", map[string]any{"name": "witch-a", "sequence": 4, "generation": 2,
		"authorityGeneration": 2, "bodyVitality": 0, "retired": true})
	state := run.Snapshot().State
	if state["witchesCleared"] != true || state["wave"] != float64(1) || state["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("three destructions did not earn defense independently of attribution")
	}
}

func TestChamberNightTelthorNeedsNamedTerminalAndCategoryBeforeFinalGhost(t *testing.T) {
	for _, terminalFirst := range []bool{false, true} {
		run, send := chamberNightReachTelthor(t)
		terminal := func() {
			send("strike.quest.kill", map[string]any{"name": "telthor", "combatantHash": uint32(0x1ba8ebe4), "authorityGeneration": 1})
		}
		if terminalFirst {
			terminal()
		} else {
			chamberNightQuota(send, "telthor", 1, 1, []int{1})
		}
		if run.Snapshot().State["telthorDefeated"] == true {
			t.Fatal("partial boss proof became destruction")
		}
		if terminalFirst {
			chamberNightQuota(send, "telthor", 1, 1, []int{1})
		} else {
			terminal()
		}
		chamberNightQuota(send, "sq_thrall_miniboss", 1, 1, []int{1, 1, 1})
		send("strike.interaction", map[string]any{"name": "shard"})
		if run.Snapshot().State["completed"] == true {
			t.Fatal("final Ghost skipped remaining positive-demand troops")
		}
		chamberNightQuota(send, "sq_troopers_c", 1, 1, []int{2})
		if run.Snapshot().State["phase"] != "investigate-shard" || run.Snapshot().State["completed"] == true {
			t.Fatal("combat did not require the authored final Ghost interaction")
		}
		send("strike.interaction", map[string]any{"name": "shard", "epoch": -1})
		send("strike.interaction", map[string]any{"name": "shard"})
		send("strike.interaction", map[string]any{"name": "shard"})
		counts := map[string]int{}
		for _, command := range run.Snapshot().Pending {
			counts[command.Type]++
		}
		if run.Snapshot().State["completed"] != true || counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 {
			t.Fatal("owned final Ghost did not complete exactly once", counts)
		}
		send("mission.countdown.elapsed", nil)
		if run.Snapshot().State["phase"] != "postgame" {
			t.Fatal("normal countdown did not publish Results")
		}
	}
}

func TestChamberNightResumeCannotCombineOldTelthorTerminalWithFreshQuota(t *testing.T) {
	run, send := chamberNightReachTelthor(t)
	send("strike.quest.kill", map[string]any{"name": "telthor", "combatantHash": uint32(0x1ba8ebe4), "authorityGeneration": 1})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	chamberNightQuota(send, "telthor", 1, 1, []int{1})
	if run.Snapshot().State["telthorDefeated"] == true {
		t.Fatal("historical terminal proof survived Resume")
	}
	send("strike.quest.kill", map[string]any{"name": "telthor", "combatantHash": uint32(0x1ba8ebe4), "authorityGeneration": 2})
	if run.Snapshot().State["telthorDefeated"] == true {
		t.Fatal("terminal borrowed another authority generation")
	}
	chamberNightQuota(send, "telthor", 2, 2, []int{1})
	if run.Snapshot().State["telthorDefeated"] != true || run.Snapshot().State["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("matching fresh boss proofs failed or fabricated personal credit")
	}
}
