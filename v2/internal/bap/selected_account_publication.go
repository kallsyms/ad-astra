package bap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"time"
)

// selectedAccountPublication separates mutable replication demand from a frozen
// publication. The session lock protects it. A prepare event fixes the rows;
// subsequent sparse input belongs to the next publication, not that snapshot.
// Contexts and sensor/transport framing are assigned by the owning sender.
// This state belongs to one admitted core, never to a reusable socket or room.
type selectedAccountPublication struct {
	recovery     *selectedAccountReplicationRecovery
	leaving      bool                                // Explicit leave drains existing replication without creating load/startup work.
	loadBaseline *selectedAccountPreparedPublication // Replacement baseline must be written before transferred applications.
	initial      bool                                // Auxiliary admission owes its first world publication.
	entry        bool                                // A published membership owes its private player-entry event.
	startup      bool                                // A successful load application must reconsider retained startup input.
	loadBacklog  []selectedAccountLoadTransition     // Ordered, unreceived transitions transferred from an earlier manager.
	pending      selectedAccountPublicationData
	prepared     *selectedAccountPreparedPublication
	continuation *checkpointAuxiliaryContinuation // Optional wake for the same retained checkpoint Requested.
	timer        *time.Timer
	ctx          context.Context
	cancel       context.CancelFunc
}

type selectedAccountPublicationData struct {
	withdrawalSource *uint8 // Earlier owned source, retained before Current becomes -1.
	membership       *towerMembership
	globals          []SelectedAccountResponse
	globalRevision   uint32
	urgent           bool
	load             *selectedAccountLoadTransition
}

// The client's observed goal is replicated before the coordinator applies it
// to the server load tuple. This value belongs to the exact admitted core;
// replacing the goal invalidates the pending application.
type selectedAccountLoadTransition struct {
	before, after MembershipLoadState
}

func (p *selectedAccountPublication) loadPending() bool {
	return p.loadBaseline != nil || p.pending.load != nil || len(p.loadBacklog) != 0 || p.prepared != nil && p.prepared.data.load != nil
}

func (p *selectedAccountPublication) retainNextLoad() {
	if p.pending.load == nil && len(p.loadBacklog) != 0 {
		next := p.loadBacklog[0]
		p.pending.load = &next
		p.loadBacklog = p.loadBacklog[1:]
	}
}

type selectedAccountPreparedPublication struct {
	checkpointRequested *checkpointAuxiliaryRequestedScope // Optional exact reset/lease scope for retained native preload only.
	checkpointClaim     *checkpointAuxiliaryClaimScope     // Completes one old whole-written claim, without new scene authority.
	entity              *selectedAccountEntityPublication
	finished            chan struct{}
	written             bool
	eventsPrepared      bool
	events              []activityEventPublication
	playerEntry         *activityPlayerEntry
	entryBinding        *activityEntryBindingUpdate
	initial             bool
	data                selectedAccountPublicationData
	rows                []SelectedAccountResponse
	enqueued            bool
	loadPrepared        bool
	cityLoad            *cityLoadPublication
	rejected            error                      // A lost world invalidates this frozen operation; only new admission may rebuild it.
	startup             *missionPublicationReceipt // Owns a frozen compound startup before the applied membership row.
}

// Session.mu protects this attempt notification. Unlike the writer's error
// channel, closing it permits both its original waiter and a leaving owner to
// observe completion without stealing either caller's result.
func finishPublicationWrite(finished chan struct{}) {
	if finished == nil {
		return
	}
	select {
	case <-finished:
	default:
		close(finished)
	}
}

func cloneWorldReference(value *worldReference) *worldReference {
	if value == nil {
		return nil
	}
	copy := *value
	if value.Extra != nil {
		copy.Extra = resourcePointer(*value.Extra)
	}
	if value.Peer != nil {
		peer := *value.Peer
		peer.Record = bytes.Clone(peer.Record)
		copy.Peer = &peer
	}
	return &copy
}

