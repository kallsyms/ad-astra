package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type echoWindowTrial struct {
	t        *testing.T
	instance *game.Instance
	sequence int
	now      int64
}

func newEchoBossTrial(t *testing.T) *echoWindowTrial {
	t.Helper()
	trial := newEchoSouthernTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.deposit("north_deposit", 2, 2)
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.deposit("initial_deposit", 2, 2)
	if state := trial.instance.Snapshot().State; state["phase"] != "boss" || state["bossWindowOpen"] != false ||
		state["bossWindowDeadline"] != nil || state["bossRoute"] != float64(0) {
		t.Fatal("earned initial delivery did not summon a shielded boss and reachable charge", state)
	}
	return trial
}

func newEchoWindowTrial(t *testing.T) *echoWindowTrial {
	t.Helper()
	trial := newEchoBossTrial(t)
	trial.deposit("boss_deposit_0", 2, 2)
	if state := trial.instance.Snapshot().State; state["bossWindowOpen"] != true || state["bossRoute"] != float64(1) {
		t.Fatal("earned combat delivery did not open the next reachable charge route", state)
	}
	return trial
}

func TestEchoInitialSummonWaitsForEarnedCombatDelivery(t *testing.T) {
	trial := newEchoBossTrial(t)
	if trial.count("encounter.activate", "boss_window") != 0 {
		t.Fatal("summoning capacitor emitted a combat window")
	}
	trial.deposit("initial_deposit", 2, 2)
	trial.deposit("boss_deposit_0", 2, 3)
	if state := trial.instance.Snapshot().State; state["bossWindowOpen"] != false || state["bossCycle"] != float64(0) {
		t.Fatal("duplicate summon or stale combat acknowledgement opened a window", state)
	}
	trial.deposit("boss_deposit_0", 3, 3)
	if state := trial.instance.Snapshot().State; state["bossWindowOpen"] != true || state["bossCycle"] != float64(1) ||
		trial.count("encounter.activate", "boss_window") != 1 {
		t.Fatal("current combat delivery failed to open exactly one window", state)
	}
	trial.deposit("boss_deposit_0", 3, 3)
	if trial.count("encounter.activate", "boss_window") != 1 {
		t.Fatal("duplicate combat delivery repeated its window")
	}
}

func newEchoSouthernTrial(t *testing.T) *echoWindowTrial {
	t.Helper()
	instance, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.EchoChamberDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &echoWindowTrial{t: t, instance: instance, now: 1700000000000}
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	for index := range 3 {
		trial.deposit(fmt.Sprintf("southern_deposit_%d", index), 2, 2)
	}
	return trial
}

func (trial *echoWindowTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.sequence++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.instance.Snapshot().State
	defaults := map[string]any{
		"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"sequence": trial.sequence, "atUnixMilli": trial.now,
	}
	for key, value := range defaults {
		if _, exists := data[key]; !exists {
			data[key] = value
		}
	}
	if err := trial.instance.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprint(trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *echoWindowTrial) clear(names ...string) {
	for _, name := range names {
		trial.send("strike.squad", map[string]any{
			"name": name, "generation": 2, "authorityGeneration": 2,
			"quota": []int{1}, "consumedByTemplate": []int{1},
		})
	}
}

func (trial *echoWindowTrial) deposit(name string, generation, authorityGeneration int) {
	trial.send("strike.object", map[string]any{
		"name": name, "generation": generation, "authorityGeneration": authorityGeneration,
		"hasLiveEntity": true, "authorityInteractionRevision": 3, "authorityInteractionActive": false,
		"interactionRevision": 3, "interactionActive": true,
	})
}

func (trial *echoWindowTrial) retry() {
	trial.t.Helper()
	state := trial.instance.Snapshot().State
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
}

func (trial *echoWindowTrial) count(kind, objective string) int {
	count := 0
	for _, command := range trial.instance.Snapshot().Pending {
		if command.Type == kind && command.Objective == objective {
			count++
		}
	}
	return count
}

func (trial *echoWindowTrial) timer(state map[string]any, at int64) {
	trial.send("strike.boss.window.elapsed", map[string]any{
		"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"revision": state["bossWindowRevision"], "deadline": state["bossWindowDeadline"], "atUnixMilli": at,
	})
}

func TestEchoWindowCloseAndLostChargePreserveCurrentAttempt(t *testing.T) {
	trial := newEchoWindowTrial(t)
	window := trial.instance.Snapshot().State
	deadline := int64(window["bossWindowDeadline"].(float64))
	trial.timer(window, deadline-1)
	if trial.instance.Snapshot().State["bossWindowOpen"] != true {
		t.Fatal("early timer closed a current opportunity")
	}
	trial.timer(window, deadline)
	state := trial.instance.Snapshot().State
	if state["bossWindowOpen"] != false || state["phase"] != "boss" || state["bossRoute"] != float64(1) {
		t.Fatal("elapsed window changed the reachable charge route", state)
	}
	carry := func(generation int, live, dead bool) {
		trial.send("strike.object", map[string]any{
			"name": "boss_deposit_1_carry", "generation": generation, "authorityGeneration": generation,
			"hasLiveEntity": live, "boundDead": dead, "hasParent": live,
			"parentCharacterKey": "2000000011f35ec8", "parentIsSelectedCharacter": live,
			"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5},
		})
	}
	carry(2, true, false)
	carry(2, false, false)
	if resets := trial.count("encounter.activate", "strike.carry.recover"); resets != 0 {
		trial.t.Fatal("disappearance without a death getter replaced the pickup")
	}
	carry(2, false, true)
	batch := func(generation int) {
		trial.send("strike.carry.batch-complete", map[string]any{
			"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{{
				"name": "boss_deposit_1_carry", "authorityGeneration": generation, "sequence": trial.sequence,
			}},
		})
	}
	batch(2)
	if resets := trial.count("encounter.activate", "strike.carry.recover"); resets != 1 {
		t.Fatalf("one unavailable lifetime caused %d resets", resets)
	}
	if state := trial.instance.Snapshot().State; state["bossCycle"] != float64(1) || state["bossWindowOpen"] != false {
		t.Fatal("lost charge counted as a delivery", state)
	}
	// A later replacement must itself be observed alive. Initial missing/dead
	// reports cannot repeatedly invalidate a still-loading replacement.
	carry(3, false, true)
	batch(3)
	if resets := trial.count("encounter.activate", "strike.carry.recover"); resets != 1 {
		t.Fatal("a replacement without a live witness was reset")
	}
	carry(3, true, false)
	carry(3, false, true)
	batch(3)
	if resets := trial.count("encounter.activate", "strike.carry.recover"); resets != 2 {
		t.Fatalf("replacement failure caused %d total resets", resets)
	}
	trial.now = deadline + 1000
	trial.deposit("boss_deposit_1", 2, 3)
	if trial.instance.Snapshot().State["bossCycle"] != float64(1) {
		t.Fatal("stale generation acknowledgement advanced the route")
	}
	trial.deposit("boss_deposit_1", 3, 3)
	state = trial.instance.Snapshot().State
	if state["bossRoute"] != float64(2) || state["bossCycle"] != float64(2) || state["bossWindowOpen"] != true {
		t.Fatal("replacement delivery did not renew a solo opportunity", state)
	}
	trial.timer(window, deadline+2000)
	if trial.instance.Snapshot().State["bossWindowOpen"] != true {
		t.Fatal("old timer closed a renewed opportunity")
	}
}

