package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

// This isolates the two-film script handoff, rather than repeating the generic
// single-movie result/retirement tests. Earlier writes succeed; only the second
// scene's actual global/load burst fails.
func TestAwokenAVFrozenSecondFilmHandoffActualWriter(t *testing.T) {
	s, join := standaloneCinematicTrial(t, awokenSelection, awokenCatalog)
	entry := WorldLoadReference{Unknown00: 1, Index: awokenFirstSlice, Hash: EmptyDefinitionHash}
	for _, request := range []SelectedAccountRequest{
		NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0),
		movieCurrentRequest(join, entry.Index, entry.Hash),
		startupPlayerRequest(t, join, 2, 1, true, false),
		startupLoadRequest(join, 3, entry), startupLoadRequest(join, 0, entry),
		startupPlayerRequest(t, join, 2, 2, true, true),
	} {
		advanceLaterMovieRequest(t, s, request)
	}
	first := s.activity.cinematic
	if first == nil {
		t.Fatal("ordinary admission omitted the first declared film")
	}
	if !first.playing {
		admitLaterMovie(t, s, join, entry)
	}
	before := s.selectedCore.Load
	request := cinematicRequest(t, join, IncidentCinematicRetired, 30, first.owner, first.key)
	ctx, cancel := context.WithTimeout(s.lifetime, 10*time.Second)
	defer cancel()
	s.conn, s.cryptoReady, s.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}) }()
	var failed outboundBatch
	for len(failed.messages) == 0 {
		select {
		case batch := <-s.outbound:
			secondLoad := false
			for _, row := range feedbackBatchRows(t, batch) {
				if row.RowKind != SAGlobalActivityState {
					continue
				}
				globals, err := ParseGlobalActivityState(row.Body)
				if err != nil {
					t.Fatal(err)
				}
				secondLoad = globals.ReferenceIndex == awokenSecondSlice
			}
			if secondLoad {
				failed = batch
				batch.done <- io.ErrClosedPipe
			} else {
				err := s.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		case err := <-done:
			t.Fatal("first retirement produced no second-scene write", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("second-scene whole write did not retain its failure", err)
	}
	second := s.activity.cinematic
	if !first.completed || second == nil || second == first || second.key != (StorySensorKey{awokenMovie, 6, 1}) ||
		second.playing || s.selectedCore.Load != before || s.activity.game.Snapshot().State["firstRetired"] != true ||
		s.selectedCore.ActivityEvents.written["native-activity-result/second"] {
		t.Fatal("failed handoff lost the first retirement or committed the second movie/load")
	}
	ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
	retried, err := runCinematicStoryRequest(t, s, ordinary, false)
	if err != nil || len(retried) == 0 || len(retried[0].messages) != len(failed.messages) {
		t.Fatal("ordinary traffic lost the retained second-scene load", err)
	}
	for i, message := range failed.messages {
		if !bytes.Equal(message.payload, retried[0].messages[i].payload) || message.context != retried[0].messages[i].context {
			t.Fatal("second-scene retry changed frozen bytes or context")
		}
	}
	if s.selectedCore.Load.Goal.Index != awokenSecondSlice || second.playing {
		t.Fatal("successful load publication invented second-film readiness")
	}
	advanceLaterMovieRequest(t, s, startupPlayerRequest(t, join, 2, 3, true, true))
	if second.playing {
		t.Fatal("old film manager admitted the second film")
	}
	target := second.definition.Scene
	for _, request := range []SelectedAccountRequest{
		movieCurrentRequest(join, target.Index, target.Hash),
		startupPlayerRequest(t, join, 0, 1, true, false),
		startupLoadRequest(join, 3, target), startupLoadRequest(join, 0, target),
	} {
		advanceLaterMovieRequest(t, s, request)
	}
	if second.playing {
		t.Fatal("Ready-only second-film manager started playback")
	}
	written, err := runCinematicStoryRequest(t, s, startupPlayerRequest(t, join, 0, 2, true, true), false)
	if err != nil || !second.playing {
		t.Fatal("fresh admitted second-film manager did not start", err)
	}
	playing := 0
	for _, batch := range written {
		for _, row := range feedbackBatchRows(t, batch) {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range stream.Records {
				if record.Key != (StorySensorKey{awokenMovie, 6, 1}) || record.Bits <= 2 {
					continue
				}
				movie, err := readCinematicSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				if movie.Revision == cinematicStartRevision {
					playing++
				}
			}
		}
	}
	if playing != 1 || s.selectedCore.ActivityEvents.written["native-activity-result/second"] {
		t.Fatal("actual handoff omitted/repeated the second film or credited early", playing)
	}
	advanceLaterMovieRequest(t, s, cinematicRequest(t, join, IncidentCinematicRetired, 31, second.owner, second.key))
	if !second.completed || s.activity.game.Snapshot().State["phase"] != "postgame" ||
		!s.selectedCore.ActivityEvents.written["native-activity-result/second"] {
		t.Fatal("failed-load continuation did not finish both films before its result")
	}
	t.Logf("AWOKEN_AV_HANDOFF first_retirement_retained=true frozen_load_retry=true independent_second_admission=true actual_second_playing=%d result_after_second_retirement=true", playing)
}
