package bap

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func localTargetSurvivorTrial(t *testing.T) darknessParticipantTrial {
	t.Helper()
	trials := darknessPairTrial(t)
	// darknessPairTrial stops the admission publisher while it settles its
	// explicit unit admission. This regression continues through ordinary C15
	// publication after reset, so give that same owner a live publication context.
	trials[0].session.mu.Lock()
	trials[0].session.selectedCore.Publication.ctx = nil
	trials[0].session.selectedCore.Publication.cancel = nil
	trials[0].session.mu.Unlock()
	// Admit the retained native reset's exact64/f6b24ff4 reference through
	// Current/F12 before the peer travels. The generic source fixture uses its
	// catalog state hash; a different reference must not satisfy native Goal.
	current := phaseSceneReferenceForTest(t, "dark-within", 64)
	current.Hash = 0xf6b24ff4
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: current}})
	runTriggerAdmissionRequest(t, trials[0].session, NewSelectedAccountRequest(trials[0].session.currentServiceToken(), SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	feedbackObservedMissionScene(t, trials[0], 2, true)
	for _, trial := range trials {
		observeMissionScene(t, trial)
		trial.reconcile(t)
	}
	enterObservedMissionScene(t, trials[1], 48, 2, true)
	departRestrictionPeer(t, trials[0], trials[1])
	return trials[0]
}

func localTargetStopCountdown(t *testing.T, trial darknessParticipantTrial) {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if timer := trial.activity.checkpoint.timer; timer != nil {
		timer.Stop()
		trial.activity.checkpoint.timer = nil
	}
}

func TestLocalCheckpointTargetActualNativeReloadAndFreshRearm(t *testing.T) {
	trial := localTargetSurvivorTrial(t)
	participantRestrictionEvent(t, trial, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	participantRestrictionEvent(t, trial, "interaction.evidence", map[string]any{"incident": 2934})
	fallbackDeath(t, trial, 0x982)
	localTargetStopCountdown(t, trial)
	original := trial.activity.game.Snapshot().State
	if original["scene"] != "route-6-0" || original["phase"] != "deploy_ghost" || original["interrupted"] != true {
		t.Fatal("target lost original traversal/earned state", original)
	}
	trial.activity.mu.Lock()
	err := trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.session)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if trial.wipe(t).RespawnRestricted {
		t.Fatal("real reset did not deliver restriction OFF")
	}
	raw, err := os.ReadFile("testdata/dark-within-native-reset.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "b475e214f90c752b42efdb98c6537032fa606b977bcf8f78a7ba2ed1fe72520f" {
		t.Fatal("accepted native reset fixture changed", err)
	}
	var fixture struct{ Packets []sparseCheckpointPacket }
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, packet := range fixture.Packets {
		body := packet.body(t)
		if err := trial.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(trial.session.currentServiceToken(), packet.Kind, body, 0)); err != nil {
			authority, _ := decodeWorldAuthority(body)
			transition, _ := ParseWorldSliceTransitionState(authority.SliceTransitionState)
			t.Fatalf("native reset frame%d kind%x: %v (source target index%d hash%08x phase%d; fixture target index%d hash%08x)", packet.Frame, packet.Kind, err, transition.Reference.Index, transition.Reference.Hash, transition.Phase, trial.activity.checkpoint.state.current.Index, trial.activity.checkpoint.state.current.Hash)
		}
		if packet.Frame < 1247 && trial.wipe(t).RespawnRestricted {
			t.Fatal("restriction rearmed before fresh actual reset F12", packet.Frame)
		}
	}
	state := trial.activity.game.Snapshot().State
	if state["scene"] != "lunar" || state["sceneEpoch"] != original["sceneEpoch"].(float64)+1 || state["interrupted"] != false ||
		state["phase"] != "deploy_ghost" || len(state["ghost"].(map[string]any)) != 0 {
		t.Fatal("actual completed native reload did not reconstruct exactly its local target", state)
	}
	if !trial.wipe(t).RespawnRestricted || !trial.activity.effectiveRespawnRestriction(trial.session) {
		t.Fatal("fresh actual reset life did not rearm")
	}
	retries := fallbackLifecycleTrial(t, trial).events(t, "strike.checkpoint.retry")
	if len(retries) != 1 {
		t.Fatal("actual source reset did not retry exactly once", len(retries))
	}
}

