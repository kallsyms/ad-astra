package game_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindInfiltrationRejectsDeathCleanup(t *testing.T) {
	for _, earned := range []bool{false, true} {
		t.Run(fmt.Sprint("earned-clear-", earned), func(t *testing.T) {
			ctx := context.Background()
			store, err := db.Open(ctx, filepath.Join(t.TempDir(), "warmind.sqlite"), "none")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			open := func() *game.Instance {
				g, err := game.OpenDefinition(ctx, "infiltration", "owner", game.WarmindDefinition(), store)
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
			interact := func(name string) {
				for _, data := range []map[string]any{{"sensor": name}, {"incident": 2934}, {"incident": 2805}} {
					send("interaction.evidence", data)
				}
			}
			count := func(name string) int {
				n := 0
				for _, c := range g.Snapshot().Pending {
					if c.Objective == name {
						n++
					}
				}
				return n
			}
			pipe := func(seq, state int) {
				send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "sequence": seq, "state": state})
			}
			squad := func(name string, seq, state int) {
				send("warmind.pipe.squad", map[string]any{"sensor": name, "sequence": seq, "state": state})
			}
			monitor := func(seq int) {
				send("warmind.pipe.monitor", map[string]any{"sensor": "pipe_spawn02", "sequence": seq, "present": true})
			}
			send("activity.ready", nil)
			interact("sparrow_link")
			send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
			interact("amplifier_ship")
			interact("amplifier_coast")
			// A dead monitor report advances its watermark without activating an encounter.
			send("combat.report", map[string]any{"kind": "death"})
			monitor(1)
			if count("warmind_pipe_room02") != 0 {
				t.Fatal("dead monitor activated encounter")
			}
			send("player.respawned", nil)
			monitor(1)
			if count("warmind_pipe_room02") != 0 {
				t.Fatal("replayed dead monitor activated encounter")
			}
			monitor(2)
			pipe(1, 4)
			squad("pipe_room02a", 1, 4)
			squad("pipe_room02b", 1, 3)
			if earned {
				squad("pipe_room02a", 2, 2)
			}
			send("combat.report", map[string]any{"kind": "death"})
			g = open() // Interruption and sequence watermarks must survive persistence.
			pipe(2, 4)
			pipe(3, 2)
			squad("pipe_room02a", 3, 4)
			squad("pipe_room02a", 4, 2)
			squad("pipe_room02b", 3, 3)
			squad("pipe_room02b", 4, 2)
			if count("warmind_pipe_room_door") != 0 || count("warmind_pipe_reinforcement") != 0 {
				t.Fatal("teardown awarded encounter progress")
			}
			send("player.respawned", nil)
			pipe(4, 2)
			squad("pipe_room02b", 5, 2)
			if count("warmind_pipe_room_door") != 0 || count("warmind_pipe_reinforcement") != 0 {
				t.Fatal("unfinished witness survived death")
			}
			pipe(5, 4)
			pipe(6, 2)
			squad("pipe_room02b", 6, 3)
			squad("pipe_room02b", 7, 2)
			if !earned {
				if count("warmind_pipe_reinforcement") != 0 {
					t.Fatal("unearned first squad clear survived death")
				}
				squad("pipe_room02a", 5, 4)
				squad("pipe_room02a", 6, 2)
			}
			if count("warmind_pipe_room_door") != 1 || count("warmind_pipe_reinforcement") != 1 {
				t.Fatal("live post-respawn progress failed or earned clear was lost")
			}
		})
	}
}
