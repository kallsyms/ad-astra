package game_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestGuardianRequiresAllShipRoomGroupsAndMovieRetirement(t *testing.T) {
	ctx := context.Background()
	g, err := game.Open(ctx, "intro", "owner", "guardian-intro", game.GuardianScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	event := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	state := func(id string, index, value int) {
		event(id, "guardian.encounter.state", map[string]any{"index": index, "state": value})
	}
	event("early-movie", "guardian.cinematic.retired", nil)
	state("early-clear", 11, 2)
	if g.Snapshot().State["phase"] != "loading" {
		t.Fatal("advanced without encounter")
	}
	// The first ship-room groups spawn at the entrance, before the boss cue.
	for _, index := range []int{8, 9, 10} {
		state(fmt.Sprint("active", index), index, 4)
	}
	event("boss", "guardian.boss.started", nil)
	state("not-spawned", 11, 2)
	for _, index := range []int{11, 12} {
		state(fmt.Sprint("active", index), index, 4)
	}
	state("cleared11", 11, 2)
	if g.Snapshot().State["phase"] != "dock_combat" {
		t.Fatal("advanced with survivors")
	}
	state("cleared12", 12, 2)
	state("cleared12", 12, 2)
	if g.Snapshot().State["phase"] != "dock_combat" {
		t.Fatal("advanced while ship-room guards survived")
	}
	for _, index := range []int{8, 9, 10} {
		state(fmt.Sprint("cleared", index), index, 2)
	}
	s := g.Snapshot()
	if s.State["phase"] != "ship" || len(s.Pending) != 1 || s.Pending[0].Objective != "ship-ready" {
		t.Fatalf("ship transition %+v", s)
	}
	event("movie", "guardian.cinematic.retired", nil)
	event("movie-again", "guardian.cinematic.retired", nil)
	s = g.Snapshot()
	if s.State["phase"] != "postgame" || len(s.Pending) != 2 || s.Pending[1].Objective != "ship-results" {
		t.Fatalf("results transition %+v", s)
	}
}
