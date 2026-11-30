package bap

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type startupPresentationFaultStore struct {
	game.Store
	fail     atomic.Bool
	attempts atomic.Int32
}

func (store *startupPresentationFaultStore) CommitGameState(ctx context.Context, id string, prior uint64, state, event []byte, keys ...string) error {
	var decoded game.Event
	if err := json.Unmarshal(event, &decoded); err != nil {
		return err
	}
	if decoded.Type == "mission.startup.presentation.elapsed" {
		store.attempts.Add(1)
		if store.fail.Load() {
			return errors.New("injected startup elapsed commit failure")
		}
	}
	return store.Store.CommitGameState(ctx, id, prior, state, event, keys...)
}

func newStartupPresentationRecoveryTrial(t *testing.T, offset time.Duration) (*retailPresentationTrial, retailPresentationAnchor, retailPresentationObservation) {
	t.Helper()
	segment := loadRetailPresentationSegment(t, "initial-brackets.json", "restoration-startup")
	var ready, started retailPresentationInput
	var intro, landing retailPresentationAnchor
	for _, input := range segment.OriginalInputs {
		switch input.ID {
		case "s0:c2:f2125:i34:o10933":
			ready = input
		case "s0:c2:f2210:i43:o12735":
			started = input
		}
	}
	for _, anchor := range segment.Anchors {
		switch anchor.FrameOrder {
		case 2221:
			intro = anchor
		case 2254:
			landing = anchor
		}
	}
	if ready.ID == "" || started.ID == "" || intro.ID == "" || landing.ID == "" {
		t.Fatal("independent startup recovery bracket incomplete")
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "restoration", Selection: restorationActivity,
		Scenes: map[int]int32{1: 56, 2: 56}, Startup: true, OriginUS: ready.TimestampUS})
	// A non-millisecond sensor anchor is ordinary real clock state. This
	// diagnostic offset is not a captured mission input or a policy delay.
	for _, session := range trial.sessions {
		session.restorationWire().sensorClockAt = session.restorationWire().sensorClockAt.Add(offset)
	}
	trial.Input(t, 1, ready)
	trial.Input(t, 1, started)
	for _, observation := range trial.Observations() {
		if observation.Key == intro.Resource.key(t) && observation.State.Marker == intro.Authority.Marker {
			return trial, landing, observation
		}
	}
	t.Fatal("real startup did not publish the independently captured intro")
	return nil, retailPresentationAnchor{}, retailPresentationObservation{}
}

func startupPresentationDeadline(t *testing.T, trial *retailPresentationTrial) time.Time {
	t.Helper()
	pending, _ := trial.activity.game.Snapshot().State["startupPresentation"].(map[string]any)
	deadline, ok := pending["deadline"].(float64)
	if !ok || pending["status"] != "pending" {
		t.Fatal("real startup did not retain its pending presentation deadline", pending)
	}
	return time.UnixMilli(int64(deadline))
}

func TestStartupPresentationFractionalClockCannotPublishOneTickEarly(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, landing, intro := newStartupPresentationRecoveryTrial(t, 123456*time.Nanosecond)
		deadline := startupPresentationDeadline(t, trial)
		mark := trial.Mark()
		time.Sleep(time.Until(deadline) - time.Nanosecond)
		trial.AssertNone(t, mark, landing.Resource.key(t))
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		trial.Assert(t, mark, []StorySensorKey{landing.Resource.key(t)}, landing)
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == landing.Resource.key(t) {
				if observation.State.StartTick-intro.State.StartTick != 25 || observation.State.StartTick != int32(observation.Header-1) {
					t.Fatal("fractional anchor lost the independent native activation interval", intro, observation)
				}
			}
		}
	})
}

func TestStartupPresentationRetiresDifferentCurrentAndNativeReset(t *testing.T) {
	t.Parallel()
	for _, boundary := range []string{"Current crossing", "native reset"} {
		t.Run(boundary, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
				deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
				session := trial.sessions[1]
				session.mu.Lock()
				if boundary == "Current crossing" {
					session.restorationWire().current = &bubbleReference{Index: 104, Ordinal: 104}
					session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
				} else {
					session.restorationWire().sensorEpoch++
				}
				session.mu.Unlock()
				time.Sleep(time.Until(deadline))
				synctest.Wait()
				trial.AssertNone(t, mark, landing.Resource.key(t))
				pending := trial.activity.game.Snapshot().State["startupPresentation"].(map[string]any)
				if pending["status"] != "retired" || len(trial.activity.game.Snapshot().Pending) != 0 {
					t.Fatal("retired startup presentation held gameplay outbox", pending)
				}
			})
		})
	}
}

