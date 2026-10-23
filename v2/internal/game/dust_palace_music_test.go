package game_test

import (
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDustPalaceDirectorMusicUsesEarnedEncounterState(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.DustPalaceDirectorMusicDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "route-6"})
	if runtime.Snapshot().State["musicStage"] != "intro" {
		t.Fatal("initial Hollows admission did not select intro")
	}
	send("strike.scene.ready", map[string]any{"id": "cortex"})
	send("strike.interaction", map[string]any{"name": "console-4"})
	if runtime.Snapshot().State["musicStage"] != "silent" {
		t.Fatal("unearned Cortex entry retained or selected combat music")
	}
	advanceDustPalaceToFlayers(t, runtime, send)
	if runtime.Snapshot().State["musicStage"] != "flayers" {
		t.Fatal("earned fourth console did not widen boss choices")
	}
	var stages []string
	for _, command := range runtime.Snapshot().Pending {
		if strings.HasPrefix(command.Objective, "music/") {
			stages = append(stages, command.Objective)
		}
	}
	if strings.Join(stages, ",") != "music/intro,music/silent,music/palace,music/cortex,music/flayers" {
		t.Fatal("music moved independently of earned progression", stages)
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	if runtime.Snapshot().State["musicStage"] != "cortex" {
		t.Fatal("wipe retained the previous boss selection")
	}
	commands := runtime.Snapshot().Pending
	found := false
	for _, command := range commands {
		found = found || command.Objective == "music/restart-cortex"
	}
	if !found {
		t.Fatal("qualified retry omitted explicit native replay")
	}
	send("strike.observation.restarted", nil)
	commands = runtime.Snapshot().Pending
	if commands[len(commands)-1].Objective != "music/restore-cortex" {
		t.Fatal("observation reopen did not restore retained music")
	}
}

func TestDustPalaceMusicDoesNotChangeOrdinaryAliasesOrTakenPolicy(t *testing.T) {
	for _, definition := range []game.Definition{game.DustPalaceDefinition(), game.DustPalaceTakenDefinition()} {
		runtime, send := authoredMissionTrial(t, definition)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "palace"})
		for _, command := range runtime.Snapshot().Pending {
			if strings.HasPrefix(command.Objective, "music/") {
				t.Fatal("music escaped the ordinary301 opt-in", definition.Activity, command)
			}
		}
	}
}
