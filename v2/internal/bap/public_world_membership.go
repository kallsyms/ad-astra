package bap

import (
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// Caller holds the source's admission locks. The owner token is an issued
// auxiliary service in this selection, not an arbitrary client supplied ID.
func (s *Session) validatePublicWorldReferences(core *selectedAccountCore, authority worldAuthority) error {
	if core == nil {
		return fmt.Errorf("world reference lost admission")
	}
	if core.Catalog == "" {
		return nil
	}
	for _, reference := range []*worldReference{authority.Current, authority.Requested} {
		if reference == nil || reference.Index < 0 {
			continue
		}
		if _, err := destinationPackageScene(core.Catalog, reference.Index); err != nil {
			return err
		}
		peer := reference.Peer
		if peer == nil {
			continue
		}
		if len(peer.Record) != 0 {
			descriptor, err := worldwire.ParseJoinDescriptor(peer.Record)
			if err != nil {
				return err
			}
			if err := validateClientPeer(descriptor.Peer); err != nil {
				return err
			}
		}
		if peer.Owner == 0 {
			continue
		}
		if grouped, err := s.validateMissionGroupWorldOwner(core, reference); grouped || err != nil {
			if err != nil {
				return err
			}
			continue
		}
		main := s.associatedMain()
		if main == nil {
			return fmt.Errorf("world reference has no investment owner")
		}
		main.mu.Lock()
		var owner *Session
		for _, lease := range main.activityServiceLeases {
			if lease.Generation == s.resourceJoinGeneration && lease.Role != SelectedAccountPrimaryStream && binary.BigEndian.Uint64(lease.Token[:]) == peer.Owner {
				owner = lease.Session
				break
			}
		}
		main.mu.Unlock()
		if owner == nil || owner.closed.Load() {
			return fmt.Errorf("world peer owner has no live auxiliary lease")
		}
		if owner != s {
			owner.mu.Lock()
		}
		ownerCore := owner.selectedCore
		owned := ownerCore != nil && ownerCore.PlayerCharacterKey == core.PlayerCharacterKey && owner.resourceJoinGeneration == s.resourceJoinGeneration
		if owner != s {
			owner.mu.Unlock()
		}
		if !owned {
			return fmt.Errorf("world peer owner does not match admitted character")
		}
		if core.PublicWorld != nil {
			core.PublicWorld.mu.Lock()
			previous := core.PublicWorld.Owners[reference.Index]
			core.PublicWorld.mu.Unlock()
			if previous.session != nil && !previous.matches(owner, ownerCore) && !previous.session.closed.Load() {
				return fmt.Errorf("world reference conflicts with scene owner")
			}
		}
	}
	return nil
}

// Current/requested world references supply the live connection descriptor and
// its service owner. Native membership stores that same descriptor and token in
// the corresponding bubble member; the historical Tail/Name labels are retained
// by the shared membership codec. Caller holds the admitted session lock.
func (s *Session) projectPublicMemberPeers(core *selectedAccountCore, delta *towerMembership) error {
	if core.Catalog == "" {
		return nil
	}
	slot, ok := core.localMembershipGroup()
	if !ok {
		return fmt.Errorf("public membership has no unique admitted group")
	}
	authority := core.Membership.Slots[slot].Authority
	if authority == nil {
		return nil
	}
	for _, reference := range []*worldReference{authority.Current, authority.Requested} {
		if reference == nil || reference.Index < 0 {
			continue
		}
		for i := range core.Membership.Members {
			member := &core.Membership.Members[i]
			if member.Index != reference.Index {
				continue
			}
			member.Kind = reference.Kind
			if reference.Peer != nil && reference.Peer.Owner != 0 && len(reference.Peer.Record) > 0 {
				if _, err := worldwire.ParseJoinDescriptor(reference.Peer.Record); err != nil {
					return fmt.Errorf("invalid live public peer descriptor: %w", err)
				}
				member.Name = append([]byte(nil), reference.Peer.Record...)
				member.Tail = reference.Peer.Owner
			}
		}
	}
	delta.Members = append([]bubbleMember(nil), core.Membership.Members...)
	s.towerBubble.members = append([]bubbleMember(nil), core.Membership.Members...)
	return nil
}
