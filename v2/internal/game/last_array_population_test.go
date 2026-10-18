package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func lastArrayLunarEffects(trial *lastArrayPickupTrial) int {
	count := 0
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "lunar-skirmish" {
			count++
		}
	}
	return count
}

func TestLastArrayLunarSkirmishRequiresFirstSearchAdmission(t *testing.T) {
	late := newLastArrayPickupTrial(t)
	late.send("strike.scene.ready", map[string]any{"id": "lunar_upper"})
	if lastArrayLunarEffects(late) != 0 || late.run.Snapshot().State["lunarReleased"] == true {
		t.Fatal("first visit after recovery started released an earlier traversal encounter")
	}
	run, send := authoredMissionTrial(t, game.LastArrayDefinition())
	trial := &lastArrayPickupTrial{t: t, run: run}
	send("strike.squad", map[string]any{"name": "sq_hive_upper01", "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.scene.ready", map[string]any{"id": "lunar_upper", "observationEpoch": -1})
	if lastArrayLunarEffects(trial) != 0 {
		t.Fatal("stale admission created traversal troops")
	}
}

func TestLastArrayLunarSkirmishIsOptionalAndPreservesFiniteClears(t *testing.T) {
	run, send := authoredMissionTrial(t, game.LastArrayDefinition())
	trial := &lastArrayPickupTrial{t: t, run: run}
	send("activity.ready", nil)
	send("strike.squad", map[string]any{"name": "sq_hive_upper01", "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.scene.ready", map[string]any{"id": "lunar_upper"})
	if lastArrayLunarEffects(trial) != 1 || run.Snapshot().State["lunarReleased"] != true {
		t.Fatal("fresh search admission did not release the optional skirmish")
	}
	send("strike.scene.ready", map[string]any{"id": "lunar_upper"})
	if lastArrayLunarEffects(trial) != 1 {
		t.Fatal("duplicate presence reissued the skirmish")
	}
	chamberNightQuota(send, "sq_hive_upper01", 1, 1, []int{1})
	send("strike.observation.restarted", nil)
	send("strike.squad", map[string]any{"name": "sq_hive_upper02", "sequence": 2,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.scene.ready", map[string]any{"id": "lunar_upper"})
	cleared := run.Snapshot().State["optionalClears"].(map[string]any)
	if cleared["sq_hive_upper01"] != true || cleared["sq_hive_upper02"] == true {
		t.Fatal("reconnect lost an earned clear or admitted stale unobserved troops", cleared)
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true, "serial": 17, "character": "guardian"})
	if lastArrayLunarEffects(trial) != 2 || run.Snapshot().State["optionalClears"].(map[string]any)["sq_hive_upper01"] != true {
		t.Fatal("personal respawn incident recreated finite optional troops")
	}
	send("strike.scene.ready", map[string]any{"id": "skywatch"})
	send("strike.trigger", map[string]any{"name": "find_ghosts"})
	if run.Snapshot().State["phase"] != "recover_ghosts" {
		t.Fatal("uncleared optional populations blocked ordinary recovery")
	}
	send("strike.scene.ready", map[string]any{"id": "lunar_upper"})
	if run.Snapshot().State["optionalClears"].(map[string]any)["sq_hive_upper01"] != true {
		t.Fatal("later reentry discarded the finite clear")
	}
}
