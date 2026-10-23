package game_test

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Explicit reconstructed demand remains separate from the independently pinned
// raw member templates exercised by the BAP serving tests.
var spireQuotas = map[string]map[string][]int{
	"ambush-1": {"sq_wave_1_b": {1, 1, 1, 1}},
	"ambush-2": {"sq_wave_2_a": {2, 2}, "sq_wave_2_b": {1, 3}},
	"ambush-3": {"sq_wave_3_a": {2, 2}, "sq_wave_3_b": {1, 1, 2}},
	"preboss":  {"sq_preboss1": {3}, "sq_preboss2": {1, 1, 2}},
}

func spireClear(send func(string, map[string]any), stage string) {
	for name, quota := range spireQuotas[stage] {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
	}
}

func spireKill(send func(string, map[string]any), name string, serial int) {
	send("strike.actor", map[string]any{"name": name, "sequence": 10, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 15, "retired": false})
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true,
		"terminalSerial": serial, "currentLifetimeSequence": 10})
	send("strike.actor", map[string]any{"name": name, "sequence": 11, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func spireTower(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.GardensSpireDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "rubicon"})
	send("strike.trigger", map[string]any{"name": "rubicon"})
	send("strike.scene.ready", map[string]any{"id": "mesa"})
	send("strike.trigger", map[string]any{"name": "mesa"})
	return run, send
}

func spireAmbush(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := spireTower(t)
	send("strike.interaction", map[string]any{"name": "tower"})
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.trigger", map[string]any{"name": "gatehouse"})
	send("strike.trigger", map[string]any{"name": "wall"})
	return run, send
}

func spireWarbase(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := spireAmbush(t)
	for index, name := range []string{"wave1-psion1", "wave1-psion2", "wave1-leg1", "wave1-leg2"} {
		spireKill(send, name, 101+index)
	}
	spireClear(send, "ambush-1")
	spireClear(send, "ambush-2")
	spireClear(send, "ambush-3")
	send("strike.interaction", map[string]any{"name": "gate"})
	send("strike.scene.ready", map[string]any{"id": "warbase"})
	send("strike.trigger", map[string]any{"name": "warbase"})
	for _, name := range []string{"bridge-close", "bridge-spawn", "bridge-second", "preboss"} {
		send("strike.trigger", map[string]any{"name": name})
	}
	return run, send
}

func spirePrimus(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := spireWarbase(t)
	spireClear(send, "preboss")
	send("strike.trigger", map[string]any{"name": "ascend"})
	send("strike.interaction", map[string]any{"name": "wake"})
	return run, send
}

func TestGardensSpireTowerRequiresBothActualPassagesAndRepeatIsNoop(t *testing.T) {
	run, send := authoredMissionTrial(t, game.GardensSpireDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "mesa"})
	send("strike.trigger", map[string]any{"name": "mesa"})
	send("strike.interaction", map[string]any{"name": "tower"})
	if state := run.Snapshot().State; state["towerScanned"] == true || state["mesaReached"] == true {
		t.Fatal("future scene manufactured Rubicon passage", state)
	}
	send("strike.scene.ready", map[string]any{"id": "rubicon"})
	send("strike.trigger", map[string]any{"name": "rubicon", "epoch": -1})
	send("strike.trigger", map[string]any{"name": "rubicon"})
	send("strike.scene.ready", map[string]any{"id": "mesa"})
	send("strike.interaction", map[string]any{"name": "tower"})
	if run.Snapshot().State["towerScanned"] == true {
		t.Fatal("Rubicon alone enabled the tower")
	}
	send("strike.trigger", map[string]any{"name": "mesa"})
	send("strike.interaction", map[string]any{"name": "tower"})
	before := run.Snapshot()
	send("strike.interaction", map[string]any{"name": "tower"})
	send("strike.interaction", map[string]any{"name": "claim"})
	if after := run.Snapshot(); before.State["towerScanned"] != true || !reflect.DeepEqual(before.State, after.State) || !reflect.DeepEqual(before.Pending, after.Pending) {
		t.Fatal("repeat or future interaction changed the earned tower transition", after)
	}
}

