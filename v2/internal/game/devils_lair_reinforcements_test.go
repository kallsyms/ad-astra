package game_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var sepiksAddNames = []string{"sq_bossbattle_reinf01", "sq_bossbattle_reinf02"}

func reinforcementBoss(t *testing.T, store game.Store) *strikeHarness {
	h := lairGuardCheckpoint(t, store)
	h.clear(lairGuardNames...)
	h.phase("sepiks")
	return h
}
func vitality(h *strikeHarness, seq, raw int) game.Event {
	return h.send("strike.sepiks.vitality", map[string]any{"scene": "lair", "epoch": h.epoch, "sequence": seq, "raw": raw})
}
func reinforcementCount(h *strikeHarness, round int) int {
	name := "devils_lair_sepiks_reinforcements_1"
	if round == 2 {
		name = "devils_lair_sepiks_reinforcements_2"
	}
	return countStrike(h.i, "encounter.activate", name)
}
func TestDevilsLairReinforcementHealthAndReuse(t *testing.T) {
	h := reinforcementBoss(t, nil)
	for _, n := range sepiksAddNames {
		lairGuardReport(h, n, 10, 2, 0)
	} // constructor clears before demand
	vitality(h, 1, 11)
	if reinforcementCount(h, 1) != 0 {
		t.Fatal("early reinforcement")
	}
	e := vitality(h, 2, 10)
	h.dispatch(e)
	vitality(h, 3, 6)
	if reinforcementCount(h, 1) != 1 || reinforcementCount(h, 2) != 0 {
		t.Fatal("duplicate or overlapping rounds")
	}
	for _, n := range sepiksAddNames {
		lairGuardReport(h, n, 11, 2, 0)
		lairGuardReport(h, n, 12, 3, nil)
		lairGuardReport(h, n, 13, 2, 0)
	}
	if reinforcementCount(h, 2) != 0 {
		t.Fatal("startup3 or clear without population accepted")
	}
	for _, n := range sepiksAddNames {
		lairGuardReport(h, n, 14, 3, 1)
		lairGuardReport(h, n, 15, 2, nil) // cached positive cannot clear
	}
	if reinforcementCount(h, 2) != 0 {
		t.Fatal("weak witness lacks zero")
	}
	for _, n := range sepiksAddNames {
		lairGuardReport(h, n, 16, 2, 0)
	}
	if reinforcementCount(h, 2) != 1 {
		t.Fatal("second threshold not released by actual clears")
	}
	for _, n := range sepiksAddNames {
		s := h.i.Snapshot().State["squads"].(map[string]any)[n].(map[string]any)
		if s["active"] != false || s["cleared"] != false || s["sequence"] != float64(16) {
			t.Fatal("reuse did not reset witnesses preserving watermark", s)
		}
		lairGuardReport(h, n, 16, 4, 1)
		lairGuardReport(h, n, 17, 2, 0)
		s = h.i.Snapshot().State["squads"].(map[string]any)[n].(map[string]any)
		if s["cleared"] != false {
			t.Fatal("old presence certified reused squad")
		}
		lairGuardReport(h, n, 18, 4, nil)
		lairGuardReport(h, n, 19, 2, nil)
	}
	vitality(h, 4, 1)
	if reinforcementCount(h, 1) != 1 || reinforcementCount(h, 2) != 1 {
		t.Fatal("unbounded rounds")
	}
	h.clear("sq_bossbattle_boss01")
	h.phase("mission_complete")
	vitality(h, 5, 6)
	if reinforcementCount(h, 2) != 1 {
		t.Fatal("post-victory spawn")
	}
}
func TestDevilsLairReinforcementDeathEpochAndVictory(t *testing.T) {
	h := lairGuardCheckpoint(t, nil)
	vitality(h, 50, 6) // guards: watermark only
	h.clear(lairGuardNames...)
	vitality(h, 49, 6)
	if reinforcementCount(h, 1) != 0 {
		t.Fatal("old guard health accepted")
	}
	for _, data := range []map[string]any{
		{"scene": "blast", "epoch": h.epoch, "sequence": 51, "raw": 6},
		{"scene": "lair", "epoch": h.epoch - 1, "sequence": 51, "raw": 6},
		{"scene": "lair", "epoch": h.epoch, "sequence": 51, "raw": 16},
		{"scene": "lair", "epoch": h.epoch, "sequence": 51, "raw": -1},
	} {
		h.send("strike.sepiks.vitality", data)
	}
	vitality(h, 51, 0)
	if reinforcementCount(h, 1) != 0 {
		t.Fatal("invalid/dead health spawns")
	}
	vitality(h, 52, 10)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	vitality(h, 53, 6)
	for _, n := range sepiksAddNames {
		lairGuardReport(h, n, 1, 4, 1)
		lairGuardReport(h, n, 2, 2, 0)
	}
	h.send("player.respawned", map[string]any{"scene": "lair", "epoch": h.epoch})
	for _, n := range sepiksAddNames {
		lairGuardReport(h, n, 3, 4, 1)
		lairGuardReport(h, n, 4, 2, 0)
	}
	if reinforcementCount(h, 2) != 0 {
		t.Fatal("dead cached health reused after respawn")
	}
	vitality(h, 54, 6)
	if reinforcementCount(h, 2) != 1 {
		t.Fatal("fresh health/clears failed")
	}
	// Boss completion never requires the adds to die.
	h.clear("sq_bossbattle_boss01")
	h.phase("mission_complete")
}
func TestDevilsLairReinforcementCheckpointAndOutbox(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "strike.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := reinforcementBoss(t, store)
	if err = h.i.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	e := vitality(h, 1, 10)
	want := h.i.Snapshot().Pending[0]
	if err = h.i.Drain(ctx, func(game.Command) error { return errors.New("delivery failed") }); err == nil {
		t.Fatal("failed delivery lost")
	}
	h.i, err = game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	h.dispatch(e)
	if got := h.i.Snapshot().Pending; len(got) != 1 || got[0] != want {
		t.Fatal("outbox retry or event dedup changed", got)
	}
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.send("strike.checkpoint.retry", map[string]any{"scene": "lair", "epoch": h.epoch + 1})
	h.epoch++
	h.seq = map[string]int{}
	h.phase("sepiks_guards")
	if h.i.Snapshot().State["sepiksReinforcements"] != nil {
		t.Fatal("checkpoint retained old rounds")
	}
	h.clear(lairGuardNames...)
	vitality(h, 1, 10)
	if reinforcementCount(h, 1) != 2 {
		t.Fatal("new lifetime cannot start its own first round")
	}
}
