package bap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type presentationServingTrial struct {
	activity *activityInstance
	session  *Session
	join     SelectedAccountRequest
	scenes   []authoredStrikeScene
	command  game.Command
	cues     []storySensorCommand
	state    map[string]any
	conn     *storyPartialWriteConn
}

func newPresentationServingTrial(t *testing.T) presentationServingTrial {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	activity := &activityInstance{kind: "restoration", id: t.Name()}
	main.activity = activity
	session, join := admitGeneratedMissionForTest(t, main, "presentation-primary", restorationActivity)
	if err := session.attachGeneratedMission(activity.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := session.publishSelectedAccountCore(join); err != nil {
		t.Fatal(err)
	}
	core, wire := session.selectedCore, session.restorationWire()
	core.Publication.stop()
	core.Published, core.ClientSceneInitialized, core.Story.Started, core.Story.Ready = true, true, true, true
	core.PendingMissionSceneLoad, core.Load.GoalPhase = nil, 0
	wire.current = &bubbleReference{Ordinal: 56, Index: 56}
	wire.active, wire.handoff, wire.pendingScene = true, false, nil
	core.PhaseScenes.observeCurrent(*wire.current)
	_, world := core.publicationGameplayClock()
	clock, err := newGameplayClock(world, 100)
	if err != nil {
		t.Fatal(err)
	}
	core.commitGameplayClock(clock)
	wire.restoreSensorClock(sensorClockState{Sequence: 500, Frame: 500, At: time.Now()})
	connection := &storyPartialWriteConn{}
	session.conn, session.cryptoReady = connection, true
	session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	session.outbound = make(chan outboundBatch, 4)
	return presentationServingTrial{
		activity: activity, session: session, join: join, conn: connection,
		scenes:  []authoredStrikeScene{{ID: "source", Index: 56}, {ID: "next", Index: 96}},
		command: game.Command{ID: "earned/0", Type: "encounter.activate", Objective: "presentation/scan"},
		cues:    []storySensorCommand{primarySequenceCommand(0x0de80b0d, "seq_m_intro", 0)},
		state: map[string]any{"scene": "source", "sceneEpoch": float64(1), "presentationCues": map[string]any{
			"presentation/scan": map[string]any{"owner": "scene", "scene": "source", "epoch": float64(1)},
		}},
	}
}

func (trial presentationServingTrial) player(t *testing.T, sequence uint32, ready, started bool) {
	t.Helper()
	request := startupPlayerSensorRequest(t, trial.join, trial.session.selectedCore.primaryPlayerSensorKey(), 7, sequence, ready, started)
	decoded, err := DecodeStorySense(request.Body)
	if err != nil || len(decoded.Records) != 1 {
		t.Fatal("complete native-shaped player fixture did not decode", err)
	}
	record := decoded.Records[0]
	record.LoadEpoch = trial.session.restorationWire().sensorEpoch
	if trial.session.selectedCore.Senses == nil {
		trial.session.selectedCore.Senses = make(map[StorySensorKey]StorySenseRecord)
	}
	trial.session.selectedCore.Senses[record.Sensor] = record
}

func (trial presentationServingTrial) project(ctx context.Context) error {
	return trial.activity.projectMissionPresentationCommands(ctx, trial.command, trial.state, trial.cues, trial.scenes)
}

func (trial presentationServingTrial) id() string {
	return trial.command.Type + "/" + trial.command.Objective + "/" + trial.command.ID
}

func TestMissionPresentationColdReadinessDoesNotRetireFirstCue(t *testing.T) {
	t.Parallel()
	trial := newPresentationServingTrial(t)
	current := trial.session.restorationWire().current
	trial.session.restorationWire().current = nil
	if err := trial.project(t.Context()); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("missing Current was not pending", err)
	}
	trial.session.restorationWire().current = current
	for index, readiness := range [][2]bool{{false, false}, {true, false}, {false, true}} {
		trial.player(t, uint32(index+1), readiness[0], readiness[1])
		if err := trial.project(t.Context()); !errors.Is(err, errStoryStreamPending) {
			t.Fatal("incomplete player readiness was not pending", readiness, err)
		}
	}
	if len(trial.session.outbound) != 0 || len(trial.activity.presentationRetired) != 0 || len(trial.activity.storyPending) != 0 {
		t.Fatal("cold readiness consumed, retired or published the cue")
	}
	trial.player(t, 4, true, true)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- trial.project(ctx) }()
	batch := nextStoryBatch(t, ctx, trial.session)
	if err := finishStoryBatch(trial.session, batch); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !trial.activity.storyApplied[trial.id()] {
		t.Fatal("matching Started failed to deliver its first cue", err)
	}
}

