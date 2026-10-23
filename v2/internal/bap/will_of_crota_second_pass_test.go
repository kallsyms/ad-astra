package bap

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func willSecondPassCutoff(t *testing.T) map[string]any {
	t.Helper()
	trial, _ := willAudioDoorTrial(t)
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	return trial.runtime.Snapshot().State
}

func willSecondPassActorCase() threeMissionRecoveryCase {
	return threeMissionRecoveryCase{
		kind: "will-of-crota", scene: "jovian", id: "omnigul_final", selection: installedStrikeActivities[300].Selection,
		current: 80, publicCurrent: 0, registry: willJovian,
		actor: "sq_finalboss__boss", parent: "sq_finalboss", support: "sq_acolytes1",
		member: 0x5cfe4c22, combatant: willOmnigulCombatant,
	}
}

func newWillSecondPassServing(t *testing.T) (*threeMissionActorRecoveryTrial, threeMissionRecoveryCase) {
	t.Helper()
	item := willSecondPassActorCase()
	trial := newThreeMissionActorRecoveryTrial(t, item, willSecondPassCutoff(t))
	trial.send(t, "strike.trigger", map[string]any{"name": "final_chamber"})
	return trial, item
}

func TestWillSecondPassModernProposalAndQueuedProjectionRetainMusic(t *testing.T) {
	for _, queued := range []bool{false, true} {
		t.Run(fmt.Sprintf("queued=%v", queued), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, item := newWillSecondPassServing(t)
				core := trial.sessions[1].selectedCore
				key := StorySensorKey{0x63a7c9c8, 5, 2}
				before := core.MissionAuthority[key].(SequenceSensorState)
				if before.Marker != 0 || before.StartTick <= 0 {
					t.Fatal("earned final chamber did not publish active music", before)
				}
				dispatch := func(kind string, values map[string]any) {
					t.Helper()
					trial.serial++
					state := trial.activity.game.Snapshot().State
					data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
					for key, value := range values {
						data[key] = value
					}
					if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: fmt.Sprintf("will-modern/%d", trial.serial), Type: kind, Data: data}); err != nil {
						t.Fatal(err)
					}
				}
				if queued {
					actor := core.MissionAuthority[trial.actorKey(t, item, 2, item.actor)].(ActorSensorState)
					dispatch("strike.actor", map[string]any{"name": item.id, "generation": *actor.Generation,
						"authorityGeneration": *actor.Generation, "bodyVitality": 10, "retired": false})
					trial.connections[1].fail.Store(true)
					if err := trial.activity.drain(trial.ctx); err == nil {
						t.Fatal("earlier support publication did not fail")
					}
					dispatch("strike.observation.restarted", nil)
				}
				state := trial.activity.game.Snapshot().State
				dispatch("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
					"checkpointTarget": map[string]any{"scene": "jovian", "phase": "omnigul", "index": 80, "epoch": state["sceneEpoch"]}})
				trial.connections[1].fail.Store(false)
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				after := core.MissionAuthority[key].(SequenceSensorState)
				if !reflect.DeepEqual(before, after) {
					t.Fatal("modern pending proposal or queued projection replaced music occurrence", before, after)
				}
				trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
				if got := core.MissionAuthority[key]; !reflect.DeepEqual(got, before) {
					t.Fatal("modern cancellation replaced retained music age", got)
				}
				trial.Refresh(t, 1)
				for _, row := range trial.Observations() {
					if row.Key == key && row.State.Marker == SequenceStoppedMarker && !row.Refresh {
						t.Fatal("actual writer delivered a spurious proposal stop", row)
					}
				}
			})
		})
	}
}

