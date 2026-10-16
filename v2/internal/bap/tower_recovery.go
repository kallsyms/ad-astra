package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"
)

// A membership loss invalidates entity ownership independently of the peer's
// transport. Retail resets/queries survivors before assigning abandoned slots
// (September 11 Tower frames 2084..2186 and migration frames 15865..15935).
type towerRecovery struct {
	query   uint32
	waiting map[*Session]bool
	owned   [entityMaskBytes]byte
}

// ReplicationEpoch is native 80800a58+194. Optional join profile fields
// can change its wire position, so decode the native object before updating it.
func towerJoinResultEpoch(body []byte, epoch byte) ([]byte, error) {
	result, err := ParseSelectedAccountJoinResult(body)
	if err != nil {
		return nil, err
	}
	result.ReplicationEpoch = epoch
	return result.Marshal()
}

func (a *towerInstance) publishRows(ctx context.Context, kind SelectedAccountKind, body []byte) error {
	return a.publishRowsExcept(ctx, kind, body, nil)
}

func (a *towerInstance) publishRowsExcept(ctx context.Context, kind SelectedAccountKind, body []byte, exclude *Session) error {
	a.mu.Lock()
	var peers []*Session
	for peer := range a.streams {
		if peer != exclude {
			peers = append(peers, peer)
		}
	}
	a.mu.Unlock()
	for _, peer := range peers {
		peer.mu.Lock()
		row := peer.towerBubble.response(peer.serviceToken, kind, append([]byte(nil), body...))
		peer.mu.Unlock()
		if err := a.publishToPeer(ctx, peer, []SelectedAccountResponse{row}); err != nil {
			return err
		}
	}
	return nil
}

func (a *towerInstance) beginRecovery(ctx context.Context) error {
	a.mu.Lock()
	a.authorityQuery++
	recovery := &towerRecovery{query: a.authorityQuery, waiting: map[*Session]bool{}}
	for peer := range a.streams {
		recovery.waiting[peer] = true
	}
	a.recovery = recovery
	a.mu.Unlock()
	body := make([]byte, 4)
	binary.BigEndian.PutUint32(body, recovery.query^0x80000000)
	return a.publishRows(ctx, 0x1b, body)
}

func (s *Session) handleTowerRecovery(ctx context.Context, a *towerInstance, kind SelectedAccountKind, data []byte) (bool, error) {
	switch kind {
	case 0x1c: // reset acknowledged: ask for that survivor's ownership masks.
		if len(data) != 4 {
			return true, fmt.Errorf("invalid Tower authority reset acknowledgement")
		}
		a.mu.Lock()
		recovery := a.recovery
		valid := recovery != nil && recovery.waiting[s] && binary.BigEndian.Uint32(data)^0x80000000 == recovery.query
		a.mu.Unlock()
		if !valid {
			return true, nil
		}
		s.mu.Lock()
		row := s.towerBubble.response(s.serviceToken, 0x1d, append([]byte(nil), data...))
		s.mu.Unlock()
		return true, a.publishToPeer(ctx, s, []SelectedAccountResponse{row})
	case 0x1e: // Per-bubble detail precedes the final aggregate; retain aggregate ownership.
		if len(data) != entityMaskBytes+5 {
			return true, fmt.Errorf("invalid Tower per-bubble authority report")
		}
		return true, nil
	case 0x1f:
		if len(data) != entityMaskBytes+4 {
			return true, fmt.Errorf("invalid Tower authority report")
		}
		a.mu.Lock()
		recovery := a.recovery
		if recovery == nil || !recovery.waiting[s] || binary.BigEndian.Uint32(data)^0x80000000 != recovery.query {
			a.mu.Unlock()
			return true, nil
		}
		delete(recovery.waiting, s)
		for i, b := range data[4:] {
			recovery.owned[i] |= b
		}
		if len(recovery.waiting) != 0 {
			a.mu.Unlock()
			return true, nil
		}
		mask := make([]byte, entityMaskBytes)
		for i, b := range a.allocated {
			mask[i] = b &^ recovery.owned[i]
		}
		host := a.world
		a.recovery = nil
		a.mu.Unlock()
		if host == nil {
			return true, nil
		}
		epoch := a.reserveEntityEpoch()
		if err := a.publishEpochBarrier(ctx, epoch, host); err != nil {
			return true, err
		}
		host.mu.Lock()
		claim := EntityAuthorityClaim{Epoch: epoch, UnknownKind: 4}
		copy(claim.Entities[:], mask)
		body, err := claim.marshal()
		if err != nil {
			host.mu.Unlock()
			return true, err
		}
		row := host.towerBubble.response(host.serviceToken, 0x17, body)
		host.mu.Unlock()
		if err := a.publishEntityEpochRows(ctx, host, []SelectedAccountResponse{row}); err != nil {
			return true, nil // The failed host is retired; survivors recover next.
		}
		a.mu.Lock()
		a.entityOwners.transfer(host, mask)
		a.mu.Unlock()
		if err := a.publishMigratedSensors(ctx); err != nil {
			return true, err
		}
		return true, a.reconcileSensorOwnership(ctx)
	case 0x1a:
		purge, err := parseEntityAuthorityPurge(data)
		if err != nil {
			return true, err
		}
		a.mu.Lock()
		host := a.world
		a.mu.Unlock()
		if s != host {
			return true, nil
		}
		epoch := a.reserveEntityEpoch()
		a.publishEntityEpochExcept(ctx, 0x18, purge.acknowledgement(epoch), nil)
		return true, nil
	}
	return false, nil
}

func (a *towerInstance) publishMigratedSensors(ctx context.Context) error {
	a.mu.Lock()
	owners := a.migratedSensors
	a.migratedSensors = nil
	peers := make(map[*Session]uint64)
	for peer, slot := range a.streams {
		if len(a.state.Slots[slot].Identity) == 40 {
			peers[peer] = binary.BigEndian.Uint64(a.state.Slots[slot].Identity[:8])
		}
	}
	a.mu.Unlock()
	if owners == nil {
		return nil
	}
	for peer, identity := range peers {
		peer.mu.Lock()
		b := &peer.towerBubble
		ownership := &SensorOwnershipDelta{State: &SensorOwnershipState{}}
		for i, owner := range owners {
			ownership.Changed[i] = owner.owner == identity && identity != 0
			ownership.State.Slots[i] = SensorOwner{
				Peer: resourcePointer(owner.owner), Generation: resourcePointer(owner.generation), Ready: owner.ready,
			}
		}
		b.reserveSensorSequence(time.Now())
		body, err := marshalSensorStream(SensorStreamHeader{Epoch: b.sensorEpoch, Ownership: ownership, Sequence: b.sensorSequence}, nil)
		if err != nil {
			peer.mu.Unlock()
			return err
		}
		row := b.response(peer.serviceToken, SASensorAuthUpdate, body)
		peer.mu.Unlock()
		if err := a.publishToPeer(ctx, peer, []SelectedAccountResponse{row}); err != nil {
			return err
		}
	}
	return nil
}
