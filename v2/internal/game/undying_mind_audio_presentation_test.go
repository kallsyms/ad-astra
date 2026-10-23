package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestUndyingMindAudioArrivalSurvivesDurableReopenAndCheckpointWithoutLeakingToTaken(t *testing.T) {
	for _, taken := range []bool{false, true} {
		name := "ordinary"
		definition := game.UndyingMindDefinition()
		if taken {
			name = "taken"
			definition = game.UndyingMindTakenDefinition(false)
		}
		t.Run(name, func(t *testing.T) {
			store := &definitionStore{}
			h := &undyingTrial{t: t}
			reopen := func() {
				t.Helper()
				var err error
				h.runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, store)
				if err != nil {
					t.Fatal(err)
				}
			}
			reopen()
			h.send("activity.created", nil)
			h.send("activity.ready", nil)
			h.send("strike.scene.ready", map[string]any{"id": "lower"})
			reopen()
			h.send("strike.observation.restarted", nil)
			h.send("strike.scene.ready", map[string]any{"id": "route-12"})
			h.send("strike.scene.ready", map[string]any{"id": "lower"})
			h.send("combat.report", map[string]any{"kind": "death", "solo": true})
			state := h.runtime.Snapshot().State
			h.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
			counts := map[string]int{}
			for _, command := range h.runtime.Snapshot().Pending {
				if command.Type == "encounter.activate" {
					counts[command.Objective]++
				}
			}
			want := 1
			if taken {
				want = 0
			}
			if counts["presentation/arrival"] != want || counts["presentation/complete"] != 0 {
				t.Fatal("reconnect/checkpoint replayed ordinary narration or leaked it to Taken", counts)
			}
			if h.runtime.Snapshot().State["phase"] != "lower-initial" {
				t.Fatal("narration lifecycle changed encounter reconstruction")
			}
		})
	}
}
