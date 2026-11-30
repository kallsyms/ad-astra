package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestStoryStartupCombinedAndSeparateFeedback(t *testing.T) {
	t.Parallel()
	for _, selection := range []DirectorSelection{darkWithinActivity, cosmodromePatrolActivity, moonPatrolActivity, venusPatrolActivity, marsPatrolActivity, reefActivity, crotasEndActivity, crotasEndHardActivity} {
		kind := activityDefinitions[selection].Kind
		for _, separate := range []bool{false, true} {
			name := "combined"
			if separate {
				name = "separate"
			}
			t.Run(kind+"/"+name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, "story-handshake-"+name)
				_, _ = main.resourceActivity.selectActivity(selection)
				a := &activityInstance{kind: kind, id: "story-handshake-" + name}
				definition, scripted := game.BuiltinDefinition(kind)
				if scripted {
					runtime, err := game.OpenDefinition(ctx, a.id, "test-owner", definition, nil)
					if err != nil {
						t.Fatal(err)
					}
					a.game = runtime
					if err := runtime.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
						t.Fatal(err)
					}
				}
				main.activity = a
				s, req := admitGeneratedMissionForTest(t, main, "primary", selection)
				if err := s.attachGeneratedMission(a.kind); err != nil {
					t.Fatal(err)
				}
				if _, err := s.publishSelectedAccountCore(req); err != nil {
					t.Fatal(err)
				}
				// The preceding admission owns the authored initial scene. Feedback
				// below supplies only readiness, not a guessed scene transition.
				s.towerBubble.current = &bubbleReference{Index: s.selectedCore.Definition.InitialInsertion}
				lifetimeKey := s.selectedCore.lifetimeSensorKey()
				playerKey := s.selectedCore.primaryPlayerSensorKey()
				baseline, err := s.selectedCore.storyBaselineAuthorities()
				if err != nil {
					t.Fatal(err)
				}
				priorLifetime, ok := baseline[lifetimeKey].(ActivityLifetimeState)
				if !ok {
					t.Fatal("admission lacks typed lifetime")
				}
				priorLifetime.Unknown4C4 = 713
				s.selectedCore.MissionAuthority[lifetimeKey] = priorLifetime
				s.conn, s.cryptoReady = &storyPartialWriteConn{}, true
				s.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
				s.outbound = make(chan outboundBatch, 8)
				var mu sync.Mutex
				var batches []outboundBatch
				writerDone := make(chan struct{})
				go func() {
					defer close(writerDone)
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-s.outbound:
							err := s.writeMessages(batch.messages)
							mu.Lock()
							batches = append(batches, batch)
							mu.Unlock()
							if batch.done != nil {
								batch.done <- err
							}
						}
					}
				}()
				t.Cleanup(func() {
					cancel()
					select {
					case <-writerDone:
					case <-time.After(5 * time.Second):
						t.Error("story startup writer did not stop")
					}
				})
				if separate {
					feedback := startupPlayerSensorRequest(t, req, playerKey, s.selectedCore.Definition.InitialInsertion>>3, 1, true, false)
					if err := s.handleGeneratedStory(ctx, feedback); err != nil {
						t.Fatal(err)
					}
				}
				feedback := startupPlayerSensorRequest(t, req, playerKey, s.selectedCore.Definition.InitialInsertion>>3, 2, true, true)
				if err := s.handleGeneratedStory(ctx, feedback); err != nil {
					t.Fatal(err)
				}
				mu.Lock()
				written := append([]outboundBatch(nil), batches...)
				mu.Unlock()
				var phases []ActivityLifetimePhase
				for _, batch := range written {
					for _, row := range feedbackBatchRows(t, batch) {
						if row.RowKind != SASensorAuthUpdate {
							continue
						}
						parsed, err := parseSensorInitializationRecords(row.Body)
						if err != nil {
							t.Fatal(err)
						}
						for _, record := range parsed.Records {
							if record.Key == lifetimeKey {
								life, err := readActivityLifetimeRecord(record.initialSensorRecord)
								if err != nil {
									t.Fatal(err)
								}
								if life.Unknown4C4 != priorLifetime.Unknown4C4 {
									t.Fatal("startup command replaced the admitted lifetime scalar")
								}
								phases = append(phases, life.Phase)
							}
						}
					}
				}
				want := []ActivityLifetimePhase{ActivityLifetimePlaying}
				if separate {
					want = append([]ActivityLifetimePhase{ActivityLifetimeReady}, want...)
				}
				if !scripted {
					want = nil // Open-world readiness preserves its admitted lifetime.
				}
				if !reflect.DeepEqual(phases, want) || !s.selectedCore.Story.Ready || !s.selectedCore.Story.Started {
					t.Fatalf("startup feedback published phases %v, want %v", phases, want)
				}
				if clock, _ := s.selectedCore.publicationGameplayClock(); s.selectedCore.Definition.GameplayClockInitiallyPaused && !clock.started {
					t.Fatal("successful scripted Playing publication did not start clock")
				}
				if !scripted {
					player, ok := s.selectedCore.MissionAuthority[playerKey].(missionPlayerState)
					if !ok || player.Unknown44 != 1 || player.CharacterKey != s.selectedCore.PlayerCharacterKey {
						t.Fatal("patrol startup did not publish the admitted player's start handshake")
					}
				}
			})
		}
	}
}

