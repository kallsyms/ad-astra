package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func lastArrayAVDefenseTrial(t *testing.T) (*retailPresentationTrial, retailPresentationSegment) {
	t.Helper()
	trial, source := lastArrayAVPrivate(t)
	primary, main := trial.sessions[1], trial.main
	trial.activity.startedAt = trial.origin
	primary.resourceJoinGeneration = main.resourceActivity.Generation
	main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, primary.selectedCore.Join.Identity.ConnectionIdentity)
	main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, main, account, character)
	main.lifetime, main.outbound = trial.ctx, make(chan outboundBatch, 8)
	echo, _ := lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
	lastArrayAVMonitor(t, trial, "station", echo, 1)
	lastArrayAVClear(t, trial, "sq_fallen_controlentrance01")
	lastArrayAVClear(t, trial, "sq_fallen_controlentrance_guards")
	deploy := laterEarthMoonRetailInput(t, source, "s0:c6:f18648:i1979:o292370")
	trial.Observe(t, 1, lastArrayAVPlayerBefore(t, source, deploy.FrameOrder))
	trial.Input(t, 1, deploy)
	echo, _ = lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
	lastArrayAVMonitor(t, trial, "assault", echo, 1)
	if trial.activity.game.Snapshot().State["wave"] != float64(1) {
		t.Fatal("did not earn first defense wave")
	}
	return trial, source
}

func lastArrayAVCheckpointInterrupt(t *testing.T, trial *retailPresentationTrial, id string) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	trial.Dispatch(t, game.Event{ID: id, Type: "combat.report", Data: map[string]any{
		"kind": "death", "solo": true, "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "array", "phase": state["phase"], "index": 72, "epoch": state["sceneEpoch"]},
	}})
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("checkpoint interruption not accepted")
	}
}

