package game_test

import (
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var scourgeQuotas = map[string]map[string][]int{
	"dock":     {"sq_den_entrance": {1, 1}, "sq_dock01": {1, 1}, "sq_dock_anchor": {1, 1}},
	"boarding": {"sq_bridge01": {1}, "sq_bridge02": {1, 1}, "sq_bay01": {1}, "sq_bay_captain": {1}, "sq_bay_vandals": {1}},
	"interior": {"sq_equipment01": {1, 1}, "sq_hall_dregs": {1}, "sq_hall_vandals": {1}, "sq_control_anchor": {1}, "sq_control_servitor": {1}},
}

func scourgeTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.ScourgeOfWinterDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "lair"})
	return run, send
}

func scourgeClear(send func(string, map[string]any), id string) {
	for name, quotas := range scourgeQuotas[id] {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": quotas, "consumedByTemplate": quotas})
	}
}

func scourgeKill(send func(string, map[string]any), name string) {
	send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func scourgeBoardingTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := scourgeTrial(t)
	for _, name := range []string{"guard-rifle", "guard-blade-1", "guard-blade-2"} {
		scourgeKill(send, name)
	}
	send("strike.scene.ready", map[string]any{"id": "cinders"})
	scourgeClear(send, "dock")
	send("strike.trigger", map[string]any{"name": "dock", "serial": 11})
	return run, send
}

func scourgeBossTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := scourgeBoardingTrial(t)
	scourgeClear(send, "boarding")
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	send("strike.trigger", map[string]any{"name": "ketch-entry", "serial": 12})
	scourgeClear(send, "interior")
	send("strike.trigger", map[string]any{"name": "throne", "serial": 13})
	return run, send
}

