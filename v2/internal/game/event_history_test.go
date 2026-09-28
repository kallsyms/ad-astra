package game_test

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const countingMission = `
(function(ctx) {
    ctx.on("count", function() {
        ctx.state.count = (ctx.state.count || 0) + 1;
    });
})`

func TestLongMissionRetainsDeduplicationAcrossRestart(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "long.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, persistent := range []bool{false, true} {
		t.Run(fmt.Sprint(persistent), func(t *testing.T) {
			var backing game.Store
			if persistent {
				backing = store
			}
			open := func() *game.Instance {
				i, err := game.Open(ctx, "long", "owner", "restoration", countingMission, backing)
				if err != nil {
					t.Fatal(err)
				}
				return i
			}
			i := open()
			const events = 8300
			for n := range events {
				if err := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(n), Type: "count"}); err != nil {
					t.Fatalf("event %d: %v", n, err)
				}
			}
			if persistent {
				i = open()
			}
			for _, n := range []int{0, 4000, events - 1} {
				if err := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(n), Type: "count"}); err != nil {
					t.Fatal(err)
				}
			}
			if err := i.Dispatch(ctx, game.Event{ID: "new", Type: "count"}); err != nil {
				t.Fatal(err)
			}
			if got := i.Snapshot().State["count"]; got != float64(events+1) {
				t.Fatalf("lost progress or duplicate credit: %v", got)
			}
		})
	}
}

func TestLegacyMissionHistorySurvivesReceiptMigration(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "legacy.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	open := func() *game.Instance {
		i, err := game.Open(ctx, "legacy", "owner", "restoration", countingMission, store)
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	old := open().Snapshot()
	old.Revision = 1
	old.State["count"] = 8192
	for n := range 8192 {
		old.Seen[fmt.Sprint(n)] = true
	}
	data, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.CommitGameState(ctx, old.ID, 0, data, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	i := open()
	if err = i.Dispatch(ctx, game.Event{ID: "after-upgrade", Type: "count"}); err != nil {
		t.Fatal(err)
	}
	i = open()
	if err = i.Dispatch(ctx, game.Event{ID: "0", Type: "count"}); err != nil {
		t.Fatal(err)
	}
	if got := i.Snapshot().State["count"]; got != float64(8193) {
		t.Fatalf("lost legacy dedupe: %v", got)
	}
}