func cloneMembershipDelta(value towerMembership) towerMembership {
	copy := value
	copy.Load, copy.Owner = bytes.Clone(value.Load), bytes.Clone(value.Owner)
	if value.Members != nil {
		copy.Members = append([]bubbleMember{}, value.Members...)
		for i := range copy.Members {
			copy.Members[i].Name = bytes.Clone(value.Members[i].Name)
		}
	}
	for i, slot := range value.Slots {
		copy.Slots[i].Identity = bytes.Clone(slot.Identity)
		if slot.DisconnectReason != nil {
			copy.Slots[i].DisconnectReason = resourcePointer(*slot.DisconnectReason)
		}
		if slot.Authority == nil {
			continue
		}
		authority := *slot.Authority
		authority.Identity = make(map[int]uint64, len(slot.Authority.Identity))
		for key, value := range slot.Authority.Identity {
			authority.Identity[key] = value
		}
		authority.IdentityArrays = make(map[int][]byte, len(slot.Authority.IdentityArrays))
		for key, value := range slot.Authority.IdentityArrays {
			authority.IdentityArrays[key] = bytes.Clone(value)
		}
		authority.Current = cloneWorldReference(authority.Current)
		authority.Requested = cloneWorldReference(authority.Requested)
		if authority.Flags != nil {
			authority.Flags = resourcePointer(*authority.Flags)
		}
		if authority.OtherFlags != nil {
			authority.OtherFlags = resourcePointer(*authority.OtherFlags)
		}
		if authority.State != nil {
			authority.State = resourcePointer(*authority.State)
		}
		authority.ResetState, authority.SliceTransitionState = bytes.Clone(authority.ResetState), bytes.Clone(authority.SliceTransitionState)
		copy.Slots[i].Authority = &authority
	}
	for i, counter := range value.Counters {
		if counter != nil {
			copy.Counters[i] = resourcePointer(*counter)
		}
	}
	return copy
}

func clonePublicationRows(rows []SelectedAccountResponse) []SelectedAccountResponse {
	result := append([]SelectedAccountResponse(nil), rows...)
	for i := range result {
		result[i].Body = bytes.Clone(result[i].Body)
	}
	return result
}

func (p *selectedAccountPublication) stage(delta towerMembership, globals []SelectedAccountResponse) {
	p.stageReplication(delta, globals, delta.Members != nil || delta.Owner != nil)
}

func (p *selectedAccountPublication) stageWithdrawal(delta towerMembership, globals []SelectedAccountResponse, source uint8) {
	// A following matching abdication can compose ownership and membership.
	// Without it, the ordinary coordinator still publishes this delta.
	p.stageReplication(delta, globals, delta.Owner != nil)
	p.pending.withdrawalSource = resourcePointer(source)
}

func (p *selectedAccountPublication) stageReplication(delta towerMembership, globals []SelectedAccountResponse, urgent bool) {
	delta = cloneMembershipDelta(delta)
	// An urgent replacement may supersede an unqueued snapshot. Preserve its
	// optional fields first, then apply newer pending/current input in order.
	if urgent && p.prepared != nil && !p.prepared.initial && !p.prepared.enqueued && p.prepared.data.load == nil && p.prepared.entity == nil && len(p.prepared.events) == 0 {
		old := p.prepared.data
		if old.membership != nil {
			if p.pending.membership != nil {
				mergeTowerMembership(old.membership, *p.pending.membership)
			}
			p.pending.membership = old.membership
		}
		if p.pending.globals == nil {
			p.pending.globals = old.globals
			p.pending.globalRevision = old.globalRevision
		}
		p.prepared = nil
	}
	if p.pending.membership == nil {
		p.pending.membership = &delta
	} else {
		mergeTowerMembership(p.pending.membership, delta)
	}
	p.pending.urgent = p.pending.urgent || urgent
	if globals != nil {
		p.pending.globals = clonePublicationRows(globals)
		p.pending.globalRevision = delta.Revision
	}
}

