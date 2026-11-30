package bap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestGuardianOutroCompletionResumesWithoutRepeatedIncident(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name                                  string
		late, replacement, countdown, results bool
	}{
		{"failed_retirement", false, false, false, false},
		{"late_retirement", true, false, false, false},
		{"failed_retirement_replacement", false, true, false, false},
		{"late_retirement_replacement", true, true, false, false},
		{"failed_countdown_replacement", false, true, true, false},
		{"late_countdown", true, false, true, false},
		{"failed_results", false, false, true, true},
		{"failed_results_replacement", false, true, true, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, scenario.name)
			_, _ = main.resourceActivity.selectActivity(guardianActivity)
			account, character, err := main.accountProjectionState(ctx)
			if err != nil {
				t.Fatal(err)
			}
			a := &activityInstance{kind: "guardian-intro", id: scenario.name, owner: account.ID + "/" + character.ID, startedAt: time.Now(), gameplayCompletedAt: time.Now()}
			a.game, err = game.Open(ctx, a.id, a.owner, a.kind, game.GuardianScript, main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			main.activity = a
			s, req := admitGeneratedMissionForTest(t, main, "outro", guardianActivity)
			if err := s.attachGeneratedMission(a.kind); err != nil {
				t.Fatal(err)
			}
			if _, err := s.publishSelectedAccountCore(req); err != nil {
				t.Fatal(err)
			}
			// Declare the already-completed combat and previously delivered ship
			// admission. This test begins at its live outro, not at mission launch.
			if err := a.game.Dispatch(ctx, game.Event{ID: "boss", Type: "guardian.boss.started"}); err != nil {
				t.Fatal(err)
			}
			for _, state := range []int{4, 2} {
				for index := 8; index <= 12; index++ {
					if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("prior/%d/%d", index, state), Type: "guardian.encounter.state", Data: map[string]any{"index": index, "state": state}}); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := a.game.Drain(ctx, func(command game.Command) error {
				if command.Type != "guardian.effect" || command.Objective != "ship-ready" {
					return fmt.Errorf("unexpected preceding command %+v", command)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			core := s.selectedCore
			// The Dock's resident globals were registered before entering its
			// alternate movie slice. Preserve actual generated constructor bytes.
			priorDock, err := core.destinationSensorSnapshot(104, true)
			if err != nil {
				t.Fatal(err)
			}
			priorStream, err := parseSensorInitializationRecords(priorDock)
			if err != nil {
				t.Fatal(err)
			}
			sequenceKey := StorySensorKey{0x3c2f5ed5, 5, 2}
			var priorSequence *initialSensorRecord
			for _, record := range priorStream.Records {
				if record.Key == sequenceKey {
					value := record.initialSensorRecord
					priorSequence = &value
				}
			}
			if priorSequence == nil {
				t.Fatal("preceding Dock did not register the results sequence")
			}
			core.VisitedScenes[104] = true
			s.guardianState().shipGoalReady = true
			core.Guardian.Movie, core.Guardian.Gameplay, core.Guardian.PlayableRequested = 2, true, true
			movieKey := core.Guardian.MovieKeys[2]
			core.MissionAuthority[movieKey] = CinematicSensorState{Unknown00: 450, Revision: cinematicStartRevision, Unknown08: true, Source: nullSensorReference(), Team: -1}
			core.setCinematicLifecycle(movieKey, cinematicPlaying)
			core.Load.GoalPhase = 0
			core.Load.Goal = WorldLoadReference{Index: guardianShipCinematicBubble, Hash: EmptyDefinitionHash}
			core.Globals.ReferenceIndex = guardianShipCinematicBubble
			s.towerBubble.current = &bubbleReference{Index: guardianShipCinematicBubble, Ordinal: guardianShipCinematicBubble, Hash: EmptyDefinitionHash, Kind: 1}
			s.restorationSent = map[string]bool{"guardian-gameplay-current": true, "guardian-effect/ready": true, "guardian-effect/ship-ready": true, "guardian-effect/ship-cinematic": true}
			_, world := core.publicationGameplayClock()
			clock, err := newGameplayClock(world, 100)
			if err != nil {
				t.Fatal(err)
			}
			clock, err = clock.sample(400, true)
			if err != nil {
				t.Fatal(err)
			}
			core.commitGameplayClock(clock)
			s.towerBubble.restoreSensorClock(sensorClockState{Sequence: 500, Frame: 500, At: time.Now()})
			conn := &storyPartialWriteConn{}
			s.conn, s.cryptoReady, s.crypto = conn, true, newSessionCryptoFromPlaintext(sessionPlaintext())
			s.outbound = make(chan outboundBatch, 1)
			started := cinematicRequest(t, req, IncidentCinematicStarted, 1, core.Join.Identity.CharacterKey, movieKey)
			if _, err := s.guardianGeneratedInput(ctx, started); err != nil {
				t.Fatal(err)
			}
			retired := cinematicRequest(t, req, IncidentCinematicRetired, 2, core.Join.Identity.CharacterKey, movieKey)
			operation, stopWaiting := context.WithCancel(ctx)
			defer stopWaiting()
			done := make(chan error, 1)
			go func() { _, err := s.guardianGeneratedInput(operation, retired); done <- err }()
			pending := nextStoryBatch(t, ctx, s)
			if a.game.Snapshot().State["phase"] != "ship" || core.Guardian.completionPublished {
				t.Fatal("completion ran before retired movie write")
			}
			successfulCountdowns := 0
			var frozenTimer *initialSensorRecord
			observeCountdown := func(batch outboundBatch) bool {
				t.Helper()
				for _, row := range feedbackBatchRows(t, batch) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
					if len(stream.Records) != 1 || stream.Records[0].Key != missionCountdownKey {
						continue
					}
					record := stream.Records[0].initialSensorRecord
					timer, err := readActivityTimerRecord(record)
					if err != nil {
						t.Fatal(err)
					}
					if frozenTimer == nil {
						if timer.SampleTick != int32(sequence) || timer.MaxElapsedTicks != 0 || timer.RemainingTicks != 0 {
							t.Fatal("initial countdown did not sample its reserved publication", timer, sequence)
						}
						frozenTimer = &initialSensorRecord{Data: bytes.Clone(record.Data), Bits: record.Bits}
					} else if record.Bits != frozenTimer.Bits || !bytes.Equal(record.Data, frozenTimer.Data) {
						t.Fatal("retry changed the frozen countdown sample")
					}
					return true
				}
				return false
			}
			if scenario.countdown {
				if err := finishStoryBatch(s, pending); err != nil {
					t.Fatal(err)
				}
				pending = nextStoryBatch(t, ctx, s)
				if !observeCountdown(pending) {
					t.Fatal("retirement did not lead to countdown")
				}
				if scenario.results {
					if err := finishStoryBatch(s, pending); err != nil {
						t.Fatal(err)
					}
					successfulCountdowns++
					pending = nextStoryBatch(t, ctx, s)
				}
			}
			if scenario.late {
				stopWaiting()
				if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			} else {
				conn.fail = true
			}
			writeErr := finishStoryBatch(s, pending)
			if scenario.late {
				if writeErr != nil {
					t.Fatal(writeErr)
				}
				if scenario.countdown {
					successfulCountdowns++
				}
			} else {
				if !errors.Is(writeErr, io.ErrClosedPipe) || !errors.Is(waitStartupDelivery(t, ctx, done), io.ErrClosedPipe) {
					t.Fatal("expected partial writer failure", writeErr)
				}
			}
			expectedPhase := "ship"
			if scenario.results {
				expectedPhase = "postgame"
			}
			if !core.Guardian.completionPending || a.game.Snapshot().State["phase"] != expectedPhase {
				t.Fatal("failed/canceled continuation lost intent or dispatched prematurely")
			}
			if scenario.results && len(a.game.Snapshot().Pending) != 1 {
				t.Fatal("failed results lost or duplicated its durable outbox command", a.game.Snapshot())
			}
			if scenario.replacement {
				s.closed.Store(true)
				s, req = admitGeneratedMissionForTest(t, main, "outro-replacement", guardianActivity)
				if _, err := s.publishSelectedAccountCore(req); err != nil {
					t.Fatal(err)
				}
				core = s.selectedCore
				if s.guardian == nil || !s.guardian.shipGoalReady || !s.restorationSent["guardian-effect/ready"] {
					t.Fatal("replacement lost previously delivered ship/ready state")
				}
				conn = &storyPartialWriteConn{}
				s.conn, s.cryptoReady, s.crypto = conn, true, newSessionCryptoFromPlaintext(sessionPlaintext())
				s.outbound = make(chan outboundBatch, 1)
			} else {
				conn.fail = false
			}
			// Ordinary admitted traffic resumes the one-shot incident. It is
			// deliberately never sent again, even on the replacement manager.
			ack := NewSelectedAccountRequest(req.ServiceToken, SAMembershipAcknowledgement, []byte{0, 0, 0, 0}, 0)
			go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Payload: ack.Marshal()}) }()
			recoveredSequence := false
			finished := false
			for !finished {
				select {
				case batch := <-s.outbound:
					if scenario.results && scenario.replacement && batch.messages[0].missionPublication == core.StoryRecovery.receipt {
						for _, row := range feedbackBatchRows(t, batch) {
							if row.RowKind != SASensorAuthUpdate {
								continue
							}
							stream, _, _, _ := admissionStreamForTest(t, row.Body)
							for _, record := range stream.Records {
								if record.Key == sequenceKey {
									recoveredSequence = true
									if record.Bits != priorSequence.Bits || !bytes.Equal(record.Data, priorSequence.Data) {
										t.Fatal("recovery did not restore preceding resident sequence")
									}
								}
							}
						}
					}
					if observeCountdown(batch) {
						successfulCountdowns++
					}
					if err := finishStoryBatch(s, batch); err != nil {
						t.Fatal(err)
					}
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
					finished = true
				case <-ctx.Done():
					t.Fatal("outro continuation did not settle")
				}
			}
			if scenario.results && scenario.replacement && !recoveredSequence {
				t.Fatal("replacement skipped prior resident sequence baseline")
			}
			if successfulCountdowns != 1 || core.Guardian.completionPending || core.MissionPublishing || a.game.Snapshot().State["phase"] != "postgame" || len(a.game.Snapshot().Pending) != 0 || !s.restorationSent["guardian-effect/ship-results"] {
				t.Fatal("outro did not complete exactly once", successfulCountdowns, a.game.Snapshot())
			}
			if err := s.handleSelectedAccount(ctx, Plaintext{Payload: ack.Marshal()}); err != nil || len(s.outbound) != 0 {
				t.Fatal("ordinary repeated traffic replayed completion", err)
			}
		})
	}
}

