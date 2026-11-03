package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"sync"
	"testing"
	"time"
)

func compoundGuardianStartup(t *testing.T, written chan outboundBatch) (*Session, SelectedAccountRequest, context.Context) {
	t.Helper()
	token := [8]byte{7: 9}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
	s, req, ctx := startupSessionWithJoin(t, guardianActivity, token, join, func(batch outboundBatch) { written <- batch })
	a := &activityInstance{kind: "guardian-intro"}
	a.sockets[0] = s
	s.activity, s.restorationSocket, s.serviceToken = a, 1, token
	startupLoad(t, s, req, ctx, 3, s.selectedCore.Load.Goal)
	if err := guardianStartupFeedback(s, ctx, startupPlayerRequest(t, req, 14, 1, true, true)); err != nil {
		t.Fatal(err)
	}
	for len(written) > 0 {
		<-written
	}
	if _, err := s.handleSelectedAccountCore(ctx, startupLoadRequest(req, 0, s.selectedCore.Load.Goal)); err != nil {
		t.Fatal(err)
	}
	return s, req, ctx
}

func TestCompoundLoadRetainsNewerMovieIncident(t *testing.T) {
	for _, late := range []bool{false, true} {
		name := "blocked"
		if late {
			name = "canceled_waiter_late_write"
		}
		t.Run(name, func(t *testing.T) {
			written := make(chan outboundBatch, 16)
			s, req, lifetime := compoundGuardianStartup(t, written)
			ctx, cancel := context.WithTimeout(lifetime, 5*time.Second)
			defer cancel()
			core := s.selectedCore
			first, second := core.Guardian.MovieKeys[0], core.Guardian.MovieKeys[1]
			blocked := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
			var release sync.Once
			t.Cleanup(func() { release.Do(func() { close(blocked.release) }) })
			s.conn = blocked
			operation, stopWaiting := context.WithCancel(ctx)
			defer stopWaiting()
			done := make(chan error, 1)
			go func() { done <- s.flushSelectedAccountPublication(operation, core) }()
			select {
			case <-blocked.entered:
			case err := <-done:
				t.Fatal("compound did not reach writer", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if late {
				stopWaiting()
				if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			}
			s.mu.Lock()
			published := core.MissionAuthority[first].(CinematicSensorState)
			frozen := core.guardianObservedState(first).(CinematicSensorState)
			s.mu.Unlock()
			if published.Revision != cinematicInitialRevision || frozen.Revision != cinematicStartRevision {
				t.Fatal("preparation replaced published authority", published.Revision, frozen.Revision)
			}
			// A partial transport prefix can legitimately produce these one-shot
			// client observations before the whole compound write completes.
			for i, event := range []uint16{IncidentCinematicStarted, IncidentCinematicRetired} {
				if _, err := s.guardianGeneratedInput(ctx, cinematicRequest(t, req, event, uint32(i+1), core.Join.Identity.CharacterKey, first)); err != nil {
					t.Fatal(err)
				}
			}
			s.mu.Lock()
			pending := core.DeferredMissionSnapshot != nil && core.DeferredMissionSnapshot.guardian
			s.mu.Unlock()
			if !pending || len(written) != 0 {
				t.Fatal("newer incident escaped blocked owner or was lost")
			}
			release.Do(func() { close(blocked.release) })
			var firstWrite outboundBatch
			select {
			case firstWrite = <-written:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if late {
				if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
					t.Fatal(err)
				}
			} else if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			batches := []outboundBatch{firstWrite}
			for len(batches) < 3 {
				select {
				case batch := <-written:
					batches = append(batches, batch)
				case <-ctx.Done():
					t.Fatal("newer incident did not drain", ctx.Err())
				}
			}
			var firstPhases, secondPhases []CinematicRevision
			for i, batch := range batches {
				for _, row := range feedbackBatchRows(t, batch) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					stream, _, _, _ := admissionStreamForTest(t, row.Body)
					for _, record := range stream.Records {
						if record.Key != first && record.Key != second {
							continue
						}
						movie, err := readCinematicSensorRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						if record.Key == first {
							firstPhases = append(firstPhases, movie.Revision)
							if i == 0 && movie.Unknown00 != frozen.Unknown00 {
								t.Fatal("prepared activation changed")
							}
						} else {
							secondPhases = append(secondPhases, movie.Revision)
							if i < 2 {
								t.Fatal("successor overtook retirement receipt")
							}
						}
					}
				}
			}
			if len(firstPhases) != 2 || firstPhases[0] != cinematicStartRevision || firstPhases[1] != cinematicClearRevision || len(secondPhases) != 1 || secondPhases[0] != cinematicStartRevision {
				t.Fatal("incorrect movie chronology", firstPhases, secondPhases)
			}
			if len(written) != 0 || core.MissionPublishing || core.Publication.loadPending() {
				t.Fatal("duplicate output or stranded owner")
			}
		})
	}
}

func TestCompoundLoadFailureFreezesWholeBurst(t *testing.T) {
	written := make(chan outboundBatch, 16)
	s, _, lifetime := compoundGuardianStartup(t, written)
	ctx, cancel := context.WithTimeout(lifetime, 5*time.Second)
	defer cancel()
	core := s.selectedCore
	conn := &storyPartialWriteConn{fail: true}
	s.conn = conn
	if err := s.flushSelectedAccountPublication(ctx, core); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	s.mu.Lock()
	frozen := clonePublicationRows(core.Publication.prepared.rows)
	first := core.Guardian.MovieKeys[0]
	pending := core.MissionPublishing && !core.Publication.prepared.startup.written.Load()
	published := core.MissionAuthority[first].(CinematicSensorState)
	s.mu.Unlock()
	if !pending || published.Revision != cinematicInitialRevision || len(written) != 0 {
		t.Fatal("partial failed write committed startup")
	}
	conn.fail = false
	if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
		t.Fatal(err)
	}
	var batch outboundBatch
	select {
	case batch = <-written:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	rows := feedbackBatchRows(t, batch)
	if len(rows) != len(frozen) {
		t.Fatal("retry changed whole burst size")
	}
	for i, row := range rows {
		if row.Context != frozen[i].Context || !bytes.Equal(row.Marshal(), frozen[i].Marshal()) {
			t.Fatal("retry changed frozen framing/body", i)
		}
	}
	if len(written) != 0 || core.MissionPublishing || core.Publication.loadPending() {
		t.Fatal("duplicate or stranded compound")
	}
}

func TestCompoundLoadContextOverflowKeepsPriorAuthority(t *testing.T) {
	written := make(chan outboundBatch, 16)
	s, _, ctx := compoundGuardianStartup(t, written)
	core := s.selectedCore
	s.mu.Lock()
	s.restorationWire().responseContext = math.MaxUint32 - 4
	before := *s.restorationWire()
	observation := core.Guardian.nextObservation
	s.mu.Unlock()
	if err := s.flushSelectedAccountPublication(ctx, core); err == nil {
		t.Fatal("compound context overflow accepted")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.restorationWire().responseContext != before.responseContext || s.restorationWire().sensorSequence != before.sensorSequence || core.Guardian.nextObservation != observation || core.MissionPublishing || len(written) != 0 {
		t.Fatal("failed private preparation leaked startup changes")
	}
}

// Fail after the complete transport prefix but before the final byte. This
// admits a legitimate client movie incident without a whole-burst receipt.
type compoundPrefixFailureConn struct{ storyPartialWriteConn }

func (c *compoundPrefixFailureConn) Write(p []byte) (int, error) { return len(p) - 1, io.ErrClosedPipe }

func TestCompoundLoadMovieLineageSurvivesReplacement(t *testing.T) {
	for _, event := range []uint16{IncidentCinematicEnded, IncidentCinematicRetired} {
		name := "ended"
		if event == IncidentCinematicRetired {
			name = "retired"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, name)
			_, _ = main.resourceActivity.selectActivity(guardianActivity)
			a := &activityInstance{kind: "guardian-intro", id: name}
			main.activity = a
			old, req := admitGeneratedMissionForTest(t, main, "old", guardianActivity)
			if err := old.attachGeneratedMission(a.kind); err != nil {
				t.Fatal(err)
			}
			initial, err := old.publishSelectedAccountCore(req)
			if err != nil {
				t.Fatal(err)
			}
			old.outbound = make(chan outboundBatch, 8)
			old.conn = &storyPartialWriteConn{}
			old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			if err := old.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
				t.Fatal(err)
			}
			core := old.selectedCore
			// Prior applied Goal3 is independent input. The test exercises the real
			// next C06/Goal0 operation and actual replacement admission thereafter.
			core.Load.GoalPhase = 3
			core.Membership.Load = core.Load.Marshal()
			done := make(chan error, 1)
			go func() { done <- guardianStartupFeedback(old, ctx, startupPlayerRequest(t, req, 14, 1, true, true)) }()
			if err := finishStoryBatch(old, nextStoryBatch(t, ctx, old)); err != nil {
				t.Fatal(err)
			}
			if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			if _, err := old.handleSelectedAccountCore(ctx, startupLoadRequest(req, 0, core.Load.Goal)); err != nil {
				t.Fatal(err)
			}
			if _, err := old.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
				t.Fatal(err)
			}
			compound := nextStoryBatch(t, ctx, old)
			first, second := core.Guardian.MovieKeys[0], core.Guardian.MovieKeys[1]
			activation := core.guardianObservedState(first).(CinematicSensorState).Unknown00
			old.conn = &compoundPrefixFailureConn{}
			if err := finishStoryBatch(old, compound); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			if core.MissionAuthority[first].(CinematicSensorState).Revision != cinematicInitialRevision {
				t.Fatal("partial prefix advanced published baseline")
			}
			for i, incident := range []uint16{IncidentCinematicStarted, event} {
				if _, err := old.guardianGeneratedInput(ctx, cinematicRequest(t, req, incident, uint32(i+1), core.Join.Identity.CharacterKey, first)); err != nil {
					t.Fatal(err)
				}
			}
			old.closed.Store(true)
			old.mu.Lock()
			core.Publication.stopScheduling()
			old.mu.Unlock()
			replacement, nextReq := admitGeneratedMissionForTest(t, main, "replacement", guardianActivity)
			core = replacement.selectedCore
			want := cinematicStopRevision
			if event == IncidentCinematicRetired {
				want = cinematicClearRevision
			}
			if core.MissionAuthority[first].(CinematicSensorState).Revision != cinematicInitialRevision || core.guardianObservedState(first).(CinematicSensorState).Revision != want || core.Load.GoalPhase != 3 {
				t.Fatal("replacement lost published baseline or unreceived intent")
			}
			baseline, err := replacement.publishSelectedAccountCore(nextReq)
			if err != nil {
				t.Fatal(err)
			}
			replacement.outbound = make(chan outboundBatch, 8)
			replacement.conn = &storyPartialWriteConn{}
			replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			if err := replacement.writeMessages(selectedAccountResponseBatch(baseline)); err != nil {
				t.Fatal(err)
			}
			go func() { done <- replacement.flushSelectedAccountPublication(ctx, core) }()
			recovered := nextStoryBatch(t, ctx, replacement)
			found := false
			for _, row := range feedbackBatchRows(t, recovered) {
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, _, _, _ := admissionStreamForTest(t, row.Body)
				for _, record := range stream.Records {
					if record.Key == second {
						t.Fatal("replacement successor overtook retirement")
					}
					if record.Key != first {
						continue
					}
					movie, err := readCinematicSensorRecord(record.initialSensorRecord)
					if err != nil || movie.Revision != want {
						t.Fatal("replacement cinematic intent", movie, err)
					}
					if event == IncidentCinematicEnded && movie.Unknown00 != activation {
						t.Fatal("replacement discarded bound activation lineage", movie.Unknown00, activation)
					}
					found = true
				}
			}
			if !found {
				t.Fatal("replacement lost movie command")
			}
			if err := finishStoryBatch(replacement, recovered); err != nil {
				t.Fatal(err)
			}
			if event == IncidentCinematicRetired {
				successor := nextStoryBatch(t, ctx, replacement)
				if err := finishStoryBatch(replacement, successor); err != nil {
					t.Fatal(err)
				}
			}
			if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			if core.MissionPublishing || core.Publication.loadPending() || len(replacement.outbound) != 0 {
				t.Fatal("replacement compound stranded or duplicated")
			}
		})
	}
}