func TestMissionPresentationQueuedCrossingCannotWriteOrBlockNextCommand(t *testing.T) {
	t.Parallel()
	trial := newPresentationServingTrial(t)
	trial.player(t, 1, true, true)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- trial.project(ctx) }()
	batch := nextStoryBatch(t, ctx, trial.session)
	receipt := batch.messages[0].missionPublication
	trial.session.mu.Lock()
	trial.session.restorationWire().current = &bubbleReference{Ordinal: 96, Index: 96}
	trial.session.selectedCore.PhaseScenes.observeCurrent(*trial.session.restorationWire().current)
	trial.session.mu.Unlock()
	if err := finishStoryBatch(trial.session, batch); !errors.Is(err, errStoryPublicationScope) {
		t.Fatal("queued old-scene bytes crossed the writer guard", err)
	}
	if err := <-done; err != nil {
		t.Fatal("retired optional cue blocked its outbox", err)
	}
	if trial.conn.writes != 0 || receipt.written.Load() || !receipt.retired.Load() || !trial.activity.presentationRetired[trial.id()] ||
		trial.activity.storyApplied[trial.id()] || len(trial.activity.storyPending) != 0 || trial.session.selectedCore.MissionPublishing {
		t.Fatal("retired cue fabricated delivery, retained the publication lock, or wrote late bytes")
	}
	// A subsequent ordinary gameplay command keeps its own serving path.
	go func() {
		done <- trial.activity.projectStoryCommands(ctx, "next-gameplay", []storySensorCommand{
			primarySensorCommand(storyCommonRegistry, "lifetime", 16, initialActivityLifetimeState(ActivityLifetimePlaying)),
		})
	}()
	next := nextStoryBatch(t, ctx, trial.session)
	if err := finishStoryBatch(trial.session, next); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !trial.activity.storyApplied["next-gameplay"] {
		t.Fatal("retirement blocked downstream gameplay", err)
	}
}

func TestMissionPresentationRetrySeparatesObservationRestartFromNativeReset(t *testing.T) {
	t.Parallel()
	for _, reset := range []bool{false, true} {
		t.Run(fmt.Sprintf("native-reset=%t", reset), func(t *testing.T) {
			trial := newPresentationServingTrial(t)
			trial.player(t, 1, true, true)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			trial.conn.fail = true
			go func() { done <- trial.project(ctx) }()
			failed := nextStoryBatch(t, ctx, trial.session)
			receipt := failed.messages[0].missionPublication
			if err := finishStoryBatch(trial.session, failed); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			trial.conn.fail = false
			if reset {
				key, err := trial.cues[0].sensorKey("restoration")
				if err != nil {
					t.Fatal(err)
				}
				// A newer constructor can already own a stopped global. Retiring
				// the uncertain old cue must not overwrite its arguments/state.
				constructor := SequenceSensorState{StartTick: -1, Marker: SequenceStoppedMarker, Arguments: []uint32{17}, Source: nullSensorReference()}
				trial.session.restorationWire().sensorEpoch++
				trial.session.selectedCore.MissionAuthority[key] = constructor
				if err := trial.project(ctx); err != nil || len(trial.session.outbound) != 0 || !trial.activity.presentationRetired[trial.id()] {
					t.Fatal("same-map native reset did not retire the old cue", err)
				}
				if !reflect.DeepEqual(trial.session.selectedCore.MissionAuthority[key], constructor) || receipt.written.Load() || !receipt.retired.Load() {
					t.Fatal("retirement replaced a newer constructor or claimed the failed write")
				}
				return
			}
			trial.state["observationEpoch"] = float64(1)
			go func() { done <- trial.project(ctx) }()
			retry := nextStoryBatch(t, ctx, trial.session)
			if !reflect.DeepEqual(feedbackBatchRows(t, failed), feedbackBatchRows(t, retry)) {
				t.Fatal("an observation-only restart changed the frozen cue")
			}
			if err := finishStoryBatch(trial.session, retry); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil || !receipt.written.Load() || receipt.retired.Load() {
				t.Fatal("same-occurrence retry lost its exact receipt", err)
			}
		})
	}
}

