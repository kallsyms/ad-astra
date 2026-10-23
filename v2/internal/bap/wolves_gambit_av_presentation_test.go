package bap

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

var wolvesAVCue = StorySensorKey{wolvesMission, 5, 12}

func (trial *wolvesAVTrial) player() {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	trial.sequence++
	request := startupPlayerSensorRequest(trial.t, SelectedAccountRequest{ServiceToken: session.serviceToken},
		session.selectedCore.primaryPlayerSensorKey(), session.restorationWire().current.Index/8,
		trial.sequence+10_000, true, true)
	trial.c06(request.Body, session)
}

func (trial *wolvesAVTrial) sequenceState(key StorySensorKey, marker uint8, arguments []uint32) retailPresentationObservation {
	trial.t.Helper()
	mark := trial.serving.Mark()
	trial.serving.Refresh(trial.t, 1)
	var found *retailPresentationObservation
	for _, row := range trial.serving.Observations()[mark:] {
		if row.Key == key && row.State.Marker == marker && (arguments == nil || reflect.DeepEqual(row.State.Arguments, arguments)) {
			copy := row
			found = &copy
		}
	}
	if found == nil {
		trial.t.Fatal("actual selected writer omitted Wolves sequence", key, marker, arguments)
	}
	// Refresh is a real reset publication; restore its omitted input boundary
	// with actual current-player feedback before subsequent native triggers.
	trial.player()
	return *found
}

func wolvesAVOnlyOracle(t *testing.T, core *selectedAccountCore, index int) {
	t.Helper()
	for _, candidate := range []int{44, 48, 52, 56, 60, 64} {
		key := StorySensorKey{wolvesVault, 4, candidate}
		state, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || state.Enabled != (candidate == index) {
			t.Fatal("actual authority exposed a future/missing Oracle", index, key, state)
		}
		if state.Enabled && (state.Generation <= 0 || len(state.Arguments) != 1 || !state.Arguments[0].ReportBoundEntity) {
			t.Fatal("active Oracle lacks current bound-death request", key, state)
		}
	}
}

func TestWolvesGambitAVSequentialOracleRoundBeyondSixtySecondsAndObserverDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.opening()
		core := trial.serving.sessions[1].selectedCore
		music := trial.sequenceState(wolvesAVCue, 0, []uint32{3})
		start := time.Now()
		for ordinal, index := range []int{48, 44, 52, 56, 60, 64} {
			wolvesAVOnlyOracle(t, core, index)
			before := trial.serving.activity.game.Snapshot().State
			deadline := before["oracleWindowDeadline"]
			if ordinal == 2 {
				key := StorySensorKey{wolvesVault, 4, index}
				generation := core.MissionAuthority[key].(ObjectInitialState).Generation
				trial.send("strike.observation.restarted", nil)
				trial.scene("vault", 128)
				after := trial.serving.activity.game.Snapshot().State
				if after["phase"] != "oracles" || after["oracleWindowDeadline"] != deadline ||
					len(after["oracleDead"].(map[string]any)) != 2 || core.MissionAuthority[key].(ObjectInitialState).Generation != generation {
					t.Fatal("ordinary observer changed current allocation, earned bound deaths or deadline", before, after)
				}
			}
			// Deliberately exceeds the old aggregate60s while every appearance
			// stays below the independently guide-backed20s default.
			time.Sleep(11 * time.Second)
			trial.trigger("oracle-arrival")
			if trial.serving.activity.game.Snapshot().State["oracleWindowDeadline"] != deadline {
				t.Fatal("duplicate trigger extended the active appearance")
			}
			trial.oracle(index)
		}
		if time.Since(start) <= 60*time.Second || trial.serving.activity.game.Snapshot().State["phase"] != "finale" {
			t.Fatal("valid sequential round was constrained by the old whole-stage maximum")
		}
		after := trial.sequenceState(wolvesAVCue, 0, []uint32{7})
		assertRetailPresentationRetainedAge(t, music, after)
	})
}

