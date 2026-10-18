package game_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDevilsBlastApproachPublishesBeforeArrivalDurably(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "strike.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := newStrike(t, store)
	h.startRefinery()
	signal := func(epoch int) game.Event {
		return h.send("strike.sensor.signal", map[string]any{"name": "blast_approach", "epoch": epoch})
	}
	signal(1) // An early report must not poison the later valid report.
	if countStrike(h.i, "objective.activate", "devils_lair_walker") != 0 {
		t.Fatal("early objective")
	}
	h.refinery()
	h.phase("reach_blast")
	signal(0)
	signal(2)
	if countStrike(h.i, "objective.activate", "devils_lair_walker") != 0 {
		t.Fatal("stale/future epoch")
	}
	event := signal(1)
	h.phase("reach_blast")
	state := h.i.Snapshot().State
	if state["scene"] != "refinery" || state["sceneEpoch"] != float64(1) {
		t.Fatal("trigger admitted a scene", state)
	}
	if countStrike(h.i, "objective.activate", "devils_lair_walker") != 1 || countStrike(h.i, "encounter.activate", "devils_lair_walker") != 0 {
		t.Fatal("routing/encounter not separated")
	}
	pending := len(h.i.Snapshot().Pending)
	reopened, err := game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	h.i = reopened
	h.dispatch(event)
	signal(1)
	if len(h.i.Snapshot().Pending) != pending {
		t.Fatal("duplicate after reopen")
	}
	h.send("strike.walker.report", map[string]any{"scene": "blast", "epoch": 2, "name": "skiff_passenger", "sequence": 1, "value": 1})
	h.send("strike.route.arrived", map[string]any{"id": "blast", "epoch": 1})
	h.phase("reach_blast")
	h.arrival("blast", 2)
	h.phase("walker")
	if countStrike(h.i, "objective.activate", "devils_lair_walker") != 1 || countStrike(h.i, "encounter.activate", "devils_lair_walker") != 1 {
		t.Fatal("arrival duplicated routing or missed encounter")
	}
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.send("strike.checkpoint.retry", map[string]any{"scene": "blast", "epoch": 3})
	if countStrike(h.i, "objective.activate", "devils_lair_walker") != 2 || countStrike(h.i, "encounter.activate", "devils_lair_walker") != 2 {
		t.Fatal("checkpoint reused old approach latch")
	}
}
