package bap

import (
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func idlePublicationSession(t *testing.T) *Session {
	t.Helper()
	s := &Session{lifetime: t.Context(), selectedCore: &selectedAccountCore{}, selectedCoreOwned: true,
		serviceToken: [8]byte{1}, outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{},
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	s.towerBubble.restoreSensorClock(sensorClockState{Sequence: 100, At: time.Now(), Frame: 100})
	t.Cleanup(func() { s.mu.Lock(); s.stopSensorIdle(); s.mu.Unlock() })
	return s
}

func queueIdleTestRecord(t *testing.T, s *Session, ctx context.Context) outboundBatch {
	t.Helper()
	state, err := initialPassengerSensorState().record(true)
	if err != nil {
		t.Fatal(err)
	}
	body, err := buildMissionRecordBody(StorySensorKey{0x634863c2, 37, 21}, state.Data, state.Bits)
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	row := s.restorationWire().sensorResponse(s.serviceToken, body)
	s.mu.Unlock()
	if err := s.enqueueBatch(ctx, selectedAccountResponseBatch([]SelectedAccountResponse{row})); err != nil {
		t.Fatal(err)
	}
	return <-s.outbound
}

func requireNoIdleBatch(t *testing.T, s *Session) {
	t.Helper()
	synctest.Wait()
	select {
	case <-s.outbound:
		t.Fatal("unexpected idle publication")
	default:
	}
}

func TestSensorIdlePublicationUsesSuccessfulWriteDeadline(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := idlePublicationSession(t)
		op, cancel := context.WithCancel(context.Background())
		first := queueIdleTestRecord(t, s, op)
		if err := s.writeMessages(first.messages); err != nil {
			t.Fatal(err)
		}
		cancel() // The successful admission stays alive after an operation ends.
		time.Sleep(2 * time.Second)
		record := queueIdleTestRecord(t, s, t.Context())
		if err := s.writeMessages(record.messages); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Second)
		requireNoIdleBatch(t, s)
		time.Sleep(time.Second)
		synctest.Wait()
		status := <-s.outbound
		row, err := ParseSelectedAccountResponse(status.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
		if len(stream.Records) != 0 || sequence != s.sensorIdle.sequence+sensorIdleTicks {
			t.Fatal("idle status did not sample the quiet world clock")
		}
		if err := s.writeMessages(status.messages); err != nil {
			t.Fatal(err)
		}
		// Quiet traffic continues without requiring any client request.
		time.Sleep(sensorIdleInterval)
		synctest.Wait()
		if len(s.outbound) != 1 {
			t.Fatal("idle stream lost its periodic publication")
		}
	})
}

func TestSensorIdlePublicationDoesNotOvertakeOwnedBatches(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := idlePublicationSession(t)
		first := queueIdleTestRecord(t, s, t.Context())
		if err := s.writeMessages(first.messages); err != nil {
			t.Fatal(err)
		}
		last := s.sensorIdle.last
		time.Sleep(time.Second)
		pending := queueIdleTestRecord(t, s, t.Context())
		time.Sleep(3 * time.Second)
		requireNoIdleBatch(t, s)
		if s.sensorIdle.last != last {
			t.Fatal("queueing moved the successful-write deadline")
		}
		s.conn.(*storyPartialWriteConn).fail = true
		if err := s.writeMessages(pending.messages); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
		if s.sensorIdle.last != last || s.sensorIdle.queued != 0 {
			t.Fatal("failed write cleared idle demand")
		}
		s.conn.(*storyPartialWriteConn).fail = false
		pending = queueIdleTestRecord(t, s, t.Context())
		if err := s.writeMessages(pending.messages); err != nil {
			t.Fatal(err)
		}
		s.mu.Lock()
		s.selectedCore.MissionPublishing = true
		s.mu.Unlock()
		time.Sleep(sensorIdleInterval)
		requireNoIdleBatch(t, s)
		// Preserve an independently reserved command floor above elapsed time.
		s.mu.Lock()
		s.towerBubble.sensorSequence = 500
		s.mu.Unlock()
		// The production frozen-plan completion boundary wakes overdue demand.
		a := &activityInstance{}
		if err := a.flushStorySnapshots(t.Context(), &storyDeliveryOwner{target: s, core: s.selectedCore}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if len(s.outbound) != 1 {
			t.Fatal("completed effect stranded its overdue status")
		}
		row, err := ParseSelectedAccountResponse((<-s.outbound).messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		_, _, sequence, _ := admissionStreamForTest(t, row.Body)
		if sequence != 500 {
			t.Fatal("idle status rewound an authored command reservation")
		}
	})
}

