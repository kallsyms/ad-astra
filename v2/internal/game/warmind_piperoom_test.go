package game_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindPipeRoomGatePersistsAndEmitsOnce(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "pipe.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	open := func() *game.Instance {
		i, err := game.OpenDefinition(ctx, "pipe", "titan", game.WarmindDefinition(), store)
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
	report := func(squad string, sequence, state int) {
		send("warmind.piperoom.state", map[string]any{"squad": squad, "sequence": sequence, "state": state})
	}
	count := func() int {
		n := 0
		for _, c := range i.Snapshot().Pending {
			if c.Objective == "warmind_pipe_room_door" {
				n++
			}
		}
		return n
	}
	interact := func(sensor string) {
		for _, d := range []map[string]any{{"sensor": sensor}, {"incident": 2934}, {"incident": 2805}} {
			send("interaction.evidence", d)
		}
	}
	send("activity.ready", nil)
	report("pipe_room", 100, 4) // Wrong-phase input must not establish an active witness or poison sequence.
	interact("sparrow_link")
	send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
	interact("amplifier_ship")
	interact("amplifier_coast")
	if i.Snapshot().State["phase"] != "infiltrate_skywatch" {
		t.Fatal(i.Snapshot().State)
	}
	report("pipe_room", 1, 2)
	i = open()
	if count() != 0 {
		t.Fatal("premature clear opened door")
	}
	report("other", 200, 4)
	report("pipe_room", 2, 2)
	report("pipe_room", 0, 4)
	report("pipe_room", 3, 3)
	report("pipe_room", 3, 2)
	if count() != 0 {
		t.Fatal("unrelated state established active witness")
	}
	report("pipe_room", 13, 4)
	i = open() // Persist active witness across restart.
	report("pipe_room", 12, 2)
	report("pipe_room", 13, 2)
	if count() != 0 {
		t.Fatal("stale or equal sequence opened door")
	}
	report("pipe_room", 17, 3) // No action, but still advances the observation sequence.
	i = open()
	report("pipe_room", 15, 2)
	if count() != 0 {
		t.Fatal("clear older than nonaction state opened door")
	}
	report("pipe_room", 18, 2)
	if count() != 1 {
		t.Fatal("observed active-to-clear did not open door")
	}
	i = open()
	report("pipe_room", 18, 2)
	report("pipe_room", 19, 2)
	report("pipe_room", 20, 4)
	report("pipe_room", 21, 2)
	if count() != 1 {
		t.Fatal("duplicate or reactivation repeated door effect")
	}
	if i.Snapshot().State["phase"] != "infiltrate_skywatch" {
		t.Fatal("door fabricated terminal interaction")
	}
	interact("skywatch_terminal")
	report("pipe_room", 22, 4)
	report("pipe_room", 23, 2)
	if count() != 1 || i.Snapshot().State["phase"] != "defend_wave_1" {
		t.Fatal("wrong-phase gate changed mission")
	}
}
