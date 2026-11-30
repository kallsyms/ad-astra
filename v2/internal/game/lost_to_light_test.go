package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func lostLightTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.LostToLightDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "chamber"})
	return run, send
}

func lostLightInteraction(send func(string, map[string]any), name string, sequence int, changes map[string]any) {
	data := map[string]any{"name": name, "sequence": sequence, "generation": 1, "authorityGeneration": 1,
		"hasLiveEntity": true, "authorityInteractionActive": false, "authorityInteractionRevision": 2,
		"interactionActive": true, "interactionRevision": 2}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.object", data)
}

func lostLightEarnCrystal(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := lostLightTrial(t)
	send("strike.trigger", map[string]any{"name": "boss-approach"})
	fistCrotaActor(send, "baxx", 1, 14, false, nil)
	fistCrotaActor(send, "baxx", 2, 3, false, nil)
	lostLightInteraction(send, "crystal", 1, nil)
	if run.Snapshot().State["crystalCollected"] != true {
		t.Fatal("current weakened boss and actual crystal receipt did not start escape")
	}
	return run, send
}

func TestLostToLightWeakenThresholdCannotBeBankedOrReplacedByCleanup(t *testing.T) {
	run, send := lostLightTrial(t)
	fistCrotaActor(send, "baxx", 1, 2, false, nil)
	lostLightInteraction(send, "crystal", 1, nil)
	if run.Snapshot().State["baxxWeakened"] == true || run.Snapshot().State["crystalCollected"] == true {
		t.Fatal("future observations were banked before the approach")
	}
	send("strike.trigger", map[string]any{"name": "boss-approach"})
	for _, negative := range []map[string]any{{"epoch": -1}, {"observationEpoch": -1}, {"generation": 0}, {"retired": true}} {
		fistCrotaActor(send, "baxx", 2, 3, false, negative)
		if run.Snapshot().State["baxxWeakened"] == true {
			t.Fatal("stale or retired BODY released crystal", negative)
		}
	}
	fistCrotaActor(send, "baxx", 3, 0, true, nil)
	if run.Snapshot().State["baxxWeakened"] == true {
		t.Fatal("unbound cleanup zero replaced weakening")
	}
	fistCrotaActor(send, "baxx", 4, 14, false, nil)
	fistCrotaActor(send, "baxx", 5, 4, false, nil)
	if run.Snapshot().State["baxxWeakened"] == true {
		t.Fatal("reconstructed threshold not reached")
	}
	fistCrotaActor(send, "baxx", 6, 3, false, nil)
	if run.Snapshot().State["phase"] != "crystal" || run.Snapshot().State["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("near-death release incorrectly requires or credits a kill")
	}
	lostLightInteraction(send, "crystal", 2, map[string]any{"authorityInteractionRevision": 3})
	if run.Snapshot().State["crystalCollected"] == true {
		t.Fatal("wrong interaction acknowledgement retrieved crystal")
	}
	lostLightInteraction(send, "crystal", 3, nil)
	if run.Snapshot().State["phase"] != "escape-chamber" {
		t.Fatal("current crystal receipt did not release escape")
	}
}

func TestLostToLightOrdinaryOneShotOrderingDoesNotSoftlock(t *testing.T) {
	run, send := lostLightTrial(t)
	send("strike.trigger", map[string]any{"name": "boss-approach"})
	fistCrotaActor(send, "baxx", 1, 15, false, nil)
	fistCrotaKill(send, "baxx", 1)
	if run.Snapshot().State["baxxWeakened"] == true {
		t.Fatal("terminal without a newer explicit retirement was sufficient")
	}
	fistCrotaActor(send, "baxx", 2, 0, true, nil)
	if run.Snapshot().State["phase"] != "crystal" {
		t.Fatal("genuine full-health first terminal ordering softlocked")
	}
}

func TestLostToLightSixReceiptsAndFreshExteriorRequireNoTakenKill(t *testing.T) {
	run, send := lostLightEarnCrystal(t)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	send("strike.trigger", map[string]any{"name": "door-2"})
	lostLightInteraction(send, "husk-2-0-deposit", 1, nil)
	if run.Snapshot().State["delivered"].(map[string]any)["husk-2-0"] == true {
		t.Fatal("future door deposit banked")
	}
	send("strike.trigger", map[string]any{"name": "door-1"})
	lostLightInteraction(send, "husk-1-0-deposit", 1, map[string]any{"interactionActive": false})
	if run.Snapshot().State["delivered"].(map[string]any)["husk-1-0"] == true {
		t.Fatal("inactive acknowledgement became a deposit")
	}
	lostLightInteraction(send, "husk-1-0-deposit", 2, nil)
	lostLightInteraction(send, "husk-1-0-deposit", 3, nil)
	if run.Snapshot().State["phase"] != "approach-2" {
		t.Fatal("first door not opened exactly once")
	}
	send("strike.trigger", map[string]any{"name": "door-2"})
	// Both relic orders are ordinary. They are distinct source carry resources.
	lostLightInteraction(send, "husk-2-1-deposit", 1, nil)
	if run.Snapshot().State["phase"] != "door-2" {
		t.Fatal("two-relic door opened after one")
	}
	lostLightInteraction(send, "husk-2-0-deposit", 2, nil)
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.trigger", map[string]any{"name": "exterior"})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("early exterior occurrence ended the mission")
	}
	send("strike.trigger", map[string]any{"name": "door-3"})
	for index, id := range []string{"husk-3-2", "husk-3-0", "husk-3-1"} {
		lostLightInteraction(send, id+"-deposit", 1, nil)
		if run.Snapshot().State["phase"] == "exit" && index != 2 {
			t.Fatal("three-relic door opened early")
		}
	}
	if run.Snapshot().State["phase"] != "exit" || run.Snapshot().State["completed"] == true {
		t.Fatal("last deposit must arm a new native exterior occurrence")
	}
	send("strike.trigger", map[string]any{"name": "exterior"})
	send("strike.trigger", map[string]any{"name": "exterior"})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	complete, credits, results := 0, 0, 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			complete++
		}
		if command.Type == "strike.quest.credit" && command.Objective == "lost-to-light.complete" {
			credits++
		}
		if command.Type == "activity.results" {
			results++
		}
	}
	if complete != 1 || credits != 1 || results != 1 || run.Snapshot().State["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("ordinary ending fabricated kills or repeated completion", complete, credits, results)
	}
}

