package bap

import (
	"bytes"
	"context"
	"fmt"
)

// A matching C20 can finish an explicit C15 withdrawal as one owned operation.
// The old source slot is retained independently of the now-negative Current.
// Empty releases with no pending member delta keep their existing map-only path.
type selectedAccountEntityPublication struct {
	mask   EntityAuthorityMask
	wire   *towerBubbleState
	next   towerBubbleState
	source uint8
	before towerBubbleState
}

func (e *selectedAccountEntityPublication) valid(s *Session) bool {
	b, before := s.restorationWire(), &e.before
	if b != e.wire || b.sensorEpoch != before.sensorEpoch || b.epoch != before.epoch || b.claimEpochStarted != before.claimEpochStarted {
		return false
	}
	if b.sensorOwners != before.sensorOwners || b.sensorReleased != before.sensorReleased || b.handoff != before.handoff || b.crossed != before.crossed || b.purgeReceived != before.purgeReceived {
		return false
	}
	if !bytes.Equal(b.pendingScene, before.pendingScene) || b.pendingDestinationScene != before.pendingDestinationScene {
		return false
	}
	if b.current == nil || before.current == nil {
		if b.current != nil || before.current != nil {
			return false
		}
	} else if *b.current != *before.current {
		return false
	}
	if len(b.entityReleases) != len(before.entityReleases) {
		return false
	}
	for slot, old := range before.entityReleases {
		now := b.entityReleases[slot]
		if now == nil || !sameEntityAuthorityRelease(now, old) {
			return false
		}
	}
	return true
}

func (e *selectedAccountEntityPublication) commit(s *Session) bool {
	if !e.valid(s) {
		return false
	}
	e.wire.commitEntityAuthority(e.next)
	return true
}

// Session.mu and bubbleMu are held. Frozen/queued earlier publications are not
// rewritten. If no matching pending member exists, ordinary entity publication
// retains its existing behavior and cannot borrow another source's Current.
func (s *Session) prepareCompoundWithdrawalLocked(core *selectedAccountCore, token [8]byte, mask EntityAuthorityMask, abdicate bool) *selectedAccountPreparedPublication {
	if core == nil || !abdicate {
		return nil
	}
	p := &core.Publication
	if p.prepared != nil || p.pending.withdrawalSource == nil || *p.pending.withdrawalSource != mask.SourceMapSlot || p.pending.membership == nil {
		return nil
	}
	group, ok := core.localMembershipGroup()
	if !ok {
		return nil
	}
	authority := p.pending.membership.Slots[group].Authority
	if authority == nil || authority.Current == nil || authority.Current.Index >= 0 {
		return nil
	}
	b := s.restorationWire()
	slot := mask.SourceMapSlot
	if slot >= 64 || !b.sensorOwners[slot].enabled || b.sensorOwners[slot].owner != b.sensorOwner {
		return nil
	}
	scratch := *b
	// These temporary contexts are discarded; only enqueue reserves the real
	// response window after checking its complete row count.
	scratch.responseContext = 0
	next, rows := scratch.prepareEntityAuthority(token, mask, true)
	membership := cloneMembershipDelta(*p.pending.membership)
	var combined []SelectedAccountResponse
	inserted := false
	for _, row := range rows {
		combined = append(combined, row)
		if row.RowKind == SASensorAuthUpdate && !inserted {
			inserted = true
			combined = append(combined, NewSelectedAccountResponse(token, SAReplicateMembership, membership.marshal()))
		}
	}
	if !inserted {
		return nil
	}
	before := *b
	before.entityReleases = cloneEntityReleases(b.entityReleases)
	before.pendingScene = bytes.Clone(b.pendingScene)
	if b.current != nil {
		before.current = resourcePointer(*b.current)
	}
	entity := &selectedAccountEntityPublication{wire: b, next: next, source: slot, before: before, mask: mask}
	prepared := &selectedAccountPreparedPublication{data: selectedAccountPublicationData{membership: &membership, withdrawalSource: resourcePointer(slot)}, rows: combined, entity: entity}
	// World sampling belongs to preparation; framing contexts belong to enqueue.
	b.restoreSensorClock(next.sensorClock())
	p.pending.membership, p.pending.withdrawalSource, p.pending.urgent = nil, nil, false
	p.prepared = prepared
	return prepared
}

func (s *Session) validateSelectedAccountPublication(receipt *selectedAccountPublicationReceipt) error {
	if receipt != nil && receipt.prepared.checkpointClaim != nil {
		if err := receipt.prepared.checkpointClaim.validate(s, receipt); err != nil {
			return err
		}
	}
	if receipt != nil && receipt.prepared.checkpointRequested != nil {
		if err := receipt.prepared.checkpointRequested.validate(s, receipt); err != nil {
			return err
		}
	}
	if receipt == nil || receipt.prepared.entity == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore != receipt.core || s.resourceJoinGeneration != receipt.generation || receipt.core.Publication.prepared != receipt.prepared || receipt.prepared.finished != receipt.finished {
		return fmt.Errorf("entity withdrawal publication lost its owner")
	}
	if !receipt.prepared.entity.valid(s) {
		receipt.prepared.rejected = fmt.Errorf("entity withdrawal source lifetime changed")
		if timer := receipt.core.Publication.timer; timer != nil {
			timer.Stop()
			receipt.core.Publication.timer = nil
		}
		return receipt.prepared.rejected
	}
	return nil
}

// Await the same prepared receipt without consuming another caller's writer
// result. Entity handlers hold bubbleMu while using this boundary, so a canceled
// earlier waiter cannot let later release/purge state overtake its queued write.

