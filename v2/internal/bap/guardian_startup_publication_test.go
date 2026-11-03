package bap

import (
	"context"
	"errors"
	"io"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestGuardianObservedMoviesSurviveReplacement(t *testing.T) {
	for _, scenario := range []struct{ lateSuccess, ended bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		lateSuccess := scenario.lateSuccess
		name := "failed_movie"
		if lateSuccess {
			name = "late_successful_movie"
		}
		if scenario.ended {
			name += "_ended"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, name)
			_, _ = main.resourceActivity.selectActivity(guardianActivity)
			a := &activityInstance{kind: "guardian-intro", id: name}
			main.activity = a
			old, req := admitGeneratedMissionForTest(t, main, "old", guardianActivity)
			if err := old.attachGeneratedMission(a.kind); err != nil {
				t.Fatal(err)
			}
			if _, err := old.publishSelectedAccountCore(req); err != nil {
				t.Fatal(err)
			}
			// This case starts after the intro load completed. The separate
			// handler test above drives both load reports and the later C15.
			old.selectedCore.Load.GoalPhase = 0
			first, second := old.selectedCore.Guardian.MovieKeys[0], old.selectedCore.Guardian.MovieKeys[1]
			prior := old.selectedCore.MissionAuthority[first].(CinematicSensorState)
			old.outbound = make(chan outboundBatch, 1)
			old.conn = &storyPartialWriteConn{fail: !lateSuccess}
			old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			operation, stopWaiting := context.WithCancel(ctx)
			done := make(chan error, 1)
			request := startupPlayerRequest(t, req, 14, 1, true, true)
			go func() { done <- guardianStartupFeedback(old, operation, request) }()
			movie := nextStoryBatch(t, ctx, old)
			var activation int32
			for _, row := range feedbackBatchRows(t, movie) {
				stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
				for _, record := range stream.Records {
					if record.Key == (StorySensorKey{0x992bb471, 4, 0}) {
						r := newBubbleReader(record.Data)
						r.u(2)
						if int32(uint32(r.u(32))^0x80000000) != 1 || !r.bit() {
							t.Fatal("first movie did not own generation1 phase object")
						}
					}
					if record.Key == first {
						state, err := readCinematicSensorRecord(record.initialSensorRecord)
						if err != nil || state.Unknown00 != int32(sequence-1) {
							t.Fatal("movie activation did not bind final publication", err)
						}
						activation = state.Unknown00
					}
				}
			}
			stopWaiting()
			if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
				t.Fatal("movie waiter did not cancel", err)
			}
			err := finishStoryBatch(old, movie)
			if lateSuccess && err != nil || !lateSuccess && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("movie write result", err)
			}
			event, wantPhase := uint16(IncidentCinematicRetired), cinematicClearRevision
			if scenario.ended {
				event, wantPhase = IncidentCinematicEnded, cinematicStopRevision
			}
			for i, event := range []uint16{IncidentCinematicStarted, event} {
				request := cinematicRequest(t, req, event, uint32(i+1), old.selectedCore.Join.Identity.CharacterKey, first)
				if _, err := old.guardianGeneratedInput(ctx, request); err != nil {
					t.Fatal(err)
				}
			}
			if err := old.sendGuardianOwnedState(ctx, req, true); err != nil {
				t.Fatal(err)
			}
			old.closed.Store(true)
			replacement, nextReq := admitGeneratedMissionForTest(t, main, "replacement", guardianActivity)
			core := replacement.selectedCore
			wantBaseline := prior.Revision
			if lateSuccess {
				wantBaseline = cinematicStartRevision
			}
			if core.MissionAuthority[first].(CinematicSensorState).Revision != wantBaseline || core.guardianObservedState(first).(CinematicSensorState).Revision != wantPhase {
				t.Fatal("replacement rewound a successful movie or lost later retirement")
			}
			if len(core.Guardian.Started) != 0 || len(core.Guardian.LastIncident) != 0 {
				t.Fatal("replacement inherited old manager incident ownership")
			}
			if _, err := replacement.publishSelectedAccountCore(nextReq); err != nil {
				t.Fatal(err)
			}
			replacement.outbound = make(chan outboundBatch, 1)
			conn := &storyPartialWriteConn{fail: true}
			replacement.conn = conn
			replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			go func() { done <- replacement.resumePendingMissionPublications(ctx) }()
			reset := nextStoryBatch(t, ctx, replacement)
			if err := finishStoryBatch(replacement, reset); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			if core.StoryRecovery.receipt.written.Load() || core.guardianObservedState(first).(CinematicSensorState).Revision != wantPhase {
				t.Fatal("failed reset consumed cinematic intent")
			}
			conn.fail = false
			go func() { done <- replacement.resumePendingMissionPublications(ctx) }()
			if err := finishStoryBatch(replacement, nextStoryBatch(t, ctx, replacement)); err != nil {
				t.Fatal(err)
			}
			publication := nextStoryBatch(t, ctx, replacement)
			var firstTransition, secondPlaying, globals, membership bool
			for _, row := range feedbackBatchRows(t, publication) {
				switch row.RowKind {
				case SAGlobalActivityState:
					globals = true
				case SAReplicateMembership:
					membership = true
				case SASensorAuthUpdate:
					stream, _, _, _ := admissionStreamForTest(t, row.Body)
					for _, record := range stream.Records {
						if record.Key == (StorySensorKey{0x992bb471, 4, 0}) {
							r := newBubbleReader(record.Data)
							r.u(2)
							if int32(uint32(r.u(32))^0x80000000) != 1 || !r.bit() {
								t.Fatal("replacement incremented unreceived phase-object activation")
							}
						}
						if record.Key != first && record.Key != second {
							continue
						}
						state, err := readCinematicSensorRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						firstTransition = firstTransition || record.Key == first && state.Revision == wantPhase
						secondPlaying = secondPlaying || record.Key == second && state.Revision == cinematicStartRevision
						if record.Key == first && scenario.ended && state.Unknown00 != activation {
							t.Fatal("replacement lost the partially written activation sample", state.Unknown00, activation)
						}
					}
				}
			}
			if !firstTransition || secondPlaying || !globals || !membership {
				t.Fatal("replacement lost movie or load demand")
			}
			if err := finishStoryBatch(replacement, publication); err != nil {
				t.Fatal(err)
			}
			if !scenario.ended {
				successor := nextStoryBatch(t, ctx, replacement)
				for _, row := range feedbackBatchRows(t, successor) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					stream, _, _, _ := admissionStreamForTest(t, row.Body)
					for _, record := range stream.Records {
						if record.Key == first {
							t.Fatal("next activation repeated prior retirement")
						}
						if record.Key == second {
							state, err := readCinematicSensorRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							secondPlaying = state.Revision == cinematicStartRevision
						}
					}
				}
				if !secondPlaying {
					t.Fatal("retirement receipt lost next-movie demand")
				}
				if err := finishStoryBatch(replacement, successor); err != nil {
					t.Fatal(err)
				}
			}
			if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			if len(core.Guardian.observed) != 0 || core.MissionPublishing || core.MissionAuthority[first].(CinematicSensorState).Revision != wantPhase {
				t.Fatal("replacement did not commit latest cinematic state")
			}
		})
	}
}