func TestWillSecondPassRequiredFinalActorObserverTwins(t *testing.T) {
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired=%v", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, item := newWillSecondPassServing(t)
				core := trial.sessions[1].selectedCore
				key := trial.actorKey(t, item, 2, item.actor)
				before := core.MissionAuthority[key].(ActorSensorState)
				trial.sense(t, item, *before.Generation, 10, false)
				parent := core.MissionAuthority[trial.actorKey(t, item, 1, item.parent)]
				support := core.MissionAuthority[trial.actorKey(t, item, 1, item.support)]
				if retired {
					trial.sense(t, item, *before.Generation, 0, true)
				}
				actor := trial.activity.game.Snapshot().State["actors"].(map[string]any)[item.id].(map[string]any)
				if actor["generation"] != float64(*before.Generation) || actor["retired"] != retired {
					t.Fatal("actual native collector did not admit declared final actor life", actor)
				}
				if err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "will-observer-reset"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				after := core.MissionAuthority[key].(ActorSensorState)
				if retired && *after.Generation <= *before.Generation || !retired && *after.Generation != *before.Generation {
					t.Fatalf("required life unavailable or living actor replaced: retired=%v beforeG%d afterG%d", retired, *before.Generation, *after.Generation)
				}
				if !reflect.DeepEqual(parent, core.MissionAuthority[trial.actorKey(t, item, 1, item.parent)]) ||
					!reflect.DeepEqual(support, core.MissionAuthority[trial.actorKey(t, item, 1, item.support)]) {
					t.Fatal("unique actor recovery changed independent parent/support")
				}
				if err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "will-repeat-reset"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
					t.Fatal("repeat reset reused retired boolean without current proof")
				}
				trial.sense(t, item, *after.Generation, 10, false)
				trial.input(t, trial.terminal(t, item))
				trial.sense(t, item, *after.Generation, 0, true)
				if trial.activity.game.Snapshot().State["completed"] != true {
					t.Fatal("actual C06/C12 continuation cannot complete recovered final incarnation")
				}
				trial.Refresh(t, 1)
				output, err := json.Marshal(map[string]any{"retired": retired, "before_generation": *before.Generation, "after_generation": *after.Generation, "populations": trial.PopulationObservations(), "presentation": trial.Observations(), "final_state": trial.activity.game.Snapshot().State})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("WILL_SECOND_PASS_RECOVERY %s", output)
			})
		})
	}
}

func TestWillSecondPassModernSameCueRetryStartsNewOccurrence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := willSecondPassActorCase()
		item.scene, item.current = "terrestrial", 72
		policy := newEarnedCheckpointTrial(t, willOfCrotaDefinition(), willOfCrotaSpec())
		trial := newThreeMissionActorRecoveryTrial(t, item, policy.runtime.Snapshot().State)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "terrestrial"})
		core := trial.sessions[1].selectedCore
		key := StorySensorKey{0x63a7c9c8, 5, 19}
		before := core.MissionAuthority[key].(SequenceSensorState)
		state := trial.activity.game.Snapshot().State
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "terrestrial", "phase": "indoor", "index": 72, "epoch": state["sceneEpoch"]}})
		if got := core.MissionAuthority[key]; !reflect.DeepEqual(got, before) {
			t.Fatal("modern indoor proposal stopped finite/retained occurrence before retry")
		}
		frame := uint32(before.StartTick + 1000)
		trial.sessions[1].restorationWire().restoreSensorClock(sensorClockState{Sequence: frame, Frame: frame, At: time.Now()})
		mark := trial.Mark()
		state = trial.activity.game.Snapshot().State
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		after := core.MissionAuthority[key].(SequenceSensorState)
		if after.Marker != 0 || after.StartTick <= before.StartTick {
			t.Fatal("committed retry reused old indoor occurrence", before, after)
		}
		stopped := false
		for _, row := range trial.Observations()[mark:] {
			if row.Key != key {
				continue
			}
			if row.State.Marker == SequenceStoppedMarker {
				stopped = true
			} else if row.State.Marker == 0 && !stopped {
				t.Fatal("same-cue retry started before stop reached the actual writer")
			}
		}
		if !stopped {
			t.Fatal("committed retry never wrote the explicit source-owned stop")
		}
	})
}

