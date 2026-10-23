package game_test

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var tideQuotas = map[string]map[string][]int{
	"guards": {"cloud_d_dropship_encounter._squad[0]": {3, 1}},
	"north": {"sq_n_plat_support1": {2}, "sq_n_mezz_support1": {2}, "sq_n_cloud1_support1": {2},
		"sq_n_cloud1_support2": {2}, "sq_n_cloud1_support3": {2}, "sq_n_cloud2_support1": {1},
		"sq_n_cloud2_support2": {1}, "sq_n_cloud2_support3": {1}, "sq_n_cloud2_support4": {1}, "sq_n_pit_turret_support1": {2}},
	"subway": {"sq_plat_wide_support1": {2}, "sq_plat_wide_support2": {2}, "sq_plat_wide_support3": {2}, "sq_plat_wide_support4": {2},
		"sq_plat_thin_support1": {2}, "sq_plat_thin_support2": {2}, "sq_warpgate1_support1": {2}, "sq_warpgate1_support2": {2},
		"sq_warpgate1_support3": {2}, "sq_warpgate1_support4": {2}, "sq_warpgate2_support1": {2}, "sq_warpgate2_support2": {2},
		"sq_warpgate2_support3": {2}, "sq_warpgate2_support4": {2}, "sq_warpgate3_anchor1": {1}, "sq_warpgate3_support1": {2},
		"sq_warpgate3_support2": {2}, "sq_warpgate4_major_anchor1": {1}, "sq_warpgate4_support1": {2}, "sq_warpgate4_support2": {2},
		"sq_warpgate5_anchor1": {1}, "sq_warpgate5_support1": {2}, "sq_warpgate5_support2": {2}},
}

func tideClear(send func(string, map[string]any), stage string) {
	for name, quota := range tideQuotas[stage] {
		send("strike.squad", map[string]any{"name": name, "sequence": 2, "generation": 1, "authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
	}
}

func tideScan(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.RisingTideDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "battleground"})
	send("strike.trigger", map[string]any{"name": "battleground"})
	tideClear(send, "guards")
	send("strike.interaction", map[string]any{"name": "scan"})
	return run, send
}

func tideNorth(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := tideScan(t)
	send("strike.scene.ready", map[string]any{"id": "lobby"})
	send("strike.trigger", map[string]any{"name": "lobby"})
	send("strike.trigger", map[string]any{"name": "south"})
	for _, stage := range []string{"north-platform", "north-entered", "north-pit", "north-mid"} {
		send("strike.trigger", map[string]any{"name": stage})
	}
	send("strike.trigger", map[string]any{"name": "north"})
	return run, send
}

