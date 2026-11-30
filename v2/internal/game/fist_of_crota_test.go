package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func fistCrotaTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.FistOfCrotaDefinition())
	send("activity.ready", nil)
	return run, send
}

func fistCrotaClearRitual(send func(string, map[string]any), changes map[string]any) {
	data := map[string]any{"name": "ritual_spawn_of_crota_prefab.ritual_acolytes_squad", "sequence": 1,
		"authorityGeneration": 1, "generation": 1, "quota": []int{1, 1, 1}, "consumedByTemplate": []int{1, 1, 1}}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.squad", data)
}

func fistCrotaActor(send func(string, map[string]any), name string, sequence, vitality int, retired bool, changes map[string]any) {
	data := map[string]any{"name": name, "sequence": sequence, "generation": 1, "authorityGeneration": 1,
		"bodyVitality": vitality, "retired": retired}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.actor", data)
}

func fistCrotaKill(send func(string, map[string]any), name string, sequence int) {
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true,
		"requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "terminalSerial": 77,
		"currentLifetimeSequence": sequence})
}

func fistCrotaEarnBlade(send func(string, map[string]any)) {
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	fistCrotaClearRitual(send, nil)
	fistCrotaActor(send, "blade", 1, 14, false, nil)
	fistCrotaKill(send, "blade", 1)
	fistCrotaActor(send, "blade", 2, 0, true, nil)
}

func fistCrotaBossTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := fistCrotaTrial(t)
	fistCrotaEarnBlade(send)
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	send("strike.trigger", map[string]any{"name": "boss_approach"})
	if run.Snapshot().State["phase"] != "boss" {
		t.Fatal("earned approach did not start Sardon")
	}
	return run, send
}

func TestFistOfCrotaOmnigulBypassAndRitualRequireCurrentFiniteQuota(t *testing.T) {
	run, send := fistCrotaTrial(t)
	send("strike.scene.ready", map[string]any{"id": "blast"})
	fistCrotaActor(send, "omnigul", 1, 14, false, nil)
	// Retail permits moving onward with the passage wizard alive. No kill,
	// component disappearance, or optional Blast quota is required here.
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	if run.Snapshot().State["phase"] != "ritual" {
		t.Fatal("route incorrectly requires an Omnigul terminal")
	}
	for _, negative := range []map[string]any{
		{"epoch": -1}, {"observationEpoch": -1}, {"generation": 0},
		{"consumedByTemplate": []int{1, 1, 0}}, {"name": "sq_wave01"},
	} {
		fistCrotaClearRitual(send, negative)
		if run.Snapshot().State["ritualCleared"] == true {
			t.Fatal("unearned ritual advanced Blade", negative)
		}
	}
	fistCrotaClearRitual(send, map[string]any{"sequence": 2})
	if state := run.Snapshot().State; state["phase"] != "blade" || state["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("quota did not start Blade or fabricated kills")
	}
	fistCrotaActor(send, "blade", 1, 0, true, nil)
	fistCrotaKill(send, "blade", 1)
	if run.Snapshot().State["bladeDefeated"] == true {
		t.Fatal("unbound cleanup zero became Blade death")
	}
	fistCrotaActor(send, "blade", 2, 14, false, nil)
	fistCrotaKill(send, "blade", 2)
	fistCrotaActor(send, "blade", 3, 0, true, nil)
	if run.Snapshot().State["phase"] != "passage" {
		t.Fatal("owned terminal plus fresh retirement did not release passage")
	}
}

