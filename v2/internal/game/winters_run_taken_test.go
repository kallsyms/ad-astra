package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWintersRunTakenRequiresItsOwnDefensesAndNixisDeath(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.WintersRunTakenDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		if _, supplied := data["epoch"]; !supplied {
			data["epoch"] = state["sceneEpoch"]
		}
		data["scene"], data["observationEpoch"] = state["scene"], state["observationEpoch"]
		data["sequence"] = serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase %v, want %s", got, want)
		}
	}
	clear := func(prefix string, names ...string) {
		t.Helper()
		for _, name := range names {
			send("strike.squad", map[string]any{"name": prefix + ":" + name,
				"authorityGeneration": 2, "generation": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	count := func(kind, objective string) int {
		n := 0
		for _, command := range runtime.Snapshot().Pending {
			if command.Type == kind && command.Objective == objective {
				n++
			}
		}
		return n
	}

	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "dock"})
	clear("dock", "sq_fallen01", "sq_fallen02", "sq_vex01", "sq_vex02")
	phase("dock_clear")
	clear("dock", "sq_taken01", "sq_taken02", "sq_taken_top", "sq_taken_snipers")
	phase("terminal")
	send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	clear("dock", "sq_wave03_taken_anchor", "sq_wave03_taken_fodder01", "sq_wave03_taken_fodder02")
	if runtime.Snapshot().State["wave"] != float64(1) {
		t.Fatal("future Taken defense skipped the first wave")
	}
	clear("dock", "sq_wave01_taken_anchor", "sq_wave01_taken_fodder01", "sq_wave01_taken_fodder02")
	clear("dock", "sq_wave02_taken_anchor", "sq_wave02_taken_fodder01", "sq_wave02_taken_fodder02", "sq_wave02_taken_snipers")
	phase("defense")
	clear("dock", "sq_wave03_taken_anchor", "sq_wave03_taken_fodder01", "sq_wave03_taken_fodder02")
	phase("travel")

	send("strike.scene.ready", map[string]any{"id": "arena"})
	send("strike.trigger", map[string]any{"name": "summon"})
	clear("arena", "sq_fallen_init")
	phase("arena_taken")
	clear("arena", "sq_init_taken")
	phase("arena_reinforcements")
	send("strike.actor.killed", map[string]any{"name": "nixis", "authorityGeneration": 2, "killed": true})
	phase("arena_reinforcements")
	clear("arena", "sq_taken_melee01", "sq_taken_melee02", "sq_taken_ranged01", "sq_taken_ranged02", "sq_taken_sniper01", "sq_taken_sniper02")
	phase("nixis")
	send("strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 2, "killed": true})
	phase("nixis")
	send("strike.actor", map[string]any{"name": "nixis", "authorityGeneration": 2, "generation": 2,
		"bodyVitality": 9, "retired": false})
	if count("encounter.activate", "boss_adds_1") != 1 {
		t.Fatal("Nixis did not admit Taken support")
	}
	oldEpoch := runtime.Snapshot().State["sceneEpoch"]
	send("strike.scene.ready", map[string]any{"id": "ash_coves"})
	send("strike.scene.ready", map[string]any{"id": "arena"})
	phase("nixis")
	if count("encounter.activate", "nixis") != 1 || count("encounter.activate", "nixis_resume") != 1 {
		t.Fatal("normal backtracking restarted Nixis instead of retaining him")
	}
	send("strike.actor.killed", map[string]any{"name": "nixis", "epoch": oldEpoch, "authorityGeneration": 2, "killed": true})
	phase("nixis")
	send("strike.actor.killed", map[string]any{"name": "nixis", "authorityGeneration": 2, "killed": true})
	phase("mission_complete")
	send("strike.actor.killed", map[string]any{"name": "nixis", "authorityGeneration": 2, "killed": true})
	if count("activity.complete", "winters-run-taken") != 1 || count("activity.complete", "winters-run") != 0 {
		t.Fatal("Taken strike did not complete exactly its own activity")
	}
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	if count("activity.results", "winters-run-taken") != 1 {
		t.Fatal("Taken strike did not produce its own results")
	}
}
