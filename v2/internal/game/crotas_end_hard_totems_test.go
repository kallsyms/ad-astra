package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasDefenseTotemsRespectDifficultyAndEitherFarPlate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		hard      bool
		protected int
	}{
		{"normal-unoccupied", false, -1},
		{"hard-unoccupied", true, -1},
		{"hard-left", true, 2},
		{"hard-right", true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &definitionStore{}
			open := func() *game.Instance {
				g, err := game.OpenDefinition(t.Context(), "defense-totems", "owner", game.CrotasEndDefinition(tc.hard), store)
				if err != nil {
					t.Fatal(err)
				}
				return g
			}
			g := open()
			const start int64 = 1700000200000
			advanceCrotasTestToBridge(t, g, start)
			serial := 0
			send := func(kind string, data map[string]any) {
				t.Helper()
				serial++
				data["epoch"] = 3
				if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			send("raid.bridge.plate", map[string]any{"side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
			send("raid.bridge.plate", map[string]any{"side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
			send("raid.bridge.crossing", map[string]any{"sequence": 1, "count": 1, "all": true, "atUnixMilli": start + 2000})
			bridge := func() map[string]any { return g.Snapshot().State["lensBridge"].(map[string]any) }
			elapsed := func(at int64) {
				send("raid.bridge.elapsed", map[string]any{"revision": bridge()["revision"], "atUnixMilli": at})
			}
			elapsed(start + 32000)
			if tc.protected >= 0 {
				send("raid.bridge.totem", map[string]any{"index": tc.protected, "sequence": 1, "occupied": true, "atUnixMilli": start + 35000})
			}
			g = open()
			elapsed(start + 42000)
			wantWipe := tc.hard && tc.protected < 0
			if (bridge()["wipeIssued"] == true) != wantWipe {
				t.Fatalf("wrong difficulty/occupancy wipe outcome: %+v", bridge())
			}
			if tc.protected < 0 {
				return
			}
			// A held far plate protects later periodic checks as well. Losing
			// it exposes the next check; it must not disable the mechanic forever.
			elapsed(start + 62000)
			send("raid.bridge.totem", map[string]any{"index": tc.protected, "sequence": 2, "occupied": false, "atUnixMilli": start + 63000})
			elapsed(start + 92000)
			elapsed(start + 102000)
			if bridge()["wipeIssued"] != true {
				t.Fatal("unoccupied later hard-mode charge never wiped")
			}
		})
	}
}
