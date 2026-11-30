package game_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type dreadPatrolTrial struct {
	*missionHarness
}

func newDreadPatrolTrial(t *testing.T) *dreadPatrolTrial {
	t.Helper()
	h := openMission(t, game.DreadPatrolDefinition())
	h.dispatch("activity.created", nil)
	h.dispatch("activity.ready", nil)
	h.dispatch("strike.scene.ready", map[string]any{"id": "hull"})
	return &dreadPatrolTrial{missionHarness: h}
}

func (trial *dreadPatrolTrial) beacon(index int) {
	trial.t.Helper()
	trial.dispatch("strike.object", map[string]any{
		"name":       fmt.Sprintf("beacon%d", index),
		"generation": 3, "authorityGeneration": 3, "hasLiveEntity": true,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true,
	})
}

func (trial *dreadPatrolTrial) scout(count int, at int64) {
	trial.t.Helper()
	trial.dispatch("dread-patrol.scout", map[string]any{
		"name": "scout", "count": count,
		"revision": trial.snapshot().State["scoutRevision"], "atUnixMilli": at,
	})
}

func (trial *dreadPatrolTrial) timer(at int64) {
	trial.t.Helper()
	state := trial.snapshot().State
	key := "scoutDeadline"
	if state["phase"] == "race" {
		key = "raceDeadline"
	}
	trial.dispatch("dread-patrol.timer.elapsed", map[string]any{
		"deadline": state[key], "revision": state["timerRevision"], "atUnixMilli": at,
	})
}

