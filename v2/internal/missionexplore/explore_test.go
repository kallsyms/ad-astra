package missionexplore

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/missionconstraints"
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

// These fixtures deliberately start with domain stimuli. The preserved Shadow
// source/capture contract independently supplies the final door prerequisite;
// a script's acceptance of final-room is never promoted into physical passage.
func TestShadowExternalDoorCircularMutationCannotInventRoomEntry(t *testing.T) {
	definition := game.ShadowThiefDefinition()
	initial := authoredPrefix(t, definition, func(send func(string, map[string]any)) {
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "warrens"})
		for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
			send("strike.squad", map[string]any{"name": name, "authorityGeneration": 7, "generation": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
		actor := func(name string, sequence, vitality int) {
			send("strike.actor", map[string]any{"name": name, "sequence": sequence, "authorityGeneration": 7, "generation": 7, "bodyVitality": vitality, "retired": false})
		}
		kill := func(name string) {
			send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
		}
		actor("warrens-taniks", 1, 14)
		actor("warrens-taniks", 2, 6)
		send("strike.scene.ready", map[string]any{"id": "ketch"})
		actor("eye-taniks", 1, 14)
		actor("eye-taniks", 2, 6)
		for _, name := range []string{"sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"} {
			send("strike.squad", map[string]any{"name": name, "authorityGeneration": 7, "generation": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
		kill("walker")
		actor("walker", 1, 0)
		kill("chase-taniks")
		actor("chase-taniks", 1, 0)
	})
	constraint := constraintModel(t, "shadow-thief")
	var evidence string
	var finalContract missionconstraints.Action
	for _, action := range constraint.Actions {
		if action.ID == "shadow-thief:enter-final" {
			finalContract = action
			evidence = action.Evidence[len(action.Evidence)-1].Path
		}
	}
	if evidence == "" {
		t.Fatal("final-room source contract absent")
	}
	for _, test := range []struct {
		name         string
		mutant       bool
		omitEndpoint bool
	}{
		{"correct-upstream-release", false, false},
		{"mutant-release-only-after-final-entry", true, false},
		{"command-only-without-endpoint", false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			d := definition
			if test.mutant {
				anchor := `retireBoss(name, "chase-retreat");`
				if strings.Count(d.Source, anchor) != 1 {
					t.Fatal("Shadow gate mutation anchor changed")
				}
				d.Source = strings.Replace(d.Source, anchor, `ctx.state.retreats[name] = true;`, 1)
			}
			model := Model{ID: test.name, Goal: "enter earned final encounter under explicit recorded endpoint fixture", ClosedActionSet: true, Scope: "finite gate-command/recorded-endpoint/final-trigger fault control; initial combat/travel are synthetic domain assumptions; no whole-mission closure claim", Definition: d, Initial: initial,
				Actions: []Action{
					{ID: "deliver-release", Kind: "deliver", MaxUses: 1, Finite: true},
					{ID: "recorded-endpoint-ack", Kind: "observe", Observe: map[string]any{"gate.depot.endpoint-open": true}, Evidence: []string{evidence}, MaxUses: 1, Finite: true},
					{ID: "shadow-thief:enter-final", Kind: "event", Event: game.Event{Type: "strike.trigger", Data: map[string]any{"name": "final-room"}}, Bind: scopeBindings(), MaxUses: 1, Finite: true},
				},
				Terminal: func(view View) bool { return view.Snapshot.State["phase"] == "final" },
			}
			model.Evaluate = func(view View, action Action) Decision {
				_, retreatRelease := view.Commands["encounter.activate/chase-retreat"]
				_, finalRelease := view.Commands["encounter.activate/final"]
				releaseDelivered := retreatRelease || finalRelease
				if action.ID == "deliver-release" {
					return Decision{Disposition: Allowed}
				}
				if action.ID == "recorded-endpoint-ack" {
					if test.omitEndpoint {
						return Decision{Disposition: Blocked}
					}
					if !releaseDelivered {
						return Decision{Disposition: Blocked}
					}
					return Decision{Disposition: Allowed}
				}
				facts := RuntimeFacts(view)
				fixtureFact := func(key string, value any) {
					for _, source := range finalContract.Evidence {
						for _, supported := range source.Supports {
							if supported == key {
								facts[key] = missionconstraints.Fact{Value: value, Tier: source.Tier, Evidence: []string{source.Path}}
								return
							}
						}
					}
					t.Fatalf("fixture has no independently scoped evidence for %s", key)
				}
				// These three facts scope this finite fixture to the preserved Ketch
				// source and canonical40 controller. No other missing fact is filled.
				for _, key := range []string{"source.final-room.registered", "scene.source-owned", "gate.depot.single-controller", "gate.depot.alias-group-qualified"} {
					fixtureFact(key, true)
				}
				// The command→canonical40 relation is separately exercised by the
				// actual BAP Shadow depot/door tests. This domain cone models that
				// finite relation; it makes no new native publication claim.
				fixtureFact("gate.depot.published-open", releaseDelivered)
				if !test.omitEndpoint || !releaseDelivered {
					fixtureFact("gate.depot.endpoint-open", view.Observations["gate.depot.endpoint-open"] == true)
				}
				decision := constraint.Evaluate(action.ID, facts)
				return Decision{Disposition: Disposition(decision.Disposition)}
			}
			result, err := Explore(t.Context(), model, Limits{States: 30, Transitions: 60, Depth: 5})
			if err != nil {
				t.Fatal(err)
			}
			logExploration(t, result)
			switch test.name {
			case "correct-upstream-release":
				if result.Completion == nil {
					t.Fatal(result)
				}
			case "mutant-release-only-after-final-entry":
				if result.Completion != nil || len(result.Trapped) == 0 || !result.CompleteModelGraph {
					t.Fatal("circular door mutant not detected", result)
				}
				// Negative control: bypassing the independent door prerequisite
				// makes the same broken real script accept an impossible room event.
				// This is deliberately not a feasible completion witness.
				model.Evaluate = domainAssumption
				unconstrained, err := Explore(t.Context(), model, Limits{States: 30, Transitions: 60, Depth: 5})
				if err != nil || unconstrained.Completion == nil {
					t.Fatal("unconstrained room-injection negative did not expose false confidence", err, unconstrained)
				}
			case "command-only-without-endpoint":
				if result.Completion != nil || len(result.Trapped) != 0 || result.Unresolved == 0 {
					t.Fatal("missing endpoint was treated as proof", result)
				}
			}
		})
	}
}

func TestLastArrayActualRuntimeRecoveryFailureMutationIsDetected(t *testing.T) {
	for _, modern := range []bool{false, true} {
		t.Run(fmt.Sprintf("modern=%t", modern), func(t *testing.T) {
			definition := game.LastArrayDefinition()
			initial := authoredPrefix(t, definition, func(send func(string, map[string]any)) {
				send("activity.ready", nil)
				send("strike.scene.ready", map[string]any{"id": "skywatch"})
				send("strike.trigger", map[string]any{"name": "find_ghosts"})
				for _, serial := range []int{31, 32} {
					send("strike.pickup", map[string]any{"name": "ghost_pickup", "trusted": true, "target": uint32(0xda728072), "serial": serial, "mapBubble": 0})
				}
				death := map[string]any{"kind": "death", "solo": true}
				if modern {
					// Public Skywatch is an ordinary personal respawn. This explicit
					// false must still replenish the finite missing-pickup supply.
					death["checkpointWipe"] = false
				}
				send("combat.report", death)
			})
			// Disable only this mission's recovery handler, independently of its
			// scene guard and the shared cancelled-cohort recovery handler.
			anchor := `ctx.on("player.respawned", function(event) {
        event = event || {};`
			if strings.Count(definition.Source, anchor) != 1 {
				t.Fatal("recovery mutation anchor changed")
			}
			for _, mutant := range []bool{false, true} {
				t.Run(fmt.Sprintf("mutant=%t", mutant), func(t *testing.T) {
					d := definition
					if mutant {
						d.Source = strings.Replace(d.Source, anchor, anchor+"\n        return;", 1)
					}
					model := Model{ID: "last-array-respawn", Goal: "recover interrupted supply while retaining two earned pickups", ClosedActionSet: true, Scope: "finite personal-respawn recovery control in public Skywatch (no Darkness checkpoint); synthetic earned-prefix assumptions", Definition: d, Initial: initial, Evaluate: domainAssumption,
						Actions: []Action{{ID: "respawn", Kind: "event", Event: game.Event{Type: "player.respawned"}, Bind: scopeBindings(), MaxUses: 1, Finite: true}, {ID: "restore", Kind: "reopen", MaxUses: 1, Finite: true}, {ID: "repeat-respawn", DuplicateOf: "respawn"}},
						Terminal: func(view View) bool {
							return view.Snapshot.State["interrupted"] == false && view.Snapshot.State["recoveryInterrupted"] != true && view.Snapshot.State["recoveredGhosts"] == float64(2) && view.Snapshot.State["recoveryQuota"] == float64(1)
						},
					}
					result, err := Explore(t.Context(), model, Limits{States: 30, Transitions: 60, Depth: 5})
					if err != nil {
						t.Fatal(err)
					}
					logExploration(t, result)
					if mutant {
						if result.Completion != nil || len(result.Trapped) == 0 || !result.CompleteModelGraph {
							t.Fatal("recovery mutant escaped", result)
						}
					} else if result.Completion == nil || len(result.Trapped) != 0 {
						t.Fatal("ordinary respawn did not recover", result)
					}
				})
			}
		})
	}
}

func TestLastArrayBadProgressionOrderMutationFailsInvariant(t *testing.T) {
	definition := game.LastArrayDefinition()
	initial := authoredPrefix(t, definition, func(send func(string, map[string]any)) {
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "skywatch"})
	})
	anchor := `if (ctx.state.phase === "terminal" && event.name === "terminal") {`
	if strings.Count(definition.Source, anchor) != 1 {
		t.Fatal("progression mutation anchor changed")
	}
	for _, mutant := range []bool{false, true} {
		t.Run(fmt.Sprintf("mutant=%t", mutant), func(t *testing.T) {
			d := definition
			if mutant {
				d.Source = strings.Replace(d.Source, anchor, `if (event.name === "terminal") {`, 1)
			}
			model := Model{ID: "last-array-progression", Goal: "negative order control only", Definition: d, Initial: initial, Evaluate: domainAssumption, Terminal: func(View) bool { return false },
				Actions: []Action{{ID: "array", Kind: "event", Event: game.Event{Type: "strike.scene.ready", Data: map[string]any{"id": "array"}}, Bind: scopeBindings(), MaxUses: 1, Finite: true}, {ID: "terminal", Kind: "event", Event: game.Event{Type: "strike.interaction", Data: map[string]any{"name": "terminal"}}, Bind: scopeBindings(), MaxUses: 1, Finite: true}},
				Invariant: func(view View) error {
					if view.Snapshot.State["phase"] == "defense" && (view.Snapshot.State["recoveredGhosts"] != float64(3) || view.Snapshot.State["stationCleared"] != true) {
						return fmt.Errorf("defense started before pickups and station clearance")
					}
					return nil
				},
			}
			result, err := Explore(t.Context(), model, Limits{States: 20, Transitions: 30, Depth: 4})
			if err != nil {
				t.Fatal(err)
			}
			logExploration(t, result)
			if (len(result.InvariantFailures) > 0) != mutant {
				t.Fatal("progression control did not discriminate", result)
			}
		})
	}
}

