package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberHUDPublishesOccupancyPauseAndFreshResume(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000, "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	drain := func() {
		t.Helper()
		if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	assertObjective := func(occupied bool, progress float64) {
		t.Helper()
		snapshot := runtime.Snapshot()
		objectives := 0
		for _, command := range snapshot.Pending {
			if command.Type == "objective.activate" && command.Objective == "warsat" {
				objectives++
			}
		}
		if snapshot.State["warsatOccupied"] != occupied || snapshot.State["downloadMilliseconds"] != progress ||
			objectives != 1 {
			t.Fatal("HUD projection omitted or duplicated the new download state", snapshot)
		}
	}
	drain()
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	assertObjective(true, 0)
	drain()
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 2, "count": 0, "atUnixMilli": 21_000})
	assertObjective(false, 20_000)
	drain()
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 22_000})
	if len(runtime.Snapshot().Pending) != 0 {
		t.Fatal("old occupancy report republished a running timer")
	}
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 3, "count": 1, "atUnixMilli": 30_000})
	assertObjective(true, 20_000)
	drain()
	send("strike.observation.restarted", nil)
	assertObjective(false, 20_000)
	drain()
	send("strike.download.elapsed", map[string]any{"deadline": 31_000, "atUnixMilli": 500_000})
	if len(runtime.Snapshot().Pending) != 0 || runtime.Snapshot().State["downloadMilliseconds"] != float64(20_000) {
		t.Fatal("old download deadline continued the disconnected timer")
	}
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 500_000})
	assertObjective(true, 20_000)
}
