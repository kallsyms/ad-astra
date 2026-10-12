package game_test

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDustPalaceTakenRejectsOriginalCohortsAndRequiresDistinctFlayers(t *testing.T) {
	runtime, send := dustPalaceBranchTrial(t, "taken")
	sequences := map[string]int{}
	clear := func(generation int, names ...string) {
		for _, name := range names {
			sequences[name]++
			send("strike.squad", map[string]any{"name": name, "sequence": sequences[name],
				"generation": generation, "authorityGeneration": 7,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	console := func(number int) {
		t.Helper()
		if runtime.Snapshot().State["phase"] != "deploy-ghost" {
			t.Fatal("Taken cohorts did not release Ghost console", number, runtime.Snapshot().State)
		}
		send("strike.interaction", map[string]any{"name": fmt.Sprintf("console-%d", number)})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "palace"})
	console(1)
	clear(7, "sq_gate01_cabal01a", "sq_gate01_cabal01b", "sq_gate01_cabal02",
		"sq_gate01_cabal03a", "sq_gate01_cabal03b", "sq_gate01_miniboss")
	if runtime.Snapshot().State["phase"] != "defend-gate" {
		t.Fatal("original Cabal defense satisfied the Taken branch")
	}
	clear(6, "sq_office_gate_rusher_taken_1", "sq_office_gate_rusher_taken_2", "sq_office_gate_mini_boss_taken")
	if runtime.Snapshot().State["phase"] != "defend-gate" {
		t.Fatal("stale native generation satisfied the Taken defense")
	}
	clear(7, "sq_office_gate_rusher_taken_1", "sq_office_gate_rusher_taken_2", "sq_office_gate_mini_boss_taken")
	clear(7, "sq_atrium_door_blocker_taken", "sq_atrium_snipers_taken",
		"sq_atrium_upstairs_guards_taken_1", "sq_atrium_upstairs_guards_taken_2", "sq_atrium_upstairs_fodder_taken")
	console(2)
	clear(7, "sq_atrium_upstairs_rusher_taken_1", "sq_atrium_upstairs_rusher_taken_2",
		"sq_atrium_miniboss_taken", "sq_atrium_miniboss_support_taken[0]", "sq_atrium_miniboss_support_taken[1]")
	send("strike.scene.ready", map[string]any{"id": "overwatch"})
	clear(7, "sq_foyer_taken_snipers_right", "sq_foyer_taken_snipers_left",
		"sq_foyer_taken_snipers_exit", "sq_foyer_taken_replicant_1", "sq_foyer_taken_door_blockers",
		"sq_foyer_taken_door_major_blocker", "sq_foyer_taken_door_major_blocker_support")
	console(3)
	clear(7, "sq_gate_taken_miniboss_1", "sq_gate_taken_miniboss_2", "sq_gate_taken_miniboss_support_1",
		"sq_gate_taken_miniboss_support_2", "sq_gate_taken_miniboss_support_3",
		"sq_gate_taken_turrets[0]", "sq_gate_taken_turrets[1]", "sq_gate_taken_turrets[2]")
	send("strike.scene.ready", map[string]any{"id": "cortex"})
	clear(7, "sq_courtyard_faction_fight_taken", "sq_courtyard_taken_blockers")
	console(4)
	death := func(name string) {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	}
	death("arc-flayer")
	death("arc-flayer")
	death("solar-flayer")
	if runtime.Snapshot().State["phase"] != "flayers" {
		t.Fatal("duplicate death replaced the third Flayer")
	}
	death("void-flayer")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Type == "activity.results" {
			if command.Objective != "dust-palace-taken" {
				t.Fatal("Taken completion was attributed to original Dust Palace", command)
			}
			counts[command.Type]++
		}
	}
	if runtime.Snapshot().State["phase"] != "postgame" || counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("distinct Taken completion must occur exactly once", runtime.Snapshot().State, counts)
	}
}

func dustPalaceBranchTrial(t *testing.T, branch string) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	for serial := 0; serial < 100; serial++ {
		id := fmt.Sprintf("%s/branch/%d", t.Name(), serial)
		digest := sha256.Sum256([]byte(id))
		chosen := "taken"
		if binary.BigEndian.Uint32(digest[:4])%2 == 1 {
			chosen = "vex"
		}
		if chosen == branch {
			runtime, send := authoredMissionTrialWithID(t, game.DustPalaceTakenDefinition(), id)
			if runtime.Snapshot().State["branch"] != branch {
				t.Fatal("saved branch differs from instance seed", runtime.Snapshot().State)
			}
			return runtime, send
		}
	}
	t.Fatal("could not find deterministic test instance for branch", branch)
	return nil, nil
}

