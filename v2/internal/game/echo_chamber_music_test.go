package game_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEchoMusicFreshStartupDoesNotInventLegacyIntro(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			store := &definitionStore{}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.EchoChamberDefinition(), store)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
				t.Fatal(err)
			}
			if legacy {
				saved := runtime.Snapshot()
				delete(saved.State, "musicIntroPending")
				store.state, err = json.Marshal(saved)
				if err != nil {
					t.Fatal(err)
				}
			}
			runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", game.EchoChamberDefinition(), store)
			if err != nil {
				t.Fatal(err)
			}
			state := runtime.Snapshot().State
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "scene", Type: "strike.scene.ready", Data: map[string]any{
				"id": "waking_ruins", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
			}}); err != nil {
				t.Fatal(err)
			}
			state = runtime.Snapshot().State
			if got := state["musicIntroStarted"] == true; got == legacy {
				t.Fatal("startup did not distinguish fresh pending intent from legacy history", state)
			}
			if state["phase"] != "approach" || state["scene"] != "waking_ruins" {
				t.Fatal("music startup changed gameplay admission", state)
			}
		})
	}
}