func TestCompoundLoadRejectsLateReceiptAfterWorldChange(t *testing.T) {
	written := make(chan outboundBatch, 8)
	token := [8]byte{7: 9}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
	s, req, lifetime := startupSessionWithJoin(t, guardianActivity, token, join, func(batch outboundBatch) { written <- batch })
	ctx, cancel := context.WithTimeout(lifetime, 5*time.Second)
	defer cancel()
	a := &activityInstance{kind: "guardian-intro"}
	a.sockets[0] = s
	s.activity, s.restorationSocket, s.serviceToken = a, 1, token
	core := s.selectedCore
	// Declared earlier boundary: both intro movies retired, playable slice112
	// loaded at Goal3, world scoreboard admitted but gameplay not yet started.
	core.Guardian.Movie, core.Guardian.PlayableRequested = 2, true
	life := core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}].(ActivityLifetimeState)
	life.Phase = ActivityLifetimeCinematic
	core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = life
	core.Load.GoalPhase = 3
	core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 112, Hash: 0xeaec2335}
	core.Membership.Load = core.Load.Marshal()
	core.ClientSceneInitialized = true
	core.VisitedScenes[112] = true
	s.towerBubble.current = &bubbleReference{Index: 112}
	if _, err := s.handleSelectedAccountCore(ctx, startupLoadRequest(req, 0, core.Load.Goal)); err != nil {
		t.Fatal(err)
	}
	blocked := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
	var release sync.Once
	t.Cleanup(func() { release.Do(func() { close(blocked.release) }) })
	s.conn = blocked
	operation, stopWaiting := context.WithCancel(ctx)
	defer stopWaiting()
	done := make(chan error, 1)
	go func() { done <- s.flushSelectedAccountPublication(operation, core) }()
	select {
	case <-blocked.entered:
	case err := <-done:
		t.Fatal("startup did not reach writer", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	stopWaiting()
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	s.mu.Lock()
	prepared := core.Publication.prepared
	if prepared.startup == nil || !prepared.startup.clock.started {
		s.mu.Unlock()
		t.Fatal("fixture did not prepare first gameplay clock")
	}
	board := core.MissionAuthority[activityScoreboardKey].(ActivityScoreboard)
	reference := *board.ClockReference
	replacementWorld := *reference.WorldID + 1
	reference.WorldID = &replacementWorld
	board.ClockReference = &reference
	core.MissionAuthority[activityScoreboardKey] = board
	s.mu.Unlock()
	release.Do(func() { close(blocked.release) })
	// The real C15 handler may have published a preceding scene/status row.
	// Await this exact compound receipt, not merely the next completed batch.
	completed := false
	for !completed {
		select {
		case batch := <-written:
			for _, message := range batch.messages {
				if message.missionPublication == prepared.startup {
					completed = true
				}
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	s.mu.Lock()
	rejected := prepared.rejected != nil && !prepared.enqueued && !prepared.startup.written.Load() && prepared.startup.retired.Load()
	published := core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}].(ActivityLifetimeState)
	clock, _ := core.publicationGameplayClock()
	s.scheduleSelectedAccountPublication(ctx, core)
	timer := core.Publication.timer
	s.mu.Unlock()
	if !rejected || published.Phase != ActivityLifetimeCinematic || clock.started || timer != nil {
		t.Fatal("late rejected receipt committed or rescheduled obsolete world")
	}
	if err := s.flushSelectedAccountPublication(ctx, core); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("explicit attempt hid invalidated operation", err)
	}
	if len(written) != 0 || len(s.outbound) != 0 {
		t.Fatal("invalidated operation retried automatically")
	}
}
