package game_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func gardenClear(send func(string, map[string]any), stage string) {
	if stage == "gate" {
		for index, quota := range [][]int{{1}, {2}, {1}, {1}, {1}, {1}} {
			send("strike.squad", map[string]any{"name": fmt.Sprintf("scp_vexcloud_gate._squad[%d]", index),
				"sequence": 2, "generation": 1, "authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
		}
		return
	}
	for _, name := range []string{"sq_minions_init_goblin_a", "sq_minions_init_goblin_b", "sq_minions_init_goblin_c",
		"sq_minions_init_goblin_d", "sq_minions_init_goblin_e", "sq_minions_init_goblin_f", "sq_minions_init_goblin_g",
		"sq_minions_init_goblin_h", "sq_minions_init_goblin_i", "sq_minions_init_hobgoblin_a", "sq_minions_init_hobgoblin_b", "sq_minions_init_hobgoblin_c"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 2, "generation": 1, "authorityGeneration": 1,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func gardenKill(send func(string, map[string]any), name string) {
	// Full15 followed by an ordinary current-life terminal and newer retired
	// zero. No intermediate damage or singleton cohort is required.
	send("strike.actor", map[string]any{"name": name, "sequence": 10, "generation": 1, "authorityGeneration": 1,
		"bodyVitality": 15, "retired": false})
	send("strike.actor.killed", map[string]any{"name": name, "killed": true, "requiresDeathWitness": true,
		"authorityGeneration": 1, "terminalSerial": 501, "currentLifetimeSequence": 10})
	send("strike.actor", map[string]any{"name": name, "sequence": 11, "generation": 1, "authorityGeneration": 1,
		"bodyVitality": 0, "retired": true})
}

func gardenLower(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.BlackGardenDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "valley"})
	send("strike.trigger", map[string]any{"name": "valley"})
	gardenClear(send, "gate")
	send("strike.trigger", map[string]any{"name": "gate"})
	send("strike.scene.ready", map[string]any{"id": "catacombs"})
	send("strike.trigger", map[string]any{"name": "catacombs"})
	send("strike.scene.ready", map[string]any{"id": "upper"})
	send("strike.trigger", map[string]any{"name": "upper"})
	gardenKill(send, "cyclops")
	send("strike.trigger", map[string]any{"name": "pit"})
	gardenKill(send, "hydra")
	send("strike.scene.ready", map[string]any{"id": "lower"})
	send("strike.trigger", map[string]any{"name": "lower"})
	return run, send
}

func gardenMovie(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := gardenLower(t)
	send("strike.interaction", map[string]any{"name": "west"})
	send("strike.interaction", map[string]any{"name": "east"})
	send("strike.interaction", map[string]any{"name": "conflux"})
	send("strike.trigger", map[string]any{"name": "heart"})
	return run, send
}

func gardenBoss(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := gardenMovie(t)
	send("black-garden.heart.retired", map[string]any{"id": "heart"})
	gardenClear(send, "worshippers")
	send("strike.trigger", map[string]any{"name": "boss"})
	return run, send
}

func TestBlackGardenGateNeedsItsOwnedPassageAndAllPositiveQuotas(t *testing.T) {
	run, send := authoredMissionTrial(t, game.BlackGardenDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "valley"})
	gardenClear(send, "gate")
	send("strike.trigger", map[string]any{"name": "gate"})
	if run.Snapshot().State["gateEntered"] == true || run.Snapshot().State["gateGuardsCleared"] == true {
		t.Fatal("future quota or gate callback bypassed approach")
	}
	send("strike.trigger", map[string]any{"name": "valley"})
	send("strike.squad", map[string]any{"name": "scp_vexcloud_gate._squad[0]", "generation": 1, "authorityGeneration": 1,
		"quota": []int{0}, "consumedByTemplate": []int{0}})
	send("strike.trigger", map[string]any{"name": "gate"})
	if run.Snapshot().State["phase"] != "gate-guards" {
		t.Fatal("zero demand opened the gate")
	}
	gardenClear(send, "gate")
	if run.Snapshot().State["phase"] != "gate" || run.Snapshot().State["gateEntered"] == true {
		t.Fatal("quota manufactured crossing")
	}
	send("strike.trigger", map[string]any{"name": "gate"})
	if run.Snapshot().State["gateEntered"] != true {
		t.Fatal("real gate callback not accepted")
	}
}

func TestBlackGardenBothClustersEitherOrderAndConfluxStaySeparate(t *testing.T) {
	for _, first := range []string{"west", "east"} {
		t.Run(first, func(t *testing.T) {
			run, send := gardenLower(t)
			send("strike.interaction", map[string]any{"name": "conflux"})
			if run.Snapshot().State["confluxScanned"] == true {
				t.Fatal("early central scan bypassed both clusters")
			}
			send("strike.interaction", map[string]any{"name": first})
			before := run.Snapshot()
			send("strike.interaction", map[string]any{"name": first})
			send("strike.interaction", map[string]any{"name": "conflux"})
			if after := run.Snapshot(); !reflect.DeepEqual(before.State, after.State) || !reflect.DeepEqual(before.Pending, after.Pending) {
				t.Fatal("repeated/early interaction changed the partial cluster state")
			}
			second := "west"
			if first == "west" {
				second = "east"
			}
			send("strike.interaction", map[string]any{"name": second})
			if run.Snapshot().State["phase"] != "conflux" || run.Snapshot().State["confluxScanned"] == true {
				t.Fatal("clusters manufactured conflux")
			}
			send("strike.interaction", map[string]any{"name": "conflux"})
			if run.Snapshot().State["phase"] != "heart" || run.Snapshot().State["movieRequested"] == true {
				t.Fatal("conflux manufactured threshold/movie")
			}
		})
	}
}

func TestBlackGardenMovieReturnAndWorshippersRequireIndependentEvents(t *testing.T) {
	run, send := gardenMovie(t)
	gardenClear(send, "worshippers")
	send("strike.trigger", map[string]any{"name": "boss"})
	send("black-garden.heart.retired", map[string]any{"id": "foreign"})
	if run.Snapshot().State["movieRetired"] == true || run.Snapshot().State["worshippersCleared"] == true {
		t.Fatal("future reports bypassed movie")
	}
	send("strike.scene.ready", map[string]any{"id": "heart-movie"})
	send("strike.scene.ready", map[string]any{"id": "lower"})
	if run.Snapshot().State["phase"] != "heart-cinematic" {
		t.Fatal("mere movie/return Current retired the movie")
	}
	send("black-garden.heart.retired", map[string]any{"id": "heart"})
	if run.Snapshot().State["phase"] != "worshippers" {
		t.Fatal("normal retirement failed to activate worshippers")
	}
	gardenClear(send, "worshippers")
	if run.Snapshot().State["bossReached"] == true || run.Snapshot().State["phase"] != "reach-boss" {
		t.Fatal("quota manufactured boss callback")
	}
	send("strike.trigger", map[string]any{"name": "boss"})
	if run.Snapshot().State["phase"] != "progeny-a" {
		t.Fatal("actual final arena callback did not start first boss")
	}
}

func TestBlackGardenEveryProgenyNeedsCurrentOrdinaryTerminalThenNewerZero(t *testing.T) {
	run, send := gardenBoss(t)
	for _, name := range []string{"progeny-a", "progeny-b", "progeny-c"} {
		before := run.Snapshot().State["phase"]
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
		send("strike.actor.killed", map[string]any{"name": name, "killed": true, "requiresDeathWitness": true, "authorityGeneration": 1})
		if run.Snapshot().State["phase"] != before {
			t.Fatal("first cleanup zero/uncorroborated terminal advanced boss", name)
		}
		gardenKill(send, name)
		if run.Snapshot().State["phase"] == before {
			t.Fatal("ordinary full15 kill failed", name)
		}
	}
	if run.Snapshot().State["completed"] != true {
		t.Fatal("third actual terminal did not complete")
	}
	completions, credits := 0, 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" && command.Objective == "black-garden" {
			completions++
		}
		if command.Type == "strike.quest.credit" && command.Objective == "black-garden.complete" {
			credits++
		}
	}
	if completions != 1 || credits != 1 {
		t.Fatal("third terminal omitted or repeated ordinary completion/owned-quest credit", completions, credits)
	}
	send("mission.countdown.elapsed", nil)
	if run.Snapshot().State["phase"] != "postgame" {
		t.Fatal("completion did not reach normal Results")
	}
}

func TestBlackGardenObservationRestartPreservesScansButDropsNativeWitnesses(t *testing.T) {
	run, send := gardenLower(t)
	send("strike.interaction", map[string]any{"name": "west"})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "lower"})
	state := run.Snapshot().State
	if state["westScanned"] != true || state["eastScanned"] == true || state["phase"] != "clusters" {
		t.Fatal("restoration lost earned scan or invented its peer", state)
	}
	send("strike.interaction", map[string]any{"name": "east", "observationEpoch": -1})
	if run.Snapshot().State["eastScanned"] == true {
		t.Fatal("stale observation earned second scan")
	}
	send("strike.interaction", map[string]any{"name": "east"})
	if run.Snapshot().State["phase"] != "conflux" {
		t.Fatal("fresh observation failed")
	}
}
