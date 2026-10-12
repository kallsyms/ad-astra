package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func advanceDustPalaceToFlayers(t *testing.T, runtime *game.Instance, send func(string, map[string]any)) {
	t.Helper()
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
				"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	console := func(number int) {
		t.Helper()
		if runtime.Snapshot().State["phase"] != "deploy-ghost" {
			t.Fatal("Ghost console did not become available", number, runtime.Snapshot().State["phase"])
		}
		send("strike.interaction", map[string]any{"name": fmt.Sprintf("console-%d", number)})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "palace"})
	console(1)
	clear("sq_gate01_cabal01a", "sq_gate01_cabal01b", "sq_gate01_cabal02", "sq_gate01_cabal03a", "sq_gate01_cabal03b", "sq_gate01_miniboss")
	clear("sq_atriumlower_cabal01a", "sq_atriumlower_cabal01b", "sq_atriumlower_cabal02a", "sq_atriumlower_cabal02b", "sq_atriumupper_cabal01", "sq_atriumupper_cabal02")
	console(2)
	clear("sq_gate02_cabal01", "sq_gate02_cabal02a", "sq_gate02_cabal02b", "sq_gate02_cabal03", "sq_gate02_cabal04", "sq_gate02_miniboss")
	send("strike.scene.ready", map[string]any{"id": "overwatch"})
	clear("sq_foyer_psion01", "sq_foyer_psion02", "sq_foyer_cabal03", "sq_foyer_cabal04", "sq_foyer_cabal05")
	console(3)
	clear("sq_gate03_cabal01", "sq_gate03_cabal02", "sq_gate03_psion03", "sq_gate03_psion04", "sq_gate03_miniboss")
	send("strike.scene.ready", map[string]any{"id": "cortex"})
	clear("sq_courtyard_cabal01a", "sq_courtyard_cabal01b", "sq_courtyard_cabal02")
	console(4)
}

func TestDustPalaceRequiresAllThreeDistinctFlayerDeaths(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.DustPalaceDefinition())
	advanceDustPalaceToFlayers(t, runtime, send)
	death := func(name string, generation int, retired bool) {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": generation,
			"authorityGeneration": 7, "bodyVitality": 0, "retired": retired})
	}
	death("arc-flayer", 7, false)
	death("arc-flayer", 7, false)
	death("solar-flayer", 6, false)
	death("void-flayer", 7, true)
	if runtime.Snapshot().State["phase"] != "flayers" {
		t.Fatal("duplicate death, old generation or retirement completed the strike")
	}
	for _, name := range []string{"solar-flayer", "void-flayer"} {
		send("strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 7,
			"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	}
	if runtime.Snapshot().State["phase"] != "mission_complete" {
		t.Fatal("three distinct current terminal deaths did not complete", runtime.Snapshot().State)
	}
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("completion must be exactly once", counts)
	}
}

func TestDustPalaceWipePreservesDoorsButResetsFlayerAttempt(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.DustPalaceDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "cortex"})
	send("strike.interaction", map[string]any{"name": "console-4"})
	if runtime.Snapshot().State["phase"] == "flayers" {
		t.Fatal("early arena arrival bypassed the three doors")
	}
	advanceDustPalaceToFlayers(t, runtime, send)
	send("strike.actor.killed", map[string]any{"name": "arc-flayer", "authorityGeneration": 7, "killed": true})
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one teammate death reset the encounter")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	state := runtime.Snapshot().State
	if state["doorsOpened"] != float64(3) || state["phase"] != "clear-approach" ||
		len(state["deadFlayers"].(map[string]any)) != 0 {
		t.Fatal("wipe lost earned doors or retained Flayer deaths", state)
	}
	send("strike.interaction", map[string]any{"name": "console-4", "epoch": epoch})
	if runtime.Snapshot().State["phase"] != "clear-approach" {
		t.Fatal("pre-wipe console event bypassed the rearmed encounter")
	}
}