func TestStartupPresentationReopenKeepsDeadlineAndMissingCurrentPending(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
		deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
		session := trial.sessions[1]
		session.mu.Lock()
		current := session.restorationWire().current
		session.restorationWire().current = nil
		session.mu.Unlock()
		time.Sleep(time.Until(deadline))
		synctest.Wait()
		trial.AssertNone(t, mark, landing.Resource.key(t))
		definition, _ := trial.activity.activityDefinition()
		script, _ := definition.gameDefinition()
		script.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, script, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.mu.Lock()
		trial.activity.game = reopened
		trial.activity.mu.Unlock()
		if startupPresentationDeadline(t, trial) != deadline {
			t.Fatal("reopen moved an already armed retail presentation deadline")
		}
		session.mu.Lock()
		session.restorationWire().current = current
		session.mu.Unlock()
		trial.activity.mu.Lock()
		err = trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		trial.Assert(t, mark, []StorySensorKey{landing.Resource.key(t)}, landing)
	})
}

func TestStartupPresentationRetriesFailedWriteWithFrozenActivation(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
		deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
		session := trial.sessions[1]
		connection := trial.connections[1]
		connection.fail.Store(true)
		time.Sleep(time.Until(deadline))
		synctest.Wait()
		trial.AssertNone(t, mark, landing.Resource.key(t))
		state := trial.activity.game.Snapshot()
		if len(state.Pending) != 1 || state.Pending[0].Objective != "presentation/startup-landing" {
			t.Fatal("failed whole write lost durable landing intent", state.Pending)
		}
		prepared := session.selectedCore.MissionAuthority[landing.Resource.key(t)].(SequenceSensorState)
		connection.fail.Store(false)
		time.Sleep(missionDeadlineRetryInitial)
		synctest.Wait()
		trial.Assert(t, mark, []StorySensorKey{landing.Resource.key(t)}, landing)
		if len(trial.activity.game.Snapshot().Pending) != 0 {
			t.Fatal("successful retry retained the landing outbox command")
		}
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == landing.Resource.key(t) && observation.State.StartTick != prepared.StartTick {
				t.Fatal("late retry resampled an uncertain native activation", observation, prepared)
			}
		}
	})
}

func TestStartupPresentationDispatchFailureUsesBoundedRetry(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
		deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
		store := &startupPresentationFaultStore{Store: trial.main.server.Store}
		store.fail.Store(true)
		definition, _ := trial.activity.activityDefinition()
		script, _ := definition.gameDefinition()
		script.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, script, store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.mu.Lock()
		trial.activity.game = reopened
		trial.activity.mu.Unlock()
		time.Sleep(time.Until(deadline))
		synctest.Wait()
		if store.attempts.Load() != 1 || startupPresentationDeadline(t, trial) != deadline {
			t.Fatal("failed dispatch consumed or immediately retried the original deadline", store.attempts.Load())
		}
		trial.AssertNone(t, mark, landing.Resource.key(t))
		time.Sleep(missionDeadlineRetryInitial - time.Nanosecond)
		synctest.Wait()
		if store.attempts.Load() != 1 {
			t.Fatal("failed durable dispatch bypassed retry backoff", store.attempts.Load())
		}
		store.fail.Store(false)
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if store.attempts.Load() != 2 {
			t.Fatal("the same durable intent did not retry once at its bounded wakeup", store.attempts.Load())
		}
		trial.Assert(t, mark, []StorySensorKey{landing.Resource.key(t)}, landing)
	})
}

func TestStartupPresentationGuestCannotRetireTheHostSource(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
		deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
		group := &missionGroup{host: trial.activity}
		trial.activity.mu.Lock()
		trial.activity.group = group
		trial.activity.mu.Unlock()
		// This facade shares the real durable Runtime but its native manager is
		// elsewhere. It must neither arm a second wakeup nor retire host intent.
		guest := &activityInstance{kind: trial.activity.kind, policy: trial.activity.policy, game: trial.activity.game, group: group}
		guest.sockets[0] = &Session{}
		guest.sockets[0].restorationWire().current = &bubbleReference{Index: 104, Ordinal: 104}
		guest.mu.Lock()
		guest.scheduleStartupPresentation(trial.ctx)
		guest.mu.Unlock()
		if guest.startupPresentationTimer != nil {
			t.Fatal("guest facade armed a second shared startup timer")
		}
		// Avoid changing ordinary group projection in this isolated ownership
		// control; the host's already armed timer and real source remain intact.
		trial.activity.mu.Lock()
		trial.activity.group = nil
		trial.activity.mu.Unlock()
		time.Sleep(time.Until(deadline))
		synctest.Wait()
		trial.Assert(t, mark, []StorySensorKey{landing.Resource.key(t)}, landing)
	})
}

func TestStartupPresentationPreviousCoordinatorCallbackIsInert(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
		deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
		trial.activity.mu.Lock()
		trial.activity.group = &missionGroup{host: &activityInstance{}}
		trial.activity.mu.Unlock()
		time.Sleep(time.Until(deadline))
		synctest.Wait()
		trial.AssertNone(t, mark, landing.Resource.key(t))
		trial.activity.mu.Lock()
		if trial.activity.startupPresentationTimer != nil {
			trial.activity.mu.Unlock()
			t.Fatal("previous coordinator retained a fired timer as live demand")
		}
		trial.activity.mu.Unlock()
		if startupPresentationDeadline(t, trial) != deadline {
			t.Fatal("previous coordinator consumed another host's presentation intent")
		}
	})
}

