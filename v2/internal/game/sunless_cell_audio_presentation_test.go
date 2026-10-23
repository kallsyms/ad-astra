package game_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSunlessCellAudioIntentSurvivesReopenAndCryptsCheckpoint(t *testing.T) {
	store := &definitionStore{}
	definition := game.SunlessCellDefinition()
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
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "founts"})
	clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	send("strike.scene.ready", map[string]any{"id": "asylum"})
	for _, name := range []string{"rune_left", "rune_right"} {
		send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	clear("sq_terrace_left", "sq_terrace_right")
	clear("sq_suppress_left", "sq_suppress_right")
	clear("sq_stormers_weak", "sq_stormers_strong")
	clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	send("strike.scene.ready", map[string]any{"id": "crypts"})
	send("strike.trigger", map[string]any{"name": "crypts-entry"})
	send("strike.trigger", map[string]any{"name": "bridge"})
	first := cues()
	if len(first) != 5 { // Arrival, Runes, first battery and two earned Crypts cues.
		t.Fatal("source traversal did not retain five distinct narration intents", first)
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
			send("strike.checkpoint.retry", map[string]any{"scene": "crypts", "epoch": state["sceneEpoch"].(float64) + 1})
		}
		send("strike.trigger", map[string]any{"name": "crypts-entry"})
		send("strike.trigger", map[string]any{"name": "bridge"})
		retained := cues()
		if len(retained) != len(first) {
			t.Fatal("durable boundary duplicated narration", boundary, retained)
		}
		for index := range first {
			if retained[index].ID != first[index].ID || retained[index].Objective != first[index].Objective {
				t.Fatal("durable boundary replaced earlier narration intent", boundary)
			}
		}
	}
}
