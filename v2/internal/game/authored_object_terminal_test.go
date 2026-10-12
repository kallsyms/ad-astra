package game

import (
	"fmt"
	"maps"
	"testing"
)

func TestAuthoredObjectTerminalSerialRemainsSeparateAndScoped(t *testing.T) {
	definition := Definition{Activity: "object-terminal-test", Source: AuthoredStrikeScript(`(function(ctx) {
        ctx.on("initialize", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "room");
            ctx.state.acceptedCount = 0;
        });
        ctx.on("terminal", function(event) {
            ctx.state.accepted = !!AuthoredStrikeCommon.observeObjectDestruction(ctx.state, event);
            if (ctx.state.accepted) ctx.state.acceptedCount++;
        });
        ctx.on("block", function(event) { ctx.state[event.flag] = event.value; });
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
	base := map[string]any{"name": "device", "scene": "room", "epoch": 1, "observationEpoch": 0,
		"destroyed": true, "authorityGeneration": 1, "objectToken": uint32(0xc20dd425), "terminalSerial": 148613735}
	serial := 0
	dispatch := func(data map[string]any, want bool) {
		t.Helper()
		serial++
		if err := runtime.Dispatch(t.Context(), Event{ID: fmt.Sprintf("terminal/%d", serial), Type: "terminal", Data: data}); err != nil {
			t.Fatal(err)
		}
		if state := runtime.Snapshot().State; state["accepted"] != want {
			t.Fatal("terminal scope mismatch", data, state)
		}
	}
	for _, scenario := range []struct {
		name, field string
		value       any
	}{
		{"foreign scene", "scene", "other"},
		{"old scene epoch", "epoch", 0},
		{"future scene epoch", "epoch", 2},
		{"foreign observation", "observationEpoch", 1},
		{"no destruction", "destroyed", false},
		{"zero authority", "authorityGeneration", 0},
		{"fractional authority", "authorityGeneration", 1.5},
		{"authority outside signed schema", "authorityGeneration", float64(2147483648)},
		{"zero serial", "terminalSerial", 0},
		{"fractional serial", "terminalSerial", 1.5},
		{"serial overflow", "terminalSerial", float64(4294967296)},
		{"missing serial", "terminalSerial", nil},
		{"zero token", "objectToken", 0},
		{"empty token", "objectToken", uint32(0x811c9dc5)},
		{"token overflow", "objectToken", float64(4294967296)},
	} {
		data := maps.Clone(base)
		data[scenario.field] = scenario.value
		dispatch(data, false)
		if len(runtime.Snapshot().State["objects"].(map[string]any)) != 0 {
			t.Fatal("rejected terminal created object evidence", scenario.name)
		}
	}
	for _, flag := range []string{"interrupted", "completed"} {
		if err := runtime.Dispatch(t.Context(), Event{ID: "set-" + flag, Type: "block", Data: map[string]any{"flag": flag, "value": true}}); err != nil {
			t.Fatal(err)
		}
		dispatch(maps.Clone(base), false)
		if err := runtime.Dispatch(t.Context(), Event{ID: "clear-" + flag, Type: "block", Data: map[string]any{"flag": flag, "value": false}}); err != nil {
			t.Fatal(err)
		}
	}
	dispatch(maps.Clone(base), true)
	data := maps.Clone(base)
	data["terminalSerial"] = 148613736
	dispatch(data, false)
	object := runtime.Snapshot().State["objects"].(map[string]any)["device"].(map[string]any)
	if object["terminalSerial"] != float64(148613735) || object["sequence"] != nil || object["generation"] != nil || object["boundDead"] != nil {
		t.Fatal("duplicate terminal replaced its first serial or invented getter evidence", object)
	}
	// A current authority replacement gets a separate record; there is no
	// claim that C12 itself carries a native allocation generation.
	data = maps.Clone(base)
	data["authorityGeneration"] = 2
	dispatch(data, true)
	for _, kind := range []string{"reconnect", "retry"} {
		if err := runtime.Dispatch(t.Context(), Event{ID: kind, Type: kind}); err != nil {
			t.Fatal(err)
		}
		state := runtime.Snapshot().State
		if len(state["objects"].(map[string]any)) != 0 {
			t.Fatal("lifetime replacement retained object terminal", kind)
		}
		dispatch(maps.Clone(base), false)
		data = maps.Clone(base)
		data["epoch"], data["observationEpoch"] = state["sceneEpoch"], state["observationEpoch"]
		dispatch(data, true)
	}
}
