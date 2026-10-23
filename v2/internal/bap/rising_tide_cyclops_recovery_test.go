package bap

import (
	"encoding/hex"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func risingTideCyclopsRecoverySense(t *testing.T, outer *gateObjectTrial, key StorySensorKey, generation, sequence uint32, retired bool) {
	t.Helper()
	vitality := uint64(14)
	if retired {
		vitality = 0
	}
	body := aKellRisingActorSense(t, key, generation, sequence, vitality, retired)
	writeMSBUintBits(body, 0, 10, uint64(outer.primary.restorationWire().sensorEpoch)<<1)
	runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, SAKind06, body, 0))
}

func TestRisingTideCyclopsRecoveryQualifiesEachProofLossBoundary(t *testing.T) {
	for _, boundary := range []string{"departure-return", "legacy-respawn", "cancelled-proposal", "committed-retry", "failed-write"} {
		t.Run(boundary, func(t *testing.T) {
			outer, direct := risingTideNativeInputTrial(t, false)
			key := direct.keys[0]
			before := risingTideCyclopsRecoveryPublished(t, outer, key)
			risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 100, false)
			risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 101, true)
			switch boundary {
			case "departure-return":
				for index, current := range []int32{144, 96} {
					var w SchemaBitWriter
					w.WriteBit(true)
					writeWorldDelta(&w, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
						Ordinal: current, Index: current, Hash: EmptyDefinitionHash, Kind: 1}}})
					runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0))
					runTriggerAdmissionRequest(t, outer.primary, startupPlayerSensorRequest(t,
						SelectedAccountRequest{ServiceToken: outer.primary.serviceToken}, outer.primary.selectedCore.primaryPlayerSensorKey(),
						current>>3, uint32(200+index), true, true))
				}
			case "legacy-respawn":
				risingTideGateRecoveryEvent(t, outer, "legacy-interruption", "combat.report", map[string]any{"kind": "death", "solo": true})
				risingTideGateRecoveryEvent(t, outer, "legacy-respawn", "player.respawned", nil)
			case "cancelled-proposal":
				risingTideGateRecoveryEvent(t, outer, "pending-wipe", "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
				risingTideGateRecoveryEvent(t, outer, "cancel-wipe", "player.respawned", map[string]any{"checkpointCancelled": true})
			case "committed-retry":
				risingTideGateRecoveryEvent(t, outer, "pending-wipe", "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
				epoch := outer.activity.game.Snapshot().State["sceneEpoch"].(float64)
				risingTideGateRecoveryEvent(t, outer, "committed-wipe", "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
			case "failed-write":
				risingTideGateRecoveryEvent(t, outer, "observer", "strike.observation.restarted", nil)
				state := outer.activity.game.Snapshot().State
				if err := outer.activity.game.Dispatch(t.Context(), game.Event{ID: "failed-restore", Type: "strike.scene.ready", Data: map[string]any{
					"id": "lobby", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				}}); err != nil {
					t.Fatal(err)
				}
				connection := outer.primary.conn.(*storyPartialWriteConn)
				connection.fail = true
				if err := outer.activity.drain(t.Context()); err == nil {
					t.Fatal("control did not fail actual restore write")
				}
				if !reflect.DeepEqual(before, outer.primary.selectedCore.MissionAuthority[key]) || len(outer.activity.game.Snapshot().Pending) == 0 {
					t.Fatal("failed publication mutated authority or consumed recovery")
				}
				connection.fail = false
				if err := outer.activity.drain(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			after := risingTideCyclopsRecoveryPublished(t, outer, key)
			refight := boundary != "cancelled-proposal"
			if !after.Enabled || refight && *after.Generation <= *before.Generation || !refight && !reflect.DeepEqual(before, after) {
				t.Fatal("boundary changed survivor/cancel policy or lost unavailable actor", before, after)
			}
			if state := outer.activity.game.Snapshot().State; state["cyclopsDefeated"] == true || state["northCleared"] != true || state["gatesCleared"] == true {
				t.Fatal("Cyclops recovery changed independent earned or future milestones", state)
			}
		})
	}
}

func TestRisingTideRetiredCyclopsReplacementWaitsForPlaying(t *testing.T) {
	outer, direct, main := risingTideNativeInputSetup(t, false, true)
	key := direct.keys[0]
	before := risingTideCyclopsRecoveryPublished(t, outer, key)
	risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 100, false)
	risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 101, true)
	old := outer.primary
	old.closed.Store(true)
	replacement, join := admitTriggerReporter(t, main, t.Name()+"/replacement", 19904)
	if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
		t.Fatal("test did not construct a supported replacement")
	}
	outer.primary = replacement
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, replacement, request)
		if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	goal := replacement.selectedCore.Load.Goal
	if goal.Index != 96 {
		t.Fatal("replacement lost earned Lobby", goal)
	}
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 96, Index: 96, Hash: EmptyDefinitionHash, Kind: 1}}})
	advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	advance(startupLoadRequest(join, 3, goal))
	advance(startupLoadRequest(join, 0, goal))
	advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 12, 200, true, false))
	if ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState); replacement.selectedCore.Story.Started || *ready.Generation != *before.Generation {
		t.Fatal("Ready-only replacement refought Cyclops", before, ready)
	}
	advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 12, 201, true, true))
	after := risingTideCyclopsRecoveryPublished(t, outer, key)
	if !after.Enabled || *after.Generation <= *before.Generation {
		t.Fatal("Playing replacement retained unavailable Cyclops", before, after)
	}
}

