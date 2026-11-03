package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

func TestCityPhaseAnnouncementReceiptAndRecovery(t *testing.T) {
	for _, mode := range []string{"failed_retry", "late_success", "replacement"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, "city-phase-"+mode)
			_, _ = main.resourceActivity.selectActivity(cityArrivalActivity)
			a := &activityInstance{kind: "city-arrival", id: "city-phase-" + mode}
			main.activity = a
			s, req := admitGeneratedMissionForTest(t, main, "old", cityArrivalActivity)
			if err := s.attachGeneratedMission(a.kind); err != nil {
				t.Fatal(err)
			}
			if _, err := s.publishSelectedAccountCore(req); err != nil {
				t.Fatal(err)
			}
			core := s.selectedCore
			core.City.Lifetime.Phase = ActivityLifetimeCinematic
			core.City.Movies[0].Revision = cinematicStopRevision
			core.setCinematicLifecycle(core.City.Keys[0], cinematicStopping)
			core.City.Started[0] = true
			core.MissionAuthority[core.City.Keys[0]] = core.City.Movies[0]
			lifeKey := StorySensorKey{0x4786c0e0, 16, 3}
			core.MissionAuthority[lifeKey] = core.City.Lifetime
			core.Load.GoalPhase = 0
			core.Membership.Load = core.Load.Marshal()
			s.outbound = make(chan outboundBatch, 8)
			conn := &storyPartialWriteConn{}
			s.conn, s.cryptoReady, s.crypto = conn, true, newSessionCryptoFromPlaintext(sessionPlaintext())
			operation, stop := context.WithCancel(ctx)
			defer stop()
			done := make(chan error, 1)
			request := cinematicRequest(t, req, IncidentCinematicRetired, 20, core.Join.Identity.CharacterKey, core.City.Keys[0])
			go func() { done <- s.handleSelectedAccount(operation, Plaintext{Payload: request.Marshal()}) }()
			retirement := nextStoryBatch(t, ctx, s)
			if err := finishStoryBatch(s, retirement); err != nil {
				t.Fatal(err)
			}
			announcement := nextStoryBatch(t, ctx, s)
			rows := feedbackBatchRows(t, announcement)
			if len(rows) != 2 || rows[0].RowKind != SAIncident || rows[1].RowKind != SAReplicateMembership {
				t.Fatal("phase announcement lost event/load ordering")
			}
			frozenEvent := bytes.Clone(rows[0].Body)
			membership, ok := decodeTowerMembership(rows[1].Body)
			if !ok {
				t.Fatal("announcement membership")
			}
			load, err := ParseMembershipLoadState(membership.Load)
			if err != nil || load.GoalPhase != 1 || core.MissionAuthority[lifeKey].(ActivityLifetimeState).PhaseIndex != 0 {
				t.Fatal("announcement prematurely installed next lifetime", load, err)
			}
			if mode == "late_success" {
				stop()
				if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
				if err := finishStoryBatch(s, announcement); err != nil {
					t.Fatal(err)
				}
			} else {
				conn.fail = true
				if err := finishStoryBatch(s, announcement); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if core.City.Phase != 0 || core.City.continuation != cityNextScene {
					t.Fatal("failed announcement consumed next-phase intent")
				}
			}
			if mode == "replacement" {
				s.closed.Store(true)
				replacement, nextReq := admitGeneratedMissionForTest(t, main, "replacement", cityArrivalActivity)
				s, req, core = replacement, nextReq, replacement.selectedCore
				if _, err := s.publishSelectedAccountCore(req); err != nil {
					t.Fatal(err)
				}
				s.outbound = make(chan outboundBatch, 8)
				s.conn, s.cryptoReady, s.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
			} else {
				conn.fail = false
			}
			go func() { done <- s.resumePendingMissionPublications(ctx) }()
			if mode == "replacement" {
				if err := finishStoryBatch(s, nextStoryBatch(t, ctx, s)); err != nil {
					t.Fatal(err)
				}
			}
			if mode != "late_success" {
				retry := nextStoryBatch(t, ctx, s)
				retryRows := feedbackBatchRows(t, retry)
				if len(retryRows) != 2 || !bytes.Equal(retryRows[0].Body, frozenEvent) {
					t.Fatal("retry changed frozen phase event/serial")
				}
				if err := finishStoryBatch(s, retry); err != nil {
					t.Fatal(err)
				}
			}
			installation := nextStoryBatch(t, ctx, s)
			installedRows := feedbackBatchRows(t, installation)
			if len(installedRows) != 2 || installedRows[0].RowKind != SASensorAuthUpdate || installedRows[1].RowKind != SAReplicateMembership {
				t.Fatal("phase installation lost lifetime/load ordering")
			}
			if core.MissionAuthority[lifeKey].(ActivityLifetimeState).PhaseIndex != 0 {
				t.Fatal("unwritten installation changed published lifetime")
			}
			if err := finishStoryBatch(s, installation); err != nil {
				t.Fatal(err)
			}
			if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			if core.City.Phase != 1 || core.Load.GoalPhase != 2 || core.MissionAuthority[lifeKey].(ActivityLifetimeState).PhaseIndex != 1 || len(core.ActivityEvents.pending) != 0 {
				t.Fatal("receipt did not finish phase transition")
			}
			if err := s.resumePendingMissionPublications(ctx); err != nil {
				t.Fatal(err)
			}
			if len(s.outbound) != 0 {
				t.Fatal("completed announcement repeated")
			}
		})
	}
}

