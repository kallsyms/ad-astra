package bap

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func scourgeRecoveryTrial(t *testing.T, actor scourgeFixedActor) *scourgeAVTrial {
	t.Helper()
	earned := newEarnedCheckpointTrial(t, scourgeOfWinterDefinition(), scourgeOfWinterSpec())
	earned.send("strike.scene.ready", map[string]any{"id": "lair"})
	scene := "lair"
	if actor.ID == "draksis" {
		for _, name := range []string{"guard-rifle", "guard-blade-1", "guard-blade-2"} {
			earned.killFixed(184, name)
		}
		earned.send("strike.scene.ready", map[string]any{"id": "cinders"})
		earned.send("strike.trigger", map[string]any{"name": "dock"})
		scourgeAVClear(earned, 0)
		scourgeAVClear(earned, 1)
		earned.send("strike.scene.ready", map[string]any{"id": "ketch"})
		earned.send("strike.trigger", map[string]any{"name": "ketch-entry"})
		scourgeAVClear(earned, 2)
		earned.send("strike.trigger", map[string]any{"name": "throne"})
		scene = "ketch"
	}
	cutoff := earned.runtime.Snapshot().State
	cutoff["scene"] = ""
	trial := newScourgeAVTrial(t, cutoff, actor.Map*8)
	trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
	return trial
}

func scourgeRecoverySense(t *testing.T, trial *scourgeAVTrial, actor scourgeFixedActor, generation, sequence uint32, retired bool) {
	t.Helper()
	vitality := uint64(14)
	if retired {
		vitality = 0
	}
	key := scourgeAVKey(t, actor.Registry, 2, actor.Name)
	body := aKellRisingActorSense(t, key, generation, sequence, vitality, retired)
	writeMSBUintBits(body, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
}

func scourgeRecoveryTerminal(t *testing.T, actor scourgeFixedActor, serial uint32) SelectedAccountRequest {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	raw, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	return scourgeAVNativeTerminal(t, raw, actor, serial)
}

func scourgeRecoveryWrittenActor(t *testing.T, trial *scourgeAVTrial, key StorySensorKey) ActorSensorState {
	t.Helper()
	mark := trial.PopulationMark()
	trial.Refresh(t, 1)
	published, ok := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore, key).(ActorSensorState)
	if !ok || published.Generation == nil {
		t.Fatal("actor lacks successful published lifetime", key, published)
	}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Key == key {
			decoded, err := readDevilsLairActorAuthority(row.Record)
			if err != nil || decoded.Field0 == nil || *decoded.Field0 != *published.Generation {
				t.Fatal("actual selected writer actor generation", decoded, published, err)
			}
			return published
		}
	}
	t.Fatal("actual selected writer omitted actor", key)
	return ActorSensorState{}
}

func TestScourgeRequiredActorRecoversOnlyRetiredUnearnedLife(t *testing.T) {
	t.Parallel()
	for _, actor := range scourgeActors {
		for _, retired := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/retired=%v", actor.ID, retired), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := scourgeRecoveryTrial(t, actor)
					key := scourgeAVKey(t, actor.Registry, 2, actor.Name)
					parent := scourgeAVKey(t, actor.Registry, 1, actor.Squad)
					core := trial.sessions[1].selectedCore
					before := scourgeRecoveryWrittenActor(t, trial, key)
					beforeParent := core.MissionAuthority[parent]
					scourgeRecoverySense(t, trial, actor, *before.Generation, 100, false)
					if retired {
						scourgeRecoverySense(t, trial, actor, *before.Generation, 101, true)
					}
					trial.send(t, "strike.observation.restarted", nil)
					scene := "lair"
					if actor.ID == "draksis" {
						scene = "ketch"
					}
					trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
					after := scourgeRecoveryWrittenActor(t, trial, key)
					if !after.Enabled || retired && *after.Generation <= *before.Generation || !retired && !reflect.DeepEqual(before, after) {
						t.Fatal("unavailable actor retained, or live actor restarted", before, after)
					}
					if !reflect.DeepEqual(beforeParent, core.MissionAuthority[parent]) {
						t.Fatal("F2 refight changed independent parent", beforeParent, core.MissionAuthority[parent])
					}
					if !retired {
						return
					}
					trial.send(t, "strike.observation.restarted", nil)
					trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("stale retired boolean repeated refight")
					}
					trial.input(t, scourgeRecoveryTerminal(t, actor, 700))
					scourgeRecoverySense(t, trial, actor, *before.Generation, 102, true)
					if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[actor.ID] == true {
						t.Fatal("old-life terminal/getter completed actor")
					}
					scourgeRecoverySense(t, trial, actor, *after.Generation, 200, false)
					trial.input(t, scourgeRecoveryTerminal(t, actor, 701))
					scourgeRecoverySense(t, trial, actor, *after.Generation, 201, true)
					if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[actor.ID] != true {
						t.Fatal("fresh native paired terminal did not clear renewed actor")
					}
				})
			})
		}
	}
}

