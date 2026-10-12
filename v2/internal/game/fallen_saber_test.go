package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberRequiresDownloadDestructionAndCurrentRelicDeposit(t *testing.T) {
	checkFallenSaberCompletion(t, game.FallenSaberDefinition(), false)
}

func TestFallenSaberSleeperCreditsOnlyEarnedFinalDeath(t *testing.T) {
	checkFallenSaberCompletion(t, game.FallenSaberSleeperQuestDefinition(), true)
}

func checkFallenSaberCompletion(t *testing.T, definition game.Definition, sleeperQuest bool) {
	t.Helper()
	runtime, send := authoredMissionTrial(t, definition)
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want %s", got, want)
		}
	}
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 2,
			"authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "arena"})
	send("strike.actor.killed", map[string]any{"name": "saber", "authorityGeneration": 2, "killed": true})
	phase("reach_warsat")
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	phase("warsat_await_ghost")
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
	phase("warsat_await_ghost")
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true, "atUnixMilli": 1000})
	phase("warsat")
	send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
	phase("shore_scan")
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	phase("shore_scan")
	send("strike.ghost-link", map[string]any{"name": "shore_ghost", "sequence": 1,
		"restartRevision": 1, "authorityRevision": 1, "scanning": true, "normalizedProgress": 0.5})
	phase("shore_scan")
	send("strike.ghost-link", map[string]any{"name": "shore_ghost", "sequence": 2,
		"restartRevision": 1, "authorityRevision": 1, "scanning": false, "normalizedProgress": 1.05})
	phase("reach_bunker")
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	for _, name := range []string{"sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor"} {
		clear(name)
	}
	phase("coolant")
	send("strike.object", map[string]any{"name": "coolant", "sequence": 1, "generation": 2, "authorityGeneration": 2, "hasLiveEntity": false})
	phase("coolant") // Missing/culling a native object does not destroy it.
	send("strike.object", map[string]any{"name": "coolant", "sequence": 2, "generation": 2, "authorityGeneration": 2, "hasLiveEntity": false, "boundDead": true})
	phase("carry")
	deposit := map[string]any{"name": "deposit", "sequence": 1, "generation": 2, "authorityGeneration": 2,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 0, "interactionActive": true}
	send("strike.object", deposit)
	phase("carry")
	deposit["sequence"], deposit["interactionRevision"] = 2, 1
	send("strike.object", deposit)
	phase("reach_arena")
	send("strike.scene.ready", map[string]any{"id": "arena"})
	clear("sq_intro_servitor_1")
	phase("arena_guards")
	clear("sq_intro_servitor_2")
	phase("boss")
	send("strike.actor", map[string]any{"name": "saber", "sequence": 1, "generation": 2,
		"authorityGeneration": 2, "bodyVitality": 4, "retired": false})
	if runtime.Snapshot().State["bossPhase"] != float64(2) {
		t.Fatal("burst damage did not traverse both native boss modes")
	}
	send("strike.actor.killed", map[string]any{"name": "saber", "authorityGeneration": 2,
		"killed": true, "requiresDeathWitness": true})
	phase("boss")
	send("strike.actor", map[string]any{"name": "saber", "sequence": 2, "generation": 1,
		"authorityGeneration": 2, "bodyVitality": 0, "shieldVitality": 0, "retired": false})
	phase("boss")
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "strike.quest.credit" {
			t.Fatal("quest credit preceded matching final boss death")
		}
	}
	send("strike.actor", map[string]any{"name": "saber", "sequence": 3, "generation": 2,
		"authorityGeneration": 2, "bodyVitality": 0, "shieldVitality": 0, "retired": false})
	phase("mission_complete")
	send("strike.actor.killed", map[string]any{"name": "saber", "authorityGeneration": 2,
		"killed": true, "requiresDeathWitness": true})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	completed, results, questCredits, sleeperCredits := 0, 0, 0, 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.complete" {
			completed++
		} else if command.Type == "activity.results" {
			results++
		} else if command.Type == "strike.quest.credit" && command.Objective == "saber.complete" {
			questCredits++
		} else if command.Type == "strike.quest.credit" && command.Objective == "saber.sleeper" {
			sleeperCredits++
		}
	}
	if completed != 1 || results != 1 || questCredits != 1 {
		t.Fatalf("completion/results/quest credit repeated: %d/%d/%d", completed, results, questCredits)
	}
	wantSleeper := 0
	if sleeperQuest {
		wantSleeper = 1
	}
	if sleeperCredits != wantSleeper {
		t.Fatalf("Sleeper credits=%d, want %d", sleeperCredits, wantSleeper)
	}
}

func TestFallenSaberDownloadPausesOutsideRingAndAfterReconnect(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 2, "count": 0, "atUnixMilli": 21000})
	send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 300000})
	if got := runtime.Snapshot().State["downloadMilliseconds"]; got != float64(20000) {
		t.Fatal("unoccupied Warsat accrued progress", got)
	}
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 3, "count": 1, "atUnixMilli": 300000})
	send("strike.observation.restarted", nil)
	send("strike.download.elapsed", map[string]any{"deadline": 301000, "atUnixMilli": 500000})
	if got := runtime.Snapshot().State["downloadMilliseconds"]; got != float64(20000) {
		t.Fatal("disconnected observer accrued progress", got)
	}
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one fireteam member interrupted the shared defense")
	}
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 500000})
	send("strike.download.elapsed", map[string]any{"deadline": 501000, "atUnixMilli": 501000})
	if got := runtime.Snapshot().State["downloadMilliseconds"]; got != float64(21000) {
		t.Fatal("fresh occupancy did not resume retained progress", got)
	}
}

func TestFallenSaberWarsatGhostRetryRequiresFreshInactiveAuthority(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.checkpoint.retry", map[string]any{"scene": "warsat", "epoch": 2})
	interaction := map[string]any{"name": "warsat_ghost", "epoch": 2, "sequence": 1,
		"generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true}
	send("strike.object", interaction)
	if got := runtime.Snapshot().State["phase"]; got != "warsat_await_ghost" {
		t.Fatal("old deployment revision started a new defense", got)
	}
	interaction["sequence"], interaction["authorityInteractionRevision"] = 2, 2
	interaction["interactionRevision"], interaction["authorityInteractionActive"] = 2, true
	send("strike.object", interaction)
	if got := runtime.Snapshot().State["phase"]; got != "warsat_await_ghost" {
		t.Fatal("server-owned active value masqueraded as a native interaction", got)
	}
	interaction["sequence"], interaction["authorityInteractionActive"] = 3, false
	send("strike.object", interaction)
	if got := runtime.Snapshot().State["phase"]; got != "warsat" {
		t.Fatal("fresh native deployment did not begin the defense", got)
	}
	waves := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "warsat_wave_1" {
			waves++
		}
	}
	if waves != 1 {
		t.Fatal("deployment did not activate the first wave exactly once", waves)
	}
}
