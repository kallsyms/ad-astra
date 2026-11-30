package bap

import (
	"context"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func observeMissionScene(t *testing.T, trial darknessParticipantTrial) {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.reconcileLegacyEarthCheckpoint(t.Context(), trial.session); err != nil {
		t.Fatal(err)
	}
}

// Current uses the actual admission/scene constructor handler. The following
// typed native F12 then enters the normal authenticated gameplay input path.
func enterObservedMissionScene(t *testing.T, trial darknessParticipantTrial, index int32, sequence uint32, started bool) {
	t.Helper()
	reportObservedMissionCurrent(t, trial, index)
	feedbackObservedMissionScene(t, trial, sequence, started)
}

func reportObservedMissionCurrent(t *testing.T, trial darknessParticipantTrial, index int32) {
	t.Helper()
	current := phaseSceneReferenceForTest(t, "dark-within", index)
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: current}})
	request := NewSelectedAccountRequest(trial.session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
	if handled, err := trial.session.handleSelectedAccountCore(t.Context(), request); !handled || err != nil {
		t.Fatal("actual Current admission", handled, err)
	}
}

func feedbackObservedMissionScene(t *testing.T, trial darknessParticipantTrial, sequence uint32, started bool) {
	t.Helper()
	trial.session.mu.Lock()
	core, wire := trial.session.selectedCore, trial.session.restorationWire()
	ordinal, epoch, key := wire.current.Index>>3, wire.sensorEpoch, core.primaryPlayerSensorKey()
	trial.session.mu.Unlock()
	join := NewSelectedAccountRequest(trial.session.serviceToken, SAJoinRequest, nil, 0)
	request := startupPlayerSensorRequest(t, join, key, ordinal, sequence, true, started)
	// The middle prefix byte is the native membership load/reset epoch. Keep
	// the high and low Boolean flags from the ordinary typed encoder intact.
	request.Body[0] = request.Body[0]&0x80 | epoch>>1
	request.Body[1] = request.Body[1]&0x7f | (epoch&1)<<7
	runTriggerAdmissionRequest(t, trial.session, request)
}

func sceneObservationEpoch(trial darknessParticipantTrial) float64 {
	return trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
}

func TestSceneObservationConsumesUnchangedParticipantCurrents(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	for _, trial := range trials {
		observeMissionScene(t, trial) // A matching shared scene still consumes it.
	}
	// The actual paired capture traversed56→48→64 once per client. Repeated
	// reports from the peer still in the source must not replay its arrival.
	sequence := uint32(2)
	for _, index := range []int32{56, 48, 64} {
		enterObservedMissionScene(t, trials[0], index, sequence, true)
		expected := sceneObservationEpoch(trials[0])
		for range 4 {
			observeMissionScene(t, trials[1])
			observeMissionScene(t, trials[0])
		}
		if got := sceneObservationEpoch(trials[0]); got != expected {
			t.Fatalf("unchanged peer replayed scene%d: epoch%.0f→%.0f", index, expected, got)
		}
		enterObservedMissionScene(t, trials[1], index, sequence, true)
		if got := sceneObservationEpoch(trials[0]); got != expected {
			t.Fatalf("matching peer arrival changed shared scene: %.0f→%.0f", expected, got)
		}
		sequence++
	}
	if got := sceneObservationEpoch(trials[0]); got != 4 {
		t.Fatalf("three admitted scene changes produced epoch%.0f, want4 including initial lunar", got)
	}
	// Backtracking is an actual new occurrence even though this map was visited.
	enterObservedMissionScene(t, trials[1], 48, sequence, true)
	enterObservedMissionScene(t, trials[1], 64, sequence+1, true)
	if got := sceneObservationEpoch(trials[0]); got != 6 {
		t.Fatalf("A→B→A return suppressed: epoch%.0f", got)
	}
}