func TestWillSecondPassFinalRecoveryFrozenAndPublishedProof(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, item := newWillSecondPassServing(t)
		core := trial.sessions[1].selectedCore
		key := trial.actorKey(t, item, 2, item.actor)
		before := core.MissionAuthority[key].(ActorSensorState)
		trial.sense(t, item, *before.Generation, 10, false)
		trial.sense(t, item, *before.Generation, 0, true)
		if err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "will-failed-recovery"); err != nil {
			t.Fatal(err)
		}
		wire := trial.sessions[1].restorationWire()
		current := wire.current
		for _, unavailable := range []*bubbleReference{nil, {Index: -1}} {
			wire.current = unavailable
			if err := trial.activity.drain(trial.ctx); err != errStoryStreamPending {
				t.Fatal("unknown Current consumed or rejected a valid pending recovery", err)
			}
			if trial.activity.game.Snapshot().State["finalRecovery"] == nil {
				t.Fatal("unknown Current lost durable recovery intent")
			}
		}
		wire.current = current
		trial.connections[1].fail.Store(true)
		for i := 0; i < 2; i++ {
			if err := trial.activity.drain(trial.ctx); err == nil {
				t.Fatal("partial recovery write unexpectedly succeeded")
			}
			if got := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], core, key); !reflect.DeepEqual(got, before) {
				t.Fatal("failed output changed successful actor authority")
			}
		}
		input := func(generation uint32, body uint64) error {
			t.Helper()
			trial.serial++
			raw := aKellRisingActorSense(t, key, generation, trial.serial+5000, body, false)
			writeMSBUintBits(raw, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
			request := NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, raw, 0)
			if _, err := trial.sessions[1].destinationCoreSensorFeedback(request); err != nil {
				t.Fatal(err)
			}
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			return trial.activity.input(trial.ctx, trial.sessions[1], request)
		}
		if err := input(*before.Generation+1, 10); err == nil {
			t.Fatal("same-controller failed plan was not retained")
		}
		pending, _ := trial.activity.game.Snapshot().State["finalRecovery"].(map[string]any)
		if pending["generation"] != float64(*before.Generation) {
			t.Fatal("unpublished new-generation getter acknowledged recovery", pending)
		}
		trial.connections[1].fail.Store(false)
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		after := core.MissionAuthority[key].(ActorSensorState)
		if *after.Generation != *before.Generation+1 {
			t.Fatal("frozen retry did not allocate exactly one new final life")
		}
		trial.connections[1].fail.Store(true)
		if err := input(*after.Generation, 5); err == nil {
			t.Fatal("unrelated reinforcement writer control did not fail")
		}
		if trial.activity.game.Snapshot().State["finalRecovery"] != nil {
			t.Fatal("committed published-life getter lost acknowledgement behind unrelated failed output")
		}
		trial.connections[1].fail.Store(false)
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.sense(t, item, *after.Generation, 0, true)
		if err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "will-second-unavailability"); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		if got := core.MissionAuthority[key].(ActorSensorState); *got.Generation != *after.Generation+1 {
			t.Fatal("second genuinely unavailable final life could not rearm")
		}
	})
}

func TestWillSecondPassFinalRecoveryTwiceActualC03(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, item := newWillSecondPassServing(t)
		key := trial.actorKey(t, item, 2, item.actor)
		for occurrence := 0; occurrence < 2; occurrence++ {
			old := trial.sessions[1]
			before := old.selectedCore.MissionAuthority[key].(ActorSensorState)
			trial.sense(t, item, *before.Generation, 10, false)
			trial.sense(t, item, *before.Generation, 0, true)
			old.closed.Store(true)
			replacement, join := admitTriggerReporter(t, trial.main, fmt.Sprintf("%s/replace-%d", t.Name(), occurrence), 23603+uint64(occurrence))
			defer replacement.selectedCore.Publication.stop()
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
			if goal.Index != 80 {
				t.Fatal("actual C03 lost final chamber scene", goal)
			}
			var current SchemaBitWriter
			current.WriteBit(true)
			writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 80, Index: 80, Hash: EmptyDefinitionHash, Kind: 1}}})
			advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
			advance(startupLoadRequest(join, 3, goal))
			advance(startupLoadRequest(join, 0, goal))
			sequence := uint32(25000 + occurrence*100)
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 10, sequence, true, false))
			if ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState); *ready.Generation != *before.Generation {
				t.Fatal("Ready-only replacement renewed required actor")
			}
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 10, sequence+1, true, true))
			if started := replacement.selectedCore.MissionAuthority[key].(ActorSensorState); *started.Generation != *before.Generation+1 {
				t.Fatal("actual Started did not publish final actor recovery", before, started)
			}
		}
	})
}

// This is a complete native-shaped C06 quota getter. Consumption is a declared
// input premise; the test does not interpret it as observed retail deaths.
func willSecondPassQuota(t *testing.T, trial *threeMissionActorRecoveryTrial, name string, generation uint32, counts []int32) {
	t.Helper()
	key, err := primarySensorCommand(willTerrestrial, name, 1, SquadSensorState{}).sensorKey("will-of-crota")
	if err != nil {
		t.Fatal(err)
	}
	trial.serial++
	body := queensRansomHydraQuotaRequest(t, key, generation, trial.serial, counts)
	epoch := trial.sessions[1].restorationWire().sensorEpoch
	body[0] = epoch >> 1
	body[1] = body[1]&0x3f | (epoch&1)<<7
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
}

