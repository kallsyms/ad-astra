package game

import (
	"fmt"
	"testing"
)

func TestAuthoredStrikePassiveActorAvailabilityScopeAndSparseLife(t *testing.T) {
	definition := Definition{Activity: "passive-availability", Source: AuthoredStrikeScript(`(function(ctx) {
        ctx.on("initialize", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "arena");
            ctx.state.phase = "held";
            ctx.state.interrupted = true;
        });
        ctx.on("inspect", function(event) {
            ctx.state.proof = AuthoredStrikeCommon.unavailableActorRecovery(ctx.state,"boss",event.pending,event.legacy);
        });
        ctx.on("restart", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
        ctx.on("retry", function() { AuthoredStrikeCommon.retry(ctx.state); });
    })`)}
	runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := runtime.Dispatch(t.Context(), Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("initialize", nil)
	observe := func(generation, sequence int, body *int, retired bool) {
		t.Helper()
		data := map[string]any{"name": "boss", "scene": "arena", "epoch": 1, "observationEpoch": 0,
			"generation": generation, "authorityGeneration": generation, "sequence": sequence, "retired": retired}
		if body != nil {
			data["bodyVitality"] = *body
		}
		send("strike.actor.availability", data)
	}
	inspect := func(pending map[string]any) map[string]any {
		t.Helper()
		send("inspect", map[string]any{"pending": pending})
		proof, _ := runtime.Snapshot().State["proof"].(map[string]any)
		return proof
	}
	zero, damaged := 0, 9
	observe(1, 1, &damaged, false)
	observe(1, 2, &zero, false)
	observe(1, 3, nil, true)
	if proof := inspect(nil); proof["generation"] != float64(1) || proof["bodyVitality"] != float64(0) {
		t.Fatal("same-life sparse retirement lost received body", proof)
	}
	state := runtime.Snapshot().State
	if len(state["actors"].(map[string]any)) != 0 || state["phase"] != "held" ||
		state["stats"].(map[string]any)["kills"] != float64(0) || len(runtime.Snapshot().Pending) != 0 {
		t.Fatal("passive evidence changed gameplay", state)
	}
	observe(1, 4, nil, false)
	if proof := inspect(nil); proof != nil {
		t.Fatal("fresh living observation retained retirement", proof)
	}
	observe(2, 1, nil, true)
	if proof := inspect(nil); proof != nil {
		t.Fatal("new generation borrowed old body zero", proof)
	}
	observe(2, 2, &zero, true)
	if proof := inspect(map[string]any{"generation": 1, "epoch": 1, "issued": true}); proof["generation"] != float64(2) {
		t.Fatal("old issued request blocked independently published newer life", proof)
	}
	if proof := inspect(map[string]any{"generation": 2, "epoch": 1, "issued": true}); proof != nil {
		t.Fatal("same-generation issued request repeated", proof)
	}
	observe(1, 900, &damaged, false)
	for _, data := range []map[string]any{
		{"scene": "foreign", "epoch": 1, "observationEpoch": 0},
		{"scene": "arena", "epoch": 2, "observationEpoch": 0},
		{"scene": "arena", "epoch": 1, "observationEpoch": 1},
	} {
		data["name"], data["generation"], data["authorityGeneration"] = "boss", 3, 3
		data["sequence"], data["retired"], data["bodyVitality"] = 1, false, 9
		send("strike.actor.availability", data)
	}
	if proof := inspect(nil); proof["generation"] != float64(2) {
		t.Fatal("old life or foreign scope replaced current proof", proof)
	}
	send("restart", nil)
	if proof := inspect(nil); proof != nil {
		t.Fatal("observation reset retained unconsumed passive proof", proof)
	}
}

func TestAuthoredStrikePassiveActorAvailabilityPreservesQualifiedLegacyJournal(t *testing.T) {
	definition := Definition{Activity: "legacy-availability", Source: AuthoredStrikeScript(`(function(ctx) {
        ctx.on("initialize", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state,"arena");
            // Existing qualified journal shape, not a newly trusted getter.
            ctx.state.actors.boss = {generation:1,authorityGeneration:1,sequence:8,retired:true,bodyVitality:0};
        });
        ctx.on("inspect", function(event) {
            ctx.state.proof = AuthoredStrikeCommon.unavailableActorRecovery(ctx.state,"boss",null,event.legacy);
        });
    })`)}
	runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	for index, event := range []Event{
		{Type: "initialize"},
		{Type: "inspect", Data: map[string]any{}},
		{Type: "inspect", Data: map[string]any{"legacy": map[string]any{"generation": 1, "sequence": 8, "epoch": 1}}},
		{Type: "strike.actor.availability", Data: map[string]any{"name": "boss", "scene": "arena", "epoch": 1,
			"observationEpoch": 0, "generation": 2, "authorityGeneration": 2, "sequence": 1, "retired": false, "bodyVitality": 9}},
		{Type: "inspect", Data: map[string]any{"legacy": map[string]any{"generation": 1, "sequence": 8, "epoch": 1}}},
	} {
		event.ID = fmt.Sprint(index)
		if err := runtime.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		proof := runtime.Snapshot().State["proof"]
		if index == 1 && proof != nil || index == 2 && proof == nil || index == 4 && proof != nil {
			t.Fatal("legacy qualification or newer living precedence changed", index, proof)
		}
	}
}