func (p *selectedAccountPublication) prepare(token [8]byte) *selectedAccountPreparedPublication {
	p.retainNextLoad()
	if p.prepared != nil {
		return p.prepared
	}
	if p.initial {
		p.initial = false
		p.prepared = &selectedAccountPreparedPublication{initial: true}
		return p.prepared
	}
	if p.pending.membership == nil && len(p.pending.globals) == 0 && p.pending.load == nil {
		return nil
	}
	data := p.pending
	p.pending = selectedAccountPublicationData{}
	if data.urgent {
		// Member/load changes are urgent; their ordinary global refresh remains
		// demand for the next normal flush. Scene/command batches bypass this
		// split and retain their explicit application boundary.
		p.pending.globals, data.globals = data.globals, nil
		p.pending.globalRevision = data.globalRevision
		p.pending.load, data.load = data.load, nil
	}
	var rows []SelectedAccountResponse
	if data.membership != nil {
		rows = append(rows, NewSelectedAccountResponse(token, SAReplicateMembership, data.membership.marshal()))
	}
	rows = append(rows, clonePublicationRows(data.globals)...)
	p.prepared = &selectedAccountPreparedPublication{data: data, rows: rows}
	return p.prepared
}

// Successful write commits only this exact prepared publication. Failed writes
// leave it available, and a late callback cannot erase newer queued demand.
func (p *selectedAccountPublication) commit(prepared *selectedAccountPreparedPublication) {
	if p.prepared == prepared {
		p.prepared = nil
	}
}

// A normal replication tick is a local scheduling policy corroborated by the
// independent July28/July30 half-second flush neighborhoods. Captures do not
// reveal the original server dispatch clock; offline audits declare events.
const selectedAccountPublicationInterval = 500 * time.Millisecond

type selectedAccountPublicationReceipt struct {
	wireMembershipRevision uint32        // Set by the successful writer for this exact attempt.
	finished               chan struct{} // Frozen notification for this exact enqueue attempt.
	ctx                    context.Context
	core                   *selectedAccountCore
	generation             uint64
	prepared               *selectedAccountPreparedPublication
	baseline               bool
	entryOnly              bool // Existing immediate membership batch; no queued work is consumed.
}

func (receipt *selectedAccountPublicationReceipt) writtenCityLoad() *cityLoadPublication {
	if receipt.prepared == nil {
		return nil
	}
	if receipt.prepared.cityLoad == nil || receipt.wireMembershipRevision == 0 {
		return receipt.prepared.cityLoad
	}
	publication := *receipt.prepared.cityLoad
	publication.revision = receipt.wireMembershipRevision
	return &publication
}