func willSecondPassClear(t *testing.T, trial *threeMissionActorRecoveryTrial, names ...string) {
	t.Helper()
	for _, name := range names {
		key, err := primarySensorCommand(willTerrestrial, name, 1, SquadSensorState{}).sensorKey("will-of-crota")
		if err != nil {
			t.Fatal(err)
		}
		state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if !ok || state.Generation == nil || state.DesiredMemberCounts == nil {
			t.Fatal("earned source cohort is not published", name, state)
		}
		counts := make([]int32, len(*state.DesiredMemberCounts))
		for index, count := range *state.DesiredMemberCounts {
			counts[index] = int32(count)
		}
		willSecondPassQuota(t, trial, name, *state.Generation, counts)
	}
}

func TestWillSecondPassOutdoorWarningEarnedOnceWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		policy := newEarnedCheckpointTrial(t, willOfCrotaDefinition(), willOfCrotaSpec())
		item := willSecondPassActorCase()
		item.scene, item.current = "terrestrial", 72
		trial := newThreeMissionActorRecoveryTrial(t, item, policy.runtime.Snapshot().State)
		key := StorySensorKey{0x63a7c9c8, 5, 9}
		cold, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SequenceSensorState)
		if !ok || cold.Marker != SequenceStoppedMarker || cold.StartTick != -1 {
			t.Fatal("cold construction started future outdoor narrative", cold)
		}
		plays := func() []retailPresentationObservation {
			var rows []retailPresentationObservation
			for _, row := range trial.Observations() {
				if row.Role == 1 && row.Key == key && row.State.Marker == 0 && !row.Refresh {
					rows = append(rows, row)
				}
			}
			return rows
		}
		trial.send(t, "strike.scene.ready", map[string]any{"id": "terrestrial"})
		// Neither an out-of-order future native getter nor any earlier cohort
		// completion can substitute for the final currently earned indoor clear.
		willSecondPassQuota(t, trial, "sq_hive_trash06", 1, []int32{8})
		willSecondPassClear(t, trial, "sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks")
		willSecondPassClear(t, trial, "sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05")
		willSecondPassClear(t, trial, "sq_fallen_captain02", "sq_fallen_stealth")
		if len(plays()) != 0 || trial.activity.game.Snapshot().State["phase"] != "indoor" {
			t.Fatal("outdoor warning preceded the last earned indoor clear", plays())
		}
		willSecondPassClear(t, trial, "sq_hive_trash06")
		rows := plays()
		if len(rows) != 1 || trial.activity.game.Snapshot().State["phase"] != "outdoor" {
			t.Fatal("earned outdoor boundary omitted or duplicated md_010_60", rows)
		}
		for _, population := range willOfCrotaPopulations["outdoor_initial"] {
			populationKey, err := primarySensorCommand(willTerrestrial, population.Name, 1, SquadSensorState{}).sensorKey("will-of-crota")
			if err != nil {
				t.Fatal(err)
			}
			published := false
			for _, row := range trial.PopulationObservations() {
				if row.Role != 1 || row.Key != populationKey || row.Refresh {
					continue
				}
				_, _, counts := wolvesGambitSquadWireIdentity(t, row.Record)
				if reflect.DeepEqual(counts, population.Counts) {
					if row.Header > rows[0].Header {
						t.Fatal("warning writer preceded outdoor cohort publication", population.Name)
					}
					published = true
				}
			}
			if !published {
				t.Fatal("warning has no earned outdoor cohort writer", population.Name)
			}
		}
		willSecondPassClear(t, trial, "sq_hive_trash06")
		if err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "will-warning-observer-reentry"); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		state := trial.activity.game.Snapshot().State
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		willSecondPassClear(t, trial, "sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks")
		willSecondPassClear(t, trial, "sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05")
		willSecondPassClear(t, trial, "sq_fallen_captain02", "sq_fallen_stealth", "sq_hive_trash06")
		if len(plays()) != 1 {
			t.Fatal("duplicate getter, observer reset or replayed defense repeated narrative", plays())
		}
		trial.Refresh(t, 1)
		output, err := json.Marshal(map[string]any{"presentation": trial.Observations(), "populations": trial.PopulationObservations(),
			"state": trial.activity.game.Snapshot().State, "limits": []string{"Consecutive native quota getters at minimum virtual time; no artificial speech gap", "Synthetic consumption does not prove deaths, audible delivery, physical travel time or retail activation clock"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("WILL_SECOND_PASS_WARNING %s", output)
	})
}
