package game_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func echoWallObject(trial *echoWindowTrial, index int, live bool, overrides map[string]any) {
	trial.t.Helper()
	names := []string{"wall_0_object", "wall_1_object"}
	data := map[string]any{"name": names[index], "generation": 2, "authorityGeneration": 2, "hasLiveEntity": live}
	for key, value := range overrides {
		data[key] = value
	}
	trial.send("strike.object", data)
}

func echoWallEndpoint(trial *echoWindowTrial, index int, target float64, revision int, overrides map[string]any) {
	trial.t.Helper()
	names := []string{"wall_0", "wall_1"}
	data := map[string]any{"name": names[index], "authorityTarget": target, "authorityRevision": revision,
		"motionCurrent": target, "appliedRevision": revision}
	for key, value := range overrides {
		if value == nil {
			delete(data, key)
		} else {
			data[key] = value
		}
	}
	trial.send("strike.device", data)
}

func newEchoWallTrial(t *testing.T) *echoWindowTrial {
	t.Helper()
	trial := newEchoWindowTrial(t)
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, nil)
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	if state := trial.instance.Snapshot().State; state["bossWallMotionActive"] != true ||
		trial.count("encounter.activate", "boss_wall_0") != 1 || trial.count("encounter.activate", "boss_wall_1") != 1 {
		t.Fatal("fresh owned later pickup and both native walls did not start motion", state)
	}
	return trial
}

func TestEchoWallsWaitForEarnedLaterCarryAndBothLiveAllocations(t *testing.T) {
	trial := newEchoBossTrial(t)
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, nil)
	echoOwnedBossCarry(trial, "boss_deposit_0_carry", 2, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 0 {
		t.Fatal("first charge or summon began the reconstructed later wall phase")
	}
	trial.deposit("boss_deposit_0", 2, 2)
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 0 {
		t.Fatal("first carry request survived delivery and started motion without a later pickup")
	}
	for _, invalid := range []map[string]any{{"parentIsSelectedCharacter": false}, {"hasParent": false},
		{"hasLiveEntity": false}, {"generation": 1}, {"epoch": -1}, {"observationEpoch": -1}} {
		echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, invalid)
	}
	echoOwnedBossCarry(trial, "boss_deposit_2_carry", 2, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 0 {
		t.Fatal("foreign, stale or noncurrent carrier began wall motion")
	}
	trial.send("strike.observation.restarted", nil)
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, map[string]any{"generation": 1})
	if trial.count("encounter.activate", "boss_wall_0") != 0 {
		t.Fatal("one live wall plus old-generation second wall began motion")
	}
	echoWallObject(trial, 1, true, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 1 || trial.count("encounter.activate", "boss_wall_1") != 1 {
		t.Fatal("pending genuine pickup did not start after both current walls reported live")
	}
}

