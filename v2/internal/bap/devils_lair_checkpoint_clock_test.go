package bap

import (
	"context"
	"errors"
	"io"
	"reflect"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"sync"
	"testing"
	"time"
)

func TestCheckpointClockLateWriteKeepsExactAdmission(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"canceled-wait", "replacement", "canceled-lifecycle"} {
		replace := name == "replacement"
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			operation, cancelOperation := context.WithCancel(ctx)
			defer cancelOperation()
			core := gameplayClockTestCore()
			core.Membership.Revision = 7
			clock, err := newGameplayClock(700, 100)
			if err != nil {
				t.Fatal(err)
			}
			core.commitGameplayClock(clock)
			life, err := initialActivityLifetimeState(ActivityLifetimeInitial).record(true)
			if err != nil {
				t.Fatal(err)
			}
			body, err := marshalOrderedSensorRecords([]orderedInitialSensorRecord{{Key: StorySensorKey{0x4786c0e0, 16, 3}, initialSensorRecord: life}}, true)
			if err != nil {
				t.Fatal(err)
			}
			stage, err := checkpointGameplayStageFor(body, clock, activityScoreboardKey)
			if err != nil {
				t.Fatal(err)
			}
			conn := &completionBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
			var release sync.Once
			t.Cleanup(func() { release.Do(func() { close(conn.release) }) })
			s := &Session{selectedCore: core, selectedCoreOwned: true, resourceJoinGeneration: 4, conn: conn,
				cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), outbound: make(chan outboundBatch, 2)}
			wire := s.restorationWire()
			wire.sensorSequence = 150
			row, candidate, err := stage.responseWithGameplayClock(wire, [8]byte{7: 9}, clock, 700)
			if err != nil {
				t.Fatal(err)
			}
			receipt := &missionPublicationReceipt{core: core, generation: 4, clock: candidate}
			row.missionPublication = receipt
			owner := &storyDeliveryOwner{target: s, core: core, generation: 4}
			core.MissionPublishing = true
			c := &checkpointSession{pending: &checkpointDelivery{
				plan: checkpointPlan{Next: sceneCheckpoint{step: 1}, Actions: []checkpointAction{{Kind: "membership", Membership: &towerMembership{Revision: 99}}}},
				rows: []SelectedAccountResponse{row}, owner: owner,
				batch: &storyDeliveryBatch{rows: []SelectedAccountResponse{row}, receipt: receipt},
			}}
			a := &activityInstance{}
			done := make(chan error, 1)
			go func() { done <- c.flush(operation, a, s) }()
			batch := nextStoryBatch(t, ctx, s)
			writerDone := make(chan error, 1)
			go func() { writerDone <- finishStoryBatch(s, batch) }()
			select {
			case <-conn.entered:
			case err := <-writerDone:
				t.Fatal("writer failed before reaching transport", err)
			case <-ctx.Done():
				t.Fatal("writer did not reach transport")
			}
			cancelOperation()
			if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
				t.Fatal("operation did not relinquish its wait", err)
			}
			if retained, _ := core.publicationGameplayClock(); retained != clock {
				t.Fatal("blocked write committed pause")
			}
			if replace {
				s.mu.Lock()
				s.selectedCore = gameplayClockTestCore()
				s.selectedCore.Membership.Revision = 8
				s.mu.Unlock()
			}
			if name == "canceled-lifecycle" {
				c.cancel()
			}
			release.Do(func() { close(conn.release) })
			if err := waitStartupDelivery(t, ctx, writerDone); err != nil {
				t.Fatal(err)
			}
			err = c.flush(ctx, a, s)
			if replace {
				if !errors.Is(err, errStoryStreamPending) || receipt.written.Load() || s.selectedCore.Membership.Revision != 8 {
					t.Fatal("old checkpoint merged into replacement admission", err)
				}
				retained, _ := s.selectedCore.publicationGameplayClock()
				if retained.started {
					t.Fatal("old checkpoint started replacement clock")
				}
			} else if name == "canceled-lifecycle" {
				retained, _ := core.publicationGameplayClock()
				if err != nil || receipt.written.Load() || retained != clock || core.Membership.Revision != 7 || core.MissionPublishing || c.pending != nil {
					t.Fatal("canceled lifecycle accepted late pause or left publication gated", retained, err)
				}
			} else {
				retained, _ := core.publicationGameplayClock()
				if err != nil || !receipt.written.Load() || !retained.paused || retained.ticks != 50 || retained.revision != 1 || core.Membership.Revision != 99 || core.MissionPublishing || c.pending != nil {
					t.Fatal("late completed write did not finish the same checkpoint once", retained, err)
				}
				if len(s.outbound) != 0 {
					t.Fatal("retry enqueued a duplicate Initial after successful late write")
				}
			}
		})
	}
}