func TestSceneObservationWaitsForStartedAndFreshResetEpoch(t *testing.T) {
	t.Parallel()
	trial := darknessPairTrial(t)[0]
	observeMissionScene(t, trial)
	enterObservedMissionScene(t, trial, 56, 2, false)
	if sceneObservationEpoch(trial) != 1 {
		t.Fatal("Ready-only scene observation advanced the script")
	}
	feedbackObservedMissionScene(t, trial, 3, true)
	if sceneObservationEpoch(trial) != 2 {
		t.Fatal("actual Started did not consume the waiting Current")
	}
	trial.session.mu.Lock()
	core, wire := trial.session.selectedCore, trial.session.restorationWire()
	old := core.missionSceneObservation
	wire.sensorEpoch++
	core.Load.Epoch = wire.sensorEpoch
	core.respawnRestrictionReady = nil
	core.respawnRestrictionFloor = core.Senses[core.primaryPlayerSensorKey()].Sequence
	delete(core.Senses, core.primaryPlayerSensorKey()) // The real reset retires its old player observations.
	trial.session.mu.Unlock()
	stale := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: trial.session.serviceToken}, core.primaryPlayerSensorKey(), 7, 100, true, true)
	runTriggerAdmissionRequest(t, trial.session, stale) // Old epoch0, despite its higher sequence.
	observeMissionScene(t, trial)
	if core.missionSceneObservation != old {
		t.Fatal("old-epoch Started consumed a new reset life")
	}
	feedbackObservedMissionScene(t, trial, 1, true)
	if core.missionSceneObservation == old || core.missionSceneObservation.sensorEpoch != 1 {
		t.Fatal("same Current fresh reset readiness was not observed")
	}
}

func TestSceneObservationReturnCannotBorrowPredeparturePlayer(t *testing.T) {
	t.Parallel()
	for _, consumed := range []bool{false, true} {
		t.Run(fmt.Sprintf("initial-consumed-%t", consumed), func(t *testing.T) {
			trials := darknessPairTrial(t)
			host, guest := trials[0], trials[1]
			observeMissionScene(t, guest)
			if consumed {
				observeMissionScene(t, host)
			}
			before := host.session.selectedCore.missionSceneObservation
			reportObservedMissionCurrent(t, host, 56) // No new host F12 in this map.
			observeMissionScene(t, host)
			enterObservedMissionScene(t, guest, 56, 2, true)
			epoch := sceneObservationEpoch(host)
			reportObservedMissionCurrent(t, host, 64) // Retains old map8/seq1 in Senses.
			observeMissionScene(t, host)
			if host.session.selectedCore.missionSceneObservation != before ||
				host.activity.game.Snapshot().State["scene"] != "route-7-0" || sceneObservationEpoch(host) != epoch {
				t.Fatal("return reused a predeparture player report")
			}
			reportObservedMissionCurrent(t, host, 64) // A duplicate cannot raise the saved floor.
			feedbackObservedMissionScene(t, host, 2, true)
			if host.activity.game.Snapshot().State["scene"] != "lunar" || sceneObservationEpoch(host) != epoch+1 {
				t.Fatal("fresh native report could not admit the genuine return")
			}
		})
	}
}

func TestSceneObservationDispatchFailureDoesNotConsumeOccurrence(t *testing.T) {
	t.Parallel()
	trial := darknessPairTrial(t)[0]
	observeMissionScene(t, trial)
	// Prepare an actual new Current, without its later F12 dispatch yet.
	enterObservedMissionScene(t, trial, 56, 2, false)
	trial.player(t, 3, 0, true)
	trial.session.mu.Lock()
	before := trial.session.selectedCore.missionSceneObservation
	trial.session.mu.Unlock()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	trial.activity.mu.Lock()
	err := trial.activity.reconcileLegacyEarthCheckpoint(ctx, trial.session)
	trial.activity.mu.Unlock()
	if err == nil {
		t.Fatal("canceled durable Dispatch succeeded")
	}
	if trial.session.selectedCore.missionSceneObservation != before {
		t.Fatal("failed Dispatch consumed the Current occurrence")
	}
	observeMissionScene(t, trial)
	if sceneObservationEpoch(trial) != 2 {
		t.Fatal("unconsumed occurrence did not retry")
	}
}

