package bap

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func blackGardenRecoveryActor(t *testing.T, id string) blackGardenFixedActor {
	t.Helper()
	for _, actor := range blackGardenFixedActors {
		if actor.ID == id && actor.Required {
			return actor
		}
	}
	t.Fatal("unknown required source actor", id)
	return blackGardenFixedActor{}
}

func blackGardenRecoveryTrial(t *testing.T, id string) *blackGardenAVTrial {
	t.Helper()
	stage, scene, current := "upper", "upper", int32(200)
	if id != "cyclops" && id != "hydra" {
		stage, scene, current = "worshippers", "lower", 104
	}
	trial := newBlackGardenAVTrial(t, blackGardenAVCutoff(t, stage), current)
	trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
	if id == "hydra" {
		trial.kill(t, "cyclops")
		trial.send(t, "strike.trigger", map[string]any{"name": "pit"})
	} else if scene == "lower" {
		trial.clear(t, "worshippers")
		trial.send(t, "strike.trigger", map[string]any{"name": "boss"})
		for _, prior := range []string{"progeny-a", "progeny-b"} {
			if prior == id {
				break
			}
			trial.kill(t, prior)
		}
	}
	if trial.activity.game.Snapshot().State["phase"] != id {
		t.Fatal("source actor is not the earned current phase", id)
	}
	return trial
}

func (trial *blackGardenAVTrial) recoverySense(t *testing.T, actor blackGardenFixedActor, generation uint32, vitality uint64, retired bool) {
	t.Helper()
	trial.serial++
	key := blackGardenAVKey(t, actor.Registry, 2, actor.Name)
	body := aKellRisingActorSense(t, key, generation, trial.serial+5000, vitality, retired)
	writeMSBUintBits(body, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
}

// Independent ordinary Crota terminal layout, rebound only at its unique source
// combatant/member words and producer serial. This is a schema counterfactual,
// not a captured Black Garden kill or a manufactured script death event.
func (trial *blackGardenAVTrial) recoveryTerminal(t *testing.T, actor blackGardenFixedActor) SelectedAccountRequest {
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
			t.Fatal("independent native identity is not unique", fmt.Sprintf("%08x", word[0]), count)
		}
		writeMSBUintBits(incident.Payload, offset, 32, uint64(word[1]))
	}
	trial.serial++
	writeMSBUintBits(incident.Payload, 0, 32, uint64(trial.serial+10000))
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != trial.sessions[1].selectedCore.Join.Identity.CharacterKey ||
		report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != actor.Combatant ||
		report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != actor.Member {
		t.Fatal("rebound native terminal identities changed", err)
	}
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}

func TestBlackGardenAVUniqueRecoveryRequiresRetiredUnearnedLife(t *testing.T) {
	for _, id := range []string{"cyclops", "hydra", "progeny-a", "progeny-b", "progeny-c"} {
		for _, retired := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/retired=%v", id, retired), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := blackGardenRecoveryTrial(t, id)
					actor := blackGardenRecoveryActor(t, id)
					key := blackGardenAVKey(t, actor.Registry, 2, actor.Name)
					parent := blackGardenAVKey(t, actor.Registry, 1, actor.Squad)
					core := trial.sessions[1].selectedCore
					before := core.MissionAuthority[key].(ActorSensorState)
					beforeParent := core.MissionAuthority[parent]
					trial.recoverySense(t, actor, *before.Generation, 14, false)
					if retired {
						trial.recoverySense(t, actor, *before.Generation, 0, true)
					}
					oldTerminal := trial.recoveryTerminal(t, actor)
					trial.send(t, "strike.observation.restarted", nil)
					scene := "upper"
					if actor.Map == 13 {
						scene = "lower"
					}
					trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
					after := core.MissionAuthority[key].(ActorSensorState)
					if !after.Enabled || retired && *after.Generation <= *before.Generation || !retired && *after.Generation != *before.Generation {
						t.Fatal("unique recovery lost the retired/live distinction", before, after)
					}
					if !reflect.DeepEqual(beforeParent, core.MissionAuthority[parent]) {
						t.Fatal("unique refight changed independent zero-demand parent", beforeParent, core.MissionAuthority[parent])
					}
					trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("duplicate restore repeated actor restart")
					}
					if !retired {
						return
					}
					trial.input(t, oldTerminal)
					trial.recoverySense(t, actor, *before.Generation, 0, true)
					if trial.activity.game.Snapshot().State["phase"] != id {
						t.Fatal("old terminal/retirement completed the replacement actor")
					}
					trial.recoverySense(t, actor, *after.Generation, 14, false)
					trial.input(t, trial.recoveryTerminal(t, actor))
					trial.recoverySense(t, actor, *after.Generation, 0, true)
					state := trial.activity.game.Snapshot().State
					if state["clearedActors"].(map[string]any)[id] != true {
						t.Fatal("fresh native terminal failed recoverable actor completion", id, state["actors"])
					}
				})
			})
		}
	}
}