// Caller holds Session.mu. Only one timer belongs to this admission.
func (s *Session) scheduleSelectedAccountPublication(ctx context.Context, core *selectedAccountCore) {
	p := &core.Publication
	wake := p.continuation
	continuing := s.ownsCheckpointAuxiliaryContinuation(core, wake)
	if s.selectedCore != core || p.leaving && !continuing || p.prepared != nil && p.prepared.rejected != nil {
		return
	}
	if continuing {
		// A quarantined source has no ordinary publication context yet. Use
		// its connection lifetime without creating/canceling an ordinary one.
		ctx = wake.ctx
	} else {
		if p.ctx == nil {
			p.ctx, p.cancel = context.WithCancel(ctx)
		}
		ctx = p.ctx
	}
	if p.timer != nil || s.closed.Load() || ctx.Err() != nil {
		return
	}
	if !continuing && !p.initial && !p.startup && !p.entry && p.recovery == nil && p.prepared == nil && p.pending.membership == nil && len(p.pending.globals) == 0 && p.pending.load == nil {
		return
	}
	delay := selectedAccountPublicationInterval
	if p.pending.urgent {
		delay = 0
	}
	var timer *time.Timer
	timer = time.AfterFunc(delay, func() {
		s.mu.Lock()
		if p.timer != timer || s.selectedCore != core || s.closed.Load() || ctx.Err() != nil {
			if p.timer == timer {
				p.timer = nil
				if p.continuation == wake {
					p.continuation = nil
				}
			}
			s.mu.Unlock()
			return
		}
		p.timer = nil
		prepared := s.prepareSelectedAccountPublicationLocked(core)
		quarantinedIdle := continuing && p.leaving && prepared == nil
		s.mu.Unlock()
		var err error
		if !quarantinedIdle {
			err = s.flushPreparedSelectedAccountPublication(ctx, core, prepared)
		}
		if continuing {
			// Flush an earlier frozen publication first. The resumer takes its
			// own activity/intent locks only after releasing Session.mu.
			if err == nil || errors.Is(err, errStoryStreamPending) {
				err = s.resumeCheckpointAuxiliaryContinuation(core, wake)
			}
			s.mu.Lock()
			owned := s.ownsCheckpointAuxiliaryContinuation(core, wake)
			s.mu.Unlock()
			if !owned {
				return // Retirement cannot make an old worker close a new owner.
			}
		}
		if err != nil && !errors.Is(err, errStoryStreamPending) && ctx.Err() == nil && s.conn != nil {
			// Match synchronous handler failure: an unsendable publication must
			// retire its transport, not leave an abandoned pending timer alive.
			_ = s.conn.Close()
		}
	})
	p.timer = timer
}

// Prepare is separate from enqueue: an explicit audit event can freeze rows
// before another input arrives. No contexts are reserved at this boundary.
// Caller holds Session.mu.
func (s *Session) prepareSelectedAccountPublicationLocked(core *selectedAccountCore) *selectedAccountPreparedPublication {
	if s.selectedCore != core || s.closed.Load() {
		return nil
	}
	if core.Publication.leaving {
		return core.Publication.prepare(s.serviceToken)
	}
	if core.Publication.loadBaseline != nil || !core.Published && core.Publication.loadPending() {
		return nil
	}
	s.restoreReplicationRecoveryLocked(core)
	prepared := core.Publication.prepare(s.serviceToken)
	if prepared == nil && core.Publication.entry {
		var err error
		prepared, err = core.prepareActivityEntryEvent(s.serviceToken)
		if err != nil {
			prepared = &selectedAccountPreparedPublication{rejected: err}
		}
		core.Publication.prepared = prepared
	}
	if prepared == nil || prepared.data.load == nil || prepared.loadPrepared {
		return prepared
	}
	prepared.loadPrepared = true
	transition := prepared.data.load
	if core.Load == transition.before {
		core.Load = transition.after
		if core.Startup != nil && core.Load.GoalPhase == 0 {
			core.Startup.InitialLoadComplete = true
		}
		core.Membership.Load = core.Load.Marshal()
		b := s.restorationWire()
		applied := towerMembership{Revision: max(core.Membership.Revision, b.revision) + 1, Groups: core.Membership.Groups, Members: append([]bubbleMember(nil), core.Membership.Members...), Load: core.Membership.Load}
		core.mergeMembership(applied)
		b.revision = applied.Revision
		prepared.cityLoad = &cityLoadPublication{revision: applied.Revision, load: core.Load}
		prepared.rows = append(prepared.rows, NewSelectedAccountResponse(s.serviceToken, SAReplicateMembership, applied.marshal()))
	}
	core.Publication.retainNextLoad()
	if len(prepared.rows) == 0 {
		core.Publication.commit(prepared)
		return nil
	}
	return prepared
}

// Queue insertion serializes the context allocation. Other immediate producers
// keep their existing transactional reservations; this does not assert native
// monotonic context order across arbitrary concurrent command producers.
func (s *Session) flushSelectedAccountPublication(ctx context.Context, core *selectedAccountCore) error {
	return s.flushPreparedSelectedAccountPublication(ctx, core, nil)
}

