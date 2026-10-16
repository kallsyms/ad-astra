package game_test

import (
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestMissionCommandClockIsExplicitWhileJavaScriptEpochStaysFixed(t *testing.T) {
	definition := game.Definition{Activity: "clock-contract", Source: `(function(ctx) {
        ctx.on("tick", function() {
            ctx.state.javascriptTime = Date.now();
            ctx.emit("objective.activate", {id:"clock"});
        });
    })`, Commands: []game.CommandCapability{{Type: "objective.activate", Names: []string{"clock"}}}}
	now := time.UnixMilli(1700000000123)
	run, err := game.OpenDefinitionWithClock(t.Context(), t.Name(), "owner", definition, nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "second"} {
		if err := run.Dispatch(t.Context(), game.Event{ID: id, Type: "tick"}); err != nil {
			t.Fatal(err)
		}
		snapshot := run.Snapshot()
		if snapshot.State["javascriptTime"] != float64(0) || snapshot.Pending[len(snapshot.Pending)-1].IssuedAtUnixMilli != now.UnixMilli() {
			t.Fatal("command clock altered JavaScript epoch or lost explicit issue time", snapshot)
		}
		now = now.Add(time.Second)
	}
	if _, err := game.OpenDefinitionWithClock(t.Context(), "nil-clock", "owner", definition, nil, nil); err == nil {
		t.Fatal("nil issue clock accepted")
	}
}