func guardianStartupSession(t *testing.T, written chan<- outboundBatch) (*Session, SelectedAccountRequest, context.Context) {
	t.Helper()
	token := [8]byte{7: 9}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
	s, req, ctx := startupSessionWithJoin(t, guardianActivity, token, join, func(batch outboundBatch) { written <- batch })
	a := &activityInstance{kind: "guardian-intro"}
	a.sockets[0] = s
	s.activity, s.restorationSocket, s.serviceToken = a, 1, token
	startupLoad(t, s, req, ctx, 3, s.selectedCore.Load.Goal)
	startupLoad(t, s, req, ctx, 0, s.selectedCore.Load.Goal)
	return s, req, ctx
}

func guardianStartupFeedback(s *Session, ctx context.Context, request SelectedAccountRequest) error {
	if _, err := s.handleSelectedAccountCore(ctx, request); err != nil {
		return err
	}
	_, err := s.guardianGeneratedInput(ctx, request)
	return err
}

func TestGuardianStartupCombinedAndSeparateFeedback(t *testing.T) {
	for _, separate := range []bool{false, true} {
		name := "combined"
		if separate {
			name = "separate"
		}
		t.Run(name, func(t *testing.T) {
			written := make(chan outboundBatch, 32)
			s, req, ctx := guardianStartupSession(t, written)
			for len(written) != 0 {
				<-written
			}
			if separate {
				if err := guardianStartupFeedback(s, ctx, startupPlayerRequest(t, req, 14, 1, true, false)); err != nil {
					t.Fatal(err)
				}
			}
			if err := guardianStartupFeedback(s, ctx, startupPlayerRequest(t, req, 14, 2, true, true)); err != nil {
				t.Fatal(err)
			}
			var phases []ActivityLifetimePhase
			for len(written) != 0 {
				for _, row := range feedbackBatchRows(t, <-written) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					stream, _, _, _ := admissionStreamForTest(t, row.Body)
					players := 0
					var lifetime *ActivityLifetimeState
					for _, record := range stream.Records {
						switch record.Key.Variant {
						case 16:
							life, err := readActivityLifetimeRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							lifetime = &life
							if bitAt(record.Data, 0) == 0 {
								t.Fatal("startup lifetime omitted full authority reset")
							}
						case 12:
							player, err := parsePlayerSensorRecord(record.initialSensorRecord)
							if err != nil || player.Authority == nil || player.Sense != nil {
								t.Fatal("startup roster reinitialized sensed state", err)
							}
							players++
						case 6:
							// The changed cinematic accompanies startup in its own stage.
						case 4:
							definition, err := (storySensorCommand{Registry: 0x992bb471, Name: "cosmo_m0_phase00_highway_intro.skeleton_static_1", Family: 4}).sensorKey("guardian")
							if err != nil || record.Key != definition {
								t.Fatal("startup emitted unrelated object", record.Key, err)
							}
						default:
							t.Fatalf("startup emitted unrelated retained family%d", record.Key.Variant)
						}
					}
					if lifetime != nil {
						phases = append(phases, lifetime.Phase)
						wantPlayers := 16
						if lifetime.Phase == ActivityLifetimeReady {
							wantPlayers = 1
						}
						if players != wantPlayers {
							t.Fatal("startup did not publish its admitted roster", lifetime.Phase, players)
						}
					}
				}
			}
			want := []ActivityLifetimePhase{ActivityLifetimeCinematic}
			if separate {
				want = append([]ActivityLifetimePhase{ActivityLifetimeReady}, want...)
			}
			if !reflect.DeepEqual(phases, want) {
				t.Fatal("combined readiness invented an intermediate transition", phases, want)
			}
			clock, _ := s.selectedCore.publicationGameplayClock()
			if clock.started || len(s.selectedCore.Guardian.observed) != 0 {
				t.Fatal("intro cinematic started gameplay time or retained acknowledged intent")
			}
			if err := guardianStartupFeedback(s, ctx, startupPlayerRequest(t, req, 14, 3, true, true)); err != nil {
				t.Fatal(err)
			}
			objectKey, err := guardianPhaseEntryCommands(s.selectedCore.guardianLifetime())[0].sensorKey("guardian")
			if err != nil {
				t.Fatal(err)
			}
			if len(written) != 0 || s.selectedCore.MissionAuthority[objectKey].(ObjectInitialState).Generation != 1 {
				t.Fatal("duplicate Started republished or restarted the phase-entry object")
			}
		})
	}
}

