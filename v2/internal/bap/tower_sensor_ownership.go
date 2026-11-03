package bap

import (
	"context"
	"encoding/binary"
	"time"
)

// Room events serialize this ledger. A stream's enabled mask is only its local
// projection: copying the host's mask into a guest would create two simulators.
func (a *towerInstance) initializeSensorOwnership() {
	a.mu.Lock()
	if a.sensorOwnership != nil {
		a.mu.Unlock()
		return
	}
	host := a.world
	a.mu.Unlock()
	host.mu.Lock()
	owners := host.towerBubble.sensorOwners
	host.mu.Unlock()
	a.mu.Lock()
	if a.sensorOwnership == nil {
		a.sensorOwnership = &owners
	}
	a.mu.Unlock()
}

// Keep an existing resident simulator when possible. A requested scene is not
// loaded yet and cannot displace the current resident. Domain authority remains
// with the world host; map authority follows current scene residency.
func (a *towerInstance) reconcileSensorOwnership(ctx context.Context) error {
	a.initializeSensorOwnership()
	a.mu.Lock()
	owners := *a.sensorOwnership
	type participant struct {
		peer     *Session
		identity uint64
		slot     int
	}
	var peers []participant
	var residents [64][]participant
	for peer, slot := range a.streams {
		group := a.state.Slots[slot]
		if peer.closed.Load() || len(group.Identity) != 40 {
			continue
		}
		member := participant{peer, binary.BigEndian.Uint64(group.Identity[:8]), slot}
		peers = append(peers, member)
		if group.Authority == nil || group.Authority.Current == nil || group.Authority.Current.Ordinal < 0 {
			continue
		}
		if index, ok := sensorSlotForBubble(group.Authority.Current.Index); ok {
			residents[index] = append(residents[index], member)
		}
	}
	for index, candidates := range residents {
		if len(candidates) == 0 {
			continue
		}
		chosen := candidates[0]
		for _, candidate := range candidates {
			if candidate.identity == owners[index].owner {
				chosen = candidate
				break
			}
			if candidate.slot < chosen.slot {
				chosen = candidate
			}
		}
		if owners[index].owner != chosen.identity || !owners[index].enabled {
			owners[index].owner = chosen.identity
			owners[index].generation++
			owners[index].enabled = true
		}
	}
	*a.sensorOwnership = owners
	members := append([]bubbleMember(nil), a.state.Members...)
	membersChanged := false
	for index := range members {
		member := &members[index]
		mapSlot, valid := sensorSlotForBubble(member.Index)
		if !valid {
			continue
		}
		for _, peer := range peers {
			if peer.identity == owners[mapSlot].owner && member.Unknown20&(1<<peer.slot) != 0 && member.Group != int8(peer.slot) {
				member.Group = int8(peer.slot)
				member.Flags++
				membersChanged = true
				break
			}
		}
	}
	load := append([]byte(nil), a.state.Load...)
	a.mu.Unlock()
	if membersChanged {
		if err := a.emitMembership(ctx, towerMembership{Members: members, Load: load}); err != nil {
			return err
		}
	}
	// Revoke all previous owners first. Opposite-direction crossings must not
	// briefly grant both peers authority over the same map.
	for _, revoke := range []bool{true, false} {
		for _, member := range peers {
			peer := member.peer
			peer.mu.Lock()
			b := &peer.towerBubble
			next := b.sensorOwners
			changed := false
			for index, owner := range owners {
				enabled := owner.enabled && owner.owner == member.identity && !b.sensorReleased[index]
				if revoke {
					if next[index].enabled && !enabled {
						next[index].enabled = false
						changed = true
					}
				} else {
					owner.enabled = enabled
					if next[index] != owner {
						next[index] = owner
						changed = true
					}
				}
			}
			if !changed {
				peer.mu.Unlock()
				continue
			}
			ownership := &SensorOwnershipDelta{State: &SensorOwnershipState{}}
			for index, owner := range next {
				ownership.Changed[index] = owner.enabled
				ownership.State.Slots[index] = SensorOwner{Peer: resourcePointer(owner.owner), Generation: resourcePointer(owner.generation), Ready: owner.ready}
			}
			b.reserveSensorSequence(time.Now())
			body, err := marshalSensorStream(SensorStreamHeader{Epoch: b.sensorEpoch, Ownership: ownership, Sequence: b.sensorSequence}, nil)
			row := b.response(peer.serviceToken, SASensorAuthUpdate, body)
			peer.mu.Unlock()
			if err != nil {
				return err
			}
			if err := a.publishToPeer(ctx, peer, []SelectedAccountResponse{row}); err != nil {
				return err
			}
		}
	}
	return nil
}

// Shared source release is an entity barrier, not a permanent right to reclaim
// the source map. Another resident may now own it. Restore through the ledger.
func (a *towerInstance) releaseSensorBarrier(s *Session) {
	s.mu.Lock()
	for index := range s.towerBubble.sensorReleased {
		s.towerBubble.sensorReleased[index] = false
	}
	s.mu.Unlock()
}
