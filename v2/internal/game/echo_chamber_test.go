package game_test

import (
	"fmt"
	"maps"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type echoTrial struct {
	*missionHarness
	now int64
}

func newEchoTrial(t *testing.T) *echoTrial {
	t.Helper()
	h := openMission(t, game.EchoChamberDefinition())
	trial := &echoTrial{missionHarness: h, now: 1700000000000}
	trial.send("activity.ready", nil)
	return trial
}

func (trial *echoTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	payload := map[string]any{}
	if data != nil {
		maps.Copy(payload, data)
	}
	if _, ok := payload["atUnixMilli"]; !ok {
		payload["atUnixMilli"] = trial.now
	}
	trial.dispatch(kind, payload)
}

func (trial *echoTrial) clear(names ...string) {
	trial.t.Helper()
	for _, name := range names {
		trial.send("strike.squad", map[string]any{
			"name": name, "generation": 2, "authorityGeneration": 2,
			"quota": []int{1}, "consumedByTemplate": []int{1},
		})
	}
}

func (trial *echoTrial) deposit(name string, generation, authorityGeneration int) {
	trial.t.Helper()
	trial.send("strike.object", map[string]any{
		"name": name, "generation": generation, "authorityGeneration": authorityGeneration,
		"hasLiveEntity": true, "authorityInteractionRevision": 3, "authorityInteractionActive": false,
		"interactionRevision": 3, "interactionActive": true,
	})
}

func (trial *echoTrial) ownedCarry(name string, generation int, overrides map[string]any) {
	trial.t.Helper()
	data := map[string]any{
		"name": name, "generation": generation, "authorityGeneration": generation,
		"hasLiveEntity": true, "hasParent": true,
		"parentCharacterKey": "2000000011f35ec8", "parentIsSelectedCharacter": true,
		"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5},
	}
	maps.Copy(data, overrides)
	trial.send("strike.object", data)
}

func (trial *echoTrial) wallObject(index int, live bool, overrides map[string]any) {
	trial.t.Helper()
	names := []string{"wall_0_object", "wall_1_object"}
	data := map[string]any{"name": names[index], "generation": 2, "authorityGeneration": 2, "hasLiveEntity": live}
	maps.Copy(data, overrides)
	trial.send("strike.object", data)
}

func (trial *echoTrial) wallEndpoint(index int, target float64, revision int, overrides map[string]any) {
	trial.t.Helper()
	names := []string{"wall_0", "wall_1"}
	data := map[string]any{
		"name": names[index], "authorityTarget": target, "authorityRevision": revision,
		"motionCurrent": target, "appliedRevision": revision,
	}
	for k, v := range overrides {
		if v == nil {
			delete(data, k)
		} else {
			data[k] = v
		}
	}
	trial.send("strike.device", data)
}

func (trial *echoTrial) retry() {
	trial.t.Helper()
	epoch := trial.snapshot().State["sceneEpoch"].(float64)
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
}

func (trial *echoTrial) timer(state map[string]any, at int64) {
	trial.t.Helper()
	trial.send("strike.boss.window.elapsed", map[string]any{
		"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"revision": state["bossWindowRevision"], "deadline": state["bossWindowDeadline"], "atUnixMilli": at,
	})
}

func newEchoSouthernTrial(t *testing.T) *echoTrial {
	t.Helper()
	trial := newEchoTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	for i := range 3 {
		trial.deposit(fmt.Sprintf("southern_deposit_%d", i), 2, 2)
	}
	return trial
}

func newEchoBossTrial(t *testing.T) *echoTrial {
	t.Helper()
	trial := newEchoSouthernTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.deposit("north_deposit", 2, 2)
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.deposit("initial_deposit", 2, 2)
	trial.requirePhase("boss")
	return trial
}

func newEchoWindowTrial(t *testing.T) *echoTrial {
	t.Helper()
	trial := newEchoBossTrial(t)
	trial.deposit("boss_deposit_0", 2, 2)
	if !trial.hasCommand("encounter.activate", "boss_window") {
		t.Fatal("boss delivery did not emit boss_window")
	}
	return trial
}

func newEchoWallTrial(t *testing.T) *echoTrial {
	t.Helper()
	trial := newEchoWindowTrial(t)
	trial.wallObject(0, true, nil)
	trial.wallObject(1, true, nil)
	trial.ownedCarry("boss_deposit_1_carry", 2, nil)
	if trial.commandCount("encounter.activate", "boss_wall_0") != 1 || trial.commandCount("encounter.activate", "boss_wall_1") != 1 {
		t.Fatal("owned later pickup and live walls did not start wall motion")
	}
	return trial
}

func TestEchoChamberChargeGatesAndBossCompletion(t *testing.T) {
	trial := newEchoTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	trial.deposit("southern_deposit_0", 2, 2)
	trial.requirePhase("guards")

	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	trial.requirePhase("southern_charge")

	// Reject out-of-order, stale generation, mismatched revision, or forced active.
	trial.deposit("southern_deposit_1", 2, 2)
	trial.deposit("southern_deposit_0", 1, 2)
	trial.send("strike.object", map[string]any{
		"name": "southern_deposit_0", "generation": 2, "authorityGeneration": 2,
		"hasLiveEntity": true, "authorityInteractionRevision": 3, "authorityInteractionActive": true,
		"interactionRevision": 3, "interactionActive": true,
	})
	if trial.snapshot().State["southernGate"] != float64(0) {
		t.Fatal("unearned deposit opened the first barrier")
	}

	// Carry detach before deposit still accepts matching revision once.
	trial.ownedCarry("southern_deposit_0_carry", 2, nil)
	trial.ownedCarry("southern_deposit_0_carry", 2, map[string]any{"hasParent": false, "parentIsSelectedCharacter": false})
	trial.deposit("southern_deposit_0", 2, 2)
	trial.deposit("southern_deposit_0", 2, 2)
	if trial.snapshot().State["southernGate"] != float64(1) {
		t.Fatal("deposit was lost or counted twice")
	}
	trial.deposit("southern_deposit_1", 2, 2)
	trial.deposit("southern_deposit_2", 2, 2)
	trial.requirePhase("travel")

	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.requirePhase("north_charge")
	trial.deposit("north_deposit", 2, 2)

	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	trial.requirePhase("arena")
	trial.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "killed": true})
	trial.requirePhase("arena")
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.requirePhase("initial_charge")
	trial.deposit("initial_deposit", 2, 2)
	trial.requirePhase("boss")

	// Boss death requires both death witness and live (non-retired) zero vitality.
	trial.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "killed": true, "requiresDeathWitness": true})
	trial.send("strike.actor", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "generation": 2, "retired": true, "bodyVitality": 0})
	trial.requirePhase("boss")
	trial.send("strike.actor", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "generation": 2, "retired": false, "bodyVitality": 0})
	trial.requirePhase("mission_complete")
	if trial.commandCount("activity.complete", "echo-chamber") != 1 {
		t.Fatal("expected single activity.complete command")
	}
}

