package bap

import (
	"context"
	"fmt"
)

// Room events serialize admission, membership and crossing operations. Use the
// same reference reconciliation as the solo manager, retaining other members'
// references and keeping each client's scene lifetime separate.
func (s *Session) updateSharedTowerAuthority(ctx context.Context, a *towerInstance, slot int, auth worldAuthority, token [8]byte) error {
	a.initializeSensorOwnership()
	for _, ref := range []*worldReference{auth.Current, auth.Requested} {
		if ref != nil && ref.Index >= 0 {
			if _, err := towerPackageScene(ref.Index); err != nil {
				return err
			}
		}
	}
	a.mu.Lock()
	prior := cloneMembershipDelta(a.state)
	a.mu.Unlock()
	current := prior.Slots[slot].Authority
	if current == nil {
		current = &worldAuthority{}
	}
	mergeWorldAuthority(current, auth)
	refs := towerBubbleState{localGroup: slot, members: prior.Members}
	for _, member := range prior.Members {
		if member.Index >= 0 && member.Unknown20&(1<<slot) != 0 {
			refs.memberVersion = member.GroupStates[slot]
			break
		}
	}
	if current.Current != nil {
		refs.current = &current.Current.bubbleReference
	}
	if current.Requested != nil {
		refs.requested = &current.Requested.bubbleReference
	}
	if current.Flags != nil {
		refs.memberVersion = *current.Flags
	}
	refs.reconcileMembers(auth.State)
	delta := towerMembership{}
	delta.Slots[slot].Authority = &auth
	if !sameBubbleMembers(refs.members, prior.Members) {
		delta.Members, delta.Load = refs.members, prior.Load
	}

	s.mu.Lock()
	b := &s.towerBubble
	if b.sharedScene == nil {
		b.sharedScene = &bubbleReference{Index: -1}
		if b.active && b.current != nil {
			previous := *b.current
			b.sharedScene = &previous
		}
	}
	oldCurrent := b.sharedScene
	committed := auth.Current != nil && auth.Current.Index >= 0
	crossing := b.crossed || committed && oldCurrent.Index >= 0 && oldCurrent.Index != auth.Current.Index
	needsScene := !b.snapshotSent || committed && oldCurrent.Index != auth.Current.Index
	index := int32(24)
	if refs.current != nil && refs.current.Index >= 0 {
		index = refs.current.Index
	}
	s.mu.Unlock()
	var body []byte
	if needsScene {
		var err error
		body, err = towerBubbleSensorSnapshot(index)
		if err == nil {
			body, err = a.playerScene(body, -1)
		}
		if err == nil && crossing {
			body, _, err = filterSensorRecords(body, func(key StorySensorKey) bool {
				return key.Key != 0x40aebf90 && key.Key != 0xf2d88bd0
			})
		}
		if err != nil {
			return err
		}
	}
	if err := a.emitMembership(ctx, delta); err != nil {
		return err
	}
	s.mu.Lock()
	b.admittedGroup, b.localGroup = true, slot
	if auth.Current != nil {
		ref := auth.Current.bubbleReference
		b.setCurrent(&ref)
		b.active = committed
		if !committed {
			b.sharedScene = &bubbleReference{Index: -1}
		}
	}
	if auth.Requested != nil {
		ref := auth.Requested.bubbleReference
		b.requested = &ref
	}
	if auth.Flags != nil {
		b.memberVersion = *auth.Flags
	}
	b.members = refs.members
	if len(body) == 0 {
		s.mu.Unlock()
		return a.reconcileSensorOwnership(ctx)
	}
	// The source's nonempty release owns a purge barrier. A new Current may
	// precede that purge; retain its scene until the matching claim is observed.
	if b.handoff && !b.purgeReceived {
		b.setPendingScene(body)
		b.handoff = false
		s.mu.Unlock()
		return a.reconcileSensorOwnership(ctx)
	}
	s.mu.Unlock()
	a.releaseSensorBarrier(s)
	if err := a.reconcileSensorOwnership(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	next := *b
	rows := []SelectedAccountResponse{next.sensorResponse(token, body)}
	b.responseContext, b.sensorSequence = next.responseContext, next.sensorSequence
	s.mu.Unlock()
	if err := s.enqueueSelectedAccountResponsesAndWait(ctx, rows, false); err != nil {
		return err
	}
	s.mu.Lock()
	b.sensorOwners, b.sensorReleased = next.sensorOwners, next.sensorReleased
	b.snapshotSent, b.handoff = true, false
	if committed {
		ref := auth.Current.bubbleReference
		b.sharedScene = &ref
	}
	s.mu.Unlock()
	s.observeSelectedAccountResponses(rows)
	return nil
}

// Shared releases use the common source/claim/purge machine. Replace only its
// solo membership envelope with the room's admitted slot and broadcast that
// delta after the source's ordered withdrawal/claim write succeeds.
func (s *Session) handleSharedTowerCrossingControl(ctx context.Context, a *towerInstance, slot int, req SelectedAccountRequest, data []byte) (bool, error) {
	if req.Kind != 0x19 && req.Kind != 0x20 && req.Kind != 0x1a {
		return false, nil
	}
	a.initializeSensorOwnership()
	epoch := a.currentEntityEpoch()
	s.mu.Lock()
	b := &s.towerBubble
	if req.Kind == 0x1a && len(b.entityReleases) == 0 {
		s.mu.Unlock()
		return false, nil // Host migration has its separate recovery claim.
	}
	next := *b
	next.epoch = epoch
	next.entityReleases = cloneEntityReleases(b.entityReleases)
	var rows []SelectedAccountResponse
	var member *towerMembership
	var scene []byte
	if req.Kind == 0x1a {
		purge, err := parseEntityAuthorityPurge(data)
		if err != nil {
			s.mu.Unlock()
			return true, err
		}
		next.epoch++
		rows = append(rows, next.response(req.ServiceToken, 0x18, purge.acknowledgement(next.epoch)))
		next.acknowledgeEntityPurge(purge)
		if next.purgeReceived && next.pendingScene != nil {
			scene = next.pendingScene
			next.setPendingScene(nil)
		}
	} else {
		mask, err := parseEntityAuthorityMask(data, req.Kind == 0x19)
		if err != nil {
			s.mu.Unlock()
			return true, err
		}
		rows = next.entityAuthorityResponses(req.ServiceToken, mask, req.Kind == 0x20)
	}
	b.responseContext, b.sensorSequence = next.responseContext, next.sensorSequence
	s.mu.Unlock()
	if next.epoch != epoch {
		a.reserveEntityEpoch()
		if req.Kind == 0x1a {
			a.publishEntityEpochExcept(ctx, 0x18, rows[0].Body, s)
		} else {
			if err := a.publishEpochBarrier(ctx, next.epoch, s); err != nil {
				return true, err
			}
		}
	}
	a.mu.Lock()
	for i := range rows {
		if rows[i].RowKind != SAReplicateMembership {
			continue
		}
		delta := towerMembership{Revision: a.state.Revision + 1, Groups: a.state.Groups}
		delta.Slots[slot].Authority = &worldAuthority{Current: &worldReference{bubbleReference: *next.current}}
		rows[i].Body = delta.marshal()
		member = &delta
	}
	a.mu.Unlock()
	if err := a.publishEntityEpochRows(ctx, s, rows); err != nil {
		return true, err
	}
	s.mu.Lock()
	if s.closed.Load() {
		s.mu.Unlock()
		return true, fmt.Errorf("tower crossing outlived its stream")
	}
	b.commitEntityAuthority(next)

	s.mu.Unlock()
	if member != nil {
		// The originating stream already received this revision in correct
		// map-withdrawal / membership / claim order.
		a.mu.Lock()
		mergeTowerMembership(&a.state, *member)
		a.mu.Unlock()
		if err := a.publishMembership(ctx, *member, s); err != nil {
			return true, err
		}
	}

	a.mu.Lock()
	for index, released := range next.sensorReleased {
		if released && a.sensorOwnership[index].owner == next.sensorOwner {
			a.sensorOwnership[index].enabled = false
		}
	}
	a.mu.Unlock()
	if scene != nil {
		a.releaseSensorBarrier(s)
	}
	if err := a.reconcileSensorOwnership(ctx); err != nil {
		return true, err
	}
	if scene != nil {
		s.mu.Lock()
		row := b.sensorResponse(req.ServiceToken, scene)
		s.mu.Unlock()
		if err := s.enqueueSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row}, false); err != nil {
			return true, err
		}
		s.mu.Lock()
		b.snapshotSent = true
		if b.current != nil {
			ref := *b.current
			b.sharedScene = &ref
		}
		s.mu.Unlock()
		s.observeSelectedAccountResponses([]SelectedAccountResponse{row})
	}
	return true, nil
}
