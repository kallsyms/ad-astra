package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// A normal Orbis join-in-progress can deliver the host's C0c before the
// guest's same-selection Director callback. Keep that reserved view until
// C03 validates the guest's full identity and exact live manager token.
func (s *Session) retainReservedMissionSelection(ctx context.Context, a *activityInstance, launchContext uint32) (bool, error) {
	limit := a.playerLimit()
	if s.activityBuild() != bapwire.ClientBuildOrbis56578 || limit < 2 {
		return false, nil
	}
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	s.mu.Lock()
	current := s.activity == a && s.resourceActivity.Selection == a.selection && s.resourceActivity.Generation != 0 &&
		!s.resourceActivity.CharacterDeselected && !s.closed.Load()
	s.mu.Unlock()
	g := a.missionGroup()
	if !current || g == nil {
		return false, nil
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return false, err
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return false, err
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return false, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	slot, reserved := g.slots[a]
	if !reserved || slot < 0 || slot >= limit || a.isRetired() || g.host == a || g.mains[a] != s ||
		g.admitted[a] || a.owner != account.ID+"/"+character.ID {
		return false, nil
	}
	room := g.rooms["primary"]
	if room == nil || !room.primary || room.host == nil || room.host.closed.Load() || room.admissionToken == 0 {
		return false, nil
	}
	hostCore := room.cores[room.host]
	if hostCore == nil || hostCore.MissionProjection != g.host || !g.admitted[g.host] {
		return false, nil
	}
	bit := uint32(1) << slot
	if room.state.Counters[1] == nil || *room.state.Counters[1]&bit == 0 ||
		room.state.Counters[0] != nil && *room.state.Counters[0]&bit != 0 ||
		room.reservationRevision[slot] == 0 || room.departedPrimaries[slot].core != nil || room.deferredRelease[slot] != nil {
		return false, nil
	}
	identity, err := ParseSelectedAccountJoinIdentity(room.state.Slots[slot].Identity)
	if err != nil || accountKey == 0 || characterKey == 0 || identity.AccountKey != accountKey || identity.CharacterKey != characterKey {
		return false, nil
	}
	s.mu.Lock()
	s.activityLaunchContext = launchContext
	s.mu.Unlock()
	return true, nil
}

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
	if s.server == nil {
		return nil // Detached historical codecs retain their explicit role binding.
	}
	if s.server.RequireAuthentication {
		if s.authenticatedAccountID == "" || s.authenticatedAccountID != main.authenticatedAccountID {
			return fmt.Errorf("direct mission join has no authenticated investment owner")
		}
	} else {
		if len(s.server.LocalAccountBindings) == 0 {
			return nil // Legacy single-account codecs do not gain a peer lease.
		}
		// Explicit local IP bindings are a supported harness policy, not
		// authentication. Both transports must retain the same resolved DB
		// account; a metrics ID without that binding is insufficient.
		account := s.server.LocalAccountBindings[connectionHost(s.remote)]
		if account == "" || account != s.registryAccountID() || account != main.registryAccountID() ||
			main.server == nil || main.server.LocalAccountBindings[connectionHost(main.remote)] != account {
			return fmt.Errorf("direct mission join has no explicit local investment binding")
		}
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
				return fmt.Errorf("direct mission join matches multiple authorized managers")
			}
			roomKey, roomGeneration, primary = key, room.state.Groups, room.primary
		}
	}
	g.mu.Unlock()
	if roomKey == "" {
		return fmt.Errorf("direct mission join does not claim its live host reservation")
	}
	var token [8]byte
	binary.BigEndian.PutUint64(token[:], join.ServiceToken)
	main.mu.Lock()
	role := main.nextActivityServiceRoleLocked(generation)
	if primary && role != SelectedAccountPrimaryStream || !primary && role != SelectedAccountCurrentWorldStream {
		main.mu.Unlock()
		return fmt.Errorf("direct mission manager does not match this account's live service roles")
	}
	if main.activityServiceLeases == nil {
		main.activityServiceLeases = make(map[string]activityServiceLease)
	}
	main.activityServiceLeases[s.id] = activityServiceLease{Session: s, Generation: generation, Token: token, Role: role,
		MissionRoomKey: roomKey, MissionRoomGeneration: roomGeneration}
	main.mu.Unlock()
	s.mu.Lock()
	s.serviceToken, s.resourceServiceOwned = token, true
	s.resourceJoinGeneration, s.resourceJoinRole = generation, role
	s.mu.Unlock()
	return nil
}
