package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func worldsGraveKeyTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.WorldsGraveDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "circle"})
	return run, send
}

func worldsGravePickup(send func(string, map[string]any), serial int, changes map[string]any) {
	data := map[string]any{"name": "key", "trusted": true, "target": uint32(0x9737bf52), "mapBubble": 5, "serial": serial}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.pickup", data)
}

func worldsGraveDestroy(send func(string, map[string]any), name string, npc bool) {
	send("strike.actor", map[string]any{"name": name, "sequence": 1, "authorityGeneration": 1,
		"generation": 1, "bodyVitality": 14, "retired": false})
	if npc {
		send("strike.actor.destroyed", map[string]any{"name": name, "authorityGeneration": 1,
			"destroyed": true, "terminalSerial": 73, "currentLifetimeSequence": 1})
	} else {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
			"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	}
	send("strike.actor", map[string]any{"name": name, "sequence": 2, "authorityGeneration": 1,
		"generation": 1, "bodyVitality": 0, "retired": true})
}

func TestWorldsGraveRequiresKeyReportAndKranoxDestructionInEitherOrder(t *testing.T) {
	for _, firstPickup := range []bool{false, true} {
		t.Run(map[bool]string{false: "destruction_first", true: "report_first"}[firstPickup], func(t *testing.T) {
			run, send := worldsGraveKeyTrial(t)
			if firstPickup {
				worldsGravePickup(send, 17, nil)
			} else {
				worldsGraveDestroy(send, "kranox", false)
			}
			if run.Snapshot().State["keyEarned"] == true {
				t.Fatal("one partial proof granted the key")
			}
			if firstPickup {
				worldsGraveDestroy(send, "kranox", true)
			} else {
				worldsGravePickup(send, 17, nil)
			}
			state := run.Snapshot().State
			if state["keyEarned"] != true || state["phase"] != "reach-grave" || state["stats"].(map[string]any)["kills"] != float64(0) {
				t.Fatal("paired proof failed or NPC destruction became personal credit", state)
			}
		})
	}
}

func TestWorldsGraveRejectsUntrustedWrongAndStaleKeyReports(t *testing.T) {
	for name, changes := range map[string]map[string]any{
		"untrusted": {"trusted": false}, "target": {"target": uint32(1)}, "name": {"name": "ghost_pickup"},
		"map": {"mapBubble": 11}, "scene": {"scene": "grave"}, "scene_epoch": {"epoch": -1},
		"observation": {"observationEpoch": -1}, "zero_serial": {"serial": 0}, "fraction": {"serial": 1.5},
	} {
		t.Run(name, func(t *testing.T) {
			run, send := worldsGraveKeyTrial(t)
			worldsGraveDestroy(send, "kranox", false)
			worldsGravePickup(send, 17, changes)
			if run.Snapshot().State["keyEarned"] == true || run.Snapshot().State["keyReported"] == true {
				t.Fatal("unqualified report earned key")
			}
		})
	}
}

func TestWorldsGravePartialKeyProofDoesNotCrossObservationRestart(t *testing.T) {
	run, send := worldsGraveKeyTrial(t)
	worldsGravePickup(send, 17, nil)
	old := run.Snapshot().State
	send("strike.observation.restarted", nil)
	worldsGravePickup(send, 18, nil)
	if run.Snapshot().State["keyReported"] == true {
		t.Fatal("pending admission accepted pickup")
	}
	send("strike.scene.ready", map[string]any{"id": "circle"})
	worldsGraveDestroy(send, "kranox", false)
	worldsGravePickup(send, 17, nil)
	worldsGravePickup(send, 18, map[string]any{"observationEpoch": old["observationEpoch"]})
	if run.Snapshot().State["keyEarned"] == true {
		t.Fatal("old partial report borrowed replacement boss proof")
	}
	worldsGravePickup(send, 19, nil)
	if run.Snapshot().State["keyEarned"] != true {
		t.Fatal("fresh replacement pair did not earn key")
	}
}

func TestWorldsGraveGhostBeforeGuardDeathAndOrderedDefenseCompleteOnce(t *testing.T) {
	run, send := worldsGraveKeyTrial(t)
	worldsGraveDestroy(send, "kranox", false)
	worldsGravePickup(send, 17, nil)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	if state := run.Snapshot().State; state["phase"] != "console" || len(state["clearedActors"].(map[string]any)) != 1 {
		t.Fatal("available console required or fabricated optional guard deaths", state)
	}
	sequence := 0
	clear := func(name string, quota []int) {
		sequence++
		send("strike.squad", map[string]any{"name": name, "sequence": sequence, "generation": 1, "authorityGeneration": 1,
			"quota": quota, "consumedByTemplate": quota})
	}
	clear("sq_m3_thrall_intro", []int{1, 1, 1, 0, 0, 0, 0, 0})
	send("strike.interaction", map[string]any{"name": "console", "epoch": -1})
	if run.Snapshot().State["defenseWave"] != float64(0) {
		t.Fatal("cohort or stale scan started defense")
	}
	send("strike.interaction", map[string]any{"name": "console"})
	send("strike.interaction", map[string]any{"name": "console"})
	clear("sq_m3_push_b_a", []int{1})
	if run.Snapshot().State["defenseWave"] != float64(1) {
		t.Fatal("later wave bypassed first cohort")
	}
	// Source placement separates entry-tunnel Thrall from the pool slots.
	// An old tunnel quota cannot substitute for the current defense actors.
	clear("sq_m3_thrall_intro", []int{1, 1, 1, 0, 0, 0, 0, 0})
	worldsGraveDestroy(send, "late-cleaver-1", true)
	if run.Snapshot().State["defenseWave"] != float64(1) {
		t.Fatal("future terminal or tunnel quota bypassed pool defense")
	}
	for _, name := range []string{"pool-thrall-a", "pool-thrall-b", "pool-thrall-c", "pool-thrall-d"} {
		worldsGraveDestroy(send, name, true)
	}
	clear("sq_m3_push_a_c", []int{2, 1})
	clear("sq_m3_push_b_a", []int{1})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("half of final pair completed mission")
	}
	send("strike.observation.restarted", nil)
	clear("sq_m3_push_b_c", []int{1})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("pre-admission quota completed resumed defense")
	}
	send("strike.scene.ready", map[string]any{"id": "grave"})
	clear("sq_m3_push_b_c", []int{1})
	clear("sq_m3_push_b_c", []int{1})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("remaining fixed Cleaver pair was bypassed")
	}
	worldsGraveDestroy(send, "late-cleaver-1", true)
	worldsGraveDestroy(send, "late-cleaver-2", true)
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	if run.Snapshot().State["phase"] != "postgame" {
		t.Fatal("ordered defense did not complete")
	}
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
		if command.Type == "activity.xp" {
			t.Fatal("unsupported per-kill XP emitted")
		}
	}
	for _, kind := range []string{"activity.complete", "activity.results", "strike.quest.credit"} {
		if counts[kind] != 1 {
			t.Fatalf("%s emitted %d times", kind, counts[kind])
		}
	}
}