func TestRisingTideEarnedCyclopsDeathSurvivesObserverReset(t *testing.T) {
	outer, direct := risingTideNativeInputTrial(t, false)
	key := direct.keys[0]
	before := risingTideCyclopsRecoveryPublished(t, outer, key)
	risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 100, false)
	terminal := risingTideCyclopsRecoveryTerminal(t, 700)
	runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, terminal.Kind, terminal.Body, 0))
	risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 101, true)
	if outer.activity.game.Snapshot().State["cyclopsDefeated"] != true {
		t.Fatal("control lacks complete native special terminal")
	}
	risingTideGateRecoveryEvent(t, outer, "earned-observer", "strike.observation.restarted", nil)
	risingTideGateRecoveryEvent(t, outer, "earned-scene", "strike.scene.ready", map[string]any{"id": "lobby"})
	after := risingTideCyclopsRecoveryPublished(t, outer, key)
	if after.Enabled || *after.Generation != *before.Generation {
		t.Fatal("earned Cyclops revived", before, after)
	}
}

func risingTideCyclopsRecoveryTerminal(t *testing.T, serial uint32) SelectedAccountRequest {
	t.Helper()
	for _, frame := range loadCyclopsTerminalFixture(t).Frames {
		if frame.RequestKind != SAIncident {
			continue
		}
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		return risingTideEncodeTerminalContext(t, body, 12, serial)
	}
	t.Fatal("independent native Cyclops fixture has no terminal")
	return SelectedAccountRequest{}
}

func risingTideCyclopsRecoveryPublished(t *testing.T, outer *gateObjectTrial, key StorySensorKey) ActorSensorState {
	t.Helper()
	state, ok := outer.activity.publishedStrikeCaptureAuthority(outer.primary, outer.primary.selectedCore, key).(ActorSensorState)
	if !ok || state.Generation == nil || *state.Generation == 0 {
		t.Fatal("Cyclops has no successfully published current life", key, state)
	}
	return state
}

func TestRisingTideCyclopsRecoveryRetainsLiveAndRefightsOnlyUnavailableLife(t *testing.T) {
	for _, retired := range []bool{false, true} {
		t.Run(map[bool]string{false: "live", true: "retired"}[retired], func(t *testing.T) {
			outer, direct := risingTideNativeInputTrial(t, false)
			key := direct.keys[0]
			before := risingTideCyclopsRecoveryPublished(t, outer, key)
			parent := StorySensorKey{key.Key, 1, 24}
			for _, actor := range risingTideFixedActors {
				if actor.ID == "cyclops" {
					var err error
					parent, err = (storySensorCommand{Registry: actor.Registry, Family: 1, Name: actor.Squad}).sensorKey("rising-tide")
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			beforeParent := outer.primary.selectedCore.MissionAuthority[parent]
			risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 100, false)
			if retired {
				risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 101, true)
			}
			risingTideGateRecoveryEvent(t, outer, "cyclops-observer", "strike.observation.restarted", nil)
			risingTideGateRecoveryEvent(t, outer, "cyclops-scene", "strike.scene.ready", map[string]any{"id": "lobby"})
			after := risingTideCyclopsRecoveryPublished(t, outer, key)
			if !after.Enabled || retired && *after.Generation <= *before.Generation || !retired && !reflect.DeepEqual(before, after) {
				t.Fatal("Cyclops proof loss retained unavailable actor or restarted survivor", before, after)
			}
			if !reflect.DeepEqual(beforeParent, outer.primary.selectedCore.MissionAuthority[parent]) {
				t.Fatal("unique actor refight changed parent routing")
			}
			if !retired {
				return
			}
			risingTideGateRecoveryEvent(t, outer, "cyclops-observer-again", "strike.observation.restarted", nil)
			risingTideGateRecoveryEvent(t, outer, "cyclops-scene-again", "strike.scene.ready", map[string]any{"id": "lobby"})
			if !reflect.DeepEqual(after, risingTideCyclopsRecoveryPublished(t, outer, key)) {
				t.Fatal("stale retired flag restarted renewed Cyclops twice")
			}
			oldTerminal := risingTideCyclopsRecoveryTerminal(t, 700)
			runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, oldTerminal.Kind, oldTerminal.Body, 0))
			risingTideCyclopsRecoverySense(t, outer, key, *before.Generation, 102, true)
			if outer.activity.game.Snapshot().State["cyclopsDefeated"] == true {
				t.Fatal("old terminal/getter completed new Cyclops life")
			}
			risingTideCyclopsRecoverySense(t, outer, key, *after.Generation, 200, false)
			terminal := risingTideCyclopsRecoveryTerminal(t, 701)
			runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, terminal.Kind, terminal.Body, 0))
			risingTideCyclopsRecoverySense(t, outer, key, *after.Generation, 201, true)
			if outer.activity.game.Snapshot().State["cyclopsDefeated"] != true {
				t.Fatal("fresh actual special terminal did not complete recoverable Cyclops")
			}
		})
	}
}