func TestCheckpointTargetForeignRespawnKeepsInterruption(t *testing.T) {
	for _, modern := range []bool{false, true} {
		for _, factory := range []struct {
			name       string
			definition activityDefinition
			spec       authoredStrikeSpec
			scene      string
			index      int32
		}{
			{"will", willOfCrotaDefinition(), willOfCrotaSpec(), "terrestrial", 72},
			{"undying", ordinaryUndyingMindPolicy().definition(271, 20), ordinaryUndyingMindPolicy().spec(), "lower", 104},
		} {
			t.Run(fmt.Sprintf("%s/modern=%t", factory.name, modern), func(t *testing.T) {
				trial := newEarnedCheckpointTrial(t, factory.definition, factory.spec)
				trial.send("strike.scene.ready", map[string]any{"id": factory.scene})
				state := trial.runtime.Snapshot().State
				death := map[string]any{"kind": "death", "solo": true}
				if modern {
					death["checkpointWipe"] = true
					death["checkpointTarget"] = map[string]any{"scene": factory.scene, "index": factory.index, "phase": state["phase"], "epoch": state["sceneEpoch"]}
				}
				trial.send("combat.report", death)
				before := trial.runtime.Snapshot()
				if before.State["interrupted"] != true {
					t.Fatal("fixture did not interrupt", before.State)
				}
				for _, event := range []map[string]any{{"scene": "foreign", "epoch": before.State["sceneEpoch"]}, {"scene": factory.scene, "epoch": before.State["sceneEpoch"].(float64) - 1}} {
					trial.send("player.respawned", event)
					after := trial.runtime.Snapshot()
					if !reflect.DeepEqual(before.State, after.State) || len(before.Pending) != len(after.Pending) {
						t.Fatal("foreign/stale unmarked respawn changed target", event, after.State)
					}
				}
				trial.send("player.respawned", map[string]any{"scene": factory.scene, "epoch": before.State["sceneEpoch"], "checkpointCancelled": true})
				if trial.runtime.Snapshot().State["interrupted"] != false {
					t.Fatal("exact marked cancellation failed")
				}
			})
		}
	}
}

func TestShadowThiefEarnedBoardingTargetHasRecovery(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, shadowThiefDefinition(), shadowThiefSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "warrens"})
	trial.clear("sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right")
	for _, v := range []int{14, 10} {
		trial.send("strike.actor", map[string]any{"name": "warrens-taniks", "generation": 4, "authorityGeneration": 4, "bodyVitality": v, "retired": false})
	}
	state := trial.runtime.Snapshot().State
	if state["phase"] != "board" || state["boardingEarned"] != true {
		t.Fatal("boarding gate was not earned", state)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("new board eligibility changed an unstamped historical death")
	}
	target := map[string]any{"scene": "warrens", "index": 64, "phase": "board", "epoch": state["sceneEpoch"]}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true, "checkpointTarget": target})
	before := trial.runtime.Snapshot()
	if before.State["interrupted"] != true {
		t.Fatal("qualified boarding death did not interrupt")
	}
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	after := trial.runtime.Snapshot()
	delete(before.State, "checkpointTarget")
	before.State["interrupted"] = false
	if !reflect.DeepEqual(before.State, after.State) || len(before.Pending) != len(after.Pending) {
		t.Fatal("boarding cancel changed live lift or earned state", after.State)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true, "checkpointTarget": target})
	core, commands := trial.resetRetry(64)
	if state := trial.runtime.Snapshot().State; state["boardingEarned"] != true || state["phase"] != "board" {
		t.Fatal("boarding retry lost earned gate", state)
	}
	expected := []string{
		"encounter.activate/music/stop",
		"encounter.activate/lift-open",
		"objective.activate/board",
		"encounter.activate/music/first-taniks",
	}
	if !reflect.DeepEqual(earnedCheckpointObjectives(commands), expected) {
		t.Fatal("boarding retry respawned defeated Taniks", commands)
	}
	for _, name := range []string{"o_teleporter_destination", "o_teleporter_phantom", "o_teleporter_gravlift", "o_teleporter_destination_1", "o_teleporter_destination_2", "o_teleporter_illum"} {
		key := earnedCheckpointSensor(t, "shadow-thief", shadowWarrens, name, 4)
		object, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || !object.Enabled {
			t.Fatal("cold retry left an earned lift controller closed", name)
		}
	}
}

func TestCheckpointTargetForcedFailureSupersedesDeathPhase(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, shadowCallDefinition(), shadowCallSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": 1000})
	state := trial.runtime.Snapshot().State
	target := map[string]any{"scene": "spire", "index": 8, "phase": state["phase"], "epoch": state["sceneEpoch"]}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": target})
	trial.send("strike.shadow.elapsed", map[string]any{"deadline": float64(241000), "atUnixMilli": 241000})
	state = trial.runtime.Snapshot().State
	if state["checkpointRequired"] != true || state["phase"] != "failed" || state["checkpointTarget"] == nil {
		t.Fatal("real deadline did not supersede pending death", state)
	}
	a := &activityInstance{policy: &trial.activity, kind: trial.activity.Kind}
	local := &missionCheckpointTarget{participant: missionCheckpointParticipant{activity: a, sceneEpoch: uint64(state["sceneEpoch"].(float64)), current: bubbleReference{Index: 8}}, scene: "spire", phase: "ascent"}
	if !local.matchesJournal(state) {
		t.Fatal("registered forced phase rejected original exact target", state)
	}
	state["phase"] = "foreign-failure"
	if local.matchesJournal(state) {
		t.Fatal("forced flag bypassed target's registered phase contract")
	}
	state["phase"] = "failed"
	state["checkpointRequired"] = false
	if local.matchesJournal(state) {
		t.Fatal("ordinary phase drift reused previous death target")
	}
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	if trial.runtime.Snapshot().State["checkpointRequired"] != true {
		t.Fatal("personal respawn cancelled real terminal failure")
	}
	trial.resetRetry(8)
	if state := trial.runtime.Snapshot().State; state["checkpointRequired"] != false || state["phase"] != "waiting" || state["checkpointTarget"] != nil {
		t.Fatal("actual retry did not retire forced target", state)
	}
}
