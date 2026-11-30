package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func TestGuardianEmptyEffectLeavesNextEffectAndIdlePublicationLive(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		main := newPeerPublicationSession(t, NewRegistry(), nil, "guardian-empty-effect")
		_, _ = main.resourceActivity.selectActivity(guardianActivity)
		a := &activityInstance{kind: "guardian-intro", id: "guardian-empty-effect"}
		main.activity = a
		s, req := admitGeneratedMissionForTest(t, main, "guardian-empty", guardianActivity)
		if err := s.attachGeneratedMission(a.kind); err != nil {
			t.Fatal(err)
		}
		if _, err := s.publishSelectedAccountCore(req); err != nil {
			t.Fatal(err)
		}
		s.restorationSent = map[string]bool{"guardian-gameplay-current": true}
		s.lifetime = t.Context()
		s.outbound = make(chan outboundBatch, 8)
		s.conn = &storyPartialWriteConn{}
		s.cryptoReady = true
		s.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
		t.Cleanup(func() { s.mu.Lock(); s.stopSensorIdle(); s.mu.Unlock() })
		first := queueIdleTestRecord(t, s, t.Context())
		if err := s.writeMessages(first.messages); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		// A queued initial demand is already satisfied by the admitted snapshot.
		// Its later flush must not introduce another empty receipt wait.
		s.selectedCore.DeferredMissionSnapshot = &missionSnapshotDemand{initial: true}
		// The actual encounter-loaded command list is intentionally empty. It
		// completes without manufacturing a frame or waiting for a writer.
		if err := s.sendGuardianEffect(ctx, req, "encounter-loaded"); err != nil {
			t.Fatal(err)
		}
		if !s.restorationSent["guardian-effect/encounter-loaded"] || s.selectedCore.MissionPublishing || s.selectedCore.DeferredMissionSnapshot != nil || len(a.storyPending) != 0 || len(s.outbound) != 0 {
			t.Fatal("empty effect retained publication ownership or emitted a frame")
		}
		done := make(chan error, 1)
		go func() { done <- s.sendGuardianEffect(ctx, req, "outside") }()
		batch := nextStoryBatch(t, ctx, s)
		if len(batch.messages) == 0 {
			t.Fatal("next authored effect lost its publication")
		}
		if err := finishStoryBatch(s, batch); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		time.Sleep(sensorIdleInterval)
		synctest.Wait()
		status := <-s.outbound
		row, err := ParseSelectedAccountResponse(status.messages[0].payload)
		if err != nil || row.RowKind != SASensorAuthUpdate || len(row.Body) != 6 {
			t.Fatal("empty effect stranded subsequent idle publication")
		}
	})
}

func TestGuardianContinuationAndMixedSnapshotDemandSurviveReplacement(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "guardian-delivery")
	_, _ = main.resourceActivity.selectActivity(guardianActivity)
	a := &activityInstance{kind: "guardian-intro", id: "guardian-delivery"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old-guardian", guardianActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := old.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	if _, err := old.selectedCore.destinationSensorSnapshot(104, true); err != nil {
		t.Fatal(err)
	}
	old.towerBubble.current = &bubbleReference{Index: 104, Ordinal: 104, Hash: EmptyDefinitionHash, Kind: 1}
	old.selectedCore.Globals.ReferenceIndex = 104
	old.restorationSent = map[string]bool{"guardian-gameplay-current": true}
	old.outbound = make(chan outboundBatch, 1)
	conn := &storyPartialWriteConn{}
	old.conn = conn
	old.cryptoReady = true
	old.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- old.sendGuardianEffect(ctx, req, "ship-ready") }()
	effect := nextStoryBatch(t, ctx, old)
	// These real handlers must return while the effect's writer is blocked.
	refresh := make([]byte, 8)
	binary.BigEndian.PutUint32(refresh[4:], 0x8000000d)
	if handled, err := old.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAActivityClientRequestRefresh, refresh, 0)); !handled || err != nil {
		t.Fatal(err)
	}
	if err := old.sendGuardianOwnedState(ctx, req, true); err != nil {
		t.Fatal(err)
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, worldAuthority{Current: &worldReference{bubbleReference: *old.towerBubble.current}, State: resourcePointer(int8(3))})
	if handled, err := old.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)); !handled || err != nil {
		t.Fatal(err)
	}
	if len(old.outbound) != 0 || old.selectedCore.ClientSceneInitialized {
		t.Fatal("blocked effect leaked a refresh or initialized the committed scene")
	}
	if err := finishStoryBatch(old, effect); err != nil {
		t.Fatal(err)
	}
	continuation := nextStoryBatch(t, ctx, old)
	conn.fail = true
	if err := finishStoryBatch(old, continuation); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if old.restorationSent["guardian-effect/ship-ready"] {
		t.Fatal("failed ship-load continuation completed the effect")
	}
	old.closed.Store(true)
	replacement, replacementReq := admitGeneratedMissionForTest(t, main, "new-guardian", guardianActivity)
	if _, err := replacement.publishSelectedAccountCore(replacementReq); err != nil {
		t.Fatal(err)
	}
	replacement.outbound = make(chan outboundBatch, 1)
	replacement.conn = &storyPartialWriteConn{}
	replacement.cryptoReady = true
	replacement.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	// A normal membership acknowledgement resumes the one-shot incident's
	// retained work; the original effect is deliberately not called again.
	ack := NewSelectedAccountRequest(replacementReq.ServiceToken, SAMembershipAcknowledgement, []byte{0, 0, 0, 0}, 0)
	go func() { done <- replacement.handleSelectedAccount(ctx, Plaintext{Payload: ack.Marshal()}) }()
	reset := nextStoryBatch(t, ctx, replacement)
	if reset.messages[0].missionPublication != replacement.selectedCore.StoryRecovery.receipt {
		t.Fatal("continuation-only replacement bypassed baseline reset")
	}
	if replacement.restorationSent["guardian-effect/ship-ready"] {
		t.Fatal("replacement marked continuation complete before reset")
	}
	if err := finishStoryBatch(replacement, reset); err != nil {
		t.Fatal(err)
	}
	// The replacement manager reports its own Current. The retained scene
	// request cannot initialize that manager from the retired socket's report.
	if handled, err := replacement.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(replacementReq.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)); !handled || err != nil {
		t.Fatal(err)
	}
	retriedContinuation := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, retriedContinuation); err != nil {
		t.Fatal(err)
	}
	snapshot := nextStoryBatch(t, ctx, replacement)
	var membership, globals, sceneStart bool
	for _, message := range snapshot.messages {
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		switch row.RowKind {
		case SAReplicateMembership:
			membership = true
		case SAGlobalActivityState:
			globals = true
		case SASensorAuthUpdate:
			parsed, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			if bitAt(row.Body, parsed.HeaderBits-1) != 0 && len(parsed.Records) > 0 {
				sceneStart = true
			}
		}
	}
	if !membership || !globals || !sceneStart {
		t.Fatal("mixed Guardian full-state and committed scene demand was dropped")
	}
	if err := finishStoryBatch(replacement, snapshot); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !replacement.restorationSent["guardian-effect/ship-ready"] || !replacement.selectedCore.ClientSceneInitialized || replacement.selectedCore.Load.Goal.Index != guardianShipCinematicBubble {
		t.Fatalf("delivered continuation state: complete=%v initialized=%v goal=%d", replacement.restorationSent["guardian-effect/ship-ready"], replacement.selectedCore.ClientSceneInitialized, replacement.selectedCore.Load.Goal.Index)
	}
}