func checkpointWipeSession(t *testing.T) (*checkpointSession, *activityInstance, *Session, context.Context) {
	t.Helper()
	// Native admission resolves the package catalog before gameplay. Keep its
	// one-time metadata decode outside this publication-operation deadline.
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	g, err := game.OpenDefinition(ctx, "wipe-delivery", "owner", game.Definition{Activity: "devils-lair", Source: `(function(ctx) {
		ctx.on("seed", function() {
			ctx.state.scene = "blast";
			ctx.state.sceneEpoch = 3;
			ctx.state.phase = "walker";
			ctx.state.interrupted = true;
			ctx.state.respawns = 0;
		});
		ctx.on("player.respawned", function() {
			ctx.state.interrupted = false;
			ctx.state.respawns++;
		});
	})`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Dispatch(ctx, game.Event{ID: "seed", Type: "seed"}); err != nil {
		t.Fatal(err)
	}
	core := gameplayClockTestCore()
	core.Role, core.Published = SelectedAccountPrimaryStream, true
	s := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1, resourceJoinGeneration: 4, conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), outbound: make(chan outboundBatch, 4)}
	a := &activityInstance{kind: "devils-lair", game: g}
	a.sockets[0], s.activity = s, a
	c := &a.checkpoint
	policy, _ := missionCheckpointScene("devils-lair", "blast")
	wire := s.restorationWire()
	wire.current = &bubbleReference{Ordinal: policy.Index, Index: policy.Index, Hash: checkpointSceneReference(t, policy).Hash}
	wire.sensorOwner = 123 // This isolated publication fixture bypasses authenticated C03.
	wire.sensorOwners[policy.Index>>3] = bubbleSensorOwner{owner: 123, enabled: true, generation: 1}
	wire.sensorSequence = 100
	t.Cleanup(c.cancel)
	return c, a, s, ctx
}

