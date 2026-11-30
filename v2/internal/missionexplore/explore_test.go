package missionexplore

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func domainAssumption(View, Action) Decision {
	return Decision{Disposition: Allowed, Reasons: []string{"synthetic domain input; client feasibility unproved"}}
}

func TestExplorerKeepsContinuousClosureStateAndExplicitRestore(t *testing.T) {
	definition := game.Definition{Activity: "closure-control", Source: `(function(ctx) {
        var ticks = 0;
        ctx.on("tick", function() { ticks++; ctx.state.ticks = ticks; });
    })`}
	model := Model{ID: "closure-control", Definition: definition, Evaluate: domainAssumption}
	initial, err := initialNode(t.Context(), model)
	if err != nil {
		t.Fatal(err)
	}
	tick := Action{ID: "tick", Kind: "event", Event: game.Event{Type: "tick"}}
	first, err := apply(t.Context(), model, initial, tick)
	if err != nil {
		t.Fatal(err)
	}
	second, err := apply(t.Context(), model, first, tick)
	if err != nil {
		t.Fatal(err)
	}
	if second.view.Snapshot.State["ticks"] != float64(2) {
		t.Fatal("ordinary edge silently restored the VM", second.view.Snapshot.State)
	}
	restored, err := apply(t.Context(), model, second, Action{ID: "restore", Kind: "reopen"})
	if err != nil {
		t.Fatal(err)
	}
	third, err := apply(t.Context(), model, restored, tick)
	if err != nil {
		t.Fatal(err)
	}
	if third.view.Snapshot.State["ticks"] != float64(1) {
		t.Fatal("explicit restore failed to reconstruct closure", third.view.Snapshot.State)
	}
}

func TestExplorerReceiptsDistinguishSameIDFromFreshSemanticDuplicate(t *testing.T) {
	definition := game.Definition{Activity: "receipt-control", Source: `(function(ctx) {
        ctx.on("tick", function() { ctx.state.ticks = (ctx.state.ticks || 0) + 1; });
    })`}
	model := Model{ID: "receipt-control", Definition: definition}
	start, err := initialNode(t.Context(), model)
	if err != nil {
		t.Fatal(err)
	}
	tick := Action{ID: "tick", Kind: "event", Event: game.Event{Type: "tick"}}
	first, err := apply(t.Context(), model, start, tick)
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := apply(t.Context(), model, first, Action{ID: "retransmit", DuplicateOf: "tick"})
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := apply(t.Context(), model, first, tick)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate.key != first.key || fresh.key == first.key ||
		duplicate.view.Snapshot.State["ticks"] != float64(1) || fresh.view.Snapshot.State["ticks"] != float64(2) {
		t.Fatal("same-ID and fresh-ID duplicates were conflated")
	}
	// Identical visible state with different durable receipts is deliberately
	// different even after the snapshot's small Seen cache is evicted.
	other := &node{store: first.store.copy(), view: copyJSON(first.view), last: copyJSON(first.last), history: copyJSON(first.history)}
	other.store.receipts["old-evicted-incident"] = true
	other.key, err = nodeKey(other)
	if err != nil {
		t.Fatal(err)
	}
	if other.key == first.key {
		t.Fatal("durable receipt history was discarded")
	}
}

