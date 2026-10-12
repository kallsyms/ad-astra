package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func echoRequiredCarryTrial(t *testing.T, phase string) (*echoWindowTrial, string) {
	t.Helper()
	if phase == "boss" {
		return newEchoBossTrial(t), "boss_deposit_0_carry"
	}
	instance, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.EchoChamberDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &echoWindowTrial{t: t, instance: instance, now: 1700000000000}
	trial.send("activity.ready", nil)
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

func TestEchoRequiredCarryRecoveryWaitsForCurrentBatchDeath(t *testing.T) {
	for _, phase := range []string{"southern_charge", "north_charge", "initial_charge", "boss"} {
		t.Run(phase, func(t *testing.T) {
			trial, name := echoRequiredCarryTrial(t, phase)
			state := trial.instance.Snapshot().State
			gate, route, cycle := state["southernGate"], state["bossRoute"], state["bossCycle"]
			observe := func(generation int, live, dead bool) {
				trial.send("strike.object", map[string]any{"name": name, "generation": generation,
					"authorityGeneration": generation, "hasLiveEntity": live, "boundDead": dead})
			}
			batch := func(generation int, sequence int) {
				trial.send("strike.carry.batch-complete", map[string]any{"resourceJoin": "0000000000000001",
					"boundDeaths": []map[string]any{{"name": name, "authorityGeneration": generation, "sequence": sequence}}})
			}
			observe(7, false, true)
			batch(7, trial.sequence)
			if trial.count("encounter.activate", "strike.carry.recover") != 0 {
				t.Fatal("initial dead/unbound pickup was restarted without prior live proof")
			}
			observe(7, true, false)
			observe(7, true, false) // A dropped live pickup is still recoverable.
			observe(7, false, false)
			batch(7, trial.sequence)
			if trial.count("encounter.activate", "strike.carry.recover") != 0 {
				t.Fatal("missing getter or live drop was treated as destruction")
			}
			observe(7, false, true)
			deathSequence := trial.sequence
			if trial.count("encounter.activate", "strike.carry.recover") != 0 {
				t.Fatal("recovery was emitted before the packet finished")
			}
			batch(7, deathSequence-1)
			if trial.count("encounter.activate", "strike.carry.recover") != 0 {
				t.Fatal("an older death sequence authorized recovery")
			}
			batch(7, deathSequence)
			batch(7, deathSequence)
			observe(7, false, true)
			batch(7, trial.sequence)
			if trial.count("encounter.activate", "strike.carry.recover") != 1 {
				t.Fatal("one native allocation caused duplicate recovery commands")
			}
			state = trial.instance.Snapshot().State
			if state["phase"] != phase || state["southernGate"] != gate || state["bossRoute"] != route || state["bossCycle"] != cycle {
				t.Fatal("recovery credited a delivery or changed earned gate state", state)
			}
			observe(8, false, true)
			batch(8, trial.sequence)
			if trial.count("encounter.activate", "strike.carry.recover") != 1 {
				t.Fatal("old live proof leaked into the replacement generation")
			}
			observe(8, true, false)
			observe(8, false, true)
			batch(8, trial.sequence)
			if trial.count("encounter.activate", "strike.carry.recover") != 2 {
				t.Fatal("a new independently live/dead pickup could not recover")
			}
		})
	}
}

func TestEchoCarryRecoveryRejectsRetiredObservationEpoch(t *testing.T) {
	trial, name := echoRequiredCarryTrial(t, "north_charge")
	for _, live := range []bool{true, false} {
		trial.send("strike.object", map[string]any{"name": name, "generation": 7, "authorityGeneration": 7,
			"hasLiveEntity": live, "boundDead": !live})
	}
	old := trial.instance.Snapshot().State
	deathSequence := trial.sequence
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.carry.batch-complete", map[string]any{
		"scene": old["scene"], "epoch": old["sceneEpoch"], "observationEpoch": old["observationEpoch"],
		"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{{
			"name": name, "authorityGeneration": 7, "sequence": deathSequence,
		}},
	})
	trial.send("strike.object", map[string]any{"name": name, "generation": 7, "authorityGeneration": 7,
		"hasLiveEntity": false, "boundDead": true})
	trial.send("strike.carry.batch-complete", map[string]any{"resourceJoin": "0000000000000002",
		"boundDeaths": []map[string]any{{"name": name, "authorityGeneration": 7, "sequence": trial.sequence}}})
	if trial.count("encounter.activate", "strike.carry.recover") != 0 {
		t.Fatal("reconnected observation borrowed prior live/death proof")
	}
}
