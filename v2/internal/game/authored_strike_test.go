package game

import (
	"fmt"
	"testing"
)

func TestAuthoredStrikeSeparatesRetirementFromCurrentBossDeath(t *testing.T) {
	for _, trial := range []struct {
		name   string
		events []map[string]any
		dead   bool
	}{
		{name: "delayed introduction kill cannot finish healthy final", events: []map[string]any{
			{"kind": "kill"}, {"generation": 2, "bodyVitality": 15, "retired": false},
		}},
		{name: "old generation zero cannot finish final", events: []map[string]any{
			{"kind": "kill"}, {"generation": 1, "bodyVitality": 0, "retired": false},
		}},
		{name: "cleanup zero is not death", events: []map[string]any{
			{"generation": 2, "bodyVitality": 10, "retired": false}, {"kind": "kill"},
			{"bodyVitality": 0, "retired": true},
		}},
		{name: "zero alone never rewards", events: []map[string]any{
			{"generation": 2, "bodyVitality": 10, "retired": false}, {"bodyVitality": 0, "retired": false},
		}},
		{name: "terminal incident then matching bound zero", dead: true, events: []map[string]any{
			{"generation": 2, "bodyVitality": 10, "retired": false}, {"kind": "kill"}, {"bodyVitality": 0, "retired": false},
		}},
		{name: "matching bound zero then terminal incident", dead: true, events: []map[string]any{
			{"generation": 2, "bodyVitality": 10, "retired": false}, {"bodyVitality": 0, "retired": false}, {"kind": "kill"},
		}},
		{name: "one-shot without intermediate vitality", dead: true, events: []map[string]any{
			{"generation": 2, "bodyVitality": 15, "retired": false}, {"kind": "kill"}, {"bodyVitality": 0, "retired": false},
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			definition := Definition{Activity: "witness-test", Source: AuthoredStrikeScript(`(function(ctx) {
                ctx.on("initialize", function() {
                    AuthoredStrikeCommon.initialize(ctx.state);
                    AuthoredStrikeCommon.enterScene(ctx.state, "arena");
                });
                ctx.on("observe", function(event) {
                    if (event.kind === "kill") AuthoredStrikeCommon.observeKill(ctx.state, event);
                    else AuthoredStrikeCommon.observeActor(ctx.state, event);
                    ctx.state.dead = AuthoredStrikeCommon.actorDead(ctx.state, "boss");
                });
            })`)}
			runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), Event{ID: "initialize", Type: "initialize"}); err != nil {
				t.Fatal(err)
			}
			for i, data := range trial.events {
				data["name"], data["scene"], data["epoch"], data["observationEpoch"] = "boss", "arena", 1, 0
				data["authorityGeneration"], data["sequence"] = 2, i+1
				data["requiresDeathWitness"], data["killed"] = true, true
				if err := runtime.Dispatch(t.Context(), Event{ID: fmt.Sprintf("event/%d", i), Type: "observe", Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			if got := runtime.Snapshot().State["dead"]; got != trial.dead {
				t.Fatalf("dead=%v, want %v", got, trial.dead)
			}
		})
	}
}

func TestAuthoredStrikeObjectWitnessesRemainScopedToTheirArming(t *testing.T) {
	definition := Definition{Activity: "object-witness-test", Source: AuthoredStrikeScript(`(function(ctx) {
        ctx.on("initialize", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "room");
        });
        ctx.on("observe", function(event) {
            var object = AuthoredStrikeCommon.observeObject(ctx.state, event);
            ctx.state.accepted = object !== null;
            ctx.state.deposited = !!(object && object.interactionAccepted);
            ctx.state.destroyed = !!(object && object.boundDead);
        });
        ctx.on("reconnect", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
        ctx.on("retry", function() { AuthoredStrikeCommon.retry(ctx.state); });
    })`)}
	runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "initialize", Type: "initialize"}); err != nil {
		t.Fatal(err)
	}
	trials := []struct {
		name      string
		fields    map[string]any
		accepted  bool
		deposited bool
		destroyed bool
	}{
		{name: "unreported state is not a deposit", accepted: true},
		{name: "old revision cannot deposit", accepted: true, fields: map[string]any{"interactionActive": true, "interactionRevision": 6}},
		{name: "current revision deposits", accepted: true, deposited: true, fields: map[string]any{"interactionActive": true, "interactionRevision": 7}},
		{name: "sparse state retains same-arm acceptance", accepted: true, deposited: true},
		{name: "new arm drops old acceptance even without a component value", accepted: true, fields: map[string]any{"authorityInteractionRevision": 8}},
		{name: "delayed component cannot satisfy new arm", accepted: true, fields: map[string]any{"authorityInteractionRevision": 8, "interactionActive": true, "interactionRevision": 7}},
		{name: "authority echo is not player interaction", accepted: true, fields: map[string]any{"authorityInteractionActive": true, "interactionActive": true, "interactionRevision": 7}},
		{name: "disappearance alone is not destruction", accepted: true, fields: map[string]any{"hasLiveEntity": false}},
		{name: "bound death works without an intermediate health sample", accepted: true, destroyed: true, fields: map[string]any{"hasLiveEntity": false, "boundDead": true}},
		{name: "duplicate sequence cannot repeat death", fields: map[string]any{"sequence": 9, "hasLiveEntity": false, "boundDead": true}},
		{name: "older sequence rejected", fields: map[string]any{"sequence": 2, "interactionActive": true, "interactionRevision": 7}},
		{name: "old entity generation rejected", fields: map[string]any{"generation": 1, "boundDead": true}},
		{name: "old scene epoch rejected", fields: map[string]any{"epoch": 0, "boundDead": true}},
		{name: "old connection epoch rejected", fields: map[string]any{"observationEpoch": 1, "boundDead": true}},
		{name: "new generation cannot inherit deposit", accepted: true, fields: map[string]any{"generation": 3, "authorityGeneration": 3}},
	}
	for i, trial := range trials {
		data := map[string]any{"name": "mechanism", "scene": "room", "epoch": 1, "observationEpoch": 0,
			"generation": 2, "authorityGeneration": 2, "sequence": i + 1, "hasLiveEntity": true,
			"authorityInteractionRevision": 7, "authorityInteractionActive": false}
		for key, value := range trial.fields {
			data[key] = value
		}
		if err := runtime.Dispatch(t.Context(), Event{ID: fmt.Sprintf("object/%d", i), Type: "observe", Data: data}); err != nil {
			t.Fatal(trial.name, err)
		}
		state := runtime.Snapshot().State
		if state["accepted"] != trial.accepted || state["deposited"] != trial.deposited || state["destroyed"] != trial.destroyed {
			t.Fatalf("%s: accepted=%v deposited=%v destroyed=%v", trial.name, state["accepted"], state["deposited"], state["destroyed"])
		}
	}
	for _, event := range []string{"reconnect", "retry"} {
		if err := runtime.Dispatch(t.Context(), Event{ID: event, Type: event}); err != nil {
			t.Fatal(err)
		}
		if objects, ok := runtime.Snapshot().State["objects"].(map[string]any); !ok || len(objects) != 0 {
			t.Fatalf("%s retained native witnesses: %v", event, runtime.Snapshot().State["objects"])
		}
	}
}
