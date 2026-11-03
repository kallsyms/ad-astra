package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

func TestStartupWaitsForLoadApplicationWrite(t *testing.T) {
	for _, selection := range []DirectorSelection{guardianActivity, moonDarkBeyondActivity, cityArrivalActivity} {
		for _, mode := range []string{"blocked", "late_success", "failed_retry"} {
			t.Run(destinationCatalog(selection)+"/"+mode, func(t *testing.T) {
				written := make(chan outboundBatch, 32)
				token := [8]byte{7: 9}
				join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
				s, req, lifetime := startupSessionWithJoin(t, selection, token, join, func(batch outboundBatch) { written <- batch })
				ctx, cancel := context.WithTimeout(lifetime, 5*time.Second)
				defer cancel()
				kind := destinationCatalog(selection)
				if selection == guardianActivity {
					kind = "guardian-intro"
				} else if selection == cityArrivalActivity {
					kind = "city-arrival"
				}
				a := &activityInstance{kind: kind}
				a.sockets[0] = s
				s.activity, s.restorationSocket, s.serviceToken = a, 1, token
				core := s.selectedCore
				startupLoad(t, s, req, ctx, 3, core.Load.Goal)
				feedback := startupPlayerRequest(t, req, core.Definition.InitialInsertion>>3, 1, true, true)
				if core.Guardian != nil {
					if err := guardianStartupFeedback(s, ctx, feedback); err != nil {
						t.Fatal(err)
					}
				} else if core.City != nil {
					if err := s.handleCityArrival(ctx, Plaintext{}, feedback, 0); err != nil {
						t.Fatal(err)
					}
				} else if _, err := s.handleSelectedAccountCore(ctx, feedback); err != nil {
					t.Fatal(err)
				}
				for len(written) > 0 {
					<-written
				}
				if _, err := s.handleSelectedAccountCore(ctx, startupLoadRequest(req, 0, core.Load.Goal)); err != nil {
					t.Fatal(err)
				}
				checkWaiting := func() {
					t.Helper()
					s.mu.Lock()
					defer s.mu.Unlock()
					phase := ActivityLifetimeInitial
					if core.Guardian != nil {
						phase = core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}].(ActivityLifetimeState).Phase
					} else if core.City != nil {
						phase = core.City.Lifetime.Phase
					} else {
						phase = core.Startup.Lifetime.Phase
					}
					wantPhase := ActivityLifetimeReady
					if phase != wantPhase || !core.Publication.loadPending() {
						t.Fatal("unwritten load released startup", phase)
					}
				}
				var blocked *startupBlockedConn
				var release sync.Once
				partial := &storyPartialWriteConn{fail: true}
				if mode == "failed_retry" {
					s.conn = partial
				} else {
					blocked = &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
					s.conn = blocked
					t.Cleanup(func() { release.Do(func() { close(blocked.release) }) })
				}
				operation, stopWaiting := context.WithCancel(ctx)
				defer stopWaiting()
				done := make(chan error, 1)
				go func() { done <- s.flushSelectedAccountPublication(operation, core) }()
				if blocked != nil {
					select {
					case <-blocked.entered:
					case err := <-done:
						t.Fatal("application did not reach writer", err)
					case <-ctx.Done():
						t.Fatal(ctx.Err())
					}
					checkWaiting()
					// The retained Started report must not need to be resent after this write.
					if mode == "late_success" {
						stopWaiting()
						if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
							t.Fatal(err)
						}
					}
					release.Do(func() { close(blocked.release) })
					if mode == "blocked" {
						if err := waitStartupDelivery(t, ctx, done); err != nil {
							t.Fatal(err)
						}
					}
				} else {
					if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
						t.Fatal("failed application", err)
					}
					checkWaiting()
					partial.fail = false
					if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
						t.Fatal(err)
					}
				}
				var application, movie bool
				for !movie {
					select {
					case batch := <-written:
						rows := feedbackBatchRows(t, batch)
						batchApplication := false
						for _, row := range rows {
							if row.RowKind != SAReplicateMembership {
								continue
							}
							membership, ok := decodeTowerMembership(row.Body)
							if !ok || len(membership.Load) == 0 {
								continue
							}
							load, err := ParseMembershipLoadState(membership.Load)
							if err != nil {
								t.Fatal(err)
							}
							batchApplication = batchApplication || load.GoalPhase == 0
						}
						for _, row := range rows {
							if row.RowKind == SAReplicateMembership {
								membership, ok := decodeTowerMembership(row.Body)
								if !ok {
									t.Fatal("bad membership")
								}
								if len(membership.Load) != 0 {
									load, err := ParseMembershipLoadState(membership.Load)
									if err != nil {
										t.Fatal(err)
									}
									if load.GoalPhase == 0 {
										application = true
									}
								}
							}
							if row.RowKind != SASensorAuthUpdate {
								continue
							}
							stream, _, _, _ := admissionStreamForTest(t, row.Body)
							for _, record := range stream.Records {
								if record.Key.Variant != 6 {
									continue
								}
								cinematic, err := readCinematicSensorRecord(record.initialSensorRecord)
								if err != nil {
									t.Fatal(err)
								}
								if cinematic.Revision == cinematicStartRevision {
									if !application && !batchApplication {
										t.Fatal("movie escaped its owned load operation")
									}
									movie = true
								}
							}
						}
					case <-ctx.Done():
						t.Fatal("retained Started did not resume after application receipt", ctx.Err())
					}
				}
				s.mu.Lock()
				clock, _ := core.publicationGameplayClock()
				pending := core.Publication.loadPending()
				s.mu.Unlock()
				if pending || clock.started {
					t.Fatal("completed intro load remained pending or started gameplay")
				}
			})
		}
	}
}

