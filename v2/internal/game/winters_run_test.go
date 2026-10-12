package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWintersRunRequiresGhostDefenseAndActualAksorDeath(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.WintersRunDefinition(), nil)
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
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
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
		for _, name := range names {
			send("strike.squad", map[string]any{"name": prefix + ":" + name,
				"authorityGeneration": 2, "generation": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "dock"})
	send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	phase("dock_clear")
	clear("dock", "sq_fallen01", "sq_fallen02", "sq_vex01", "sq_vex02")
	phase("terminal")
	send("strike.interaction", map[string]any{"name": "unrelated_terminal"})
	phase("terminal")
	send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	phase("defense")
	clear("dock", "sq_wave03_hydra", "sq_wave03_harpies01", "sq_wave03_harpies02")
	if runtime.Snapshot().State["wave"] != float64(1) {
		t.Fatal("out-of-order wave skipped the first defense")
	}
	clear("dock", "sq_wave01_minotaur", "sq_wave01_goblins01", "sq_wave01_goblins02")
	clear("dock", "sq_wave02_goblins01", "sq_wave02_goblins02", "sq_wave02_hobgoblins", "sq_wave02_snipers")
	phase("defense")
	// Future wave observations above must not have earned the final defense.
	clear("dock", "sq_wave03_hydra", "sq_wave03_harpies01", "sq_wave03_harpies02")
	phase("travel")
	send("strike.scene.ready", map[string]any{"id": "arena"})
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("single fireteam death interrupted strike")
	}
	send("strike.trigger", map[string]any{"name": "summon"})
	clear("arena", "sq_vex", "sq_vex_snipers", "sq_fallen_init")
	phase("arena_reinforcements")
	send("strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 2, "killed": true})
	phase("arena_reinforcements")
	clear("arena", "sq_ledge01", "sq_ledge02", "sq_ledge03", "sq_lower01")
	phase("aksor")
	send("strike.observation.restarted", nil)
	phase("aksor")
	send("strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 2, "killed": true})
	phase("mission_complete")
	send("strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 2, "killed": true})
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.complete" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("emitted %d completions", count)
	}
}

func TestWintersRunTravelPopulationUsesItsOwnScene(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.WintersRunDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	count := func(id string) int {
		t.Helper()
		n := 0
		for _, command := range runtime.Snapshot().Pending {
			if command.Type == "encounter.activate" && command.Objective == id {
				n++
			}
		}
		return n
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "winters_lair"})
	if count("winters_lair") != 1 || count("ash_coves") != 0 {
		t.Fatal("pre-Cinders arrival did not admit only Winter's Lair")
	}
	send("strike.scene.ready", map[string]any{"id": "lair_approach"})
	send("strike.scene.ready", map[string]any{"id": "winters_lair"})
	if count("winters_lair") != 1 {
		t.Fatal("backtracking duplicated optional travel enemies")
	}
	send("strike.scene.ready", map[string]any{"id": "ash_coves"})
	if count("ash_coves") != 0 {
		t.Fatal("Ash Coves admitted before the completed Ghost defense")
	}
	if runtime.Snapshot().State["phase"] != "approach" {
		t.Fatal("optional route arrival bypassed the Ghost gate")
	}
}
