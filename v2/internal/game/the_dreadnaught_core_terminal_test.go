package game

import (
	"fmt"
	"testing"
)

// The protocol fixture in bap supplies the genuine typed terminal/removal.
// These cases test the separate mission attribution policy, without treating
// bare object absence or a generic terminal as independently sufficient.
func TestTheDreadnaughtCoreTerminalRequiresUniqueLiveScanThenNewerRemoval(t *testing.T) {
	for _, scenario := range []string{
		"ordered", "absence only", "terminal only", "unrelated terminal", "ambiguous cores",
		"removal before terminal", "duplicate sequence", "wrong generation", "other core first",
		"new live first", "old epoch", "old observation", "replacement join", "replayed serial", "restart", "unscanned",
		"expired freshness", "time before terminal",
	} {
		t.Run(scenario, func(t *testing.T) {
			trial := newDreadnaughtTrial(t)
			trial.send("strike.scene.ready", map[string]any{"id": "cores"})
			trial.object("passage", true, false, 1)
			if scenario != "unscanned" {
				trial.scan("passage", nil)
			}
			if scenario == "ambiguous cores" {
				trial.object("wall", true, false, 1)
				trial.scan("wall", nil)
			}
			terminal := func(qualified bool, values map[string]any) {
				data := map[string]any{"serial": "147523ef", "qualified": qualified,
					"generations": map[string]int{"breech": 1, "passage": 1, "wall": 1}, "resourceJoin": "0000000000000003",
					"atUnixMilli": 1000, "expiresAtUnixMilli": 6000}
				for key, value := range values {
					data[key] = value
				}
				state := trial.runtime.Snapshot().State
				data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
				for key, value := range values {
					data[key] = value
				}
				// Production uses the stable typed producer occurrence ID. The
				// normal durable EventSeen authority, not a growing JS set,
				// prevents a replay from acquiring a new eligibility decision.
				if err := trial.runtime.Dispatch(t.Context(), Event{ID: fmt.Sprint("terminal/", data["serial"]), Type: "the-dreadnaught.core-terminal", Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			observation := func(name string, live bool, generation int, values map[string]any) {
				trial.object(name, live, false, generation)
				state := trial.runtime.Snapshot().State
				object := state["objects"].(map[string]any)[name].(map[string]any)
				data := map[string]any{"name": name, "generation": generation, "sequence": object["sequence"],
					"removed": !live, "resourceJoin": "0000000000000003", "atUnixMilli": 1001}
				for key, value := range values {
					data[key] = value
				}
				trial.send("the-dreadnaught.core-observation", data)
			}
			if scenario == "removal before terminal" {
				observation("passage", false, 1, nil)
			}
			if scenario != "absence only" {
				values := map[string]any{}
				if scenario == "old epoch" {
					values["epoch"] = 0
				}
				if scenario == "old observation" {
					values["observationEpoch"] = 99
				}
				terminal(scenario != "unrelated terminal", values)
			}
			if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["passage"] == true {
				t.Fatal("terminal alone credited destruction")
			}
			switch scenario {
			case "other core first":
				observation("wall", true, 1, nil)
			case "new live first":
				observation("passage", true, 1, nil)
			case "replayed serial":
				observation("wall", true, 1, nil)
				terminal(true, nil) // An already observed serial cannot re-arm eligibility.
			case "restart":
				trial.send("strike.observation.restarted", nil)
				trial.send("strike.scene.ready", map[string]any{"id": "cores"})
			}
			if scenario != "terminal only" {
				values := map[string]any{}
				generation := 1
				if scenario == "wrong generation" {
					generation = 2
				}
				if scenario == "replacement join" {
					values["resourceJoin"] = "0000000000000004"
				}
				if scenario == "expired freshness" {
					values["atUnixMilli"] = 6001
				}
				if scenario == "time before terminal" {
					values["atUnixMilli"] = 999
				}
				if scenario == "duplicate sequence" {
					pending := trial.runtime.Snapshot().State["pendingCoreTerminal"].(map[string]any)
					values["sequence"] = pending["sequence"]
				}
				observation("passage", false, generation, values)
			}
			state := trial.runtime.Snapshot().State
			if got := state["coreDead"].(map[string]any)["passage"] == true; got != (scenario == "ordered") {
				t.Fatal("correlation scope differs", scenario, state)
			}
			if state["phase"] != "cores" || state["completed"] == true || state["stats"].(map[string]any)["kills"] != float64(0) {
				t.Fatal("one core invented mission completion or combat statistics", state)
			}
			before := len(trial.runtime.Snapshot().Pending)
			terminal(true, nil)
			observation("passage", false, 1, nil)
			if scenario == "ordered" && len(trial.runtime.Snapshot().Pending) != before {
				t.Fatal("repeated serial/removal duplicated core withdrawal")
			}
		})
	}
}