func TestGuardianIntroRetirementWaitsForMovieWrite(t *testing.T) {
	written := make(chan outboundBatch, 32)
	s, req, ctx := guardianStartupSession(t, written)
	for len(written) != 0 {
		<-written
	}
	core := s.selectedCore
	conn := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
	s.conn = conn
	var release sync.Once
	t.Cleanup(func() { release.Do(func() { close(conn.release) }) })
	done := make(chan error, 1)
	go func() { done <- guardianStartupFeedback(s, ctx, startupPlayerRequest(t, req, 14, 1, true, true)) }()
	select {
	case <-conn.entered:
	case err := <-done:
		t.Fatal("startup did not reach writer", err)
	case <-time.After(5 * time.Second):
		t.Fatal("startup writer timeout")
	}
	incident := func(event uint16, serial uint32, key StorySensorKey) {
		t.Helper()
		request := cinematicRequest(t, req, event, serial, core.Join.Identity.CharacterKey, key)
		if handled, err := s.guardianGeneratedInput(ctx, request); !handled || err != nil {
			t.Fatal("owned cinematic incident", err)
		}
	}
	first, second := core.Guardian.MovieKeys[0], core.Guardian.MovieKeys[1]
	incident(IncidentCinematicStarted, 10, first)
	incident(IncidentCinematicRetired, 11, first)
	if len(written) != 0 || core.MissionAuthority[first].(CinematicSensorState).Revision != cinematicStartRevision || core.guardianObservedState(first).(CinematicSensorState).Revision != cinematicClearRevision {
		t.Fatal("one-shot retirement escaped pending write or overwrote its retained stage")
	}
	release.Do(func() { close(conn.release) })
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := waitStartupDelivery(t, bounded, done); err != nil {
		t.Fatal(err)
	}
	var firstStates, secondStates []CinematicRevision
	retirementBatch, successorBatch, batchIndex := -1, -1, 0
	for len(written) != 0 {
		batchIndex++
		for _, row := range feedbackBatchRows(t, <-written) {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, _, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key != first && record.Key != second {
					continue
				}
				r := newBubbleReader(record.Data)
				r.u(2)
				r.u(32)
				phase := CinematicRevision(r.u(32))
				if record.Key == first {
					firstStates = append(firstStates, phase)
					if phase == cinematicClearRevision {
						retirementBatch = batchIndex
					}
				} else {
					if phase == cinematicStartRevision {
						successorBatch = batchIndex
					}
					secondStates = append(secondStates, phase)
				}
			}
		}
	}
	if retirementBatch < 0 || successorBatch <= retirementBatch {
		t.Fatal("successor activation shared or preceded retirement batch")
	}
	if !reflect.DeepEqual(firstStates, []CinematicRevision{cinematicStartRevision, cinematicClearRevision}) || !reflect.DeepEqual(secondStates, []CinematicRevision{cinematicStartRevision}) || len(core.Guardian.observed) != 0 {
		t.Fatal("late receipt discarded newer retirement/second movie", firstStates, secondStates)
	}
	incident(IncidentCinematicStarted, 1, second)
	incident(IncidentCinematicRetired, 2, second)
	var globals, membership, retired bool
	for len(written) != 0 {
		for _, row := range feedbackBatchRows(t, <-written) {
			switch row.RowKind {
			case SAGlobalActivityState:
				globals = true
			case SAReplicateMembership:
				membership = true
			case SASensorAuthUpdate:
				records, err := readInitialSensorRecords(row.Body)
				if err != nil {
					t.Fatal(err)
				}
				if record, ok := records[second]; ok {
					r := newBubbleReader(record.Data)
					r.u(2)
					r.u(32)
					retired = CinematicRevision(r.u(32)) == cinematicClearRevision
				}
			}
		}
	}
	if !retired || !globals || !membership || core.Load.Goal.Index != 112 {
		t.Fatal("final intro retirement lost controller/load obligations")
	}
	// Apply the actual owned load reports, then let the Guardian adapter see
	// their retained Current/Goal rather than setting Gameplay or its clock.
	startupLoad(t, s, req, ctx, 3, core.Load.Goal)
	startupLoad(t, s, req, ctx, 0, core.Load.Goal)
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 112, Index: 112, Hash: core.Load.Goal.Hash, Kind: 1}}, State: resourcePointer(int8(3))})
	currentRequest := NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0)
	if _, err := s.handleSelectedAccountCore(ctx, currentRequest); err != nil {
		t.Fatal(err)
	}
	if _, err := s.guardianGeneratedInput(ctx, currentRequest); err != nil {
		t.Fatal(err)
	}
	clock, _ := core.publicationGameplayClock()
	if !clock.started || core.guardianLifetime().Phase != ActivityLifetimePlaying || core.MissionPublishing {
		t.Fatal("owned playable load did not start receipted gameplay clock", clock)
	}
}

