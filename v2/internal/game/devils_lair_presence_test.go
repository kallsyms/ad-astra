package game_test

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

//go:embed testdata/devils_lair_x_hive02.json
var devilsXHive02 []byte

//go:embed testdata/devils_lair_j_sparse_four.json
var devilsJPopulationFixture []byte

//go:embed testdata/devils_lair_w_walker_presence.json
var devilsWWalkerPresence []byte

//go:embed testdata/devils_lair_z_lair_presence.json
var devilsZLairPresence []byte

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
				h.stage(want)
				h.dispatch(event)
				h.stage(want)
			}
			want := 1
			if tc.Name == "G" {
				want = 0
			}
			if n := countStrike(h.i, "encounter.activate", "devils_lair_refinery_1b"); n != want {
				t.Fatalf("activations=%d want %d", n, want)
			}
		})
	}
}

func TestDevilsLairEmbeddedPopulationCaptureFixtures(t *testing.T) {
	t.Run("X-hive02-independent-four", func(t *testing.T) {
		var fixture struct {
			Activation struct{ Frame int }
			Records    []struct {
				Frame, Sequence int
				Fields          map[string]int
			}
		}
		if err := json.Unmarshal(devilsXHive02, &fixture); err != nil {
			t.Fatal(err)
		}
		store := newMissionMemStore()
		h := newStrike(t, store)
		h.startRefinery()
		for _, groups := range strikeStages[:5] {
			h.clear(groups...)
		}
		h.stage("3a")
		h.clear("sq_objective_hive01", "sq_objective_fallen03a", "sq_objective_fallen03b")
		for _, r := range fixture.Records {
			if r.Frame < fixture.Activation.Frame {
				continue
			}
			e := game.Event{ID: fmt.Sprintf("X/%d/%d", r.Frame, r.Sequence), Type: "strike.squad.state", Data: map[string]any{"scene": "refinery", "epoch": 1, "name": "sq_objective_hive02", "sequence": r.Sequence, "state": r.Fields["7"]}}
			h.dispatch(e)
			h.dispatch(e)
			if r.Sequence == 15 {
				var err error
				h.i, err = game.OpenDefinition(t.Context(), "strike-test", "owner", game.DevilsLairDefinition(), store)
				if err != nil {
					t.Fatal(err)
				}
				h.dispatch(e)
			}
			want := "3a"
			if r.Sequence == 39 {
				want = "3b"
			}
			h.stage(want)
		}
		if countStrike(h.i, "encounter.activate", "devils_lair_refinery_3b") != 1 {
			t.Fatal("X clear did not advance once")
		}
	})

	t.Run("J-sparse-four", func(t *testing.T) {
		var fixture struct {
			FinalRevision int `json:"final_revision"`
			Records       []struct {
				Revision int
				Data     map[string]any
			}
		}
		if err := json.Unmarshal(devilsJPopulationFixture, &fixture); err != nil {
			t.Fatal(err)
		}
		store := newMissionMemStore()
		h := newStrike(t, store)
		h.startRefinery()
		for _, groups := range strikeStages[:6] {
			h.clear(groups...)
		}
		h.stage("3b")
		for _, r := range fixture.Records {
			ev := game.Event{ID: fmt.Sprintf("J/revision/%d", r.Revision), Type: "strike.squad.state", Data: r.Data}
			h.dispatch(ev)
			h.dispatch(ev)
			want := "3b"
			if r.Revision == fixture.FinalRevision {
				want = "3c"
			}
			h.stage(want)
			if r.Revision == 1501 || r.Revision == 1503 {
				var err error
				h.i, err = game.OpenDefinition(t.Context(), "strike-test", "owner", game.DevilsLairDefinition(), store)
				if err != nil {
					t.Fatal(err)
				}
				h.dispatch(ev)
			}
		}
		if countStrike(h.i, "encounter.activate", "devils_lair_refinery_3c") != 1 {
			t.Fatal("J advancement not once")
		}
	})

	t.Run("W-walker-presence", func(t *testing.T) {
		var fixture struct {
			Records []struct {
				Frame int            `json:"frame_order"`
				Data  map[string]any `json:"data"`
			}
		}
		if err := json.Unmarshal(devilsWWalkerPresence, &fixture); err != nil {
			t.Fatal(err)
		}
		store := newMissionMemStore()
		h := newStrike(t, store)
		h.startRefinery()
		h.refinery()
		h.arrival("blast", 2)
		h.send("combat.report", map[string]any{"kind": "death", "solo": true})
		h.send("strike.checkpoint.retry", map[string]any{"scene": "blast", "epoch": 3})
		h.scene, h.epoch = "blast", 3
		for _, r := range fixture.Records {
			ev := game.Event{ID: fmt.Sprintf("W/frame/%d", r.Frame), Type: "strike.squad.state", Data: r.Data}
			h.dispatch(ev)
			h.dispatch(ev)
			h.phase("walker")
			if r.Data["sequence"] == float64(22) {
				var err error
				h.i, err = game.OpenDefinition(t.Context(), "strike-test", "owner", game.DevilsLairDefinition(), store)
				if err != nil {
					t.Fatal(err)
				}
				h.dispatch(ev)
			}
		}
		h.send("strike.squad.state", map[string]any{"scene": "blast", "epoch": 3, "name": "sq_tank", "sequence": 28, "state": 2})
		h.phase("walker")
		h.send("strike.squad.state", map[string]any{"scene": "blast", "epoch": 3, "name": "sq_tank", "sequence": 30, "state": 2, "memberCount": 0})
		h.phase("reach_lair")
		if countStrike(h.i, "objective.complete", "devils_lair_walker") != 1 {
			t.Fatal("walker completion not once")
		}
	})

	t.Run("Z-lair-guard-presence", func(t *testing.T) {
		var fixture struct {
			Name    string
			Records []struct {
				Frame, Sequence int
				Fields          map[string]int
			}
		}
		if err := json.Unmarshal(devilsZLairPresence, &fixture); err != nil {
			t.Fatal(err)
		}
		store := newMissionMemStore()
		h := lairGuardCheckpoint(t, store)
		h.clear(lairGuardNames[0], lairGuardNames[2], lairGuardNames[3])
		for _, r := range fixture.Records {
			data := map[string]any{"scene": "lair", "epoch": 4, "name": fixture.Name, "sequence": r.Sequence, "state": r.Fields["7"]}
			if count, ok := r.Fields["3"]; ok {
				data["memberCount"] = count
			}
			e := game.Event{ID: fmt.Sprintf("Z/%d/%d", r.Frame, r.Sequence), Type: "strike.squad.state", Data: data}
			h.dispatch(e)
			h.dispatch(e)
			if r.Sequence == 64 {
				var err error
				h.i, err = game.OpenDefinition(t.Context(), "strike-test", "owner", game.DevilsLairDefinition(), store)
				if err != nil {
					t.Fatal(err)
				}
				h.dispatch(e)
			}
			want := "sepiks_guards"
			if r.Sequence == 68 {
				want = "sepiks"
			}
			h.phase(want)
		}
		if countStrike(h.i, "encounter.activate", "devils_lair_sepiks") != 1 {
			t.Fatal("boss not activated once")
		}
		lairGuardReport(h, "sq_bossbattle_boss01", 100, 2, 0)
		h.phase("sepiks")
	})
}