func TestStartupLoadReplacementPreservesOrderedApplications(t *testing.T) {
	for _, lateFirst := range []bool{false, true} {
		name := "failed_first_application"
		if lateFirst {
			name = "late_successful_first_application"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, name)
			_, _ = main.resourceActivity.selectActivity(guardianActivity)
			a := &activityInstance{kind: "guardian-intro", id: name}
			main.activity = a
			old, req := admitGeneratedMissionForTest(t, main, "old", guardianActivity)
			if err := old.attachGeneratedMission(a.kind); err != nil {
				t.Fatal(err)
			}
			prior, err := old.publishSelectedAccountCore(req)
			if err != nil {
				t.Fatal(err)
			}
			old.conn = &storyPartialWriteConn{}
			old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			if err := old.writeMessages(selectedAccountResponseBatch(prior)); err != nil {
				t.Fatal(err)
			}
			core := old.selectedCore
			// Preceding scene ownership is independent of the following sparse goal reports.
			core.ClientSceneInitialized = true
			old.towerBubble.members = append([]bubbleMember(nil), core.Membership.Members...)
			old.outbound = make(chan outboundBatch, 4)
			queue := func(s *Session) outboundBatch {
				t.Helper()
				if _, err := s.queuePreparedSelectedAccountPublication(ctx, s.selectedCore, nil); err != nil {
					t.Fatal(err)
				}
				return nextStoryBatch(t, ctx, s)
			}
			report := func(phase int8) {
				t.Helper()
				if _, err := old.handleSelectedAccountCore(ctx, startupLoadRequest(req, phase, core.Load.Goal)); err != nil {
					t.Fatal(err)
				}
			}
			report(3)
			first := queue(old)
			report(0)
			old.conn = &storyPartialWriteConn{fail: !lateFirst}
			err = finishStoryBatch(old, first)
			if lateFirst && err != nil || !lateFirst && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("first application write", err)
			}
			// Match transport teardown: scheduling ends, retained mission demand survives.
			old.closed.Store(true)
			old.mu.Lock()
			old.selectedCore.Publication.stopScheduling()
			old.mu.Unlock()
			replacement, nextReq := admitGeneratedMissionForTest(t, main, "replacement", guardianActivity)
			core = replacement.selectedCore
			wantFloor := int8(2)
			if lateFirst {
				wantFloor = 3
			}
			if core.Load.GoalPhase != wantFloor || core.Publication.loadBaseline == nil {
				t.Fatal("replacement lost unreceived load floor", core.Load.GoalPhase, wantFloor)
			}
			replacement.outbound = make(chan outboundBatch, 4)
			replacement.conn = &storyPartialWriteConn{fail: true}
			replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			baseline, err := replacement.publishSelectedAccountCore(nextReq)
			if err != nil {
				t.Fatal(err)
			}
			if err := replacement.writeMessages(selectedAccountResponseBatch(baseline)); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("baseline failure", err)
			}
			replacement.mu.Lock()
			premature := replacement.prepareSelectedAccountPublicationLocked(core)
			replacement.mu.Unlock()
			if premature != nil || core.Load.GoalPhase != wantFloor {
				t.Fatal("failed baseline released load application")
			}
			retry, err := replacement.publishSelectedAccountCore(nextReq)
			if err != nil || len(retry) != len(baseline) {
				t.Fatal("missing frozen baseline", err)
			}
			for i := range baseline {
				if retry[i].Context != baseline[i].Context || !bytes.Equal(retry[i].Marshal(), baseline[i].Marshal()) {
					t.Fatal("failed baseline changed on retry")
				}
			}
			replacement.conn = &storyPartialWriteConn{}
			operation, stopWaiting := context.WithCancel(ctx)
			done := make(chan error, 1)
			go func() { done <- replacement.sendSelectedAccountResponsesAndWait(operation, retry) }()
			batch := nextStoryBatch(t, ctx, replacement)
			stopWaiting()
			if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
				t.Fatal("baseline waiter", err)
			}
			if core.Publication.loadBaseline == nil {
				t.Fatal("canceled baseline waiter released load")
			}
			if err := finishStoryBatch(replacement, batch); err != nil {
				t.Fatal(err)
			}
			if core.Publication.loadBaseline != nil {
				t.Fatal("late baseline write did not release matching gate")
			}
			wantPhases := []int8{3, 0}
			if lateFirst {
				wantPhases = []int8{0}
			}
			for _, want := range wantPhases {
				batch := queue(replacement)
				var found bool
				for _, row := range feedbackBatchRows(t, batch) {
					if row.RowKind != SAReplicateMembership {
						continue
					}
					membership, ok := decodeTowerMembership(row.Body)
					if !ok || len(membership.Load) == 0 {
						continue
					}
					load, err := ParseMembershipLoadState(membership.Load)
					if err != nil {
						t.Fatal(err)
					}
					if load.GoalPhase != want {
						t.Fatal("application reordered", load.GoalPhase, want)
					}
					found = true
				}
				if !found {
					t.Fatal("missing transferred load application", want)
				}
				if err := finishStoryBatch(replacement, batch); err != nil {
					t.Fatal(err)
				}
			}
			if core.Publication.loadPending() || core.Guardian.Movie != 0 || len(core.Senses) != 0 {
				t.Fatal("replacement inherited manager sensing or lost applications")
			}
			// A new manager reports its own readiness, but no load C15 is repeated.
			go func() {
				done <- guardianStartupFeedback(replacement, ctx, startupPlayerRequest(t, nextReq, 14, 1, true, true))
			}()
			movie := nextStoryBatch(t, ctx, replacement)
			var playing bool
			for _, row := range feedbackBatchRows(t, movie) {
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, _, _, _ := admissionStreamForTest(t, row.Body)
				for _, record := range stream.Records {
					if record.Key != core.Guardian.MovieKeys[0] {
						continue
					}
					state, err := readCinematicSensorRecord(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					playing = state.Revision == cinematicStartRevision
				}
			}
			if !playing {
				t.Fatal("fresh manager did not start after transferred load")
			}
			if err := finishStoryBatch(replacement, movie); err != nil {
				t.Fatal(err)
			}
			if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			replacement.mu.Lock()
			core.Publication.stopScheduling()
			replacement.mu.Unlock()
		})
	}
}