func TestMissionPresentationStaleOutboxPrecedesClearedEarnedPredicate(t *testing.T) {
	t.Parallel()
	trial := newPresentationServingTrial(t)
	trial.player(t, 1, true, true)
	definition := game.Definition{Activity: "presentation-serving", Source: game.AuthoredStrikeScript(`(function(ctx) {
        ctx.on("earn", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "source");
            ctx.state.earned = true;
            AuthoredStrikeCommon.presentation(ctx, "scan");
            ctx.emit("encounter.activate", {id:"recovery"});
        });
        ctx.on("reset", function() { AuthoredStrikeCommon.retry(ctx.state); delete ctx.state.earned; });
    })`), Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"presentation/scan", "recovery"}}}}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "earned", Type: "earn"}); err != nil {
		t.Fatal(err)
	}
	cueEffects := 0
	adapter := (authoredStrikeSpec{Catalog: "restoration", Scenes: trial.scenes,
		Effects: func(command game.Command, state map[string]any) ([]storySensorCommand, error) {
			if command.Objective == "presentation/scan" {
				cueEffects++
				if state["earned"] != true {
					return nil, errors.New("original earned interaction no longer exists")
				}
				return trial.cues, nil
			}
			return []storySensorCommand{stopSequenceCommand(0x0de80b0d, "seq_m_intro")}, nil
		}}).adapter()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	drain := func() error {
		state := runtime.Snapshot().State
		return runtime.Drain(ctx, func(command game.Command) error { return adapter.Project(ctx, trial.activity, command, state) })
	}
	trial.conn.fail = true
	go func() { done <- drain() }()
	failed := nextStoryBatch(t, ctx, trial.session)
	if err := finishStoryBatch(trial.session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "reset", Type: "reset"}); err != nil {
		t.Fatal(err)
	}
	trial.conn.fail = false
	go func() { done <- drain() }()
	recovery := nextStoryBatch(t, ctx, trial.session)
	if err := finishStoryBatch(trial.session, recovery); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || cueEffects != 1 || len(runtime.Snapshot().Pending) != 0 || !trial.activity.presentationRetired[trial.id()] {
		t.Fatal("stale cue evaluated cleared predicate or blocked recovery", err, cueEffects, runtime.Snapshot().Pending)
	}
}

