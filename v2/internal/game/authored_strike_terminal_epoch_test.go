package game

import (
	"fmt"
	"testing"
)

func TestAuthoredStrikeObservationRestartDropsTerminalProof(t *testing.T) {
	definition := Definition{Activity: "terminal-epoch-test", Source: AuthoredStrikeScript(`(function(ctx) {
        ctx.on("activity.created", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "arena");
            ctx.state.phase = "boss";
            ctx.state.earnedGate = true;
        });
        ctx.on("observe", function(event) {
            if (event.kind === "kill") AuthoredStrikeCommon.observeKill(ctx.state, event);
            else AuthoredStrikeCommon.observeActor(ctx.state, event);
            ctx.state.dead = AuthoredStrikeCommon.actorDead(ctx.state, "boss");
        });
        ctx.on("reconnect", function() {
            AuthoredStrikeCommon.restartObservations(ctx.state);
        });
    })`)}
	runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	serial := 0
	observe := func(data map[string]any) {
		t.Helper()
		serial++
		state := runtime.Snapshot().State
		data["scene"], data["epoch"] = state["scene"], state["sceneEpoch"]
		if _, present := data["observationEpoch"]; !present {
			data["observationEpoch"] = state["observationEpoch"]
		}
		data["name"], data["authorityGeneration"] = "boss", 4
		if err := runtime.Dispatch(t.Context(), Event{ID: fmt.Sprint(serial), Type: "observe", Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	wantDead := func(want bool) {
		t.Helper()
		if got := runtime.Snapshot().State["dead"]; got != want {
			t.Fatalf("death predicate=%v, want %v", got, want)
		}
	}

	observe(map[string]any{"sequence": 8, "generation": 4, "bodyVitality": 14, "retired": false})
	observe(map[string]any{"kind": "kill", "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "currentLifetimeSequence": 8, "terminalSerial": 42})
	wantDead(false)
	actor := runtime.Snapshot().State["actors"].(map[string]any)["boss"].(map[string]any)
	if actor["killTerminalSequence"] != float64(8) {
		t.Fatal("current terminal proof was not established before the observation restart", actor)
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "reconnect", Type: "reconnect"}); err != nil {
		t.Fatal(err)
	}
	state := runtime.Snapshot().State
	if state["observationEpoch"] != float64(1) || state["phase"] != "boss" || state["earnedGate"] != true {
		t.Fatal("observation restart changed the earned mission phase", state)
	}
	actor = state["actors"].(map[string]any)["boss"].(map[string]any)
	if actor["killReported"] != nil || actor["requiresDeathWitness"] != nil || actor["allowsRetiredDeathWitness"] != nil || actor["killTerminalSequence"] != nil {
		t.Fatal("previous-epoch terminal proof survived observation restart", actor)
	}

	// A delayed old-epoch incident cannot restore the cleared terminal proof.
	observe(map[string]any{"kind": "kill", "killed": true, "requiresDeathWitness": true, "observationEpoch": 0})
	// The allocation can survive reconnection, but a fresh bound zero still
	// needs an independently admitted terminal incident in this epoch.
	observe(map[string]any{"sequence": 1, "generation": 4, "bodyVitality": 0, "retired": false})
	wantDead(false)
	observe(map[string]any{"kind": "kill", "killed": true, "requiresDeathWitness": true})
	wantDead(true)
}