func TestGuardianSuccessorWaitsForRetirementReceipt(t *testing.T) {
	for _, late := range []bool{false, true} {
		name := "failed_retirement"
		if late {
			name = "late_retirement"
		}
		t.Run(name, func(t *testing.T) {
			written := make(chan outboundBatch, 32)
			s, req, lifetime := guardianStartupSession(t, written)
			ctx, cancel := context.WithTimeout(lifetime, 5*time.Second)
			defer cancel()
			if err := guardianStartupFeedback(s, ctx, startupPlayerRequest(t, req, 14, 1, true, true)); err != nil {
				t.Fatal(err)
			}
			core := s.selectedCore
			first, second := core.Guardian.MovieKeys[0], core.Guardian.MovieKeys[1]
			if _, err := s.guardianGeneratedInput(ctx, cinematicRequest(t, req, IncidentCinematicStarted, 1, core.Join.Identity.CharacterKey, first)); err != nil {
				t.Fatal(err)
			}
			for len(written) != 0 {
				<-written
			}
			partial := &storyPartialWriteConn{fail: true}
			blocked := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
			var release sync.Once
			if late {
				s.conn = blocked
				t.Cleanup(func() { release.Do(func() { close(blocked.release) }) })
			} else {
				s.conn = partial
			}
			operation, stopWaiting := context.WithCancel(ctx)
			defer stopWaiting()
			done := make(chan error, 1)
			go func() {
				_, err := s.guardianGeneratedInput(operation, cinematicRequest(t, req, IncidentCinematicRetired, 2, core.Join.Identity.CharacterKey, first))
				done <- err
			}()
			if late {
				select {
				case <-blocked.entered:
				case err := <-done:
					t.Fatal("retirement did not reach writer", err)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				stopWaiting()
				if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			} else if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			s.mu.Lock()
			next := core.guardianObservedState(second).(CinematicSensorState)
			s.mu.Unlock()
			if next.Revision != cinematicInitialRevision || len(written) != 0 {
				t.Fatal("unreceived retirement activated successor")
			}
			if late {
				release.Do(func() { close(blocked.release) })
			} else {
				partial.fail = false
			}
			if err := s.resumePendingMissionPublications(ctx); err != nil {
				t.Fatal(err)
			}
			nextWritten := func() outboundBatch {
				t.Helper()
				select {
				case batch := <-written:
					return batch
				case <-ctx.Done():
					t.Fatal(ctx.Err())
					return outboundBatch{}
				}
			}
			firstBatch, secondBatch := nextWritten(), nextWritten()
			for index, batch := range []outboundBatch{firstBatch, secondBatch} {
				var found bool
				for _, row := range feedbackBatchRows(t, batch) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					stream, _, _, _ := admissionStreamForTest(t, row.Body)
					for _, record := range stream.Records {
						if record.Key != first && record.Key != second {
							continue
						}
						state, err := readCinematicSensorRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						if index == 0 && (record.Key != first || state.Revision != cinematicClearRevision) || index == 1 && (record.Key != second || state.Revision != cinematicStartRevision) {
							t.Fatal("retirement/successor order changed", index, record.Key, state.Revision)
						}
						found = true
					}
				}
				if !found {
					t.Fatal("missing cinematic stage", index)
				}
			}
			if len(written) != 0 || core.MissionPublishing {
				t.Fatal("successor remained pending or duplicated")
			}
		})
	}
}
