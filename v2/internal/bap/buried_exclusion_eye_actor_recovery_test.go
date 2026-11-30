package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

type threeMissionRecoveryCase struct {
	kind, scene, id        string
	selection              DirectorSelection
	current, publicCurrent int32
	registry               uint32
	actor, parent, support string
	member, combatant      uint32
}

var threeMissionRecoveryCases = []threeMissionRecoveryCase{
	{"buried-city", "penthouse", "major", marsBuriedCityActivity, 136, 48, buriedCityPenthouse, "sq_room3_wave3_major1__major_centurion", "sq_room3_wave3_major1", "sq_room3_wave3_support1", 0x1a40f1fa, 0x39b7aab6},
	{"exclusion-zone", "checkpoint", "bracus", marsExclusionZoneActivity, 24, 208, exclusionZoneCheckpoint, "sq_boss__boss", "sq_boss", "sq_boss_phalanx_a", 0x5cfe4c22, 0x4bec41ac},
	{"eye-of-a-gate-lord", "steps", "zydron", eyeGateLordSelection, 104, 32, gateLordSteps, "sq_boss__ultra_minotaur", "sq_boss", "sq_boss_goblins01", 0x6463cfcf, 0xecc50ef9},
}

type threeMissionActorRecoveryTrial struct {
	*retailPresentationTrial
	serial uint32
}

func newThreeMissionActorRecoveryTrial(t *testing.T, item threeMissionRecoveryCase, cutoff map[string]any) *threeMissionActorRecoveryTrial {
	t.Helper()
	trial := &threeMissionActorRecoveryTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: item.kind, Selection: item.selection, Scenes: map[int]int32{1: item.current, 2: item.publicCurrent},
		CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Registered earned policy; declared decoder-boundary stimuli are not original captures for these three missions"},
	}), serial: 1000}
	trial.activity.startedAt = time.Now()
	primary := trial.sessions[1]
	clock := primary.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	primary.restorationWire().restoreSensorClock(clock)
	// Normal selected-service and successful world-rank publication premises.
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	ctx, cancel := context.WithCancel(trial.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return trial
}

func (trial *threeMissionActorRecoveryTrial) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, exists := data[key]; !exists {
			data[key] = state[field]
		}
	}
	data["sequence"] = trial.serial
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("three-mission-recovery-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *threeMissionActorRecoveryTrial) enter(t *testing.T, id string, current int32) {
	t.Helper()
	primary := trial.sessions[1]
	wire := primary.restorationWire()
	wire.current = &bubbleReference{Index: current, Ordinal: current, Kind: 1}
	primary.selectedCore.PhaseScenes.observeCurrent(*wire.current)
	if _, err := primary.selectedCore.buildDestinationSensorSnapshot(current, true, true); err != nil {
		t.Fatal(err)
	}
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	wire.restoreSensorClock(clock)
	trial.send(t, "strike.scene.ready", map[string]any{"id": id})
}

func (trial *threeMissionActorRecoveryTrial) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal("actual registered native-input adapter", err)
	}
}

