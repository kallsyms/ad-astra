package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestMissionDeathStatisticsAmbientBeforeSaberSoloEffects(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000, "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	ambient := game.Event{ID: "shared-player-death", Type: "combat.death-statistics", Data: map[string]any{"kind": "death"}}
	primary := game.Event{ID: "owned-primary-death", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true, "statisticsRecorded": true}}
	if err := runtime.Dispatch(t.Context(), ambient); err != nil {
		t.Fatal(err)
	}
	state := runtime.Snapshot().State
	if state["interrupted"] == true || state["warsatOccupied"] != true || state["phase"] != "warsat" || state["completed"] == true {
		t.Fatal("ambient statistics acquired objective or failure authority", state)
	}
	for _, command := range runtime.Snapshot().Pending {
		if command.Type != "activity.stats" {
			t.Fatal("ambient death emitted an authority command", command)
		}
	}
	if err := runtime.Dispatch(t.Context(), primary); err != nil {
		t.Fatal(err)
	}
	state = runtime.Snapshot().State
	if state["interrupted"] != true || state["warsatOccupied"] != false || state["phase"] != "warsat" ||
		state["stats"].(map[string]any)["deaths"] != float64(1) {
		t.Fatal("ambient-first receipt suppressed solo interruption/download pause or counted twice", state)
	}
	committed := runtime.Snapshot().Revision
	for _, event := range []game.Event{ambient, primary} {
		if err := runtime.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	if runtime.Snapshot().Revision != committed {
		t.Fatal("duplicate statistics/authority receipts replayed effects")
	}
}

func TestMissionDeathStatisticsAmbientBeforeCrotaPersonalAndSoloEffects(t *testing.T) {
	for _, solo := range []bool{false, true} {
		name := "personal-in-party"
		if solo {
			name = "solo-wipe"
		}
		t.Run(name, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.CrotasEndDefinition(false), nil)
			if err != nil {
				t.Fatal(err)
			}
			const start int64 = 1700000200000
			advanceCrotasTestToFinale(t, runtime, start)
			const now = start + 201000
			for _, event := range []game.Event{
				{ID: "gather", Type: "raid.finale.gather", Data: map[string]any{"epoch": 6, "sequence": 1, "count": 1, "all": true, "atUnixMilli": now}},
				{ID: "summoned", Type: "raid.finale.elapsed", Data: map[string]any{"epoch": 6, "revision": 1, "atUnixMilli": now + 8000}},
			} {
				if event.Type == "raid.finale.elapsed" {
					event.Data["revision"] = runtime.Snapshot().State["crota"].(map[string]any)["revision"]
				}
				if err := runtime.Dispatch(t.Context(), event); err != nil {
					t.Fatal(err)
				}
			}
			if runtime.Snapshot().State["crota"].(map[string]any)["stage"] != "combat" {
				t.Fatal("test did not reach the real Finale combat policy")
			}
			ambient := game.Event{ID: "shared-player-death", Type: "combat.death-statistics", Data: map[string]any{"kind": "death"}}
			primary := game.Event{ID: "owned-primary-death", Type: "combat.report", Data: map[string]any{
				"kind": "death", "solo": solo, "personal": true, "statisticsRecorded": true, "epoch": 6, "atUnixMilli": now + 8001}}
			if err := runtime.Dispatch(t.Context(), ambient); err != nil {
				t.Fatal(err)
			}
			state := runtime.Snapshot().State
			if state["interrupted"] == true || state["crota"].(map[string]any)["oversoul"] != nil || state["completed"] == true {
				t.Fatal("ambient statistics acquired raid failure/completion authority", state)
			}
			if err := runtime.Dispatch(t.Context(), primary); err != nil {
				t.Fatal(err)
			}
			state = runtime.Snapshot().State
			oversoul := state["crota"].(map[string]any)["oversoul"]
			if state["stats"].(map[string]any)["deaths"] != float64(1) || (state["interrupted"] == true) != solo ||
				(oversoul != nil) == solo || state["phase"] != "finale" || state["completed"] == true {
				t.Fatal("ambient-first receipt suppressed personal Oversoul or solo interruption", state)
			}
			committed := runtime.Snapshot().Revision
			for _, event := range []game.Event{ambient, primary} {
				if err := runtime.Dispatch(t.Context(), event); err != nil {
					t.Fatal(err)
				}
			}
			if runtime.Snapshot().Revision != committed {
				t.Fatal("duplicate raid death receipts repeated authority effects")
			}
		})
	}
}

func TestMissionDeathStatisticsBeforeFirstStrictPrimaryKill(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.FallenSaberDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range []game.Event{
		{ID: "death-before-first-kill", Type: "combat.death-statistics", Data: map[string]any{"kind": "death"}},
		{ID: "first-primary-kill", Type: "combat.report", Data: map[string]any{"kind": "kill", "primary": true}},
	} {
		if err := runtime.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	stats := runtime.Snapshot().State["stats"].(map[string]any)
	if stats["deaths"] != float64(1) || stats["kills"] != float64(1) || stats["primary"] != float64(1) {
		t.Fatal("death initialization left the strict primary counter nonnumeric", stats)
	}
}