func TestCheckpointCountdownFailureRetriesTypedOwnedPublication(t *testing.T) {
	t.Parallel()
	c, a, s, ctx := checkpointWipeSession(t)
	conn := s.conn.(*storyPartialWriteConn)
	conn.fail = true
	done := make(chan error, 1)
	go func() { done <- c.arm(ctx, a, s, "death/one", func() bool { return true }, checkpointTestScene) }()
	failed := nextStoryBatch(t, ctx, s)
	if err := finishStoryBatch(s, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if c.state == nil || c.pending == nil || c.timer != nil || c.countdownPublished {
		t.Fatal("failed countdown canceled intent or armed reload")
	}
	key := StorySensorKey{0x4786c0e0, 34, 1}
	if _, exists := s.selectedCore.MissionAuthority[key]; exists {
		t.Fatal("failed countdown committed timer authority")
	}
	conn.fail = false
	go func() { _, err := c.handle(ctx, a, s, SelectedAccountRequest{Kind: SAKind06}); done <- err }()
	retry := nextStoryBatch(t, ctx, s)
	if !reflect.DeepEqual(failed.messages, retry.messages) {
		t.Fatal("countdown retry changed frozen bytes")
	}
	rows := feedbackBatchRows(t, retry)
	stream, _, sequence, _ := admissionStreamForTest(t, rows[0].Body)
	if len(stream.Records) != 1 || stream.Records[0].Key != key {
		t.Fatal("countdown published unrelated scene")
	}
	if err := finishStoryBatch(s, retry); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	state := s.selectedCore.MissionAuthority[key].(HardWipeState)
	if c.timer == nil || !c.countdownPublished || c.pending != nil || c.state.step != 0 || !state.Timer.Running || state.Timer.SampleTick != int32(sequence)-1 || state.Timer.RemainingTicks != int32(game.DevilsLairSoloWipeCountdown/sensorClockTick) {
		t.Fatal("countdown did not bind final header or wait for receipt")
	}
}

func TestCheckpointRespawnRetainsFailedClearAndContinuation(t *testing.T) {
	t.Parallel()
	c, a, s, ctx := checkpointWipeSession(t)
	done := make(chan error, 1)
	go func() { done <- c.arm(ctx, a, s, "death/one", func() bool { return true }, checkpointTestScene) }()
	if err := finishStoryBatch(s, nextStoryBatch(t, ctx, s)); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	s.conn.(*storyPartialWriteConn).fail = true
	event := game.Event{ID: "respawn/one", Type: "player.respawned"}
	go func() {
		consumed, err := c.respawn(ctx, a, s, event)
		if !consumed && err == nil {
			err = errors.New("checkpoint did not own one-shot respawn")
		}
		done <- err
	}()
	failed := nextStoryBatch(t, ctx, s)
	if err := finishStoryBatch(s, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if c.state == nil || c.pending == nil || c.respawnEvent == nil || c.timer != nil || a.game.Snapshot().State["respawns"] != float64(0) {
		t.Fatal("failed clear lost respawn intent or dispatched before its write")
	}
	s.conn.(*storyPartialWriteConn).fail = false
	go func() { _, err := c.handle(ctx, a, s, SelectedAccountRequest{Kind: SAKind06}); done <- err }()
	retry := nextStoryBatch(t, ctx, s)
	if !reflect.DeepEqual(failed.messages, retry.messages) {
		t.Fatal("clear retry rebuilt output")
	}
	if err := finishStoryBatch(s, retry); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if c.state != nil || c.pending != nil || c.timer != nil || a.game.Snapshot().State["respawns"] != float64(1) || s.selectedCore.MissionPublishing {
		t.Fatal("ordinary retry lost clear/respawn completion")
	}
	if _, err := c.handle(ctx, a, s, SelectedAccountRequest{}); err != nil || a.game.Snapshot().State["respawns"] != float64(1) || len(s.outbound) != 0 {
		t.Fatal("completed respawn repeated", err)
	}
}

func TestCheckpointLateCountdownCannotUndoRespawnOrChangeAdmission(t *testing.T) {
	t.Parallel()
	for _, replace := range []bool{false, true} {
		name := "respawn"
		if replace {
			name = "replacement"
		}
		t.Run(name, func(t *testing.T) {
			c, a, s, ctx := checkpointWipeSession(t)
			conn := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
			var release sync.Once
			t.Cleanup(func() { release.Do(func() { close(conn.release) }) })
			s.conn = conn
			operation, cancel := context.WithCancel(ctx)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- c.arm(operation, a, s, "death/one", func() bool { return true }, checkpointTestScene) }()
			batch := nextStoryBatch(t, ctx, s)
			receipt := c.pending.batch.receipt
			writerDone := make(chan error, 1)
			go func() { writerDone <- finishStoryBatch(s, batch) }()
			select {
			case <-conn.entered:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			cancel()
			if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if replace {
				s.mu.Lock()
				s.selectedCore = gameplayClockTestCore()
				s.selectedCore.Role = SelectedAccountPrimaryStream
				s.resourceJoinGeneration++
				s.mu.Unlock()
			} else {
				// The one-shot input is retained even though its original caller
				// no longer waits for the already-enqueued countdown.
				if consumed, err := c.respawn(operation, a, s, game.Event{ID: "respawn/one", Type: "player.respawned"}); !consumed || !errors.Is(err, context.Canceled) {
					t.Fatal("respawn did not retain in-flight clear", err)
				}
			}
			release.Do(func() { close(conn.release) })
			if err := waitStartupDelivery(t, ctx, writerDone); err != nil {
				t.Fatal(err)
			}
			if c.timer != nil {
				t.Fatal("late countdown writer armed wipe before pending intent drain")
			}
			if replace {
				replacement := s.selectedCore
				beforeClock, beforeWorld := replacement.publicationGameplayClock()
				handled, err := c.handle(ctx, a, s, SelectedAccountRequest{})
				afterClock, afterWorld := replacement.publicationGameplayClock()
				if handled || err != nil || receipt.written.Load() || !receipt.retired.Load() || c.timer != nil ||
					c.state != nil || c.pending != nil || s.selectedCore != replacement || beforeClock != afterClock || beforeWorld != afterWorld ||
					s.selectedCore.MissionAuthority[StorySensorKey{0x4786c0e0, 34, 1}] != nil || len(s.outbound) != 0 {
					t.Fatal("old operation was not retired without affecting replacement", err)
				}
				return
			}
			go func() { _, err := c.handle(ctx, a, s, SelectedAccountRequest{Kind: SAKind06}); done <- err }()
			clear := nextStoryBatch(t, ctx, s)
			if err := finishStoryBatch(s, clear); err != nil {
				t.Fatal(err)
			}
			if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			if c.state != nil || c.timer != nil || c.pending != nil || a.game.Snapshot().State["respawns"] != float64(1) || len(s.outbound) != 0 {
				t.Fatal("late countdown overrode newer respawn or emitted twice")
			}
		})
	}
}

func TestCheckpointStoryHandlerRetainsRespawnBeforeCountdownRetry(t *testing.T) {
	t.Parallel()
	c, a, baseline, ctx := checkpointWipeSession(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, "checkpoint-owned-input")
	_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a.owner = account.ID + "/" + character.ID
	main.activity = a
	a.sockets[0] = nil
	s, join := admitGeneratedMissionForTest(t, main, "checkpoint-primary", devilsLairActivity)
	if err := s.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(join); err != nil {
		t.Fatal(err)
	}
	s.selectedCore.Story.Started = true
	*s.restorationWire() = *baseline.restorationWire()
	s.conn = &storyPartialWriteConn{fail: true}
	s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	s.outbound = make(chan outboundBatch, 4)
	done := make(chan error, 1)
	go func() { done <- c.arm(ctx, a, s, "death/one", func() bool { return true }, checkpointTestScene) }()
	if err := finishStoryBatch(s, nextStoryBatch(t, ctx, s)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	// Use the independently captured respawn class with this admission's owner.
	native := nativeMissionRespawnForTest(t, 56885)
	incident, err := DecodeStoryIncident(native.Marshal()[21:])
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(incident.Payload, 35, 64, s.selectedCore.Join.Identity.CharacterKey)
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	respawn := NewSelectedAccountRequest(join.ServiceToken, SAIncident, body, 0)
	go func() { done <- s.handleGeneratedStory(ctx, respawn) }()
	if err := finishStoryBatch(s, nextStoryBatch(t, ctx, s)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if c.respawnEvent == nil || c.timer != nil || a.game.Snapshot().State["respawns"] != float64(0) {
		t.Fatal("strike control retried countdown before retaining owned respawn")
	}
	s.conn.(*storyPartialWriteConn).fail = false
	ordinary := NewSelectedAccountRequest(join.ServiceToken, SARefreshInspirations, []byte{0x80, 0, 0, 0}, 0)
	go func() { done <- s.handleGeneratedStory(ctx, ordinary) }()
	// The old countdown owns its immutable retry; the newer clear follows it.
	for range 2 {
		if err := finishStoryBatch(s, nextStoryBatch(t, ctx, s)); err != nil {
			t.Fatal(err)
		}
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if c.state != nil || c.timer != nil || c.pending != nil || a.game.Snapshot().State["respawns"] != float64(1) {
		t.Fatal("ordinary handler traffic did not clear and resume exactly once")
	}
	if err := s.handleGeneratedStory(ctx, respawn); err != nil || a.game.Snapshot().State["respawns"] != float64(1) || len(s.outbound) != 0 {
		t.Fatal("repeated actual incident duplicated respawn", err)
	}
}
