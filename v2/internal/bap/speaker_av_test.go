package bap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"
)

// Speaker's dialogue and score belong to the single installed film. This
// batch decoder also identifies the deliberately failed activation boundary;
// only successful retry batches are counted as observed publications below.
func speakerAVMovies(t *testing.T, batches []outboundBatch) []CinematicSensorState {
	t.Helper()
	var movies []CinematicSensorState
	for _, batch := range batches {
		for _, row := range feedbackBatchRows(t, batch) {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range stream.Records {
				if record.Key.Variant == 1 || record.Key.Variant == 2 || record.Key.Variant == 5 || record.Key.Variant == 11 || record.Key.Variant == 40 {
					t.Fatal("film-only Speaker emitted a separate population or audio owner", record.Key)
				}
				if record.Key != (StorySensorKey{speakerMovie, 6, 0}) || record.Bits <= 2 {
					continue
				}
				movie, err := readCinematicSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				movies = append(movies, movie)
			}
		}
	}
	return movies
}

// Stop immediately before the final movie-manager Started report. The entry
// slice8 and film slice1 each need their own ordinary load/player admission.
func speakerAVReadyMovie(t *testing.T) (*Session, SelectedAccountRequest) {
	t.Helper()
	s, join := standaloneCinematicTrial(t, speakerSelection, speakerCatalog)
	entry := WorldLoadReference{Unknown00: 1, Index: speakerEntry, Hash: EmptyDefinitionHash}
	for _, request := range []SelectedAccountRequest{
		NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0),
		movieCurrentRequest(join, entry.Index, entry.Hash),
		startupPlayerRequest(t, join, 1, 1, true, false),
		startupLoadRequest(join, 3, entry), startupLoadRequest(join, 0, entry),
		startupPlayerRequest(t, join, 1, 2, true, true),
	} {
		advanceLaterMovieRequest(t, s, request)
	}
	state := s.activity.cinematic
	if state == nil || state.playing || state.definition.Scene.Index != 1 {
		t.Fatal("entry admission bypassed the distinct film manager")
	}
	target := state.definition.Scene
	for _, request := range []SelectedAccountRequest{
		movieCurrentRequest(join, target.Index, target.Hash),
		startupPlayerRequest(t, join, 0, 1, true, false),
		startupLoadRequest(join, 3, target), startupLoadRequest(join, 0, target),
	} {
		advanceLaterMovieRequest(t, s, request)
	}
	if state.playing || s.selectedCore.ActivityEvents.written["native-activity-result/speaker"] {
		t.Fatal("Ready-only film manager started or credited Speaker")
	}
	return s, join
}

// Fail the particular result or Playing publication after admitting earlier
// output normally. A blanket writer failure could stop before that boundary.
func speakerAVFailBoundary(t *testing.T, s *Session, request SelectedAccountRequest, boundary string) outboundBatch {
	t.Helper()
	ctx, cancel := context.WithTimeout(s.lifetime, 10*time.Second)
	defer cancel()
	s.conn, s.cryptoReady, s.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}) }()
	for {
		select {
		case batch := <-s.outbound:
			match := false
			for _, row := range feedbackBatchRows(t, batch) {
				if boundary == "result" && row.RowKind == SAIncident {
					incident, err := DecodeStoryIncident(row.Body)
					match = err == nil && len(incident.Events) == 4 && incident.Events[0] == incidentActivityResult
				}
			}
			if boundary == "activation" {
				for _, movie := range speakerAVMovies(t, []outboundBatch{batch}) {
					match = match || movie.Revision == cinematicStartRevision
				}
			}
			if match {
				if s.activity.cinematic.playing {
					t.Fatal("prepared publication was already credited as film playback")
				}
				batch.done <- io.ErrClosedPipe
				if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("selected boundary did not retain its failed delivery", err)
				}
				return batch
			}
			err := s.writeMessages(batch.messages)
			if batch.done != nil {
				batch.done <- err
			}
		case err := <-done:
			t.Fatal("operation finished before selected publication", boundary, err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func TestSpeakerAVActualWriterFrozenResultAndActivation(t *testing.T) {
	for _, boundary := range []string{"result", "activation"} {
		t.Run(boundary, func(t *testing.T) {
			s, join := speakerAVReadyMovie(t)
			main := s.associatedMain()
			account, character, err := main.accountProjectionState(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			const questKey = "60000019f99998c0"
			grantKnownBAPQuest(t, main.server.Store, account, character, 0x98c0, questKey)
			failed := speakerAVFailBoundary(t, s, startupPlayerRequest(t, join, 0, 2, true, true), boundary)
			written := s.selectedCore.ActivityEvents.written["native-activity-result/speaker"]
			if written != (boundary == "activation") {
				t.Fatal("result did not commit strictly before film activation", boundary, written)
			}
			claims, err := main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
			wantClaims := 0
			if written {
				wantClaims = 1
			}
			if err != nil || len(claims) != wantClaims {
				t.Fatal("owned quest decision escaped the actual result whole write", claims, err)
			}
			ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
			retried, err := runCinematicStoryRequest(t, s, ordinary, false)
			if err != nil || len(retried) == 0 || !s.activity.cinematic.playing {
				t.Fatal("ordinary input did not complete the retained film intent", err)
			}
			for i, message := range failed.messages {
				if len(retried[0].messages) != len(failed.messages) || !bytes.Equal(message.payload, retried[0].messages[i].payload) || message.context != retried[0].messages[i].context {
					t.Fatal("whole-write retry changed frozen bytes or context")
				}
			}
			movies := speakerAVMovies(t, retried)
			playing := 0
			for _, movie := range movies {
				if movie.Revision == cinematicStartRevision {
					playing++
				}
			}
			if playing != 1 || !s.selectedCore.ActivityEvents.written["native-activity-result/speaker"] {
				t.Fatal("actual writer omitted or repeated the single film activation", movies)
			}
			claims, err = main.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
			if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != questKey {
				t.Fatal("retry lost or repeated the original owned quest decision", claims, err)
			}
			body, _ := json.Marshal(map[string]any{"boundary": boundary, "playing_publications": playing, "result_written": true, "f5_f11_population_outputs": 0, "frozen_retry": true})
			t.Log("SPEAKER_AV_WRITER " + string(body))
		})
	}
}