// Exercise the production checkpoint deliver/flush boundary with declared
// scene/retry plans. The generic native world unload/availability handshake is
// independently covered by checkpoint tests; this is not another full replay.
func lastArrayAVCommittedCheckpoint(t *testing.T, trial *retailPresentationTrial, cleared StorySensorKey) {
	t.Helper()
	activity, session := trial.activity, trial.sessions[1]
	state := activity.game.Snapshot().State
	definition, err := checkpointDefinitionFor(lastArrayDefinition(), "array", state["phase"].(string))
	if err != nil {
		t.Fatal(err)
	}
	oldEpoch := session.restorationWire().sensorEpoch
	checkpoint := &activity.checkpoint
	checkpoint.definition = definition
	checkpoint.state = &sceneCheckpoint{scene: "array", sceneEpoch: uint64(state["sceneEpoch"].(float64)), epoch: oldEpoch + 1, oldEpoch: oldEpoch,
		current: worldReference{bubbleReference: bubbleReference{Index: 72, Ordinal: 72, Kind: 1}}, step: 3}
	checkpoint.generate = func(name string, _ byte) ([]byte, error) { return lastArrayDefinition().Checkpoints.Generate(name) }
	body, err := checkpoint.ownedGenerator("array", oldEpoch+1)
	if err != nil {
		t.Fatal(err)
	}
	next := *checkpoint.state
	next.step = 4
	plan := checkpointPlan{Next: next, Actions: []checkpointAction{{Kind: "scene", Scene: body, SensorEpoch: oldEpoch + 1}}}
	live, err := checkpoint.live(activity, session)
	if err != nil {
		t.Fatal(err)
	}
	ready := true
	if err := plan.membership(live, nil, 2, 3, true, &ready); err != nil {
		t.Fatal(err)
	}
	before := session.selectedCore.MissionAuthority[cleared]
	mark := trial.PopulationMark()
	trial.connections[1].fail.Store(true)
	activity.mu.Lock()
	err = checkpoint.deliver(trial.ctx, activity, session, plan)
	activity.mu.Unlock()
	if err == nil || checkpoint.pending == nil || checkpoint.pending.wireDone || !reflect.DeepEqual(before, session.selectedCore.MissionAuthority[cleared]) || trial.PopulationMark() != mark {
		t.Fatal("unwritten checkpoint scene cleared population", err)
	}
	trial.connections[1].fail.Store(false)
	activity.mu.Lock()
	err = checkpoint.flush(trial.ctx, activity, session)
	activity.mu.Unlock()
	if err != nil {
		t.Fatal("actual scene retry/Reset", err)
	}
	if checkpoint.pending != nil || checkpoint.state.step != 4 || session.selectedCore.Senses[cleared].Sequence != 0 {
		t.Fatal("successful scene did not retire old sensed allocation", checkpoint.state)
	}
	switch cold := session.selectedCore.MissionAuthority[cleared].(type) {
	case nil:
		// The generic constructor can carry a reset-only annotation rather
		// than typed authority. Absence is a cold allocation, never the old
		// quota or actor generation; ResumeAllocation must create it below.
	case SquadSensorState:
		if cold.Generation != nil && *cold.Generation != 0 || cold.DesiredMemberCounts != nil && slices.ContainsFunc(*cold.DesiredMemberCounts, func(n int16) bool { return n > 0 }) {
			t.Fatal("reset retained exhausted squad", cold)
		}
	case ActorSensorState:
		if cold.Enabled || cold.Generation != nil && *cold.Generation != 0 || cold.Commands != nil {
			t.Fatal("reset retained retired actor lifetime", cold)
		}
	default:
		t.Fatal("reset retained an unexpected authority type", cold)
	}
	// The declared new-load probe uses the existing independent native F12
	// schema helper with this recipient's actual player key and loaded map.
	// No readiness helper resets its publication clock or retained authority.
	playerKey := session.selectedCore.primaryPlayerSensorKey()
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, playerKey, 9, 100, true, true)
	writeMSBUintBits(request.Body, 0, 10, uint64(oldEpoch+1)<<1)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	var refresh [8]byte
	binary.BigEndian.PutUint32(refresh[4:], uint32(9)^0x80000000)
	checkpoint.player.observeEpoch(playerKey, SAActivityClientRequestRefresh, refresh[:], &checkpoint.state.epoch)
	checkpoint.player.observeEpoch(playerKey, SAKind06, request.Body, &checkpoint.state.epoch)
	if !checkpoint.playerReady() {
		t.Fatal("fresh native-schema player admission did not qualify retry")
	}
	next = *checkpoint.state
	next.step = 5
	event := game.Event{ID: fmt.Sprintf("last-array-actual-checkpoint/%d", next.epoch), Type: definition.RetryType,
		Data: map[string]any{"scene": "array", "epoch": state["sceneEpoch"].(float64) + 1}}
	activity.mu.Lock()
	resumePlan := checkpointPlan{Next: next}
	live, err = checkpoint.live(activity, session)
	if err == nil {
		err = resumePlan.membership(live, nil, 3, 0, false, nil)
	}
	if err == nil {
		resumePlan.Actions = append(resumePlan.Actions, checkpointAction{Kind: "retry", Retry: &event, SensorEpoch: next.epoch})
		err = checkpoint.deliver(trial.ctx, activity, session, resumePlan)
	}
	activity.mu.Unlock()
	if err != nil {
		t.Fatal("actual checkpoint retry/script/projector", err)
	}
	if activity.game.Snapshot().State["interrupted"] != false || session.restorationWire().sensorEpoch != oldEpoch+1 {
		t.Fatal("retry did not enter new owned epoch")
	}
}