func TestDevilsLairPopulationScopeAndNegativeGuards(t *testing.T) {
	t.Run("refinery-sparse-and-scope-guards", func(t *testing.T) {
		for _, mode := range []string{"before-stage", "wrong-epoch", "wrong-scene", "stale", "during-death", "missing-zero", "invalid-count"} {
			t.Run(mode, func(t *testing.T) {
				h := newStrike(t, nil)
				h.send("activity.ready", nil)
				h.arrival("refinery", 1)
				a, b := strikeStages[0][0], strikeStages[0][1]
				report := func(seq, state int, count any, epoch int, scene string) {
					data := map[string]any{"scene": scene, "epoch": epoch, "name": a, "sequence": seq, "state": state}
					if count != nil {
						data["memberCount"] = count
					}
					h.send("strike.squad.state", data)
				}
				if mode == "before-stage" {
					report(10, 3, 1, 1, "refinery")
				}
				h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
				switch mode {
				case "wrong-epoch":
					report(10, 3, 1, 2, "refinery")
				case "wrong-scene":
					report(10, 3, 1, 1, "blast")
				case "stale":
					report(11, 1, nil, 1, "refinery")
					report(10, 3, 1, 1, "refinery")
				case "during-death":
					h.send("combat.report", map[string]any{"kind": "death", "solo": true})
					report(10, 3, 1, 1, "refinery")
					h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
				case "missing-zero":
					report(10, 3, 1, 1, "refinery")
					report(12, 2, nil, 1, "refinery")
				case "invalid-count":
					for _, bad := range []any{-1, 64, 1.5, "1"} {
						report(99, 3, bad, 1, "refinery")
					}
				}
				if mode != "missing-zero" {
					report(12, 2, 0, 1, "refinery")
				}
				h.clear(b)
				h.stage("1a")
				report(13, 3, 1, 1, "refinery")
				report(14, 2, 0, 1, "refinery")
				h.stage("1b")
			})
		}
	})

	t.Run("state-three-does-not-complete-walker-or-boss-without-population", func(t *testing.T) {
		h := newStrike(t, nil)
		h.startRefinery()
		h.refinery()
		h.arrival("blast", 2)
		h.state("sq_tank", 3)
		h.state("sq_tank", 2)
		h.phase("walker")
		h.clear("sq_tank")
		h.phase("reach_lair")
		h.arrival("lair", 3)
		h.clear(lairGuardNames...)
		h.phase("sepiks")
		lairGuardReport(h, "sq_bossbattle_boss01", 3, 3, 1)
		lairGuardReport(h, "sq_bossbattle_boss01", 4, 2, 0)
		h.phase("sepiks")
		lairGuardReport(h, "sq_bossbattle_boss01", 5, 4, nil)
		lairGuardReport(h, "sq_bossbattle_boss01", 6, 2, nil)
		h.phase("mission_complete")
	})
}
