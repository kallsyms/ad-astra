package bap

import (
	"context"
	"encoding/binary"
	"fmt"
)

// Frozen mission effects have their own receipts, separate from selected-
// account coordinator output. Settle them through the existing delivery path
// before retiring this owner. A failed write leaves the exact plan and role
// available for retry; a late successful receipt is recognized without resend.
func (s *Session) settleDepartedStoryWorldEffects(ctx context.Context, core *selectedAccountCore, generation uint64) error {
	if core == nil || core.Story == nil || core.Role == SelectedAccountPrimaryStream {
		return nil
	}
	a := s.missionInstance()
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for id, plan := range a.storyPending {
		owned := false
		for _, owner := range plan.owners {
			if owner.target != s {
				continue
			}
			if owner.core != core || owner.generation != generation {
				return fmt.Errorf("departure changed frozen mission owner")
			}
			owned = true
		}
		if !owned {
			continue
		}
		if err := a.deliverStoryPlan(ctx, id, plan); err != nil {
			return err
		}
		if a.storyPending[id] != nil {
			return fmt.Errorf("%w: departure still owes frozen mission output", errStoryStreamPending)
		}
	}
	return nil
}

// An acknowledged guest C0e ends its durable participation and socket role
// together. A fresh reservation can then admit the same account without
// resuming the intentionally retired core. Both admission and departure use
// the owning main's publication lock and the group's activity lock.
func (s *Session) retireMissionGuestAfterLeave(ctx context.Context, main *Session, core *selectedAccountCore, generation uint64) (bool, error) {
	if core.Role != SelectedAccountPrimaryStream || !core.MissionParticipantRecorded {
		return false, nil
	}
	a, group := core.MissionProjection, core.MissionGroup
	if main == nil || a == nil || group == nil || s.server == nil || s.server.Store == nil {
		return true, fmt.Errorf("mission guest departure lost its investment or room owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if main.missionInstance() != a || a.isRetired() || a.sockets[0] != nil && a.sockets[0] != s {
		return true, fmt.Errorf("mission guest departure is not the current primary")
	}
	s.mu.Lock()
	current := s.selectedCore == core && s.resourceJoinGeneration == generation && !s.closed.Load() &&
		s.resourceServiceOwned && s.resourceJoin != nil && s.resourceJoin.Identity == core.Join.Identity &&
		s.resourceJoin.ServiceToken == core.Join.ServiceToken
	s.mu.Unlock()
	main.mu.Lock()
	lease, leased := main.activityServiceLeases[s.id]
	current = current && leased && lease.Session == s && lease.Generation == generation &&
		lease.Role == core.Role && binary.BigEndian.Uint64(lease.Token[:]) == core.Join.ServiceToken &&
		main.resourceActivity.Generation == generation && main.resourceActivity.Selection == core.Selection
	main.mu.Unlock()
	group.mu.Lock()
	room := group.rooms[core.MissionRoomKey]
	slot := core.MissionGroupSlot
	current = current && room != nil && room.primary && room.cores[s] == core &&
		slot >= 0 && slot < len(room.currentStreams) && room.currentStreams[slot] == s &&
		group.mains[a] == main && group.admitted[a]
	group.mu.Unlock()
	if !current {
		return true, fmt.Errorf("mission guest departure lost its exact admitted reservation")
	}
	account, character, owned := a.ownerIdentity()
	if !owned {
		return true, fmt.Errorf("mission guest departure lost its owned character")
	}
	if err := s.server.Store.DepartGameParticipant(ctx, a.instanceID(), account, character); err != nil {
		return true, err
	}
	s.retireOwnedPeerPublicationLocked(main, core, generation)
	if !s.clearSelectedAccountCoreIfOwned(core, generation) {
		return true, fmt.Errorf("mission guest departure lost its selected-account core")
	}
	if a.sockets[0] == s {
		a.sockets[0] = nil
	}
	s.mu.Lock()
	s.activity, s.restorationSocket = nil, 0
	s.mu.Unlock()
	main.mu.Lock()
	delete(main.activityServiceLeases, s.id)
	main.mu.Unlock()
	return true, nil
}

// Ordinary C0e ends an auxiliary's admission after its publication has drained.
// Its transport may remain open briefly, but the retired core cannot provide
// identity or authority for a later closed-owner replacement. Detach that exact
// role so a fresh authenticated service uses normal authored scene admission.
// Unexpected transport loss retains its core and the existing recovery path.
// Checkpoint peer reset is handled before this method and keeps its role/lease.
func (s *Session) retireSelectedAccountAfterLeave(core *selectedAccountCore, generation uint64) bool {
	if core == nil || core.Story == nil || core.Role == SelectedAccountPrimaryStream {
		return s.retireSelectedAccountCoreIfOwned(core, generation)
	}
	main := s.associatedMain()
	if main == nil {
		return false
	}
	// Admission, role binding and publication use this same order. Holding the
	// publication lock across core retirement and role detachment prevents a
	// fresh C15 from observing an occupied role whose old core is already nil.
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	a := main.missionInstance()
	if a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	s.mu.Lock()
	role, bound := s.restorationSocket, s.activity
	valid := s.selectedCore == core && s.resourceJoinGeneration == generation &&
		!s.closed.Load() && !core.PeerWithdrawn && !core.MissionPublishing && core.DeferredMissionSnapshot == nil &&
		s.resourceServiceOwned &&
		s.resourceJoinRole == core.Role && s.resourceJoin != nil &&
		s.resourceJoin.Identity == core.Join.Identity && s.resourceJoin.ServiceToken == core.Join.ServiceToken &&
		core.Role == SelectedAccountCurrentWorldStream
	if bound != nil {
		valid = valid && a == bound && !a.retired && role >= 2 && role <= len(a.sockets) &&
			a.sockets[role-1] == s
		if a != nil {
			if _, resetting := a.checkpoint.auxiliaryReloads[s]; resetting {
				valid = false
			}
			// A new effect could have been prepared after the earlier drain.
			// Never detach a role with an exact outstanding immutable owner.
			for _, plan := range a.storyPending {
				for _, owner := range plan.owners {
					if owner.target == s {
						valid = false
					}
				}
			}
		}
	}
	s.mu.Unlock()
	if bound == nil {
		// An unbound public-world manager has no story role to release. Its
		// authenticated open transport supports C0e followed by C03 using the
		// same service lease; preserve that established admission behavior.
		s.retireOwnedPeerPublicationLocked(main, core, generation)
		return s.clearSelectedAccountCoreIfOwned(core, generation)
	}
	main.mu.Lock()
	lease, exists := main.activityServiceLeases[s.id]
	valid = valid && exists && lease.Session == s && lease.Generation == generation &&
		lease.Role == core.Role && binary.BigEndian.Uint64(lease.Token[:]) == core.Join.ServiceToken &&
		main.resourceActivity.Generation == generation && main.resourceActivity.Selection == core.Selection
	main.mu.Unlock()
	if !valid {
		return false
	}
	s.retireOwnedPeerPublicationLocked(main, core, generation)
	if !s.clearSelectedAccountCoreIfOwned(core, generation) {
		return false
	}
	if bound != nil {
		a.sockets[role-1] = nil
		s.mu.Lock()
		s.activity, s.restorationSocket = nil, 0
		s.mu.Unlock()
	}
	main.mu.Lock()
	// Only this admission's already validated lease is retired. Late cleanup
	// cannot remove a fresh service stored under another session identity.
	if main.activityServiceLeases[s.id] == lease {
		delete(main.activityServiceLeases, s.id)
	}
	main.mu.Unlock()
	return true
}
