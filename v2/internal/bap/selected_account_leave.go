package bap

import (
	"context"
	"fmt"
)

// A peer leave finishes replication already owned by this admission. It does
// not start a new load, initialize a scene or resume a mission. The transport
// owns a queued write even if this caller is canceled; its existing receipt
// still decides whether that exact publication committed.
func (s *Session) leaveSelectedAccount(ctx context.Context, core *selectedAccountCore) error {
	main := s.associatedMain()
	reload := s.prepareCheckpointAuxiliaryReload(ctx, core)
	s.mu.Lock()
	if s.selectedCore != core || core == nil {
		s.mu.Unlock()
		return fmt.Errorf("leave lost its selected-account owner")
	}
	generation := s.resourceJoinGeneration
	p := &core.Publication
	p.leaving = true
	s.stopSensorIdle()
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	// These are future coordinator actions, not already prepared output.
	p.initial, p.startup, p.entry = false, false, false
	p.pending.load, p.loadBacklog = nil, nil
	if p.prepared != nil && p.prepared.initial && len(p.prepared.rows) == 0 {
		p.prepared = nil
	}
	s.mu.Unlock()
	for {
		s.mu.Lock()
		if s.selectedCore != core || s.resourceJoinGeneration != generation {
			s.mu.Unlock()
			return fmt.Errorf("leave publication outlived its selected-account owner")
		}
		// Recovery is an existing replication obligation. It can only use the
		// replacement source authority after that manager's baseline was written.
		if p.recovery != nil {
			if p.loadBaseline != nil || !core.Published {
				s.mu.Unlock()
				return fmt.Errorf("leave replication awaits replacement baseline")
			}
			s.restoreReplicationRecoveryLocked(core)
		}
		prepared := p.prepare(s.serviceToken)
		if prepared == nil {
			s.mu.Unlock()
			break
		}
		finished := prepared.finished
		var done <-chan error
		enqueued := prepared.enqueued
		s.mu.Unlock()
		if !enqueued {
			queued, err := s.queueSelectedAccountPublication(ctx, core, prepared)
			if err != nil {
				return err
			}
			if queued == nil {
				// A coordinator already in flight may have queued or committed
				// this snapshot. Recheck its exact owner and attempt above.
				continue
			}
			done = queued.done
		}
		if enqueued {
			if finished == nil {
				return fmt.Errorf("leave replication has no write completion")
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-finished:
			}
		} else {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case err := <-done:
				if err != nil {
					return err
				}
			}
		}
		s.mu.Lock()
		committed := s.selectedCore == core && s.resourceJoinGeneration == generation && prepared.written
		s.mu.Unlock()
		if !committed {
			return fmt.Errorf("leave replication did not commit to its owner")
		}
	}
	if reload != nil {
		return s.withdrawCheckpointAuxiliaryPeer(ctx, reload)
	}
	if err := s.settleDepartedStoryWorldEffects(ctx, core, generation); err != nil {
		return err
	}
	s.mu.Lock()
	var entityClaims *departedEntityAuthorityClaims
	if s.selectedCore == core && s.resourceJoinGeneration == generation {
		entityClaims = s.towerBubble.snapshotDepartedEntityClaims()
	}
	s.mu.Unlock()
	if err := s.leaveSharedTowerAfterPublication(core, generation); err != nil {
		return err
	}
	guest, err := s.retireMissionGuestAfterLeave(ctx, main, core, generation)
	if err != nil {
		return err
	}
	if !guest && !s.retireSelectedAccountAfterLeave(core, generation) {
		return fmt.Errorf("leave retirement lost its selected-account owner")
	}
	s.mu.Lock()
	if receipt := s.selectedDeparture; receipt != nil && receipt.core == core && receipt.generation == generation && s.selectedCore == nil {
		receipt.owner = main
		receipt.entityClaims = entityClaims
	}
	s.mu.Unlock()
	return nil
}
