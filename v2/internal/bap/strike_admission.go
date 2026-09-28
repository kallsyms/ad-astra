package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

// Each private/public strike world has its own membership, reservations and
// shared scene. The activity mutex protects this state. Enabled by
// ExperimentalStrikePeers; per-peer transport state stays on Session.
type strikeAdmissionState struct {
	membership  towerMembership
	reserved    [strikeFireteamSize][]byte
	identity    worldAuthority
	host        *Session
	guests      map[*Session]int
	allocated   [entityMaskBytes]byte
	playerSense [20]*towerPlayerSense
}

func (s *Session) strikeAdmission() *strikeAdmissionState {
	a := s.missionInstance()
	if a == nil || a.kind != "devils-lair" || s.server == nil || !s.server.ExperimentalStrikePeers || s.restorationSocket < 1 || s.restorationSocket > 2 {
		return nil
	}
	return &a.strikeAdmission[s.restorationSocket-1]
}

func (a *strikeAdmissionState) delta(m towerMembership) towerMembership {
	m.Groups = a.membership.Groups
	m.Revision = a.membership.Revision + 1
	mergeTowerMembership(&a.membership, m)
	return m
}

func (a *strikeAdmissionState) reserve(data []byte) (towerMembership, bool, error) {
	generation, ids, ok := decodeTowerReservations(data)
	if !ok {
		return towerMembership{}, false, fmt.Errorf("invalid strike peer reservation")
	}
	// Native 273ff8 -> 13db80 copies membership+4, the group generation,
	// not the S0b update revision or a request sequence number.
	if generation != a.membership.Groups || len(a.membership.Slots[0].Identity) != 40 {
		return towerMembership{}, false, nil
	}
	reserved := a.reserved
	var m towerMembership
	mask := uint32(1)
	if a.membership.Counters[1] != nil {
		mask = *a.membership.Counters[1]
	}
	for _, id := range ids {
		if bytes.Equal(id[:8], make([]byte, 8)) {
			return towerMembership{}, false, fmt.Errorf("empty strike peer identity")
		}
		slot := -1
		for i := 0; i < strikeFireteamSize; i++ {
			existing := reserved[i]
			if i == 0 {
				existing = a.membership.Slots[0].Identity
			}
			if len(existing) == 40 && bytes.Equal(existing[:8], id[:8]) {
				if !bytes.Equal(existing[:32], id[:32]) {
					return towerMembership{}, false, fmt.Errorf("strike peer network identity collision")
				}
				slot = i
				break
			}
		}
		if slot == -1 {
			for i := 1; i < strikeFireteamSize; i++ {
				if mask&(1<<i) == 0 {
					slot = i
					break
				}
			}
		}
		if slot == -1 {
			return towerMembership{}, false, fmt.Errorf("strike fireteam reservation capacity exceeded")
		}
		if slot == 0 || reserved[slot] != nil {
			continue // native caches by the first eight identity bytes (1dac78)
		}
		reserved[slot] = append([]byte(nil), id...)
		m.Slots[slot].Identity = reserved[slot]
		mask |= 1 << slot
	}
	// Commit the entire batch only after capacity and collision validation.
	a.reserved = reserved
	m.Counters[1] = &mask
	return a.delta(m), true, nil
}

func (a *strikeAdmissionState) release(data []byte) (towerMembership, bool, error) {
	if len(data) != 16 {
		return towerMembership{}, false, fmt.Errorf("invalid strike peer release")
	}
	if binary.BigEndian.Uint32(data) != a.membership.Groups {
		return towerMembership{}, false, nil
	}
	for slot, id := range a.reserved {
		if id == nil || !bytes.Equal(id[:8], data[8:]) {
			continue
		}
		if p := a.membership.Counters[0]; p != nil && *p&(1<<slot) != 0 {
			return towerMembership{}, false, nil
		}
		a.reserved[slot] = nil
		mask := *a.membership.Counters[1] &^ (1 << slot)
		m := towerMembership{}
		m.Slots[slot].Identity = make([]byte, 40)
		m.Slots[slot].Authority = releasedTowerAuthority()
		m.Counters[1] = &mask
		return a.delta(m), true, nil
	}
	return towerMembership{}, false, nil
}

// Caller holds the activity lock. This intercepts only reservation and
// identity-only updates; scene/bubble transitions retain their typed handlers.
func (s *Session) handleStrikeAdmission(ctx context.Context, req SelectedAccountRequest, ordinal int, requestContext uint32) (bool, error) {
	a := s.strikeAdmission()
	if a == nil {
		return false, nil
	}
	if handled, err := s.handleStrikeWorld(ctx, a, req); handled || err != nil {
		return handled, err
	}
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok {
		return false, nil
	}
	var m towerMembership
	var send bool
	var err error
	switch req.Kind {
	case SARequestPeerReservation:
		m, send, err = a.reserve(data)
	case SAReleasePeerReservation:
		m, send, err = a.release(data)
	case SAClientAuthoritativeDataUpdate:
		d, valid := decodeWorldAuthority(data)
		if !valid || d.WorldPresent || d.ExtraState != nil || d.GoalState != nil || (len(d.Identity) == 0 && len(d.IdentityArrays) == 0) {
			return false, nil
		}
		mergeWorldAuthority(&a.identity, d)
		m.Slots[0].Authority = &d
		m, send = a.delta(m), true
	default:
		return false, nil
	}
	if err != nil || !send {
		return true, err
	}
	s.mu.Lock()
	r := s.restorationWire().response(req.ServiceToken, SAReplicateMembership, m.marshal())
	s.mu.Unlock()
	s.traceSelectedAccountResolution(req, ordinal, requestContext, "strike_host_admission", []SelectedAccountResponse{r})
	if err := s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r}); err != nil {
		return true, err
	}
	return true, s.publishStrikeRows(ctx, []SelectedAccountResponse{r}, false)
}
