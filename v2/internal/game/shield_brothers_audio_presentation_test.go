package game_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShieldBrothersAudioIntentSurvivesReopenAndOwnedCheckpointRetry(t *testing.T) {
	store := &definitionStore{}
	definition := game.ShieldBrothersDefinition()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, values map[string]any) {
		t.Helper()
		serial++
		data := map[string]any{}
		for key, value := range values {
			data[key] = value
		}
		state := runtime.Snapshot().State
		for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
			if _, exists := data[key]; !exists {
				data[key] = state[field]
			}
		}
		data["sequence"] = serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	cues := func() []game.Command {
		var result []game.Command
		for _, command := range runtime.Snapshot().Pending {
			if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "presentation/") {
				result = append(result, command)
			}
		}
		return result
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hold"})
	for _, command := range cues() {
		if command.Objective == "presentation/tank" {
			t.Fatal("Hold admission spoke tank reveal before the authored volume")
		}
	}
	send("strike.trigger", map[string]any{"name": "hold-entry"})
	send("strike.trigger", map[string]any{"name": "tank-reveal"})
	first := cues()
	if len(first) != 3 { // Arrival plus the independently earned entry/reveal.
		t.Fatal("qualified entry/reveal did not retain three separate intents", first)
	}
	for _, boundary := range []string{"reopen", "observation", "checkpoint"} {
		switch boundary {
		case "reopen":
			runtime, err = game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
			if err != nil {
				t.Fatal(err)
			}
		case "observation":
			send("strike.observation.restarted", nil)
		case "checkpoint":
			send("combat.report", map[string]any{"kind": "death", "solo": true})
			state := runtime.Snapshot().State
			send("strike.checkpoint.retry", map[string]any{"scene": "hold", "epoch": state["sceneEpoch"].(float64) + 1})
		}
		send("strike.trigger", map[string]any{"name": "hold-entry"})
		send("strike.trigger", map[string]any{"name": "tank-reveal"})
		retained := cues()
		if len(retained) != len(first) {
			t.Fatal("durable boundary duplicated narrative intent", boundary, retained)
		}
		for index := range first {
			if retained[index].ID != first[index].ID || retained[index].Objective != first[index].Objective {
				t.Fatal("durable boundary replaced an earlier pending narrative", boundary)
			}
		}
	}
}
