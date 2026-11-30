package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func TestLairGlobalRegistrationSurvivesAdmissionFailureAndLocalTravel(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"retry", "replacement"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, "lair-globals")
				_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
				main.activity = &activityInstance{kind: "devils-lair", id: "lair-globals"}
				s, join := admitGeneratedMissionForTest(t, main, "primary", devilsLairActivity)
				if err := s.attachGeneratedMission("devils-lair"); err != nil {
					t.Fatal(err)
				}
				s.conn = &storyPartialWriteConn{fail: true}
				s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
				// Investment preparation already completed; this trial owns the world stream.
				main.resourceActivity.prepare(s.resourceJoinGeneration, s.resourceJoin.ServiceToken)
				core := s.selectedCore
				defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
				s.outbound = make(chan outboundBatch, 8)
				heartbeat := NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0)
				var lastReceipt *selectedAccountPublicationReceipt
				var beforeWrite func()
				attempt := func(fail bool) []SelectedAccountResponse {
					t.Helper()
					s.conn = &storyPartialWriteConn{fail: fail}
					done := make(chan error, 1)
					go func() { _, err := s.handleSelectedAccountCore(ctx, heartbeat); done <- err }()
					batch := nextStoryBatch(t, ctx, s)
					lastReceipt = batch.messages[len(batch.messages)-1].selectedPublication
					rows := feedbackBatchRows(t, batch)
					if beforeWrite != nil {
						beforeWrite()
					}
					err := finishStoryBatch(s, batch)
					if fail && !errors.Is(err, io.ErrClosedPipe) || !fail && err != nil {
						t.Fatal(err)
					}
					if err := <-done; fail && !errors.Is(err, io.ErrClosedPipe) || !fail && err != nil {
						t.Fatal(err)
					}
					return rows
				}
				first := attempt(true)
				oldReceipt := lastReceipt
				assertLairActivityGlobals(t, first, -1, SequenceStoppedMarker)
				if core.Publication.loadBaseline == nil {
					t.Fatal("failed initial write consumed its baseline")
				}
				if mode == "replacement" {
					old := s
					old.closed.Store(true)
					s, join = admitGeneratedMissionForTest(t, main, "replacement", devilsLairActivity, 5678)
					core = s.selectedCore
					s.outbound = make(chan outboundBatch, 8)
					s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
					heartbeat.ServiceToken = join.ServiceToken
					main.resourceActivity.prepare(s.resourceJoinGeneration, s.resourceJoin.ServiceToken)
					beforeWrite = func() {
						baseline := core.Publication.loadBaseline
						if oldReceipt == nil {
							t.Fatal("initial burst lacks its receipt")
						}
						old.commitSelectedAccountPublication(oldReceipt)
						if baseline == nil || core.Publication.loadBaseline != baseline {
							t.Fatal("stale receipt cleared replacement baseline")
						}
					}
				}
				// Newer observed load state is not an application of the frozen initial
				// packet. Its later receipt must not roll this observation back.
				core.Load.Unknown04 = 987
				retry := attempt(false)
				beforeWrite = nil
				assertLairActivityGlobals(t, retry, -1, SequenceStoppedMarker)
				if core.Publication.loadBaseline != nil || core.Load.Unknown04 != 987 {
					t.Fatal("baseline receipt lost later observation or remained pending")
				}
				if mode == "retry" {
					if len(first) != len(retry) {
						t.Fatal("initial retry changed its burst")
					}
					for i := range first {
						if !bytes.Equal(first[i].Marshal(), retry[i].Marshal()) {
							t.Fatal("initial retry changed frozen content", i)
						}
					}
				}
				if _, err := s.handleSelectedAccountCore(ctx, heartbeat); err != nil {
					t.Fatal(err)
				}
				if len(s.outbound) != 0 {
					t.Fatal("later heartbeat repeated initialization")
				}
				// A live global sequence is activity state even when its declaring local
				// scene has never been visited. Subsequent local entry must not neutralize it.
				key := StorySensorKey{0xfe8501fa, 5, 22}
				core.MissionAuthority[key] = SequenceSensorState{StartTick: 901, Marker: 2, Source: nullSensorReference()}
				current := func(index int32) []SelectedAccountResponse {
					var body SchemaBitWriter
					body.WriteBit(true)
					writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, index)}})
					return drivePhaseSceneInput(t, ctx, s, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0))
				}
				for _, index := range []int32{160, 152, 16} {
					assertLairActivityGlobals(t, current(index), 901, 2)
					refresh, err := s.destinationCoreSensorSnapshot(join)
					if err != nil {
						t.Fatal(err)
					}
					assertLairActivityGlobals(t, refresh, 901, 2)
				}
			})
		})
	}
}

func assertLairActivityGlobals(t *testing.T, rows []SelectedAccountResponse, start int32, marker uint8) {
	t.Helper()
	globals, err := devilsLairGlobalDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[StorySensorKey]bool)
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, _, _, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			if _, expected := globals[record.Key]; expected {
				seen[record.Key] = true
			}
			if record.Key != (StorySensorKey{0xfe8501fa, 5, 22}) {
				continue
			}
			reader := newBubbleReader(record.Data)
			reader.bit()
			present := reader.bit()
			actualStart := int32(uint32(reader.u(32)) ^ 0x80000000)
			actualMarker := uint8(reader.u(8))
			if reader.err != nil || !present || actualStart != start || actualMarker != marker {
				t.Fatal("global sequence lost retained authority", actualStart, actualMarker, reader.err)
			}
		}
	}
	for key := range globals {
		// Ordinary refresh intentionally omits unchanged common lifecycle records.
		if key.Key == 0x4786c0e0 {
			continue
		}
		if !seen[key] {
			t.Fatal("local scene omitted activity global", key)
		}
	}
}