func TestEchoChamberBossWindowTimingRetryAndTravelGates(t *testing.T) {
	t.Run("window-duration-and-overflow-guard", func(t *testing.T) {
		trial := newEchoBossTrial(t)
		if trial.hasCommand("encounter.activate", "boss_window") {
			t.Fatal("summon capacitor emitted combat window")
		}
		// Reject unsafe overflowing deadline above 2^53-1.
		const maxSafeInteger = int64(1<<53 - 1)
		trial.now = maxSafeInteger - game.EchoChamberBossWindowDurationMillis + 1
		trial.deposit("boss_deposit_0", 2, 2)
		if trial.hasCommand("encounter.activate", "boss_window") {
			t.Fatal("overflowing deadline opened boss window")
		}
		trial.now--
		trial.deposit("boss_deposit_0", 2, 2)
		if trial.commandCount("encounter.activate", "boss_window") != 1 {
			t.Fatal("valid max safe deadline did not open boss window")
		}

		// Window stays open before deadline and closes at exact deadline.
		window := trial.snapshot().State
		deadline := int64(window["bossWindowDeadline"].(float64))
		if deadline-trial.now != game.EchoChamberBossWindowDurationMillis {
			t.Fatalf("window duration=%d, want %d", deadline-trial.now, game.EchoChamberBossWindowDurationMillis)
		}
		trial.timer(window, deadline-1)
		if trial.snapshot().State["bossWindowOpen"] != true {
			t.Fatal("window closed before deadline")
		}
		trial.timer(window, deadline)
		if trial.snapshot().State["bossWindowOpen"] != false {
			t.Fatal("window stayed open at deadline")
		}
	})

	t.Run("death-and-window-race-completes-once", func(t *testing.T) {
		for _, timerFirst := range []bool{false, true} {
			t.Run(fmt.Sprint(timerFirst), func(t *testing.T) {
				trial := newEchoWindowTrial(t)
				window := trial.snapshot().State
				deadline := int64(window["bossWindowDeadline"].(float64))
				if timerFirst {
					trial.timer(window, deadline)
				}
				trial.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "killed": true, "requiresDeathWitness": true})
				trial.send("strike.actor", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "generation": 2, "retired": false, "bodyVitality": 0})
				trial.timer(window, deadline)
				trial.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "killed": true})
				trial.requirePhase("mission_complete")
				if trial.commandCount("encounter.activate", "finished") != 1 || trial.commandCount("activity.complete", "echo-chamber") != 1 {
					t.Fatal("death/timer race lost or duplicated completion")
				}
			})
		}
	})

	t.Run("retry-and-restart-reject-old-window", func(t *testing.T) {
		trial := newEchoWindowTrial(t)
		window := trial.snapshot().State
		deadline := int64(window["bossWindowDeadline"].(float64))
		trial.send("strike.observation.restarted", nil)
		trial.timer(window, deadline)
		if trial.snapshot().State["bossWindowOpen"] != false {
			t.Fatal("observation restart retained old window")
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.retry()
		trial.send("strike.object", map[string]any{
			"name": "boss_deposit_0", "generation": 2, "authorityGeneration": 2,
			"epoch": window["sceneEpoch"], "observationEpoch": window["observationEpoch"],
			"authorityInteractionRevision": 3, "authorityInteractionActive": false,
			"interactionRevision": 3, "interactionActive": true,
		})
		trial.requirePhase("arena")
		trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
		trial.now = deadline + 1000
		trial.deposit("initial_deposit", 3, 3)
		trial.requirePhase("boss")
	})

	t.Run("retry-preserves-earned-travel-gates", func(t *testing.T) {
		trial := newEchoSouthernTrial(t)
		before := trial.commandCount("encounter.activate", "southern_open")
		trial.retry()
		trial.requirePhase("travel")
		if trial.commandCount("encounter.activate", "southern_open") != before+1 {
			t.Fatal("retry did not restore earned southern_open")
		}
		trial.send("strike.scene.ready", map[string]any{"id": "steps"})
		trial.deposit("north_deposit", 2, 2)
		before = trial.commandCount("encounter.activate", "north_open")
		trial.retry()
		trial.requirePhase("travel")
		if trial.commandCount("encounter.activate", "north_open") != before+1 {
			t.Fatal("retry did not restore earned north_open")
		}
	})
}