func threeMissionRecoveryCutoff(t *testing.T, item threeMissionRecoveryCase) map[string]any {
	t.Helper()
	var policy *earnedCheckpointTrial
	switch item.kind {
	case "buried-city":
		policy = newEarnedCheckpointTrial(t, buriedCityDefinition(), buriedCitySpec())
		for _, event := range []struct{ kind, name string }{
			{"strike.scene.ready", "hollows"}, {"strike.trigger", "city"}, {"strike.trigger", "signal"}, {"strike.interaction", "feed"},
			{"strike.scene.ready", "atrium"}, {"strike.trigger", "atrium-entry"},
		} {
			if event.kind == "strike.scene.ready" {
				policy.send(event.kind, map[string]any{"id": event.name})
			} else {
				policy.send(event.kind, map[string]any{"name": event.name})
			}
		}
		clear := func(id string) {
			for _, g := range buriedCityCohorts[id].Groups {
				policy.send("strike.squad", map[string]any{"name": g.Name, "generation": 4, "authorityGeneration": 4, "quota": g.Counts, "consumedByTemplate": g.Counts})
			}
		}
		clear("office")
		policy.send("strike.trigger", map[string]any{"name": "atrium-exit"})
		policy.send("strike.scene.ready", map[string]any{"id": "penthouse"})
		policy.send("strike.trigger", map[string]any{"name": "overwatch"})
		policy.send("strike.trigger", map[string]any{"name": "recon"})
		clear("room-1")
		policy.send("strike.trigger", map[string]any{"name": "room-2"})
		clear("room-2")
		policy.send("strike.trigger", map[string]any{"name": "room-3"})
		clear("wave-1")
		clear("wave-2")
		policy.send("strike.trigger", map[string]any{"name": "major-entry"})
	case "exclusion-zone":
		policy = newEarnedCheckpointTrial(t, exclusionZoneDefinition(), exclusionZoneSpec())
		policy.send("strike.scene.ready", map[string]any{"id": "bunker"})
		policy.send("strike.interaction", map[string]any{"name": "vent"})
		policy.send("strike.interaction", map[string]any{"name": "control"})
		ship := func(id string) {
			path := 1
			if id == "boss" {
				path = 3
			}
			for _, ack := range []int{0, 1, 2, 3, 4} {
				policy.send("exclusion.transport", map[string]any{"name": id, "generation": 1, "authorityGeneration": 1, "path": path, "passengers": ack})
			}
		}
		clear := func(id string) {
			for _, g := range exclusionZoneCohorts[id].Groups {
				policy.send("strike.squad", map[string]any{"name": g.Name, "generation": 4, "authorityGeneration": 4, "quota": g.Counts, "consumedByTemplate": g.Counts})
			}
		}
		ship("base")
		clear("assault-1")
		policy.send("strike.trigger", map[string]any{"name": "assault-door"})
		ship("sand")
		clear("assault-2")
		policy.send("strike.scene.ready", map[string]any{"id": "checkpoint"})
		policy.send("strike.interaction", map[string]any{"name": "console"})
		ship("boss")
	case "eye-of-a-gate-lord":
		policy = gateLordAVEarnedCampus(t)
		policy.send("strike.scene.ready", map[string]any{"id": "campus"})
		actors := map[string]any{}
		for _, gate := range gateLordActors {
			if gate.Map == 21 {
				actors[gate.ID] = map[string]any{"generation": 4, "liveSequence": 2, "retiredZeroSequence": 3}
			}
		}
		policy.send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true, "authorityGeneration": 4, "terminalSerials": []int{20, 21, 22, 23, 24, 25}, "actors": actors})
		policy.send("strike.squad", map[string]any{"name": "hydra", "generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
		policy.send("strike.scene.ready", map[string]any{"id": "steps"})
		policy.send("strike.trigger", map[string]any{"name": "top-stairs"})
		policy.send("strike.monitor", map[string]any{"name": "pillar", "count": 1, "sequence": 100})
	}
	state := policy.runtime.Snapshot().State
	if state["scene"] != item.scene || state["completed"] == true {
		t.Fatal("declared earned policy did not reach actor", item.kind, state)
	}
	return state
}

func (trial *threeMissionActorRecoveryTrial) actorKey(t *testing.T, item threeMissionRecoveryCase, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: item.registry, Family: family, Name: name}).sensorKey(item.kind)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (trial *threeMissionActorRecoveryTrial) sense(t *testing.T, item threeMissionRecoveryCase, generation uint32, body uint64, retired bool) {
	t.Helper()
	trial.serial++
	raw := aKellRisingActorSense(t, trial.actorKey(t, item, 2, item.actor), generation, trial.serial+5000, body, retired)
	writeMSBUintBits(raw, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, raw, 0))
}

func (trial *threeMissionActorRecoveryTrial) terminal(t *testing.T, item threeMissionRecoveryCase) SelectedAccountRequest {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	raw, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	trial.serial++
	return gateLordAVNativeTerminal(t, raw, gateLordFixedActor{Member: item.member, Combatant: item.combatant, Map: item.current / 8}, trial.serial+10000)
}

