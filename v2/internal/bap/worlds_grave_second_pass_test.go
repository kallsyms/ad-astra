package bap

import (
	"encoding/json"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// The complete original S05 records independently qualify these activations.
// Mode-2 spatial prerequisites retain their native elapsed age; this test does
// not equate their early activation with audible speech at the landing site.
func TestWorldsGraveSecondPassOriginalStartupBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "worlds-grave-startup")
		ready := earthMoonRetailPlayerInput(t, retail, 1517)
		started := earthMoonRetailPlayerInput(t, retail, 1583)
		initial := earthMoonRetailAnchors(t, retail, 1585, worldsGraveHelper)
		landing := earthMoonRetailAnchors(t, retail, 1610, worldsGraveHelper)
		if len(initial) != 4 || len(landing) != 1 {
			t.Fatal("independent original startup batch changed", initial, landing)
		}
		ticks := landing[0].Authority.StartTick - initial[0].Authority.StartTick
		if time.Duration(ticks)*earthMoonRetailTickInterval(t, retail) != 2500*time.Millisecond {
			t.Fatal("original owning-clock interval changed", ticks)
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "worlds-grave", Selection: worldsGraveSelection,
			Scenes: map[int]int32{1: 8}, Startup: true, OriginUS: ready.TimestampUS,
		})
		var coldScope []StorySensorKey
		for _, anchor := range append(slices.Clone(initial), landing...) {
			coldScope = append(coldScope, anchor.Resource.key(t))
		}
		// This bounded original fixture retains the activation outputs, but no
		// complete earlier constructor. Check the generated cold wire as an
		// invariant without claiming an absent original constructor oracle.
		trial.Refresh(t, 1)
		cold := make(map[StorySensorKey]bool)
		for _, row := range trial.Observations() {
			if !slices.Contains(coldScope, row.Key) {
				continue
			}
			if row.State.Marker != SequenceStoppedMarker || row.State.StartTick != -1 {
				t.Fatal("cold authority started captured presentation before readiness", row)
			}
			cold[row.Key] = true
		}
		if len(cold) != len(coldScope) {
			t.Fatal("cold constructor omitted a captured startup controller", cold)
		}
		scope := earthMoonRetailScope(t, retail, worldsGraveHelper)
		mark := trial.Mark()
		trial.Input(t, 1, ready)
		trial.AssertNone(t, mark, scope...)
		trial.Input(t, 1, started)
		trial.Assert(t, mark, scope, initial...)
		earthMoonAssertRetailNativeAge(t, trial, mark, initial)
		published := make(map[StorySensorKey]retailPresentationObservation)
		for _, row := range trial.Observations()[mark:] {
			published[row.Key] = row
		}
		if trial.activity.game.Snapshot().State["phase"] == "loading" {
			t.Fatal("landing interval blocked gameplay startup")
		}
		deadline := startupPresentationDeadline(t, trial)
		mark = trial.Mark()
		time.Sleep(time.Until(deadline) - time.Nanosecond)
		trial.AssertNone(t, mark, scope...)
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		trial.Assert(t, mark, scope, landing...)
		earthMoonAssertRetailNativeAge(t, trial, mark, landing)
		for _, row := range trial.Observations()[mark:] {
			if row.Key == landing[0].Resource.key(t) {
				if row.State.StartTick-published[initial[0].Resource.key(t)].State.StartTick != ticks {
					t.Fatal("writer lost the original activation interval", published, row)
				}
				published[row.Key] = row
			}
		}
		mark = trial.Mark()
		trial.Input(t, 1, started)
		time.Sleep(3 * time.Second)
		synctest.Wait()
		trial.AssertNone(t, mark, scope...)
		trial.Refresh(t, 1)
		retained := make(map[StorySensorKey]bool)
		for _, row := range trial.Observations()[mark:] {
			if prior, ok := published[row.Key]; ok && row.Refresh {
				assertRetailPresentationRetainedAge(t, prior, row)
				retained[row.Key] = true
			}
		}
		if len(retained) != len(coldScope) {
			t.Fatal("snapshot omitted a captured startup controller", retained)
		}
		output, err := json.Marshal(trial.Observations())
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_WORLDS_STARTUP_WRITER_JSON=%s", output)
	})
}

func TestWorldsGraveSecondPassTravelCannotStartCapturedStartupControllers(t *testing.T) {
	trial := newWorldsGraveAVTrial(t)
	scope := []StorySensorKey{
		{worldsGraveHelper, 5, 0}, {worldsGraveHelper, 5, 3}, {worldsGraveHelper, 5, 5},
		{worldsGraveHelper, 5, 6}, {worldsGraveHelper, 5, 9},
	}
	mark := trial.Mark()
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "route-1", 8)
	trial.enter(t, "wisdom", 104)
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-landing"})
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-bridge"})
	trial.enter(t, "circle", 40)
	trial.send(t, "strike.trigger", map[string]any{"name": "knight-near"})
	trial.AssertNone(t, mark, scope...)
	// This admitted-cutoff fixture deliberately bypasses native startup. Its
	// travel events must not manufacture finite startup audio during restore.
	worldsGraveAVResume(t, trial)
	trial.AssertNone(t, mark, scope...)
}