func TestStoryStartupClockFollowsPrimaryWriteReceipt(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "story-startup-receipt")
	_, _ = main.resourceActivity.selectActivity(warmindActivity)
	a := &activityInstance{kind: "warmind", id: "story-startup-receipt"}
	main.activity = a
	primary, join := admitGeneratedMissionForTest(t, main, "primary", warmindActivity)
	if err := primary.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := primary.publishSelectedAccountCore(join); err != nil {
		t.Fatal(err)
	}
	primary.outbound = make(chan outboundBatch, 1)
	primaryConn := &storyPartialWriteConn{fail: true}
	primary.conn, primary.cryptoReady = primaryConn, true
	primary.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	auxiliary := &Session{selectedCore: &selectedAccountCore{Catalog: "warmind", Role: SelectedAccountCurrentWorldStream}, selectedCoreOwned: true,
		activity: a, restorationSocket: 2, outbound: make(chan outboundBatch, 1), conn: &storyPartialWriteConn{fail: true}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	a.sockets[1] = auxiliary
	commands, err := storyEffectCommands("activity.player-ready/warmind")
	if err != nil {
		t.Fatal(err)
	}
	// A legitimate authored token update is folded into the roster stage.
	commands[1].PlayerTokens = resourcePointer([]uint32{123, 456})
	var firstSequence storySensorCommand
	for _, command := range commands {
		if _, sequence := command.State.(SequenceSensorState); sequence {
			if firstSequence.Name == "" {
				firstSequence = command
			}
			key, err := command.sensorKey(a.kind)
			if err != nil {
				t.Fatal(err)
			}
			primary.selectedCore.MissionAuthority[key] = publicWorldStoppedSequence()
		}
	}
	later := commands[2]
	later.Role = 2
	commands = append(commands, later)
	if firstSequence.Name == "" {
		t.Fatal("startup has no authored sequence")
	}
	update := firstSequence
	updatedState := update.State.(SequenceSensorState)
	updatedState.Arguments = []uint32{17}
	update.State = updatedState
	restart := update
	restart.Restart = true
	commands = append(commands, update, restart)
	updatedKey, err := update.sensorKey(a.kind)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	run := func() { done <- a.projectStoryCommands(ctx, "startup", commands) }
	go run()
	first := nextStoryBatch(t, ctx, primary)
	rows := feedbackBatchRows(t, first)
	if len(rows) < 2 {
		t.Fatal("startup and following authored controller stages were collapsed")
	}
	parsed, err := parseSensorInitializationRecords(rows[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	var playerCount int
	for _, record := range parsed.Records {
		if record.Key.Variant != 12 {
			continue
		}
		playerCount++
		player, err := parsePlayerSensorRecord(record.initialSensorRecord)
		if err != nil || player.Authority == nil || player.Sense != nil || !player.Reset || player.Authority.Unknown44 != 1 {
			t.Fatal("startup roster lost authority-only handshake", err)
		}
		if player.Authority.CharacterKey == primary.selectedCore.Join.Identity.CharacterKey && !reflect.DeepEqual(player.Authority.ObjectTokens, []uint32{123, 456}) {
			t.Fatal("authored player tokens were discarded by roster initialization")
		}
	}
	scene, err := destinationPackageScene(primary.selectedCore.Catalog, primary.selectedCore.Definition.InitialInsertion)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil || playerCount != layout.PlayerSlots {
		t.Fatal("startup did not publish its configured roster", playerCount, err)
	}
	for _, row := range rows[1:] {
		following, _, sequence, _ := admissionStreamForTest(t, row.Body)
		var activated, clockCompanion bool
		for _, record := range following.Records {
			if record.Key.Variant == 12 {
				t.Fatal("authored player command was published twice")
			}
			if record.Key.Variant == 5 {
				activated = true
				reader := newBubbleReader(record.Data)
				reader.bit()
				if !reader.bit() {
					t.Fatal("sequence authority absent")
				}
				start := int32(uint32(reader.u(32)) ^ 0x80000000)
				retained := a.storyPending["startup"].batches[0].after[record.Key].(SequenceSensorState)
				if reader.err != nil || start != int32(sequence-1) || retained.StartTick != start {
					t.Fatal("activation wire/retained state did not share the final world sample")
				}
			}
			if record.Key == activityScoreboardKey {
				board, _, err := parseActivityScoreboard(record.initialSensorRecord)
				if err != nil || board.ClockReference == nil {
					t.Fatal("stage lacks sampled gameplay clock", err)
				}
				clockCompanion = true
			}
		}
		if activated && !clockCompanion {
			t.Fatal("sequence application lost its gameplay clock companion")
		}
	}
	if err := finishStoryBatch(primary, first); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if clock, _ := primary.selectedCore.publicationGameplayClock(); clock.started {
		t.Fatal("failed primary write started gameplay clock")
	}
	primaryConn.fail = false
	go run()
	retry := nextStoryBatch(t, ctx, primary)
	for index, row := range feedbackBatchRows(t, retry) {
		if row.Context != rows[index].Context || !bytes.Equal(row.Body, rows[index].Body) {
			t.Fatal("same-admission retry resampled a frozen startup stage")
		}
	}
	if err := finishStoryBatch(primary, retry); err != nil {
		t.Fatal(err)
	}
	failedLater := nextStoryBatch(t, ctx, auxiliary)
	if err := finishStoryBatch(auxiliary, failedLater); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	clock, _ := primary.selectedCore.publicationGameplayClock()
	_, _, playingSequence, _ := admissionStreamForTest(t, rows[0].Body)
	if !clock.started || clock.origin != playingSequence || a.storyApplied["startup"] {
		t.Fatal("later role failure lost successful primary clock or completed the plan")
	}
	auxiliary.conn.(*storyPartialWriteConn).fail = false
	go run()
	if err := finishStoryBatch(auxiliary, nextStoryBatch(t, ctx, auxiliary)); err != nil {
		t.Fatal(err)
	}
	final := nextStoryBatch(t, ctx, primary)
	finalRows := feedbackBatchRows(t, final)
	if len(finalRows) != 2 {
		t.Fatal("repeated sequence lost its intermediate argument/restart stage")
	}
	previousStart := a.storyPending["startup"].batches[0].after[updatedKey].(SequenceSensorState).StartTick
	var finalStart int32
	for index, row := range finalRows {
		stream, _, header, _ := admissionStreamForTest(t, row.Body)
		found := false
		for _, record := range stream.Records {
			if record.Key != updatedKey {
				continue
			}
			reader := newBubbleReader(record.Data)
			reader.u(2)
			start := int32(uint32(reader.u(32)) ^ 0x80000000)
			if reader.err != nil || (index == 0 && start != previousStart) || (index == 1 && (start != int32(header-1) || start <= previousStart)) {
				t.Fatal("argument update restarted playback or explicit restart retained its old sample")
			}
			finalStart, found = start, true
		}
		if !found {
			t.Fatal("sequence missing from intermediate stage")
		}
	}
	if err := finishStoryBatch(primary, final); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if len(primary.outbound) != 0 {
		t.Fatal("later role retry replayed successful startup")
	}
	if retained := primary.selectedCore.MissionAuthority[updatedKey].(SequenceSensorState); retained.StartTick != finalStart || !reflect.DeepEqual(retained.Arguments, []uint32{17}) {
		t.Fatal("final retained sequence reverted to an earlier preparation sample")
	}
	retained, _ := primary.selectedCore.publicationGameplayClock()
	if !retained.sameWorld(clock) || retained.ticks != finalStart+1-int32(clock.origin) {
		t.Fatal("later primary receipt lost the original clock or final sample")
	}
}
