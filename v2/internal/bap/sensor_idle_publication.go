package bap

import (
	"context"
	"math"
	"time"
)

// Seven independent hardware runs contain 1,059 idle statuses exactly thirty
// world ticks after the preceding S05, including record-bearing publications.
// The three-second successful-write deadline is our scheduling policy; capture
// arrival times do not recover the original server's dispatch clock.
const (
	sensorIdleInterval = 3 * time.Second
	sensorIdleTicks    = uint32(sensorIdleInterval / sensorClockTick)
)

// Session.mu protects this per-admission transport state. Shared rooms retain
// their existing world clock, while every recipient has its own write deadline.
type sensorIdlePublication struct {
	core       *selectedAccountCore
	join       *SelectedAccountJoin
	generation uint64
	token      [8]byte
	ctx        context.Context
	cancel     context.CancelFunc
	timer      *time.Timer
	last       time.Time
	sequence   uint32
	queued     int
}

type sensorWriteReceipt struct {
	owner      *sensorIdlePublication
	sequence   uint32
	ambushes   *publicMonitorAmbushWrite
	passengers *passengerSquadWrite
}

func (s *Session) ownsSensorIdle(p *sensorIdlePublication) bool {
	return p != nil && (s.selectedCore == nil || !s.selectedCore.PeerWithdrawn) && s.sensorIdle == p && !s.closed.Load() && s.selectedCore == p.core &&
		s.resourceJoin == p.join && s.resourceJoinGeneration == p.generation && s.serviceToken == p.token
}

func (s *Session) stopSensorIdle() {
	if s.sensorIdle != nil {
		if s.sensorIdle.timer != nil {
			s.sensorIdle.timer.Stop()
		}
		s.sensorIdle.cancel()
	}
	s.sensorIdle = nil
}

// Called at the common serialized enqueue boundary, before the writer can see
// a batch. Only its final S05 needs a receipt: io.Copy acknowledges the batch.
func (s *Session) captureSensorWrite(messages []outboundMessage) *sensorWriteReceipt {
	index, sequence := -1, uint32(0)
	var token [8]byte
	for i, message := range messages {
		if message.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil || row.RowKind != SASensorAuthUpdate {
			continue
		}
		r := newBubbleReader(row.Body)
		_, next, _ := readSensorStreamHeader(r)
		if r.err != nil {
			continue
		}
		index, sequence, token = i, next, row.ServiceToken
	}
	if index < 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore != nil && s.selectedCore.PeerWithdrawn {
		return nil
	}
	if s.lifetime == nil || token != s.serviceToken || s.closed.Load() || (s.selectedCore == nil && !s.selectedCoreOwned && !s.towerBubble.active) {
		return nil
	}
	p := s.sensorIdle
	if !s.ownsSensorIdle(p) {
		s.stopSensorIdle()
		ctx, cancel := context.WithCancel(s.lifetime)
		p = &sensorIdlePublication{cancel: cancel, core: s.selectedCore, join: s.resourceJoin, generation: s.resourceJoinGeneration, token: token, ctx: ctx}
		s.sensorIdle = p
	}
	p.queued++
	receipt := &sensorWriteReceipt{owner: p, sequence: sequence}
	receipt.ambushes = s.capturePublicMonitorAmbushWrite(messages)
	receipt.passengers = s.capturePassengerSquadWrite(messages)
	messages[index].sensorWrite = receipt
	return receipt
}

func (s *Session) finishSensorWrite(receipt *sensorWriteReceipt, success bool) {
	if receipt == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := receipt.owner
	if !s.ownsSensorIdle(p) {
		return
	}
	p.queued--
	if !success {
		if p.timer != nil {
			p.timer.Stop()
			p.timer = nil
		}
		// The transport writer stops on failure. Retain the expired deadline;
		// do not turn a broken writer into an asynchronous retry loop.
		return
	}
	p.last, p.sequence = time.Now(), max(p.sequence, receipt.sequence)
	s.commitPublicMonitorAmbushWrite(p.core, receipt.ambushes)
	s.commitPassengerSquadWrite(p.core, receipt.passengers)
	s.scheduleSensorIdle(p)
}