func TestEchoBossDeathAndElapsedWindowRaceCompleteOnce(t *testing.T) {
	for _, timerFirst := range []bool{false, true} {
		t.Run(fmt.Sprint(timerFirst), func(t *testing.T) {
			trial := newEchoWindowTrial(t)
			window := trial.instance.Snapshot().State
			deadline := int64(window["bossWindowDeadline"].(float64))
			if timerFirst {
				trial.timer(window, deadline)
			}
			trial.send("strike.actor.killed", map[string]any{
				"name": "restorative_mind", "authorityGeneration": 2, "killed": true, "requiresDeathWitness": true,
			})
			trial.send("strike.actor", map[string]any{
				"name": "restorative_mind", "authorityGeneration": 2, "generation": 2, "retired": false, "bodyVitality": 0,
			})
			finished := trial.count("encounter.activate", "finished")
			trial.timer(window, deadline)
			trial.send("strike.actor.killed", map[string]any{
				"name": "restorative_mind", "authorityGeneration": 2, "killed": true,
			})
			state := trial.instance.Snapshot().State
			if state["phase"] != "mission_complete" || state["bossWindowOpen"] != false || state["bossWindowDeadline"] != nil ||
				finished != 1 || trial.count("encounter.activate", "finished") != 1 || trial.count("activity.complete", "echo-chamber") != 1 {
				t.Fatal("terminal death/timer race lost or repeated completion", state)
			}
		})
	}
}

func TestEchoRetryAndObservationRestartRejectPreviousWindow(t *testing.T) {
	trial := newEchoWindowTrial(t)
	window := trial.instance.Snapshot().State
	deadline := int64(window["bossWindowDeadline"].(float64))
	trial.send("strike.observation.restarted", nil)
	trial.timer(window, deadline)
	if state := trial.instance.Snapshot().State; state["bossWindowOpen"] != false || state["bossRoute"] != float64(1) {
		t.Fatal("observation replacement retained an old opportunity", state)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.retry()
	trial.send("strike.object", map[string]any{
		"name": "boss_deposit_0", "generation": 2, "authorityGeneration": 2,
		"epoch": window["sceneEpoch"], "observationEpoch": window["observationEpoch"],
		"authorityInteractionRevision": 3, "authorityInteractionActive": false,
		"interactionRevision": 3, "interactionActive": true,
	})
	if state := trial.instance.Snapshot().State; state["phase"] != "arena" || state["bossAdmitted"] != false || state["bossCycle"] != float64(0) {
		t.Fatal("old attempt acknowledged a new checkpoint", state)
	}
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.now = deadline + 1000
	trial.deposit("initial_deposit", 3, 3)
	if state := trial.instance.Snapshot().State; state["phase"] != "boss" || state["bossWindowOpen"] != false ||
		state["bossWindowDeadline"] != nil || state["bossRoute"] != float64(0) {
		t.Fatal("solo retry did not create a fresh reachable attempt", state)
	}
}

func TestEchoRetryAfterEarnedTravelGatesKeepsPassageOpen(t *testing.T) {
	trial := newEchoSouthernTrial(t)
	before := trial.count("encounter.activate", "southern_open")
	trial.retry()
	if state := trial.instance.Snapshot().State; state["phase"] != "travel" || state["southernGate"] != float64(3) ||
		trial.count("encounter.activate", "southern_open") != before+1 {
		t.Fatal("retry after the third delivery waited for a nonexistent charge", state)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.deposit("north_deposit", 2, 2)
	before = trial.count("encounter.activate", "north_open")
	trial.retry()
	if state := trial.instance.Snapshot().State; state["phase"] != "travel" || state["northernGate"] != true ||
		trial.count("encounter.activate", "north_open") != before+1 {
		t.Fatal("retry forgot the earned northern passage", state)
	}
}