func TestLastArrayAVActualCheckpointReconstructsPartiallyClearedRequiredWave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := lastArrayAVDefenseTrial(t)
		lastArrayAVClear(t, trial, "sq_hive_assault_thrall_first1")
		key := StorySensorKey{lastArrayRoom, 1, 43}
		before := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore, key).(SquadSensorState)
		if before.DesiredMemberCounts == nil || !slices.Equal(*before.DesiredMemberCounts, []int16{0}) {
			t.Fatal("partial required cohort was not actually retired", before)
		}
		survivorKey := StorySensorKey{lastArrayRoom, 1, 53}
		session := trial.sessions[1]
		survivor := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, survivorKey)
		lastArrayAVCheckpointInterrupt(t, trial, "partial-wave-cancellable")
		state := trial.activity.game.Snapshot().State
		trial.Dispatch(t, game.Event{ID: "partial-wave-cancel", Type: "player.respawned", Data: map[string]any{"scene": "array", "epoch": state["sceneEpoch"], "checkpointCancelled": true}})
		if !reflect.DeepEqual(before, trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key)) ||
			!reflect.DeepEqual(survivor, trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, survivorKey)) {
			t.Fatal("cancellation changed a partial wave allocation")
		}
		// Observer restoration owns its fresh-player floor through the actual
		// shared API; a raw script event alone is not the supported operation.
		trial.activity.mu.Lock()
		err := trial.activity.resumeMissionScene(trial.ctx, game.Event{ID: "partial-wave-observer", Type: "strike.observation.restarted"})
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		observerPlayer := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, session.selectedCore.primaryPlayerSensorKey(), 9, session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()].Sequence+1, true, true)
		writeMSBUintBits(observerPlayer.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
		if err := lastArrayAVInput(t, trial, 1, observerPlayer); err != nil {
			t.Fatal(err)
		}
		if trial.activity.game.Snapshot().State["ready"] != true {
			t.Fatal("actual observer restoration did not regain scene readiness")
		}
		retired := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(SquadSensorState)
		if retired.DesiredMemberCounts == nil || !slices.Equal(*retired.DesiredMemberCounts, []int16{0}) ||
			!reflect.DeepEqual(survivor, trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, survivorKey)) {
			t.Fatal("observer refilled the cleared cohort or reallocated its living survivor")
		}
		lastArrayAVCheckpointInterrupt(t, trial, "partial-wave-wipe")
		lastArrayAVCommittedCheckpoint(t, trial, key)
		for _, index := range []int{43, 53} {
			state := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore, StorySensorKey{lastArrayRoom, 1, index}).(SquadSensorState)
			if state.Generation == nil || *state.Generation == 0 || state.DesiredMemberCounts == nil || !slices.ContainsFunc(*state.DesiredMemberCounts, func(n int16) bool { return n > 0 }) {
				t.Fatal("new load did not allocate fresh required cohort", index, state)
			}
		}
		// Generations are scoped to the reloaded native epoch: a fresh actor
		// may start at1 again. An old epoch's fully consumed report cannot
		// discharge the new allocation merely because that number matches.
		fresh := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(SquadSensorState)
		stale := lastArrayAVRequest(t, session, key, bapwire.SchemaFields{0: {Scalar: uint64(*fresh.Generation)}, 10: {Fields: bapwire.SchemaFields{
			0: {Scalar: 1}, 1: {Array: &bapwire.SchemaArray{Count: 1, Entries: map[int]bapwire.SchemaFields{0: {0: {Scalar: uint64(uint32(3) ^ 0x80000000)}}}}},
		}}})
		writeMSBUintBits(stale.Body, 0, 10, uint64(session.restorationWire().sensorEpoch-1)<<1)
		if err := lastArrayAVInput(t, trial, 1, stale); err != nil {
			t.Fatal(err)
		}
		if trial.activity.game.Snapshot().State["currentClears"].(map[string]any)["sq_hive_assault_thrall_first1"] == true {
			t.Fatal("old native epoch consumed the reconstructed cohort")
		}
		for _, names := range [][]string{{"sq_hive_assault_thrall_first1", "sq_hive_assault_heavy01a"}, {"sq_hive_assault_trooper02a", "sq_hive_assault_heavy02a"}, {"sq_hive_assault_trooper03a", "sq_hive_assault_heavy03a"}} {
			for _, name := range names {
				lastArrayAVClear(t, trial, name)
			}
		}
		if trial.activity.game.Snapshot().State["phase"] != "finish" {
			t.Fatal("post-checkpoint fresh quotas cannot finish defense")
		}
		finish := lastArrayAVFinishInput(t, source, 19979)
		trial.AdvanceTo(t, finish.TimestampUS)
		// Completion uses the fresh current-load player report that ordinarily
		// accompanies the return approach, rather than borrowing the probe from
		// checkpoint admission before all six required cohorts were cleared.
		player := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, session.selectedCore.primaryPlayerSensorKey(), 9, 200, true, true)
		writeMSBUintBits(player.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
		if _, err := session.destinationCoreSensorFeedback(player); err != nil {
			t.Fatal(err)
		}
		if !missionAdmittedPlayerReady(session.selectedCore, session.restorationWire()) {
			t.Fatal("current return approach lacks fresh admitted player")
		}
		primary, request := trial.request(t, 1, finish)
		_, err = runCinematicStoryOperation(t, trial.main, func(ctx context.Context) error { return primary.handleGeneratedStory(ctx, request) }, false)
		if err != nil {
			t.Fatal("post-checkpoint return/award writer", err)
		}
		if trial.activity.game.Snapshot().State["completed"] != true {
			state := trial.activity.game.Snapshot().State
			in, decodeErr := DecodeStoryIncident(request.Body)
			trigger, triggerErr := DecodeTriggerIncident(in)
			t.Fatal("fresh post-checkpoint defense failed actual return completion", "phase", state["phase"], "scene", state["scene"], "ready", state["ready"], "interrupted", state["interrupted"], "defense", state["defenseComplete"], "playerReady", missionAdmittedPlayerReady(session.selectedCore, session.restorationWire()), "load", session.selectedCore.Load, "cinematic", trial.activity.cinematic != nil, "decoded", decodeErr, triggerErr, "owned", trigger.ownedBy(session.selectedCore.Join.Identity.CharacterKey), "pending", len(trial.activity.storyPending))
		}
		_, character, err := trial.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		receipt, found, err := trial.main.server.Store.ActivityAwardReceipt(t.Context(), trial.activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.CompletedAtUnixMilli == 0 {
			t.Fatal("post-checkpoint completion omitted actual award", found, err)
		}
		t.Logf("LAST_ARRAY_CHECKPOINT_POPULATION old_epoch=1 new_epoch=2 required_groups=6 completed=true")
	})
}