// A rejected enqueue has not broken the writer. Restore the existing deadline
// even if the operation was canceled while waiting for queue capacity.
func (s *Session) rejectSensorWrite(receipt *sensorWriteReceipt) {
	if receipt == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ownsSensorIdle(receipt.owner) {
		receipt.owner.queued--
		s.scheduleSensorIdle(receipt.owner)
	}
}

// Caller holds Session.mu. Preparing/queueing a publication never moves last.
func (s *Session) scheduleSensorIdle(p *sensorIdlePublication) {
	if p.timer != nil {
		p.timer.Stop()
	}
	if !s.ownsSensorIdle(p) || p.ctx.Err() != nil || p.last.IsZero() {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(max(time.Duration(0), time.Until(p.last.Add(sensorIdleInterval))), func() {
		s.mu.Lock()
		if !s.ownsSensorIdle(p) || p.timer != timer || p.ctx.Err() != nil {
			s.mu.Unlock()
			return
		}
		p.timer = nil
		s.mu.Unlock()
		if err := s.publishSensorIdle(p); err != nil && p.ctx.Err() == nil && s.conn != nil {
			_ = s.conn.Close()
		}
	})
	p.timer = timer
}

func (s *Session) publishSensorIdle(p *sensorIdlePublication) error {
	// Activity clock content has its existing activity-before-session lock
	// order. Queue insertion does not wait for writer acknowledgement.
	s.mu.Lock()
	a := s.activity
	s.mu.Unlock()
	if a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	return s.queueSensorIdle(p, a)
}

// A newly starting authored publication first processes already-due idle work.
// This general local dispatch priority makes coincident deadlines deterministic;
// it is not evidence of the retail server's internal scheduler. Caller holds a.mu.
func (a *activityInstance) publishDueSensorStatus(s *Session) error {
	s.mu.Lock()
	p := s.sensorIdle
	s.mu.Unlock()
	return s.queueSensorIdle(p, a)
}

// Caller holds a.mu when nonnil. No writer receipt is awaited here.
func (s *Session) queueSensorIdle(p *sensorIdlePublication, a *activityInstance) error {
	s.projectionMu.Lock()
	s.mu.Lock()
	if !s.ownsSensorIdle(p) || p.ctx.Err() != nil || p.queued != 0 || time.Now().Before(p.last.Add(sensorIdleInterval)) ||
		(p.core != nil && p.core.MissionPublishing) {
		s.mu.Unlock()
		s.projectionMu.Unlock()
		return nil
	}
	b := s.restorationWire()
	b.advanceSensorClock(time.Now())
	// An idle sample is elapsed time, not another authored command. Preserve
	// independent command reservations and never wrap the shared clock.
	if p.sequence > math.MaxUint32-sensorIdleTicks {
		s.mu.Unlock()
		s.projectionMu.Unlock()
		return nil
	}
	b.sensorSequence = max(b.sensorSequence, p.sequence+sensorIdleTicks)
	// Completion owns the final frozen clock publication and its retry. Idle
	// liveness adds clock content only while gameplay can change it.
	var row SelectedAccountResponse
	if a != nil && s.activity == a && s.restorationSocket == 1 && p.core != nil && p.core.Published && !a.retired && a.gameplayCompletedAt.IsZero() {
		var err error
		row, err = s.gameplayStatusResponse(p.token, false)
		if err != nil {
			s.mu.Unlock()
			s.projectionMu.Unlock()
			return err
		}
	} else {
		row = b.sensorResponseAtCurrentSequence(p.token, (SensorStreamStatus{}).Marshal())
	}
	s.mu.Unlock()
	s.observeSharedTower(row)
	err := s.enqueueBatchLocked(p.ctx, selectedAccountResponseBatch([]SelectedAccountResponse{row}), nil)
	s.projectionMu.Unlock()
	return err
}
