package bap

import (
	"context"
	"encoding/binary"
	"fmt"
)

// A membership loss invalidates entity ownership independently of the peer's
// transport. Retail resets/queries survivors before assigning abandoned slots
// (September 11 Tower frames 2084..2186 and migration frames 15865..15935).
type towerRecovery struct {
	query   uint32
	waiting map[*Session]bool
	owned   [entityMaskBytes]byte
}

// 80800a58.root.7 seeds the replication epoch at join.
// The supported 398-byte success result has this byte at bit0xbf2. Retail
// Tower joins at epochs6b/7b precede S2a advances to6c/7c respectively.
func towerJoinResultEpoch(body []byte, epoch byte) ([]byte, error) {
	if len(body) != 398 {
		return nil, fmt.Errorf("unsupported Tower join-result length %d", len(body))
	}
	out := append([]byte(nil), body...)
	writeMSBUintBits(out, 0xbf2, 8, uint64(epoch))
	return out, nil
}

func (a *towerInstance) publishRows(ctx context.Context, kind SelectedAccountKind, body []byte) error {
	a.mu.Lock()
	var peers []*Session
	for peer := range a.streams {
		peers = append(peers, peer)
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
		host.mu.Lock()
		host.towerBubble.epoch++
		body := append([]byte{host.towerBubble.epoch}, mask...)
		body = append(body, 0xa0) // authority kind 1, biased by four, three bits.
		row := host.towerBubble.response(host.serviceToken, 0x17, body)
		host.mu.Unlock()
		if err := a.publishToPeer(ctx, host, []SelectedAccountResponse{row}); err != nil {
			return true, err
		}
		return true, a.publishMigratedSensors(ctx)
	case 0x1a:
		if len(data) != entityMaskBytes+1 {
			return true, fmt.Errorf("invalid Tower purge request")
		}
		r := newBubbleReader(data)
		authorityKind := r.u(3)
		mask := readOpaqueBits(r, entityMaskBytes*8)
		if !r.padding() {
			return true, fmt.Errorf("invalid Tower purge padding")
		}
		a.mu.Lock()
		host := a.world
		a.mu.Unlock()
		if s != host {
			return true, nil
		}
		host.mu.Lock()
		host.towerBubble.epoch++
		epoch := host.towerBubble.epoch
		host.mu.Unlock()
		var w SchemaBitWriter
		w.WriteUint(authorityKind, 3)
		w.WriteUint(uint64(epoch), 8)
		writeOpaqueBits(&w, mask, entityMaskBytes*8)
		return true, a.publishRows(ctx, 0x18, w.Bytes())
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
		var w SchemaBitWriter
		w.WriteUint(uint64(b.sensorEpoch), 8)
		w.WriteBit(true)
		for _, o := range owners {
			w.WriteBit(o.owner == identity && identity != 0)
		}
		w.WriteBit(true)
		w.WriteBit(false)
		for _, o := range owners {
			w.WriteBit(true)
			w.WriteUint(o.owner, 64)
			w.WriteBit(true)
			w.WriteUint(uint64(o.generation), 16)
			w.WriteBit(o.ready)
		}
		b.sensorSequence++
		w.WriteUint(uint64(b.sensorSequence), 32)
		w.WriteBit(false)
		w.WriteBit(false)
		row := b.response(peer.serviceToken, 5, w.Bytes())
		peer.mu.Unlock()
		if err := a.publishToPeer(ctx, peer, []SelectedAccountResponse{row}); err != nil {
			return err
		}
	}
	return nil
}
