package bap

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func archiveRecoveryActor(t *testing.T, id string) theArchiveFixedActor {
	t.Helper()
	for _, actor := range theArchiveFixedActors {
		if actor.ID == id {
			return actor
		}
	}
	t.Fatal("unknown source Archive fixed actor", id)
	return theArchiveFixedActor{}
}

func archiveRecoveryTrial(t *testing.T, id string) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	earned := newEarnedCheckpointTrial(t, theArchiveDefinition(), theArchiveSpec())
	earned.send("strike.scene.ready", map[string]any{"id": "hall"})
	actor := archiveRecoveryActor(t, id)
	scene := "hall"
	if id != "hall-captain" {
		archiveAVClearCohort(earned, 0)
		earned.killFixed(0, "hall-captain")
		earned.send("strike.interaction", map[string]any{"name": "access"})
		earned.send("strike.scene.ready", map[string]any{"id": "vault"})
		earned.send("strike.interaction", map[string]any{"name": "core"})
		for wave := 1; wave <= 2; wave++ {
			archiveAVClearCohort(earned, wave)
			earned.send("strike.interaction", map[string]any{"name": fmt.Sprintf("repair-%d", wave)})
		}
		if id == "vault-servitor" {
			archiveAVClearCohort(earned, 3)
			earned.killFixed(208, "vault-vandal-1")
			earned.killFixed(208, "vault-vandal-2")
		}
		scene = "vault"
	}
	cutoff := earned.runtime.Snapshot().State
	cutoff["scene"] = ""
	trial, send := newArchiveAVServing(t, cutoff, actor.Map*8)
	send("strike.scene.ready", map[string]any{"id": scene})
	return trial, send
}

func archiveRecoveryInput(t *testing.T, trial *retailPresentationTrial, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal("actual registered native Archive input", err)
	}
}

func archiveRecoverySense(t *testing.T, trial *retailPresentationTrial, actor theArchiveFixedActor, generation, sequence uint32, retired bool) {
	t.Helper()
	vitality := uint64(14)
	if retired {
		vitality = 0
	}
	key := archiveAVKey(t, actor.Registry, 2, actor.Name)
	body := aKellRisingActorSense(t, key, generation, sequence, vitality, retired)
	writeMSBUintBits(body, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
	archiveRecoveryInput(t, trial, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
}

func archiveRecoveryWrittenActor(t *testing.T, trial *retailPresentationTrial, key StorySensorKey) ActorSensorState {
	t.Helper()
	mark := trial.PopulationMark()
	trial.Refresh(t, 1)
	published, ok := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore, key).(ActorSensorState)
	if !ok || published.Generation == nil {
		t.Fatal("actor has no successful current published authority", key, published)
	}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Key != key {
			continue
		}
		wire, err := readDevilsLairActorAuthority(row.Record)
		if err != nil || wire.Field0 == nil || *wire.Field0 != *published.Generation {
			t.Fatal("successful selected writer disagrees with published actor lifetime", key, wire, published, err)
		}
		return published
	}
	t.Fatal("actual selected writer omitted fixed actor", key)
	return ActorSensorState{}
}

// The complete native terminal layout is independent Crota capture evidence.
// Only its unique victim words and producer serial are counterfactual Archive
// identities; this is not a captured Archive kill or a script death event.
func archiveRecoveryTerminal(t *testing.T, trial *retailPresentationTrial, actor theArchiveFixedActor, serial uint32) SelectedAccountRequest {
	t.Helper()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	incident.Payload = slices.Clone(incident.Payload)
	for _, word := range [][2]uint32{{0x91f04fce, actor.Combatant}, {0x5cfe4c22, actor.Member}} {
		count, offset := 0, 0
		for bit := 0; bit+32 <= len(incident.Payload)*8; bit++ {
			if readMSBUintBits(incident.Payload, bit, 32) == uint64(word[0]) {
				count++
				offset = bit
			}
		}
		if count != 1 {
			t.Fatal("independent victim word is not unique", fmt.Sprintf("%08x", word[0]), count)
		}
		writeMSBUintBits(incident.Payload, offset, 32, uint64(word[1]))
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}

func TestTheArchiveRequiredActorRecoversOnlyRetiredUnearnedLife(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"hall-captain", "vault-vandal-1", "vault-vandal-2", "vault-servitor"} {
		for _, retired := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/retired=%v", id, retired), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial, send := archiveRecoveryTrial(t, id)
					actor := archiveRecoveryActor(t, id)
					key := archiveAVKey(t, actor.Registry, 2, actor.Name)
					parent := archiveAVKey(t, actor.Registry, 1, actor.Squad)
					core := trial.sessions[1].selectedCore
					before := archiveRecoveryWrittenActor(t, trial, key)
					beforeParent := core.MissionAuthority[parent]
					archiveRecoverySense(t, trial, actor, *before.Generation, 100, false)
					if retired {
						archiveRecoverySense(t, trial, actor, *before.Generation, 101, true)
					}
					send("strike.observation.restarted", nil)
					scene := "hall"
					if actor.Map == 26 {
						scene = "vault"
					}
					send("strike.scene.ready", map[string]any{"id": scene})
					after := archiveRecoveryWrittenActor(t, trial, key)
					if !after.Enabled || retired && *after.Generation <= *before.Generation || !retired && !reflect.DeepEqual(before, after) {
						t.Fatal("retired unearned life was retained, or live survivor restarted", before, after)
					}
					if !reflect.DeepEqual(beforeParent, core.MissionAuthority[parent]) {
						t.Fatal("unique refight changed independent parent scope", beforeParent, core.MissionAuthority[parent])
					}
					if !retired {
						return
					}
					// A retained retired boolean cannot renew this new lifetime twice.
					send("strike.observation.restarted", nil)
					send("strike.scene.ready", map[string]any{"id": scene})
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("repeat reset reused stale retired evidence")
					}
					archiveRecoveryInput(t, trial, archiveRecoveryTerminal(t, trial, actor, 700))
					archiveRecoverySense(t, trial, actor, *before.Generation, 102, true)
					if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[id] == true {
						t.Fatal("old-life terminal/getter completed replacement")
					}
					archiveRecoverySense(t, trial, actor, *after.Generation, 200, false)
					archiveRecoveryInput(t, trial, archiveRecoveryTerminal(t, trial, actor, 701))
					archiveRecoverySense(t, trial, actor, *after.Generation, 201, true)
					if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[id] != true {
						t.Fatal("fresh native paired terminal failed recoverable actor completion")
					}
				})
			})
		}
	}
}

