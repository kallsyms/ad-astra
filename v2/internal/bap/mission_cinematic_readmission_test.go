package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
)

// These requests exercise normal serving admission and successful whole writes.
// They are constructed lifecycle controls, not an original-input replay or a
// claim that native movie playback continues at the same frame after reconnect.
func cinematicReplacement(t *testing.T, previous *Session, join SelectedAccountRequest) *Session {
	t.Helper()
	replacement, _ := cinematicReplacementWithWrites(t, previous, join)
	return replacement
}

func cinematicReplacementWithWrites(t *testing.T, previous *Session, join SelectedAccountRequest) (*Session, []outboundBatch) {
	t.Helper()
	previous.closed.Store(true)
	replacement := &Session{id: previous.id + "/replacement", role: "activity", server: previous.server,
		authenticatedAccountID: previous.authenticatedAccountID, lifetime: previous.lifetime,
		outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{},
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), cryptoReady: true}
	replacement.server.Registry.register(replacement)
	t.Cleanup(func() {
		replacement.mu.Lock()
		defer replacement.mu.Unlock()
		replacement.stopSensorIdle()
		if replacement.selectedCore != nil {
			replacement.selectedCore.Publication.stop()
		}
	})
	if err := replacement.observeResourceJoin(t.Context(), join.Marshal()); err != nil {
		t.Fatal("repeated leased C03", err)
	}
	written := cinematicReadmissionRequest(t, replacement, join)
	if replacement.selectedCore == previous.selectedCore || !replacement.selectedCore.ResumedMission ||
		!replacement.selectedCore.Story.PlayerReadmission {
		t.Fatal("normal replacement did not retain its activity")
	}
	return replacement, written
}

func cinematicReadmissionCurrent(join SelectedAccountRequest, target WorldLoadReference) SelectedAccountRequest {
	var writer SchemaBitWriter
	writer.WriteBit(true)
	// Native Hangar frames457/473/510 have full-slice Ordinal17/Index17,
	// separately from F12 ContentOrdinal2. Keep those namespaces separate.
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: target.Index, Index: target.Index, Hash: target.Hash, Kind: 0,
	}}})
	return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
}

func prepareCinematicReadmission(t *testing.T, s *Session, join SelectedAccountRequest) []outboundBatch {
	t.Helper()
	written := cinematicReadmissionRequest(t, s, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	target := s.selectedCore.Load.Goal
	for _, request := range []SelectedAccountRequest{
		cinematicReadmissionCurrent(join, target),
		startupLoadRequest(join, 3, target),
		startupLoadRequest(join, 0, target),
	} {
		written = append(written, cinematicReadmissionRequest(t, s, request)...)
	}
	return written
}

func cinematicReadmissionRequest(t *testing.T, s *Session, request SelectedAccountRequest) []outboundBatch {
	t.Helper()
	written, err := runCinematicStoryRequest(t, s, request, false)
	if err != nil {
		t.Fatal(err)
	}
	flushed, err := runCinematicStoryOperation(t, s, func(ctx context.Context) error {
		return s.flushSelectedAccountPublication(ctx, s.selectedCore)
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	return append(written, flushed...)
}

func requireCinematicReadmissionAck(t *testing.T, s *Session, written []outboundBatch) {
	t.Helper()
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
				if record.Key != s.selectedCore.primaryPlayerSensorKey() {
					continue
				}
				player, err := parsePlayerSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				if player.Authority != nil && player.Authority.Core.Started() && player.Authority.Unknown44 == 1 && player.Sense == nil {
					return
				}
			}
		}
	}
	t.Fatal("replacement Started without a fresh actual F12 acknowledgement")
}