func cityAcknowledgement(req SelectedAccountRequest, revision uint32) SelectedAccountRequest {
	body := make([]byte, 4)
	binary.BigEndian.PutUint32(body, revision)
	return NewSelectedAccountRequest(req.ServiceToken, SAMembershipAcknowledgement, body, 0)
}

// These cases begin after the first movie retired and its next-scene authority
// was published. History delivery is established prior state here; investment
// idempotence is covered separately by TestCityCompletionPersistsOnceAcrossTowerHandoff.
func citySecondScenePrior(t *testing.T, core *selectedAccountCore) {
	t.Helper()
	city := core.City
	city.selectPhase(1)
	city.Lifetime.Phase = ActivityLifetimeCinematic
	city.CompletionPublished = true
	city.Movies[0] = CinematicSensorState{Revision: cinematicClearRevision, Source: nullSensorReference(), Team: -1}
	core.setCinematicLifecycle(city.Keys[0], cinematicRetired)
	core.MissionAuthority[city.Keys[0]] = city.Movies[0]
	core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = city.Lifetime
	core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 26, Hash: EmptyDefinitionHash}
	core.Load.GoalPhase = 2
	core.Membership.Load = core.Load.Marshal()
	core.Globals.ReferenceIndex = 26
	if _, err := core.destinationSensorSnapshot(26, true); err != nil {
		t.Fatal(err)
	}
	core.VisitedScenes[26] = true
}