func TestTheArchiveActorRecoveryQualifiesProofLossBoundary(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"hall-captain", "vault-vandal-1", "vault-vandal-2", "vault-servitor"} {
		for _, boundary := range []string{"departure-return", "legacy-respawn", "cancelled-proposal", "failed-write"} {
			t.Run(id+"/"+boundary, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial, send := archiveRecoveryTrial(t, id)
					actor := archiveRecoveryActor(t, id)
					key := archiveAVKey(t, actor.Registry, 2, actor.Name)
					core := trial.sessions[1].selectedCore
					before := archiveRecoveryWrittenActor(t, trial, key)
					archiveRecoverySense(t, trial, actor, *before.Generation, 100, false)
					archiveRecoverySense(t, trial, actor, *before.Generation, 101, true)
					scene := "hall"
					if actor.Map == 26 {
						scene = "vault"
					}
					switch boundary {
					case "departure-return":
						archiveAVEnter(t, trial, send, "route-15", 120)
						archiveAVEnter(t, trial, send, scene, actor.Map*8)
					case "legacy-respawn":
						send("combat.report", map[string]any{"kind": "death", "solo": true})
						send("player.respawned", nil)
					case "cancelled-proposal":
						send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
						send("player.respawned", map[string]any{"checkpointCancelled": true})
					case "failed-write":
						send("strike.observation.restarted", nil)
						state := trial.activity.game.Snapshot().State
						err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "archive-failed-restore", Type: "strike.scene.ready", Data: map[string]any{
							"id": scene, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
						}})
						if err != nil {
							t.Fatal(err)
						}
						trial.connections[1].fail.Store(true)
						if err := trial.activity.drain(trial.ctx); err == nil {
							t.Fatal("control did not fail the actual restore write")
						}
						if !reflect.DeepEqual(before, core.MissionAuthority[key]) || len(trial.activity.game.Snapshot().Pending) == 0 {
							t.Fatal("failed restore mutated authority or lost durable recovery request")
						}
						trial.connections[1].fail.Store(false)
						if err := trial.activity.drain(trial.ctx); err != nil {
							t.Fatal("frozen restore retry", err)
						}
					}
					after := archiveRecoveryWrittenActor(t, trial, key)
					refight := boundary != "cancelled-proposal"
					if !after.Enabled || refight && *after.Generation <= *before.Generation || !refight && !reflect.DeepEqual(before, after) {
						t.Fatal("boundary lost unavailable actor or refought cancellable live attempt", before, after)
					}
					if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[id] == true {
						t.Fatal("recovery invented a missing kill")
					}
				})
			})
		}
	}
}

func TestTheArchiveEarnedActorIsNeverRefought(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"hall-captain", "vault-vandal-1", "vault-vandal-2", "vault-servitor"} {
		t.Run(id, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, send := archiveRecoveryTrial(t, id)
				actor := archiveRecoveryActor(t, id)
				key := archiveAVKey(t, actor.Registry, 2, actor.Name)
				before := archiveRecoveryWrittenActor(t, trial, key)
				archiveRecoverySense(t, trial, actor, *before.Generation, 100, false)
				archiveRecoveryInput(t, trial, archiveRecoveryTerminal(t, trial, actor, 700))
				archiveRecoverySense(t, trial, actor, *before.Generation, 101, true)
				if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[id] != true {
					t.Fatal("control lacks independently paired native death")
				}
				send("strike.observation.restarted", nil)
				scene := "hall"
				if actor.Map == 26 {
					scene = "vault"
				}
				send("strike.scene.ready", map[string]any{"id": scene})
				after := archiveRecoveryWrittenActor(t, trial, key)
				if after.Enabled || *before.Generation != *after.Generation {
					t.Fatal("earned unique actor was revived", before, after)
				}
			})
		})
	}
}