func TestExplorerPreservesDeadlineClockAndOutboxAcrossReopen(t *testing.T) {
	definition := game.Definition{Activity: "timer-control", Source: `(function(ctx) {
        ctx.on("start", function(event) {
            ctx.state.deadline = event.now + 100;
            ctx.emit("encounter.activate", {id:"timer", deadlineUnixMilli:ctx.state.deadline});
        });
        ctx.on("expire", function(event) {
            if (event.now >= ctx.state.deadline) ctx.state.expired = true;
        });
    })`, Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"timer"}}}}
	model := Model{ID: "timer-control", Definition: definition}
	n, err := initialNode(t.Context(), model)
	if err != nil {
		t.Fatal(err)
	}
	start := Action{ID: "start", Kind: "event", Event: game.Event{Type: "start"}, Bind: map[string]string{"now": "$now"}}
	n, err = apply(t.Context(), model, n, start)
	if err != nil {
		t.Fatal(err)
	}
	command := n.view.Snapshot.Pending[0]
	if command.IssuedAtUnixMilli != n.view.NowUnixMilli || command.DeadlineUnixMilli != n.view.NowUnixMilli+100 {
		t.Fatal("clock or timer was rewritten", command)
	}
	for _, action := range []Action{
		{ID: "before", Kind: "advance", AdvanceMillis: 99},
		{ID: "restore", Kind: "reopen"},
		{ID: "early", Kind: "event", Event: game.Event{Type: "expire"}, Bind: map[string]string{"now": "$now"}},
	} {
		n, err = apply(t.Context(), model, n, action)
		if err != nil {
			t.Fatal(err)
		}
	}
	if n.view.Snapshot.State["expired"] == true || !reflect.DeepEqual(command, n.view.Snapshot.Pending[0]) {
		t.Fatal("reopen changed deadline or elapsed early")
	}
	for _, action := range []Action{
		{ID: "boundary", Kind: "advance", AdvanceMillis: 1},
		{ID: "due", Kind: "event", Event: game.Event{Type: "expire"}, Bind: map[string]string{"now": "$now"}},
		{ID: "deliver", Kind: "deliver"},
	} {
		n, err = apply(t.Context(), model, n, action)
		if err != nil {
			t.Fatal(err)
		}
	}
	if n.view.Snapshot.State["expired"] != true || !reflect.DeepEqual(command, n.view.Commands["encounter.activate/timer"]) {
		t.Fatal("timer boundary or original outbox deadline lost")
	}
}

func TestExplorerDoesNotCallBoundedOrUnknownFrontierDeadlocked(t *testing.T) {
	model := Model{ID: "unknown-control", ClosedActionSet: true, Definition: game.Definition{Activity: "unknown-control", Source: `(function(ctx) {})`},
		Goal: "complete", Terminal: func(View) bool { return false },
		Actions:  []Action{{ID: "unqualified-room", Kind: "event", Event: game.Event{Type: "room"}}},
		Evaluate: func(View, Action) Decision { return Decision{Disposition: Unknown} },
	}
	result, err := Explore(t.Context(), model, Limits{States: 10, Transitions: 10, Depth: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trapped) != 0 || result.Unresolved != 1 || result.CompleteModelGraph {
		t.Fatal(result)
	}
	model.Evaluate = domainAssumption
	result, err = Explore(t.Context(), model, Limits{States: 2, Transitions: 2, Depth: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trapped) != 0 || result.Unresolved == 0 || len(result.Frontiers) == 0 {
		t.Fatal(result)
	}
	result, err = Explore(t.Context(), model, Limits{States: 20, Transitions: 20, Depth: 10, ReplayDispatches: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.ReplayDispatches > 1 || result.Frontiers["replay_dispatches"] == 0 || len(result.Trapped) != 0 || result.Unresolved == 0 {
		t.Fatal("actual replay work exhaustion became a deadlock claim", result)
	}
}

func TestReverseReachabilityDistinguishesCyclesWithExitFromTrapsAndUnknowns(t *testing.T) {
	// 0 can choose 1's loop with a goal exit or 2's permanent trap. 4's loop
	// reaches only an unknown frontier. A cycle alone is therefore no verdict.
	nodes := []*node{
		{out: []int{1, 2}}, {out: []int{1, 3}}, {out: []int{2}}, {terminal: true},
		{out: []int{4, 5}}, {open: true},
	}
	goals, frontiers := reverseReachability(nodes)
	if !reflect.DeepEqual(goals, []bool{true, true, false, true, false, false}) ||
		!reflect.DeepEqual(frontiers, []bool{false, false, false, false, true, true}) {
		t.Fatal("cycle liveness classifier conflated exit, trap and unknown", goals, frontiers)
	}
}