func TestBuriedExclusionEyeRequiredActorRecoveryNativeObserver(t *testing.T) {
	t.Parallel()
	for _, item := range threeMissionRecoveryCases {
		for _, retired := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/retired=%v", item.kind, retired), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := newThreeMissionActorRecoveryTrial(t, item, threeMissionRecoveryCutoff(t, item))
					trial.send(t, "strike.observation.restarted", nil)
					trial.send(t, "strike.scene.ready", map[string]any{"id": item.scene})
					core := trial.sessions[1].selectedCore
					key := trial.actorKey(t, item, 2, item.actor)
					before, ok := core.MissionAuthority[key].(ActorSensorState)
					if !ok || !before.Enabled || before.Generation == nil {
						t.Fatal("missing actual required actor allocation", before)
					}
					parent := trial.actorKey(t, item, 1, item.parent)
					beforeParent := core.MissionAuthority[parent]
					support := trial.actorKey(t, item, 1, item.support)
					beforeSupport := core.MissionAuthority[support]
					trial.sense(t, item, *before.Generation, 14, false)
					if retired {
						trial.sense(t, item, *before.Generation, 0, true)
					}
					oldTerminal := trial.terminal(t, item)
					trial.send(t, "strike.observation.restarted", nil)
					trial.send(t, "strike.scene.ready", map[string]any{"id": item.scene})
					after := core.MissionAuthority[key].(ActorSensorState)
					if retired && *after.Generation <= *before.Generation || !retired && *after.Generation != *before.Generation {
						t.Fatal("retired required life unavailable or live survivor restarted", before, after)
					}
					if !reflect.DeepEqual(beforeParent, core.MissionAuthority[parent]) || !reflect.DeepEqual(beforeSupport, core.MissionAuthority[support]) {
						t.Fatal("unique refight changed independent parent/support")
					}
					trial.send(t, "strike.observation.restarted", nil)
					trial.send(t, "strike.scene.ready", map[string]any{"id": item.scene})
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("stale retired flag without new getter restarted fresh life")
					}
					if retired {
						trial.input(t, oldTerminal)
						trial.sense(t, item, *before.Generation, 0, true)
						if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[item.id] == true {
							t.Fatal("old-generation terminal/retirement completed replacement")
						}
					}
					t.Logf("native %s beforeG%d afterG%d retired=%v", item.id, *before.Generation, *after.Generation, retired)
					trial.sense(t, item, *after.Generation, 14, false)
					trial.input(t, trial.terminal(t, item))
					trial.sense(t, item, *after.Generation, 0, true)
					if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[item.id] != true {
						t.Fatal("new actual native terminal could not earn required actor")
					}
					trial.send(t, "strike.observation.restarted", nil)
					trial.send(t, "strike.scene.ready", map[string]any{"id": item.scene})
					earned := core.MissionAuthority[key].(ActorSensorState)
					if earned.Enabled || *earned.Generation != *after.Generation {
						t.Fatal("earned actor resurrected on restoration", earned)
					}
				})
			})
		}
	}
}

func TestBuriedExclusionEyeRequiredActorRecoveryBoundaries(t *testing.T) {
	t.Parallel()
	for _, item := range threeMissionRecoveryCases {
		for _, boundary := range []string{"failed-write", "departure-return", "legacy-respawn", "cancelled-proposal"} {
			t.Run(item.kind+"/"+boundary, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := newThreeMissionActorRecoveryTrial(t, item, threeMissionRecoveryCutoff(t, item))
					trial.send(t, "strike.observation.restarted", nil)
					trial.send(t, "strike.scene.ready", map[string]any{"id": item.scene})
					core := trial.sessions[1].selectedCore
					key := trial.actorKey(t, item, 2, item.actor)
					before := core.MissionAuthority[key].(ActorSensorState)
					parent := trial.actorKey(t, item, 1, item.parent)
					oldParent := core.MissionAuthority[parent]
					support := trial.actorKey(t, item, 1, item.support)
					oldSupport := core.MissionAuthority[support]
					trial.sense(t, item, *before.Generation, 14, false)
					trial.sense(t, item, *before.Generation, 0, true)
					switch boundary {
					case "failed-write":
						trial.send(t, "strike.observation.restarted", nil)
						state := trial.activity.game.Snapshot().State
						if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "failed-required-restore", Type: "strike.scene.ready", Data: map[string]any{
							"id": item.scene, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
						}}); err != nil {
							t.Fatal(err)
						}
						trial.connections[1].fail.Store(true)
						for attempt := 0; attempt < 2; attempt++ {
							if err := trial.activity.drain(trial.ctx); err == nil {
								t.Fatal("selected writer control did not fail")
							}
							if !reflect.DeepEqual(before, core.MissionAuthority[key]) || len(trial.activity.game.Snapshot().Pending) == 0 {
								t.Fatal("failed recovery changed published authority or dropped durable intent")
							}
						}
						trial.connections[1].fail.Store(false)
						if err := trial.activity.drain(trial.ctx); err != nil {
							t.Fatal(err)
						}
					case "departure-return":
						away, current := "atrium", int32(0)
						if item.kind == "exclusion-zone" {
							away, current = "bunker", 144
						} else if item.kind == "eye-of-a-gate-lord" {
							away, current = "campus", 168
						}
						trial.enter(t, away, current)
						trial.enter(t, item.scene, item.current)
					case "legacy-respawn", "cancelled-proposal":
						death := map[string]any{"kind": "death", "solo": true, "serial": 7000, "character": "guardian"}
						respawn := map[string]any{}
						if boundary == "cancelled-proposal" {
							death["checkpointWipe"], respawn["checkpointCancelled"] = true, true
						}
						trial.send(t, "combat.report", death)
						trial.send(t, "player.respawned", respawn)
					}
					after := core.MissionAuthority[key].(ActorSensorState)
					if boundary == "cancelled-proposal" {
						if !reflect.DeepEqual(before, after) {
							t.Fatal("cancellable proposal restarted a retained life")
						}
						return
					}
					if *after.Generation != *before.Generation+1 {
						t.Fatal("required recovery omitted or repeated lifetime restart", before, after)
					}
					actualSupport := core.MissionAuthority[support]
					if item.kind == "exclusion-zone" && boundary == "departure-return" {
						// Existing passenger provenance changes with sceneEpoch;
						// its mode3/generation0 wire demand remains identical.
						previous := oldSupport.(SquadSensorState)
						current := actualSupport.(SquadSensorState)
						if previous.passengerAllocationEpoch == current.passengerAllocationEpoch {
							t.Fatal("departure control did not enter a new owned occurrence")
						}
						t.Log("existing passenger scope", previous.passengerAllocationEpoch, "→", current.passengerAllocationEpoch)
						previous.passengerAllocationEpoch = current.passengerAllocationEpoch
						oldSupport = previous
					}
					if !reflect.DeepEqual(oldParent, core.MissionAuthority[parent]) || !reflect.DeepEqual(oldSupport, actualSupport) {
						t.Fatal("unique recovery changed parent or support wire/lifetime state")
					}
					if err := trial.activity.drain(trial.ctx); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("empty retry repeated already-written actor recovery")
					}
					trial.sense(t, item, *after.Generation, 14, false)
					trial.input(t, trial.terminal(t, item))
					trial.sense(t, item, *after.Generation, 0, true)
					if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[item.id] != true {
						t.Fatal("recovered life cannot earn actual terminal completion")
					}
				})
			})
		}
	}
}

