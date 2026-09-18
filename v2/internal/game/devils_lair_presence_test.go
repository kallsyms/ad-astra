package game_test

import (
	"encoding/json"
	"os"
	"testing"
)

// The fixture preserves optional-field absence, frame order and native sequence.
// G's startup must remain 1a; F may advance only at the final actual clear.
func TestDevilsLairRefineryPopulationCaptureFixtures(t *testing.T) {
	raw, err := os.ReadFile("../../../progress_logs/devils-lair-20260918-evidence/refinery-population-witness.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name    string
			Records []struct {
				Frame, Index, Sequence int
				Fields                 map[string]int
			}
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			h := newStrike(t, nil)
			h.startRefinery()
			if tc.Name == "hardware" {
				h.clear(strikeStages[0][1])
			}
			for _, r := range tc.Records {
				name := strikeStages[0][r.Index-24]
				data := map[string]any{"scene": "refinery", "epoch": 1, "name": name, "sequence": r.Sequence, "state": r.Fields["7"]}
				if count, present := r.Fields["3"]; present {
					data["memberCount"] = count
				}
				event := h.send("strike.squad.state", data)
				want := "1a"
				if tc.Name == "F" && r.Frame >= 1623 || tc.Name == "hardware" && r.Frame >= 4403 {
					want = "1b"
				}
				if got := h.i.Snapshot().State["stage"]; got != want {
					t.Fatalf("frame%d seq%d: stage=%v want%s", r.Frame, r.Sequence, got, want)
				}
				h.dispatch(event) // Persisted event dedup must not change the decision.
				h.stage(want)
			}
			want := 1
			if tc.Name == "G" {
				want = 0
			}
			if n := countStrike(h.i, "encounter.activate", "devils_lair_refinery_1b"); n != want {
				t.Fatalf("activations=%d want%d", n, want)
			}
		})
	}
}

func TestDevilsLairRefineryThreeRetainsScopeAndInterruptionGuards(t *testing.T) {
	for _, mode := range []string{"before-stage", "wrong-epoch", "wrong-scene", "stale", "during-death"} {
		t.Run(mode, func(t *testing.T) {
			h := newStrike(t, nil)
			h.send("activity.ready", nil)
			h.arrival("refinery", 1)
			a, b := strikeStages[0][0], strikeStages[0][1]
			event := map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 10, "state": 3, "memberCount": 1}
			if mode == "before-stage" {
				h.send("strike.squad.state", event)
			}
			h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
			switch mode {
			case "wrong-epoch":
				event["epoch"] = 2
			case "wrong-scene":
				event["scene"] = "blast"
			case "stale":
				h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 11, "state": 1})
			case "during-death":
				h.send("combat.report", map[string]any{"kind": "death"})
			}
			if mode != "before-stage" {
				h.send("strike.squad.state", event)
			}
			if mode == "during-death" {
				h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
			}
			h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 12, "state": 2, "memberCount": 0})
			h.clear(b)
			h.stage("1a")
			h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 13, "state": 3, "memberCount": 1})
			h.stage("1a")
			h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 14, "state": 2, "memberCount": 0})
			h.stage("1b")
		})
	}
}

func TestDevilsLairStateThreeDoesNotCompleteWalker(t *testing.T) {
	h := newStrike(t, nil)
	h.startRefinery()
	h.refinery()
	h.arrival("blast", 2)
	h.state("sq_tank", 3)
	h.state("sq_tank", 2)
	h.phase("walker")
	h.clear("sq_tank")
	h.phase("reach_lair")
}

func TestDevilsLairRefinerySparsePopulationAndStaleCount(t *testing.T) {
	for _, mode := range []string{"startup-count", "stale-zero", "positive-clear", "missing-zero", "reopened-clear", "invalid-count"} {
		t.Run(mode, func(t *testing.T) {
			h := newStrike(t, nil)
			h.startRefinery()
			a, b := strikeStages[0][0], strikeStages[0][1]
			report := func(sequence, state int, count any) {
				data := map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": sequence, "state": state}
				if count != nil {
					data["memberCount"] = count
				}
				h.send("strike.squad.state", data)
			}
			switch mode {
			case "startup-count":
				report(1, 1, 1)
				report(2, 3, nil)
				report(3, 2, 0)
			case "stale-zero":
				report(2, 3, 1)
				report(1, 3, 0)
				report(3, 2, nil)
			case "positive-clear":
				report(1, 3, 1)
				report(2, 2, 1)
			case "missing-zero":
				report(1, 4, 1)
				report(2, 2, nil)
			case "reopened-clear":
				report(1, 3, 1)
				report(2, 2, 0)
				report(3, 3, nil)
				report(4, 2, nil)
			case "invalid-count":
				for _, count := range []any{-1, 64, 1.5, "1"} {
					report(99, 3, count)
				}
				report(1, 2, 0)
			}
			h.clear(b)
			h.stage("1a")
			report(10, 3, 2)
			report(11, 3, nil)
			report(12, 4, 0)
			h.stage("1a") // Zero alone is not a clear; sparse state must also become2.
			report(13, 2, nil)
			h.stage("1b")
		})
	}
}
