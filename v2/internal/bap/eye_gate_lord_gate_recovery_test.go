package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func gateLordRecoveryEvent(t *testing.T, trial *gateObjectTrial, id, kind string, values map[string]any) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
	for key, value := range values {
		data[key] = value
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func gateLordRecoverySense(t *testing.T, trial *gateObjectTrial, keys []StorySensorKey, generation, sequence uint32, retired bool) {
	t.Helper()
	vitality := uint64(15)
	if retired {
		vitality = 0
	}
	for _, key := range keys {
		body := aKellRisingActorSense(t, key, generation, sequence, vitality, retired)
		writeMSBUintBits(body, 0, 10, uint64(trial.primary.restorationWire().sensorEpoch)<<1)
		runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
	}
}

func gateLordRecoveryGeneration(t *testing.T, trial *gateObjectTrial, keys []StorySensorKey) uint32 {
	t.Helper()
	var generation uint32
	for _, key := range keys {
		actor, ok := trial.activity.publishedStrikeCaptureAuthority(trial.primary, trial.primary.selectedCore, key).(ActorSensorState)
		if !ok || !actor.Enabled || actor.Generation == nil || *actor.Generation == 0 {
			t.Fatal("missing published current gate lifetime", key, actor)
		}
		if generation == 0 {
			generation = *actor.Generation
		} else if generation != *actor.Generation {
			t.Fatal("ambiguous finite group has mixed generations", generation, actor)
		}
	}
	return generation
}

func gateLordRecoveryTerminal(t *testing.T, trial *gateObjectTrial, serial uint32) SelectedAccountRequest {
	t.Helper()
	incident, err := DecodeStoryIncident(trial.frames[16029].body(t))
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(trial.primary.serviceToken, SAIncident, body, 0)
}

func TestEyeGateLordPartialNativeGateProofRecoversAfterObserverOrC03Replacement(t *testing.T) {
	for _, recovery := range []string{"observer", "replacement", "committed-retry", "departure-return", "legacy-respawn", "cancelled-proposal"} {
		t.Run(recovery, func(t *testing.T) {
			trial := newGateObjectTrial(t)
			var keys []StorySensorKey
			for _, actor := range trial.scene.actorCohorts[0].Actors {
				keys = append(keys, actor.key)
			}
			before := gateLordRecoveryGeneration(t, trial, keys)
			gateLordRecoverySense(t, trial, keys, before, 100, false)
			first := gateLordRecoveryTerminal(t, trial, 0x0f7ed233)
			runTriggerAdmissionRequest(t, trial.primary, first)
			gateLordRecoverySense(t, trial, keys[:1], before, 101, true)
			if partial := trial.collector(); partial == nil || len(partial.serials) != 1 || len(partial.retired) != 1 {
				t.Fatal("control lacks a native partial gate proof", partial)
			}
			supportKey := gateLordAVKey(t, gateLordCampus, 1, "sq_north_tides_hydra")
			beforeSupport := trial.primary.selectedCore.MissionAuthority[supportKey]
			var music SequenceSensorState
			if value, ok := trial.primary.selectedCore.MissionAuthority[StorySensorKey{gateLordNarrative, 5, 1}].(SequenceSensorState); ok {
				music = value
			}
			switch recovery {
			case "observer":
				gateLordRecoveryEvent(t, trial, "observer", "strike.observation.restarted", nil)
				gateLordRecoveryEvent(t, trial, "restore", "strike.scene.ready", map[string]any{"id": "campus"})
			case "replacement":
				old := trial.primary
				old.closed.Store(true)
				replacement, join := admitTriggerReporter(t, old, t.Name()+"/replacement", 19003)
				if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
					t.Fatal("actual C03 did not replace earned observer")
				}
				trial.primary = replacement
				advance := func(request SelectedAccountRequest) {
					t.Helper()
					runTriggerAdmissionRequest(t, replacement, request)
					if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
						t.Fatal("actual readmission publication", err)
					}
				}
				advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
				goal := replacement.selectedCore.Load.Goal
				if goal.Index != 168 {
					t.Fatal("readmission lost earned Campus scene", goal)
				}
				var current SchemaBitWriter
				current.WriteBit(true)
				writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 168, Index: 168, Hash: EmptyDefinitionHash, Kind: 1}}})
				advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
				advance(startupLoadRequest(join, 3, goal))
				advance(startupLoadRequest(join, 0, goal))
				advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 21, 200, true, false))
				if replacement.selectedCore.Story.Started || gateLordRecoveryGeneration(t, trial, keys) != before {
					t.Fatal("Ready-only replacement restarted gates")
				}
				advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 21, 201, true, true))
			case "committed-retry":
				gateLordRecoveryEvent(t, trial, "wipe", "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
				epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
				gateLordRecoveryEvent(t, trial, "retry", "strike.checkpoint.retry", map[string]any{"scene": "campus", "epoch": epoch + 1})
			case "departure-return":
				gateLordRecoveryEvent(t, trial, "departure", "strike.scene.ready", map[string]any{"id": "waking-ruins"})
				gateLordRecoveryEvent(t, trial, "return", "strike.scene.ready", map[string]any{"id": "campus"})
			case "legacy-respawn":
				gateLordRecoveryEvent(t, trial, "legacy-death", "combat.report", map[string]any{"kind": "death", "solo": true})
				gateLordRecoveryEvent(t, trial, "legacy-respawn", "player.respawned", nil)
			case "cancelled-proposal":
				gateLordRecoveryEvent(t, trial, "proposal", "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
				gateLordRecoveryEvent(t, trial, "cancel", "player.respawned", map[string]any{"checkpointCancelled": true})
				if gateLordRecoveryGeneration(t, trial, keys) != before || trial.collector() == nil || len(trial.collector().serials) != 1 {
					t.Fatal("cancellable proposal discarded partial native proof or refought gates")
				}
				actual := trial.primary.selectedCore.MissionAuthority[StorySensorKey{gateLordNarrative, 5, 1}].(SequenceSensorState)
				if actual.StartTick != music.StartTick {
					t.Fatal("cancelled proposal changed native music age")
				}
				return
			}
			after := gateLordRecoveryGeneration(t, trial, keys)
			if after <= before {
				t.Fatal("lost partial proof retained an unrecoverable retired gate lifetime", before, after)
			}
			if recovery == "observer" {
				if !reflect.DeepEqual(beforeSupport, trial.primary.selectedCore.MissionAuthority[supportKey]) {
					t.Fatal("gate refight reset Hydra/support authority")
				}
				actual := trial.primary.selectedCore.MissionAuthority[StorySensorKey{gateLordNarrative, 5, 1}].(SequenceSensorState)
				if actual.StartTick != music.StartTick {
					t.Fatal("gate refight restarted retained Campus music", music, actual)
				}
			}
			gateLordRecoveryEvent(t, trial, "duplicate-restore", "strike.scene.ready", map[string]any{"id": "campus"})
			if gateLordRecoveryGeneration(t, trial, keys) != after {
				t.Fatal("duplicate scene readiness repeated refight")
			}
			runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, first.Kind, first.Body, 0))
			gateLordRecoverySense(t, trial, keys, before, 210, true)
			if trial.activity.game.Snapshot().State["gatesCleared"] == true {
				t.Fatal("old receipt/lifetime completed fresh group")
			}
			gateLordRecoverySense(t, trial, keys, after, 220, false)
			for i := range 6 {
				runTriggerAdmissionRequest(t, trial.primary, gateLordRecoveryTerminal(t, trial, uint32(0x0f7ed243+i)))
			}
			gateLordRecoverySense(t, trial, keys, after, 230, true)
			state := trial.activity.game.Snapshot().State
			if state["gatesCleared"] != true || state["campusCleared"] == true || state["completed"] == true {
				t.Fatal("fresh finite proof failed independent six-gate milestone", state, trial.collector())
			}
			gateLordRecoveryEvent(t, trial, "completed-observer", "strike.observation.restarted", nil)
			gateLordRecoveryEvent(t, trial, "completed-restore", "strike.scene.ready", map[string]any{"id": "campus"})
			for _, key := range keys {
				if trial.primary.selectedCore.MissionAuthority[key].(ActorSensorState).Enabled {
					t.Fatal("completed gate group resurrected", key)
				}
			}
		})
	}
}