func TestBuriedExclusionEyeRequiredActorRecoveryActualC03(t *testing.T) {
	t.Parallel()
	for _, item := range threeMissionRecoveryCases {
		t.Run(item.kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newThreeMissionActorRecoveryTrial(t, item, threeMissionRecoveryCutoff(t, item))
				trial.send(t, "strike.observation.restarted", nil)
				trial.send(t, "strike.scene.ready", map[string]any{"id": item.scene})
				key := trial.actorKey(t, item, 2, item.actor)
				old := trial.sessions[1]
				before := old.selectedCore.MissionAuthority[key].(ActorSensorState)
				trial.sense(t, item, *before.Generation, 14, false)
				trial.sense(t, item, *before.Generation, 0, true)
				old.closed.Store(true)
				replacement, join := admitTriggerReporter(t, trial.main, t.Name()+"/replacement", 19503)
				defer replacement.selectedCore.Publication.stop()
				if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
					t.Fatal("actual C03 did not replace earned primary core")
				}
				trial.sessions[1] = replacement
				advance := func(request SelectedAccountRequest) {
					t.Helper()
					runTriggerAdmissionRequest(t, replacement, request)
					if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
						t.Fatal(err)
					}
				}
				advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
				goal := replacement.selectedCore.Load.Goal
				if goal.Index != item.current {
					t.Fatal("C03 lost earned required actor scene", goal, item.current)
				}
				var current SchemaBitWriter
				current.WriteBit(true)
				writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: item.current, Index: item.current, Hash: EmptyDefinitionHash, Kind: 1}}})
				advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
				advance(startupLoadRequest(join, 3, goal))
				advance(startupLoadRequest(join, 0, goal))
				advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), item.current/8, 20000, true, false))
				ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
				if replacement.selectedCore.Story.Started || *ready.Generation != *before.Generation {
					t.Fatal("Ready-only replacement restarted required actor")
				}
				advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), item.current/8, 20001, true, true))
				after := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
				if *after.Generation <= *before.Generation {
					t.Fatal("Started replacement retained unavailable actor", before, after)
				}
				trial.sense(t, item, *after.Generation, 14, false)
				trial.input(t, trial.terminal(t, item))
				trial.sense(t, item, *after.Generation, 0, true)
				if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[item.id] != true {
					t.Fatal("actual newly admitted lifetime cannot complete")
				}
			})
		})
	}
}