func TestTheArchiveRetiredActorReplacementWaitsForPlaying(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"hall-captain", "vault-vandal-1", "vault-vandal-2", "vault-servitor"} {
		t.Run(id, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, _ := archiveRecoveryTrial(t, id)
				actor := archiveRecoveryActor(t, id)
				key := archiveAVKey(t, actor.Registry, 2, actor.Name)
				before := archiveRecoveryWrittenActor(t, trial, key)
				archiveRecoverySense(t, trial, actor, *before.Generation, 100, false)
				archiveRecoverySense(t, trial, actor, *before.Generation, 101, true)
				old := trial.sessions[1]
				old.closed.Store(true)
				replacement, join := admitTriggerReporter(t, trial.main, t.Name()+"/replacement", 18603)
				if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
					t.Fatal("test did not construct a supported retained replacement")
				}
				advance := func(request SelectedAccountRequest) {
					t.Helper()
					runTriggerAdmissionRequest(t, replacement, request)
					if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
						t.Fatal("replacement publication", err)
					}
				}
				advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
				goal := replacement.selectedCore.Load.Goal
				if goal.Index != actor.Map*8 {
					t.Fatal("replacement did not request earned scene", goal, actor.Map)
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
					t.Fatal("admitted Playing replacement retained unavailable actor", before, after)
				}
				if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[id] == true {
					t.Fatal("replacement invented a missing terminal")
				}
			})
		})
	}
}

func TestTheArchiveCommittedRetryRenewsUnfinishedActorWithoutKillCredit(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"hall-captain", "vault-vandal-1", "vault-vandal-2", "vault-servitor"} {
		t.Run(id, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, send := archiveRecoveryTrial(t, id)
				actor := archiveRecoveryActor(t, id)
				key := archiveAVKey(t, actor.Registry, 2, actor.Name)
				before := archiveRecoveryWrittenActor(t, trial, key)
				archiveRecoverySense(t, trial, actor, *before.Generation, 100, false)
				archiveRecoverySense(t, trial, actor, *before.Generation, 101, true)
				send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
				scene := "hall"
				if actor.Map == 26 {
					scene = "vault"
				}
				session := trial.sessions[1]
				policy := theArchiveDefinition()
				session.mu.Lock()
				err := policy.Checkpoints.Reset(session.selectedCore, scene)
				session.mu.Unlock()
				if err != nil {
					t.Fatal("production checkpoint cold reset", err)
				}
				cold := session.selectedCore.MissionAuthority[key].(ActorSensorState)
				if cold.Enabled {
					t.Fatal("cold reset retained active attempt authority", cold)
				}
				body, err := session.selectedCore.buildDestinationSensorSnapshot(actor.Map*8, true, true)
				if err != nil {
					t.Fatal(err)
				}
				records, err := readInitialSensorRecords(body)
				if err != nil || readMSBUintBits(records[key].Data, 0, 1) != 1 {
					t.Fatal("cold retry omitted native constructor reset", err)
				}
				constructor, err := readDevilsLairActorAuthority(records[key])
				if err != nil || constructor.Field0 != nil {
					t.Fatal("cold source actor constructor invented a retained generation", constructor, err)
				}
				if err := session.sendSelectedAccountResponsesAndWait(trial.ctx,
					[]SelectedAccountResponse{NewSelectedAccountResponse(session.serviceToken, SASensorAuthUpdate, body)}); err != nil {
					t.Fatal("actual reset constructor writer", err)
				}
				state := trial.activity.game.Snapshot().State
				send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
				after := archiveRecoveryWrittenActor(t, trial, key)
				// This source constructor omits its optional generation. Its
				// native reset starts a fresh counter namespace; an old attempt's
				// numeric generation cannot order the new positive allocation.
				if !after.Enabled || after.Generation == nil || *after.Generation == 0 ||
					trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[id] == true {
					t.Fatal("committed retry retained unavailable life or invented death", before, after)
				}
				clock := session.restorationWire().sensorClock()
				admitStrikePresentationSceneForTest(t, session)
				session.restorationWire().restoreSensorClock(clock)
				archiveRecoverySense(t, trial, actor, *after.Generation, 200, false)
				archiveRecoveryInput(t, trial, archiveRecoveryTerminal(t, trial, actor, 701))
				archiveRecoverySense(t, trial, actor, *after.Generation, 201, true)
				if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[id] != true {
					t.Fatal("fresh native paired death could not complete post-reset actor")
				}
			})
		})
	}
}