func TestLostToLightReconnectAndPersonalRespawnKeepEarnedDeposits(t *testing.T) {
	run, send := lostLightEarnCrystal(t)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	send("strike.trigger", map[string]any{"name": "door-1"})
	lostLightInteraction(send, "husk-1-0-deposit", 1, nil)
	send("strike.trigger", map[string]any{"name": "door-2"})
	lostLightInteraction(send, "husk-2-1-deposit", 1, nil)
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	if state := run.Snapshot().State; state["phase"] != "door-2" ||
		state["delivered"].(map[string]any)["husk-1-0"] != true || state["delivered"].(map[string]any)["husk-2-1"] != true {
		t.Fatal("observer replacement discarded earned deposits")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true, "serial": "personal-death"})
	lostLightInteraction(send, "husk-2-0-deposit", 1, nil)
	if run.Snapshot().State["delivered"].(map[string]any)["husk-2-0"] == true {
		t.Fatal("interrupted scene accepted a deposit")
	}
	send("player.respawned", map[string]any{"scene": "grave"})
	if state := run.Snapshot().State; state["phase"] != "door-2" || state["interrupted"] == true ||
		state["delivered"].(map[string]any)["husk-2-1"] != true {
		t.Fatal("actual personal respawn lost the partial door checkpoint")
	}
}

func TestLostToLightCleanupAndPartialDepositCannotRefillEarnedOptionalQuota(t *testing.T) {
	run, send := lostLightEarnCrystal(t)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	send("strike.trigger", map[string]any{"name": "door-1"})
	name := "optional:ambush_b_orb_guardian_squads[0]"
	send("strike.squad", map[string]any{"name": name, "sequence": 1, "authorityGeneration": 1, "generation": 1,
		"quota": []int{1}, "consumedByTemplate": []int{1}})
	if run.Snapshot().State["clearedOptional"].(map[string]any)[name] == true {
		t.Fatal("future optional exhaustion was banked before its source phase")
	}
	lostLightInteraction(send, "husk-1-0-deposit", 1, nil)
	send("strike.trigger", map[string]any{"name": "door-2"})
	send("strike.squad", map[string]any{"name": name, "sequence": 2, "authorityGeneration": 1, "generation": 1,
		"quota": []int{1}, "consumedByTemplate": []int{1}})
	if run.Snapshot().State["clearedOptional"].(map[string]any)[name] != true {
		t.Fatal("current published quota exhaustion was not retained")
	}
	send("strike.squad", map[string]any{"name": name, "sequence": 1, "authorityGeneration": 2, "generation": 2,
		"quota": []int{0}, "consumedByTemplate": []int{0}})
	lostLightInteraction(send, "husk-2-1-deposit", 1, nil)
	state := run.Snapshot().State
	if state["phase"] != "door-2" || state["clearedOptional"].(map[string]any)[name] != true || state["populationReset"] == true {
		t.Fatal("cleanup or another same-phase deposit rearmed the finite cohort")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	if run.Snapshot().State["clearedOptional"].(map[string]any)[name] != true {
		t.Fatal("observer replacement discarded earned exhaustion")
	}
}

func TestLostToLightDestroyedActiveRelicRequestsOneRecovery(t *testing.T) {
	run, send := lostLightEarnCrystal(t)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	send("strike.trigger", map[string]any{"name": "door-1"})
	relic := func(sequence int, live, dead bool) map[string]any {
		return map[string]any{"name": "husk-1-0", "generation": 2, "authorityGeneration": 2,
			"sequence": sequence, "hasLiveEntity": live, "boundDead": dead}
	}
	send("strike.object", relic(1, true, false))
	send("strike.object", relic(2, false, true))
	batch := map[string]any{"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{{
		"name": "husk-1-0", "authorityGeneration": 2, "sequence": 2}}}
	send("strike.carry.batch-complete", batch)
	send("strike.carry.batch-complete", batch)
	if got := saberRecoveryCount(run); got != 1 {
		t.Fatalf("destroyed active relic produced %d recovery requests, want 1", got)
	}
}