func TestWolvesGambitAVFutureOracleAndRemovalCannotBankProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.opening()
		session := trial.serving.sessions[1]
		core := session.selectedCore
		current, future := StorySensorKey{wolvesVault, 4, 48}, StorySensorKey{wolvesVault, 4, 44}
		oldCurrent := core.MissionAuthority[current].(ObjectInitialState)
		oldFuture := core.MissionAuthority[future].(ObjectInitialState)
		trial.sequence++
		// An absent bound value is disappearance, not requested destruction.
		trial.c06(carryRecoverySenseBatch(StorySenseRecord{Sensor: current, State: oldCurrent.Generation,
			Sequence: trial.sequence + 3000}), session)
		if len(trial.serving.activity.game.Snapshot().State["oracleDead"].(map[string]any)) != 0 {
			t.Fatal("missing/removed object became a death")
		}
		trial.sequence++
		record := func(key StorySensorKey, generation int32) StorySenseRecord {
			return StorySenseRecord{Sensor: key, State: generation, Sequence: trial.sequence + 3000,
				Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
		}
		// Both records were produced under the old publication. The first
		// current death cannot make this earlier future record eligible.
		trial.c06(carryRecoverySenseBatch(record(current, oldCurrent.Generation), record(future, oldFuture.Generation)), session)
		state := trial.serving.activity.game.Snapshot().State
		if len(state["oracleDead"].(map[string]any)) != 1 || state["oracleDead"].(map[string]any)["oracle-do"] != true {
			t.Fatal("same-input future death was banked", state)
		}
		wolvesAVOnlyOracle(t, core, 44)
		if core.MissionAuthority[future].(ObjectInitialState).Generation <= oldFuture.Generation {
			t.Fatal("next appearance reused its earlier disabled generation")
		}
		trial.oracle(44)
		if len(trial.serving.activity.game.Snapshot().State["oracleDead"].(map[string]any)) != 2 {
			t.Fatal("fresh current next-appearance receipt was not accepted")
		}
	})
}

func TestWolvesGambitAVOracleTimeoutRetiresManagedObjectsAndRejectsOldDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.opening()
		core := trial.serving.sessions[1].selectedCore
		key := StorySensorKey{wolvesVault, 4, 48}
		before := core.MissionAuthority[key].(ObjectInitialState)
		state := trial.serving.activity.game.Snapshot().State
		deadline := state["oracleWindowDeadline"].(float64)
		time.Sleep(20 * time.Second)
		trial.send("strike.oracle.window.elapsed", map[string]any{"deadline": deadline, "revision": state["oracleWindowRevision"]})
		after := core.MissionAuthority[key].(ObjectInitialState)
		if after.Enabled || after.Generation <= before.Generation || trial.serving.activity.game.Snapshot().State["phase"] != "oracle-approach" {
			t.Fatal("timeout merely disabled and retained a live managed Oracle", before, after)
		}
		trial.player()
		trial.trigger("oracle-arrival")
		wolvesAVOnlyOracle(t, core, 48)
		newDeadline := trial.serving.activity.game.Snapshot().State["oracleWindowDeadline"]
		trial.send("strike.oracle.window.elapsed", map[string]any{"deadline": deadline, "revision": state["oracleWindowRevision"]})
		if trial.serving.activity.game.Snapshot().State["phase"] != "oracles" || trial.serving.activity.game.Snapshot().State["oracleWindowDeadline"] != newDeadline {
			t.Fatal("prior attempt's elapsed callback affected a new appearance")
		}
	})
}

