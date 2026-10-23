package missionexplore

import (
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestReplayPreservesReceiptAndClockAcrossReopen(t *testing.T) {
	ctx := context.Background()
	definition := game.Definition{Activity: "offline-probe", Source: `(function(ctx) {
		ctx.on("activity.created", function() { ctx.state.count = 0; });
		ctx.on("increment", function() { ctx.state.count++; ctx.emit("objective.activate", {id:"next"}); });
	})`, Commands: []game.CommandCapability{{Type: "objective.activate", Names: []string{"next"}}}}
	replay, err := NewReplay(ctx, definition, 1000, map[string]any{"count": 7}, "explicit prior-state premise")
	if err != nil {
		t.Fatal(err)
	}
	event := game.Event{ID: "observed-input", Type: "increment"}
	if err := replay.Dispatch(ctx, 2000, event); err != nil {
		t.Fatal(err)
	}
	if err := replay.Reopen(ctx); err != nil {
		t.Fatal(err)
	}
	if err := replay.Dispatch(ctx, 3000, event); err != nil {
		t.Fatal(err)
	}
	state := replay.Instance.Snapshot()
	if state.State["count"] != float64(8) || len(state.Pending) != 1 || state.Pending[0].IssuedAtUnixMilli != 2000 {
		t.Fatalf("duplicate/reopen altered earned state or command clock: %+v", state)
	}
	if err := replay.Dispatch(ctx, 2999, game.Event{ID: "new", Type: "increment"}); err == nil {
		t.Fatal("backwards clock accepted")
	}
	if _, err := NewReplay(ctx, definition, 1000, map[string]any{"count": 99}, ""); err == nil {
		t.Fatal("undocumented cutoff accepted")
	}
}