func TestSensorIdleLateReceiptCannotAffectReplacement(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := idlePublicationSession(t)
		old := queueIdleTestRecord(t, s, t.Context())
		s.retireSelectedAccountCore()
		s.selectedCore = &selectedAccountCore{}
		current := queueIdleTestRecord(t, s, t.Context())
		if err := s.writeMessages(current.messages); err != nil {
			t.Fatal(err)
		}
		last, sequence := s.sensorIdle.last, s.sensorIdle.sequence
		time.Sleep(time.Second)
		if err := s.writeMessages(old.messages); err != nil {
			t.Fatal(err)
		}
		if s.sensorIdle.last != last || s.sensorIdle.sequence != sequence || s.sensorIdle.queued != 0 {
			t.Fatal("old-core completion rewrote replacement deadline")
		}
		s.retireSelectedAccountCore()
		time.Sleep(4 * time.Second)
		requireNoIdleBatch(t, s)
	})
}

func TestSensorIdleCanceledEnqueueKeepsAdmissionAlive(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := idlePublicationSession(t)
		first := queueIdleTestRecord(t, s, t.Context())
		if err := s.writeMessages(first.messages); err != nil {
			t.Fatal(err)
		}
		s.outbound = make(chan outboundBatch) // Block the next queue insertion.
		op, cancel := context.WithCancel(context.Background())
		finished := make(chan error, 1)
		s.mu.Lock()
		row := s.restorationWire().sensorResponse(s.serviceToken, (SensorStreamStatus{}).Marshal())
		s.mu.Unlock()
		go func() { finished <- s.enqueueBatch(op, selectedAccountResponseBatch([]SelectedAccountResponse{row})) }()
		synctest.Wait()
		time.Sleep(sensorIdleInterval)
		cancel()
		if err := <-finished; !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		// A waiting idle publication uses the connection lifetime, not op.
		batch := <-s.outbound
		if err := s.writeMessages(batch.messages); err != nil {
			t.Fatal(err)
		}
		if s.sensorIdle.queued != 0 || time.Since(s.sensorIdle.last) != 0 {
			t.Fatal("canceled operation stranded the live stream")
		}
	})
}

func TestSensorIdleSharedTowerRetainsRoomClock(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := idlePublicationSession(t)
		s.selectedCore = nil // Shared guests do not own a solo selected core.
		s.role = "activity"
		s.server = &Server{SharedTower: true, Registry: NewRegistry()}
		host := &Session{}
		room := &towerInstance{host: host, world: s, clock: s.towerBubble.sensorClock()}
		s.sharedTower, s.sharedTowerMain = room, host
		first := queueIdleTestRecord(t, s, t.Context())
		if err := s.writeMessages(first.messages); err != nil {
			t.Fatal(err)
		}
		time.Sleep(sensorIdleInterval)
		synctest.Wait()
		if len(s.outbound) != 1 {
			t.Fatal("shared stream did not publish while idle")
		}
		room.mu.Lock()
		retained := room.clock
		room.mu.Unlock()
		if retained.Sequence != s.towerBubble.sensorSequence || retained.At != s.towerBubble.sensorClockAt {
			t.Fatal("room promotion would lose the host's idle clock")
		}
	})
}

func TestSensorIdleDoesNotRepeatCompletedGameplayClock(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := idlePublicationSession(t)
		a := &activityInstance{gameplayCompletedAt: time.Now().Add(-time.Minute)}
		s.activity, s.restorationSocket, s.selectedCore.Published = a, 1, true
		clock, err := newGameplayClock(700, 40)
		if err != nil {
			t.Fatal(err)
		}
		s.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{
			activityScoreboardKey: ActivityScoreboard{ClockReference: &ActivityClockReference{WorldID: resourcePointer(uint64(700))}, gameplayClock: clock},
		}
		a.sockets[0] = s
		// The real terminal publisher freezes a world sample and waits for
		// the same whole-write receipt used by other authored publications.
		done := make(chan error, 1)
		go func() { done <- a.publishTerminalGameplayClock(t.Context()) }()
		batch := nextStoryBatch(t, t.Context(), s)
		if err := finishStoryBatch(s, batch); err != nil {
			t.Fatal(err)
		}
		if err := waitStartupDelivery(t, t.Context(), done); err != nil {
			t.Fatal(err)
		}
		terminal, _ := s.selectedCore.publicationGameplayClock()
		if !terminal.stopped {
			t.Fatal("terminal write did not freeze gameplay clock")
		}

		time.Sleep(sensorIdleInterval)
		synctest.Wait()
		status, err := ParseSelectedAccountResponse((<-s.outbound).messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		stream, _, _, _ := admissionStreamForTest(t, status.Body)
		if len(stream.Records) != 0 {
			t.Fatal("idle publication repeated the completed clock")
		}
		board := s.selectedCore.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}].(ActivityScoreboard)
		if board.ClockReference == nil || board.ClockReference.Ticks != terminal.ticks {
			t.Fatal("idle publication lost the final clock")
		}
	})
}
