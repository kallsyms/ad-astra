package bap

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

func TestLairCurrentPublishesEntryPhaseBeforeLocalSense(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		main := newPeerPublicationSession(t, NewRegistry(), nil, "lair-entry-phase")
		_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
		a := &activityInstance{kind: "devils-lair", id: "lair-entry-phase"}
		main.activity = a
		s, join := admitGeneratedMissionForTest(t, main, "lair-entry-primary", devilsLairActivity)
		if err := s.attachGeneratedMission(a.kind); err != nil {
			t.Fatal(err)
		}
		s.conn = &storyPartialWriteConn{}
		s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		initial, err := s.publishSelectedAccountCore(join)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
			t.Fatal(err)
		}
		s.outbound = make(chan outboundBatch, 8)
		core := s.selectedCore
		defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
		lifetime := StorySensorKey{0x4786c0e0, 16, 3}
		// Y had successfully started phase00 in Rocketyard before the crossing.
		life := core.MissionAuthority[lifetime].(ActivityLifetimeState)
		life.Phase, life.Unknown4C4 = ActivityLifetimePlaying, 37
		core.MissionAuthority[lifetime] = life
		request := func(current, requested *worldReference) SelectedAccountRequest {
			var body SchemaBitWriter
			body.WriteBit(true)
			writeWorldDelta(&body, worldAuthority{Current: current, Requested: requested})
			return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
		}
		drivePhaseSceneInput(t, ctx, s, request(&worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, 160)}, nil))
		refinery := &worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, 152)}
		drivePhaseSceneInput(t, ctx, s, request(nil, refinery))
		if got := core.MissionAuthority[lifetime].(ActivityLifetimeState); !reflect.DeepEqual(got, life) {
			t.Fatal("preload advanced the current lifetime", got)
		}
		done := make(chan error, 1)
		go func() { _, err := s.handleSelectedAccountCore(ctx, request(refinery, nil)); done <- err }()
		batch := nextStoryBatch(t, ctx, s)
		rows := feedbackBatchRows(t, batch)
		assertEntry := func(rows []SelectedAccountResponse, phase int32, hash uint32, mapBubble int32) {
			t.Helper()
			found := false
			for _, row := range rows {
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, _, _, _ := admissionStreamForTest(t, row.Body)
				for _, record := range stream.Records {
					if record.Key.Variant == 3 {
						assertCompleteAIObjectiveInitial(t, record.initialSensorRecord)
					}
					if record.Key == (StorySensorKey{0x4c63792c, 33, 67}) && bitAt(record.Data, 0) != 1 {
						t.Fatal("loaded Refinery filter cannot initialize after earlier global publication")
					}
					if record.Key != lifetime {
						continue
					}
					got, err := readActivityLifetimeRecord(record.initialSensorRecord)
					if err != nil || got.Phase != ActivityLifetimePlaying || got.PhaseIndex != phase || got.PhaseHash != hash || got.MapBubble != mapBubble || got.Unknown4C4 != 37 {
						t.Fatal("scene did not deliver selected entry phase with retained live fields", got, err)
					}
					found = true
				}
			}
			if !found {
				t.Fatal("scene has no lifetime authority")
			}
		}
		assertEntry(rows, 1, 0x45bc13af, 19)
		if got := core.MissionAuthority[lifetime].(ActivityLifetimeState); !reflect.DeepEqual(got, life) {
			t.Fatal("prepared scene advanced published lifetime", got)
		}
		s.conn = &storyPartialWriteConn{fail: true}
		if err := finishStoryBatch(s, batch); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
		if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
		if got := core.MissionAuthority[lifetime].(ActivityLifetimeState); !reflect.DeepEqual(got, life) {
			t.Fatal("partial write advanced published lifetime", got)
		}
		s.conn = &storyPartialWriteConn{}
		retry := drivePhaseSceneInput(t, ctx, s, request(refinery, nil))
		assertEntry(retry, 1, 0x45bc13af, 19)
		if core.MissionAuthority[lifetime].(ActivityLifetimeState).PhaseIndex != 1 {
			t.Fatal("successful receipt did not commit entry phase")
		}
		// The mission advances within Refinery independently of Current. An
		// ordinary repeated Current and scene refresh must preserve that phase.
		life = core.MissionAuthority[lifetime].(ActivityLifetimeState)
		life.PhaseIndex, life.PhaseHash = 2, 0x45bc13ac
		core.MissionAuthority[lifetime] = life
		drivePhaseSceneInput(t, ctx, s, request(refinery, nil))
		filter := StorySensorKey{0x4c63792c, 33, 67}
		core.MissionAuthority[filter] = ObjectFilterState{}
		refresh, err := core.destinationSensorSnapshot(152, false)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(refresh)
		if err != nil {
			t.Fatal(err)
		}
		r := newBubbleReader(records[filter].Data)
		reset, hasAuthority := r.bit(), r.bit()
		if !reset || !hasAuthority || r.u(4) != 0 || r.err != nil || r.Position != records[filter].Bits {
			t.Fatal("filter refresh lost current empty predicates or initialization", r.err)
		}
		if got := core.MissionAuthority[lifetime].(ActivityLifetimeState); !reflect.DeepEqual(got, life) {
			t.Fatal("refresh rewound live Refinery phase", got)
		}
		for _, next := range []struct {
			index, phase, mapBubble int32
			hash                    uint32
		}{{16, 4, 2, 0x45bc13aa}, {168, 5, 21, 0x45bc13ab}} {
			rows := drivePhaseSceneInput(t, ctx, s, request(&worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, next.index)}, nil))
			assertEntry(rows, next.phase, next.hash, next.mapBubble)
		}
	})
}
