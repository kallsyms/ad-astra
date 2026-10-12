package game

import (
	"fmt"
	"testing"
)

func TestObjectParentReportsRetainExactIdentityAndInvalidateOnDrop(t *testing.T) {
	definition := Definition{Activity: "object-parent-test", Source: AuthoredStrikeScript(`(function(ctx) {
        ctx.on("initialize", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "room");
        });
        ctx.on("observe", function(event) {
            AuthoredStrikeCommon.observeObject(ctx.state, event);
        });
        ctx.on("reconnect", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
    })`)}
	runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "initialize", Type: "initialize"}); err != nil {
		t.Fatal(err)
	}
	for i, trial := range []struct {
		name     string
		fields   map[string]any
		parent   any
		selected any
	}{
		{name: "exact player parent", parent: "2000000011f35ec8", selected: true, fields: map[string]any{
			"hasParent": true, "parentCharacterKey": "2000000011f35ec8", "parentIsSelectedCharacter": true,
		}},
		{name: "sparse live observation retains parent", parent: "2000000011f35ec8", selected: true},
		{name: "explicit detach revokes selection", parent: "0000000000000000", selected: false, fields: map[string]any{
			"hasParent": false, "parentCharacterKey": "0000000000000000", "parentIsSelectedCharacter": false,
		}},
		{name: "different full character key", parent: "2000000011f35ec9", selected: false, fields: map[string]any{
			"hasParent": true, "parentCharacterKey": "2000000011f35ec9", "parentIsSelectedCharacter": false,
		}},
		{name: "replacement cannot inherit parent", fields: map[string]any{"generation": 3, "authorityGeneration": 3}},
		{name: "removed entity drops old parent", fields: map[string]any{"hasLiveEntity": false}},
	} {
		data := map[string]any{"name": "object", "scene": "room", "epoch": 1, "observationEpoch": 0,
			"sequence": i + 1, "generation": 2, "authorityGeneration": 2, "hasLiveEntity": true}
		for key, value := range trial.fields {
			data[key] = value
		}
		if err := runtime.Dispatch(t.Context(), Event{ID: fmt.Sprintf("observe/%d", i), Type: "observe", Data: data}); err != nil {
			t.Fatal(err)
		}
		objects := runtime.Snapshot().State["objects"].(map[string]any)
		object := objects["object"].(map[string]any)
		if object["parentCharacterKey"] != trial.parent || object["parentIsSelectedCharacter"] != trial.selected {
			t.Fatal(trial.name, object)
		}
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "reconnect", Type: "reconnect"}); err != nil {
		t.Fatal(err)
	}
	if objects := runtime.Snapshot().State["objects"].(map[string]any); len(objects) != 0 {
		t.Fatal("reconnect retained attachment reports", objects)
	}
}

func TestCarryAuthorizationRefreshesOnlyForNewLifetimeOrParent(t *testing.T) {
	definition := AuthoredStrikeDefinition(Definition{Activity: "carry-parent-test", Source: AuthoredStrikeScript(`(function(ctx) {
        ctx.on("initialize", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "room");
        });
        ctx.on("observe", function(event) { AuthoredStrikeCommon.observeCarry(ctx, event); });
        ctx.on("reconnect", function() {
            AuthoredStrikeCommon.restartObservations(ctx.state);
            AuthoredStrikeCommon.refreshCarryAuthorization(ctx);
        });
    })`)})
	runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "initialize", Type: "initialize"}); err != nil {
		t.Fatal(err)
	}
	// The full keys differ by one, despite rounding to the same JS Number.
	for i, trial := range []struct {
		name       string
		parent     string
		attached   bool
		generation int
		sequence   int
		revision   float64
		sparse     bool
	}{
		{"unattached", "0000000000000000", false, 1, 1, 1, false},
		{"pickup", "2000000011f35ec8", true, 1, 2, 2, false},
		{"sparse live report", "", false, 1, 3, 2, true},
		{"old drop", "0000000000000000", false, 1, 2, 2, false},
		{"drop", "0000000000000000", false, 1, 4, 3, false},
		{"repickup", "2000000011f35ec8", true, 1, 5, 4, false},
		{"other participant", "2000000011f35ec9", true, 1, 6, 5, false},
		{"replacement", "0000000000000000", false, 2, 1, 6, false},
	} {
		data := map[string]any{"name": "charge", "scene": "room", "epoch": 1, "observationEpoch": 0,
			"sequence": trial.sequence, "generation": trial.generation, "authorityGeneration": trial.generation,
			"hasLiveEntity": true}
		if !trial.sparse {
			data["hasParent"], data["parentCharacterKey"], data["parentIsSelectedCharacter"] = trial.attached, trial.parent, trial.parent == "2000000011f35ec8"
			if trial.attached {
				index := 5
				if trial.parent == "2000000011f35ec9" {
					index = 6
				}
				data["parentPlayerSensor"] = map[string]any{"registry": 0x4786c0e0, "family": 12, "index": index}
			}
		}
		if err := runtime.Dispatch(t.Context(), Event{ID: fmt.Sprintf("observe/%d", i), Type: "observe", Data: data}); err != nil {
			t.Fatal(err)
		}
		revisions := runtime.Snapshot().State["carryRevisions"].(map[string]any)
		if revisions["charge"] != trial.revision || len(runtime.Snapshot().Pending) != int(trial.revision) {
			t.Fatal(trial.name, "incorrect carry publication count", revisions, runtime.Snapshot().Pending)
		}
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "reconnect", Type: "reconnect"}); err != nil {
		t.Fatal(err)
	}
	state := runtime.Snapshot().State
	if len(state["objects"].(map[string]any)) != 0 || state["carryRevisions"].(map[string]any)["charge"] != float64(8) {
		t.Fatal("reconnect retained carry authorization or rewound acknowledgement ownership", state)
	}
}