func logExploration(t *testing.T, result Result) {
	t.Helper()
	t.Logf("%s: states=%d transitions=%d replay_dispatches=%d vm_opens=%d goals=%d trapped=%d unresolved=%d invariant_failures=%d complete_finite_model=%t", result.Model, result.States, result.Transitions, result.ReplayDispatches, result.VMOpens, result.TerminalStates, len(result.Trapped), result.Unresolved, len(result.InvariantFailures), result.CompleteModelGraph)
}

func authoredPrefix(t *testing.T, definition game.Definition, body func(func(string, map[string]any))) []game.Event {
	t.Helper()
	run, err := game.OpenDefinitionWithClock(t.Context(), "prefix", "guardian", definition, nil, func() time.Time { return time.UnixMilli(1700000000000) })
	if err != nil {
		t.Fatal(err)
	}
	var events []game.Event
	send := func(kind string, data map[string]any) {
		t.Helper()
		if data == nil {
			data = map[string]any{}
		}
		state := run.Snapshot().State
		for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": len(events) + 1} {
			if _, exists := data[key]; !exists {
				data[key] = value
			}
		}
		event := game.Event{ID: fmt.Sprintf("prefix/%d", len(events)+1), Type: kind, Data: data}
		if err := run.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}
	send("activity.created", nil)
	body(send)
	return events
}

func scopeBindings() map[string]string {
	return map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch", "sequence": "$sequence"}
}

func constraintModel(t *testing.T, activity string) missionconstraints.Model {
	t.Helper()
	models, err := missionconstraints.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, model := range models {
		if model.Activity == activity {
			return model
		}
	}
	t.Fatalf("no constraint model for %s", activity)
	return missionconstraints.Model{}
}