func TestFistOfCrotaBossApproachCannotBankBeforeBladeOrAcrossAdmission(t *testing.T) {
	run, send := fistCrotaTrial(t)
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	send("strike.trigger", map[string]any{"name": "boss_approach"})
	if run.Snapshot().State["bossStarted"] == true {
		t.Fatal("early visit banked the boss trigger")
	}
	fistCrotaEarnBlade(send)
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	old := run.Snapshot().State
	send("strike.observation.restarted", nil)
	send("strike.trigger", map[string]any{"name": "boss_approach"})
	if run.Snapshot().State["bossStarted"] == true {
		t.Fatal("trigger before resumed scene admission started boss")
	}
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	send("strike.trigger", map[string]any{"name": "boss_approach", "observationEpoch": old["observationEpoch"]})
	if run.Snapshot().State["bossStarted"] == true {
		t.Fatal("old reporter started replacement boss")
	}
	send("strike.trigger", map[string]any{"name": "boss_approach"})
	send("strike.trigger", map[string]any{"name": "boss_approach"})
	if run.Snapshot().State["phase"] != "boss" {
		t.Fatal("fresh phase-enabled approach did not start boss")
	}
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "boss" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("duplicate approach recreated boss", count)
	}
}

func TestFistOfCrotaSardonDamageReleasesOrderedAddsAndTerminalCompletesOnce(t *testing.T) {
	run, send := fistCrotaBossTrial(t)
	// A .10 assist can cross both reconstructed thresholds together. Preserve
	// ordering without claiming that separate retail phase durations occurred.
	fistCrotaActor(send, "sardon", 1, 2, false, nil)
	fistCrotaActor(send, "sardon", 2, 2, false, nil)
	var releases []string
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && (command.Objective == "boss-thrall" || command.Objective == "boss-acolytes") {
			releases = append(releases, command.Objective)
		}
	}
	if len(releases) != 2 || releases[0] != "boss-thrall" || releases[1] != "boss-acolytes" {
		t.Fatal("accelerated damage did not emit ordered once-only adds", releases)
	}
	fistCrotaActor(send, "sardon", 3, 0, true, nil)
	if run.Snapshot().State["completed"] == true {
		t.Fatal("retirement without owned terminal completed")
	}
	fistCrotaActor(send, "sardon", 4, 1, false, nil)
	fistCrotaKill(send, "sardon", 4)
	if run.Snapshot().State["completed"] == true {
		t.Fatal("kill report without zero completed")
	}
	fistCrotaActor(send, "sardon", 5, 0, true, nil)
	// Surviving optional passage/boss cohorts never replace the named terminal
	// and never delay the guide's Sardon-death ending.
	fistCrotaKill(send, "sardon", 4)
	fistCrotaActor(send, "sardon", 6, 0, true, nil)
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	if run.Snapshot().State["phase"] != "postgame" {
		t.Fatal("Sardon terminal did not finish mission")
	}
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 || counts["activity.xp"] != 0 || counts["strike.quest.credit"] != 0 {
		t.Fatal("completion duplicated or invented quest/kill XP", counts)
	}
}

func TestFistOfCrotaRejectsWrongLifetimeSardonReports(t *testing.T) {
	for name, changes := range map[string]map[string]any{
		"wrong_scene": {"scene": "refinery"}, "old_scene_epoch": {"epoch": -1}, "old_observer": {"observationEpoch": -1},
		"wrong_generation": {"generation": 2}, "first_retired_zero": {"bodyVitality": 0, "retired": true}, "retired_default": {"retired": true},
	} {
		t.Run(name, func(t *testing.T) {
			run, send := fistCrotaBossTrial(t)
			fistCrotaActor(send, "sardon", 1, 14, false, changes)
			fistCrotaKill(send, "sardon", 1)
			fistCrotaActor(send, "sardon", 2, 0, true, nil)
			if run.Snapshot().State["completed"] == true {
				t.Fatal("unqualified lifetime corroborated terminal", changes)
			}
		})
	}
}