func TestEchoChamberCarryRecovery(t *testing.T) {
	setupPhase := func(t *testing.T, phase string) (*echoTrial, string) {
		t.Helper()
		if phase == "boss" {
			return newEchoBossTrial(t), "boss_deposit_0_carry"
		}
		trial := newEchoTrial(t)
		trial.send("strike.scene.ready", map[string]any{"id": "campus"})
		trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
		if phase == "southern_charge" {
			return trial, "southern_deposit_0_carry"
		}
		for _, name := range []string{"southern_deposit_0", "southern_deposit_1", "southern_deposit_2"} {
			trial.deposit(name, 2, 2)
		}
		trial.send("strike.scene.ready", map[string]any{"id": "steps"})
		if phase == "north_charge" {
			return trial, "north_deposit_carry"
		}
		trial.deposit("north_deposit", 2, 2)
		trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
		trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
		return trial, "initial_deposit_carry"
	}

	for _, phase := range []string{"southern_charge", "north_charge", "initial_charge", "boss"} {
		t.Run(phase, func(t *testing.T) {
			trial, name := setupPhase(t, phase)
			observe := func(gen int, live, dead bool) {
				trial.send("strike.object", map[string]any{
					"name": name, "generation": gen, "authorityGeneration": gen,
					"hasLiveEntity": live, "boundDead": dead,
				})
			}
			batch := func(gen, seq int) {
				trial.send("strike.carry.batch-complete", map[string]any{
					"resourceJoin": "0000000000000001",
					"boundDeaths":  []map[string]any{{"name": name, "authorityGeneration": gen, "sequence": seq}},
				})
			}
			// Dead without prior live proof does not trigger recovery.
			observe(7, false, true)
			batch(7, trial.sequence)
			if trial.hasCommand("encounter.activate", "strike.carry.recover") {
				t.Fatal("unbound dead pickup triggered recovery")
			}
			// Live -> dead requires matching batch sequence, emits once per generation.
			observe(7, true, false)
			observe(7, false, true)
			deathSeq := trial.sequence
			if trial.hasCommand("encounter.activate", "strike.carry.recover") {
				t.Fatal("recovery emitted before batch completion")
			}
			batch(7, deathSeq-1)
			if trial.hasCommand("encounter.activate", "strike.carry.recover") {
				t.Fatal("older sequence triggered recovery")
			}
			batch(7, deathSeq)
			batch(7, deathSeq)
			if trial.commandCount("encounter.activate", "strike.carry.recover") != 1 {
				t.Fatal("expected exactly one recovery command")
			}
			trial.requirePhase(phase)

			// Replacement generation needs its own live -> dead proof.
			observe(8, false, true)
			batch(8, trial.sequence)
			if trial.commandCount("encounter.activate", "strike.carry.recover") != 1 {
				t.Fatal("replacement generation borrowed prior live proof")
			}
			observe(8, true, false)
			observe(8, false, true)
			batch(8, trial.sequence)
			if trial.commandCount("encounter.activate", "strike.carry.recover") != 2 {
				t.Fatal("replacement live->dead did not trigger second recovery")
			}
		})
	}

	t.Run("rejects-retired-observation-epoch", func(t *testing.T) {
		trial, name := setupPhase(t, "north_charge")
		trial.send("strike.object", map[string]any{"name": name, "generation": 7, "authorityGeneration": 7, "hasLiveEntity": true, "boundDead": false})
		trial.send("strike.object", map[string]any{"name": name, "generation": 7, "authorityGeneration": 7, "hasLiveEntity": false, "boundDead": true})
		old := trial.snapshot().State
		deathSeq := trial.sequence
		trial.send("strike.observation.restarted", nil)
		trial.send("strike.carry.batch-complete", map[string]any{
			"scene": old["scene"], "epoch": old["sceneEpoch"], "observationEpoch": old["observationEpoch"],
			"resourceJoin": "0000000000000001",
			"boundDeaths":  []map[string]any{{"name": name, "authorityGeneration": 7, "sequence": deathSeq}},
		})
		if trial.hasCommand("encounter.activate", "strike.carry.recover") {
			t.Fatal("retired observation epoch triggered recovery")
		}
	})
}