func TestScourgeOfWinterAllThreeCurrentKellGuardsAreRequired(t *testing.T) {
	run, send := scourgeTrial(t)
	scourgeKill(send, "guard-rifle")
	scourgeKill(send, "guard-blade-1")
	send("strike.squad", map[string]any{"name": "sq_major_vandals_blade", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": []int{0, 0}, "consumedByTemplate": []int{0, 0}})
	send("strike.actor", map[string]any{"name": "guard-blade-2", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	send("strike.actor.killed", map[string]any{"name": "guard-blade-2", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true})
	if run.Snapshot().State["guardsCleared"] == true {
		t.Fatal("fixed category quota/default unbound zero substituted for the third Guard")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "lair"})
	scourgeKill(send, "guard-blade-2")
	if state := run.Snapshot().State; state["guardsCleared"] != true || state["phase"] != "find-draksis" {
		t.Fatal("three current corroborated Guard deaths did not release Cinders", state)
	}
}

func TestScourgeOfWinterActualDockEntryAndBoardingCannotBeSkipped(t *testing.T) {
	run, send := scourgeTrial(t)
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	send("strike.trigger", map[string]any{"name": "ketch-entry", "serial": 1})
	send("strike.trigger", map[string]any{"name": "throne", "serial": 2})
	scourgeKill(send, "draksis")
	if run.Snapshot().State["completed"] == true || run.Snapshot().State["ketchEntered"] == true {
		t.Fatal("a premature distant scene or boss report skipped the Guard and boarding")
	}
	run, send = scourgeBoardingTrial(t)
	if run.Snapshot().State["phase"] != "storm-ketch" || run.Snapshot().State["boardingCleared"] == true {
		t.Fatal("dock quota and local entry skipped ship combat")
	}
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	send("strike.trigger", map[string]any{"name": "ketch-entry", "serial": 12})
	if run.Snapshot().State["ketchEntered"] == true {
		t.Fatal("scene arrival alone skipped the required boarding cohort")
	}
}

func TestScourgeOfWinterInteriorAndThroneBothPrecedeDraksis(t *testing.T) {
	run, send := scourgeBoardingTrial(t)
	scourgeClear(send, "boarding")
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	send("strike.trigger", map[string]any{"name": "throne", "serial": 13})
	scourgeClear(send, "interior")
	if run.Snapshot().State["throneReached"] == true || run.Snapshot().State["interiorCleared"] == true {
		t.Fatal("throne or quotas before actual Ketch entry advanced the mission")
	}
	send("strike.trigger", map[string]any{"name": "ketch-entry", "serial": 12})
	scourgeClear(send, "interior")
	if run.Snapshot().State["phase"] != "assault-throne" {
		t.Fatal("interior quota skipped the actual throne approach")
	}
	send("strike.trigger", map[string]any{"name": "throne", "serial": 13, "observationEpoch": -1})
	if run.Snapshot().State["phase"] != "assault-throne" {
		t.Fatal("stale trigger released Draksis")
	}
	send("strike.trigger", map[string]any{"name": "throne", "serial": 14})
	if run.Snapshot().State["phase"] != "kill-draksis" {
		t.Fatal("current interior clear and throne entry did not begin the boss")
	}
}

func TestScourgeOfWinterFixedDraksisCompletionAndResultsAreOnceOnly(t *testing.T) {
	run, send := scourgeBossTrial(t)
	send("strike.actor.killed", map[string]any{"name": "draksis", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("kill incident without current native vitality completed Draksis")
	}
	scourgeKill(send, "draksis")
	scourgeKill(send, "draksis")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
		if command.Type == "activity.complete" && command.Objective != "scourge-of-winter" ||
			command.Type == "strike.quest.credit" && command.Objective != "scourge-of-winter.complete" {
			t.Fatal("completion/reward command used a noncanonical mission kind", command)
		}
		if command.Type == "activity.xp" {
			t.Fatal("unknown per-kill XP was invented")
		}
	}
	if run.Snapshot().State["phase"] != "postgame" || counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("repeat terminal/countdown duplicated completion", counts)
	}
}

func TestScourgeOfWinterRetryAndRejoinPreserveEarnedGuardAndBoarding(t *testing.T) {
	run, send := scourgeBossTrial(t)
	send("combat.report", map[string]any{"kind": "death", "solo": true, "serial": 21, "character": "guardian"})
	state := run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	send("strike.observation.restarted", nil)
	send("strike.actor.killed", map[string]any{"name": "draksis", "authorityGeneration": 1, "killed": true})
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	state = run.Snapshot().State
	if state["phase"] != "kill-draksis" || state["guardsCleared"] != true || state["boardingCleared"] != true ||
		state["interiorCleared"] != true || state["stats"].(map[string]any)["deaths"] != float64(1) || state["completed"] == true {
		t.Fatal("retry/rejoin lost earned gates or admitted stale death", state)
	}
	scourgeKill(send, "draksis")
	if run.Snapshot().State["completed"] != true {
		t.Fatal("fresh current boss witness did not complete after recovery")
	}
}

func scourgeSupportActivations(run *game.Instance) int {
	count := 0
	for _, command := range run.Snapshot().Pending {
		name := strings.TrimPrefix(strings.TrimPrefix(command.Objective, "resume/"), "restart/")
		if command.Type == "encounter.activate" && name == "lair-support" {
			count++
		}
	}
	return count
}

func TestScourgeOfWinterOptionalLairSupportNeedsCurrentLowerRoomEntry(t *testing.T) {
	run, send := authoredMissionTrial(t, game.ScourgeOfWinterDefinition())
	send("strike.trigger", map[string]any{"name": "lair-bottom", "serial": 1})
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "cinders"})
	send("strike.trigger", map[string]any{"name": "lair-bottom", "serial": 2})
	if scourgeSupportActivations(run) != 0 || run.Snapshot().State["lairSupportActive"] == true {
		t.Fatal("lower-room trigger before the local Guard stage activated support")
	}
	send("strike.scene.ready", map[string]any{"id": "lair"})
	send("strike.trigger", map[string]any{"name": "lair-bottom", "serial": 3, "observationEpoch": -1})
	send("strike.squad", map[string]any{"name": "sq_den_ledge01", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	if scourgeSupportActivations(run) != 0 || len(run.Snapshot().State["clearedGroups"].(map[string]any)) != 0 {
		t.Fatal("stale entry or pre-entry quota activated/cleared the optional support")
	}
	send("strike.trigger", map[string]any{"name": "lair-bottom", "serial": 4})
	send("strike.trigger", map[string]any{"name": "lair-bottom", "serial": 5})
	if scourgeSupportActivations(run) != 1 || run.Snapshot().State["lairSupportActive"] != true || run.Snapshot().State["phase"] != "kell-guard" {
		t.Fatal("current source-volume entry failed or repeat presence restarted support")
	}
	for _, name := range []string{"guard-rifle", "guard-blade-1", "guard-blade-2"} {
		scourgeKill(send, name)
	}
	send("strike.trigger", map[string]any{"name": "lair-bottom", "serial": 6})
	if state := run.Snapshot().State; state["guardsCleared"] != true || state["phase"] != "find-draksis" || scourgeSupportActivations(run) != 1 {
		t.Fatal("optional support became a mandatory gate or a late trigger restarted it", state)
	}
}

func TestScourgeOfWinterOptionalPartialClearSurvivesReconnectAndWipe(t *testing.T) {
	run, send := scourgeTrial(t)
	send("strike.trigger", map[string]any{"name": "lair-bottom", "serial": 11})
	send("strike.squad", map[string]any{"name": "sq_den_ledge01", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{0}})
	send("strike.squad", map[string]any{"name": "sq_den_ledge01", "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "lair"})
	send("strike.squad", map[string]any{"name": "sq_ledge_sniper01", "sequence": 3, "generation": 1,
		"authorityGeneration": 1, "observationEpoch": -1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("combat.report", map[string]any{"kind": "death", "solo": true, "serial": 31, "character": "guardian"})
	state := run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	state = run.Snapshot().State
	cleared := state["clearedGroups"].(map[string]any)
	if state["phase"] != "kell-guard" || state["lairSupportActive"] != true || cleared["sq_den_ledge01"] != true || cleared["sq_ledge_sniper01"] == true || state["guardsCleared"] == true {
		t.Fatal("optional partial clear was lost or stale/unearned progress survived reconnect/retry", state)
	}
	if scourgeSupportActivations(run) != 3 {
		t.Fatal("reconnect/retry did not restore the retained finite support once per admission")
	}
}
