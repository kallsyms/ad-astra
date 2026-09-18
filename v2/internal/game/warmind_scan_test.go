package game_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindScanReleasePersistsBothOrders(t *testing.T) {
	for _, first := range []string{"amplifier_ship", "amplifier_coast"} {
		t.Run(first, func(t *testing.T) {
			ctx := context.Background()
			store, err := db.Open(ctx, filepath.Join(t.TempDir(), "scan.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			open := func() *game.Instance {
				i, e := game.OpenDefinition(ctx, "scan", "titan", game.WarmindDefinition(), store)
				if e != nil {
					t.Fatal(e)
				}
				return i
			}
			i := open()
			serial := 0
			send := func(kind string, data map[string]any) {
				t.Helper()
				serial++
				if e := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); e != nil {
					t.Fatal(e)
				}
			}
			interact := func(sensor string, at int64) {
				for _, d := range []map[string]any{{"sensor": sensor}, {"incident": 2934}, {"incident": 2805}} {
					d["atUnixMilli"] = at
					send("interaction.evidence", d)
				}
			}
			send("activity.ready", nil)
			interact("sparrow_link", 100)
			send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
			interact(first, 1000)
			second := "amplifier_ship"
			if first == second {
				second = "amplifier_coast"
			}
			send("interaction.evidence", map[string]any{"sensor": first, "atUnixMilli": 1500})
			send("interaction.evidence", map[string]any{"incident": 2934, "atUnixMilli": 2000})
			send("interaction.evidence", map[string]any{"incident": 2805, "atUnixMilli": 2000})
			send("interaction.evidence", map[string]any{"sensor": second, "atUnixMilli": 2000})
			if i.Snapshot().State["phase"] != "infiltrate_skywatch" {
				t.Fatal(i.Snapshot().State)
			}
			i = open()
			count := len(i.Snapshot().Pending)
			send("warmind.scan.elapsed", map[string]any{"endpoint": first, "stage": 9, "atUnixMilli": 9999})
			send("warmind.scan.elapsed", map[string]any{"endpoint": first, "stage": 11, "atUnixMilli": 99999})
			if len(i.Snapshot().Pending) != count {
				t.Fatal("early or out-of-order timer advanced")
			}
			for _, endpoint := range []string{first, second} {
				start := int64(1000)
				if endpoint == second {
					start = 2000
				}
				for stage := 9; stage <= 11; stage++ {
					data := map[string]any{"endpoint": endpoint, "stage": stage, "atUnixMilli": start + int64(stage)*1000}
					send("warmind.scan.elapsed", data)
					count++
					i = open()
					send("warmind.scan.elapsed", data) // a distinct retry ID still cannot repeat a stage
					snap := i.Snapshot()
					if len(snap.Pending) != count {
						t.Fatal("duplicate stage", snap)
					}
					if got := snap.Pending[count-1].Objective; got != fmt.Sprintf("warmind_%s_release_%d", endpoint, stage) {
						t.Fatal(got)
					}
				}
			}
			if i.Snapshot().State["phase"] != "infiltrate_skywatch" {
				t.Fatal("timer fabricated terminal interaction")
			}
		})
	}
}