func TestStoryRecoveryDoesNotRegisterUnknownGlobalsOrFormerLocals(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "resident-boundary")
	_, _ = main.resourceActivity.selectActivity(guardianActivity)
	s, req := admitGeneratedMissionForTest(t, main, "resident-primary", guardianActivity)
	if _, err := s.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	core := s.selectedCore
	if _, err := core.destinationSensorSnapshot(104, true); err != nil {
		t.Fatal(err)
	}
	core.VisitedScenes[104] = true
	scene, err := destinationPackageScene(core.Catalog, 104)
	if err != nil {
		t.Fatal(err)
	}
	global := StorySensorKey{0x3c2f5ed5, 5, 2}
	var local StorySensorKey
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if !definition.Global && core.VisitedSensors[key] {
			local = key
			break
		}
	}
	if local == (StorySensorKey{}) || !core.VisitedSensors[global] {
		t.Fatal("fixture lacks independently authored local/global registration")
	}
	delete(core.VisitedSensors, global)
	affected := map[StorySensorKey]missionSensorState{global: nil, local: nil}
	resident, err := core.registeredStoryGlobals(affected)
	if err != nil {
		t.Fatal(err)
	}
	core.StoryRecovery = &storyRecoveryBaseline{receipt: &missionPublicationReceipt{}, authority: affected, resident: resident, scene: 105}
	records := make(map[StorySensorKey]initialSensorRecord)
	if err := core.restoreStoryBaselineRecords(records); err != nil {
		t.Fatal(err)
	}
	if core.StoryRecovery.complete || len(records) != 0 {
		t.Fatal("recovery invented registration for unseen global or former local")
	}
}