func (s *Session) flushPreparedSelectedAccountPublication(ctx context.Context, core *selectedAccountCore, expected *selectedAccountPreparedPublication) error {
	queued, err := s.queueSelectedAccountPublication(ctx, core, expected)
	if err != nil {
		return err
	}
	if queued == nil {
		return s.resumeStartupAfterLoad(ctx, core)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.connectionDone():
		return net.ErrClosed
	case err := <-queued.done:
		if err != nil {
			return err
		}
		if startup := queued.prepared.startup; startup != nil && !startup.written.Load() {
			s.mu.Lock()
			if core.Publication.prepared == queued.prepared {
				queued.prepared.enqueued = false
			}
			s.mu.Unlock()
			return fmt.Errorf("%w: compound startup write lost its world owner", errStoryStreamPending)
		}
		s.mu.Lock()
		rejected := queued.prepared.rejected
		s.mu.Unlock()
		if rejected != nil {
			return rejected
		}
		return s.resumeStartupAfterLoad(ctx, core)
	}
}

type selectedAccountQueuedPublication struct {
	done     <-chan error
	prepared *selectedAccountPreparedPublication
}

func (s *Session) queuePreparedSelectedAccountPublication(ctx context.Context, core *selectedAccountCore, expected *selectedAccountPreparedPublication) (<-chan error, error) {
	queued, err := s.queueSelectedAccountPublication(ctx, core, expected)
	if queued == nil {
		return nil, err
	}
	return queued.done, err
}

