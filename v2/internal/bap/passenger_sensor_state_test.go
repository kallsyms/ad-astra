package bap

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestPassengerInitializationAndAttachmentLifetime(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0x634863c2, 37, 0}
	carrier := SensorReference{Registry: 0x634863c2, Family: 2, Index: 4}
	for _, firstAttached := range []bool{false, true} {
		core := &selectedAccountCore{}
		apply := func(actor SensorReference, restart bool, want uint32) {
			t.Helper()
			prepared := core.prepareMissionCommands()
			result, err := prepared.apply(key, PassengerSensorState{Actor: actor}, restart, 0)
			if err != nil {
				t.Fatal(err)
			}
			record, err := missionCommandRecord(result.Publication, false)
			if err != nil {
				t.Fatal(err)
			}
			if bitAt(record.Data, 0) == 0 {
				t.Fatal("complete passenger command omitted authority reset")
			}
			prepared.commit(core)
			state := core.MissionAuthority[key].(PassengerSensorState)
			if state.Actor != actor || state.Unknown00 != want {
				t.Fatalf("passenger transition got%+v, want scalar%d actor%+v", state, want, actor)
			}
		}
		if !firstAttached {
			apply(nullSensorReference(), false, 0)
			apply(nullSensorReference(), false, 0)
		}
		apply(carrier, false, 1)
		apply(carrier, false, 1)
		apply(nullSensorReference(), false, 2)
		apply(nullSensorReference(), false, 2)
		apply(carrier, false, 3)
		apply(carrier, true, 4)
	}
}

func TestPassengerFeedbackRetiresFreshSenseAcrossReplacement(t *testing.T) {
	t.Parallel()
	for _, beforeCreation := range []bool{false, true} {
		main := newPeerPublicationSession(t, NewRegistry(), nil, "passenger-lifetime")
		_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
		main.activity = &activityInstance{kind: "devils-lair", id: "passenger-lifetime"}
		s, _ := admitGeneratedMissionForTest(t, main, "passenger-old", devilsLairActivity)
		if err := s.attachGeneratedMission("devils-lair"); err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{0x634863c2, 37, 21}
		carrier := SensorReference{Registry: key.Key, Family: 2, Index: 4}
		bind := func(s *Session) {
			s.selectedCore.Published = true
			s.towerBubble.current = &bubbleReference{Index: 16, Hash: EmptyDefinitionHash}
			s.selectedCore.Membership.Slots[0].Authority.Current = &worldReference{bubbleReference: *s.towerBubble.current}
		}
		bind(s)
		hasSense := func(core *selectedAccountCore, initialize bool) bool {
			t.Helper()
			body, err := core.buildDestinationSensorSnapshot(16, initialize, initialize)
			if err != nil {
				t.Fatal(err)
			}
			if body == nil {
				return false // A pending effect retains this manager demand.
			}
			records, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			r := newBubbleReader(records[key].Data)
			r.bit()
			if !r.bit() {
				t.Fatal("passenger snapshot omitted authority")
			}
			value, actor := uint32(r.u(31)), readSensorReference(r)
			state := core.MissionAuthority[key].(PassengerSensorState)
			if value != state.Unknown00 || actor != state.Actor || r.err != nil {
				t.Fatal("passenger sensed initialization changed authority")
			}
			return r.bit()
		}
		if !beforeCreation {
			if !hasSense(s.selectedCore, true) || hasSense(s.selectedCore, false) {
				t.Fatal("fresh manager and ordinary refresh confused sensed initialization")
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		t.Cleanup(cancel)
		var blocked outboundBatch
		var effectDone chan error
		if !beforeCreation {
			s.outbound = make(chan outboundBatch, 1)
			s.conn = &storyPartialWriteConn{fail: true}
			s.cryptoReady = true
			s.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
			effectDone = make(chan error, 1)
			finished := make(chan struct{})
			t.Cleanup(func() { cancel(); <-finished })
			go func() {
				defer close(finished)
				commands := []storySensorCommand{{Role: 1, Registry: key.Key, Name: "skiff_passenger", Family: 37, State: PassengerSensorState{Actor: carrier}}}
				effectDone <- main.activity.projectStoryCommands(ctx, "attach-before-feedback", commands)
			}()
			blocked = nextStoryBatch(t, ctx, s)
		}
		var w SchemaBitWriter
		w.WriteUint(0, 10)
		w.WriteBit(true)
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
		w.WriteBit(true)
		w.WriteUint(1, 31)
		if err := carrier.write(&w); err != nil {
			t.Fatal(err)
		}
		w.WriteUint(6, 32)
		w.WriteBit(false)
		if _, err := s.destinationCoreSensorFeedback(NewSelectedAccountRequest(s.currentServiceToken(), SAKind06, w.Bytes(), 0)); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.selectedCore.applyMissionSensorCommand(key, PassengerSensorState{Actor: carrier}, false, 0); err != nil {
			t.Fatal(err)
		}
		if s.selectedCore.Senses[key].Sequence != 6 || hasSense(s.selectedCore, true) {
			t.Fatal("manager initialization reset validated live passenger feedback")
		}
		if effectDone != nil {
			if err := finishStoryBatch(s, blocked); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			if err := <-effectDone; !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
		}
		s.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, main, "passenger-new", devilsLairActivity)
		bind(replacement)
		if len(replacement.selectedCore.Senses) != 0 || hasSense(replacement.selectedCore, true) {
			t.Fatal("replacement confused a new manager with a fresh controller lifetime")
		}
		if effectDone != nil {
			replacement.outbound = make(chan outboundBatch, 1)
			replacement.conn = &storyPartialWriteConn{}
			replacement.cryptoReady = true
			replacement.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
			finished := make(chan struct{})
			t.Cleanup(func() { cancel(); <-finished })
			go func() {
				defer close(finished)
				effectDone <- replacement.resumePendingMissionPublications(ctx)
			}()
			for range 3 { // preceding reset, attach stage, then the deferred snapshot
				if err := finishStoryBatch(replacement, nextStoryBatch(t, ctx, replacement)); err != nil {
					t.Fatal(err)
				}
			}
			if err := <-effectDone; err != nil {
				t.Fatal(err)
			}
			if hasSense(replacement.selectedCore, true) {
				t.Fatal("frozen pre-feedback baseline resurrected a fresh sensed buffer")
			}
		}
		state := replacement.selectedCore.MissionAuthority[key].(PassengerSensorState)
		if state.Unknown00 != 1 || state.Actor != carrier {
			t.Fatal("replacement lost the active passenger authority")
		}
		if err := replacement.selectedCore.resetDevilsLairScene("blast"); err != nil {
			t.Fatal(err)
		}
		if !hasSense(replacement.selectedCore, true) {
			t.Fatal("explicit checkpoint did not create its new sensed lifetime")
		}
	}
}