func TestMissionCinematicReadmissionThroughRepeatedC03(t *testing.T) {
	t.Parallel()
	for _, twoFilms := range []bool{false, true} {
		name := "single-film"
		if twoFilms {
			name = "two-film-successor"
		}
		t.Run(name, func(t *testing.T) {
			var previous *Session
			var join SelectedAccountRequest
			if twoFilms {
				previous, join = standaloneCinematicTrial(t, awokenSelection, awokenCatalog)
				entry := WorldLoadReference{Unknown00: 1, Index: awokenFirstSlice, Hash: EmptyDefinitionHash}
				advanceLaterMovieRequest(t, previous, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
				advanceLaterMovieRequest(t, previous, cinematicReadmissionCurrent(join, entry))
				advanceLaterMovieRequest(t, previous, startupPlayerRequest(t, join, 2, 1, true, false))
				advanceLaterMovieRequest(t, previous, startupLoadRequest(join, 3, entry))
				advanceLaterMovieRequest(t, previous, startupLoadRequest(join, 0, entry))
				advanceLaterMovieRequest(t, previous, startupPlayerRequest(t, join, 2, 2, true, true))
				first := previous.activity.cinematic
				if first == nil {
					t.Fatal("first Queen film did not start")
				}
				if !first.playing {
					admitLaterMovie(t, previous, join, entry)
				}
				advanceLaterMovieRequest(t, previous, cinematicRequest(t, join, IncidentCinematicRetired, 30, first.owner, first.key))
				second := previous.activity.cinematic
				if second == first || second.key != (StorySensorKey{awokenMovie, 6, 1}) {
					t.Fatal("first retirement did not request its distinct successor")
				}
				admitLaterMovie(t, previous, join, second.definition.Scene)
			} else {
				previous, join = hangarStakesTrial(t)
				admitHangarStakes(t, previous, join)
			}
			activity := previous.activity
			movie := activity.cinematic
			before, commandID := movie.movie, movie.commandID
			for replacementIndex := 0; replacementIndex < 2; replacementIndex++ {
				oldCore := previous.selectedCore
				replacement := cinematicReplacement(t, previous, join)
				prepareCinematicReadmission(t, replacement, join)
				ordinal := replacement.selectedCore.Load.Goal.Index >> 3
				advanceLaterMovieRequest(t, replacement, startupPlayerRequest(t, join, ordinal, 200, true, false))
				if replacement.selectedCore.Story.Started || movie.core != oldCore {
					t.Fatal("Ready-only inherited active movie feedback")
				}
				written := cinematicReadmissionRequest(t, replacement, startupPlayerRequest(t, join, ordinal, 201, true, true))
				t.Logf("checking actual F12 Started acknowledgement for replacement %d", replacementIndex+1)
				requireCinematicReadmissionAck(t, replacement, written)
				advanceLaterMovieRequest(t, replacement, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
				if movie.core != replacement.selectedCore || activity.cinematic != movie || movie.commandID != commandID ||
					!reflect.DeepEqual(movie.movie, before) || movie.completed {
					t.Fatal("replacement failed to retain exactly one active movie")
				}
				previous = replacement
			}
			for _, request := range []SelectedAccountRequest{
				cinematicRequest(t, join, IncidentCinematicRetired, 40, movie.owner+1, movie.key),
				cinematicRequest(t, join, IncidentCinematicRetired, 40, movie.owner, StorySensorKey{movie.key.Key, 6, movie.key.Index + 1}),
			} {
				advanceLaterMovieRequest(t, previous, request)
				if movie.completed {
					t.Fatal("foreign feedback completed retained movie")
				}
			}
			retired := cinematicRequest(t, join, IncidentCinematicRetired, 41, movie.owner, movie.key)
			advanceLaterMovieRequest(t, previous, retired)
			advanceLaterMovieRequest(t, previous, retired)
			if !movie.completed || activity.game.Snapshot().State["phase"] != "postgame" {
				t.Fatal("readmitted movie did not reach its once-only terminal policy")
			}
		})
	}
}

func TestMissionCinematicReadmissionFailedWriterRetries(t *testing.T) {
	t.Parallel()
	previous, join := hangarStakesTrial(t)
	admitHangarStakes(t, previous, join)
	movie, oldCore := previous.activity.cinematic, previous.selectedCore
	replacement := cinematicReplacement(t, previous, join)
	prepareCinematicReadmission(t, replacement, join)
	advanceLaterMovieRequest(t, replacement, startupPlayerRequest(t, join, 2, 200, true, false))
	failed, err := runCinematicStoryRequest(t, replacement, startupPlayerRequest(t, join, 2, 201, true, true), true)
	if !errors.Is(err, io.ErrClosedPipe) || len(failed) == 0 || replacement.selectedCore.Story.Started || movie.core != oldCore {
		t.Fatal("failed readmission advanced retained movie ownership", err)
	}
	ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
	retried := cinematicReadmissionRequest(t, replacement, ordinary)
	if len(retried) == 0 || len(failed[0].messages) != len(retried[0].messages) {
		t.Fatal("ordinary input lost frozen readmission acknowledgement")
	}
	for index, message := range failed[0].messages {
		if !bytes.Equal(message.payload, retried[0].messages[index].payload) || message.context != retried[0].messages[index].context {
			t.Fatal("readmission retry changed frozen bytes or context")
		}
	}
	requireCinematicReadmissionAck(t, replacement, retried)
	advanceLaterMovieRequest(t, replacement, ordinary)
	if !replacement.selectedCore.Story.Started || movie.core != replacement.selectedCore || movie.completed {
		t.Fatal("successful retry did not recover retained movie")
	}
}

func TestMissionCinematicReadmissionRejectsUnqualifiedState(t *testing.T) {
	t.Parallel()
	for _, defect := range []string{"foreign-current", "foreign-player-ordinal", "mismatched-retained-movie"} {
		t.Run(defect, func(t *testing.T) {
			previous, join := hangarStakesTrial(t)
			admitHangarStakes(t, previous, join)
			activity, oldCore := previous.activity, previous.selectedCore
			movie := activity.cinematic
			if defect == "mismatched-retained-movie" {
				wrong := movie.movie
				wrong.Revision = cinematicInitialRevision
				// Deliberately publish a different typed authority through the
				// real writer. Desired movie identity alone must not qualify it.
				if _, err := runCinematicStoryOperation(t, previous, func(ctx context.Context) error {
					activity.mu.Lock()
					defer activity.mu.Unlock()
					return activity.projectStoryCommands(ctx, "test/mismatched-movie", []storySensorCommand{{
						Role: 1, Registry: movie.definition.Registry, Name: movie.definition.SensorName, Family: 6, State: wrong,
					}})
				}, false); err != nil {
					t.Fatal(err)
				}
			}
			replacement := cinematicReplacement(t, previous, join)
			prepareCinematicReadmission(t, replacement, join)
			if defect == "foreign-current" {
				advanceLaterMovieRequest(t, replacement, cinematicReadmissionCurrent(join, WorldLoadReference{
					Unknown00: 1, Index: 16, Hash: EmptyDefinitionHash,
				}))
			}
			ordinal := int32(2)
			if defect == "foreign-player-ordinal" {
				ordinal = 3
			}
			advanceLaterMovieRequest(t, replacement, startupPlayerRequest(t, join, ordinal, 201, true, true))
			advanceLaterMovieRequest(t, replacement, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
			advanceLaterMovieRequest(t, replacement, cinematicRequest(t, join, IncidentCinematicRetired, 40, movie.owner, movie.key))
			if movie.core != oldCore || movie.completed || activity.game.Snapshot().State["filmRetired"] != false {
				t.Fatal("unqualified replacement inherited feedback ownership")
			}
			if defect != "mismatched-retained-movie" && replacement.selectedCore.Story.Started {
				t.Fatal("foreign native readiness acknowledged the player")
			}
		})
	}
}

func TestMissionCinematicReadmissionAfterRetirementDoesNotReplay(t *testing.T) {
	t.Parallel()
	previous, join := hangarStakesTrial(t)
	admitHangarStakes(t, previous, join)
	activity := previous.activity
	movie := activity.cinematic
	advanceLaterMovieRequest(t, previous, cinematicRequest(t, join, IncidentCinematicRetired, 30, movie.owner, movie.key))
	before, commandID := movie.movie, movie.commandID
	replacement := cinematicReplacement(t, previous, join)
	prepareCinematicReadmission(t, replacement, join)
	advanceLaterMovieRequest(t, replacement, startupPlayerRequest(t, join, 2, 200, true, false))
	written := cinematicReadmissionRequest(t, replacement, startupPlayerRequest(t, join, 2, 201, true, true))
	requireCinematicReadmissionAck(t, replacement, written)
	advanceLaterMovieRequest(t, replacement, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	retained, ok := coreMissionCinematic(replacement.selectedCore, movie.key)
	if !replacement.selectedCore.Story.Started || !movie.completed || activity.cinematic != movie || movie.commandID != commandID ||
		!ok || !reflect.DeepEqual(retained, before) || activity.game.Snapshot().State["phase"] != "postgame" {
		t.Fatal("completed replacement replayed or lost the retired film")
	}
}

func TestMissionCinematicReadmissionPendingAckSurvivesReplacement(t *testing.T) {
	t.Parallel()
	initial, join := hangarStakesTrial(t)
	admitHangarStakes(t, initial, join)
	activity, movie := initial.activity, initial.activity.cinematic
	first := cinematicReplacement(t, initial, join)
	prepareCinematicReadmission(t, first, join)
	advanceLaterMovieRequest(t, first, startupPlayerRequest(t, join, 2, 200, true, false))
	failed, err := runCinematicStoryRequest(t, first, startupPlayerRequest(t, join, 2, 201, true, true), true)
	if !errors.Is(err, io.ErrClosedPipe) || len(failed) == 0 || first.selectedCore.Story.Started {
		t.Fatal("failed first readmission unexpectedly completed", err)
	}
	oldID := "admission.player-started/" + first.selectedCore.playerAdmissionID
	plan := activity.storyPending[oldID]
	if plan == nil || activity.storyApplied[oldID] {
		t.Fatal("failed acknowledgement lost its frozen delivery plan")
	}
	second, recoveredWrites := cinematicReplacementWithWrites(t, first, join)
	// C03 can precede the replacement's constructor publication. Normal
	// heartbeat/Current/load traffic must deliver that baseline and the old
	// plan without requiring the new manager's player readiness first.
	recoveredWrites = append(recoveredWrites, prepareCinematicReadmission(t, second, join)...)
	if activity.storyPending[oldID] != nil || !activity.storyApplied[oldID] || len(recoveredWrites) == 0 ||
		len(plan.batches) == 0 || !plan.batches[0].receipt.written.Load() || plan.batches[0].receipt.core != second.selectedCore {
		t.Fatal("normal C03 did not rehome and deliver the existing frozen plan")
	}
	requireCinematicReadmissionAck(t, second, recoveredWrites)
	if second.selectedCore.Story.Started || second.selectedCore.playerAdmissionID != "" || movie.core != initial.selectedCore {
		t.Fatal("replayed old receipt invented fresh native readmission")
	}
	advanceLaterMovieRequest(t, second, startupPlayerRequest(t, join, 2, 200, true, false))
	written := cinematicReadmissionRequest(t, second, startupPlayerRequest(t, join, 2, 201, true, true))
	requireCinematicReadmissionAck(t, second, written)
	advanceLaterMovieRequest(t, second, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	if !second.selectedCore.Story.Started || second.selectedCore.playerAdmissionID == first.selectedCore.playerAdmissionID ||
		movie.core != second.selectedCore || movie.completed {
		t.Fatal("new manager failed its distinct received-readiness acknowledgement")
	}
	advanceLaterMovieRequest(t, second, cinematicRequest(t, join, IncidentCinematicRetired, 40, movie.owner, movie.key))
	if !movie.completed || activity.game.Snapshot().State["phase"] != "postgame" {
		t.Fatal("rehomed pending admission could not finish its retained movie")
	}
}
