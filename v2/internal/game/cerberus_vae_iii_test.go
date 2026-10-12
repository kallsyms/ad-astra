package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCerberusRequiresGarageThreeGuardsGoliathAndValus(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.CerberusVaeIIIDefinition())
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
	death := func(name string, generation int, retired bool) {
		t.Helper()
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": generation,
			"authorityGeneration": 7, "bodyVitality": 0, "retired": retired})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "trenchworks"})
	clear("guard-1")
	if runtime.Snapshot().State["guardsDead"].(map[string]any)["guard-1"] == true {
		t.Fatal("outpost arrival skipped garage interaction")
	}
	send("strike.scene.ready", map[string]any{"id": "mesa"})
	send("strike.interaction", map[string]any{"name": "another-console"})
	phase("garage")
	send("strike.interaction", map[string]any{"name": "garage"})
	send("strike.scene.ready", map[string]any{"id": "trenchworks"})
	phase("guards")
	death("guard-2", 7, false)
	clear("guard-1")
	phase("guards")
	death("guard-3", 6, false)
	phase("guards")
	// A future guard death before its cohort was admitted must not be retained.
	death("guard-2", 7, false)
	send("strike.actor", map[string]any{"name": "guard-3", "sequence": 2, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	phase("goliath")
	death("goliath", 7, true)
	phase("goliath")
	send("strike.actor", map[string]any{"name": "goliath", "sequence": 2, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	phase("travel")
	send("strike.scene.ready", map[string]any{"id": "land-tank"})
	phase("clear-arena")
	death("valus", 7, false)
	phase("clear-arena")
	clear("sq_repair_resident_anchor1")
	phase("valus")
	send("strike.actor", map[string]any{"name": "valus", "sequence": 2, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 9, "retired": false})
	phase("valus")
	death("valus", 7, false)
	// Earlier terminal samples cannot complete a new phase without a newer
	// bound getter: the final actual death must be witnessed in this attempt.
	send("strike.actor", map[string]any{"name": "valus", "sequence": 3, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	phase("mission_complete")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("completion/results must be exactly once", counts)
	}
}

func TestCerberusWipeRetainsOutdoorProgressAndRestartsValus(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.CerberusVaeIIIDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "mesa"})
	send("strike.interaction", map[string]any{"name": "garage"})
	send("strike.scene.ready", map[string]any{"id": "trenchworks"})
	send("strike.squad", map[string]any{"name": "guard-1", "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	for _, name := range []string{"guard-2", "guard-3", "goliath"} {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7, "killed": true})
	}
	send("strike.scene.ready", map[string]any{"id": "land-tank"})
	send("strike.squad", map[string]any{"name": "sq_repair_resident_anchor1", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "quota": []int{2}, "consumedByTemplate": []int{2}})
	send("strike.actor", map[string]any{"name": "valus", "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 4, "retired": false})
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one teammate death interrupted the encounter")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	state := runtime.Snapshot().State
	if state["goliathDead"] != true || state["garageScanned"] != true || state["phase"] != "clear-arena" ||
		state["reinforcementRound"] != float64(0) || len(state["actors"].(map[string]any)) != 0 {
		t.Fatal("wipe lost earned progress or retained a partial Valus attempt", state)
	}
}