func TestMissionPresentationDeadOwnedPlayerAndCarryChangesRemainSeparate(t *testing.T) {
	t.Parallel()
	trial := newPresentationServingTrial(t)
	trial.player(t, 1, true, true)
	core := trial.session.selectedCore
	player := core.Senses[core.primaryPlayerSensorKey()]
	player.PlayerState.Core.Unknown0A = true
	core.Senses[player.Sensor] = player
	if missionInteractionPlayerReady(core, trial.session.restorationWire()) || !missionPresentationPlayerReady(trial.session, core, trial.session.restorationWire()) {
		t.Fatal("presentation changed living-player interaction admission")
	}
	// This deliberately unresolved carry would fail the ordinary carry
	// resolver. A narrative projection must not attempt that separate path.
	adapter := (authoredStrikeSpec{Catalog: "restoration", Scenes: trial.scenes,
		Carries: []authoredStrikeCarryBinding{{ID: "unresolved-carry", Scene: "source"}},
		Effects: func(game.Command, map[string]any) ([]storySensorCommand, error) { return trial.cues, nil },
	}).adapter()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- adapter.Project(ctx, trial.activity, trial.command, trial.state) }()
	batch := nextStoryBatch(t, ctx, trial.session)
	if err := finishStoryBatch(trial.session, batch); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal("posthumous cue or unrelated carry policy blocked narrative", err)
	}
	ordinary := game.Command{ID: "ordinary", Type: "encounter.activate", Objective: "ordinary"}
	if err := adapter.Project(ctx, trial.activity, ordinary, trial.state); err == nil {
		t.Fatal("ordinary command bypassed its unresolved carry control")
	}
}

func TestMissionPresentationUsesAdmittedSceneInsteadOfInteractionPrerequisites(t *testing.T) {
	t.Parallel()
	trial := newPresentationServingTrial(t)
	trial.player(t, 1, true, true)
	core, wire := trial.session.selectedCore, trial.session.restorationWire()
	observation := core.currentMissionSceneObservation(trial.session, wire)
	if !core.missionScenePlayerFresh(observation, core.Senses[core.primaryPlayerSensorKey()]) {
		t.Fatal("fixture did not supply the scene's own fresh Started")
	}
	trial.session.commitMissionSceneObservation(core, observation)
	// These conditions are distinct from an admitted scene/Started. Initial
	// entry and the restriction constructor may retain them while the source
	// scene is already entitled to project its opening encounter and narration.
	wire.active = false
	core.Load.GoalPhase = 2
	core.respawnRestrictionFloor = 1
	// A manager pause freezes scoreboard time, not the native F5 publication
	// clock. Scene admission still supplies exact Current/epoch/Started proof.
	board := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
	board.gameplayClock.paused = true
	core.MissionAuthority[core.scoreboardSensorKey()] = board
	if missionInteractionPlayerReady(core, wire) || !missionPresentationPlayerReady(trial.session, core, wire) {
		t.Fatal("narrative borrowed interaction prerequisites or lost source admission")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- trial.project(ctx) }()
	batch := nextStoryBatch(t, ctx, trial.session)
	if err := finishStoryBatch(trial.session, batch); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !trial.activity.storyApplied[trial.id()] {
		t.Fatal("admitted source was blocked behind interaction-only state", err)
	}
}

