package game_test

import "testing"

func echoOwnedBossCarry(trial *echoWindowTrial, name string, generation int, overrides map[string]any) {
	trial.t.Helper()
	data := map[string]any{
		"name": name, "generation": generation, "authorityGeneration": generation,
		"hasLiveEntity": true, "hasParent": true,
		"parentCharacterKey": "2000000011f35ec8", "parentIsSelectedCharacter": true,
		"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5},
	}
	for key, value := range overrides {
		data[key] = value
	}
	trial.send("strike.object", data)
}

func TestEchoOptionalAddsStartOnlyOnEarnedOwnedTransitions(t *testing.T) {
	trial := newEchoBossTrial(t)
	if trial.count("encounter.activate", "boss_initial_adds") != 1 {
		t.Fatal("earned summon did not start one optional initial wave")
	}
	trial.deposit("initial_deposit", 2, 2)
	for _, invalid := range []map[string]any{
		{"parentIsSelectedCharacter": false}, {"hasParent": false}, {"hasLiveEntity": false},
		{"generation": 1}, {"epoch": -1}, {"observationEpoch": -1},
		{"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 4, "index": 5}},
	} {
		echoOwnedBossCarry(trial, "boss_deposit_0_carry", 2, invalid)
	}
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	if trial.count("encounter.activate", "boss_pickup_adds_0") != 0 ||
		trial.count("encounter.activate", "boss_pickup_adds_1") != 0 {
		t.Fatal("invalid or noncurrent carrier started an optional wave")
	}
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 2, nil)
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 2, map[string]any{"hasParent": false})
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 2, nil)
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 3, nil)
	trial.send("strike.observation.restarted", nil)
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 3, nil)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 3, nil)
	if trial.count("encounter.activate", "boss_initial_adds") != 1 ||
		trial.count("encounter.activate", "boss_pickup_adds_0") != 1 {
		t.Fatal("drop, replacement or reentry repeated an attempt's earned wave")
	}
}

func TestEchoOptionalQuotasNeverGateNextCapacitorOrCompletion(t *testing.T) {
	trial := newEchoBossTrial(t)
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 2, nil)
	trial.deposit("boss_deposit_0", 2, 3)
	if trial.count("encounter.activate", "boss_delivery_adds_0") != 0 {
		t.Fatal("stale deposit started a delivery wave")
	}
	trial.deposit("boss_deposit_0", 3, 3)
	trial.deposit("boss_deposit_0", 3, 3)
	state := trial.instance.Snapshot().State
	if state["bossRoute"] != float64(1) || state["bossWindowOpen"] != true ||
		trial.count("encounter.activate", "boss_delivery_adds_0") != 1 {
		t.Fatal("uncleared optional adds blocked or duplicated the next capacitor", state)
	}
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 3, nil)
	if trial.count("encounter.activate", "boss_pickup_adds_1") != 1 {
		t.Fatal("next capacitor could not start its own optional wave")
	}
	trial.send("strike.actor", map[string]any{
		"name": "restorative_mind", "authorityGeneration": 2, "generation": 2,
		"retired": false, "bodyVitality": 8,
	})
	trial.send("strike.actor.killed", map[string]any{
		"name": "restorative_mind", "authorityGeneration": 2, "killed": true, "requiresDeathWitness": true,
	})
	if trial.instance.Snapshot().State["completed"] == true {
		t.Fatal("terminal without corroborating zero completed")
	}
	trial.send("strike.actor", map[string]any{
		"name": "restorative_mind", "authorityGeneration": 2, "generation": 2,
		"retired": false, "bodyVitality": 0,
	})
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 3, nil)
	trial.deposit("boss_deposit_1", 3, 3)
	state = trial.instance.Snapshot().State
	if state["completed"] != true || trial.count("activity.complete", "echo-chamber") != 1 ||
		trial.count("encounter.activate", "boss_pickup_adds_1") != 1 ||
		trial.count("encounter.activate", "boss_delivery_adds_1") != 0 {
		t.Fatal("optional demand blocked completion or survived as a new postterminal wave", state)
	}
}

func TestEchoOptionalWaveNeedsCurrentSeedAndResetsOnlyOnNewAttempt(t *testing.T) {
	trial := newEchoBossTrial(t)
	name := "sq_initial_pickup_adds"
	quota := func(generation int, consumed int, overrides map[string]any) {
		data := map[string]any{"name": name, "generation": generation, "authorityGeneration": 2,
			"quota": []int{3}, "consumedByTemplate": []int{consumed}}
		for key, value := range overrides {
			data[key] = value
		}
		trial.send("strike.squad", data)
	}
	quota(1, 3, nil)
	waves := trial.instance.Snapshot().State["bossAddWaves"].(map[string]any)
	if waves[name].(map[string]any)["admitted"] != false {
		t.Fatal("old generation admitted a new optional wave")
	}
	quota(2, 0, nil)
	trial.send("strike.observation.restarted", nil)
	quota(2, 3, map[string]any{"observationEpoch": 0})
	waves = trial.instance.Snapshot().State["bossAddWaves"].(map[string]any)
	if waves[name].(map[string]any)["cleared"] != false {
		t.Fatal("old observation cleared retained demand")
	}
	quota(2, 3, nil)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	waves = trial.instance.Snapshot().State["bossAddWaves"].(map[string]any)
	if waves[name].(map[string]any)["cleared"] != true || trial.count("encounter.activate", "boss_initial_adds") != 1 {
		t.Fatal("cleared optional wave was restarted on reentry")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.retry()
	if len(trial.instance.Snapshot().State["bossAddWaves"].(map[string]any)) != 0 {
		t.Fatal("checkpoint wipe retained the prior attempt's wave markers")
	}
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.deposit("initial_deposit", 3, 3)
	if state := trial.instance.Snapshot().State; state["bossAddAttempt"] != float64(1) ||
		trial.count("encounter.activate", "boss_initial_adds") != 2 {
		t.Fatal("new earned attempt failed to admit a fresh optional wave", state)
	}
}