func TestSceneObservationMatchingArrivalPreservesEarnedState(t *testing.T) {
	t.Parallel()
	trial := darknessPairTrial(t)[0]
	for index, event := range []game.Event{
		{Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:13"}},
		{Type: "interaction.evidence", Data: map[string]any{"incident": 2934}},
	} {
		event.ID = fmt.Sprintf("scene-observation/earned/%d", index)
		if err := trial.activity.game.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	before := trial.activity.game.Snapshot()
	observeMissionScene(t, trial)
	after := trial.activity.game.Snapshot()
	if before.Revision != after.Revision || after.State["phase"] != "deploy_ghost" {
		t.Fatal("matching fresh manager replayed earned encounter state")
	}
}

func TestSceneObservationSuccessfulDispatchSurvivesFailedDrain(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	for _, trial := range trials {
		observeMissionScene(t, trial)
		trial.reconcile(t)
	}
	trial := trials[0]
	enterObservedMissionScene(t, trial, 56, 2, false)
	trial.player(t, 3, 0, true)
	// A peer staying Lunar now correctly retains its restriction. Queue an
	// actual script-generated statistic publication, then fail its peer write
	// after the scene Dispatch commits; the consumption invariant is unchanged.
	trial.activity.mu.Lock()
	seedErr := trial.activity.game.Dispatch(t.Context(), game.Event{ID: "scene-observer/pending-statistic", Type: "combat.report", Data: map[string]any{"kind": "kill"}})
	trial.activity.mu.Unlock()
	if seedErr != nil {
		t.Fatal(seedErr)
	}
	trials[1].conn.mu.Lock()
	trials[1].conn.fail = true
	trials[1].conn.mu.Unlock()
	trial.activity.mu.Lock()
	err := trial.activity.reconcileLegacyEarthCheckpoint(t.Context(), trial.session)
	trial.activity.mu.Unlock()
	if err == nil || sceneObservationEpoch(trial) != 2 {
		t.Fatal("test did not retain an effect-publication failure after Dispatch", err)
	}
	consumed := trial.session.selectedCore.missionSceneObservation
	if consumed == nil || consumed.index != 56 {
		t.Fatal("successful Dispatch lost its consumed occurrence")
	}
	trials[1].conn.mu.Lock()
	trials[1].conn.fail = false
	trials[1].conn.mu.Unlock()
	observeMissionScene(t, trial)
	trial.activity.mu.Lock()
	err = trial.activity.drain(t.Context())
	trial.activity.mu.Unlock()
	if err != nil || sceneObservationEpoch(trial) != 2 || trial.session.selectedCore.missionSceneObservation != consumed {
		t.Fatal("publication retry replayed the scene mutation", err)
	}
}

func TestSceneObservationActualReplacementRequiresOwnFreshArrival(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	old := trial.session
	oldObservation := old.selectedCore.missionSceneObservation
	if oldObservation == nil {
		t.Fatal("actual cold Queen admission did not consume its scene occurrence")
	}
	phase := trial.activity.game.Snapshot().State["phase"]
	old.closed.Store(true)
	old.server.Registry.unregister(old.id)
	replacement, join := admitTriggerReporter(t, trial.main, "scene-observation-replacement", 216)
	if replacement.selectedCore == old.selectedCore || replacement.selectedCore.missionSceneObservation != nil {
		t.Fatal("replacement inherited the retired manager's observation")
	}
	runTriggerAdmissionRequest(t, replacement, NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, replacement, 224)
	completeRestrictionArrivalLoad(t, replacement)
	if replacement.selectedCore.missionSceneObservation != nil {
		t.Fatal("readmission consumed the old native Started report")
	}
	trial.session, trial.join = replacement, join
	trial.player(t, 28, 1)
	completeRestrictionArrivalLoad(t, replacement)
	runTriggerAdmissionRequest(t, replacement, NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	if replacement.selectedCore.missionSceneObservation == nil ||
		replacement.selectedCore.missionSceneObservation == oldObservation {
		core := replacement.selectedCore
		t.Fatalf("fresh replacement manager could not observe the same actual Current: published=%v initialized=%v started=%v load=%d pending=%v floor=%d sequence=%d", core.Published, core.ClientSceneInitialized, core.Story.Started, core.Load.GoalPhase, core.Publication.loadPending(), core.respawnRestrictionFloor, core.Senses[core.primaryPlayerSensorKey()].Sequence)
	}
	if trial.activity.game.Snapshot().State["phase"] != phase {
		t.Fatal("replacement observation regressed earned mission phase")
	}
}

func TestSceneObservationDefersDuringCheckpointInterruption(t *testing.T) {
	t.Parallel()
	trial := darknessPairTrial(t)[0]
	observeMissionScene(t, trial)
	if err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: "scene-observation/qualified-death", Type: "combat.report",
		Data: map[string]any{"kind": "death", "checkpointWipe": true, "teamWipe": true}}); err != nil {
		t.Fatal(err)
	}
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("actual DarkWithin handler did not hold the checkpoint")
	}
	previous := trial.session.selectedCore.missionSceneObservation
	enterObservedMissionScene(t, trial, 56, 2, true)
	if sceneObservationEpoch(trial) != 1 || trial.session.selectedCore.missionSceneObservation != previous {
		t.Fatal("pending Current changed or consumed the interrupted scene")
	}
	if err := trial.activity.game.Dispatch(t.Context(), checkpointCancelledRespawn(game.Event{
		ID: "scene-observation/qualified-cancellation", Type: "player.respawned",
		Data: map[string]any{"scene": "lunar", "epoch": 1},
	})); err != nil {
		t.Fatal(err)
	}
	observeMissionScene(t, trial)
	if sceneObservationEpoch(trial) != 2 || trial.session.selectedCore.missionSceneObservation == previous {
		t.Fatal("qualified cancellation lost the retained actual Current arrival")
	}
}