func TestScourgeActorRecoveryQualifiesProofLossBoundary(t *testing.T) {
	t.Parallel()
	for _, actor := range scourgeActors {
		for _, boundary := range []string{"departure-return", "legacy-respawn", "cancelled-proposal", "committed-retry", "failed-write"} {
			t.Run(actor.ID+"/"+boundary, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := scourgeRecoveryTrial(t, actor)
					key := scourgeAVKey(t, actor.Registry, 2, actor.Name)
					core := trial.sessions[1].selectedCore
					before := scourgeRecoveryWrittenActor(t, trial, key)
					scourgeRecoverySense(t, trial, actor, *before.Generation, 100, false)
					scourgeRecoverySense(t, trial, actor, *before.Generation, 101, true)
					scene := "lair"
					if actor.ID == "draksis" {
						scene = "ketch"
					}
					switch boundary {
					case "departure-return":
						trial.enter(t, "ember-caves", 160)
						trial.enter(t, scene, actor.Map*8)
					case "legacy-respawn":
						trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
						trial.send(t, "player.respawned", nil)
					case "cancelled-proposal":
						trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
						trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
					case "committed-retry":
						trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
						epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
						trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
					case "failed-write":
						trial.send(t, "strike.observation.restarted", nil)
						state := trial.activity.game.Snapshot().State
						err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "failed-scourge-restore", Type: "strike.scene.ready", Data: map[string]any{
							"id": scene, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
						}})
						if err != nil {
							t.Fatal(err)
						}
						trial.connections[1].fail.Store(true)
						if err := trial.activity.drain(trial.ctx); err == nil {
							t.Fatal("restore write did not fail")
						}
						if !reflect.DeepEqual(before, core.MissionAuthority[key]) || len(trial.activity.game.Snapshot().Pending) == 0 {
							t.Fatal("failed write changed authority or lost recovery")
						}
						trial.connections[1].fail.Store(false)
						if err := trial.activity.drain(trial.ctx); err != nil {
							t.Fatal(err)
						}
					}
					after := scourgeRecoveryWrittenActor(t, trial, key)
					refight := boundary != "cancelled-proposal"
					if !after.Enabled || refight && *after.Generation <= *before.Generation || !refight && !reflect.DeepEqual(before, after) {
						t.Fatal("recovery boundary failed current-life distinction", before, after)
					}
				})
			})
		}
	}
}

func TestScourgeRetiredActorReplacementWaitsForPlaying(t *testing.T) {
	t.Parallel()
	for _, actor := range scourgeActors {
		t.Run(actor.ID, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := scourgeRecoveryTrial(t, actor)
				key := scourgeAVKey(t, actor.Registry, 2, actor.Name)
				before := scourgeRecoveryWrittenActor(t, trial, key)
				scourgeRecoverySense(t, trial, actor, *before.Generation, 100, false)
				scourgeRecoverySense(t, trial, actor, *before.Generation, 101, true)
				old := trial.sessions[1]
				old.closed.Store(true)
				replacement, join := admitTriggerReporter(t, trial.main, t.Name()+"/replacement", 18803)
				if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
					t.Fatal("test did not construct a supported retained replacement")
				}
				advance := func(request SelectedAccountRequest) {
					t.Helper()
					runTriggerAdmissionRequest(t, replacement, request)
					if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
						t.Fatal(err)
					}
				}
				advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
				goal := replacement.selectedCore.Load.Goal
				if goal.Index != actor.Map*8 {
					t.Fatal("replacement lost earned scene", goal, actor.Map)
				}
				var current SchemaBitWriter
				current.WriteBit(true)
				writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
					Ordinal: goal.Index, Index: goal.Index, Hash: EmptyDefinitionHash, Kind: 1}}})
				advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
				advance(startupLoadRequest(join, 3, goal))
				advance(startupLoadRequest(join, 0, goal))
				player := replacement.selectedCore.primaryPlayerSensorKey()
				advance(startupPlayerSensorRequest(t, join, player, goal.Index>>3, 200, true, false))
				ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
				if replacement.selectedCore.Story.Started || *ready.Generation != *before.Generation {
					t.Fatal("Ready-only replacement restarted actor", before, ready)
				}
				advance(startupPlayerSensorRequest(t, join, player, goal.Index>>3, 201, true, true))
				after, ok := trial.activity.publishedStrikeCaptureAuthority(replacement, replacement.selectedCore, key).(ActorSensorState)
				if !ok || !after.Enabled || after.Generation == nil || *after.Generation <= *before.Generation {
					t.Fatal("Playing replacement retained unavailable actor", before, after)
				}
			})
		})
	}
}

func TestScourgeEarnedUniqueActorIsNeverRefought(t *testing.T) {
	t.Parallel()
	for _, actor := range scourgeActors {
		t.Run(actor.ID, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := scourgeRecoveryTrial(t, actor)
				key := scourgeAVKey(t, actor.Registry, 2, actor.Name)
				before := scourgeRecoveryWrittenActor(t, trial, key)
				scourgeRecoverySense(t, trial, actor, *before.Generation, 100, false)
				trial.input(t, scourgeRecoveryTerminal(t, actor, 700))
				scourgeRecoverySense(t, trial, actor, *before.Generation, 101, true)
				if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[actor.ID] != true {
					t.Fatal("control lacks complete native paired death")
				}
				trial.send(t, "strike.observation.restarted", nil)
				scene := "lair"
				if actor.ID == "draksis" {
					scene = "ketch"
				}
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				after := scourgeRecoveryWrittenActor(t, trial, key)
				if after.Enabled || *after.Generation != *before.Generation {
					t.Fatal("earned unique actor was revived", before, after)
				}
			})
		})
	}
}
