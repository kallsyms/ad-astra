package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasUnconsumedQuotaCannotAdvanceEncounters(t *testing.T) {
	for _, encounter := range []struct {
		name, event, command string
		bridge, defense      bool
		group                any
	}{
		{"maze", "raid.abyss.squad", "abyss-thrall-0", false, false, 0},
		{"defense", "raid.abyss.defense-squad", "abyss-defense-thrall", false, true, "thrall"},
		{"swordbearer", "raid.bridge.swordbearer", "bridge-gatekeeper", true, false, nil},
		{"gatekeeper", "raid.bridge.gatekeeper", "bridge-gatekeeper-cleared", true, false, nil},
	} {
		t.Run(encounter.name, func(t *testing.T) {
			store := &definitionStore{}
			open := func() *game.Instance {
				g, err := game.OpenDefinition(t.Context(), "population", "owner", game.CrotasEndDefinition(false), store)
				if err != nil {
					t.Fatal(err)
				}
				return g
			}
			g := open()
			send := func(id, kind string, data map[string]any) {
				t.Helper()
				if err := g.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			const start int64 = 1700000200000
			if encounter.bridge {
				advanceCrotasTestToBridge(t, g, start)
				send("near-plate", "raid.bridge.plate", map[string]any{
					"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start,
				})
				if encounter.name == "gatekeeper" {
					send("swordbearer-present", "raid.bridge.swordbearer", map[string]any{
						"epoch": 3, "sequence": 1, "authorityGeneration": 1, "generation": 1,
						"quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 1,
					})
					send("swordbearer-defeated", "raid.bridge.swordbearer", map[string]any{
						"epoch": 3, "sequence": 2, "authorityGeneration": 1, "generation": 1,
						"quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0,
					})
				}
			} else {
				for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
					send(kind, kind, nil)
				}
				if encounter.defense {
					send("exit-plate", "raid.abyss.plate", map[string]any{"atUnixMilli": start})
				}
			}
			count := func() int {
				n := 0
				for _, command := range g.Snapshot().Pending {
					if command.Objective == encounter.command {
						n++
					}
				}
				return n
			}
			initial := count()
			report := func(sequence, consumed int, members any) {
				data := map[string]any{"sequence": sequence, "authorityGeneration": 1, "generation": 1,
					"quota": []int{1}, "consumedByTemplate": []int{consumed}, "epoch": g.Snapshot().State["sceneEpoch"], "group": encounter.group}
				if members != nil {
					data["referenceMatchedMemberCount"] = members
				}
				send(fmt.Sprint(sequence), encounter.event, data)
			}
			report(1, 0, 1)
			report(2, 0, 0) // A filtered zero does not exhaust the cohort.
			g = open()
			report(3, 0, nil) // Sparse feedback must not create quota consumption.
			if count() != initial {
				t.Fatal("unconsumed quota earned completion or a replacement spawn")
			}
			report(4, 0, 1)
			report(5, 1, nil) // Native exhaustion does not require a filtered zero.
			report(6, 1, 0)
			if count() != initial+1 {
				t.Fatal("quota exhaustion must publish exactly once")
			}
		})
	}
}