func TestEchoWallsRenewOnlyFromCurrentRevisionEndpoint(t *testing.T) {
	trial := newEchoWallTrial(t)
	for _, invalid := range []map[string]any{{"appliedRevision": 1}, {"appliedRevision": nil},
		{"motionCurrent": 0.9}, {"motionCurrent": nil}, {"authorityTarget": 0.0},
		{"epoch": -1}, {"observationEpoch": -1}, {"sequence": 0}, {"motionCurrent": 2.0}} {
		echoWallEndpoint(trial, 0, 1, 2, invalid)
	}
	if trial.count("encounter.activate", "boss_wall_0") != 1 {
		t.Fatal("invalid report or partial current/revision renewed motion")
	}
	echoWallEndpoint(trial, 0, 1, 2, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 1 || trial.count("encounter.activate", "boss_wall_1") != 1 {
		t.Fatal("one endpoint reversed before its paired wall finished")
	}
	// Each clip acknowledges its own revision, which need not be equal.
	echoWallEndpoint(trial, 1, 0, 7, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 2 || trial.count("encounter.activate", "boss_wall_1") != 2 {
		t.Fatal("both current endpoints did not renew the complementary pair")
	}
	// Current=0 before the new revision witness must not seed its endpoint.
	echoWallEndpoint(trial, 0, 0, 3, map[string]any{"appliedRevision": nil})
	echoWallEndpoint(trial, 1, 1, 8, nil)
	echoWallEndpoint(trial, 0, 0, 3, map[string]any{"motionCurrent": nil})
	if trial.count("encounter.activate", "boss_wall_0") != 2 {
		t.Fatal("pre-ACK current was reused as a later revision endpoint")
	}
	echoWallEndpoint(trial, 0, 0, 3, map[string]any{"appliedRevision": nil})
	if trial.count("encounter.activate", "boss_wall_0") != 3 {
		t.Fatal("sparse current after an explicit current-revision ACK did not finish the leg")
	}
	echoWallEndpoint(trial, 0, 0, 3, nil)
	echoWallEndpoint(trial, 0, 1, 2, map[string]any{"sequence": 1})
	if trial.count("encounter.activate", "boss_wall_0") != 3 {
		t.Fatal("old leg or sequence repeated a motion revision")
	}
}

func TestEchoWallsContinueAcrossDropDeliveryAndWindowExpiry(t *testing.T) {
	trial := newEchoWallTrial(t)
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, map[string]any{"hasParent": false})
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	trial.deposit("boss_deposit_1", 2, 2)
	state := trial.instance.Snapshot().State
	trial.now = int64(state["bossWindowDeadline"].(float64))
	trial.send("strike.boss.window.elapsed", map[string]any{"deadline": state["bossWindowDeadline"], "revision": state["bossWindowRevision"]})
	echoOwnedBossCarry(trial, "boss_deposit_2_carry", 2, nil)
	if trial.instance.Snapshot().State["bossWallMotionActive"] != true || trial.count("encounter.activate", "boss_wall_0") != 1 {
		t.Fatal("drop, regrasp, delivery or damage-window expiry paused or restarted the moving divider")
	}
	echoWallEndpoint(trial, 0, 1, 2, nil)
	echoWallEndpoint(trial, 1, 0, 2, nil)
	if trial.count("encounter.activate", "boss_wall_1") != 2 {
		t.Fatal("episode did not continue at the next native endpoint")
	}
}

func TestEchoWallsRequireFreshWitnessesAfterObservationAndSceneRestart(t *testing.T) {
	trial := newEchoWallTrial(t)
	state := trial.instance.Snapshot().State
	oldObservation, oldEpoch := state["observationEpoch"], state["sceneEpoch"]
	trial.send("strike.observation.restarted", nil)
	echoWallEndpoint(trial, 0, 1, 2, map[string]any{"observationEpoch": oldObservation})
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, nil)
	echoWallEndpoint(trial, 0, 1, 2, nil)
	echoWallEndpoint(trial, 1, 0, 2, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 1 {
		t.Fatal("device ACK restarted a suspended episode without a new owned pickup")
	}
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	echoWallEndpoint(trial, 0, 1, 2, nil)
	if trial.count("encounter.activate", "boss_wall_0") != 2 {
		t.Fatal("fresh carry did not consume the current retained endpoint exactly once")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoWallEndpoint(trial, 1, 0, 2, map[string]any{"epoch": oldEpoch})
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	if trial.instance.Snapshot().State["bossWallMotionActive"] != false {
		t.Fatal("reentry borrowed old wall allocation witnesses")
	}
}

func TestEchoWallAllocationLossRetiresAttemptWithoutGatingCarry(t *testing.T) {
	trial := newEchoWallTrial(t)
	echoWallObject(trial, 0, false, map[string]any{"generation": 1})
	if trial.count("encounter.activate", "boss_walls_retire") != 0 {
		t.Fatal("old-generation or omitted allocation was treated as live loss")
	}
	echoWallObject(trial, 0, false, nil)
	echoWallObject(trial, 0, false, nil)
	trial.deposit("boss_deposit_1", 2, 2)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, nil)
	echoOwnedBossCarry(trial, "boss_deposit_2_carry", 2, nil)
	state := trial.instance.Snapshot().State
	if trial.count("encounter.activate", "boss_walls_retire") != 1 || state["bossWallsRetired"] != true ||
		state["bossWallMotionActive"] != false || state["bossRoute"] != float64(2) || state["bossCycle"] != float64(2) {
		t.Fatal("allocation-loss fallback repeated, recreated a collider or blocked the real delivery", state)
	}
}

func TestEchoLegacyEqualWallTargetsRetireOnOwnedPickupAfterReentry(t *testing.T) {
	trial := newEchoWindowTrial(t)
	saved := trial.instance.Snapshot()
	saved.State["bossWallsStarted"] = true
	saved.State["bossWallTargets"] = []any{float64(1), float64(1)}
	saved.State["bossWallMotionActive"] = false
	saved.State["bossWallMotionRequested"] = false
	saved.Pending = nil
	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	trial.instance, err = game.OpenDefinition(t.Context(), saved.ID, saved.Owner, game.EchoChamberDefinition(), &definitionStore{state: raw})
	if err != nil {
		t.Fatal(err)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, nil)
	before := trial.instance.Snapshot().State
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	state := trial.instance.Snapshot().State
	if trial.count("encounter.activate", "boss_walls_retire") != 1 || state["bossWallsRetired"] != true ||
		state["bossWallMotionActive"] != false || trial.count("encounter.activate", "boss_wall_0") != 0 ||
		trial.count("encounter.activate", "boss_wall_1") != 0 {
		t.Fatal("legacy equal targets snapped or started a leg instead of retiring once", state)
	}
	for _, key := range []string{"bossCycle", "bossRoute", "stats", "southernGate", "northernGate", "bossAdmitted"} {
		if !reflect.DeepEqual(before[key], state[key]) {
			t.Fatalf("legacy retirement changed earned %s", key)
		}
	}
	carry := state["objects"].(map[string]any)["boss_deposit_1_carry"].(map[string]any)
	if carry["hasParent"] != true || carry["parentIsSelectedCharacter"] != true {
		t.Fatal("legacy retirement withdrew the actual selected carry", carry)
	}
}

func TestEchoWallDeathWipeAndTerminalRetireWithoutSyntheticProgress(t *testing.T) {
	trial := newEchoWallTrial(t)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	echoWallEndpoint(trial, 0, 1, 2, nil)
	if trial.count("encounter.activate", "boss_walls_retire") != 1 || trial.count("activity.complete", "echo-chamber") != 0 {
		t.Fatal("death did not retire walls or credited completion")
	}
	trial.retry()
	if state := trial.instance.Snapshot().State; state["bossWallsRetired"] != false || state["bossWallsAllocated"] != false || state["bossCycle"] != float64(0) {
		t.Fatal("real new attempt retained old wall motion or progress", state)
	}
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.deposit("initial_deposit", 3, 3)
	if trial.instance.Snapshot().State["bossWallsAllocated"] != true {
		t.Fatal("new earned summon could not allocate fresh walls")
	}
	terminal := newEchoWallTrial(t)
	terminal.send("strike.actor", map[string]any{"name": "restorative_mind", "generation": 2, "authorityGeneration": 2, "retired": false, "bodyVitality": 0})
	terminal.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "killed": true, "requiresDeathWitness": true})
	echoWallEndpoint(terminal, 0, 1, 2, nil)
	if terminal.count("encounter.activate", "boss_walls_retire") != 1 || terminal.count("activity.complete", "echo-chamber") != 1 {
		t.Fatal("walls gated true terminal completion or survived as another motion episode")
	}
}

