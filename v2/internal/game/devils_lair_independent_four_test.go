package game_test

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

//go:embed testdata/devils_lair_x_hive02.json
var devilsXHive02 []byte

func TestDevilsLairXHive02IndependentFour(t *testing.T) {
	var fixture struct {
		Activation struct{ Frame int }
		Records    []struct {
			Frame    int
			Sequence int
			Fields   map[string]int
		}
	}
	if err := json.Unmarshal(devilsXHive02, &fixture); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "x.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := newStrike(t, store)
	h.startRefinery()
	for _, groups := range strikeStages[:5] {
		h.clear(groups...)
	}
	h.stage("3a")
	// Other group's clears are test setup, not claims about their X ordering.
	h.clear("sq_objective_hive01", "sq_objective_fallen03a", "sq_objective_fallen03b")
	for _, r := range fixture.Records {
		if r.Frame < fixture.Activation.Frame {
			continue
		}
		if _, present := r.Fields["3"]; present {
			t.Fatal("X fixture unexpectedly contains population count")
		}
		e := game.Event{ID: fmt.Sprintf("X/%d/%d", r.Frame, r.Sequence), Type: "strike.squad.state", Data: map[string]any{"scene": "refinery", "epoch": 1, "name": "sq_objective_hive02", "sequence": r.Sequence, "state": r.Fields["7"]}}
		h.dispatch(e)
		h.dispatch(e)
		if r.Sequence == 15 {
			squad := h.i.Snapshot().State["squads"].(map[string]any)["sq_objective_hive02"].(map[string]any)
			if squad["active"] != true {
				t.Fatal("X native state4 without field3 failed to witness activity")
			}
			h.i, err = game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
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
		t.Fatal("X clear did not advance exactly once")
	}
}

func TestDevilsLairRefineryIndependentFourScope(t *testing.T) {
	for _, mode := range []string{"default-clear", "before-stage", "wrong-epoch", "wrong-scene", "stale", "death", "late-dead", "checkpoint"} {
		t.Run(mode, func(t *testing.T) {
			h := newStrike(t, nil)
			h.send("activity.ready", nil)
			h.arrival("refinery", 1)
			a, b := strikeStages[0][0], strikeStages[0][1]
			report := func(seq, state, epoch int, scene string) {
				h.send("strike.squad.state", map[string]any{"scene": scene, "epoch": epoch, "name": a, "sequence": seq, "state": state})
			}
			if mode == "before-stage" {
				report(1, 4, 1, "refinery")
			}
			h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
			switch mode {
			case "wrong-epoch":
				report(1, 4, 2, "refinery")
			case "wrong-scene":
				report(1, 4, 1, "blast")
			case "stale":
				report(2, 1, 1, "refinery")
				report(1, 4, 1, "refinery")
			case "death", "late-dead":
				if mode == "death" {
					report(1, 4, 1, "refinery")
				}
				h.send("combat.report", map[string]any{"kind": "death", "solo": true})
				report(2, 4, 1, "refinery")
				h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
			case "checkpoint":
				report(1, 4, 1, "refinery")
				h.send("strike.checkpoint.retry", map[string]any{"scene": "refinery", "epoch": 2})
				h.epoch = 2
				h.seq = map[string]int{}
				h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 2})
				report(99, 4, 1, "refinery")
			}
			report(10, 2, h.epoch, "refinery")
			h.clear(b)
			h.stage("1a")
			report(11, 4, h.epoch, "refinery")
			report(12, 3, h.epoch, "refinery")
			report(13, 2, h.epoch, "refinery")
			h.stage("1b")
		})
	}
}