func (trial *dreadPatrolTrial) reachRace() {
	trial.t.Helper()
	trial.beacon(0)
	trial.scout(1, 100000)
	trial.timer(100000 + game.DreadPatrolScoutDurationMillis)
	trial.requirePhase("plant1")
	trial.dispatch("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.beacon(1)
	trial.requirePhase("race")
}

func (trial *dreadPatrolTrial) reachHunt() {
	trial.t.Helper()
	trial.reachRace()
	for index := 0; index < 11; index++ {
		trial.dispatch("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index), "atUnixMilli": 120000 + index*100})
	}
	trial.requirePhase("plant2")
	trial.dispatch("strike.scene.ready", map[string]any{"id": "souls"})
	trial.beacon(2)
	trial.dispatch("strike.scene.ready", map[string]any{"id": "trench"})
	trial.requirePhase("hunt")
}

func dreadPatrolHuntName(group, blight int) string {
	if group < 2 {
		return fmt.Sprintf("taken_hunt_shroud._blight_group[%d]._blight[%d]", group, blight)
	}
	return fmt.Sprintf("taken_hunt_shroud_ultra_group._blight[%d]", blight)
}

func (trial *dreadPatrolTrial) clearHuntGroup(group int) {
	trial.t.Helper()
	for blight := 0; blight < 3; blight++ {
		prefix := dreadPatrolHuntName(group, blight)
		trial.dispatch("strike.object", map[string]any{
			"name": prefix + "._blight", "generation": 3,
			"authorityGeneration": 3, "boundDead": true, "hasLiveEntity": false,
		})
		for squad := 0; squad < 2; squad++ {
			if group == 2 && blight == 0 && squad == 1 {
				continue
			}
			trial.dispatch("strike.squad", map[string]any{
				"name":       fmt.Sprintf("%s._sq_taken[%d]", prefix, squad),
				"generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1},
			})
		}
	}
}

func TestDreadPatrolScoutRequiresContinuousOccupancyAndRejectsBackwardTime(t *testing.T) {
	trial := newDreadPatrolTrial(t)
	// Pre-beacon scout and skirmish clears do not advance plant0.
	trial.scout(1, 100000)
	trial.timer(200000)
	trial.dispatch("strike.squad", map[string]any{
		"name": "scout:sp_enc_ca_plateau_e._squad[0]", "generation": 4, "authorityGeneration": 4,
		"quota": []int{1}, "consumedByTemplate": []int{1},
	})
	trial.requirePhase("plant0")

	// Wrong revision beacon rejected; valid beacon enters scout.
	trial.dispatch("strike.object", map[string]any{
		"name": "beacon0", "generation": 3, "authorityGeneration": 3, "hasLiveEntity": true,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 2, "interactionActive": true,
	})
	trial.requirePhase("plant0")
	trial.beacon(0)
	trial.requirePhase("scout")

	// Optional scout skirmish clear does not substitute for the scout timer.
	trial.dispatch("strike.squad", map[string]any{
		"name": "scout:sp_enc_ca_plateau_e._squad[0]", "generation": 4, "authorityGeneration": 4,
		"quota": []int{1}, "consumedByTemplate": []int{1},
	})
	trial.requirePhase("scout")

	// Backward scout timestamp after leaving does not restart the scout timer.
	trial.scout(1, 100000)
	trial.scout(0, 103700)
	trial.scout(1, 103699)
	trial.timer(200000)
	trial.requirePhase("scout")

	// Leaving mid-window invalidates old deadline; observation restart requires fresh revision.
	trial.scout(1, 200000)
	old := trial.snapshot().State
	trial.timer(200000 + game.DreadPatrolScoutDurationMillis - 3701)
	trial.requirePhase("scout")
	trial.scout(0, 201000)
	trial.dispatch("dread-patrol.timer.elapsed", map[string]any{"deadline": old["scoutDeadline"], "revision": old["timerRevision"], "atUnixMilli": 210000})
	trial.requirePhase("scout")

	trial.scout(1, 220000)
	trial.reopen()
	trial.dispatch("strike.observation.restarted", nil)
	trial.dispatch("strike.scene.ready", map[string]any{"id": "hull"})
	trial.dispatch("dread-patrol.scout", map[string]any{"name": "scout", "count": 1, "revision": old["scoutRevision"], "atUnixMilli": 230000})
	trial.timer(240000)
	trial.requirePhase("scout")

	trial.scout(1, 250000)
	trial.timer(250000 + game.DreadPatrolScoutDurationMillis)
	trial.requirePhase("plant1")
}

func TestDreadPatrolRaceCheckpointsDecayRetryAndRestart(t *testing.T) {
	trial := newDreadPatrolTrial(t)
	trial.reachRace()
	// Duplicate checkpoint does not recharge.
	trial.dispatch("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
	for range 10 {
		trial.dispatch("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
	}
	if charge := trial.snapshot().State["raceCharge"]; charge != float64(game.DreadPatrolRaceNormalCharge) {
		t.Fatalf("duplicate checkpoint recharged race: %v", charge)
	}
	// Decay to zero returns to plant1; unarmed race rejects contacts.
	trial.dispatch("strike.trigger", map[string]any{"name": "race-gold-3", "atUnixMilli": 120000})
	trial.timer(134000)
	trial.requirePhase("plant1")
	trial.dispatch("strike.trigger", map[string]any{"name": "race-gold-0", "atUnixMilli": 134000})
	trial.requirePhase("plant1")

	// Unfinished race resets across observation restart and needs a fresh beacon.
	trial.beacon(1)
	trial.requirePhase("race")
	trial.dispatch("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 140000})
	trial.dispatch("strike.observation.restarted", nil)
	trial.dispatch("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.requirePhase("plant1")

	// Fresh beacon completes race; completed race survives death and observation restart.
	trial.beacon(1)
	for index := 0; index < 3; index++ {
		trial.dispatch("strike.trigger", map[string]any{"name": fmt.Sprintf("race-gold-%d", index), "atUnixMilli": 150000})
	}
	trial.requirePhase("race")
	for index := 0; index < 3; index++ {
		trial.dispatch("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index), "atUnixMilli": 150000})
	}
	trial.requirePhase("plant2")
	trial.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.dispatch("player.respawned", nil)
	trial.dispatch("strike.scene.ready", map[string]any{"id": "souls"})
	trial.dispatch("strike.observation.restarted", nil)
	trial.dispatch("strike.scene.ready", map[string]any{"id": "souls"})
	trial.requirePhase("plant2")
	if trial.hasCommand("activity.complete", "") {
		t.Fatal("restart prematurely completed mission")
	}
	for _, id := range []string{"beacon-0", "scout-complete", "beacon-1", "race-complete"} {
		if got := trial.commandCount("encounter.activate", "presentation/"+id); got != 1 {
			t.Fatalf("presentation/%s=%d, want 1", id, got)
		}
	}
	if trial.hasCommand("encounter.activate", "presentation/beacon-2") || trial.hasCommand("encounter.activate", "presentation/hunt-complete") {
		t.Fatal("race completion emitted future presentation cues")
	}
}

func TestDreadPatrolRacePolicyMatchesRetailHUDIntervals(t *testing.T) {
	path := "../../../testdata/research/ps3/analysis/20261015-dread-patrol-retail-race/hud-observations.json"
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		DirectSamples []struct {
			SourceSeconds float64
			ChargePercent int
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	samples := make(map[float64]int, len(fixture.DirectSamples))
	for _, sample := range fixture.DirectSamples {
		samples[sample.SourceSeconds] = sample.ChargePercent
	}
	chargeAt := func(t *testing.T, seconds float64) int {
		t.Helper()
		charge, ok := samples[seconds]
		if !ok {
			t.Fatalf("retail HUD sample missing at %g seconds", seconds)
		}
		return charge
	}

	t.Run("blue-contact", func(t *testing.T) {
		trial := newDreadPatrolTrial(t)
		trial.reachRace()
		trial.dispatch("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
		charge := trial.snapshot().State["raceCharge"].(float64)
		observedGain := chargeAt(t, 512) - chargeAt(t, 511)
		if charge < float64(observedGain) || charge > float64(observedGain)+3 {
			t.Fatalf("blue charge=%g, retail interpolated gain=%d", charge, observedGain)
		}
	})

	for _, interval := range []struct{ start, end float64 }{{513, 520}, {585, 589.5}} {
		t.Run(fmt.Sprintf("decay-%g-%g", interval.start, interval.end), func(t *testing.T) {
			trial := newDreadPatrolTrial(t)
			trial.reachRace()
			trial.dispatch("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
			before := trial.snapshot().State["raceCharge"].(float64)
			trial.timer(120000 + int64(math.Round((interval.end-interval.start)*1000)))
			trial.requirePhase("race")
			after := trial.snapshot().State["raceCharge"].(float64)
			observedLoss := chargeAt(t, interval.start) - chargeAt(t, interval.end)
			maxRoundedRate := (float64(observedLoss) + 1) / (interval.end - interval.start)
			tolerance := 1.0 + 2*maxRoundedRate/30
			if math.Abs((before-after)-float64(observedLoss)) > tolerance {
				t.Fatalf("decay=%g over %gs, retail loss=%d (+/-%g)", before-after,
					interval.end-interval.start, observedLoss, tolerance)
			}
		})
	}

	t.Run("blue-only-completion-cap", func(t *testing.T) {
		trial := newDreadPatrolTrial(t)
		trial.reachRace()
		for index := 0; index < 3; index++ {
			trial.dispatch("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index),
				"atUnixMilli": 120000 + index*100})
		}
		trial.requirePhase("race")
		trial.dispatch("strike.trigger", map[string]any{"name": "race-normal-3", "atUnixMilli": 120300})
		trial.requirePhase("plant2")
		if charge := trial.snapshot().State["raceCharge"]; charge != float64(chargeAt(t, 590.75)) {
			t.Fatalf("completion charge=%v, retail cap=%d", charge, chargeAt(t, 590.75))
		}
	})
}

func TestDreadPatrolHuntRequiresBlightsFiniteCohortsAndIndependentBossKill(t *testing.T) {
	for _, killFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("killFirst=%v", killFirst), func(t *testing.T) {
			trial := newDreadPatrolTrial(t)
			trial.reachHunt()
			trial.clearHuntGroup(1)
			if trial.snapshot().State["huntGroup"] != float64(0) {
				t.Fatal("future hunt group advanced")
			}
			trial.clearHuntGroup(0)
			trial.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
			oldEpoch := trial.snapshot().State["sceneEpoch"].(float64)
			trial.dispatch("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
			if trial.snapshot().State["huntGroup"] != float64(1) {
				t.Fatal("earned hunt group lost on checkpoint retry")
			}
			trial.clearHuntGroup(1)
			boss := dreadPatrolHuntName(2, 0) + "._sq_taken[0]"
			kill := func(generation int) {
				trial.dispatch("strike.quest.kill", map[string]any{"name": boss, "authorityGeneration": generation, "atUnixMilli": 300000})
			}
			if killFirst {
				kill(4)
			}
			trial.clearHuntGroup(2)
			if !killFirst {
				trial.requirePhase("hunt")
				if trial.hasCommand("activity.complete", "") {
					t.Fatal("quota alone completed boss")
				}
				kill(5)
				trial.requirePhase("hunt")
				kill(4)
			}
			trial.requirePhase("mission_complete")
			kill(4)
			trial.clearHuntGroup(2)
			if trial.commandCount("activity.complete", "") != 1 {
				t.Fatal("completion was repeated")
			}
			trial.dispatch("mission.countdown.elapsed", nil)
			trial.dispatch("mission.countdown.elapsed", nil)
			if trial.commandCount("activity.results", "") != 1 {
				t.Fatal("results were repeated")
			}
		})
	}
}
