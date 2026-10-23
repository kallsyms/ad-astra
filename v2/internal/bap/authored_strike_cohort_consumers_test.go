package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type checkpointCohortConsumer struct {
	activity *activityInstance
	session  *Session
	cohort   resolvedStrikeActorCohort
	sense    func(int, uint32, bool)
	terminal func(uint32)
	fail     func(bool)
}

func (consumer checkpointCohortConsumer) event(t *testing.T, id, kind string, values map[string]any) error {
	t.Helper()
	state := consumer.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
	for k, v := range values {
		data[k] = v
	}
	consumer.activity.mu.Lock()
	defer consumer.activity.mu.Unlock()
	if err := consumer.activity.game.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
		return err
	}
	return consumer.activity.drain(t.Context())
}

func (consumer checkpointCohortConsumer) generation(t *testing.T) uint32 {
	t.Helper()
	consumer.session.mu.Lock()
	defer consumer.session.mu.Unlock()
	var generation uint32
	for _, binding := range consumer.cohort.Actors {
		actor, ok := consumer.activity.publishedStrikeCaptureAuthority(consumer.session, consumer.session.selectedCore, binding.key).(ActorSensorState)
		if !ok || !actor.Enabled || actor.Generation == nil || *actor.Generation == 0 || generation != 0 && generation != *actor.Generation {
			t.Fatal("consumer lacks complete published lifetime", binding.ID, actor)
		}
		generation = *actor.Generation
	}
	return generation
}

func newCheckpointCohortConsumer(t *testing.T, kind string) checkpointCohortConsumer {
	t.Helper()
	var out checkpointCohortConsumer
	switch kind {
	case "eye":
		trial := newGateObjectTrial(t)
		out.activity, out.session, out.cohort = trial.activity, trial.primary, trial.scene.actorCohorts[0]
		out.sense = func(i int, sequence uint32, retired bool) {
			gateLordRecoverySense(t, trial, []StorySensorKey{out.cohort.Actors[i].key}, out.generation(t), sequence, retired)
		}
		out.terminal = func(serial uint32) {
			runTriggerAdmissionRequest(t, trial.primary, gateLordRecoveryTerminal(t, trial, serial))
		}
		out.fail = func(fail bool) { trial.primary.conn.(*storyPartialWriteConn).fail = fail }
	case "rising":
		trial, _, _ := risingTideNativeInputSetup(t, true, false)
		out.activity, out.session, out.cohort = trial.activity, trial.primary, trial.scene.actorCohorts[0]
		out.sense = func(i int, sequence uint32, retired bool) {
			risingTideGateRecoverySense(t, trial, out.cohort.Actors[i].key, out.generation(t), sequence, retired)
		}
		out.terminal = func(serial uint32) {
			request := risingTideGateTerminal(t, serial)
			runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, request.Kind, request.Body, 0))
		}
		out.fail = func(fail bool) { trial.primary.conn.(*storyPartialWriteConn).fail = fail }
	case "firewall":
		fixture := loadDarkbladeTerminalFixture(t)
		source, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		incident, _ := DecodeStoryIncident(source)
		report, _ := DecodeCombatIncident(incident)
		serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "first-firewall", Selection: firstFirewallSelection, Scenes: map[int]int32{1: 144}, OwnerCharacterKey: report.Context.Header.Subject.Key})
		trial := &firewallAVTrial{t: t, serving: serving}
		trial.scene("bunker", 144)
		trial.send("activity.ready", nil)
		trial.defend()
		scenes, err := firstFirewallSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		wanted := game.FirstFirewallWaveCohorts()[0][0].ID
		out.activity, out.session = serving.activity, serving.sessions[1]
		for _, cohort := range scenes[136].actorCohorts {
			if cohort.ID == wanted {
				out.cohort = cohort
			}
		}
		out.sense = func(i int, sequence uint32, retired bool) {
			vitality := uint64(14)
			if retired {
				vitality = 0
			}
			key := out.cohort.Actors[i].key
			body := aKellRisingActorSense(t, key, out.generation(t), sequence, vitality, retired)
			writeMSBUintBits(body, 0, 10, uint64(out.session.restorationWire().sensorEpoch)<<1)
			trial.nativeInput(NewSelectedAccountRequest(out.session.serviceToken, SAKind06, body, 0))
		}
		out.terminal = func(serial uint32) {
			actor := out.cohort.Actors[0]
			trial.nativeInput(firewallAVNativeTerminal(t, source, actor.CombatantHash, actor.MemberNameHash, serial))
		}
		out.fail = func(fail bool) { serving.connections[1].fail.Store(fail) }
	case "wolves":
		trial := newWolvesAVTrial(t)
		trial.finale()
		scenes, err := wolvesGambitSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		out.activity, out.session, out.cohort = trial.serving.activity, trial.serving.sessions[1], scenes[128].actorCohorts[0]
		packets := coldActorPacketsFrom(t, "captains-cold-generation-actual-fixture.json", 26, "857bfb5e14f21fa5f5804eeb893a282a43067ed3026ed7681ffb945c11c61731")
		out.sense = func(i int, _ uint32, retired bool) {
			vitality := uint64(14)
			if retired {
				vitality = 0
			}
			trial.actor(out.cohort.Actors[i].ID, vitality, retired)
		}
		out.terminal = func(serial uint32) {
			incident, err := DecodeStoryIncident(packets[1523].request(t).Body)
			if err != nil {
				t.Fatal(err)
			}
			writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
			body, err := incident.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			trial.input(NewSelectedAccountRequest(out.session.serviceToken, SAIncident, body, 0))
		}
		out.fail = func(fail bool) { trial.serving.connections[1].fail.Store(fail) }
	}
	if len(out.cohort.Actors) < 2 || !out.cohort.RecoverCancelledCheckpoint {
		t.Fatal("consumer is not explicitly opted in", kind, out.cohort)
	}
	return out
}