func TestMissionPresentationRetainsClockAndSourceReadinessGuards(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(presentationServingTrial)
	}{
		{"missing scoreboard", func(trial presentationServingTrial) {
			delete(trial.session.selectedCore.MissionAuthority, trial.session.selectedCore.scoreboardSensorKey())
		}},
		{"missing clock reference", func(trial presentationServingTrial) {
			core := trial.session.selectedCore
			board := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
			board.ClockReference = nil
			core.MissionAuthority[core.scoreboardSensorKey()] = board
		}},
		{"no Playing publication", func(trial presentationServingTrial) {
			core := trial.session.selectedCore
			board := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
			board.gameplayClock.started = false
			core.MissionAuthority[core.scoreboardSensorKey()] = board
		}},
		{"terminal clock", func(trial presentationServingTrial) {
			core := trial.session.selectedCore
			board := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
			board.gameplayClock.stopped = true
			core.MissionAuthority[core.scoreboardSensorKey()] = board
		}},
		{"different clock world", func(trial presentationServingTrial) {
			core := trial.session.selectedCore
			board := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
			board.gameplayClock.worldID++
			core.MissionAuthority[core.scoreboardSensorKey()] = board
		}},
		{"old reset player", func(trial presentationServingTrial) {
			core := trial.session.selectedCore
			key := core.primaryPlayerSensorKey()
			player := core.Senses[key]
			player.LoadEpoch++
			core.Senses[key] = player
		}},
		{"player before Current floor", func(trial presentationServingTrial) {
			trial.session.selectedCore.missionSceneReadiness.after = 1
		}},
		{"different admitted occurrence", func(trial presentationServingTrial) {
			trial.session.selectedCore.missionSceneReadiness.observation.occurrence++
		}},
		{"different admitted reset epoch", func(trial presentationServingTrial) {
			trial.session.selectedCore.missionSceneReadiness.observation.sensorEpoch++
		}},
		{"unfinished resumed load", func(trial presentationServingTrial) {
			core := trial.session.selectedCore
			core.ResumedMission, core.Load.GoalPhase = true, 2
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			trial := newPresentationServingTrial(t)
			trial.player(t, 1, true, true)
			core, wire := trial.session.selectedCore, trial.session.restorationWire()
			observation := core.currentMissionSceneObservation(trial.session, wire)
			if !core.missionScenePlayerFresh(observation, core.Senses[core.primaryPlayerSensorKey()]) {
				t.Fatal("fixture lacks fresh scene Started")
			}
			trial.session.commitMissionSceneObservation(core, observation)
			if !missionPresentationPlayerReady(trial.session, core, wire) {
				t.Fatal("control scene was not ready")
			}
			test.change(trial)
			if err := trial.project(t.Context()); !errors.Is(err, errStoryStreamPending) {
				t.Fatal("unqualified source was not pending", err)
			}
			if len(trial.session.outbound) != 0 || len(trial.activity.presentationRetired) != 0 || len(trial.activity.storyPending) != 0 {
				t.Fatal("readiness failure published, retired or consumed the cue")
			}
		})
	}
}

func TestMissionPresentationRetirementPreservesLateWrittenPrefix(t *testing.T) {
	t.Parallel()
	trial := newPresentationServingTrial(t)
	key, err := trial.cues[0].sensorKey("restoration")
	if err != nil {
		t.Fatal(err)
	}
	core := trial.session.selectedCore
	prior := SequenceSensorState{StartTick: -1, Marker: SequenceStoppedMarker, Source: nullSensorReference()}
	written := SequenceSensorState{StartTick: 501, Marker: 0, Source: nullSensorReference()}
	receipt := &missionPublicationReceipt{core: core, generation: trial.session.resourceJoinGeneration}
	owner := &storyDeliveryOwner{target: trial.session, core: core, generation: trial.session.resourceJoinGeneration, baseline: map[StorySensorKey]missionSensorState{key: prior}}
	trial.activity.storyPending = map[string]*storyDeliveryPlan{trial.id(): {owners: map[int]*storyDeliveryOwner{1: owner},
		batches: []*storyDeliveryBatch{{role: 1, receipt: receipt, after: map[StorySensorKey]missionSensorState{key: written}}}}}
	core.MissionAuthority[key], core.MissionPublishing = written, true
	// Model a writer inside its existing commit lock, then start retirement.
	// The receipt becomes written before the writer releases that same lock.
	trial.session.mu.Lock()
	started, retired := make(chan struct{}), make(chan struct{})
	go func() {
		close(started)
		trial.activity.retireMissionPresentation(trial.id())
		close(retired)
	}()
	<-started
	select {
	case <-retired:
		t.Fatal("retirement passed the writer's held session lock")
	case <-time.After(30 * time.Millisecond):
	}
	if receipt.retired.Load() {
		trial.session.mu.Unlock()
		t.Fatal("receipt retired outside the writer's commit lock")
	}
	receipt.written.Store(true)
	trial.session.mu.Unlock()
	select {
	case <-retired:
	case <-time.After(3 * time.Second):
		t.Fatal("retirement did not follow writer completion")
	}
	if !reflect.DeepEqual(core.MissionAuthority[key], written) || !receipt.written.Load() || !receipt.retired.Load() || core.MissionPublishing {
		t.Fatal("late whole write was rolled back to the earlier baseline", fmt.Sprint(core.MissionAuthority[key]))
	}
}
