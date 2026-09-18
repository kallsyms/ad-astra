package game_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindDefenseDeathCleanupRecovery(t *testing.T) {
	waves := [][]int{{30, 31, 32}, {33, 35, 37, 38, 39}, {40, 42}}
	for wave, indices := range waves {
		for _, scenario := range []string{"unfinished", "retained", "reopened"} {
			t.Run(fmt.Sprintf("wave%d/%s", wave+1, scenario), func(t *testing.T) {
				ctx := context.Background()
				store, e := db.Open(ctx, filepath.Join(t.TempDir(), "warmind-respawn.sqlite"), "tower-solo-gold")
				if e != nil {
					t.Fatal(e)
				}
				defer store.Close()
				open := func() *game.Instance {
					i, e := game.OpenDefinition(ctx, "warmind-respawn", "owner", game.WarmindDefinition(), store)
					if e != nil {
						t.Fatal(e)
					}
					return i
				}
				i := open()
				serial := 0
				dispatch := func(ev game.Event) {
					t.Helper()
					if e := i.Dispatch(ctx, ev); e != nil {
						t.Fatal(e)
					}
				}
				send := func(kind string, data map[string]any) {
					t.Helper()
					serial++
					dispatch(game.Event{ID: fmt.Sprintf("event%d", serial), Type: kind, Data: data})
				}
				squad := func(index, state, sequence int) {
					t.Helper()
					send("warmind.squad.state", map[string]any{"index": index, "state": state, "sequence": sequence})
				}
				interact := func(sensor string) {
					send("interaction.evidence", map[string]any{"sensor": sensor})
					send("interaction.evidence", map[string]any{"incident": 2934})
					send("interaction.evidence", map[string]any{"incident": 2805})
				}
				phase := fmt.Sprintf("defend_wave_%d", wave+1)
				assertPhase := func(want string) {
					t.Helper()
					if i.Snapshot().State["phase"] != want {
						t.Fatalf("phase=%v want%s", i.Snapshot().State["phase"], want)
					}
				}
				send("activity.ready", nil)
				// Public-area deaths cannot poison subsequent private defense.
				send("combat.report", map[string]any{"kind": "death"})
				interact("sparrow_link")
				send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
				interact("amplifier_ship")
				interact("amplifier_coast")
				interact("skywatch_terminal")
				for _, prior := range waves[:wave] {
					for _, index := range prior {
						squad(index, 4, 1)
						squad(index, 2, 2)
					}
				}
				assertPhase(phase)
				if i.Snapshot().State["defenseInterrupted"] == true {
					t.Fatal("public death interrupted defense")
				}
				if e := i.Drain(ctx, func(game.Command) error { return nil }); e != nil {
					t.Fatal(e)
				}
				earned := 0
				if scenario != "unfinished" {
					earned = 1
				}
				for _, index := range indices {
					squad(index, 4, 10)
				}
				for _, index := range indices[:earned] {
					squad(index, 2, 11)
				}
				death := game.Event{ID: "owned-death-a", Type: "combat.report", Data: map[string]any{"kind": "death"}}
				dispatch(death)
				i = open()
				revision := i.Snapshot().Revision
				dispatch(death)
				if i.Snapshot().Revision != revision {
					t.Fatal("duplicate death committed twice")
				}
				pending := len(i.Snapshot().Pending)
				for _, index := range indices {
					squad(index, 4, 12) // Late active while dead must not become a witness.
					squad(index, 3, 14) // Even nonaction states retain their sequence watermark.
					squad(index, 2, 13)
					groups := i.Snapshot().State["squads"].(map[string]any)
					if groups[fmt.Sprint(index)].(map[string]any)["sequence"] != float64(14) {
						t.Fatal("stale clear replaced newer state")
					}
					squad(index, 2, 15)
				}
				assertPhase(phase)
				if len(i.Snapshot().Pending) != pending {
					t.Fatal("dead cleanup emitted a wave")
				}
				send("combat.report", map[string]any{"kind": "death"}) // A second report while interrupted.
				i = open()
				respawn := game.Event{ID: "owned-primary-respawn-a", Type: "player.respawned"}
				dispatch(respawn)
				revision = i.Snapshot().Revision
				dispatch(respawn)
				if i.Snapshot().Revision != revision {
					t.Fatal("duplicate respawn committed twice")
				}
				assertPhase(phase)
				groups := i.Snapshot().State["squads"].(map[string]any)
				for n, index := range indices {
					s := groups[fmt.Sprint(index)].(map[string]any)
					if s["active"] != (n < earned) || s["cleared"] != (n < earned) {
						t.Fatalf("wrong restored witness for%d: %+v", index, s)
					}
				}
				if scenario == "reopened" {
					squad(indices[0], 4, 16)
				}
				send("combat.report", map[string]any{"kind": "death"})
				for _, index := range indices {
					squad(index, 2, 17)
				}
				i = open()
				dispatch(respawn) // An old respawn must not release a later death.
				if i.Snapshot().State["defenseInterrupted"] != true {
					t.Fatal("old respawn released a new interruption")
				}
				send("player.respawned", nil)
				assertPhase(phase)
				// Old active evidence cannot turn cleanup into a post-respawn victory.
				for _, index := range indices {
					squad(index, 4, 16)
					squad(index, 2, 18)
				}
				assertPhase(phase)
				if e := i.Drain(ctx, func(game.Command) error { return nil }); e != nil {
					t.Fatal(e)
				}
				unfinished := append([]int(nil), indices[earned:]...)
				if scenario == "reopened" {
					unfinished = append(unfinished, indices[0])
				}
				var last game.Event
				for n, index := range unfinished {
					assertPhase(phase)
					squad(index, 4, 19)
					last = game.Event{ID: fmt.Sprintf("clear/%d", index), Type: "warmind.squad.state", Data: map[string]any{"index": index, "state": 2, "sequence": 20}}
					dispatch(last)
					if n < len(unfinished)-1 {
						assertPhase(phase)
					}
				}
				want := "destroy_array"
				command := "warmind_destroy_array"
				if wave < 2 {
					want = fmt.Sprintf("defend_wave_%d", wave+2)
					command = fmt.Sprintf("warmind_wave_%d", wave+2)
				}
				assertPhase(want)
				snapshot := i.Snapshot()
				if len(snapshot.Pending) != 1 || snapshot.Pending[0].Objective != command {
					t.Fatalf("wrong transition outbox %+v", snapshot.Pending)
				}
				stats := snapshot.State["stats"].(map[string]any)
				if stats["deaths"] != float64(4) {
					t.Fatalf("deaths double counted/lost: %+v", stats)
				}
				if e := i.Drain(ctx, func(game.Command) error { return errors.New("transport unavailable") }); e == nil {
					t.Fatal("transport failure lost")
				}
				i = open()
				dispatch(last)
				if got := i.Snapshot(); len(got.Pending) != 1 || got.Pending[0].ID != snapshot.Pending[0].ID {
					t.Fatal("reopen/repeated clear duplicated or lost wave")
				}
				applied := 0
				if e := i.Drain(ctx, func(c game.Command) error { applied++; return nil }); e != nil {
					t.Fatal(e)
				}
				i = open()
				dispatch(last)
				if applied != 1 || len(i.Snapshot().Pending) != 0 {
					t.Fatal("acknowledged wave redelivered")
				}
			})
		}
	}
}
