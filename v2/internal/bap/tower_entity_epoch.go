package bap

import (
	"context"
	"time"
)

// S2a advances the entity epoch without changing entity ownership. Native
// 0x92f034 dispatches to 0x8e5738, which requires exactly current+1 (byte wrap).
// S17 permits current or current+1; S18 also requires exactly current+1. A
// private claim therefore needs an epoch-only barrier on all other streams.
type EntityReplicationEpoch struct {
	Epoch  uint8
	Failed bool
}

func (e EntityReplicationEpoch) marshal() []byte {
	failed := byte(0)
	if e.Failed {
		failed = 1
	}
	return []byte{e.Epoch, failed}
}

// Callers hold room.events throughout reservation and publication. Never derive
// a room transition from one stream's private claim/fragment counter.
func (a *towerInstance) currentEntityEpoch() byte {
	a.mu.Lock()
	if a.entityEpoch != nil {
		epoch := *a.entityEpoch
		a.mu.Unlock()
		return epoch
	}
	world := a.world
	a.mu.Unlock()
	var epoch byte
	if world != nil {
		world.mu.Lock()
		epoch = world.towerBubble.epoch
		world.mu.Unlock()
	}
	a.mu.Lock()
	if a.entityEpoch == nil {
		a.entityEpoch = &epoch
	}
	epoch = *a.entityEpoch
	a.mu.Unlock()
	return epoch
}

func (a *towerInstance) reserveEntityEpoch() byte {
	a.currentEntityEpoch()
	a.mu.Lock()
	defer a.mu.Unlock()
	(*a.entityEpoch)++
	return *a.entityEpoch
}

// Complete a reserved room transition even if its initiating stream leaves.
// Each recipient has a bounded write and retains state only after its receipt.
// A recipient with ambiguous delivery is retired before any later transition.
func (a *towerInstance) publishEntityEpochRows(ctx context.Context, peer *Session, rows []SelectedAccountResponse) error {
	if len(rows) == 0 {
		return nil
	}
	delivery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := peer.enqueueSelectedAccountResponsesAndWait(delivery, rows, false); err != nil {
		peer.closeTowerGeneration()
		if peer.conn != nil {
			_ = peer.conn.Close()
		}
		return err
	}
	peer.observeSelectedAccountResponses(rows)
	return nil
}

func (a *towerInstance) publishEntityEpochExcept(ctx context.Context, kind SelectedAccountKind, body []byte, exclude *Session) {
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
		// Failure retires this recipient; finish the reserved epoch for every
		// surviving recipient instead of leaving a partially advanced room.
		_ = a.publishEntityEpochRows(ctx, peer, []SelectedAccountResponse{row})
	}
}

func (a *towerInstance) publishEpochBarrier(ctx context.Context, epoch byte, claimant *Session) error {
	a.publishEntityEpochExcept(ctx, 0x2a, (EntityReplicationEpoch{Epoch: epoch}).marshal(), claimant)
	return nil
}
