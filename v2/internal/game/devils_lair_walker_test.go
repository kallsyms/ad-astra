package game_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var walkerNativeReports = []struct {
	name            string
	value, sequence int
	command         string
}{
	{"skiff_passenger", 1, 1, "route_0"},
	{"walker_dropship", 2, 41, "route_1"},
	{"walker_dropship", 3, 57, "release"},
	{"skiff_passenger", 2, 2, "depart"},
	{"walker_dropship", 5, 65, "depart_0"},
	{"walker_dropship", 6, 69, "depart_1"},
	{"walker_tank", 9, 71, "support"},
}

func (h *strikeHarness) startWalker() {
	h.startRefinery()
	h.refinery()
	h.arrival("blast", 2)
	h.phase("walker")
}
func (h *strikeHarness) walkerReport(name string, value, sequence int) game.Event {
	return h.send("strike.walker.report", map[string]any{"scene": "blast", "epoch": h.epoch, "name": name, "value": value, "sequence": sequence})
}
func TestDevilsLairWalkerNativeOrderedReports(t *testing.T) {
	h := newStrike(t, nil)
	h.startWalker()
	for _, r := range walkerNativeReports {
		ev := h.walkerReport(r.name, r.value, r.sequence)
		h.dispatch(ev)                              //outbox/input idempotence
		h.walkerReport(r.name, r.value, r.sequence) //same report, different eventID
		if got := countStrike(h.i, "encounter.activate", "devils_lair_walker_"+r.command); got != 1 {
			t.Fatalf("%s emitted%d", r.command, got)
		}
	}
	h.phase("walker") //arrival itself never completes the boss
	if countStrike(h.i, "objective.complete", "devils_lair_walker") != 0 {
		t.Fatal("arrival completed Walker")
	}
}
func TestDevilsLairWalkerAdmissionOrderingAndDeath(t *testing.T) {
	h := newStrike(t, nil)
	h.walkerReport("skiff_passenger", 1, 1)
	h.startWalker()
	for _, bad := range []map[string]any{
		{"scene": "refinery", "epoch": 2, "name": "skiff_passenger", "value": 1, "sequence": 100},
		{"scene": "blast", "epoch": 1, "name": "skiff_passenger", "value": 1, "sequence": 100},
		{"scene": "blast", "epoch": 2, "name": "foreign", "value": 1, "sequence": 100},
	} {
		h.send("strike.walker.report", bad)
	}
	h.walkerReport("walker_dropship", 2, 41) //future report cannot advance/buffer
	h.walkerReport("skiff_passenger", 1, 1)
	h.walkerReport("walker_dropship", 2, 40) //stale even after stage changes
	if countStrike(h.i, "encounter.activate", "devils_lair_walker_route_1") != 0 {
		t.Fatal("stale/future report advanced")
	}
	h.walkerReport("walker_dropship", 2, 42)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.walkerReport("walker_dropship", 3, 57)
	h.send("player.respawned", map[string]any{"scene": "blast", "epoch": 2})
	h.walkerReport("walker_dropship", 3, 57)
	if countStrike(h.i, "encounter.activate", "devils_lair_walker_release") != 0 {
		t.Fatal("dead report replay advanced")
	}
	h.walkerReport("walker_dropship", 3, 58)
	if countStrike(h.i, "encounter.activate", "devils_lair_walker_release") != 1 {
		t.Fatal("fresh resumed report missing")
	}
	h.send("strike.checkpoint.retry", map[string]any{"scene": "blast", "epoch": 3})
	h.epoch = 3
	h.send("strike.walker.report", map[string]any{"scene": "blast", "epoch": 2, "name": "skiff_passenger", "value": 1, "sequence": 101})
	h.walkerReport("skiff_passenger", 1, 1)
	if countStrike(h.i, "encounter.activate", "devils_lair_walker_route_0") != 2 {
		t.Fatal("new lifetime did not reset arrival")
	}
}
func TestDevilsLairWalkerArrivalSQLiteReplay(t *testing.T) {
	store, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "strike.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := newStrike(t, store)
	h.startWalker()
	if err := h.i.Drain(context.Background(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	h.walkerReport("skiff_passenger", 1, 1)
	commandID := h.i.Snapshot().Pending[0].ID
	failure := errors.New("delivery unavailable")
	if err := h.i.Drain(context.Background(), func(game.Command) error { return failure }); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	i, err := game.OpenDefinition(context.Background(), "strike-test", "owner", game.DevilsLairDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	h.i = i
	if pending := h.i.Snapshot().Pending; len(pending) != 1 || pending[0].ID != commandID {
		t.Fatal("failed delivery lost stable pending command")
	}
	h.walkerReport("skiff_passenger", 1, 1)
	h.walkerReport("walker_dropship", 2, 41)
	if countStrike(h.i, "encounter.activate", "devils_lair_walker_route_0") != 1 || countStrike(h.i, "encounter.activate", "devils_lair_walker_route_1") != 1 {
		t.Fatal("persisted arrival state or outbox duplicated/lost")
	}
}