func (s *Session) queueSelectedAccountPublication(ctx context.Context, core *selectedAccountCore, expected *selectedAccountPreparedPublication) (*selectedAccountQueuedPublication, error) {
	s.projectionMu.Lock()
	defer s.projectionMu.Unlock()
	s.mu.Lock()
	if s.selectedCore != core || s.closed.Load() || ctx.Err() != nil {
		s.mu.Unlock()
		return nil, ctx.Err()
	}
	p := &core.Publication
	if p.ctx == nil {
		p.ctx, p.cancel = context.WithCancel(ctx)
	}
	ctx = p.ctx
	if ctx.Err() != nil {
		s.mu.Unlock()
		return nil, ctx.Err()
	}
	if expected != nil && p.prepared != expected {
		s.mu.Unlock()
		return nil, nil
	}
	prepared := s.prepareSelectedAccountPublicationLocked(core)
	if prepared != nil && prepared.rejected != nil {
		s.mu.Unlock()
		return nil, prepared.rejected
	}
	if prepared == nil || prepared.enqueued {
		s.mu.Unlock()
		return nil, nil
	}
	if !p.leaving {
		if err := core.prepareCityResultEvent(prepared, s.serviceToken); err != nil {
			s.mu.Unlock()
			return nil, err
		}
		if err := core.prepareActivityPlayerEntry(prepared); err != nil {
			s.mu.Unlock()
			return nil, err
		}
	}
	if !p.leaving && prepared.startup == nil && prepared.data.load != nil && prepared.loadPrepared && core.Load == prepared.data.load.after && core.Load.GoalPhase == 0 {
		if core.MissionPublishing {
			s.scheduleSelectedAccountPublication(ctx, core)
			s.mu.Unlock()
			return nil, nil
		}
		if err := s.prepareCompoundLoadStartupLocked(core, prepared); err != nil {
			s.mu.Unlock()
			return nil, err
		}
	}
	var rows []SelectedAccountResponse
	if prepared.startup != nil {
		// Contexts, world samples and bodies belong to this exact operation.
		// Retrying its all-or-error write cannot prepare a different startup.
		rows = clonePublicationRows(prepared.rows)
	}
	if prepared.initial && len(prepared.rows) == 0 {
		// This is enqueue, not prepare: the shared initializer allocates both
		// response contexts and sensor sequence exactly once. A failed write
		// retries these frozen bodies with new response contexts below.
		if s.restorationWire().responseContext > math.MaxUint32-4 {
			s.mu.Unlock()
			return nil, fmt.Errorf("selected-account response context exhausted")
		}
		var err error
		rows, err = s.publishSelectedAccountCoreLocked(s.serviceToken)
		if err != nil {
			s.mu.Unlock()
			return nil, err
		}
		if len(rows) == 0 {
			p.commit(prepared)
			s.scheduleSelectedAccountPublication(ctx, core)
			s.mu.Unlock()
			return nil, nil
		}
		prepared.rows = clonePublicationRows(rows)
		// Auxiliary initialization has no shared-room owner. Observe its
		// retained wire state under the same core lock as materialization;
		// an old asynchronous batch must not observe into a replacement core.
		for _, row := range rows {
			s.restorationWire().observe(row)
		}
	}
	if rows == nil && uint64(len(prepared.rows)) > uint64(math.MaxUint32-s.restorationWire().responseContext) {
		s.mu.Unlock()
		return nil, fmt.Errorf("selected-account response context exhausted")
	}
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	receipt := &selectedAccountPublicationReceipt{ctx: ctx, core: core, generation: s.resourceJoinGeneration, prepared: prepared}
	if rows == nil {
		rows = make([]SelectedAccountResponse, len(prepared.rows))
		for i, row := range prepared.rows {
			rows[i] = s.restorationWire().generatedResponse(row.ServiceToken, row.RowKind, row.Body)
		}
	}
	done := make(chan error, 1)
	prepared.finished = make(chan struct{})
	receipt.finished = prepared.finished
	prepared.enqueued = true
	s.mu.Unlock()
	// Inputs already committed these semantic state changes. Re-observing this
	// older frozen snapshot would rewind newer membership/global state. Only the
	// write receipt below is deferred; ordinary immediate observations are intact.
	messages := selectedAccountResponseBatch(rows)
	if len(messages) == 0 {
		s.mu.Lock()
		finishPublicationWrite(receipt.finished)
		if s.selectedCore == core && p.prepared == prepared && prepared.finished == receipt.finished {
			prepared.enqueued = false
		}
		s.mu.Unlock()
		return nil, fmt.Errorf("selected-account publication produced no outbound messages")
	}
	messages[len(messages)-1].selectedPublication = receipt
	err := s.enqueueBatchLocked(ctx, messages, done)
	s.mu.Lock()
	if err != nil {
		finishPublicationWrite(receipt.finished)
	}
	if s.selectedCore == core {
		if err != nil && p.prepared == prepared && prepared.finished == receipt.finished {
			prepared.enqueued = false
		}
		s.scheduleSelectedAccountPublication(ctx, core)
	}
	s.mu.Unlock()
	return &selectedAccountQueuedPublication{done: done, prepared: prepared}, err
}

func (s *Session) failSelectedAccountPublication(receipt *selectedAccountPublicationReceipt) {
	if receipt == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	finishPublicationWrite(receipt.finished)
	if s.selectedCore == receipt.core && s.resourceJoinGeneration == receipt.generation && receipt.core.Publication.prepared == receipt.prepared && receipt.prepared.finished == receipt.finished {
		receipt.prepared.enqueued = false
	}
}