// Actual registered mission/collector/selected writer for both ordinary-kill
// and gate-object declarations. Prerequisite stimuli reuse accepted per-mission
// fixtures; none of the relocated sequence/serial values claims retail timing.
func TestAuthoredCohortCheckpointCrossConsumerNativeFlow(t *testing.T) {
	for _, kind := range []string{"eye", "rising", "firewall", "wolves"} {
		for _, scenario := range []string{"partial-live", "during-pause-death", "failed-write"} {
			t.Run(kind+"/"+scenario, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					consumer := newCheckpointCohortConsumer(t, kind)
					before := consumer.generation(t)
					for i := range consumer.cohort.Actors {
						consumer.sense(i, 100, false)
					}
					consumer.terminal(0x30000001)
					consumer.sense(0, 101, true)
					collected := consumer.activity.actorCohorts[consumer.cohort.ID]
					if collected == nil || len(collected.serials) != 1 || len(collected.retired) != 1 {
						t.Fatal("consumer lacks independently admitted native partial proof", kind, collected)
					}
					originalParents := map[StorySensorKey]missionSensorState{}
					for key, state := range consumer.session.selectedCore.MissionAuthority {
						if key.Variant == 1 {
							originalParents[key] = state
						}
					}
					state := consumer.activity.game.Snapshot().State
					target := map[string]any{"scene": state["scene"], "phase": state["phase"], "index": consumer.session.restorationWire().current.Index, "epoch": state["sceneEpoch"]}
					if err := consumer.event(t, "cross/proposal", "combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": target}); err != nil {
						t.Fatal(err)
					}
					if scenario == "partial-live" {
						consumer.sense(1, 102, false)
					} else {
						consumer.terminal(0x30000002)
						consumer.sense(1, 102, true)
					}
					if scenario == "failed-write" {
						consumer.fail(true)
					}
					err := consumer.event(t, "cross/cancel", "player.respawned", map[string]any{"checkpointCancelled": true})
					var plan *storyDeliveryPlan
					var frozen []byte
					if scenario == "failed-write" {
						if !errors.Is(err, io.ErrClosedPipe) || len(consumer.activity.storyPending) != 1 {
							t.Fatal("consumer recovery did not freeze failed write", kind, err)
						}
						for _, p := range consumer.activity.storyPending {
							plan = p
						}
						frozen, _ = json.Marshal(plan.batches[0].rows)
						if consumer.generation(t) != before {
							t.Fatal("unwritten generation treated as published", kind)
						}
						consumer.fail(false)
						consumer.activity.mu.Lock()
						err = consumer.activity.drain(t.Context())
						consumer.activity.mu.Unlock()
						retried, _ := json.Marshal(plan.batches[0].rows)
						if !bytes.Equal(frozen, retried) {
							t.Fatal("consumer frozen write changed", kind)
						}
					}
					if err != nil {
						t.Fatal(err)
					}
					after := consumer.generation(t)
					expected := before
					if scenario != "partial-live" {
						expected++
					}
					if after != expected {
						t.Fatal("consumer cancellation policy changed wrong lifetime", kind, scenario, before, after)
					}
					for key, prior := range originalParents {
						if !reflect.DeepEqual(prior, consumer.session.selectedCore.MissionAuthority[key]) {
							t.Fatal("cohort recovery reset support/fixed parent", kind, key)
						}
					}
					stats := consumer.activity.game.Snapshot().State["stats"]
					if err := consumer.event(t, "cross/duplicate-cancel", "player.respawned", map[string]any{"checkpointCancelled": true}); err != nil {
						t.Fatal(err)
					}
					if consumer.generation(t) != after || !reflect.DeepEqual(stats, consumer.activity.game.Snapshot().State["stats"]) {
						t.Fatal("duplicate recovery invented allocations/credit", kind)
					}
					start := 1
					if scenario != "partial-live" {
						start = 0
						for i := range consumer.cohort.Actors {
							consumer.sense(i, 200, false)
						}
					}
					for i := start; i < len(consumer.cohort.Actors); i++ {
						consumer.terminal(uint32(0x30000100 + i))
						consumer.sense(i, 201, true)
					}
					if proof := consumer.activity.actorCohorts[consumer.cohort.ID]; proof == nil || !proof.emitted {
						t.Fatal("consumer cannot finish qualified whole group", kind, scenario, fmt.Sprint(proof))
					}
					if consumer.cohort.TerminalClass == authoredStrikeActorCohortGateObject && !reflect.DeepEqual(stats, consumer.activity.game.Snapshot().State["stats"]) {
						t.Fatal("gate-object recovery manufactured kill stats", kind)
					}
				})
			})
		}
	}
}