func (s *Session) awaitSelectedAccountPublication(ctx context.Context, core *selectedAccountCore, prepared *selectedAccountPreparedPublication) error {
	s.mu.Lock()
	generation := s.resourceJoinGeneration
	s.mu.Unlock()
	for {
		s.mu.Lock()
		if s.selectedCore != core || s.resourceJoinGeneration != generation || s.closed.Load() {
			s.mu.Unlock()
			return fmt.Errorf("pending publication lost its owner")
		}
		if prepared.written {
			s.mu.Unlock()
			return nil
		}
		if core.Publication.prepared != prepared {
			s.mu.Unlock()
			return fmt.Errorf("pending publication was superseded")
		}
		finished, enqueued, rejected := prepared.finished, prepared.enqueued, prepared.rejected
		s.mu.Unlock()
		if rejected != nil {
			return rejected
		}
		if !enqueued {
			queued, err := s.queueSelectedAccountPublication(ctx, core, prepared)
			if err != nil {
				return err
			}
			if queued == nil {
				continue
			}
			s.mu.Lock()
			finished = prepared.finished
			s.mu.Unlock()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-finished:
		}
		s.mu.Lock()
		written := prepared.written
		s.mu.Unlock()
		if !written {
			return fmt.Errorf("pending publication write did not commit")
		}
	}
}

// Replacement transfers semantic replication obligations, never an old wire
// pointer or connection-bearing membership. A fresh baseline establishes the
// new manager's source authority before these inputs are applied again.
type selectedAccountReplicationRecovery struct {
	current   *worldReference
	source    uint8
	mask      *EntityAuthorityMask
	processed [entityMaskBytes]byte
	globals   []SelectedAccountResponse
}

func retainReplicationRecovery(old *selectedAccountCore) *selectedAccountReplicationRecovery {
	p := &old.Publication
	var out selectedAccountReplicationRecovery
	if p.recovery != nil {
		out = *p.recovery
		out.current = cloneWorldReference(p.recovery.current)
		out.globals = clonePublicationRows(p.recovery.globals)
		if out.mask != nil {
			out.mask = resourcePointer(*out.mask)
		}
	}
	group, ok := old.localMembershipGroup()
	if !ok {
		return nil
	}
	prepared := p.prepared
	if prepared != nil && prepared.entity != nil && prepared.checkpointClaim == nil {
		e := prepared.entity
		out.source = e.source
		mask := e.mask
		out.mask = &mask
		out.current = cloneWorldReference(prepared.data.membership.Slots[group].Authority.Current)
		if prior := e.before.entityReleases[e.source]; prior != nil {
			out.processed = prior.claimed
		}
	} else if p.pending.withdrawalSource != nil && p.pending.membership != nil {
		out.source = *p.pending.withdrawalSource
		if authority := p.pending.membership.Slots[group].Authority; authority != nil {
			out.current = cloneWorldReference(authority.Current)
		}
	}
	if prepared != nil && len(prepared.data.globals) != 0 {
		out.globals = clonePublicationRows(prepared.data.globals)
	}
	for _, row := range p.pending.globals {
		replaced := false
		for i := range out.globals {
			if out.globals[i].RowKind == row.RowKind {
				out.globals[i] = clonePublicationRows([]SelectedAccountResponse{row})[0]
				replaced = true
				break
			}
		}
		if !replaced {
			out.globals = append(out.globals, clonePublicationRows([]SelectedAccountResponse{row})[0])
		}
	}
	if out.current == nil && len(out.globals) == 0 {
		return nil
	}
	return &out
}

func (s *Session) restoreReplicationRecoveryLocked(core *selectedAccountCore) {
	p := &core.Publication
	recovery := p.recovery
	if recovery == nil || p.prepared != nil {
		return
	}
	b := s.restorationWire()
	var delta towerMembership
	if recovery.current != nil {
		group, ok := core.localMembershipGroup()
		if !ok || recovery.mask != nil && (!b.sensorOwners[recovery.source].enabled || b.sensorOwners[recovery.source].owner != b.sensorOwner) {
			p.prepared = &selectedAccountPreparedPublication{rejected: fmt.Errorf("replacement withdrawal baseline lacks source authority")}
			return
		}
		current := recovery.current.bubbleReference
		b.setCurrent(&current)
		core.ClientSceneInitialized = false
		b.reconcileMembers(nil)
		delta = towerMembership{Revision: max(b.revision, core.Membership.Revision) + 1, Groups: core.Membership.Groups, Members: append([]bubbleMember(nil), b.members...), Load: core.Membership.Load}
		delta.Slots[group].Authority = &worldAuthority{Current: cloneWorldReference(recovery.current)}
		core.mergeMembership(delta)
		b.revision = delta.Revision
	}
	globals := clonePublicationRows(recovery.globals)
	for i := range globals {
		globals[i].ServiceToken = s.serviceToken
	}
	if recovery.current != nil {
		p.stageWithdrawal(delta, globals, recovery.source)
	} else {
		p.pending.globals = globals
		p.pending.globalRevision = core.Membership.Revision
	}
	if recovery.mask != nil {
		if b.entityReleases == nil {
			b.entityReleases = make(map[byte]*entityAuthorityRelease)
		}
		// The new manager's map ownership is a fresh baseline; entity bits already
		// processed in this world remain processed. Claim epoch comes from that new
		// admitted wire, not the old transport's frozen response.
		b.entityReleases[recovery.source] = &entityAuthorityRelease{entered: true, claimed: recovery.processed}
		s.prepareCompoundWithdrawalLocked(core, s.serviceToken, *recovery.mask, true)
	}
	p.recovery = nil
}
