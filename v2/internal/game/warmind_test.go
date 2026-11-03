package game_test

import (
	"context"
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"testing"
)

func TestWarmindRequiresInteractionsWavesAndNativeArray(t *testing.T) {
	for _, state := range []int{0, 1, 3, 4, 5, 6, 7} {
		t.Run(fmt.Sprintf("newer-state-%d", state), func(t *testing.T) { testWarmindRequiresInteractionsWavesAndNativeArray(t, state) })
	}
}

func testWarmindRequiresInteractionsWavesAndNativeArray(t *testing.T, nonclear int) {
	ctx := context.Background()
	i, err := game.OpenDefinition(ctx, "warmind-test", "titan", game.WarmindDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	phase := func(want string) {
		t.Helper()
		if got := i.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v want%s", got, want)
		}
	}
	interact := func(sensor string) {
		send("interaction.evidence", map[string]any{"sensor": sensor})
		send("interaction.evidence", map[string]any{"incident": 2934})
		send("interaction.evidence", map[string]any{"incident": 2805})
	}
	send("activity.ready", nil)
	phase("link_sparrow")
	send("warmind.array.destroyed", nil)
	phase("link_sparrow")
	send("interaction.evidence", map[string]any{"sensor": "sparrow_link"})
	send("interaction.evidence", map[string]any{"incident": 2934})
	phase("link_sparrow")
	send("interaction.evidence", map[string]any{"incident": 2805})
	phase("reach_shore")
	send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
	phase("scan_amplifiers")
	interact("amplifier_ship")
	phase("scan_amplifiers")
	interact("amplifier_ship")
	phase("scan_amplifiers")
	interact("amplifier_coast")
	phase("infiltrate_skywatch")
	// The terminal is beyond the basement gate. The admitted F1:11 producer
	// reports a live pipe-room cohort before its newer clear releases F4:0;
	// a reduced script-only fixture that omits this pair cannot prove passage.
	send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "state": 4, "sequence": 1})
	send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "state": 2, "sequence": 2})
	doorCommands := 0
	for _, command := range i.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "warmind_pipe_room_door" {
			doorCommands++
		}
	}
	if doorCommands != 1 {
		t.Fatal("qualified upstream pipe-room clear did not release exactly one basement gate", doorCommands)
	}
	interact("skywatch_terminal")
	phase("defend_wave_1")
	for wave, indices := range [][]int{{30, 31, 32}, {33, 35, 37, 38, 39}, {40, 42}} {
		if wave == 0 {
			send("warmind.squad.state", map[string]any{"index": 30, "state": 4, "sequence": 1})
			send("warmind.squad.state", map[string]any{"index": 30, "state": 2, "sequence": 2})
			send("warmind.squad.state", map[string]any{"index": 30, "state": nonclear, "sequence": 3})
			for _, index := range []int{31, 32} {
				send("warmind.squad.state", map[string]any{"index": index, "state": 4, "sequence": 1})
				send("warmind.squad.state", map[string]any{"index": index, "state": 2, "sequence": 2})
			}
			phase("defend_wave_1") // A newer nonclear report supersedes the old clear witness.
			send("warmind.squad.state", map[string]any{"index": 30, "state": 3, "sequence": 5})
			send("warmind.squad.state", map[string]any{"index": 30, "state": 2, "sequence": 4})
			phase("defend_wave_1") // Clear predates the latest nonaction state.
			send("warmind.squad.state", map[string]any{"index": 30, "state": 2, "sequence": 6})
			phase("defend_wave_2")
			continue
		}
		for _, index := range indices {
			send("warmind.squad.state", map[string]any{"index": index, "state": 2, "sequence": 1})
			phase(fmt.Sprintf("defend_wave_%d", wave+1))
			send("warmind.squad.state", map[string]any{"index": index, "state": 4, "sequence": 2})
			send("warmind.squad.state", map[string]any{"index": index, "state": 2, "sequence": 2})
			phase(fmt.Sprintf("defend_wave_%d", wave+1))
			send("warmind.squad.state", map[string]any{"index": index, "state": 2, "sequence": 3})
		}
	}
	phase("destroy_array")
	send("mission.countdown.elapsed", nil)
	phase("destroy_array")
	send("warmind.array.destroyed", nil)
	phase("mission_complete")
	count := len(i.Snapshot().Pending)
	send("warmind.array.destroyed", nil)
	if len(i.Snapshot().Pending) != count {
		t.Fatal("duplicate completion")
	}
	send("mission.countdown.elapsed", nil)
	phase("postgame")
}

func TestWarmindCombatXPIsBoundedAndIdempotent(t *testing.T) {
	ctx := context.Background()
	i, err := game.OpenDefinition(ctx, "warmind-xp", "titan", game.WarmindDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	event := game.Event{ID: "owned-kill", Type: "combat.report", Data: map[string]any{"kind": "kill", "precision": true, "xp": 55}}
	if err = i.Dispatch(ctx, event); err != nil {
		t.Fatal(err)
	}
	count := len(i.Snapshot().Pending)
	if count != 2 {
		t.Fatalf("expected stats and XP, got%d", count)
	}
	if err = i.Dispatch(ctx, event); err != nil {
		t.Fatal(err)
	}
	if len(i.Snapshot().Pending) != count {
		t.Fatal("duplicate combat award")
	}
	event.ID = "oversized"
	event.Data["xp"] = 56
	if err = i.Dispatch(ctx, event); err == nil {
		t.Fatal("accepted XP above native Warmind maximum")
	}
	if len(i.Snapshot().Pending) != count {
		t.Fatal("failed command changed outbox")
	}
}