func TestStartupPresentationFailedWriteSurvivesLegacyObservationRestart(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
		deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
		trial.connections[1].fail.Store(true)
		time.Sleep(time.Until(deadline))
		synctest.Wait()
		session := trial.sessions[1]
		session.mu.Lock()
		prepared := session.selectedCore.MissionAuthority[landing.Resource.key(t)].(SequenceSensorState)
		session.selectedCore.ClientSceneInitialized = false
		session.mu.Unlock()
		trial.activity.mu.Lock()
		adapter := trial.activity.activityAdapter()
		err := adapter.Resume(trial.ctx, trial.activity, "test-same-native-occurrence")
		if err == nil {
			err = trial.activity.drain(trial.ctx)
		}
		trial.activity.mu.Unlock()
		if !errors.Is(err, errStoryStreamPending) || len(trial.activity.presentationRetired) != 0 {
			t.Fatal("transient empty scene retired the uncertain original landing", err)
		}
		trial.AssertNone(t, mark, landing.Resource.key(t))
		trial.connections[1].fail.Store(false)
		session.mu.Lock()
		session.selectedCore.ClientSceneInitialized = true
		key := session.selectedCore.primaryPlayerSensorKey()
		session.mu.Unlock()
		// This complete native-shaped C06 is a lifecycle diagnostic, not an
		// invented retail timeline input. The retail interval case is separate.
		request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, key, 7, 3, true, true)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		trial.activity.mu.Lock()
		err = trial.activity.input(trial.ctx, session, request)
		trial.activity.mu.Unlock()
		if err != nil {
			snapshot := trial.activity.game.Snapshot()
			t.Fatalf("fresh same-scene Started: %v; scene=%v epoch=%v observation=%v readiness=%+v nativeObservation=%+v restore=%+v",
				err, snapshot.State["scene"], snapshot.State["sceneEpoch"], snapshot.State["observationEpoch"], session.selectedCore.missionSceneReadiness,
				session.selectedCore.missionSceneObservation, session.selectedCore.missionSceneRestore)
		}
		trial.Assert(t, mark, []StorySensorKey{landing.Resource.key(t)}, landing)
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == landing.Resource.key(t) && observation.State.StartTick != prepared.StartTick {
				t.Fatal("observation restart resampled the frozen first activation", observation, prepared)
			}
		}
	})
}

func TestStartupPresentationUsesReplacementSceneReadiness(t *testing.T) {
	t.Parallel()
	trial := newPresentationServingTrial(t)
	trial.player(t, 2, true, true)
	core, wire := trial.session.selectedCore, trial.session.restorationWire()
	observation := core.currentMissionSceneObservation(trial.session, wire)
	if !core.missionScenePlayerFresh(observation, core.Senses[core.primaryPlayerSensorKey()]) {
		t.Fatal("replacement fixture has no fresh Started")
	}
	trial.session.commitMissionSceneObservation(core, observation)
	guard := missionPresentationGuard{selection: core.Selection, seed: core.MissionSeed, scene: wire.current.Index,
		epoch: wire.sensorEpoch, occurrence: core.PhaseScenes.occurrence}
	if err := guard.validateStoryPublication(trial.session, core); err != nil {
		t.Fatal("old manager's sequence floor rejected an independently fresh replacement", err)
	}
	core.missionSceneReadiness.after = 2
	if err := guard.validateStoryPublication(trial.session, core); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("startup proof borrowed a stale replacement Started", err)
	}
}

func TestStartupPresentationEmptyScriptSceneDoesNotHideNativeSupersession(t *testing.T) {
	t.Parallel()
	for _, boundary := range []string{"Current crossing", "native reset"} {
		t.Run(boundary, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, landing, _ := newStartupPresentationRecoveryTrial(t, 0)
				deadline, mark := startupPresentationDeadline(t, trial), trial.Mark()
				trial.connections[1].fail.Store(true)
				time.Sleep(time.Until(deadline))
				synctest.Wait()
				trial.activity.mu.Lock()
				err := trial.activity.activityAdapter().Resume(trial.ctx, trial.activity, "test-retired-native-source")
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				session := trial.sessions[1]
				session.mu.Lock()
				if boundary == "Current crossing" {
					session.restorationWire().current = &bubbleReference{Index: 104, Ordinal: 104}
					session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
				} else {
					session.restorationWire().sensorEpoch++
				}
				session.mu.Unlock()
				trial.activity.mu.Lock()
				err = trial.activity.drain(trial.ctx)
				trial.activity.mu.Unlock()
				if err != nil || len(trial.activity.game.Snapshot().Pending) != 0 || len(trial.activity.presentationRetired) != 1 {
					t.Fatal("missing script scene masked a positively retired native source", err)
				}
				trial.AssertNone(t, mark, landing.Resource.key(t))
			})
		})
	}
}