func tideKillCyclops(send func(string, map[string]any)) {
	send("strike.actor", map[string]any{"name": "cyclops", "sequence": 10, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "cyclops", "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true,
		"authorityGeneration": 1, "terminalSerial": 501, "currentLifetimeSequence": 10})
	send("strike.actor", map[string]any{"name": "cyclops", "sequence": 11, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func tideSubway(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := tideNorth(t)
	tideClear(send, "north")
	tideKillCyclops(send)
	send("strike.scene.ready", map[string]any{"id": "subway"})
	send("strike.trigger", map[string]any{"name": "subway"})
	for _, stage := range []string{"platform", "tracks", "gate-two", "gate-resident", "gate-final"} {
		send("strike.trigger", map[string]any{"name": stage})
	}
	return run, send
}

func TestRisingTidePublicScanNeedsPassagePositiveQuotaAndActualInteraction(t *testing.T) {
	run, send := authoredMissionTrial(t, game.RisingTideDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "battleground"})
	send("strike.interaction", map[string]any{"name": "scan"})
	tideClear(send, "guards")
	if run.Snapshot().State["scanScanned"] == true || run.Snapshot().State["guardsCleared"] == true {
		t.Fatal("early scan/quota bypassed actual passage")
	}
	send("strike.trigger", map[string]any{"name": "battleground"})
	send("strike.squad", map[string]any{"name": "cloud_d_dropship_encounter._squad[0]", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": []int{0, 0}, "consumedByTemplate": []int{0, 0}})
	send("strike.interaction", map[string]any{"name": "scan"})
	if run.Snapshot().State["guardsCleared"] == true || run.Snapshot().State["scanScanned"] == true {
		t.Fatal("zero demand earned public scan")
	}
	tideClear(send, "guards")
	if run.Snapshot().State["phase"] != "scan" || run.Snapshot().State["scanScanned"] == true {
		t.Fatal("quota manufactured interaction")
	}
	send("strike.interaction", map[string]any{"name": "scan"})
	before := run.Snapshot()
	send("strike.interaction", map[string]any{"name": "scan"})
	send("strike.interaction", map[string]any{"name": "claim"})
	if after := run.Snapshot(); before.State["scanScanned"] != true || !reflect.DeepEqual(before.State, after.State) || !reflect.DeepEqual(before.Pending, after.Pending) {
		t.Fatal("repeat/future interaction changed the earned public transition")
	}
}

func TestRisingTideDarkNavigationAndCyclopsRemainSeparate(t *testing.T) {
	run, send := tideScan(t)
	send("strike.scene.ready", map[string]any{"id": "lobby"})
	send("strike.trigger", map[string]any{"name": "north"})
	if run.Snapshot().State["northReached"] == true {
		t.Fatal("north callback bypassed lobby/south passages")
	}
	send("strike.trigger", map[string]any{"name": "lobby"})
	send("strike.trigger", map[string]any{"name": "south"})
	for _, stage := range []string{"north-platform", "north-entered", "north-pit", "north-mid"} {
		send("strike.trigger", map[string]any{"name": stage})
	}
	send("strike.trigger", map[string]any{"name": "north"})
	if run.Snapshot().State["phase"] != "north" {
		t.Fatal("ordinary navigation required invented south combat quota")
	}
	tideClear(send, "north")
	send("strike.actor", map[string]any{"name": "cyclops", "sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	if run.Snapshot().State["phase"] != "north" {
		t.Fatal("unbound cleanup zero substituted for Cyclops terminal")
	}
	tideKillCyclops(send)
	if state := run.Snapshot().State; state["phase"] != "reach-subway" || state["subwayReached"] == true || state["completed"] == true {
		t.Fatal("Cyclops/room clear manufactured subway passage", state)
	}
}

func TestRisingTideFiveGatesAndRemainingVexRequireSeparateProofs(t *testing.T) {
	for _, gatesFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "vex_first", true: "gates_first"}[gatesFirst], func(t *testing.T) {
			run, send := tideSubway(t)
			send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": false})
			send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true, "observationEpoch": -1})
			send("strike.actor.cohort.dead", map[string]any{"id": "other-gates", "trusted": true})
			send("strike.interaction", map[string]any{"name": "claim"})
			if run.Snapshot().State["gatesCleared"] == true || run.Snapshot().State["completed"] == true {
				t.Fatal("foreign/stale/untrusted gate event completed mission")
			}
			if !gatesFirst {
				tideClear(send, "subway")
			}
			send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true})
			if gatesFirst {
				if state := run.Snapshot().State; state["phase"] != "clear-vex" || state["subwayCleared"] == true {
					t.Fatal("gate proof substituted for Vex quotas")
				}
				tideClear(send, "subway")
			}
			if run.Snapshot().State["phase"] != "claim" || run.Snapshot().State["completed"] == true {
				t.Fatal("both combat proofs manufactured final scan")
			}
			send("strike.interaction", map[string]any{"name": "claim"})
			send("strike.interaction", map[string]any{"name": "claim"})
			send("mission.countdown.elapsed", nil)
			completes := 0
			for _, command := range run.Snapshot().Pending {
				if command.Type == "activity.complete" {
					completes++
				}
			}
			if completes != 1 || run.Snapshot().State["phase"] != "postgame" {
				t.Fatal("normal final scan/result was absent or repeated")
			}
		})
	}
}

func TestRisingTideFutureSceneAndObservationResetCannotBorrowOldCredit(t *testing.T) {
	run, send := tideNorth(t)
	send("strike.actor", map[string]any{"name": "cyclops", "sequence": 10, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "cyclops", "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true,
		"authorityGeneration": 1, "terminalSerial": 501, "currentLifetimeSequence": 10})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "lobby"})
	send("strike.actor", map[string]any{"name": "cyclops", "sequence": 11, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	send("strike.scene.ready", map[string]any{"id": "subway"})
	send("strike.trigger", map[string]any{"name": "subway"})
	send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true})
	send("strike.interaction", map[string]any{"name": "claim"})
	state := run.Snapshot().State
	if state["scanScanned"] != true || state["northReached"] != true || state["cyclopsDefeated"] == true || state["subwayReached"] == true || state["completed"] == true {
		t.Fatal("observation reset lost earned passages or borrowed stale/future credit", state)
	}
}

func TestRisingTideGateGettersSupplyLiveProofWithoutAssigningTerminals(t *testing.T) {
	run, send := tideSubway(t)
	for _, name := range []string{"gate-1", "gate-2", "gate-3", "gate-4", "gate-5"} {
		send("strike.actor", map[string]any{"name": name, "sequence": 10, "generation": 1, "authorityGeneration": 1, "bodyVitality": 15, "retired": false})
	}
	before := run.Snapshot().State
	actors := before["actors"].(map[string]any)
	if len(actors) != 5 || before["gatesCleared"] == true {
		t.Fatal("gate getters omitted finite live baselines or credited deaths")
	}
	send("strike.actor", map[string]any{"name": "gate-1", "sequence": 11, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	send("strike.actor.killed", map[string]any{"name": "gate-1", "killed": true, "requiresDeathWitness": true, "authorityGeneration": 1, "terminalSerial": 501})
	state := run.Snapshot().State
	if state["gatesCleared"] == true || len(state["clearedActors"].(map[string]any)) != 1 || state["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("individual getter/terminal substituted for five-member trusted proof", state)
	}
}
