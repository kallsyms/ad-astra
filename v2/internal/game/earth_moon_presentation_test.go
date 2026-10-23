package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func earthMoonCueCount(run *game.Instance, cue string) int {
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "presentation/"+cue {
			count++
		}
	}
	return count
}

func TestEarthMoonPresentationLastArrayDoesNotDuplicateGoOwnedLanding(t *testing.T) {
	// The BAP startup producer owns Playing and the landing cue 25 ticks later.
	// TestLastArrayAVOriginalPlayingBatchAndLandingAreSeparatedBy25Ticks checks
	// that actual-writer positive against independent original capture anchors.
	for _, sceneFirst := range []bool{false, true} {
		for _, scene := range []string{"mothyards", "array"} {
			run, send := authoredMissionTrial(t, game.LastArrayDefinition())
			if sceneFirst {
				send("strike.scene.ready", map[string]any{"id": scene})
			}
			send("activity.ready", nil)
			if !sceneFirst {
				send("strike.scene.ready", map[string]any{"id": scene})
			}
			send("activity.ready", nil)
			for _, cue := range []string{"startup-landing", "landing"} {
				if earthMoonCueCount(run, cue) != 0 {
					t.Fatal("script duplicated Go-owned startup presentation", sceneFirst, scene, cue)
				}
			}
		}
	}
}

func TestEarthMoonPresentationLastArrayUsesDistinctTrustedPickupMilestones(t *testing.T) {
	trial := newLastArrayPickupTrial(t)
	trial.pickup(1, map[string]any{"trusted": false})
	if earthMoonCueCount(trial.run, "pickup-1") != 0 {
		t.Fatal("untrusted pickup started speech")
	}
	trial.pickup(1, nil)
	trial.pickup(1, nil)
	trial.send("strike.observation.restarted", nil)
	trial.pickup(2, nil)
	if earthMoonCueCount(trial.run, "pickup-1") != 1 || earthMoonCueCount(trial.run, "pickup-2") != 0 {
		t.Fatal("duplicate or pre-readiness pickup started another remark")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "skywatch"})
	trial.pickup(2, nil)
	trial.pickup(3, nil)
	for _, cue := range []string{"pickup-1", "pickup-2", "pickup-3"} {
		if earthMoonCueCount(trial.run, cue) != 1 {
			t.Fatal("missing distinct pickup remark", cue)
		}
	}
	if earthMoonCueCount(trial.run, "station") != 0 {
		t.Fatal("third pickup announced the station before arrival")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "array"})
	if earthMoonCueCount(trial.run, "station") != 1 {
		t.Fatal("owned array arrival omitted station narration")
	}
}

func TestEarthMoonPresentationWorldsGraveWaitsForBothKeyFacts(t *testing.T) {
	run, send := worldsGraveKeyTrial(t)
	worldsGravePickup(send, 17, nil)
	if earthMoonCueCount(run, "key") != 0 {
		t.Fatal("key narration borrowed absent Kranox terminal")
	}
	worldsGraveDestroy(send, "kranox", false)
	worldsGravePickup(send, 17, nil)
	if earthMoonCueCount(run, "key") != 1 {
		t.Fatal("earned key did not start exactly one remark")
	}
	send("strike.scene.ready", map[string]any{"id": "grave"})
	if earthMoonCueCount(run, "grave") != 0 {
		t.Fatal("bubble admission spoke before the authored objective volume")
	}
	send("strike.trigger", map[string]any{"name": "grave-objective"})
	send("strike.interaction", map[string]any{"name": "console", "epoch": -1})
	if earthMoonCueCount(run, "deploy") != 0 {
		t.Fatal("stale deployment started the defense warning")
	}
	send("strike.interaction", map[string]any{"name": "console"})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	if earthMoonCueCount(run, "key") != 1 || earthMoonCueCount(run, "grave") != 1 || earthMoonCueCount(run, "deploy") != 1 {
		t.Fatal("observation replacement replayed narrative")
	}
}

func TestEarthMoonPresentationChamberScansFollowCompletedEndpointSet(t *testing.T) {
	for _, first := range []string{"crack-a", "crack-b"} {
		t.Run(first, func(t *testing.T) {
			run, send := chamberNightTrial(t)
			send("strike.interaction", map[string]any{"name": first, "epoch": -1})
			send("strike.interaction", map[string]any{"name": first})
			send("strike.interaction", map[string]any{"name": first})
			if earthMoonCueCount(run, "first-scan") != 1 || earthMoonCueCount(run, "scans-complete") != 0 {
				t.Fatal("first or duplicate scan selected the completed-set line")
			}
			second := "crack-a"
			if first == second {
				second = "crack-b"
			}
			send("strike.interaction", map[string]any{"name": second})
			if earthMoonCueCount(run, "scans-complete") != 1 {
				t.Fatal("distinct second scan omitted the Temple instruction")
			}
			send("strike.observation.restarted", nil)
			send("strike.scene.ready", map[string]any{"id": "hellmouth"})
			if earthMoonCueCount(run, "first-scan") != 1 || earthMoonCueCount(run, "scans-complete") != 1 {
				t.Fatal("scan restore replayed speech")
			}
		})
	}
}

func TestEarthMoonPresentationWakeningCrystalRequiresTrustedWakers(t *testing.T) {
	run, send := wakeningEarnWakers(t)
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": false})
	if earthMoonCueCount(run, "crystal") != 0 || earthMoonCueCount(run, "finished") != 0 {
		t.Fatal("unearned Waker cohort started crystal or completion speech")
	}
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	if earthMoonCueCount(run, "crystal") != 1 || earthMoonCueCount(run, "finished") != 0 {
		t.Fatal("trusted Wakers did not issue exactly one crystal instruction")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "chamber"})
	if earthMoonCueCount(run, "crystal") != 1 {
		t.Fatal("Soul restoration repeated the Waker instruction")
	}
}

func TestEarthMoonPresentationSiegeOmnigulNeedsCurrentLiveActor(t *testing.T) {
	run, send := siegeWarmindTrial(t)
	siegeWarmindEarnConsole(t, run, send)
	siegeWarmindActor(send, "omnigul", 1, 0, true, nil)
	if earthMoonCueCount(run, "omnigul") != 0 {
		t.Fatal("empty cleanup announced Omnigul")
	}
	siegeWarmindActor(send, "omnigul", 2, 14, false, map[string]any{"epoch": -1})
	if earthMoonCueCount(run, "omnigul") != 0 {
		t.Fatal("stale actor announced Omnigul")
	}
	siegeWarmindActor(send, "omnigul", 3, 14, false, nil)
	siegeWarmindActor(send, "omnigul", 4, 14, false, nil)
	if earthMoonCueCount(run, "omnigul") != 1 || earthMoonCueCount(run, "activate") != 1 {
		t.Fatal("live actor warning or separate console speech duplicated")
	}
}

func TestEarthMoonPresentationFistOutroRequiresSardonTerminal(t *testing.T) {
	run, send := fistCrotaBossTrial(t)
	fistCrotaActor(send, "sardon", 1, 0, true, nil)
	if earthMoonCueCount(run, "finished") != 0 {
		t.Fatal("unbound cleanup announced Sardon defeat")
	}
	fistCrotaActor(send, "sardon", 2, 14, false, nil)
	fistCrotaKill(send, "sardon", 2)
	fistCrotaActor(send, "sardon", 3, 0, true, nil)
	fistCrotaActor(send, "sardon", 4, 0, true, nil)
	if earthMoonCueCount(run, "finished") != 1 {
		t.Fatal("qualified Sardon terminal did not produce one outro")
	}
}
