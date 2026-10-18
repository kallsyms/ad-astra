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

//go:embed testdata/devils_lair_w_walker_presence.json
var devilsWWalkerPresence []byte

func walkerCheckpoint(t *testing.T, store game.Store) *strikeHarness {
	t.Helper()
	h := newStrike(t, store)
	h.startRefinery()
	h.refinery()
	h.arrival("blast", 2)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.send("strike.checkpoint.retry", map[string]any{"scene": "blast", "epoch": 3})
	h.scene, h.epoch = "blast", 3
	h.phase("walker")
	return h
}

func walkerReport(h *strikeHarness, seq, state int, count any) {
	h.t.Helper()
	data := map[string]any{"scene": "blast", "epoch": 3, "name": "sq_tank", "sequence": seq, "state": state}
	if count != nil {
		data["memberCount"] = count
	}
	h.send("strike.squad.state", data)
}

func TestDevilsLairWWalkerPopulationFixture(t *testing.T) {
	var fixture struct {
		Records []struct {
			Frame int            `json:"frame_order"`
			Data  map[string]any `json:"data"`
		}
	}
	if err := json.Unmarshal(devilsWWalkerPresence, &fixture); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "w.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := walkerCheckpoint(t, store)
	for _, r := range fixture.Records {
		event := game.Event{ID: fmt.Sprintf("W/frame/%d", r.Frame), Type: "strike.squad.state", Data: r.Data}
		h.dispatch(event)
		h.dispatch(event)
		h.phase("walker")
		squad := h.i.Snapshot().State["squads"].(map[string]any)["sq_tank"].(map[string]any)
		want := r.Data["sequence"].(float64) >= 22
		if squad["active"] != want || squad["cleared"] != false {
			t.Fatalf("frame%d seq%v: squad=%v want active=%v", r.Frame, r.Data["sequence"], squad, want)
		}
		if r.Data["sequence"] == float64(22) {
			h.i, err = game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
			if err != nil {
				t.Fatal(err)
			}
			h.dispatch(event) // Durable population witness and event dedup.
		}
	}
	// Synthetic suffix: W later reached4 naturally, so this fixture does not
	// claim a captured3->clear2 victory or a permanent state4-only stall.
	walkerReport(h, 28, 2, nil)
	h.phase("walker") // Positive population cannot silently become zero.
	walkerReport(h, 29, 2, 1)
	h.phase("walker")
	walkerReport(h, 30, 2, 0)
	h.phase("reach_lair")
	walkerReport(h, 31, 2, 0)
	if n := countStrike(h.i, "objective.complete", "devils_lair_walker"); n != 1 {
		t.Fatal("completion count", n)
	}
}

func TestDevilsLairWalkerThreePopulationGuards(t *testing.T) {
	for _, mode := range []string{"default-clear", "cached-startup", "zero-three", "wrong-epoch", "wrong-scene", "wrong-name", "stale", "death", "late-dead", "checkpoint"} {
		t.Run(mode, func(t *testing.T) {
			h := walkerCheckpoint(t, nil)
			event := map[string]any{"scene": "blast", "epoch": 3, "name": "sq_tank", "sequence": 10, "state": 3, "memberCount": 1}
			switch mode {
			case "default-clear":
				event["state"] = 2
			case "cached-startup":
				walkerReport(h, 9, 1, 1)
				delete(event, "memberCount")
			case "zero-three":
				event["memberCount"] = 0
			case "wrong-epoch":
				event["epoch"] = 2
			case "wrong-scene":
				event["scene"] = "lair"
			case "wrong-name":
				event["name"] = "sq_objective_fallen01a"
			case "stale":
				walkerReport(h, 11, 1, nil)
			case "death":
				walkerReport(h, 9, 3, 1)
				h.send("combat.report", map[string]any{"kind": "death", "solo": true})
			case "late-dead":
				h.send("combat.report", map[string]any{"kind": "death", "solo": true})
			case "checkpoint":
				walkerReport(h, 9, 3, 1)
				h.send("strike.checkpoint.retry", map[string]any{"scene": "blast", "epoch": 4})
			}
			h.send("strike.squad.state", event)
			if mode == "death" || mode == "late-dead" {
				h.send("player.respawned", map[string]any{"scene": "blast", "epoch": 3})
			}
			if mode == "checkpoint" {
				h.send("strike.squad.state", map[string]any{"scene": "blast", "epoch": 4, "name": "sq_tank", "sequence": 1, "state": 2, "memberCount": 0})
			} else {
				walkerReport(h, 12, 2, 0)
			}
			h.phase("walker")
		})
	}
}

func TestDevilsLairWalkerFourRetainsExistingPath(t *testing.T) {
	h := walkerCheckpoint(t, nil)
	walkerReport(h, 1, 3, 1)
	walkerReport(h, 2, 4, nil)
	walkerReport(h, 3, 3, 1) // Do not downgrade an established4 witness.
	walkerReport(h, 4, 2, nil)
	h.phase("reach_lair")
}

func TestDevilsLairWalkerPopulationZeroMayArriveBeforeClear(t *testing.T) {
	h := walkerCheckpoint(t, nil)
	walkerReport(h, 1, 3, 1)
	walkerReport(h, 2, 3, 0)
	h.phase("walker")
	walkerReport(h, 3, 2, nil)
	h.phase("reach_lair")
}
