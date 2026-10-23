package game_test

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var buriedQuotas = map[string]map[string][]int{
	"office": {"sq_office_cabal_support1": {2}, "sq_office_cabal_support2": {2}, "sq_office_cabal_support3": {1},
		"sq_office_cabal_support4": {1}, "sq_office_cabal_support5": {1}, "sq_office_cabal_support6": {1}},
	"room-1": {"sq_room0_support1": {2}, "sq_room1_anchor1": {1}, "sq_room1_support1": {2}, "sq_room1_support2": {2},
		"sq_room1_support3": {1}, "sq_room1_support4": {1}, "sq_room1_support5": {2}, "sq_room1_support6": {2}},
	"room-2": {"sq_room2_support1": {2}, "sq_room2_support2": {2}},
	"wave-1": {"sq_room3_wave1_support1": {2}, "sq_room3_wave1_support2": {2}, "sq_room3_wave1_support3": {2}},
	"wave-2": {"sq_room3_wave2_support1": {2}, "sq_room3_wave2_support2": {2}, "sq_room3_wave2_support3": {2}},
	"wave-3": {"sq_room3_wave3_support1": {2}, "sq_room3_wave3_support2": {2}, "sq_room3_wave3_support3": {2}},
}

func buriedClear(send func(string, map[string]any), stage string) {
	for name, quota := range buriedQuotas[stage] {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
	}
}

func buriedHollows(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.BuriedCityDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hollows"})
	return run, send
}

func buriedOffice(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := buriedHollows(t)
	send("strike.trigger", map[string]any{"name": "city"})
	send("strike.trigger", map[string]any{"name": "signal"})
	send("strike.interaction", map[string]any{"name": "feed"})
	send("strike.scene.ready", map[string]any{"id": "atrium"})
	send("strike.trigger", map[string]any{"name": "atrium-entry"})
	return run, send
}

func buriedPenthouse(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := buriedOffice(t)
	buriedClear(send, "office")
	send("strike.trigger", map[string]any{"name": "atrium-exit"})
	send("strike.scene.ready", map[string]any{"id": "penthouse"})
	send("strike.trigger", map[string]any{"name": "overwatch"})
	send("strike.trigger", map[string]any{"name": "recon"})
	return run, send
}

func buriedFinalWave(t *testing.T, majorEntered bool) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := buriedPenthouse(t)
	buriedClear(send, "room-1")
	send("strike.trigger", map[string]any{"name": "room-2"})
	buriedClear(send, "room-2")
	send("strike.trigger", map[string]any{"name": "room-3"})
	buriedClear(send, "wave-1")
	buriedClear(send, "wave-2")
	if majorEntered {
		send("strike.trigger", map[string]any{"name": "major-entry"})
	}
	return run, send
}

func buriedMajorKill(send func(string, map[string]any), generation int) {
	send("strike.actor", map[string]any{"name": "major", "sequence": 10, "generation": generation,
		"authorityGeneration": generation, "bodyVitality": 15, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "major", "authorityGeneration": generation,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true,
		"terminalSerial": 101, "currentLifetimeSequence": 10})
	send("strike.actor", map[string]any{"name": "major", "sequence": 11, "generation": generation,
		"authorityGeneration": generation, "bodyVitality": 0, "retired": true})
}

func TestBuriedCityFeedNeedsBothActualHollowsPassages(t *testing.T) {
	run, send := buriedHollows(t)
	for _, event := range []map[string]any{{"name": "city", "epoch": -1}, {"name": "signal"}, {"name": "major-entry"}} {
		send("strike.trigger", event)
	}
	send("strike.interaction", map[string]any{"name": "feed"})
	if state := run.Snapshot().State; state["feedScanned"] == true || state["cityReached"] == true || state["signalLocated"] == true {
		t.Fatal("foreign, stale or early reports exposed the feed", state)
	}
	send("strike.trigger", map[string]any{"name": "city"})
	send("strike.interaction", map[string]any{"name": "feed"})
	if run.Snapshot().State["feedScanned"] == true {
		t.Fatal("arrival alone consumed the distant feed")
	}
	send("strike.trigger", map[string]any{"name": "signal"})
	send("strike.interaction", map[string]any{"name": "feed"})
	before := run.Snapshot()
	send("strike.interaction", map[string]any{"name": "feed"})
	send("strike.interaction", map[string]any{"name": "machine"})
	if state := run.Snapshot(); before.State["feedScanned"] != true || before.State["phase"] != "enter-atrium" ||
		!reflect.DeepEqual(before.State, state.State) || !reflect.DeepEqual(before.Pending, state.Pending) {
		t.Fatal("feed failed or a consumed/future interaction emitted new effects", state)
	}
}