func TestBlackGardenAVRetiredRecoverySurvivesFailedSchedulingAndCancellation(t *testing.T) {
	for _, boundary := range []string{"failed-write", "departure-return", "legacy-respawn", "cancelled-proposal"} {
		t.Run(boundary, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := blackGardenRecoveryTrial(t, "progeny-b")
				actor := blackGardenRecoveryActor(t, "progeny-b")
				key := blackGardenAVKey(t, actor.Registry, 2, actor.Name)
				core := trial.sessions[1].selectedCore
				before := core.MissionAuthority[key].(ActorSensorState)
				supportKey := blackGardenAVKey(t, blackGardenLower, 1, blackGardenCohorts[actor.ID].Groups[0].Name)
				beforeSupport := core.MissionAuthority[supportKey]
				trial.recoverySense(t, actor, *before.Generation, 14, false)
				trial.recoverySense(t, actor, *before.Generation, 0, true)
				switch boundary {
				case "failed-write":
					trial.send(t, "strike.observation.restarted", nil)
					state := trial.activity.game.Snapshot().State
					err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "failed-restore", Type: "strike.scene.ready", Data: map[string]any{
						"id": "lower", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					}})
					if err != nil {
						t.Fatal(err)
					}
					trial.connections[1].fail.Store(true)
					if err := trial.activity.drain(trial.ctx); err == nil {
						t.Fatal("control did not fail restore publication")
					}
					if !reflect.DeepEqual(before, core.MissionAuthority[key]) || len(trial.activity.game.Snapshot().Pending) == 0 {
						t.Fatal("failed restore replaced authority or lost durable recovery command")
					}
					trial.connections[1].fail.Store(false)
					if err := trial.activity.drain(trial.ctx); err != nil {
						t.Fatal(err)
					}
				case "departure-return":
					trial.enter(t, "upper", 200)
					trial.enter(t, "lower", 104)
				case "legacy-respawn", "cancelled-proposal":
					death := map[string]any{"kind": "death", "solo": true, "character": "guardian", "serial": 9000}
					respawn := map[string]any{}
					if boundary == "cancelled-proposal" {
						death["checkpointWipe"], respawn["checkpointCancelled"] = true, true
					}
					trial.send(t, "combat.report", death)
					trial.send(t, "player.respawned", respawn)
				}
				after := core.MissionAuthority[key].(ActorSensorState)
				if boundary == "cancelled-proposal" {
					if !reflect.DeepEqual(before, after) || trial.activity.game.Snapshot().State["actorRecoveryPending"] != nil {
						t.Fatal("cancellation discarded proof or restarted a retired actor")
					}
					return
				}
				if *after.Generation <= *before.Generation || !reflect.DeepEqual(beforeSupport, core.MissionAuthority[supportKey]) {
					t.Fatal("required refight failed or reset live supports", before, after)
				}
				if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)["progeny-a"] != true {
					t.Fatal("required refight discarded an earned prior boss")
				}
			})
		})
	}
}

