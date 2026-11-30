package game_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func advanceCrotasTestToBridge(t *testing.T, g *game.Instance, start int64) {
	t.Helper()
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
		send(kind, kind, nil)
	}
	send("abyss-plate", "raid.abyss.plate", map[string]any{"atUnixMilli": start - 200000})
	for stage := range 7 {
		send(fmt.Sprintf("abyss-%d", stage), "raid.abyss.elapsed", map[string]any{
			"epoch": 2, "stage": stage, "atUnixMilli": start - 60000 + int64(stage)*3000,
		})
	}
	send("abyss-exit", "raid.abyss.exited", nil)
	if g.Snapshot().State["phase"] != "bridge" {
		t.Fatal("fixture did not finish Abyss")
	}
}

func advanceCrotasTestToCouncil(t *testing.T, g *game.Instance, start int64) {
	t.Helper()
	advanceCrotasTestToBridge(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("council-approach/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
	send("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
	send("raid.bridge.crossing", map[string]any{"epoch": 3, "sequence": 1, "count": 1, "all": true, "atUnixMilli": start + 2000})
	for _, index := range []int{31, 33, 35, 38, 40, 42, 37, 44, 51, 53} {
		for seq, consumed := range []int{0, 1} {
			send("raid.bridge.squad", map[string]any{
				"epoch": 3, "index": index, "sequence": seq + 1,
				"authorityGeneration": 1, "generation": 1,
				"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": 1 - seq,
			})
		}
	}
	send("raid.hall.start", map[string]any{"epoch": 4, "atUnixMilli": start + 3000})
	for side := range 2 {
		for seq, consumed := range []int{0, 1} {
			send("raid.hall.shrieker", map[string]any{
				"epoch": 4, "side": side, "sequence": seq + 1,
				"authorityGeneration": 1, "generation": 1,
				"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": 1 - seq,
				"atUnixMilli": start + 4000,
			})
		}
	}
	send("raid.hall.exit", map[string]any{"epoch": 4, "atUnixMilli": start + 5000})
	if g.Snapshot().State["phase"] != "council" {
		t.Fatal("Hall exit did not enter Council")
	}
	if err := g.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func advanceCrotasTestToFinale(t *testing.T, g *game.Instance, start int64) {
	t.Helper()
	advanceCrotasTestToCouncil(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("finale-approach/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("raid.council.start", map[string]any{"epoch": 5, "atUnixMilli": start + 6000})
	for _, kind := range []string{"wizard", "shrieker"} {
		for side := range 2 {
			for seq, consumed := range []int{0, 1} {
				send("raid.council."+kind, map[string]any{
					"epoch": 5, "side": side, "sequence": seq + 1,
					"authorityGeneration": 1, "generation": 1,
					"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": 1 - seq,
					"atUnixMilli": start + 7000,
				})
			}
		}
	}
	send("raid.council.boss", map[string]any{"epoch": 5, "killed": true, "atUnixMilli": start + 7000})
	council := g.Snapshot().State["council"].(map[string]any)
	send("raid.council.elapsed", map[string]any{"epoch": 5, "deadline": council["deadline"], "stage": "cleanup", "atUnixMilli": start + 200000})
	if g.Snapshot().State["phase"] != "finale" {
		t.Fatal("Council completion did not enter Finale")
	}
	if err := g.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestCrotasEntranceAndAbyssProgression(t *testing.T) {
	t.Run("entrance-and-descent-idempotence", func(t *testing.T) {
		for _, earlyPlate := range []bool{false, true} {
			t.Run(fmt.Sprintf("earlyPlate=%v", earlyPlate), func(t *testing.T) {
				h := openMission(t, game.CrotasEndDefinition(false))
				h.dispatch("activity.created", nil)
				if earlyPlate {
					h.dispatch("raid.entrance.activated", nil)
					if len(h.drain()) != 0 {
						t.Fatal("bridge published before activity.ready")
					}
				}
				h.dispatch("activity.ready", nil)
				if !earlyPlate {
					h.dispatch("raid.entrance.descended", nil)
					h.requirePhase("hellmouth-descent")
					h.dispatch("raid.entrance.activated", nil)
				}
				h.reopen()
				h.dispatch("raid.entrance.activated", nil)
				h.dispatch("raid.entrance.descended", nil)
				h.dispatch("raid.entrance.descended", nil)
				h.requirePhase("abyss")
				if h.commandCount("encounter.activate", "hellmouth-bridge") != 1 || h.commandCount("objective.activate", "abyss") != 1 {
					t.Fatal("entrance or descent commands missing or duplicated")
				}
			})
		}
	})

	t.Run("abyss-quota-depletion-and-routing", func(t *testing.T) {
		h := openMission(t, game.CrotasEndDefinition(false))
		for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
			h.dispatch(kind, nil)
		}
		if h.commandCount("encounter.activate", "abyss-thrall-0") != 1 {
			t.Fatal("Abyss did not start roaming group 0")
		}
		// Partial or unconsumed quota cannot replenish; current cohort depletion replenishes once.
		h.dispatch("raid.abyss.squad", map[string]any{"group": 0, "sequence": 1, "authorityGeneration": 1, "generation": 1, "quota": []int{5, 1}, "consumedByTemplate": []int{0, 0}, "referenceMatchedMemberCount": 6})
		h.dispatch("raid.abyss.squad", map[string]any{"group": 0, "sequence": 2, "authorityGeneration": 1, "quota": []int{5, 1}, "referenceMatchedMemberCount": 0})
		h.dispatch("raid.abyss.squad", map[string]any{"group": 0, "sequence": 3, "authorityGeneration": 1, "quota": []int{5, 1}, "consumedByTemplate": []int{5, 0}})
		h.reopen()
		if h.commandCount("encounter.activate", "abyss-thrall-0") != 1 {
			t.Fatal("unconsumed or partial quota replenished cohort")
		}
		h.dispatch("raid.abyss.squad", map[string]any{"group": 0, "sequence": 4, "authorityGeneration": 1, "quota": []int{5, 1}, "consumedByTemplate": []int{5, 1}})
		h.dispatch("raid.abyss.squad", map[string]any{"group": 0, "sequence": 5, "authorityGeneration": 1, "quota": []int{5, 1}, "consumedByTemplate": []int{5, 1}, "referenceMatchedMemberCount": 0})
		if h.commandCount("encounter.activate", "abyss-thrall-0") != 2 {
			t.Fatal("depleted cohort did not replenish once")
		}
		// Routing advances forward only and never regresses.
		h.dispatch("raid.abyss.region", map[string]any{"region": "middle"})
		h.reopen()
		h.dispatch("raid.abyss.region", map[string]any{"region": "upper"})
		h.dispatch("raid.abyss.region", map[string]any{"region": "middle"})
		h.dispatch("raid.abyss.region", map[string]any{"region": "upper"})
		if h.commandCount("encounter.activate", "abyss-grid-middle") != 1 || h.commandCount("encounter.activate", "abyss-grid-upper") != 1 || h.commandCount("encounter.activate", "abyss-maze-knights") != 1 {
			t.Fatal("Abyss routing regressed or duplicated commands")
		}
	})

	t.Run("abyss-defense-bridge-and-solo-retry", func(t *testing.T) {
		h := openMission(t, game.CrotasEndDefinition(false))
		for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
			h.dispatch(kind, nil)
		}
		const start = int64(1700000000000)
		h.dispatch("combat.report", map[string]any{"kind": "kill", "precision": true})
		h.dispatch("combat.report", map[string]any{"kind": "death", "solo": false})
		h.dispatch("raid.abyss.plate", map[string]any{"atUnixMilli": start})
		h.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
		// Dead timer cannot advance defense.
		h.dispatch("raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 0, "atUnixMilli": start + 25000})
		h.reopen()
		h.dispatch("raid.checkpoint.retry", map[string]any{"scene": "abyss", "epoch": 3})
		stats := h.snapshot().State["stats"].(map[string]any)
		if stats["kills"] != float64(1) || stats["deaths"] != float64(2) {
			t.Fatalf("solo retry lost stats: %+v", stats)
		}
		// Fresh plate builds all 7 segments and exits to bridge.
		h.dispatch("raid.abyss.plate", map[string]any{"atUnixMilli": start + 200000})
		for stage := range 7 {
			h.dispatch("raid.abyss.elapsed", map[string]any{"epoch": 3, "stage": stage, "atUnixMilli": start + 400000 + int64(stage)*3000})
		}
		h.requirePhase("abyss")
		h.dispatch("raid.abyss.exited", nil)
		h.requirePhase("bridge")
		if h.commandCount("objective.complete", "abyss") != 1 || h.commandCount("objective.activate", "bridge") != 1 {
			t.Fatal("Abyss completion/bridge activation not once-only")
		}
	})
}

func TestCrotasBridgePlateTotemsAndDefense(t *testing.T) {
	const start = int64(1700000200000)

	t.Run("plate-handoff-retraction-swordbearer-and-retry", func(t *testing.T) {
		h := openMission(t, game.CrotasEndDefinition(false))
		advanceCrotasTestToBridge(t, h.run, start)
		bridge := func() map[string]any { return h.snapshot().State["lensBridge"].(map[string]any) }
		for idx := range 4 {
			h.dispatch("raid.bridge.totem", map[string]any{"index": idx, "sequence": 1, "occupied": true, "epoch": 3, "atUnixMilli": start})
		}
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "far", "sequence": 1, "occupied": true, "atUnixMilli": start + 5000})
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 6000})
		if bridge()["direction"] != float64(1) {
			t.Fatal("leaving near plate retracted far-held bridge")
		}
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "far", "sequence": 2, "occupied": false, "atUnixMilli": start + 8000})
		h.reopen()
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 3, "occupied": true, "atUnixMilli": start + 8500})
		rev := bridge()["revision"]
		h.dispatch("raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": rev, "atUnixMilli": start + 40000})
		if bridge()["segments"] != float64(7) || h.phase() != "bridge" {
			t.Fatal("bridge construction failed or prematurely completed encounter")
		}

		// Swordbearer -> Gatekeeper -> cleared -> replacement swordbearer cycle.
		h.dispatch("raid.bridge.swordbearer", map[string]any{"epoch": 3, "sequence": 1, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 1})
		h.dispatch("raid.bridge.swordbearer", map[string]any{"epoch": 3, "sequence": 2, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 0})
		if h.hasCommand("encounter.activate", "bridge-gatekeeper") {
			t.Fatal("unconsumed Swordbearer quota spawned Gatekeeper")
		}
		h.dispatch("raid.bridge.swordbearer", map[string]any{"epoch": 3, "sequence": 3, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0})
		if h.commandCount("encounter.activate", "bridge-gatekeeper") != 1 {
			t.Fatal("Swordbearer kill did not spawn Gatekeeper once")
		}
		h.dispatch("raid.bridge.gatekeeper", map[string]any{"epoch": 3, "sequence": 1, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 1})
		h.dispatch("raid.bridge.gatekeeper", map[string]any{"epoch": 3, "sequence": 2, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
		if h.commandCount("encounter.activate", "bridge-gatekeeper-cleared") != 1 {
			t.Fatal("Gatekeeper kill did not clear once")
		}
		// Solo wipe & retry resets bridge construction cleanly.
		h.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
		h.dispatch("raid.checkpoint.retry", map[string]any{"scene": "bridge", "epoch": 4})
		if bridge()["segments"] != float64(0) {
			t.Fatal("retry retained bridge segments")
		}
	})

	t.Run("totems-normal-hard-and-far-side", func(t *testing.T) {
		// Unoccupied totem wipes once and requires checkpoint retry.
		h := openMission(t, game.CrotasEndDefinition(false))
		advanceCrotasTestToBridge(t, h.run, start)
		bridge := func() map[string]any { return h.snapshot().State["lensBridge"].(map[string]any) }
		wipes := func() []string {
			var out []string
			for _, cmd := range h.emittedCommands() {
				if strings.HasPrefix(cmd.Objective, "bridge-totem-wipe-") {
					out = append(out, cmd.Objective)
				}
			}
			return out
		}
		for idx := range 2 {
			h.dispatch("raid.bridge.totem", map[string]any{"index": idx, "epoch": 3, "sequence": 1, "occupied": true, "atUnixMilli": start})
		}
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
		h.dispatch("raid.bridge.totem", map[string]any{"index": 0, "epoch": 3, "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
		h.reopen()
		h.dispatch("raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": bridge()["revision"], "atUnixMilli": start + 10999})
		if len(wipes()) != 0 {
			t.Fatal("totem fired early")
		}
		h.dispatch("raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": bridge()["revision"], "atUnixMilli": start + 11000})
		if got := wipes(); len(got) != 1 || got[0] != "bridge-totem-wipe-0" {
			t.Fatalf("unexpected totem wipes: %v", got)
		}

		// Hard mode defense totems wipe unless either far totem is occupied.
		for _, tc := range []struct {
			name      string
			hard      bool
			protected int
		}{
			{"normal-unoccupied", false, -1},
			{"hard-unoccupied", true, -1},
			{"hard-left", true, 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dh := openMission(t, game.CrotasEndDefinition(tc.hard))
				advanceCrotasTestToBridge(t, dh.run, start)
				dh.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
				dh.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
				dh.dispatch("raid.bridge.crossing", map[string]any{"epoch": 3, "sequence": 1, "count": 1, "all": true, "atUnixMilli": start + 2000})
				db := func() map[string]any { return dh.snapshot().State["lensBridge"].(map[string]any) }
				dh.dispatch("raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": db()["revision"], "atUnixMilli": start + 32000})
				if tc.protected >= 0 {
					dh.dispatch("raid.bridge.totem", map[string]any{"epoch": 3, "index": tc.protected, "sequence": 1, "occupied": true, "atUnixMilli": start + 35000})
				}
				dh.dispatch("raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": db()["revision"], "atUnixMilli": start + 42000})
				wantWipe := tc.hard && tc.protected < 0
				if (db()["wipeIssued"] == true) != wantWipe {
					t.Fatalf("wipeIssued=%v, want %v", db()["wipeIssued"], wantWipe)
				}
			})
		}
	})

	t.Run("bridge-defense-ogres-and-hallway-shriekers", func(t *testing.T) {
		h := openMission(t, game.CrotasEndDefinition(false))
		advanceCrotasTestToBridge(t, h.run, start)
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
		h.dispatch("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
		h.dispatch("raid.bridge.crossing", map[string]any{"epoch": 3, "sequence": 1, "count": 1, "all": false, "atUnixMilli": start + 2000})
		h.dispatch("raid.bridge.crossing", map[string]any{"epoch": 3, "sequence": 2, "count": 1, "all": true, "atUnixMilli": start + 2000})
		kill := func(index, seq, consumed, count int) {
			h.dispatch("raid.bridge.squad", map[string]any{
				"epoch": 3, "index": index, "sequence": seq,
				"authorityGeneration": 1, "generation": 1,
				"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count,
			})
		}
		for _, idx := range []int{31, 33, 35, 38, 40, 42, 37, 44} {
			kill(idx, 1, 0, 1)
			kill(idx, 2, 1, 0)
		}
		kill(51, 1, 0, 1)
		kill(51, 2, 1, 0)
		h.requirePhase("bridge") // One Ogre does not finish bridge.
		kill(53, 1, 0, 1)
		kill(53, 2, 1, 0)
		h.requirePhase("hall")
		// Optional chest expiry does not block hallway exit once both Shriekers die.
		h.dispatch("raid.hall.start", map[string]any{"epoch": 4, "atUnixMilli": start + 300000})
		h.dispatch("raid.hall.chest", map[string]any{"epoch": 4, "atUnixMilli": start + 360001})
		for side := range 2 {
			h.dispatch("raid.hall.shrieker", map[string]any{"epoch": 4, "side": side, "sequence": 1, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 1, "atUnixMilli": start + 360002})
			h.dispatch("raid.hall.shrieker", map[string]any{"epoch": 4, "side": side, "sequence": 2, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0, "atUnixMilli": start + 360002})
		}
		h.dispatch("raid.hall.exit", map[string]any{"epoch": 4, "atUnixMilli": start + 360004})
		h.requirePhase("council")
	})
}