func TestEchoChamberOptionalAddsNeverGateProgression(t *testing.T) {
	trial := newEchoBossTrial(t)
	if trial.commandCount("encounter.activate", "boss_initial_adds") != 1 {
		t.Fatal("boss summon did not emit boss_initial_adds")
	}
	// Invalid carries do not emit pickup adds; valid carry emits once across drops/reentry.
	for _, bad := range []map[string]any{
		{"parentIsSelectedCharacter": false}, {"hasParent": false}, {"epoch": -1},
	} {
		trial.ownedCarry("boss_deposit_0_carry", 2, bad)
	}
	trial.ownedCarry("boss_deposit_1_carry", 2, nil)
	if trial.hasCommand("encounter.activate", "boss_pickup_adds_0") || trial.hasCommand("encounter.activate", "boss_pickup_adds_1") {
		t.Fatal("invalid or noncurrent carry started optional adds")
	}
	trial.ownedCarry("boss_deposit_0_carry", 2, nil)
	trial.ownedCarry("boss_deposit_0_carry", 2, map[string]any{"hasParent": false})
	trial.ownedCarry("boss_deposit_0_carry", 2, nil)
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	trial.ownedCarry("boss_deposit_0_carry", 2, nil)
	if trial.commandCount("encounter.activate", "boss_initial_adds") != 1 || trial.commandCount("encounter.activate", "boss_pickup_adds_0") != 1 {
		t.Fatal("drop or reentry duplicated optional adds")
	}

	// Uncleared adds never block capacitor delivery or completion.
	trial.deposit("boss_deposit_0", 3, 3)
	if trial.commandCount("encounter.activate", "boss_delivery_adds_0") != 1 {
		t.Fatal("delivery did not emit boss_delivery_adds_0")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.retry()
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.deposit("initial_deposit", 3, 3)
	if trial.commandCount("encounter.activate", "boss_initial_adds") != 2 {
		t.Fatal("fresh attempt after wipe did not emit fresh boss_initial_adds")
	}
}

func TestEchoChamberRotatingWalls(t *testing.T) {
	t.Run("waits-for-later-carry-and-live-walls", func(t *testing.T) {
		trial := newEchoBossTrial(t)
		trial.wallObject(0, true, nil)
		trial.wallObject(1, true, nil)
		trial.ownedCarry("boss_deposit_0_carry", 2, nil)
		if trial.hasCommand("encounter.activate", "boss_wall_0") {
			t.Fatal("first charge started later wall phase")
		}
		trial.deposit("boss_deposit_0", 2, 2)
		trial.ownedCarry("boss_deposit_1_carry", 2, map[string]any{"parentIsSelectedCharacter": false})
		if trial.hasCommand("encounter.activate", "boss_wall_0") {
			t.Fatal("foreign carry started wall motion")
		}
		trial.send("strike.observation.restarted", nil)
		trial.ownedCarry("boss_deposit_1_carry", 2, nil)
		trial.wallObject(0, true, nil)
		trial.wallObject(1, true, map[string]any{"generation": 1})
		if trial.hasCommand("encounter.activate", "boss_wall_0") {
			t.Fatal("stale second wall generation started motion")
		}
		trial.wallObject(1, true, nil)
		if trial.commandCount("encounter.activate", "boss_wall_0") != 1 || trial.commandCount("encounter.activate", "boss_wall_1") != 1 {
			t.Fatal("both current live walls did not start motion")
		}
	})

	t.Run("renews-only-on-paired-current-revision-endpoints", func(t *testing.T) {
		trial := newEchoWallTrial(t)
		for _, invalid := range []map[string]any{
			{"appliedRevision": 1}, {"appliedRevision": nil}, {"motionCurrent": 0.9}, {"epoch": -1},
		} {
			trial.wallEndpoint(0, 1, 2, invalid)
		}
		if trial.commandCount("encounter.activate", "boss_wall_0") != 1 {
			t.Fatal("invalid endpoint report renewed wall motion")
		}
		trial.wallEndpoint(0, 1, 2, nil)
		if trial.commandCount("encounter.activate", "boss_wall_0") != 1 {
			t.Fatal("single endpoint renewed before partner wall finished")
		}
		// Distinct revisions per wall renew the complementary pair.
		trial.wallEndpoint(1, 0, 7, nil)
		if trial.commandCount("encounter.activate", "boss_wall_0") != 2 || trial.commandCount("encounter.activate", "boss_wall_1") != 2 {
			t.Fatal("paired current endpoints did not renew motion")
		}
		// Sparse current after explicit ACK completes leg; pre-ACK current does not.
		trial.wallEndpoint(0, 0, 3, map[string]any{"appliedRevision": nil})
		trial.wallEndpoint(1, 1, 8, nil)
		trial.wallEndpoint(0, 0, 3, map[string]any{"motionCurrent": nil})
		if trial.commandCount("encounter.activate", "boss_wall_0") != 2 {
			t.Fatal("pre-ACK current renewed leg")
		}
		trial.wallEndpoint(0, 0, 3, map[string]any{"appliedRevision": nil})
		if trial.commandCount("encounter.activate", "boss_wall_0") != 3 {
			t.Fatal("post-ACK sparse current did not finish leg")
		}
	})

	t.Run("suspends-across-observation-restart-until-fresh-pickup", func(t *testing.T) {
		trial := newEchoWallTrial(t)
		before := trial.commandCount("encounter.activate", "boss_wall_0")
		trial.send("strike.observation.restarted", nil)
		trial.wallObject(0, true, nil)
		trial.wallObject(1, true, nil)
		trial.wallEndpoint(0, 1, 2, nil)
		trial.wallEndpoint(1, 0, 2, nil)
		if trial.commandCount("encounter.activate", "boss_wall_0") != before {
			t.Fatal("suspended endpoints renewed without a fresh owned pickup")
		}
		trial.ownedCarry("boss_deposit_1_carry", 2, nil)
		if trial.commandCount("encounter.activate", "boss_wall_0") != before+1 {
			t.Fatal("fresh pickup did not consume suspended settled endpoints")
		}
	})

	t.Run("retires-on-allocation-loss-revision-limit-death-and-terminal", func(t *testing.T) {
		// Allocation loss retires without blocking delivery.
		loss := newEchoWallTrial(t)
		loss.wallObject(0, false, nil)
		loss.deposit("boss_deposit_1", 2, 2)
		if loss.commandCount("encounter.activate", "boss_walls_retire") != 1 || loss.snapshot().State["bossCycle"] != float64(2) {
			t.Fatal("allocation loss did not retire cleanly without blocking delivery")
		}

		// Wire revision exhaustion retires without blocking delivery.
		exhaust := newEchoWallTrial(t)
		exhaust.wallEndpoint(0, 1, 32767, nil)
		exhaust.deposit("boss_deposit_1", 2, 2)
		if exhaust.commandCount("encounter.activate", "boss_walls_retire") != 1 || exhaust.snapshot().State["bossCycle"] != float64(2) {
			t.Fatal("revision exhaustion did not retire cleanly without blocking delivery")
		}

		// Death retires walls; retry resets and allows fresh wall allocation.
		wipe := newEchoWallTrial(t)
		wipe.send("combat.report", map[string]any{"kind": "death", "solo": true})
		if wipe.commandCount("encounter.activate", "boss_walls_retire") != 1 || wipe.hasCommand("activity.complete", "echo-chamber") {
			t.Fatal("death did not retire walls cleanly")
		}
		wipe.retry()
		wipe.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
		wipe.deposit("initial_deposit", 3, 3)
		if wipe.snapshot().State["bossWallsAllocated"] != true {
			t.Fatal("retry did not allow fresh wall allocation")
		}

		// Boss terminal retires walls and completes once.
		term := newEchoWallTrial(t)
		term.send("strike.actor", map[string]any{"name": "restorative_mind", "generation": 2, "authorityGeneration": 2, "retired": false, "bodyVitality": 0})
		term.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "killed": true, "requiresDeathWitness": true})
		if term.commandCount("encounter.activate", "boss_walls_retire") != 1 || term.commandCount("activity.complete", "echo-chamber") != 1 {
			t.Fatal("boss death did not retire walls and complete once")
		}
	})
}