func TestBlackGardenAVCommittedRetryRenewsExhaustedBossAndSupports(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := blackGardenRecoveryTrial(t, "progeny-b")
		actor := blackGardenRecoveryActor(t, "progeny-b")
		key := blackGardenAVKey(t, actor.Registry, 2, actor.Name)
		core := trial.sessions[1].selectedCore
		before := core.MissionAuthority[key].(ActorSensorState)
		trial.recoverySense(t, actor, *before.Generation, 14, false)
		trial.recoverySense(t, actor, *before.Generation, 0, true)
		group := blackGardenCohorts[actor.ID].Groups[0]
		supportKey := blackGardenAVKey(t, actor.Registry, 1, group.Name)
		support := core.MissionAuthority[supportKey].(SquadSensorState)
		trial.send(t, "strike.squad", map[string]any{"name": group.Name, "generation": *support.Generation,
			"authorityGeneration": *support.Generation, "quota": group.Counts, "consumedByTemplate": group.Counts})
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 9001, "character": "guardian"})
		state := trial.activity.game.Snapshot().State
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		after := core.MissionAuthority[key].(ActorSensorState)
		demand := core.MissionAuthority[supportKey].(SquadSensorState)
		if *after.Generation <= *before.Generation || trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)["progeny-a"] != true {
			t.Fatal("committed retry retained unavailable required actor or lost earned boss")
		}
		// An earned optional support clear is durable and stays retired; retry
		// must not reinterpret its exhausted old allocation as a new required gate.
		for _, count := range *demand.DesiredMemberCounts {
			if count != 0 {
				t.Fatal("committed retry resurrected earned support quota", demand)
			}
		}
		trial.recoverySense(t, actor, *after.Generation, 14, false)
		trial.input(t, trial.recoveryTerminal(t, actor))
		trial.recoverySense(t, actor, *after.Generation, 0, true)
		if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[actor.ID] != true {
			t.Fatal("committed retry cannot complete its renewed required actor")
		}
	})
}

func TestBlackGardenAVActualC03RecoversRetiredUnearnedProgeny(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := blackGardenRecoveryTrial(t, "progeny-b")
		actor := blackGardenRecoveryActor(t, "progeny-b")
		key := blackGardenAVKey(t, actor.Registry, 2, actor.Name)
		old := trial.sessions[1]
		before := old.selectedCore.MissionAuthority[key].(ActorSensorState)
		trial.recoverySense(t, actor, *before.Generation, 14, false)
		trial.recoverySense(t, actor, *before.Generation, 0, true)
		old.closed.Store(true)
		replacement, join := admitTriggerReporter(t, trial.main, t.Name()+"/replacement", 20103)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("C03 did not replace the earned mission core")
		}
		trial.sessions[1] = replacement
		advance := func(request SelectedAccountRequest) {
			t.Helper()
			runTriggerAdmissionRequest(t, replacement, request)
			if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
				t.Fatal("readmission publication", err)
			}
		}
		advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
		goal := replacement.selectedCore.Load.Goal
		if goal.Index != 104 {
			t.Fatal("readmission lost the earned Lower Garden scene", goal)
		}
		var current SchemaBitWriter
		current.WriteBit(true)
		writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 104, Index: 104, Hash: EmptyDefinitionHash, Kind: 1}}})
		advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
		advance(startupLoadRequest(join, 3, goal))
		advance(startupLoadRequest(join, 0, goal))
		advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 13, 20000, true, false))
		ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
		if replacement.selectedCore.Story.Started || *ready.Generation != *before.Generation {
			t.Fatal("Ready-only replacement restarted the required actor")
		}
		advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 13, 20001, true, true))
		after := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
		if *after.Generation <= *before.Generation {
			t.Fatal("Started replacement retained the unavailable unearned actor", before, after)
		}
		trial.recoverySense(t, actor, *after.Generation, 14, false)
		trial.input(t, trial.recoveryTerminal(t, actor))
		trial.recoverySense(t, actor, *after.Generation, 0, true)
		if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[actor.ID] != true {
			t.Fatal("newly admitted required actor cannot complete")
		}
	})
}
