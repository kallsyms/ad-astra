package game_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func warmindInteract(h *missionHarness, sensor string, at int64) {
	h.t.Helper()
	for _, data := range []map[string]any{{"sensor": sensor}, {"incident": 2934}, {"incident": 2805}} {
		if at > 0 {
			data["atUnixMilli"] = at
		}
		h.dispatch("interaction.evidence", data)
	}
}

func warmindReachInfiltration(t *testing.T) *missionHarness {
	t.Helper()
	h := openMission(t, game.WarmindDefinition())
	h.dispatch("activity.ready", nil)
	warmindInteract(h, "sparrow_link", 0)
	h.dispatch("sensor.signal", map[string]any{"sensor": "shore_arrival"})
	warmindInteract(h, "amplifier_ship", 0)
	warmindInteract(h, "amplifier_coast", 0)
	h.requirePhase("infiltrate_skywatch")
	return h
}

func TestWarmindFullPlaythroughAndCombatXP(t *testing.T) {
	t.Run("end-to-end-with-nonclear-guards", func(t *testing.T) {
		h := openMission(t, game.WarmindDefinition())
		h.dispatch("activity.ready", nil)
		h.requirePhase("link_sparrow")
		h.dispatch("warmind.array.destroyed", nil)
		h.requirePhase("link_sparrow")

		h.dispatch("interaction.evidence", map[string]any{"sensor": "sparrow_link"})
		h.dispatch("interaction.evidence", map[string]any{"incident": 2934})
		h.requirePhase("link_sparrow")
		h.dispatch("interaction.evidence", map[string]any{"incident": 2805})
		h.requirePhase("reach_shore")

		h.dispatch("sensor.signal", map[string]any{"sensor": "shore_arrival"})
		h.requirePhase("scan_amplifiers")
		warmindInteract(h, "amplifier_ship", 0)
		warmindInteract(h, "amplifier_ship", 0)
		h.requirePhase("scan_amplifiers")
		warmindInteract(h, "amplifier_coast", 0)
		h.requirePhase("infiltrate_skywatch")

		h.dispatch("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "state": 4, "sequence": 1})
		h.dispatch("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "state": 2, "sequence": 2})
		if h.commandCount("encounter.activate", "warmind_pipe_room_door") != 1 {
			t.Fatal("pipe-room clear did not open basement gate once")
		}

		warmindInteract(h, "skywatch_terminal", 0)
		h.requirePhase("defend_wave_1")

		waves := [][]int{{30, 31, 32}, {33, 35, 37, 38, 39}, {40, 42}}
		for wave, indices := range waves {
			if wave == 0 {
				// Newer nonclear state supersedes an earlier clear; stale clear after nonaction state is ignored.
				h.dispatch("warmind.squad.state", map[string]any{"index": 30, "state": 4, "sequence": 1})
				h.dispatch("warmind.squad.state", map[string]any{"index": 30, "state": 2, "sequence": 2})
				h.dispatch("warmind.squad.state", map[string]any{"index": 30, "state": 4, "sequence": 3})
				for _, idx := range []int{31, 32} {
					h.dispatch("warmind.squad.state", map[string]any{"index": idx, "state": 4, "sequence": 1})
					h.dispatch("warmind.squad.state", map[string]any{"index": idx, "state": 2, "sequence": 2})
				}
				h.requirePhase("defend_wave_1")
				h.dispatch("warmind.squad.state", map[string]any{"index": 30, "state": 3, "sequence": 5})
				h.dispatch("warmind.squad.state", map[string]any{"index": 30, "state": 2, "sequence": 4})
				h.requirePhase("defend_wave_1")
				h.dispatch("warmind.squad.state", map[string]any{"index": 30, "state": 2, "sequence": 6})
				h.requirePhase("defend_wave_2")
				continue
			}
			for _, idx := range indices {
				h.dispatch("warmind.squad.state", map[string]any{"index": idx, "state": 2, "sequence": 1})
				h.requirePhase(fmt.Sprintf("defend_wave_%d", wave+1))
				h.dispatch("warmind.squad.state", map[string]any{"index": idx, "state": 4, "sequence": 2})
				h.dispatch("warmind.squad.state", map[string]any{"index": idx, "state": 2, "sequence": 2})
				h.requirePhase(fmt.Sprintf("defend_wave_%d", wave+1))
				h.dispatch("warmind.squad.state", map[string]any{"index": idx, "state": 2, "sequence": 3})
			}
		}

		h.requirePhase("destroy_array")
		h.dispatch("mission.countdown.elapsed", nil)
		h.requirePhase("destroy_array")
		h.dispatch("warmind.array.destroyed", nil)
		h.requirePhase("mission_complete")
		h.dispatch("warmind.array.destroyed", nil)
		if h.commandCount("activity.complete", "") != 1 {
			t.Fatal("duplicate completion")
		}
		h.dispatch("mission.countdown.elapsed", nil)
		h.requirePhase("postgame")
	})

	t.Run("combat-xp-bounded-and-idempotent", func(t *testing.T) {
		h := openMission(t, game.WarmindDefinition())
		ev := game.Event{ID: "owned-kill", Type: "combat.report", Data: map[string]any{"kind": "kill", "precision": true, "xp": 55}}
		h.dispatchRaw(ev)
		if len(h.drain()) != 2 {
			t.Fatal("expected stats and XP commands")
		}
		h.dispatchRaw(ev)
		if len(h.drain()) != 0 {
			t.Fatal("duplicate combat award")
		}
		ev.ID = "oversized"
		ev.Data["xp"] = 56
		if err := h.run.Dispatch(t.Context(), ev); err == nil {
			t.Fatal("accepted XP above Warmind maximum")
		}
		if len(h.drain()) != 0 {
			t.Fatal("failed command mutated outbox")
		}
	})
}

func TestWarmindScanReleasePersistsBothOrders(t *testing.T) {
	for _, first := range []string{"amplifier_ship", "amplifier_coast"} {
		t.Run(first, func(t *testing.T) {
			h := openMission(t, game.WarmindDefinition())
			h.dispatch("activity.ready", nil)
			warmindInteract(h, "sparrow_link", 100)
			h.dispatch("sensor.signal", map[string]any{"sensor": "shore_arrival"})
			warmindInteract(h, first, 1000)
			second := "amplifier_ship"
			if first == second {
				second = "amplifier_coast"
			}
			h.dispatch("interaction.evidence", map[string]any{"sensor": first, "atUnixMilli": 1500})
			h.dispatch("interaction.evidence", map[string]any{"incident": 2934, "atUnixMilli": 2000})
			h.dispatch("interaction.evidence", map[string]any{"incident": 2805, "atUnixMilli": 2000})
			h.dispatch("interaction.evidence", map[string]any{"sensor": second, "atUnixMilli": 2000})
			h.requirePhase("infiltrate_skywatch")

			h.reopen()
			h.drain()
			// Early or out-of-order timer does not emit.
			h.dispatch("warmind.scan.elapsed", map[string]any{"endpoint": first, "stage": 9, "atUnixMilli": 9999})
			h.dispatch("warmind.scan.elapsed", map[string]any{"endpoint": first, "stage": 11, "atUnixMilli": 99999})
			if len(h.drain()) != 0 {
				t.Fatal("early or out-of-order scan timer emitted")
			}

			for _, endpoint := range []string{first, second} {
				start := int64(1000)
				if endpoint == second {
					start = 2000
				}
				for stage := 9; stage <= 11; stage++ {
					data := map[string]any{"endpoint": endpoint, "stage": stage, "atUnixMilli": start + int64(stage)*1000}
					h.dispatch("warmind.scan.elapsed", data)
					batch := h.drain()
					want := fmt.Sprintf("warmind_%s_release_%d", endpoint, stage)
					if len(batch) != 1 || batch[0].Objective != want {
						t.Fatalf("got %+v, want %s", batch, want)
					}
					h.reopen()
					h.dispatch("warmind.scan.elapsed", data)
					if len(h.drain()) != 0 {
						t.Fatal("duplicate scan stage emitted after reopen")
					}
				}
			}
			h.requirePhase("infiltrate_skywatch")
		})
	}
}

func TestWarmindPipeRoomAndInfiltrationRecovery(t *testing.T) {
	t.Run("pipe-room-door-sequence-and-persistence", func(t *testing.T) {
		h := warmindReachInfiltration(t)
		report := func(squad string, seq, state int) {
			h.dispatch("warmind.piperoom.state", map[string]any{"squad": squad, "sequence": seq, "state": state})
		}
		// Premature clear, unrelated squad, and nonaction state cannot open door.
		report("pipe_room", 1, 2)
		h.reopen()
		report("other", 200, 4)
		report("pipe_room", 3, 3)
		report("pipe_room", 3, 2)
		if h.hasCommand("encounter.activate", "warmind_pipe_room_door") {
			t.Fatal("unqualified pipe_room state opened door")
		}
		report("pipe_room", 13, 4)
		h.reopen()
		report("pipe_room", 12, 2)
		report("pipe_room", 13, 2)
		report("pipe_room", 17, 3)
		h.reopen()
		report("pipe_room", 15, 2)
		if h.hasCommand("encounter.activate", "warmind_pipe_room_door") {
			t.Fatal("stale or equal sequence opened door")
		}
		report("pipe_room", 18, 2)
		if h.commandCount("encounter.activate", "warmind_pipe_room_door") != 1 {
			t.Fatal("active-to-clear did not open door once")
		}
		h.reopen()
		report("pipe_room", 20, 4)
		report("pipe_room", 21, 2)
		if h.commandCount("encounter.activate", "warmind_pipe_room_door") != 1 {
			t.Fatal("reactivation duplicated door command")
		}
	})

	t.Run("pipe-encounters-and-death-cleanup-rejection", func(t *testing.T) {
		for _, earned := range []bool{false, true} {
			t.Run(fmt.Sprintf("earned=%t", earned), func(t *testing.T) {
				h := warmindReachInfiltration(t)
				monitor := func(seq int, present bool) {
					h.dispatch("warmind.pipe.monitor", map[string]any{"sensor": "pipe_spawn02", "sequence": seq, "present": present})
				}
				squad := func(name string, seq, state int) {
					h.dispatch("warmind.pipe.squad", map[string]any{"sensor": name, "sequence": seq, "state": state})
				}
				pipe := func(seq, state int) {
					h.dispatch("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "sequence": seq, "state": state})
				}
				// Monitor while dead advances watermark without activating room02.
				h.dispatch("combat.report", map[string]any{"kind": "death"})
				monitor(1, true)
				if h.hasCommand("encounter.activate", "warmind_pipe_room02") {
					t.Fatal("dead monitor activated pipe_room02")
				}
				h.dispatch("player.respawned", nil)
				monitor(1, true)
				if h.hasCommand("encounter.activate", "warmind_pipe_room02") {
					t.Fatal("replayed dead monitor activated pipe_room02")
				}
				monitor(2, true)
				if h.commandCount("encounter.activate", "warmind_pipe_room02") != 1 {
					t.Fatal("live monitor did not activate pipe_room02 once")
				}
				pipe(1, 4)
				squad("pipe_room02a", 1, 4)
				squad("pipe_room02b", 1, 3)
				if earned {
					squad("pipe_room02a", 2, 2)
				}
				// Teardown while dead cannot open door or spawn reinforcement.
				h.dispatch("combat.report", map[string]any{"kind": "death"})
				h.reopen()
				pipe(2, 4)
				pipe(3, 2)
				squad("pipe_room02a", 3, 4)
				squad("pipe_room02a", 4, 2)
				squad("pipe_room02b", 3, 3)
				squad("pipe_room02b", 4, 2)
				if h.hasCommand("encounter.activate", "warmind_pipe_room_door") || h.hasCommand("encounter.activate", "warmind_pipe_reinforcement") {
					t.Fatal("death teardown awarded pipe encounter progress")
				}
				h.dispatch("player.respawned", nil)
				pipe(4, 2)
				squad("pipe_room02b", 5, 2)
				if h.hasCommand("encounter.activate", "warmind_pipe_room_door") || h.hasCommand("encounter.activate", "warmind_pipe_reinforcement") {
					t.Fatal("unfinished pre-death witness survived death")
				}
				pipe(5, 4)
				pipe(6, 2)
				squad("pipe_room02b", 6, 3)
				squad("pipe_room02b", 7, 2)
				if !earned {
					if h.hasCommand("encounter.activate", "warmind_pipe_reinforcement") {
						t.Fatal("unearned squad clear survived death")
					}
					squad("pipe_room02a", 5, 4)
					squad("pipe_room02a", 6, 2)
				}
				if h.commandCount("encounter.activate", "warmind_pipe_room_door") != 1 || h.commandCount("encounter.activate", "warmind_pipe_reinforcement") != 1 {
					t.Fatal("post-respawn live progress did not emit door and reinforcement once")
				}
			})
		}
	})
}

func TestWarmindDefenseDeathCleanupRecovery(t *testing.T) {
	waves := [][]int{{30, 31, 32}, {33, 35, 37, 38, 39}, {40, 42}}
	for wave, indices := range waves {
		for _, scenario := range []string{"unfinished", "retained", "reopened"} {
			t.Run(fmt.Sprintf("wave%d/%s", wave+1, scenario), func(t *testing.T) {
				h := openMission(t, game.WarmindDefinition())
				squad := func(index, state, seq int) {
					h.dispatch("warmind.squad.state", map[string]any{"index": index, "state": state, "sequence": seq})
				}
				h.dispatch("activity.ready", nil)
				// Public-area deaths cannot poison private defense.
				h.dispatch("combat.report", map[string]any{"kind": "death"})
				warmindInteract(h, "sparrow_link", 0)
				h.dispatch("sensor.signal", map[string]any{"sensor": "shore_arrival"})
				warmindInteract(h, "amplifier_ship", 0)
				warmindInteract(h, "amplifier_coast", 0)
				warmindInteract(h, "skywatch_terminal", 0)
				for _, prior := range waves[:wave] {
					for _, idx := range prior {
						squad(idx, 4, 1)
						squad(idx, 2, 2)
					}
				}
				phase := fmt.Sprintf("defend_wave_%d", wave+1)
				h.requirePhase(phase)
				h.drain()

				earned := 0
				if scenario != "unfinished" {
					earned = 1
				}
				for _, idx := range indices {
					squad(idx, 4, 10)
				}
				for _, idx := range indices[:earned] {
					squad(idx, 2, 11)
				}

				death := game.Event{ID: "owned-death-a", Type: "combat.report", Data: map[string]any{"kind": "death"}}
				h.dispatchRaw(death)
				h.reopen()
				rev := h.snapshot().Revision
				h.dispatchRaw(death)
				if h.snapshot().Revision != rev {
					t.Fatal("duplicate death committed twice")
				}
				h.drain()
				// Dead cleanup cannot advance wave.
				for _, idx := range indices {
					squad(idx, 4, 12)
					squad(idx, 3, 14)
					squad(idx, 2, 13)
					squad(idx, 2, 15)
				}
				h.requirePhase(phase)
				if len(h.drain()) != 0 {
					t.Fatal("dead cleanup emitted a wave")
				}

				respawn := game.Event{ID: "owned-respawn-a", Type: "player.respawned"}
				h.dispatchRaw(respawn)
				if scenario == "reopened" {
					squad(indices[0], 4, 16)
				}
				h.dispatch("combat.report", map[string]any{"kind": "death"})
				for _, idx := range indices {
					squad(idx, 2, 17)
				}
				h.reopen()
				// Old respawn ID must not release a newer death.
				h.dispatchRaw(respawn)
				if h.snapshot().State["defenseInterrupted"] != true {
					t.Fatal("old respawn released a newer interruption")
				}
				h.dispatch("player.respawned", nil)
				for _, idx := range indices {
					squad(idx, 4, 16)
					squad(idx, 2, 18)
				}
				h.requirePhase(phase)
				h.drain()

				unfinished := append([]int(nil), indices[earned:]...)
				if scenario == "reopened" {
					unfinished = append(unfinished, indices[0])
				}
				var last game.Event
				for n, idx := range unfinished {
					h.requirePhase(phase)
					squad(idx, 4, 19)
					last = game.Event{ID: fmt.Sprintf("clear/%d", idx), Type: "warmind.squad.state", Data: map[string]any{"index": idx, "state": 2, "sequence": 20}}
					h.dispatchRaw(last)
					if n < len(unfinished)-1 {
						h.requirePhase(phase)
					}
				}

				wantPhase, wantCmd := "destroy_array", "warmind_destroy_array"
				if wave < 2 {
					wantPhase = fmt.Sprintf("defend_wave_%d", wave+2)
					wantCmd = fmt.Sprintf("warmind_wave_%d", wave+2)
				}
				h.requirePhase(wantPhase)
				if err := h.run.Drain(t.Context(), func(game.Command) error { return errors.New("transport unavailable") }); err == nil {
					t.Fatal("failed drain returned nil")
				}
				h.reopen()
				h.dispatchRaw(last)
				batch := h.drain()
				if len(batch) != 1 || batch[0].Objective != wantCmd {
					t.Fatalf("wave transition outbox=%+v, want %s", batch, wantCmd)
				}
				h.reopen()
				h.dispatchRaw(last)
				if len(h.drain()) != 0 {
					t.Fatal("acknowledged wave redelivered")
				}
			})
		}
	}
}
