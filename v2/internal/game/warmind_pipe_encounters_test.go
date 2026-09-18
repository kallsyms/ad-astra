package game_test

import (
	"context"
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"path/filepath"
	"testing"
)

func TestWarmindPipeEncountersPersistGuardedProgress(t *testing.T) {
	for _, state := range []int{0, 1, 3, 4, 5, 6, 7} {
		t.Run(fmt.Sprintf("newer-state-%d", state), func(t *testing.T) { testWarmindPipeEncountersPersistGuardedProgress(t, state) })
	}
}

func testWarmindPipeEncountersPersistGuardedProgress(t *testing.T, nonclear int) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "pipe-encounters.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	open := func() *game.Instance {
		i, err := game.OpenDefinition(ctx, "pipe-encounters", "owner", game.WarmindDefinition(), store)
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	i := open()
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	monitor := func(seq int, present bool) {
		send("warmind.pipe.monitor", map[string]any{"sensor": "pipe_spawn02", "sequence": seq, "present": present})
	}
	squad := func(name string, seq, state int) {
		send("warmind.pipe.squad", map[string]any{"sensor": name, "sequence": seq, "state": state})
	}
	count := func(name string) int {
		n := 0
		for _, c := range i.Snapshot().Pending {
			if c.Objective == name {
				n++
			}
		}
		return n
	}
	interact := func(name string) {
		for _, d := range []map[string]any{{"sensor": name}, {"incident": 2934}, {"incident": 2805}} {
			send("interaction.evidence", d)
		}
	}
	send("activity.ready", nil)
	monitor(999, true)
	squad("pipe_room02a", 999, 4)
	interact("sparrow_link")
	send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
	interact("amplifier_ship")
	interact("amplifier_coast")
	squad("pipe_room02a", 1, 4)
	squad("pipe_room02a", 2, 2)
	squad("pipe_room02b", 1, 3)
	squad("pipe_room02b", 2, 2)
	if count("warmind_pipe_reinforcement") != 0 {
		t.Fatal("squad reports before owned activation spawned reinforcement")
	}
	monitor(2, false)
	i = open()
	monitor(1, true)
	if count("warmind_pipe_room02") != 0 {
		t.Fatal("older entry bypassed monitor exit watermark")
	}
	send("warmind.pipe.monitor", map[string]any{"sensor": "pipe_spawn02", "sequence": 3}) // Missing presence never means entry.
	monitor(3, true)
	if count("warmind_pipe_room02") != 0 {
		t.Fatal("equal sequence was accepted")
	}
	monitor(4, true)
	i = open()
	monitor(4, true)
	monitor(5, false)
	monitor(6, true)
	if count("warmind_pipe_room02") != 1 {
		t.Fatal("owned room activation not exactly once")
	}
	squad("pipe_room02a", 3, 2)
	squad("pipe_room02b", 3, 2)
	if count("warmind_pipe_reinforcement") != 0 {
		t.Fatal("clear without observed presence spawned reinforcement")
	}
	squad("other", 100, 4)
	squad("pipe_room02a", 4, 4)
	squad("pipe_room02b", 4, 3)
	i = open()
	squad("pipe_room02a", 7, 1)
	squad("pipe_room02a", 6, 2)
	squad("pipe_room02b", 5, 2)
	if count("warmind_pipe_reinforcement") != 0 {
		t.Fatal("stale clear passed newer nonaction report")
	}
	squad("pipe_room02b", 6, nonclear)
	squad("pipe_room02a", 8, 2)
	if count("warmind_pipe_reinforcement") != 0 {
		t.Fatal("newer nonclear report left squad cleared")
	}
	i = open()
	squad("pipe_room02b", 7, 2)
	if count("warmind_pipe_reinforcement") != 1 {
		t.Fatal("both observed groups did not spawn reinforcement")
	}
	i = open()
	squad("pipe_room02b", 7, 2)
	squad("pipe_room02a", 9, 4)
	squad("pipe_room02a", 10, 2)
	monitor(7, true)
	if count("warmind_pipe_reinforcement") != 1 || count("warmind_pipe_room02") != 1 {
		t.Fatal("repeated owned commands")
	}
	interact("skywatch_terminal")
	monitor(1000, true)
	squad("pipe_room02b", 1000, 2)
	if i.Snapshot().State["phase"] != "defend_wave_1" || count("warmind_pipe_reinforcement") != 1 {
		t.Fatal("route policy changed later phase")
	}
}