func TestFailedDeferredSnapshotRegeneratesForNewAdmission(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "deferred-refresh-recovery")
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	a := &activityInstance{kind: "restoration", id: "deferred-refresh-recovery"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old", restorationActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := old.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	old.towerBubble.current = &bubbleReference{Index: 56, Ordinal: 56, Hash: EmptyDefinitionHash, Kind: 1}
	old.outbound = make(chan outboundBatch, 1)
	conn := &storyPartialWriteConn{}
	old.conn = conn
	old.cryptoReady = true
	old.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	command := storySensorCommand{Role: 1, Registry: 0x4786c0e0, Name: "lifetime", Family: 16, State: initialActivityLifetimeState(ActivityLifetimePlaying)}
	done := make(chan error, 1)
	go func() { done <- a.projectStoryCommands(ctx, "refresh-recovery", []storySensorCommand{command}) }()
	effect := nextStoryBatch(t, ctx, old)
	if rows, err := old.destinationCoreSensorSnapshot(req); err != nil || len(rows) != 0 {
		t.Fatal("refresh passed pending effect", err)
	}
	if err := finishStoryBatch(old, effect); err != nil {
		t.Fatal(err)
	}
	snapshot := nextStoryBatch(t, ctx, old)
	conn.fail = true
	if err := finishStoryBatch(old, snapshot); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	old.closed.Store(true)
	replacement, replacementReq := admitGeneratedMissionForTest(t, main, "replacement", restorationActivity)
	if _, err := replacement.publishSelectedAccountCore(replacementReq); err != nil {
		t.Fatal(err)
	}
	replacement.outbound = make(chan outboundBatch, 1)
	replacement.conn = &storyPartialWriteConn{}
	replacement.cryptoReady = true
	replacement.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	go func() { done <- a.projectStoryCommands(ctx, "refresh-recovery", []storySensorCommand{command}) }()
	reset := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, reset); err != nil {
		t.Fatal(err)
	}
	refreshed := nextStoryBatch(t, ctx, replacement)
	if refreshed.messages[0].missionPublication.core != replacement.selectedCore {
		t.Fatal("deferred refresh retained old admission receipt")
	}
	row, err := ParseSelectedAccountResponse(refreshed.messages[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseSensorInitializationRecords(row.Body)
	if err != nil {
		t.Fatal(err)
	}
	var phase ActivityLifetimePhase
	for _, record := range parsed.Records {
		if record.Key == (StorySensorKey{0x4786c0e0, 16, 3}) {
			life, err := readActivityLifetimeRecord(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			phase = life.Phase
		}
	}
	if phase != ActivityLifetimePlaying {
		t.Fatal("deferred refresh did not reflect final delivered authority")
	}
	if err := finishStoryBatch(replacement, refreshed); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
