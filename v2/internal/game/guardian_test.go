package game_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestGuardianDeathCleanupAndResumedEncounter(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, reopen := range []bool{false, true} {
			t.Run(fmt.Sprintf("legacy=%v/reopen=%v", legacy, reopen), func(t *testing.T) {
				ctx := t.Context()
				store := &definitionStore{}
				open := func() *game.Instance {
					t.Helper()
					g, err := game.Open(ctx, "guardian-respawn", "owner", "guardian-intro", game.GuardianScript, store)
					if err != nil {
						t.Fatal(err)
					}
					return g
				}
				g := open()
				serial := 0
				send := func(kind string, data map[string]any) {
					t.Helper()
					serial++
					if err := g.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
						t.Fatal(err)
					}
				}
				state := func(index, value int) {
					t.Helper()
					send("guardian.encounter.state", map[string]any{"index": index, "state": value})
				}
				assertCombat := func() {
					t.Helper()
					snapshot := g.Snapshot()
					if snapshot.State["phase"] != "dock_combat" {
						t.Fatal("cleanup or respawn completed the encounter")
					}
					for _, command := range snapshot.Pending {
						if command.Objective == "ship-ready" {
							t.Fatal("cleanup published departure")
						}
					}
				}
				send("guardian.boss.started", nil)
				for index := 8; index <= 12; index++ {
					state(index, 4)
				}
				state(9, 2) // Earned before death; do not require killing it twice.
				if legacy {
					snapshot := g.Snapshot()
					snapshot.State["groups"] = map[string]any{"8": "active", "9": "cleared", "10": "active", "11": "active", "12": "active"}
					var err error
					store.state, err = json.Marshal(snapshot)
					if err != nil {
						t.Fatal(err)
					}
					g = open()
				}
				send("combat.report", map[string]any{"kind": "death"})
				for _, index := range []int{8, 10, 11, 12} {
					state(index, 4) // Teardown may also report activity.
					state(index, 2)
				}
				assertCombat()
				g = open() // Interruption survives reopening the mission runtime.
				send("player.respawned", nil)
				for _, index := range []int{8, 10, 11, 12} {
					state(index, 2)
				}
				assertCombat()
				if reopen {
					state(9, 4) // A reborn enemy invalidates the earned clear.
					state(9, 3)
				}
				for _, index := range []int{8, 10, 11, 12} {
					state(index, 4)
					state(index, 2)
				}
				if reopen {
					assertCombat()
					state(9, 2)
				}
				if g.Snapshot().State["phase"] != "ship" {
					t.Fatal("valid resumed activity could not complete")
				}
			})
		}
	}
}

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
