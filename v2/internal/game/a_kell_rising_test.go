package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func aKellRisingTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.AKellRisingDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "coves"})
	return run, send
}

func aKellRisingQuota(send func(string, map[string]any), names ...string) {
	for _, name := range names {
		chamberNightQuota(send, name, 1, 1, []int{9})
	}
}

func aKellRisingReachDock(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := aKellRisingTrial(t)
	send("strike.trigger", map[string]any{"name": "pool"})
	worldsGraveDestroy(send, "walker", false)
	aKellRisingQuota(send, "deck_servitor_major_squads[0]", "deck_shank_shock_turret_squads[0]", "deck_shank_shock_turret_squads[1]")
	send("strike.scene.ready", map[string]any{"id": "dock"})
	send("strike.trigger", map[string]any{"name": "skolas-approach"})
	if run.Snapshot().State["phase"] != "damage-skolas" {
		t.Fatal("ordered Walker/deck/approach did not reach nonlethal objective")
	}
	return run, send
}

func aKellRisingReachDefense(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := aKellRisingReachDock(t)
	send("strike.actor", map[string]any{"name": "skolas", "generation": 1, "authorityGeneration": 1,
		"sequence": 1, "retired": false, "bodyVitality": 14})
	send("strike.actor", map[string]any{"name": "skolas", "generation": 1, "authorityGeneration": 1,
		"sequence": 2, "retired": true, "bodyVitality": 0})
	aKellRisingQuota(send, "cliff_shank_sniper_squads[0]", "cliff_dreg_squads[0]", "cliff_servitor_squads[0]")
	send("strike.trigger", map[string]any{"name": "summit"})
	aKellRisingQuota(send, "summit_vandal_squads[0]", "summit_captain_major_squads[0]")
	send("strike.scene.ready", map[string]any{"id": "den"})
	send("strike.trigger", map[string]any{"name": "ledge"})
	send("strike.trigger", map[string]any{"name": "den-flee"})
	aKellRisingQuota(send, "mesa_captain_spear_squad", "mesa_dreg_squads[0]")
	if run.Snapshot().State["phase"] != "defense-1" {
		t.Fatal("distinct real scene/trigger/cohort gates did not reach defense")
	}
	return run, send
}

func TestAKellRisingWalkerNeverClearsFromQuotaOrRetirementAlone(t *testing.T) {
	run, send := aKellRisingTrial(t)
	send("strike.trigger", map[string]any{"name": "pool"})
	aKellRisingQuota(send, "pool_spider_tank_squad")
	send("strike.actor", map[string]any{"name": "walker", "generation": 1, "authorityGeneration": 1,
		"sequence": 1, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["walkerDestroyed"] == true {
		t.Fatal("quota exhaustion or unbound zero became vehicle destruction")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "coves"})
	worldsGraveDestroy(send, "walker", false)
	if run.Snapshot().State["walkerDestroyed"] != true {
		t.Fatal("qualified current terminal plus native vitality did not clear Walker")
	}
}

func TestAKellRisingSkolasNeedsFreshNonlethalDamage(t *testing.T) {
	for _, trial := range []struct {
		name string
		data map[string]any
	}{
		{"full-unbound-default", map[string]any{"generation": 1, "authorityGeneration": 1, "sequence": 1, "retired": false, "bodyVitality": 15}},
		{"retired-default", map[string]any{"generation": 1, "authorityGeneration": 1, "sequence": 1, "retired": true, "bodyVitality": 0}},
		{"wrong-generation", map[string]any{"generation": 2, "authorityGeneration": 1, "sequence": 1, "retired": false, "bodyVitality": 14}},
		{"stale-observation", map[string]any{"generation": 1, "authorityGeneration": 1, "sequence": 1, "retired": false, "bodyVitality": 14, "observationEpoch": -1}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			run, send := aKellRisingReachDock(t)
			trial.data["name"] = "skolas"
			send("strike.actor", trial.data)
			send("strike.actor.killed", map[string]any{"name": "skolas", "authorityGeneration": 1, "killed": true})
			if run.Snapshot().State["skolasDamaged"] == true {
				t.Fatal("default, stale or death-only report advanced nonlethal pursuit")
			}
			send("strike.actor", map[string]any{"name": "skolas", "generation": 1, "authorityGeneration": 1,
				"sequence": 2, "retired": false, "bodyVitality": 14})
			if run.Snapshot().State["skolasDamaged"] != true || run.Snapshot().State["phase"] != "awaiting-escape" {
				t.Fatal("fresh same-generation bound damage did not request the escape")
			}
		})
	}
}