func TestCitySecondMovieUsesAppliedLoadAcknowledgement(t *testing.T) {
	for _, mode := range []string{"blocked", "late_success", "failed_retry"} {
		t.Run(mode, func(t *testing.T) {
			written := make(chan outboundBatch, 32)
			token := [8]byte{7: 9}
			join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
			s, req, lifetime := startupSessionWithJoin(t, cityArrivalActivity, token, join, func(batch outboundBatch) { written <- batch })
			ctx, cancel := context.WithTimeout(lifetime, 5*time.Second)
			defer cancel()
			a := &activityInstance{kind: "city-arrival"}
			a.sockets[0] = s
			s.activity, s.restorationSocket, s.serviceToken = a, 1, token
			core := s.selectedCore
			citySecondScenePrior(t, core)
			startupLoad(t, s, req, ctx, 3, core.Load.Goal)
			liveIdentity := core.Join.Identity
			liveIdentity.ConnectionIdentity++
			identityInput := NewSelectedAccountRequest(token, SAClientIdentityUpdate, liveIdentity.Marshal(), 0)
			if err := s.handleSelectedAccount(ctx, Plaintext{Payload: identityInput.Marshal()}); err != nil {
				t.Fatal(err)
			}
			if _, err := s.handleSelectedAccountCore(ctx, startupLoadRequest(req, 0, core.Load.Goal)); err != nil {
				t.Fatal(err)
			}
			s.mu.Lock()
			prepared := s.prepareSelectedAccountPublicationLocked(core)
			revision := prepared.cityLoad.revision
			s.mu.Unlock()
			for _, input := range []SelectedAccountRequest{cityAcknowledgement(req, revision-1), cityAcknowledgement(req, revision+1), NewSelectedAccountRequest(token, SARefreshInspirations, []byte{0x80, 0, 0, 0}, 0)} {
				if err := s.handleSelectedAccount(ctx, Plaintext{Payload: input.Marshal()}); err != nil {
					t.Fatal(err)
				}
			}
			if core.City.Movies[1].Revision != cinematicInitialRevision {
				t.Fatal("unrelated/stale/future acknowledgment started fly-in")
			}
			for len(written) > 0 {
				<-written
			}
			partial := &storyPartialWriteConn{fail: true}
			var blocked *startupBlockedConn
			var release sync.Once
			if mode == "failed_retry" {
				s.conn = partial
			} else {
				blocked = &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
				s.conn = blocked
				t.Cleanup(func() { release.Do(func() { close(blocked.release) }) })
			}
			operation, stop := context.WithCancel(ctx)
			defer stop()
			done := make(chan error, 1)
			go func() { done <- s.flushSelectedAccountPublication(operation, core) }()
			if blocked != nil {
				select {
				case <-blocked.entered:
				case err := <-done:
					t.Fatal("load did not reach writer", err)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
			} else if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			s.mu.Lock()
			if len(prepared.events) != 1 || core.ActivityEvents.written["city/arrival-result"] {
				s.mu.Unlock()
				t.Fatal("pending result was not frozen behind its whole-write receipt")
			}
			frozenEvent, err := prepared.events[0].marshal()
			s.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			if err := s.handleSelectedAccount(ctx, Plaintext{Payload: cityAcknowledgement(req, revision).Marshal()}); err != nil {
				t.Fatal(err)
			}
			if core.City.Movies[1].Revision != cinematicInitialRevision || core.City.loadRevision != 0 {
				t.Fatal("acknowledgment overtook pending load write")
			}
			if mode == "late_success" {
				stop()
				if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			}
			if blocked != nil {
				release.Do(func() { close(blocked.release) })
				if mode == "blocked" {
					if err := waitStartupDelivery(t, ctx, done); err != nil {
						t.Fatal(err)
					}
				}
			} else {
				partial.fail = false
				if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
					t.Fatal(err)
				}
			}
			var activation int32
			resultCount := 0
			for activation == 0 {
				select {
				case batch := <-written:
					for _, row := range feedbackBatchRows(t, batch) {
						if row.RowKind == SAIncident {
							resultCount++
							incident, err := DecodeStoryIncident(row.Body)
							if err != nil {
								t.Fatal(err)
							}
							result, err := DecodeActivityResultIncident(incident.Payload)
							if err != nil || result.Player.Unknown18 != liveIdentity.ConnectionIdentity || !bytes.Equal(row.Body, frozenEvent) {
								t.Fatal("result lost current identity or frozen retry bytes", err)
							}
						}
						if row.RowKind != SASensorAuthUpdate {
							continue
						}
						stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
						for _, record := range stream.Records {
							if record.Key != core.City.Keys[1] {
								continue
							}
							movie, err := readCinematicSensorRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							if movie.Revision == cinematicStartRevision {
								if len(stream.Records) != 1 || movie.Unknown00 != int32(sequence-1) {
									t.Fatal("fly-in was not a separately bound singleton", sequence, movie.Unknown00)
								}
								activation = movie.Unknown00
							}
						}
					}
				case <-ctx.Done():
					t.Fatal("early acknowledgment was lost after whole load write", ctx.Err())
				}
			}
			if resultCount != 1 || !core.ActivityEvents.written["city/arrival-result"] {
				t.Fatal("result did not commit exactly once before movie start", resultCount)
			}
			if core.City.loadRevision != revision || core.MissionAuthority[core.City.Keys[1]].(CinematicSensorState).Unknown00 != activation {
				t.Fatal("published load/movie lineage differs from output")
			}
			if err := s.handleSelectedAccount(ctx, Plaintext{Payload: cityAcknowledgement(req, revision).Marshal()}); err != nil {
				t.Fatal(err)
			}
			if core.City.Movies[1].Unknown00 != activation {
				t.Fatal("duplicate acknowledgment restarted movie")
			}
			// Real one-shot Started/Retired input, with a failed retirement write.
			for _, event := range []uint16{IncidentCinematicStarted, IncidentCinematicRetired} {
				if event == IncidentCinematicRetired {
					partial.fail = true
					s.conn = partial
				}
				input := cinematicRequest(t, req, event, uint32(event), core.Join.Identity.CharacterKey, core.City.Keys[1])
				// Use increasing serials independently of enum values.
				if event == IncidentCinematicRetired {
					input = cinematicRequest(t, req, event, 3000, core.Join.Identity.CharacterKey, core.City.Keys[1])
				}
				err := s.handleSelectedAccount(ctx, Plaintext{Payload: input.Marshal()})
				if event == IncidentCinematicRetired {
					if !errors.Is(err, io.ErrClosedPipe) {
						t.Fatal(err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			}
			if core.City.Phase != 1 || core.City.continuation != cityNoContinuation {
				t.Fatal("failed retirement advanced phase")
			}
			for len(written) > 0 {
				<-written
			}
			partial.fail = false
			if err := s.handleSelectedAccount(ctx, Plaintext{Payload: NewSelectedAccountRequest(token, SARefreshInspirations, []byte{0x80, 0, 0, 0}, 0).Marshal()}); err != nil {
				t.Fatal(err)
			}
			var phases []ActivityLifetimePhase
			var timerSeen, retiredSeen bool
			for len(written) > 0 {
				for _, row := range feedbackBatchRows(t, <-written) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
					for _, record := range stream.Records {
						switch record.Key.Variant {
						case 6:
							movie, err := readCinematicSensorRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							if movie.Revision == cinematicClearRevision {
								if len(stream.Records) != 1 {
									t.Fatal("retirement combined with successor")
								}
								retiredSeen = true
							}
						case 17:
							timer, err := readActivityTimerRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							if !retiredSeen || timer.SampleTick != int32(sequence) {
								t.Fatal("countdown lost retirement order/final header sample", sequence, timer.SampleTick)
							}
							timerSeen = true
						case 16:
							life, err := readActivityLifetimeRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							phases = append(phases, life.Phase)
						}
					}
				}
			}
			if !timerSeen || len(phases) != 2 || phases[0] != ActivityLifetimeCountdown || phases[1] != ActivityLifetimePhase(8) || core.City.Phase != 2 {
				t.Fatal("lost receipt-owned final continuations", phases, timerSeen)
			}
		})
	}
}

func TestCityReplacementRebindsCompletedLoad(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "city-replacement-ack")
	_, _ = main.resourceActivity.selectActivity(cityArrivalActivity)
	a := &activityInstance{kind: "city-arrival", id: "city-replacement-ack"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old", cityArrivalActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := old.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	citySecondScenePrior(t, old.selectedCore)
	old.selectedCore.Load.GoalPhase = 0
	old.selectedCore.Membership.Load = old.selectedCore.Load.Marshal()
	old.selectedCore.Membership.Revision = 40
	old.selectedCore.noteCityLoadPublished(&cityLoadPublication{revision: 40, load: old.selectedCore.Load})
	// The old manager disappears after applied Goal0, before its acknowledgment.
	old.closed.Store(true)
	replacement, nextReq := admitGeneratedMissionForTest(t, main, "replacement", cityArrivalActivity)
	core := replacement.selectedCore
	if core.Publication.loadPending() == false || core.City.loadRevision != 0 || core.City.StartAcknowledged || len(core.Publication.loadBacklog) != 0 {
		t.Fatal("committed load replacement did not get its own baseline boundary")
	}
	baseline := core.Publication.loadBaseline
	frozenRevision := baseline.cityLoad.revision
	if frozenRevision == 0 || frozenRevision == 40 {
		t.Fatal("replacement reused old manager revision", frozenRevision)
	}
	rows, err := replacement.publishSelectedAccountCore(nextReq)
	if err != nil {
		t.Fatal(err)
	}
	conn := &storyPartialWriteConn{fail: true}
	replacement.conn = conn
	replacement.cryptoReady = true
	replacement.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	replacement.outbound = make(chan outboundBatch, 8)
	if err := replacement.writeMessages(selectedAccountResponseBatch(rows)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := replacement.handleSelectedAccount(ctx, Plaintext{Payload: cityAcknowledgement(nextReq, frozenRevision).Marshal()}); err != nil {
		t.Fatal(err)
	}
	if core.City.Movies[1].Revision != cinematicInitialRevision || core.City.loadRevision != 0 {
		t.Fatal("failed replacement baseline released fly-in")
	}
	// A later membership change cannot redefine which revision the frozen
	// admission+baseline operation published. The acknowledged baseline is valid.
	replacement.mu.Lock()
	core.Membership.Revision += 2
	replacement.mu.Unlock()
	conn.fail = false
	if err := replacement.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	if core.City.loadRevision != frozenRevision || core.Publication.loadBaseline != nil {
		t.Fatal("baseline receipt used mutable revision", core.City.loadRevision, frozenRevision)
	}
	done := make(chan error, 1)
	go func() { done <- replacement.resumeStartupAfterLoad(ctx, core) }()
	batch := nextStoryBatch(t, ctx, replacement)
	var playing bool
	for _, row := range feedbackBatchRows(t, batch) {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			if record.Key != core.City.Keys[1] {
				continue
			}
			movie, err := readCinematicSensorRecord(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			playing = movie.Revision == cinematicStartRevision && movie.Unknown00 == int32(sequence-1)
		}
	}
	if !playing {
		t.Fatal("replacement lost matching acknowledgment while baseline failed")
	}
	if err := finishStoryBatch(replacement, batch); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	replacement.mu.Lock()
	core.Publication.stopScheduling()
	replacement.mu.Unlock()
}

func TestCityPendingEndedMovieSurvivesReplacement(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "city-pending-movie")
	_, _ = main.resourceActivity.selectActivity(cityArrivalActivity)
	a := &activityInstance{kind: "city-arrival", id: "city-pending-movie"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old", cityArrivalActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := old.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	old.selectedCore.Load.GoalPhase = 0
	old.selectedCore.Membership.Load = old.selectedCore.Load.Marshal()
	old.outbound = make(chan outboundBatch, 8)
	old.conn = &storyPartialWriteConn{fail: true}
	old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	input := startupPlayerRequest(t, req, 3, 1, true, true)
	go func() { done <- old.handleSelectedAccount(ctx, Plaintext{Payload: input.Marshal()}) }()
	movieBatch := nextStoryBatch(t, ctx, old)
	first := old.selectedCore.City.Keys[0]
	var activation int32
	for _, row := range feedbackBatchRows(t, movieBatch) {
		stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			if record.Key == first {
				movie, err := readCinematicSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				if movie.Revision != cinematicStartRevision || movie.Unknown00 != int32(sequence-1) {
					t.Fatal("unbound pending activation")
				}
				activation = movie.Unknown00
			}
		}
	}
	if activation == 0 {
		t.Fatal("no pending activation")
	}
	if err := finishStoryBatch(old, movieBatch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	for index, event := range []uint16{IncidentCinematicStarted, IncidentCinematicEnded} {
		input := cinematicRequest(t, req, event, uint32(index+1), old.selectedCore.Join.Identity.CharacterKey, first)
		// The adapter retains one-shot input while the earlier failed owned plan
		// remains frozen. The normal outer handler's retry is tested above.
		if err := old.publishCityArrivalInput(ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	old.closed.Store(true)
	replacement, nextReq := admitGeneratedMissionForTest(t, main, "replacement", cityArrivalActivity)
	core := replacement.selectedCore
	if core.City.Started[0] || core.City.LastIncident[0] != nil || core.City.StartAcknowledged {
		t.Fatal("replacement inherited manager incident ownership")
	}
	if core.MissionAuthority[first].(CinematicSensorState).Revision != cinematicInitialRevision || core.City.observed[first].state.(CinematicSensorState).Revision != cinematicStopRevision {
		t.Fatal("replacement lost published/observed separation")
	}
	if _, err := replacement.publishSelectedAccountCore(nextReq); err != nil {
		t.Fatal(err)
	}
	replacement.outbound = make(chan outboundBatch, 8)
	replacement.conn = &storyPartialWriteConn{}
	replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	go func() { done <- replacement.resumePendingMissionPublications(ctx) }()
	baseline := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, baseline); err != nil {
		t.Fatal(err)
	}
	pending := nextStoryBatch(t, ctx, replacement)
	var stopping bool
	for _, row := range feedbackBatchRows(t, pending) {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, _, _, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			if record.Key == first {
				movie, err := readCinematicSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				stopping = movie.Revision == cinematicStopRevision && movie.Unknown00 == activation
			}
		}
	}
	if !stopping {
		t.Fatal("replacement discarded known activation lineage for Ended")
	}
	if err := finishStoryBatch(replacement, pending); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if core.MissionAuthority[first].(CinematicSensorState).Revision != cinematicStopRevision || len(core.City.observed) != 0 {
		t.Fatal("replacement did not commit observed Ended")
	}
	replacement.mu.Lock()
	core.Publication.stopScheduling()
	replacement.mu.Unlock()
}

func TestCityContinuationPreparationFailureRetainsIntent(t *testing.T) {
	core := cityStateForTest(t)
	core.City.selectPhase(1)
	core.City.Lifetime.Phase = ActivityLifetimeCinematic
	core.City.continuation = cityCountdown
	s := &Session{selectedCore: core}
	s.towerBubble.responseContext = ^uint32(0)
	if _, err := s.prepareCityStatePublication([8]byte{}, false); err == nil {
		t.Fatal("exhausted framing context accepted")
	}
	if core.City.continuation != cityCountdown || core.City.countdownPending || core.City.Lifetime.Phase != ActivityLifetimeCinematic || len(core.City.observed) != 0 {
		t.Fatal("failed preparation consumed countdown continuation")
	}
	s.towerBubble.responseContext = 0
	publication, err := s.prepareCityStatePublication([8]byte{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(publication.rows) != 1 {
		t.Fatal("countdown retry omitted stage")
	}
	stream, _, sequence, _ := admissionStreamForTest(t, publication.rows[0].Body)
	if len(stream.Records) != 2 || stream.Records[0].Key != missionCountdownKey {
		t.Fatal("countdown retry omitted typed timer")
	}
	timer, err := readActivityTimerRecord(stream.Records[0].initialSensorRecord)
	if err != nil || timer.SampleTick != int32(sequence) {
		t.Fatal("countdown retry lost final clock", err)
	}
}