func TestLastArrayAVActualCheckpointReconstructsRetiredStationActor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, _ := lastArrayAVPrivate(t)
		echo, _ := lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
		lastArrayAVMonitor(t, trial, "guards", echo, 1)
		actor := lastArrayFixedActors[1]
		key := StorySensorKey{lastArrayRoom, 2, actor.Index}
		session := trial.sessions[1]
		authority := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState)
		generation := *authority.Generation
		for _, body := range []uint64{7, 0} {
			if body == 0 {
				state := trial.activity.game.Snapshot().State
				trial.Dispatch(t, game.Event{ID: "station-owned-terminal", Type: "strike.actor.killed", Data: map[string]any{"name": actor.ID, "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "authorityGeneration": generation, "killed": true, "requiresDeathWitness": true}})
			}
			fields := bapwire.SchemaFields{0: {Scalar: uint64(generation)}, 8: {Scalar: body}, 9: {Scalar: 15}, 10: {Scalar: 0}}
			if err := lastArrayAVInput(t, trial, 1, lastArrayAVRequest(t, session, key, fields)); err != nil {
				t.Fatal(err)
			}
		}
		if trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState).Enabled {
			t.Fatal("station sample was not actually retired")
		}
		lastArrayAVCheckpointInterrupt(t, trial, "station-fixed-wipe")
		lastArrayAVCommittedCheckpoint(t, trial, key)
		echo, _ = lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
		lastArrayAVMonitor(t, trial, "guards", echo, 1)
		mark := trial.PopulationMark()
		trial.Refresh(t, 1)
		seen := false
		for _, row := range trial.PopulationObservations()[mark:] {
			if row.Key == key && row.Record.Bits > 2 && bitAt(row.Record.Data, 1) != 0 {
				lastArrayAVAssertActorRecord(t, row.Record, actor)
				seen = true
			}
		}
		if !seen {
			t.Fatal("fresh guard entry omitted new actor command/lifetime")
		}
	})
}