func (s *Session) commitSelectedAccountPublication(receipt *selectedAccountPublicationReceipt) {
	if receipt == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	defer finishPublicationWrite(receipt.finished)
	if s.selectedCore == receipt.core && s.resourceJoinGeneration == receipt.generation && !s.closed.Load() {
		p := &receipt.core.Publication
		if receipt.entryOnly {
			receipt.core.noteActivityEntryMembership(receipt.prepared)
			// A canceled waiter does not cancel a completed write. Leave the
			// intent for ordinary traffic rather than creating its scheduler
			// from that already canceled request context.
			if receipt.ctx.Err() == nil {
				s.scheduleSelectedAccountPublication(receipt.ctx, receipt.core)
			}
			return
		}
		if receipt.baseline {
			if p.loadBaseline != receipt.prepared {
				return
			}
			p.loadBaseline = nil
			receipt.core.noteActivityEntryMembership(receipt.prepared)
			receipt.core.noteCityLoadPublished(receipt.writtenCityLoad())
			if receipt.core.City != nil {
				p.startup = true
			}
			if p.ctx != nil {
				s.scheduleSelectedAccountPublication(p.ctx, receipt.core)
			}
			return
		}
		if p.prepared != receipt.prepared || receipt.prepared.finished != receipt.finished {
			return
		}
		if startup := receipt.prepared.startup; startup != nil {
			if !startup.written.Load() {
				// The whole transport burst finished but its exact world
				// receipt was rejected. The waiter may already be canceled.
				// Retain recovery input, stop this invalid operation's timer,
				// and surface rejection on explicit attempts instead of retrying
				// a permanently superseded world forever.
				receipt.prepared.enqueued = false
				receipt.prepared.rejected = fmt.Errorf("%w: compound startup lost its world owner", errStoryStreamPending)
				startup.retired.Store(true)
				if p.timer != nil {
					p.timer.Stop()
					p.timer = nil
				}
				return
			}
			receipt.core.MissionPublishing = false
			if s.ownsSensorIdle(s.sensorIdle) {
				s.scheduleSensorIdle(s.sensorIdle)
			}
		}
		if entity := receipt.prepared.entity; entity != nil {
			if !entity.commit(s) {
				receipt.prepared.enqueued = false
				receipt.prepared.rejected = fmt.Errorf("entity withdrawal lost its source lifetime")
				if p.timer != nil {
					p.timer.Stop()
					p.timer = nil
				}
				return
			}
		}
		receipt.prepared.written = true
		p.commit(receipt.prepared)
		receipt.core.noteActivityEntryMembership(receipt.prepared)
		receipt.core.ActivityEvents.acknowledge(receipt.prepared.events)
		receipt.core.acknowledgeActivityEntryEvents(receipt.prepared.events)
		if receipt.prepared.data.load != nil && receipt.prepared.loadPrepared && receipt.core.Load == receipt.prepared.data.load.after {
			receipt.core.noteCityLoadPublished(receipt.writtenCityLoad())
			receipt.core.Publication.startup = true
		}
		if receipt.core.Publication.pending.urgent && receipt.core.Publication.timer != nil {
			receipt.core.Publication.timer.Stop()
			receipt.core.Publication.timer = nil
		}
		s.scheduleSelectedAccountPublication(receipt.ctx, receipt.core)
	}
}

// Caller holds Session.mu. Retiring this core cancels its scheduling ownership.
func (p *selectedAccountPublication) stopScheduling() {
	p.continuation = nil
	if p.cancel != nil {
		p.cancel()
	}
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
}

func (p *selectedAccountPublication) stop() {
	p.stopScheduling()
	p.initial = false
	p.recovery = nil
	p.loadBaseline = nil
	p.startup = false
	p.entry = false
	p.loadBacklog = nil
	p.pending = selectedAccountPublicationData{}
	p.prepared = nil
}

// Immediate producers may have prepared an older row before another input
// arrived. Consume only pending fields at or before the outgoing revision;
// newer demand remains queued. Global kinds absent from the batch remain due.
func (p *selectedAccountPublication) reconcileImmediate(delta towerMembership, globals map[SelectedAccountKind]bool) towerMembership {
	var earlier *towerMembership
	if prepared := p.prepared; prepared != nil && !prepared.enqueued && prepared.data.load == nil && prepared.entity == nil && len(prepared.events) == 0 {
		data := prepared.data
		changed := false
		if data.membership != nil && data.membership.Revision <= delta.Revision {
			earlier, data.membership = data.membership, nil
			data.urgent = false
			changed = true
		}
		kept := uncoveredGlobals(data, delta.Revision, globals)
		changed = changed || len(kept) != len(data.globals)
		data.globals = kept
		if changed {
			p.prepared = nil
			if data.membership != nil {
				if p.pending.membership != nil {
					mergeTowerMembership(data.membership, *p.pending.membership)
				}
				p.pending.membership = data.membership
				p.pending.urgent = p.pending.urgent || data.urgent
			}
			if p.pending.globals == nil {
				p.pending.globals, p.pending.globalRevision = data.globals, data.globalRevision
			}
		}
	}
	if pending := p.pending.membership; pending != nil && pending.Revision <= delta.Revision {
		if earlier == nil {
			earlier = pending
		} else {
			mergeTowerMembership(earlier, *pending)
		}
		p.pending.membership, p.pending.urgent = nil, false
	}
	p.pending.globals = uncoveredGlobals(p.pending, delta.Revision, globals)
	if earlier != nil {
		mergeTowerMembership(earlier, delta)
		delta = *earlier
	}
	if p.continuation == nil && !p.initial && !p.startup && !p.entry && p.recovery == nil && p.prepared == nil && p.pending.membership == nil && len(p.pending.globals) == 0 && p.pending.load == nil && p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	return delta
}

