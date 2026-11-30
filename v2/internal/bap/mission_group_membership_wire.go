package bap

import (
	"fmt"
	"math"
)

// The writer serializes every response on this connection. Membership's wire
// serial therefore follows successful writes, independently of when local
// loading and peer snapshots reserved their logical revisions.
func (s *Session) prepareMissionMembershipWireRows(rows []SelectedAccountResponse) (*selectedAccountCore, error) {
	g, room := s.missionGroupRoom()
	if g == nil || room == nil {
		return nil, nil
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.MissionGroup != g || s.closed.Load() {
		s.mu.Unlock()
		return nil, nil
	}
	revision := core.MembershipWireRevision
	var current, requested *bubbleReference
	if s.towerBubble.current != nil {
		copyRef := *s.towerBubble.current
		current = &copyRef
	}
	if s.towerBubble.requested != nil {
		copyRef := *s.towerBubble.requested
		requested = &copyRef
	}
	memberVersion := s.towerBubble.memberVersion
	loadBytes := core.Load.Marshal()
	s.mu.Unlock()

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.rooms[core.MissionRoomKey] != room || room.cores[s] != core {
		return nil, errStoryStreamPending
	}
	shared := len(g.participants) > 1
	canonical := cloneMembershipDelta(room.state)
	for index := range rows {
		row := &rows[index]
		if row.RowKind != SAReplicateMembership {
			continue
		}
		delta, ok := decodeTowerMembership(row.Body)
		if !ok {
			return nil, fmt.Errorf("invalid mission membership publication")
		}
		if shared && row.missionMembershipOrigin == missionMembershipPeerSnapshot {
			// An old queued snapshot must not become newer stale authority.
			// Refresh peer content now and preserve this recipient's own
			// separately ordered scene and load authority.
			delta = cloneMembershipDelta(canonical)
			delta.Slots[core.MissionGroupSlot] = towerGroup{}
			members := towerBubbleState{localGroup: core.MissionGroupSlot,
				current: current, requested: requested,
				memberVersion: memberVersion, members: delta.Members}
			members.reconcileMembers(nil)
			delta.Members, delta.Load = members.members, loadBytes
		}
		if shared && delta.Revision <= revision {
			if revision == math.MaxUint32 {
				return nil, fmt.Errorf("mission membership revision exhausted")
			}
			delta.Revision = revision + 1
		}
		revision = max(revision, delta.Revision)
		row.Body = delta.marshal()
	}
	// C0d echoes the serial the native client received, including recipient-local
	// publications. Reserve that clock before writing so a later reservation
	// always starts above every older prepared serial. Only the exact core's
	// successful-write high-water may authorize an incoming release.
	room.membershipSerialFloor = max(room.membershipSerialFloor, revision)
	return core, nil
}

// Receipt metadata records the serial actually written for that frozen load
// operation. The frozen command, own authority and load bytes stay unchanged;
// a failed transport write never reaches this method.
func (s *Session) commitMissionMembershipWireRows(core *selectedAccountCore, rows []SelectedAccountResponse) {
	if core == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore != core || s.closed.Load() {
		return
	}
	for _, row := range rows {
		if row.RowKind != SAReplicateMembership {
			continue
		}
		delta, ok := decodeTowerMembership(row.Body)
		if !ok {
			continue // Fully parsed before framing; retained for defensive callers.
		}
		core.MembershipWireRevision = max(core.MembershipWireRevision, delta.Revision)
		core.Membership.Revision = max(core.Membership.Revision, delta.Revision)
		s.towerBubble.revision = max(s.towerBubble.revision, delta.Revision)
		if row.missionMembershipOrigin == missionMembershipPeerSnapshot || row.missionMembershipOrigin == missionMembershipOwnedControl {
			retained := cloneMembershipDelta(delta)
			retained.Revision = max(core.Membership.Revision, delta.Revision)
			core.mergeMembership(retained)
			s.towerBubble.observe(row)
			s.towerBubble.revision = max(s.towerBubble.revision, retained.Revision)
		}
		if receipt := row.selectedPublication; receipt != nil && receipt.core == core && receipt.generation == s.resourceJoinGeneration {
			receipt.wireMembershipRevision = delta.Revision
		}
		if receipt := row.missionPublication; receipt != nil && row.missionMembershipOrigin == missionMembershipOwnedControl && receipt.core == core && receipt.generation == s.resourceJoinGeneration {
			receipt.membershipWireRevision.Store(delta.Revision)
		}
	}
}