func TestEchoWallRevisionExhaustionRetiresWithoutBlockingCharge(t *testing.T) {
	trial := newEchoWallTrial(t)
	echoWallEndpoint(trial, 0, 1, 32767, nil)
	trial.deposit("boss_deposit_1", 2, 2)
	state := trial.instance.Snapshot().State
	if trial.count("encounter.activate", "boss_walls_retire") != 1 ||
		state["bossWallsRetired"] != true || state["bossCycle"] != float64(2) || state["bossRoute"] != float64(2) {
		t.Fatal("wire revision exhaustion blocked current charge or attempted another motion", state)
	}
}

func TestEchoSuspendedWallFeedbackRequiresCurrentWitnessesAndOwnedPickup(t *testing.T) {
	trial := newEchoWallTrial(t)
	oldObservation := trial.instance.Snapshot().State["observationEpoch"]
	trial.send("strike.observation.restarted", nil)
	before := trial.count("encounter.activate", "boss_wall_0")
	echoWallEndpoint(trial, 0, 1, 2, nil)
	if views := trial.instance.Snapshot().State["bossWallObservations"].(map[string]any); len(views) != 0 {
		t.Fatal("suspended feedback borrowed old allocation witnesses", views)
	}
	echoWallObject(trial, 0, true, nil)
	echoWallObject(trial, 1, true, nil)
	for _, invalid := range []map[string]any{
		{"observationEpoch": oldObservation}, {"epoch": -1}, {"sequence": 0},
		{"authorityTarget": 0.0}, {"appliedRevision": 1}, {"appliedRevision": nil},
		{"motionCurrent": 2.0},
	} {
		echoWallEndpoint(trial, 0, 1, 2, invalid)
	}
	if views := trial.instance.Snapshot().State["bossWallObservations"].(map[string]any); len(views) != 0 {
		t.Fatal("invalid suspended feedback seeded an endpoint", views)
	}
	echoWallEndpoint(trial, 0, 1, 2, map[string]any{"motionCurrent": 0.5})
	echoWallEndpoint(trial, 0, 1, 2, map[string]any{"appliedRevision": nil})
	echoWallEndpoint(trial, 1, 0, 2, nil)
	if trial.instance.Snapshot().State["bossWallMotionActive"] != false ||
		trial.count("encounter.activate", "boss_wall_0") != before {
		t.Fatal("cached native endpoint renewed before a fresh pickup")
	}
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, map[string]any{"parentIsSelectedCharacter": false})
	if trial.count("encounter.activate", "boss_wall_0") != before {
		t.Fatal("foreign carrier consumed the suspended endpoint")
	}
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	if trial.count("encounter.activate", "boss_wall_0") != before+1 ||
		trial.instance.Snapshot().State["bossWallTargets"].([]any)[0] != float64(0) {
		t.Fatal("fresh pickup failed to consume the acknowledged settled endpoint once")
	}
	echoOwnedBossCarry(trial, "boss_deposit_1_carry", 2, nil)
	echoWallEndpoint(trial, 0, 1, 2, nil)
	if trial.count("encounter.activate", "boss_wall_0") != before+1 {
		t.Fatal("duplicate pickup or old endpoint republished the next leg")
	}
}
