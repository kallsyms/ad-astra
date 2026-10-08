package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotaBoomerPairRetainsItsFollowupAcrossReconnect(t *testing.T) {
	for _, hard := range []bool{false, true} {
		t.Run(fmt.Sprint("hard=", hard), func(t *testing.T) { testCrotaBoomerFollowup(t, hard) })
	}
}

func testCrotaBoomerFollowup(t *testing.T, hard bool) {
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(t.Context(), "boomer-followup", "owner", game.CrotasEndDefinition(hard), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	const start int64 = 1700000200000
	advanceCrotasTestToFinale(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint("boomers/", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	now := start + 201000
	send("raid.finale.gather", map[string]any{"epoch": 6, "sequence": 1, "count": 1, "all": true, "atUnixMilli": now})
	now += 8000
	elapsed := func() {
		state := g.Snapshot().State["crota"].(map[string]any)
		send("raid.finale.elapsed", map[string]any{"epoch": 6, "revision": state["revision"], "atUnixMilli": now})
	}
	elapsed()
	commandCount := func(name string) int {
		n := 0
		for _, c := range g.Snapshot().Pending {
			if c.Objective == name {
				n++
			}
		}
		return n
	}
	wantGatekeepers := 0
	if hard {
		wantGatekeepers = 1
	}
	if commandCount("finale-spawn-37") != wantGatekeepers {
		t.Fatal("Swordbearer gatekeeper difficulty policy")
	}
	report := func(index, sequence, generation, authority, quota, consumed int) {
		send("raid.finale.squad", map[string]any{"epoch": 6, "index": index, "sequence": sequence,
			"authorityGeneration": authority, "generation": generation, "quota": []int{quota},
			"consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": quota - consumed, "atUnixMilli": now})
	}
	spawns := func() int {
		n := 0
		for _, c := range g.Snapshot().Pending {
			if c.Objective == "finale-spawn-32" {
				n++
			}
		}
		return n
	}
	report(11, 1, 1, 1, 1, 0)
	report(11, 2, 1, 1, 1, 1)
	report(11, 3, 1, 1, 1, 1)
	if commandCount("finale-clear-37") != wantGatekeepers {
		t.Fatal("Swordbearer death did not retire exactly its gatekeeper")
	}
	report(19, 1, 1, 1, 2, 0)
	report(19, 2, 1, 1, 2, 1)
	report(19, 3, 0, 1, 2, 2)
	if spawns() != 0 {
		t.Fatal("partial pair or old generation spawned a Knight")
	}
	report(19, 3, 1, 1, 2, 2)
	report(19, 4, 1, 1, 2, 2)
	if spawns() != 1 {
		t.Fatal("cleared pair did not produce exactly one Knight")
	}
	send("raid.observation.restarted", map[string]any{"atUnixMilli": now})
	g = open()
	report(20, 1, 1, 1, 2, 0)
	report(20, 2, 1, 1, 2, 2)
	if commandCount("finale-spawn-31") != 1 {
		t.Fatal("opposite tower lost its independent follow-up")
	}
	if spawns() != 1 {
		t.Fatal("reconnect or opposite pair replaced the right-side follow-up")
	}
	// Completion of the previous Knight permits a later Boomer cohort to
	// produce another; publication/reconnect cannot permanently exhaust it.
	report(32, 1, 1, 1, 1, 0)
	report(32, 2, 1, 1, 1, 1)
	now += 30000
	elapsed()
	report(19, 1, 2, 2, 2, 0)
	report(19, 2, 2, 2, 2, 2)
	if spawns() != 2 {
		t.Fatal("later pair could not replenish the defeated Knight")
	}
	now += 30000
	elapsed()
	if commandCount("finale-spawn-11") != 2 || commandCount("finale-spawn-37") != 2*wantGatekeepers {
		t.Fatal("Gatekeeper retirement blocked the next Swordbearer cycle")
	}
}