func TestBuriedCityOfficeNeedsPositiveDemandAndAtriumUsesActualExit(t *testing.T) {
	run, send := buriedOffice(t)
	send("strike.squad", map[string]any{"name": "sq_office_cabal_support1", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": []int{0}, "consumedByTemplate": []int{0}})
	send("strike.trigger", map[string]any{"name": "atrium-exit"})
	if state := run.Snapshot().State; state["officeCleared"] == true || state["atriumTraversed"] == true {
		t.Fatal("zero demand or early traversal cleared the office", state)
	}
	buriedClear(send, "office")
	if state := run.Snapshot().State; state["officeCleared"] != true || state["phase"] != "atrium" || state["atriumTraversed"] == true {
		t.Fatal("office kills manufactured the subsequent exit", state)
	}
	// Retail allows passing the Cabal/Vex battle; its optional actors must not
	// become a made-up gate on reaching the Overwatch.
	send("strike.trigger", map[string]any{"name": "atrium-exit"})
	if state := run.Snapshot().State; state["atriumTraversed"] != true || state["phase"] != "reach-overwatch" || state["completed"] == true {
		t.Fatal("actual exit did not advance only travel", state)
	}
}

func TestBuriedCityLateOccupancyRefreshDoesNotRestartActiveCohort(t *testing.T) {
	run, send := buriedPenthouse(t)
	before := run.Snapshot()
	send("strike.trigger", map[string]any{"name": "room-2"})
	after := run.Snapshot()
	if after.State["room2Entered"] != true || after.State["room1Cleared"] == true || after.State["phase"] != "room-1" {
		t.Fatal("early actual room occupancy skipped or restarted the first cohort", after)
	}
	refreshed := false
	for _, command := range after.Pending[len(before.Pending):] {
		if command.Type == "encounter.activate" && command.Objective == "room-1" {
			t.Fatal("occupancy reissued the active cohort", command)
		}
		refreshed = refreshed || command.Type == "encounter.activate" && command.Objective == "refresh"
	}
	if !refreshed {
		t.Fatal("occupancy did not refresh current controls")
	}
	send("strike.trigger", map[string]any{"name": "room-2"})
	if repeat := run.Snapshot(); !reflect.DeepEqual(after.State, repeat.State) || !reflect.DeepEqual(after.Pending, repeat.Pending) {
		t.Fatal("late repeated room occupancy republished the active encounter", repeat)
	}
}

func TestBuriedCityFutureRoomAndWaveReportsDoNotEarnCredit(t *testing.T) {
	run, send := buriedPenthouse(t)
	buriedClear(send, "room-2")
	buriedClear(send, "wave-3")
	buriedMajorKill(send, 1)
	send("strike.interaction", map[string]any{"name": "machine"})
	if state := run.Snapshot().State; state["room2Cleared"] == true || state["machineScanned"] == true || state["completed"] == true ||
		len(state["clearedGroups"].(map[string]any)) != len(buriedQuotas["office"]) || len(state["clearedActors"].(map[string]any)) != 0 {
		t.Fatal("unallocated future actors or waves advanced the mission", state)
	}
}

func TestBuriedCityMajorNeedsActualVolumeAfterBothWaves(t *testing.T) {
	run, send := buriedFinalWave(t, false)
	buriedClear(send, "wave-3")
	buriedMajorKill(send, 1)
	if state := run.Snapshot().State; state["phase"] != "await-major" || state["clearedActors"].(map[string]any)["major"] == true {
		t.Fatal("wave credit manufactured the major spawn occurrence", state)
	}
	send("strike.trigger", map[string]any{"name": "major-entry"})
	if state := run.Snapshot().State; state["phase"] != "wave-3" || state["majorEntered"] != true || state["completed"] == true {
		t.Fatal("actual volume did not allocate only the remaining final wave", state)
	}
}

func TestBuriedCityFullHealthMajorNeedsNewerSameGenerationRetirement(t *testing.T) {
	for _, order := range []string{"supports-first", "major-first"} {
		t.Run(order, func(t *testing.T) {
			run, send := buriedFinalWave(t, true)
			if order == "supports-first" {
				buriedClear(send, "wave-3")
			}
			send("strike.actor", map[string]any{"name": "major", "sequence": 10, "generation": 1,
				"authorityGeneration": 1, "bodyVitality": 15, "retired": false})
			send("strike.actor.killed", map[string]any{"name": "major", "authorityGeneration": 1, "killed": true,
				"requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "terminalSerial": 101, "currentLifetimeSequence": 10})
			if run.Snapshot().State["clearedActors"].(map[string]any)["major"] == true {
				t.Fatal("full-health terminal lacked its newer native retirement")
			}
			send("strike.actor", map[string]any{"name": "major", "sequence": 11, "generation": 1,
				"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
			if order == "major-first" {
				if run.Snapshot().State["phase"] != "wave-3" {
					t.Fatal("major alone skipped the remaining support cohort")
				}
				buriedClear(send, "wave-3")
			}
			if state := run.Snapshot().State; state["phase"] != "machine" || state["clearedActors"].(map[string]any)["major"] != true || state["completed"] == true {
				t.Fatal("both actual proofs did not expose only the final machine", state)
			}
			send("strike.interaction", map[string]any{"name": "machine"})
			before := run.Snapshot()
			send("strike.interaction", map[string]any{"name": "machine"})
			send("mission.countdown.elapsed", nil)
			if state := run.Snapshot().State; before.State["completed"] != true || before.State["machineScanned"] != true || state["phase"] != "postgame" {
				t.Fatal("final scan/countdown failed the ordinary terminal lifecycle", state)
			}
			complete := 0
			for _, command := range run.Snapshot().Pending {
				if command.Type == "activity.complete" {
					complete++
				}
			}
			if complete != 1 {
				t.Fatal("repeat scan generated another completion command", complete)
			}
		})
	}
}

func TestBuriedCityObservationRestartPreservesEarnedFeedAndWaveGates(t *testing.T) {
	run, send := buriedFinalWave(t, false)
	send("strike.observation.restarted", nil)
	send("strike.actor.killed", map[string]any{"name": "major", "authorityGeneration": 1, "killed": true})
	send("strike.scene.ready", map[string]any{"id": "penthouse"})
	state := run.Snapshot().State
	if state["feedScanned"] != true || state["officeCleared"] != true || state["room1Cleared"] != true || state["room2Cleared"] != true ||
		state["clearedWaves"].(map[string]any)["2"] != true || state["majorEntered"] == true || state["phase"] != "await-major" {
		t.Fatal("readmission replayed earned progress or manufactured the missing major trigger", state)
	}
}
