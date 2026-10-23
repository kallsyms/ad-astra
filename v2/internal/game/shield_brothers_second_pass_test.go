package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShieldBrothersSecondPassOrdinaryObjectiveAndEarnedRetry(t *testing.T) {
	for _, quest := range []bool{false, true} {
		definition := game.ShieldBrothersDefinition()
		if quest {
			definition = game.ShieldBrothersShotgunQuestDefinition()
		}
		runtime, send := authoredMissionTrial(t, definition)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "hold"})
		want := "hold"
		if quest {
			want = "tank"
		}
		pending := runtime.Snapshot().Pending
		found := false
		for _, command := range pending {
			if command.Type == "objective.activate" && command.Objective == want {
				found = true
			}
			if !quest && command.Type == "objective.activate" && command.Objective == "tank" {
				t.Fatal("ordinary broad admission exposed tank objective")
			}
		}
		if !found {
			t.Fatal("missing initial objective", quest, pending)
		}
		send("strike.trigger", map[string]any{"name": "tank-reveal", "epoch": 0})
		if !quest && runtime.Snapshot().State["tankRevealed"] != false {
			t.Fatal("stale trigger earned reveal")
		}
		// The committed Hold checkpoint inserts at phase2, even when the
		// previous player had not crossed the volume. No second crossing is owed.
		send("combat.report", map[string]any{"kind": "death", "solo": true})
		send("strike.checkpoint.retry", map[string]any{"epoch": runtime.Snapshot().State["sceneEpoch"].(float64) + 1})
		if !quest && runtime.Snapshot().State["tankRevealed"] != true {
			t.Fatal("tank checkpoint required an already-passed volume")
		}
	}
}
