package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasQuotaDepletionRequiresCurrentCohort(t *testing.T) {
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(t.Context(), "quota", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
		send(kind, nil)
	}
	waves := func() int {
		n := 0
		for _, command := range g.Snapshot().Pending {
			if command.Objective == "abyss-thrall-0" {
				n++
			}
		}
		return n
	}
	report := func(sequence, authority int, generation, members *int, consumed []int) {
		t.Helper()
		data := map[string]any{"group": 0, "sequence": sequence, "authorityGeneration": authority, "quota": []int{5, 1}}
		if generation != nil {
			data["generation"] = *generation
		}
		if members != nil {
			data["referenceMatchedMemberCount"] = *members
		}
		if consumed != nil {
			data["consumedByTemplate"] = consumed
		}
		send("raid.abyss.squad", data)
	}
	one, two, three, zero, six := 1, 2, 3, 0, 6
	report(1, 1, &one, &six, []int{0, 0})
	// Simulation becoming empty is insufficient, even with previous presence.
	report(2, 1, nil, &zero, nil)
	report(3, 1, nil, nil, []int{5, 0})
	g = open()
	if waves() != 1 {
		t.Fatal("empty population or partial quota replenished cohort")
	}
	// Sparse consumption of the remaining template completes the same cohort.
	report(4, 1, nil, nil, []int{5, 1})
	report(5, 1, nil, &zero, []int{5, 1})
	if waves() != 2 {
		t.Fatal("depleted cohort failed or published twice")
	}
	// The replacement cannot borrow the previous generation's quota or acknowledgment.
	report(6, 2, &one, &six, []int{5, 1})
	report(7, 2, nil, &zero, []int{5, 1})
	if waves() != 2 {
		t.Fatal("old or unacknowledged generation completed replacement")
	}
	// Failed placements exhaust native quota without a positive filtered
	// member count. They finish the cohort without awarding any combat kills.
	report(8, 2, &two, &zero, []int{5, 1})
	report(9, 2, nil, nil, []int{5, 1})
	if waves() != 3 {
		t.Fatal("acknowledged exhausted cohort failed or repeated")
	}
	// A sparse acknowledgment alone cannot reuse the prior generation's quota.
	report(10, 3, &three, nil, nil)
	g = open()
	if waves() != 3 {
		t.Fatal("new generation inherited consumed quota")
	}
	// Filtered membership can remain nonzero independently of the template
	// quota. Completion follows quota exhaustion rather than that count.
	report(11, 3, nil, &six, []int{5, 1})
	if waves() != 4 {
		t.Fatal("filtered reference count incorrectly blocked quota exhaustion")
	}
	stats := g.Snapshot().State["stats"].(map[string]any)
	if stats["kills"] != float64(0) {
		t.Fatal("quota exhaustion awarded combat kill credit", stats)
	}
}