func TestWolvesGambitAVMusicCancellationRetryDepartureAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.sequenceState(StorySensorKey{wolvesMission, 5, 11}, 0, nil)
		trial.opening()
		before := trial.sequenceState(wolvesAVCue, 0, []uint32{3})
		core := trial.serving.sessions[1].selectedCore
		pair := core.MissionAuthority[StorySensorKey{wolvesVault, 2, 9}].(ActorSensorState)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		after := trial.sequenceState(wolvesAVCue, 0, []uint32{3})
		assertRetailPresentationRetainedAge(t, before, after)
		if *core.MissionAuthority[StorySensorKey{wolvesVault, 2, 9}].(ActorSensorState).Generation != *pair.Generation {
			t.Fatal("cancelled proposal regenerated encounter actors")
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.sequenceState(wolvesAVCue, SequenceStoppedMarker, nil)
		time.Sleep(time.Second)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		if state := trial.serving.activity.game.Snapshot().State; state["phase"] != "oracle-approach" || state["oracleWindowDeadline"] != float64(0) {
			t.Fatal("legacy cancelled reset left an impossible active Oracle window", state)
		}
		resumed := trial.sequenceState(wolvesAVCue, 0, []uint32{3})
		if resumed.State.StartTick <= before.State.StartTick {
			t.Fatal("legacy immediate stop was not restored on cancellation")
		}
		trial.scene("route-1", 8)
		trial.sequenceState(wolvesAVCue, SequenceStoppedMarker, nil)
		trial.scene("headlands", 24)
		trial.sequenceState(StorySensorKey{wolvesMission, 5, 11}, SequenceStoppedMarker, nil)
		trial.scene("vault", 128)
		retained := core.MissionAuthority[wolvesAVCue].(SequenceSensorState)
		old := trial.serving.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", wolvesGambitSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("test omitted actual same-activity new-core replacement")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(128, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := decodeRetailPresentationSequence(records[wolvesAVCue])
		if err != nil || !equalRetailPresentationState(retained, decoded, true) {
			t.Fatal("replacement constructor lost complete mask/age", retained, decoded, err)
		}
	})
}

func TestWolvesGambitAVUniqueSpearRecoveryDistinguishesLiveFromUnprovenRetirement(t *testing.T) {
	for _, retired := range []bool{false, true} {
		t.Run(map[bool]string{false: "live", true: "retired-without-terminal"}[retired], func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newWolvesAVTrial(t)
				trial.finale()
				trial.actor("captain-spear", 14, false)
				if retired {
					trial.actor("captain-spear", 0, true)
				}
				key := StorySensorKey{wolvesVault, 2, 15}
				core := trial.serving.sessions[1].selectedCore
				before := core.MissionAuthority[key].(ActorSensorState)
				if trial.serving.activity.game.Snapshot().State["spearCleared"] == true {
					t.Fatal("retirement without terminal earned unique boss")
				}
				trial.send("strike.observation.restarted", nil)
				trial.scene("vault", 128)
				after := core.MissionAuthority[key].(ActorSensorState)
				if !after.Enabled || retired && *after.Generation <= *before.Generation || !retired && *after.Generation != *before.Generation {
					t.Fatal("unique recovery reset a live survivor or retained an unproven retired life", retired, *before.Generation, *after.Generation)
				}
				if retired {
					trial.spear()
				}
			})
		})
	}
}

func TestWolvesGambitAVActiveOracleDeadlineSurvivesActualNewCore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.opening()
		trial.oracle(48)
		state := trial.serving.activity.game.Snapshot().State
		deadline := state["oracleWindowDeadline"]
		old := trial.serving.sessions[1]
		key := StorySensorKey{wolvesVault, 4, 44}
		oracle := old.selectedCore.MissionAuthority[key].(ObjectInitialState)
		music := old.selectedCore.MissionAuthority[wolvesAVCue].(SequenceSensorState)
		time.Sleep(3 * time.Second)
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", wolvesGambitSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("actual same-activity new-core replacement was not exercised")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(128, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		generation, present, err := checkpointObjectRecordGeneration(records[key])
		enabled := readMSBUintBits(records[key].Data, 34, 1) == 1
		if err != nil || !present || generation != oracle.Generation || !enabled {
			t.Fatal("replacement constructor lost current Oracle allocation", generation, enabled, oracle, err)
		}
		decoded, err := decodeRetailPresentationSequence(records[wolvesAVCue])
		if err != nil || !equalRetailPresentationState(music, decoded, true) {
			t.Fatal("replacement changed music mask/age", music, decoded, err)
		}
		after := trial.serving.activity.game.Snapshot().State
		if after["oracleWindowDeadline"] != deadline || after["oracleDead"].(map[string]any)["oracle-do"] != true {
			t.Fatal("new transport invented more Oracle time or erased an earned individual death", state, after)
		}
	})
}