func TestSceneObservationExplicitResumeRestoresOnlyItsFreshParticipant(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	for _, member := range trials {
		observeMissionScene(t, member)
	}
	host, guest := trials[0], trials[1]
	adapter := host.activity.activityAdapter()
	host.activity.mu.Lock()
	err := adapter.Resume(t.Context(), host.activity, "same-core-explicit-restore")
	host.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	demand := host.session.selectedCore.missionSceneRestore
	if demand == nil || demand.after != 1 {
		t.Fatal("Resume did not retain the observed primary's current highwater")
	}
	observeMissionScene(t, guest)
	observeMissionScene(t, host)
	if host.activity.game.Snapshot().State["scene"] != "" {
		t.Fatal("an unchanged peer or pre-Resume Started borrowed the restore demand")
	}
	feedbackObservedMissionScene(t, host, 2, false)
	if host.activity.game.Snapshot().State["scene"] != "" {
		t.Fatal("Ready-only reconstructed the resumed scene")
	}
	feedbackObservedMissionScene(t, host, 3, true)
	if host.activity.game.Snapshot().State["scene"] != "lunar" || host.session.selectedCore.missionSceneRestore != nil {
		t.Fatal("fresh Started did not consume the explicit restore exactly once")
	}
	enterObservedMissionScene(t, host, 56, 4, true)
	epoch := sceneObservationEpoch(host)
	observeMissionScene(t, guest)
	if host.activity.game.Snapshot().State["scene"] != "route-7-0" || sceneObservationEpoch(host) != epoch {
		t.Fatal("restore made an unchanged lagging peer replay its Current")
	}
}

func TestSceneObservationRestoreFloorPrecedesOneShotStarted(t *testing.T) {
	t.Parallel()
	trial := darknessPairTrial(t)[0]
	observeMissionScene(t, trial)
	demand := trial.activity.prepareMissionSceneRestore()
	event := game.Event{ID: "legacy-earth/observation/one-shot-during-resume", Type: "legacy.observation.restarted"}
	if demand == nil || demand.after != 1 {
		t.Fatal("missing pre-Dispatch restore floor")
	}
	if err := trial.activity.game.Dispatch(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	// C06 commits outside the activity event lock, before the ordinary input
	// callback. Reproduce that exact boundary between Resume dispatch/commit.
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: trial.session.serviceToken},
		trial.session.selectedCore.primaryPlayerSensorKey(), 8, 2, true, true)
	if _, err := trial.session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	trial.activity.commitMissionSceneRestore(demand)
	// A retransmitted Resume cannot move the floor past the received report.
	if err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "one-shot-during-resume"); err != nil {
		t.Fatal(err)
	}
	if trial.session.selectedCore.missionSceneRestore != demand || demand.after != 1 {
		t.Fatal("duplicate Resume consumed the one-shot Started")
	}
	observeMissionScene(t, trial)
	if trial.activity.game.Snapshot().State["scene"] != "lunar" || trial.session.selectedCore.missionSceneRestore != nil {
		t.Fatal("restore required a repeated F12 after accepting actual Started")
	}
}

func TestSceneObservationRestoreRejectsFailedDispatchAndChangedCurrent(t *testing.T) {
	t.Parallel()
	trial := darknessPairTrial(t)[0]
	observeMissionScene(t, trial)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := trial.activity.activityAdapter().Resume(ctx, trial.activity, "failed-restore"); err == nil {
		t.Fatal("canceled Resume dispatch succeeded")
	}
	if trial.session.selectedCore.missionSceneRestore != nil {
		t.Fatal("failed Resume created a restore demand")
	}
	demand := trial.activity.prepareMissionSceneRestore()
	enterObservedMissionScene(t, trial, 56, 2, true)
	trial.activity.commitMissionSceneRestore(demand)
	if trial.session.selectedCore.missionSceneRestore != nil {
		t.Fatal("old Current's restore demand escaped into a later occurrence")
	}
}
