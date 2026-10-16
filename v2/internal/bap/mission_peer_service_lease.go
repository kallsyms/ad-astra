package bap

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// Native fireteam guests can open C03 directly, without C06 service selection.
// Their C03 claims the current host's issued manager token and exact C0c nonce.
// The caller already validated this connection's selected account/character and
// holds its main.resourcePublishMu. Manager identity and this account's service
// role remain independent, including overlapping source/target world managers.
func (s *Session) claimReservedMissionServiceLease(main *Session, join SelectedAccountJoin) error {
	s.mu.Lock()
	owned := s.resourceServiceOwned
	s.mu.Unlock()
	if owned {
		return nil
	}
	a := main.missionInstance()
	if a == nil || a.playerLimit() < 2 {
		return nil
	}
	if s.server == nil || !s.server.RequireAuthentication {
		return nil // Detached historical codecs retain their explicit role binding.
	}
	if s.authenticatedAccountID == "" || s.authenticatedAccountID != main.authenticatedAccountID {
		return fmt.Errorf("direct mission join has no authenticated investment owner")
	}
	main.mu.Lock()
	selection, generation := main.resourceActivity.Selection, main.resourceActivity.Generation
	main.mu.Unlock()
	if selection != a.selection || generation == 0 || a.group == nil {
		return fmt.Errorf("direct mission join belongs to a retired selection")
	}
	g := a.group
	g.mu.Lock()
	slot, reserved := g.slots[a]
	var roomKey string
	var roomGeneration uint32
	var primary bool
	if !a.retired && reserved {
		for key, room := range g.rooms {
			if room.host == nil || room.host.closed.Load() || room.cores[room.host] == nil ||
				!g.admitted[room.cores[room.host].MissionProjection] || room.admissionToken == 0 || room.admissionToken != join.ServiceToken ||
				room.state.Counters[1] == nil || *room.state.Counters[1]&(1<<slot) == 0 ||
				!bytes.Equal(room.state.Slots[slot].Identity, join.Identity.Marshal()) || !room.primary && !g.admitted[a] {
				continue
			}
			occupied := false
			for peer, peerSlot := range room.streams {
				occupied = occupied || peerSlot == slot && peer != s && !peer.closed.Load()
			}
			if occupied {
				continue
			}
			if roomKey != "" {
				g.mu.Unlock()
				return fmt.Errorf("direct mission join matches multiple authenticated managers")
			}
			roomKey, roomGeneration, primary = key, room.state.Groups, room.primary
		}
	}
	g.mu.Unlock()
	if roomKey == "" {
		return fmt.Errorf("direct mission join does not claim its live authenticated host reservation")
	}
	var token [8]byte
	binary.BigEndian.PutUint64(token[:], join.ServiceToken)
	main.mu.Lock()
	defer main.mu.Unlock()
	role := main.nextActivityServiceRoleLocked(generation)
	if primary && role != SelectedAccountPrimaryStream || !primary && role != SelectedAccountCurrentWorldStream {
		return fmt.Errorf("direct mission manager does not match this account's live service roles")
	}
	if main.activityServiceLeases == nil {
		main.activityServiceLeases = make(map[string]activityServiceLease)
	}
	main.activityServiceLeases[s.id] = activityServiceLease{Session: s, Generation: generation, Token: token, Role: role,
		MissionRoomKey: roomKey, MissionRoomGeneration: roomGeneration}
	s.mu.Lock()
	s.serviceToken, s.resourceServiceOwned = token, true
	s.resourceJoinGeneration, s.resourceJoinRole = generation, role
	s.mu.Unlock()
	return nil
}