func TestGardensSpireAmbushRequiresFixedActorsAndPositiveCurrentQuotas(t *testing.T) {
	run, send := spireAmbush(t)
	spireClear(send, "ambush-2")
	spireClear(send, "ambush-1")
	send("strike.interaction", map[string]any{"name": "gate"})
	if run.Snapshot().State["phase"] != "ambush-1" {
		t.Fatal("squad alone skipped the four fixed actors")
	}
	for index, name := range []string{"wave1-psion1", "wave1-psion2", "wave1-leg1"} {
		spireKill(send, name, 101+index)
	}
	if run.Snapshot().State["phase"] != "ambush-1" {
		t.Fatal("partial fixed actors cleared the first wave")
	}
	spireKill(send, "wave1-leg2", 104)
	if run.Snapshot().State["phase"] != "ambush-2" {
		t.Fatal("first current-life four actors and squad did not advance")
	}
	send("strike.squad", map[string]any{"name": "sq_wave_2_a", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "quota": []int{0, 0}, "consumedByTemplate": []int{0, 0}})
	if run.Snapshot().State["clearedGroups"].(map[string]any)["sq_wave_2_a"] == true {
		t.Fatal("zero demand earned a clear")
	}
	// The zero-demand report used sequence1; a new legitimate observation uses2.
	for name, quota := range spireQuotas["ambush-2"] {
		send("strike.squad", map[string]any{"name": name, "sequence": 2, "generation": 1,
			"authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
	}
	spireClear(send, "ambush-3")
	if run.Snapshot().State["phase"] != "gate" || run.Snapshot().State["gateScanned"] == true {
		t.Fatal("wave clearance manufactured the gate interaction")
	}
}

func TestGardensSpireAscendRequiresRealVolumeAndDoesNotRestartPreboss(t *testing.T) {
	run, send := spireWarbase(t)
	before := run.Snapshot()
	send("strike.trigger", map[string]any{"name": "ascend"})
	after := run.Snapshot()
	if after.State["ascended"] != true || after.State["prebossCleared"] == true || after.State["phase"] != "preboss" ||
		len(after.Pending) != len(before.Pending)+2 || after.Pending[len(after.Pending)-1].Objective != "refresh" ||
		after.Pending[len(before.Pending)].Objective != "presentation/seq_d_o3_s06" {
		t.Fatal("early actual ascent restarted or skipped the active combat", after)
	}
	spireClear(send, "preboss")
	if run.Snapshot().State["phase"] != "wake" {
		t.Fatal("earned ascent and combat did not expose the Eye")
	}
}

func TestGardensSpireFullHealthPrimusNeedsNewerRetirementThenActualClaim(t *testing.T) {
	run, send := spirePrimus(t)
	send("strike.actor", map[string]any{"name": "primus", "sequence": 10, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 15, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "primus", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true,
		"terminalSerial": 501, "currentLifetimeSequence": 10})
	if run.Snapshot().State["primusDefeated"] == true {
		t.Fatal("terminal lacked its newer native retirement")
	}
	send("strike.actor", map[string]any{"name": "primus", "sequence": 11, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	if state := run.Snapshot().State; state["phase"] != "claim" || state["completed"] == true || state["bossWaveA"] == true {
		t.Fatal("full-health one-shot invented intermediate waves or final interaction", state)
	}
	send("strike.interaction", map[string]any{"name": "claim"})
	before := run.Snapshot()
	send("strike.interaction", map[string]any{"name": "claim"})
	send("mission.countdown.elapsed", nil)
	complete := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			complete++
		}
	}
	if before.State["completed"] != true || run.Snapshot().State["phase"] != "postgame" || complete != 1 {
		t.Fatal("claim/results completion was absent or repeated")
	}
}

func TestGardensSpireHealthMilestonesRequireFreshOwnedBodyAndFireOnce(t *testing.T) {
	run, send := spirePrimus(t)
	send("strike.actor", map[string]any{"name": "primus", "sequence": 10, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 15, "retired": false})
	send("strike.actor", map[string]any{"name": "primus", "sequence": 11, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 11, "retired": false, "epoch": -1})
	if run.Snapshot().State["bossWaveA"] == true {
		t.Fatal("stale observation started a health wave")
	}
	send("strike.actor", map[string]any{"name": "primus", "sequence": 12, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 11, "retired": false})
	send("strike.actor", map[string]any{"name": "primus", "sequence": 13, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 6, "retired": false})
	before := run.Snapshot()
	send("strike.actor", map[string]any{"name": "primus", "sequence": 13, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 6, "retired": false})
	if state := run.Snapshot(); state.State["bossWaveA"] != true || state.State["bossWaveB"] != true ||
		!reflect.DeepEqual(before.State, state.State) || !reflect.DeepEqual(before.Pending, state.Pending) {
		t.Fatal("fresh milestones did not remain idempotent", state)
	}
}

func TestGardensSpireObservationRestartPreservesEarnedFactsWithoutOldTerminal(t *testing.T) {
	run, send := spirePrimus(t)
	send("strike.observation.restarted", nil)
	send("strike.actor.killed", map[string]any{"name": "primus", "killed": true, "authorityGeneration": 1})
	send("strike.scene.ready", map[string]any{"id": "warbase"})
	state := run.Snapshot().State
	if state["towerScanned"] != true || state["gateScanned"] != true || state["prebossCleared"] != true || state["wakeScanned"] != true ||
		state["primusDefeated"] == true || state["phase"] != "primus" {
		t.Fatal("readmission replayed earned progress or accepted stale actor proof", state)
	}
}
