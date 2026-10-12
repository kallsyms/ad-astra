package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCerberusTakenRequiresMajorsConsoleThreeLuresAndNativeBossDeaths(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.CerberusVaeIIITakenDefinition())
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase %v, want %s", got, want)
		}
	}
	clear := func(name string) {
		t.Helper()
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	death := func(name string, generation int) {
		t.Helper()
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": generation,
			"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "trenchworks"})
	clear("sq_taken_outpost_wave1_platform_major")
	phase("garage")
	send("strike.scene.ready", map[string]any{"id": "mesa"})
	send("strike.interaction", map[string]any{"name": "garage"})
	send("strike.scene.ready", map[string]any{"id": "trenchworks"})
	phase("outpost-wave-1")
	clear("sq_taken_outpost_wave1_platform_major")
	phase("outpost-wave-2")
	send("strike.interaction", map[string]any{"name": "outpost-console"})
	phase("outpost-wave-2")
	for _, name := range []string{"sq_taken_outpost_wave2_behind_major", "sq_taken_outpost_wave2_garage_major", "sq_taken_outpost_wave2_center_major"} {
		clear(name)
	}
	phase("outpost-console")
	send("strike.trigger", map[string]any{"name": "arena-lure-1"})
	phase("outpost-console")
	send("strike.interaction", map[string]any{"name": "outpost-console"})
	for stage := 1; stage <= 3; stage++ {
		phase(fmt.Sprintf("arena-lure-%d", stage))
		send("strike.trigger", map[string]any{"name": "arena-lure-9"})
		phase(fmt.Sprintf("arena-lure-%d", stage))
		send("strike.trigger", map[string]any{"name": fmt.Sprintf("arena-lure-%d", stage)})
		phase(fmt.Sprintf("arena-wave-%d", stage))
		for member := 0; member < 4; member++ {
			clear(fmt.Sprintf("sq_taken_gatehouse_arena_stage%d[%d]", stage, member))
		}
	}
	phase("gate-lord")
	death("gate-lord", 6)
	phase("gate-lord")
	send("strike.actor", map[string]any{"name": "gate-lord", "sequence": 2, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	phase("travel")
	send("strike.scene.ready", map[string]any{"id": "land-tank"})
	phase("taken-corridor")
	death("valus", 7)
	phase("taken-corridor")
	for _, name := range []string{"sq_tank_taken_upper", "sq_tank_taken_middle_right", "sq_tank_taken_middle_center", "sq_tank_taken_middle_left", "sq_tank_taken_middle_back", "sq_tank_taken_exit"} {
		clear(name)
	}
	phase("clear-arena")
	for _, name := range []string{"sq_tank_taken_bossroom_anchor", "sq_tank_taken_bossroom_fodder", "sq_tank_cabal_bossroom_defenders"} {
		clear(name)
	}
	phase("valus")
	death("valus", 7)
	phase("mission_complete")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("completion/results must remain exactly once", counts)
	}
}

func TestCerberusTakenWipeRetainsEarnedOutdoorStageAndRejectsOldObservations(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.CerberusVaeIIITakenDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "mesa"})
	send("strike.interaction", map[string]any{"name": "garage"})
	send("strike.scene.ready", map[string]any{"id": "trenchworks"})
	send("strike.squad", map[string]any{"name": "sq_taken_outpost_wave1_platform_major", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	oldEpoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
	state := runtime.Snapshot().State
	if state["phase"] != "outpost-wave-2" || state["garageScanned"] != true ||
		state["outpostRound"] != float64(2) || state["interrupted"] != false {
		t.Fatal("wipe lost earned outdoor progress", state)
	}
	send("strike.squad", map[string]any{"name": "sq_taken_outpost_wave2_garage_major", "sequence": 2,
		"generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}, "epoch": oldEpoch})
	if len(runtime.Snapshot().State["squads"].(map[string]any)) != 0 {
		t.Fatal("old attempt quota survived retry")
	}
}