func TestWolvesGambitAVRetiredSpearRefightFailedWriteFreezesGeneration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.finale()
		trial.actor("captain-spear", 14, false)
		trial.actor("captain-spear", 0, true)
		session := trial.serving.sessions[1]
		core := session.selectedCore
		key := StorySensorKey{wolvesVault, 2, 15}
		old := core.MissionAuthority[key].(ActorSensorState)
		trial.send("strike.observation.restarted", nil)
		clock := session.restorationWire().sensorClock()
		admitStrikePresentationSceneForTest(t, session)
		session.restorationWire().restoreSensorClock(clock)
		activity := trial.serving.activity
		state := activity.game.Snapshot().State
		if err := activity.game.Dispatch(trial.serving.ctx, game.Event{ID: "failed-refight-scene", Type: "strike.scene.ready",
			Data: map[string]any{"id": "vault", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}}); err != nil {
			t.Fatal(err)
		}
		state = activity.game.Snapshot().State
		connection := trial.serving.connections[1]
		err := activity.game.Drain(trial.serving.ctx, func(command game.Command) error {
			if command.Type == "encounter.activate" && command.Objective == "spear-restore" {
				connection.fail.Store(true)
			}
			return activity.policy.Mission.Project(trial.serving.ctx, activity, command, state)
		})
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("did not fault the actual Spear refight writer", err)
		}
		staged := core.MissionAuthority[key].(ActorSensorState)
		published := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
		if *staged.Generation <= *old.Generation || *published.Generation != *old.Generation || len(activity.storyPending) != 1 {
			t.Fatal("unwritten refight became published authority", old, published, staged)
		}
		var plan *storyDeliveryPlan
		for _, candidate := range activity.storyPending {
			plan = candidate
		}
		frozen, err := json.Marshal(plan.batches[0].rows)
		if err != nil || plan.batches[0].receipt.written.Load() {
			t.Fatal("failed writer did not retain frozen rows", err)
		}
		connection.fail.Store(false)
		if err := activity.drain(trial.serving.ctx); err != nil {
			t.Fatal("actual ordinary retry", err)
		}
		retried, err := json.Marshal(plan.batches[0].rows)
		if err != nil || !bytes.Equal(frozen, retried) || !plan.batches[0].receipt.written.Load() ||
			*core.MissionAuthority[key].(ActorSensorState).Generation != *staged.Generation {
			t.Fatal("retry replaced frozen rows or allocated another Spear generation", err)
		}
		if err := activity.drain(trial.serving.ctx); err != nil {
			t.Fatal(err)
		}
		if *core.MissionAuthority[key].(ActorSensorState).Generation != *staged.Generation {
			t.Fatal("idempotent drain repeated refight")
		}
		// Prior-life F2 retirement cannot prove the fresh allocation. Supply no
		// replacement C12 until a current getter has established its lifetime.
		trial.sequence++
		trial.c06(aKellRisingActorSense(t, key, *old.Generation, trial.sequence+4000, 0, true), session)
		if activity.game.Snapshot().State["spearCleared"] == true {
			t.Fatal("old generation completed current unique actor")
		}
		trial.spear()
	})
}
