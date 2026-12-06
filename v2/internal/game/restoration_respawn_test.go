package game_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestRestorationDeathCleanupRequiresRespawnAndNewActiveWitnesses(t *testing.T) {
	for _, phase := range []string{"dock_combat", "archon_combat"} {
		t.Run(phase, func(t *testing.T) {
			ctx := context.Background()
			store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "respawn.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			open := func() *game.Instance {
				i, err := game.OpenDefinition(ctx, "respawn", "owner", game.RestorationDefinition(), store)
				if err != nil {
					t.Fatal(err)
				}
				return i
			}
			i := open()
			n := 0
			send := func(kind string, data map[string]any) {
				t.Helper()
				n++
				if err := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(n), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			group := func(name string, state, sequence int) {
				send("encounter.state", map[string]any{"group": name, "state": state, "sequence": sequence})
			}
			send("activity.ready", nil)
			// An earlier public-area death must not poison a later encounter.
			send("combat.report", map[string]any{"kind": "death"})
			ghost := func() {
				for _, data := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
					send("interaction.evidence", data)
				}
			}
			ghost()
			send("restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28000})
			send("restoration.scan.elapsed", map[string]any{"stage": "network", "atUnixMilli": 30000})
			ghost()
			send("sensor.signal", map[string]any{"sensor": "dock_entry"})
			groups := []string{"dock_5", "dock_6"}
			if phase == "archon_combat" {
				for _, name := range groups {
					group(name, 4, 1)
					group(name, 2, 2)
				}
				groups = []string{"archon_2", "archon_4", "archon_6", "archon_8"}
			}
			if i.Snapshot().State["phase"] != phase {
				t.Fatal(i.Snapshot().State)
			}
			for _, name := range groups {
				group(name, 4, 50)
			}
			send("combat.report", map[string]any{"kind": "kill", "primary": true, "xp": 20})
			send("combat.report", map[string]any{"kind": "death"})
			i = open() // The interruption is durable, not transport-local state.
			pending := len(i.Snapshot().Pending)
			for _, name := range groups {
				group(name, 4, 59) // T observed a late active report after death.
				group(name, 2, 60)
			}
			if i.Snapshot().State["phase"] != phase || len(i.Snapshot().Pending) != pending {
				t.Fatal("cleanup advanced dead encounter")
			}
			send("player.respawned", nil)
			for _, name := range groups {
				group(name, 4, 58)
				group(name, 2, 61)
			}
			if i.Snapshot().State["phase"] != phase {
				t.Fatal("respawn or stale active completed encounter")
			}
			for _, name := range groups {
				group(name, 4, 62)
				group(name, 2, 63)
			}
			want := "archon_combat"
			if phase == "archon_combat" {
				want = "fallen_cleared"
			}
			if i.Snapshot().State["phase"] != want {
				t.Fatalf("new active/clear did not progress: %+v", i.Snapshot().State)
			}
			stats := i.Snapshot().State["stats"].(map[string]any)
			if stats["deaths"] != float64(2) || stats["kills"] != float64(1) || stats["primary"] != float64(1) {
				t.Fatal(stats)
			}
		})
	}
}

func TestRestorationRespawnRetainsOnlyProvenClearedGroups(t *testing.T) {
	for _, phase := range []string{"dock_combat", "archon_combat"} {
		for _, reopenCleared := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reopen=%v", phase, reopenCleared), func(t *testing.T) {
				ctx := context.Background()
				store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "partial.sqlite"), "tower-solo-gold")
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()
				open := func() *game.Instance {
					i, err := game.OpenDefinition(ctx, "partial", "owner", game.RestorationDefinition(), store)
					if err != nil {
						t.Fatal(err)
					}
					return i
				}
				i := open()
				n := 0
				send := func(kind string, data map[string]any) {
					t.Helper()
					n++
					if err := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(n), Type: kind, Data: data}); err != nil {
						t.Fatal(err)
					}
				}
				group := func(name string, state, sequence int) {
					send("encounter.state", map[string]any{"group": name, "state": state, "sequence": sequence})
				}
				ghost := func() {
					for _, d := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
						send("interaction.evidence", d)
					}
				}
				send("activity.ready", nil)
				ghost()
				send("restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28000})
				send("restoration.scan.elapsed", map[string]any{"stage": "network", "atUnixMilli": 30000})
				ghost()
				send("sensor.signal", map[string]any{"sensor": "dock_entry"})
				groups := []string{"dock_5", "dock_6"}
				if phase == "archon_combat" {
					for _, name := range groups {
						group(name, 4, 1)
						group(name, 2, 2)
					}
					groups = []string{"archon_6", "archon_8", "archon_2", "archon_4"}
				}
				earned := len(groups) / 2
				for _, name := range groups {
					group(name, 4, 10)
				}
				for _, name := range groups[:earned] {
					group(name, 2, 11)
				}
				// Completed supports remain dead in U; the survivors' teardown reports
				// must not be credited. Late active reports during death are not revival.
				send("combat.report", map[string]any{"kind": "death"})
				for _, name := range groups {
					group(name, 4, 12)
					group(name, 2, 13)
				}
				i = open()
				send("player.respawned", nil)
				if i.Snapshot().State["phase"] != phase {
					t.Fatal("respawn advanced encounter")
				}
				current := i.Snapshot().State["groups"].(map[string]any)
				for idx, name := range groups {
					if current[name].(map[string]any)["active"] != (idx < earned) {
						t.Fatalf("wrong retained witness for%s: %+v", name, current[name])
					}
				}
				// A real live activation reopens an earned group. Another death must
				// invalidate it; the previous victory cannot credit this new population.
				if reopenCleared {
					group(groups[0], 4, 14)
				}
				send("combat.report", map[string]any{"kind": "death"})
				for _, name := range groups {
					group(name, 2, 15)
				}
				i = open()
				send("player.respawned", nil)
				unfinished := append([]string(nil), groups[earned:]...)
				if reopenCleared {
					unfinished = append(unfinished, groups[0])
				}
				for idx, name := range unfinished {
					if i.Snapshot().State["phase"] != phase {
						t.Fatal("credited an unfinished group")
					}
					group(name, 4, 16)
					group(name, 2, 17)
					if idx < len(unfinished)-1 && i.Snapshot().State["phase"] != phase {
						t.Fatal("advanced before all new witnesses")
					}
				}
				want := "archon_combat"
				if phase == "archon_combat" {
					want = "fallen_cleared"
				}
				if i.Snapshot().State["phase"] != want {
					t.Fatalf("lost legitimately earned clears: %+v", i.Snapshot().State)
				}
			})
		}
	}
}
