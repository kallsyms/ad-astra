package game_test

import (
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShieldBrothersMusicRequiresFirstRevealAndRestoresEarnedTankRetry(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.ShieldBrothersDirectorMusicDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hold"})
	if runtime.Snapshot().State["musicStage"] != "hold" {
		t.Fatal("broad Hold admission started tank music")
	}
	send("strike.trigger", map[string]any{"name": "tank-reveal", "epoch": 0})
	if runtime.Snapshot().State["musicStage"] != "hold" {
		t.Fatal("stale trigger started music")
	}
	send("strike.trigger", map[string]any{"name": "tank-reveal"})
	if runtime.Snapshot().State["musicStage"] != "tank" {
		t.Fatal("qualified reveal did not start tank music")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	if runtime.Snapshot().State["musicStage"] != "tank" {
		t.Fatal("pending interruption changed retained music")
	}
	epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	if runtime.Snapshot().State["musicStage"] != "tank" || runtime.Snapshot().State["tankMusicArmed"] != true {
		t.Fatal("earned tank checkpoint did not restore its encounter selection")
	}
	send("strike.trigger", map[string]any{"name": "tank-reveal", "epoch": epoch})
	if runtime.Snapshot().State["musicStage"] != "tank" {
		t.Fatal("old attempt altered restored tank music")
	}
	send("strike.trigger", map[string]any{"name": "tank-reveal"})
	if runtime.Snapshot().State["musicStage"] != "tank" {
		t.Fatal("reearned reveal did not replay music")
	}
}

func TestShieldBrothersMusicDoesNotAlterBaseOrChaperoneDefinitions(t *testing.T) {
	for _, definition := range []game.Definition{game.ShieldBrothersDefinition(), game.ShieldBrothersShotgunQuestDefinition()} {
		runtime, send := authoredMissionTrial(t, definition)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "hold"})
		send("strike.trigger", map[string]any{"name": "tank-reveal"})
		for _, command := range runtime.Snapshot().Pending {
			if strings.HasPrefix(command.Objective, "music/") {
				t.Fatal("ordinary291 music escaped its definition", definition.Activity, command)
			}
		}
		if _, exists := runtime.Snapshot().State["tankMusicArmed"]; exists {
			t.Fatal("ordinary291 music state escaped its definition")
		}
	}
}