func uncoveredGlobals(data selectedAccountPublicationData, revision uint32, covered map[SelectedAccountKind]bool) []SelectedAccountResponse {
	if data.globalRevision > revision {
		return data.globals
	}
	var remaining []SelectedAccountResponse
	for _, row := range data.globals {
		if !covered[row.RowKind] {
			remaining = append(remaining, row)
		}
	}
	return remaining
}

// This is the existing body-only legacy publication boundary. Decode once to
// reconcile deferred typed state before queueing; callers retain their original
// application batch and their own pre-write versus post-write observation rule.
// Caller holds projectionMu. Bodies are replaced in the actual outgoing slice.
func (s *Session) reconcileImmediateSelectedAccountResponses(rows []SelectedAccountResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reconcileImmediateSelectedAccountResponsesLocked(rows)
}

// Caller holds projectionMu and Session.mu.
func (s *Session) reconcileImmediateSelectedAccountResponsesLocked(rows []SelectedAccountResponse) {
	core := s.selectedCore
	if core == nil {
		return
	}
	globals := make(map[SelectedAccountKind]bool)
	for _, row := range rows {
		if row.RowKind == SAGlobalActivityState || row.RowKind == 2 {
			globals[row.RowKind] = true
		}
	}
	for i, row := range rows {
		if row.RowKind != SAReplicateMembership {
			continue
		}
		if membership, ok := decodeTowerMembership(row.Body); ok {
			membership = core.Publication.reconcileImmediate(membership, globals)
			rows[i].Body = membership.marshal()
		}
	}
}

// Caller holds projectionMu. Attach entry eligibility to the whole write of
// the actual reconciled membership, including immediate Tower/Strike batches.
// Existing baseline/queued receipts already carry this obligation themselves.
func (s *Session) prepareImmediateActivityEntryReceipts(ctx context.Context, rows []SelectedAccountResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prepareImmediateActivityEntryReceiptsLocked(ctx, rows)
}

// Caller holds projectionMu and Session.mu, including frozen story preparation.
func (s *Session) prepareImmediateActivityEntryReceiptsLocked(ctx context.Context, rows []SelectedAccountResponse) error {
	core := s.selectedCore
	if core == nil || core.Publication.leaving {
		return nil
	}
	for i, row := range rows {
		if row.RowKind != SAReplicateMembership || row.selectedPublication != nil {
			continue
		}
		membership, ok := decodeTowerMembership(row.Body)
		if !ok {
			return fmt.Errorf("entry receipt has invalid outgoing membership")
		}
		prepared := &selectedAccountPreparedPublication{data: selectedAccountPublicationData{membership: &membership}}
		if err := core.prepareActivityPlayerEntry(prepared); err != nil {
			return err
		}
		if prepared.entryBinding != nil {
			rows[i].selectedPublication = &selectedAccountPublicationReceipt{
				ctx: ctx, core: core, generation: s.resourceJoinGeneration,
				prepared: prepared, entryOnly: true,
			}
		}
	}
	return nil
}
