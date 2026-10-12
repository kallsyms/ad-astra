package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func saberCarryTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
	send("strike.ghost-link", map[string]any{"name": "shore_ghost", "sequence": 1,
		"restartRevision": 1, "authorityRevision": 1, "scanning": false, "normalizedProgress": 1})
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	for _, name := range []string{"sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 2,
			"authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.object", map[string]any{"name": "coolant", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "hasLiveEntity": false, "boundDead": true})
	if runtime.Snapshot().State["phase"] != "carry" {
		t.Fatal("earned coolant destruction did not enable the required charge")
	}
	return runtime, send
}

func saberRecoveryCount(runtime *game.Instance) int {
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "strike.carry.recover" {
			count++
		}
	}
	return count
}

func saberCarryObservation(generation, sequence int, live, dead bool) map[string]any {
	return map[string]any{"name": "seraph_carry", "generation": generation,
		"authorityGeneration": generation, "sequence": sequence, "hasLiveEntity": live, "boundDead": dead}
}

func saberCarryBatch(generation, sequence int) map[string]any {
	return map[string]any{"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{{
		"name": "seraph_carry", "authorityGeneration": generation, "sequence": sequence,
	}}}
}

func TestFallenSaberCarryRecoveryRequiresPriorLiveCurrentDeathAndFinishedBatch(t *testing.T) {
	runtime, send := saberCarryTrial(t)
	send("strike.object", saberCarryObservation(7, 1, false, true))
	send("strike.carry.batch-complete", saberCarryBatch(7, 1))
	send("strike.object", saberCarryObservation(7, 2, true, false))
	send("strike.object", saberCarryObservation(7, 3, true, false)) // A dropped live charge remains usable.
	send("strike.object", saberCarryObservation(7, 4, false, false))
	send("strike.carry.batch-complete", saberCarryBatch(7, 4))
	send("strike.object", saberCarryObservation(7, 5, false, true))
	send("strike.carry.batch-complete", saberCarryBatch(7, 4))
	if saberRecoveryCount(runtime) != 0 {
		t.Fatal("initial absence, live drop, per-record death or stale sequence authorized a restart")
	}
	send("strike.carry.batch-complete", saberCarryBatch(7, 5))
	send("strike.carry.batch-complete", saberCarryBatch(7, 5))
	if saberRecoveryCount(runtime) != 1 {
		t.Fatal("one proven charge allocation did not produce exactly one recovery request")
	}
	state := runtime.Snapshot().State
	if state["phase"] != "carry" || state["objects"].(map[string]any)["coolant"].(map[string]any)["boundDead"] != true {
		t.Fatal("charge recovery changed earned coolant or mission phase", state)
	}
	send("strike.object", saberCarryObservation(8, 6, false, true))
	send("strike.carry.batch-complete", saberCarryBatch(8, 6))
	if saberRecoveryCount(runtime) != 1 {
		t.Fatal("replacement generation borrowed the previous generation's live proof")
	}
	send("strike.object", saberCarryObservation(8, 7, true, false))
	send("strike.object", saberCarryObservation(8, 8, false, true))
	send("strike.carry.batch-complete", saberCarryBatch(8, 8))
	if saberRecoveryCount(runtime) != 2 {
		t.Fatal("independently live replacement charge could not recover after its own destruction")
	}
}

func TestFallenSaberCarryDepositAcknowledgmentWinsInBothRecordOrders(t *testing.T) {
	for _, deathFirst := range []bool{true, false} {
		name := "ack-first"
		if deathFirst {
			name = "death-first"
		}
		t.Run(name, func(t *testing.T) {
			runtime, send := saberCarryTrial(t)
			send("strike.object", saberCarryObservation(7, 1, true, false))
			death := func() { send("strike.object", saberCarryObservation(7, 2, false, true)) }
			deposit := func() {
				send("strike.object", map[string]any{"name": "deposit", "sequence": 1,
					"generation": 7, "authorityGeneration": 7, "authorityInteractionRevision": 1,
					"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
			}
			if deathFirst {
				death()
				deposit()
			} else {
				deposit()
				death()
			}
			send("strike.carry.batch-complete", saberCarryBatch(7, 2))
			if runtime.Snapshot().State["phase"] != "reach_arena" || saberRecoveryCount(runtime) != 0 {
				t.Fatal("same-batch earned deposit lost to carry destruction")
			}
		})
	}
}

func TestFallenSaberCarryRecoveryRejectsRetiredObserverAndInterruptedRun(t *testing.T) {
	for _, interrupt := range []bool{false, true} {
		name := "reconnected-observer"
		if interrupt {
			name = "interrupted-run"
		}
		t.Run(name, func(t *testing.T) {
			runtime, send := saberCarryTrial(t)
			send("strike.object", saberCarryObservation(7, 1, true, false))
			send("strike.object", saberCarryObservation(7, 2, false, true))
			state := runtime.Snapshot().State
			batch := saberCarryBatch(7, 2)
			batch["scene"], batch["epoch"], batch["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
			if interrupt {
				send("combat.report", map[string]any{"kind": "death", "solo": true})
			} else {
				send("strike.observation.restarted", nil)
			}
			send("strike.carry.batch-complete", batch)
			if saberRecoveryCount(runtime) != 0 {
				t.Fatal("retired observer or interrupted run authorized charge replacement")
			}
		})
	}
}
