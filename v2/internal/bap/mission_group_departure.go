package bap

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"time"
)

// The exact core, rather than a TCP socket or character alone, owns this room
// admission. The caller holds Session.mu; no other Session lock is acquired.
func (s *Session) retireMissionGroupStreamLocked(core *selectedAccountCore) bool {
	if core == nil || core.MissionGroup == nil {
		return false
	}
	g := core.MissionGroup
	g.mu.Lock()
	room := g.rooms[core.MissionRoomKey]
	if room == nil || room.cores[s] != core {
		g.mu.Unlock()
		return false
	}
	slot := room.streams[s]
	delete(room.streams, s)
	delete(room.cores, s)
	delete(room.epochReady, s)
	bit := uint32(1) << slot
	for index, mask := range room.state.Counters {
		if mask != nil && index != 1 {
			room.state.Counters[index] = resourcePointer(*mask &^ bit)
		}
	}
	room.state.Slots[slot].Authority = clearedTowerAuthority()
	room.state.Slots[slot].DisconnectReason = resourcePointer(towerDisconnectRemoved)
	room.state.Members = append([]bubbleMember(nil), room.state.Members...)
	for index := range room.state.Members {
		room.state.Members[index].Unknown20 &^= bit
		room.state.Members[index].GroupStates[slot] = 0
	}
	room.releaseDepartedReservation(slot)
	room.state.Revision++
	if room.host == s {
		room.host = nil
		bestSlot := 20
		for peer, candidate := range room.streams {
			if !peer.closed.Load() && candidate < bestSlot {
				room.host, bestSlot = peer, candidate
			}
		}
		if room.host != nil {
			room.state.Groups++
			room.state.Owner = append([]byte(nil), room.state.Slots[bestSlot].Identity[:8]...)
		}
	}
	if core.Role == SelectedAccountPrimaryStream {
		for view, candidate := range g.slots {
			if candidate == slot {
				g.admitted[view] = false
			}
		}
		view := core.MissionProjection
		viewSlot, known := g.slots[view]
		if known && view != nil && view.group == g && viewSlot == slot {
			room.departedPrimaries[slot] = missionPrimaryDeparture{activity: view, core: core,
				identity: core.Join.Identity, generation: room.state.Groups}
		}
		if g.slots[g.host] == slot {
			for _, view := range g.participants {
				if g.admitted[view] && !view.retired {
					g.host = view
					break
				}
			}
		}
	}
	if len(g.participants) > 1 {
		if g.pendingMembership == nil {
			g.pendingMembership = make(map[*missionReplicationRoom]towerMembership)
		}
		g.pendingMembership[room] = cloneMembershipDelta(room.state)
	}
	g.mu.Unlock()
	g.startMembershipPublisher(context.Background())
	return true
}

// Caller holds group.mu after retiring the exact core and clearing its connected
// bit. A host's deferred C0d applies only to the reservation lifetime it observed;
// a new host generation or renewed C0c must retain its own authorization.
func (room *missionReplicationRoom) releaseDepartedReservation(slot int) {
	pending := room.deferredRelease[slot]
	room.deferredRelease[slot] = nil
	bit := uint32(1) << slot
	if pending == nil || pending.Host != room.host || pending.Generation != room.state.Groups ||
		pending.ReservationRevision != room.reservationRevision[slot] || !bytes.Equal(pending.Identity[:], room.state.Slots[slot].Identity) ||
		room.state.Counters[0] != nil && *room.state.Counters[0]&bit != 0 || room.state.Counters[1] == nil || *room.state.Counters[1]&bit == 0 {
		return
	}
	room.state.Counters[1] = resourcePointer(*room.state.Counters[1] &^ bit)
	room.state.Slots[slot] = reusableTowerGroup()
}

func (s *Session) departMissionTransport() {
	main := s.associatedMain()
	if main != nil {
		main.resourcePublishMu.Lock()
		defer main.resourcePublishMu.Unlock()
	}
	s.mu.Lock()
	core := s.selectedCore
	retired := s.retireMissionGroupStreamLocked(core)
	activity := s.activity
	s.mu.Unlock()
	if s.role == "main" && activity != nil {
		activity.leaveMissionGroup()
		retired = true
	}
	if retired && activity != nil && (s.role == "main" || core != nil && core.Role == SelectedAccountPrimaryStream) && s.server != nil && s.server.Store != nil {
		owner := strings.SplitN(activity.owner, "/", 2)
		if len(owner) == 2 {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := s.server.Store.DepartGameParticipant(ctx, activity.id, owner[0], owner[1])
			cancel()
			if err != nil {
				slog.Warn("mission participant departure persistence failed", "instance_id", activity.id, "error", err)
			}
		}
	}
}