func TestFistOfCrotaCheckpointPreservesBladeAndStatsButRequiresFreshBoss(t *testing.T) {
	run, send := fistCrotaBossTrial(t)
	fistCrotaActor(send, "sardon", 1, 2, false, nil)
	old := run.Snapshot().State
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if run.Snapshot().State["interrupted"] == true {
		t.Fatal("fireteam member death interrupted boss")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	fistCrotaKill(send, "sardon", 1)
	send("strike.checkpoint.retry", map[string]any{"epoch": old["sceneEpoch"].(float64) + 1})
	state := run.Snapshot().State
	if state["ritualCleared"] != true || state["bladeDefeated"] != true || state["phase"] != "approach" || state["bossStarted"] != false || state["thrallReleased"] != false || state["acolytesReleased"] != false {
		t.Fatal("checkpoint lost earned prefix or retained old boss occurrence")
	}
	if state["stats"].(map[string]any)["deaths"] != float64(2) {
		t.Fatal("checkpoint altered personal death stats")
	}
	send("strike.trigger", map[string]any{"name": "boss_approach", "epoch": old["sceneEpoch"]})
	if run.Snapshot().State["bossStarted"] == true {
		t.Fatal("old approach started checkpoint boss")
	}
	send("strike.trigger", map[string]any{"name": "boss_approach"})
	fistCrotaActor(send, "sardon", 2, 0, true, map[string]any{"epoch": old["sceneEpoch"]})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("old retirement crossed checkpoint")
	}
	fistCrotaActor(send, "sardon", 1, 14, false, nil)
	fistCrotaKill(send, "sardon", 1)
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	fistCrotaActor(send, "sardon", 2, 0, true, nil)
	if run.Snapshot().State["completed"] == true {
		t.Fatal("old terminal borrowed replacement getter")
	}
	fistCrotaActor(send, "sardon", 3, 1, false, nil)
	fistCrotaKill(send, "sardon", 3)
	fistCrotaActor(send, "sardon", 4, 0, true, nil)
	if run.Snapshot().State["completed"] != true {
		t.Fatal("fresh replacement boss did not complete")
	}
}

func TestFistOfCrotaRitualLocalAdmissionPreservesLiveAcolytesAndSwordTerminal(t *testing.T) {
	run, send := fistCrotaTrial(t)
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	monitor := func(changes map[string]any) {
		data := map[string]any{"name": "ritual_approach", "count": 1, "sequence": 10}
		for key, value := range changes {
			data[key] = value
		}
		send("strike.monitor", data)
	}
	for _, negative := range []map[string]any{
		{"scene": "blast"}, {"epoch": -1}, {"observationEpoch": -1},
		{"name": "pm_refinery"}, {"count": -1}, {"count": 0.5}, {"sequence": 0},
	} {
		monitor(negative)
		if run.Snapshot().State["phase"] != "ritual" {
			t.Fatal("unearned local ritual admission", negative)
		}
	}
	monitor(map[string]any{"count": 0})
	monitor(map[string]any{"sequence": 9})
	if run.Snapshot().State["phase"] != "ritual" {
		t.Fatal("old positive monitor replaced a newer empty observation")
	}
	monitor(map[string]any{"sequence": 11})
	state := run.Snapshot().State
	if state["phase"] != "blade" || state["ritualAdmitted"] != true || state["ritualCleared"] == true {
		t.Fatal("local approach did not preserve live Acolytes while releasing Blade", state)
	}
	monitor(map[string]any{"sequence": 12})
	fistCrotaActor(send, "blade", 1, 0, true, nil)
	fistCrotaKill(send, "blade", 1)
	if run.Snapshot().State["bladeDefeated"] == true {
		t.Fatal("approach permission replaced the native lifetime/death witness")
	}
	fistCrotaClearRitual(send, map[string]any{"sequence": 20})
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "blade" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("late cohort clear replayed Blade activation", count)
	}
	fistCrotaActor(send, "blade", 2, 14, false, nil)
	fistCrotaKill(send, "blade", 2)
	fistCrotaActor(send, "blade", 3, 0, true, nil)
	if run.Snapshot().State["phase"] != "passage" {
		t.Fatal("qualified native Blade terminal no longer releases passage")
	}
}
