package game_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

// These observations come from direct frames of the retail walkthrough, not
// the server policy. Integer HUD rounding and the 30fps frame boundary limit
// their precision; they calibrate a preservation policy rather than recover a
// retail server constant.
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
		snapshot := trial.run.Snapshot()
		t.Logf("script=%s definition=%s", snapshot.ScriptHash, snapshot.DefinitionHash)
		trial.send("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
		charge := trial.run.Snapshot().State["raceCharge"].(float64)
		observedGain := chargeAt(t, 512) - chargeAt(t, 511)
		// The HUD visibly interpolates 0,14,25,29. Its last reading one
		// second later allows rounding and intervening decay, not a gain10.
		if charge < float64(observedGain) || charge > float64(observedGain)+3 {
			t.Fatalf("blue charge=%g, retail interpolated gain=%d", charge, observedGain)
		}
	})

	for _, interval := range []struct{ start, end float64 }{{513, 520}, {585, 589.5}} {
		t.Run(fmt.Sprintf("decay-%g-%g", interval.start, interval.end), func(t *testing.T) {
			trial := newDreadPatrolTrial(t)
			trial.reachRace()
			trial.send("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
			before := trial.run.Snapshot().State["raceCharge"].(float64)
			trial.timer(120000 + int64(math.Round((interval.end-interval.start)*1000)))
			trial.phase("race")
			after := trial.run.Snapshot().State["raceCharge"].(float64)
			observedLoss := chargeAt(t, interval.start) - chargeAt(t, interval.end)
			// Two rounded integer readings permit one percentage point of
			// error. Two frame boundaries add a small time uncertainty.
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
			trial.send("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index),
				"atUnixMilli": 120000 + index*100})
		}
		trial.phase("race")
		trial.send("strike.trigger", map[string]any{"name": "race-normal-3", "atUnixMilli": 120300})
		trial.phase("plant2")
		if charge := trial.run.Snapshot().State["raceCharge"]; charge != float64(chargeAt(t, 590.75)) {
			t.Fatalf("completion charge=%v, retail cap=%d", charge, chargeAt(t, 590.75))
		}
	})
}
