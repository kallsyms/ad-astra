package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func saberArcHallActivations(runtime *game.Instance) int {
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "arc_hall" {
			count++
		}
	}
	return count
}

func saberHeldCharge(sequence int, selected bool) map[string]any {
	event := saberCarryObservation(7, sequence, true, false)
	character, playerIndex := "2000000011f35ec8", 5
	if !selected {
		character, playerIndex = "2000000011f35ec9", 6
	}
	event["hasParent"], event["parentCharacterKey"], event["parentIsSelectedCharacter"] = true, character, selected
	event["parentPlayerSensor"] = map[string]any{"registry": 0x4786c0e0, "family": 12, "index": playerIndex}
	return event
}

func TestFallenSaberArcHallWaitsForCurrentAdmittedChargePickup(t *testing.T) {
	for _, selected := range []bool{true, false} {
		name := "selected-player"
		if !selected {
			name = "admitted-teammate"
		}
		t.Run(name, func(t *testing.T) {
			runtime, send := saberCarryTrial(t)
			if saberArcHallActivations(runtime) != 0 {
				t.Fatal("coolant destruction started the pickup Exploders")
			}
			send("strike.object", saberCarryObservation(7, 1, true, false))
			foreign := saberHeldCharge(2, false)
			delete(foreign, "parentPlayerSensor")
			send("strike.object", foreign)
			stale := saberHeldCharge(3, selected)
			stale["generation"] = 6
			send("strike.object", stale)
			absent := saberHeldCharge(4, selected)
			absent["hasLiveEntity"] = false
			send("strike.object", absent)
			if saberArcHallActivations(runtime) != 0 {
				t.Fatal("loose, foreign, stale or absent charge started Exploders")
			}
			send("strike.object", saberHeldCharge(5, selected))
			send("strike.object", saberHeldCharge(5, selected))
			send("strike.object", saberHeldCharge(6, selected))
			dropped := saberHeldCharge(7, selected)
			dropped["hasParent"] = false
			send("strike.object", dropped)
			send("strike.object", saberHeldCharge(8, selected))
			send("strike.observation.restarted", nil)
			send("strike.object", saberHeldCharge(1, selected))
			if saberArcHallActivations(runtime) != 1 || runtime.Snapshot().State["phase"] != "carry" {
				t.Fatal("duplicate, drop/repick or reconnect replenished the finite cohort")
			}
		})
	}
}

func TestFallenSaberArcHallReentryRetainsClearsAndWipeRearmsPickup(t *testing.T) {
	runtime, send := saberCarryTrial(t)
	send("strike.squad", map[string]any{"name": "sq_mind_a_arc_hall", "sequence": 1, "generation": 7, "authorityGeneration": 7, "quota": []int{4}, "consumedByTemplate": []int{4}})
	if runtime.Snapshot().State["arcHallCleared"].(map[string]any)["sq_mind_a_arc_hall"] == true {
		t.Fatal("unstarted cohort banked a future clear")
	}
	send("strike.object", saberHeldCharge(1, true))
	send("strike.squad", map[string]any{"name": "sq_mind_a_arc_hall", "sequence": 2, "generation": 7, "authorityGeneration": 7, "quota": []int{4}, "consumedByTemplate": []int{4}})
	if runtime.Snapshot().State["phase"] != "carry" {
		t.Fatal("optional Exploder clear advanced the carry gate")
	}
	send("strike.scene.ready", map[string]any{"id": "route-11"})
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	if runtime.Snapshot().State["arcHallCleared"].(map[string]any)["sq_mind_a_arc_hall"] != true || saberArcHallActivations(runtime) != 2 {
		t.Fatal("ordinary reentry lost earned clear or active cohort restoration")
	}
	oldEpoch := runtime.Snapshot().State["sceneEpoch"]
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch.(float64) + 1})
	if runtime.Snapshot().State["arcHallStarted"] != false || len(runtime.Snapshot().State["arcHallCleared"].(map[string]any)) != 0 || runtime.Snapshot().State["phase"] != "bunker_defense" {
		t.Fatal("bunker retry did not reset the pickup prerequisites")
	}
	stale := saberHeldCharge(9, true)
	stale["epoch"] = oldEpoch
	send("strike.object", stale)
	if saberArcHallActivations(runtime) != 2 {
		t.Fatal("old attempt pickup started replacement Exploders")
	}
}

func TestFallenSaberDepositCancelsUnpickedArcHall(t *testing.T) {
	runtime, send := saberCarryTrial(t)
	send("strike.object", map[string]any{"name": "deposit", "sequence": 1, "generation": 7, "authorityGeneration": 7,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("strike.object", saberHeldCharge(1, true))
	if runtime.Snapshot().State["phase"] != "reach_arena" || saberArcHallActivations(runtime) != 0 {
		t.Fatal("late pickup revived Exploders after the accepted deposit")
	}
}