func TestAKellRisingPursuitWaitsForNewerCurrentSkolasRetirement(t *testing.T) {
	run, send := aKellRisingReachDock(t)
	sense := func(generation, sequence int, retired bool, vitality int) {
		send("strike.actor", map[string]any{"name": "skolas", "generation": generation,
			"authorityGeneration": 1, "sequence": sequence, "retired": retired, "bodyVitality": vitality})
	}
	sense(1, 1, false, 14)
	aKellRisingQuota(send, "cliff_shank_sniper_squads[0]", "cliff_dreg_squads[0]", "cliff_servitor_squads[0]")
	send("strike.trigger", map[string]any{"name": "summit"})
	if run.Snapshot().State["phase"] != "awaiting-escape" || run.Snapshot().State["pursuitCleared"] == true ||
		run.Snapshot().State["summitReached"] == true {
		t.Fatal("damage or future pursuit observations bypassed actual retirement")
	}
	sense(1, 1, true, 0)
	if run.Snapshot().State["dockSkolasRemoved"] == true {
		t.Fatal("same-sequence retirement acknowledged an escape")
	}
	sense(2, 2, true, 0)
	if run.Snapshot().State["dockSkolasRemoved"] == true {
		t.Fatal("foreign-generation retirement acknowledged an escape")
	}
	sense(1, 3, false, 14)
	sense(1, 4, true, 0)
	if run.Snapshot().State["dockSkolasRemoved"] != true || run.Snapshot().State["phase"] != "pursuit" {
		t.Fatal("fresh bound damage then newer same-generation retirement did not release pursuit")
	}
}

func TestAKellRisingResumeReissuesEscapeWithoutOldBirth(t *testing.T) {
	run, send := aKellRisingReachDock(t)
	send("strike.actor", map[string]any{"name": "skolas", "generation": 1, "authorityGeneration": 1,
		"sequence": 1, "retired": false, "bodyVitality": 14})
	if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "dock"})
	escape := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "dock-flee" {
			escape++
		}
	}
	if run.Snapshot().State["phase"] != "awaiting-escape" || escape != 1 {
		t.Fatal("Resume did not reissue the pending escape under ordinary readiness")
	}
	send("strike.actor", map[string]any{"name": "skolas", "generation": 1, "authorityGeneration": 1,
		"sequence": 2, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["dockSkolasRemoved"] == true {
		t.Fatal("a previous observation lifetime supplied the escape birth")
	}
	send("strike.actor", map[string]any{"name": "skolas", "generation": 1, "authorityGeneration": 1,
		"sequence": 3, "retired": false, "bodyVitality": 14})
	send("strike.actor", map[string]any{"name": "skolas", "generation": 1, "authorityGeneration": 1,
		"sequence": 4, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["phase"] != "pursuit" {
		t.Fatal("fresh post-Resume escape did not release pursuit")
	}
}

func TestAKellRisingAllThreeDefenseGroupsAndAutomaticCompletion(t *testing.T) {
	run, send := aKellRisingReachDefense(t)
	aKellRisingQuota(send, "pit_captain_spear_squads[0]", "pit_servitor_major_squads[0]", "pit_vandal_major_squads[0]")
	if run.Snapshot().State["completed"] == true {
		t.Fatal("future final-wave quotas completed an earlier phase")
	}
	aKellRisingQuota(send, "pit_shank_sniper_squads[0]", "pit_dreg_squads[0]")
	aKellRisingQuota(send, "pit_shank_exploder_squads[0]", "pit_vandal_stealth_squads[0]")
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "den"})
	if run.Snapshot().State["defenseCompleted"] != float64(2) {
		t.Fatal("reentry discarded earned waves")
	}
	aKellRisingQuota(send, "pit_captain_spear_squads[0]", "pit_servitor_major_squads[0]")
	if run.Snapshot().State["completed"] == true {
		t.Fatal("missing third distinct final-wave group was ignored")
	}
	aKellRisingQuota(send, "pit_vandal_major_squads[0]")
	if run.Snapshot().State["completed"] != true || run.Snapshot().State["defenseCompleted"] != float64(3) {
		t.Fatal("finite defense did not automatically complete")
	}
	complete := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			complete++
		}
	}
	aKellRisingQuota(send, "pit_vandal_major_squads[0]")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	if complete != 1 || run.Snapshot().State["phase"] != "postgame" {
		t.Fatal("completion or countdown was duplicated")
	}
	results := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.results" {
			results++
		}
	}
	questCredit := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "strike.quest.credit" && command.Objective == "a-kell-rising.complete" {
			questCredit++
		}
		if command.Type == "activity.xp" || command.Type == "inventory.grant" {
			t.Fatal("completion inferred direct XP or an item grant")
		}
	}
	if questCredit != 1 {
		t.Fatal("ordinary completion did not emit exactly one active-owned quest credit", questCredit)
	}
	if results != 1 || run.Snapshot().State["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("duplicate Results or quota-only personal kill credit")
	}
}

func TestAKellRisingFutureDenAndOptionalWeaponDoNotSkipPursuit(t *testing.T) {
	run, send := aKellRisingTrial(t)
	send("strike.scene.ready", map[string]any{"id": "den"})
	send("strike.trigger", map[string]any{"name": "ledge"})
	send("strike.trigger", map[string]any{"name": "den-flee"})
	send("strike.pickup", map[string]any{"name": "cannon"})
	aKellRisingQuota(send, "mesa_captain_spear_squad", "pit_captain_spear_squads[0]")
	if run.Snapshot().State["ledgeReached"] == true || run.Snapshot().State["completed"] == true {
		t.Fatal("future scene, optional relic or future cohort bypassed mission prerequisites")
	}
}