func TestDustPalaceVexBranchSurvivesRetryAndCannotUseTakenClearance(t *testing.T) {
	runtime, send := dustPalaceBranchTrial(t, "vex")
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "palace"})
	send("strike.interaction", map[string]any{"name": "console-1"})
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	for _, name := range []string{"sq_office_gate_rusher_taken_1", "sq_office_gate_rusher_taken_2", "sq_office_gate_mini_boss_taken"} {
		clear(name)
	}
	if runtime.Snapshot().State["phase"] != "defend-gate" {
		t.Fatal("Taken clearance advanced the Vex branch")
	}
	for _, name := range []string{"sq_office_rush_vex[0]", "sq_office_rush_vex[1]", "sq_office_rush_vex[2]", "sq_office_miniboss_vex"} {
		clear(name)
	}
	if runtime.Snapshot().State["phase"] != "clear-approach" {
		t.Fatal("Vex cohorts did not open the first door", runtime.Snapshot().State)
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	send("strike.observation.restarted", nil)
	source := game.DustPalaceTakenDefinition().Source
	if err := runtime.Reload(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	if runtime.Snapshot().State["branch"] != "vex" || runtime.Snapshot().State["doorsOpened"] != float64(1) {
		t.Fatal("retry, observer replacement or reload rerolled branch or lost earned door", runtime.Snapshot().State)
	}
	for _, name := range []string{"sq_atrium_intro_vex", "sq_atrium_intro_upstairs_vex", "sq_atrium_turret_vex"} {
		clear(name)
	}
	if runtime.Snapshot().State["phase"] != "deploy-ghost" || runtime.Snapshot().State["gate"] != float64(2) {
		t.Fatal("rebound VM lost its saved Vex policy", runtime.Snapshot().State)
	}
	send("strike.interaction", map[string]any{"name": "console-2"})
	for _, name := range []string{"sq_atrium_reinforcement_vex[0]", "sq_atrium_reinforcement_vex[1]"} {
		clear(name)
	}
	send("strike.scene.ready", map[string]any{"id": "overwatch"})
	for _, name := range []string{"sq_foyer_vex_faction_fight", "sq_foyer_vex_anchor_1",
		"sq_foyer_vex_anchor_2", "sq_foyer_vex_anchor_3", "sq_foyer_vex_support"} {
		clear(name)
	}
	if runtime.Snapshot().State["phase"] != "deploy-ghost" {
		t.Fatal("Vex Overwatch did not release third console", runtime.Snapshot().State)
	}
	send("strike.interaction", map[string]any{"name": "console-3"})
	for _, name := range []string{"sq_reactor_vex_intro", "sq_reactor_vex_boss",
		"sq_reactor_vex_reinforcements[0]", "sq_reactor_vex_reinforcements[1]",
		"sq_reactor_vex_reinforcements[2]", "sq_reactor_vex_boss_support[0]", "sq_reactor_vex_boss_support[1]"} {
		clear(name)
	}
	send("strike.scene.ready", map[string]any{"id": "cortex"})
	for _, name := range []string{"sq_courtyard_faction_fight_taken", "sq_courtyard_taken_blockers"} {
		clear(name)
	}
	send("strike.interaction", map[string]any{"name": "console-4"})
	for _, name := range []string{"arc-flayer", "solar-flayer", "void-flayer"} {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	}
	if runtime.Snapshot().State["phase"] != "mission_complete" || runtime.Snapshot().State["branch"] != "vex" {
		t.Fatal("saved Vex branch did not reach distinct Flayer completion", runtime.Snapshot().State)
	}
}

func TestDustPalaceOptionalPolypCleanupNeedsCurrentBoundDeath(t *testing.T) {
	runtime, send := dustPalaceBranchTrial(t, "taken")
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "palace"})
	count := func() int {
		found := 0
		for _, command := range runtime.Snapshot().Pending {
			if command.Objective == "blight-cleared-office-0" {
				found++
			}
		}
		return found
	}
	send("strike.object", map[string]any{"name": "office-0", "sequence": 1,
		"generation": 6, "authorityGeneration": 7, "boundDead": true})
	send("strike.object", map[string]any{"name": "office-0", "sequence": 2,
		"generation": 7, "authorityGeneration": 7, "hasLiveEntity": false})
	if count() != 0 {
		t.Fatal("stale or absent object counted as polyp destruction")
	}
	send("strike.object", map[string]any{"name": "office-0", "sequence": 3,
		"generation": 7, "authorityGeneration": 7, "boundDead": true})
	send("strike.object", map[string]any{"name": "office-0", "sequence": 4,
		"generation": 7, "authorityGeneration": 7, "boundDead": true})
	if count() != 1 || runtime.Snapshot().State["phase"] != "deploy-ghost" {
		t.Fatal("optional polyp must clean up once without advancing the encounter", count(), runtime.Snapshot().State)
	}
}
