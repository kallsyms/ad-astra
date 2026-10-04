package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

// Native274154 copies membership+4 (generation), membership+0 (revision),
// then the eight-byte hardware identity. Both counters identify the client's
// observed reservation lifetime, rather than authorizing a future replacement.
type towerReservationRelease struct {
	Generation uint32
	Revision   uint32
	HardwareID [8]byte
}

func parseTowerReservationRelease(body []byte) (towerReservationRelease, error) {
	if len(body) != 16 {
		return towerReservationRelease{}, fmt.Errorf("invalid Tower reservation release")
	}
	release := towerReservationRelease{Generation: binary.BigEndian.Uint32(body), Revision: binary.BigEndian.Uint32(body[4:])}
	copy(release.HardwareID[:], body[8:])
	return release, nil
}

type deferredTowerReservationRelease struct {
	Host                *Session
	Generation          uint32
	ReservationRevision uint32
	Identity            [40]byte
}

// Native2758a8 removes a cached MAC only after its C0d was sent AND the reserved
// bit disappears. A transport can remain alive after the host loses its peer;
// remember that C0d without evicting the active admission or requiring a retry.
func (s *Session) releaseTowerReservation(ctx context.Context, a *towerInstance, req SelectedAccountRequest) error {
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok {
		return fmt.Errorf("missing Tower reservation selector")
	}
	release, err := parseTowerReservationRelease(data)
	if err != nil {
		return err
	}
	a.mu.Lock()
	if a.world != s || release.Generation != a.state.Groups || release.Revision > a.state.Revision {
		a.mu.Unlock()
		return nil
	}
	reserved, connected := uint32(0), uint32(0)
	if a.state.Counters[1] != nil {
		reserved = *a.state.Counters[1]
	}
	if a.state.Counters[0] != nil {
		connected = *a.state.Counters[0]
	}
	delta := towerMembership{}
	found := false
	for slot, group := range a.state.Slots {
		bit := uint32(1) << slot
		if reserved&bit == 0 || len(group.Identity) != 40 || !bytes.Equal(group.Identity[:8], release.HardwareID[:]) || release.Revision < a.reservationRevision[slot] {
			continue
		}
		if connected&bit != 0 {
			pending := &deferredTowerReservationRelease{Host: s, Generation: a.state.Groups, ReservationRevision: a.reservationRevision[slot]}
			copy(pending.Identity[:], group.Identity)
			a.deferredReservationRelease[slot] = pending
			continue
		}
		reserved &^= bit
		delta.Slots[slot] = reusableTowerGroup()
		a.deferredReservationRelease[slot] = nil
		found = true
	}
	a.mu.Unlock()
	if !found {
		return nil
	}
	delta.Counters[1] = &reserved
	return a.emitMembership(ctx, delta)
}

func reusableTowerGroup() towerGroup {
	none := towerDisconnectNone
	return towerGroup{Identity: make([]byte, 40), Authority: releasedTowerAuthority(), DisconnectReason: &none}
}

// Called after the departure invalidation and authority-reset query. Keep the
// reusable-slot delta separate, matching retail invalidation→S1b→release order.
func (a *towerInstance) publishDeferredReservationReleases(ctx context.Context, departed uint32) error {
	a.mu.Lock()
	reserved, connected := uint32(0), uint32(0)
	if a.state.Counters[1] != nil {
		reserved = *a.state.Counters[1]
	}
	if a.state.Counters[0] != nil {
		connected = *a.state.Counters[0]
	}
	delta := towerMembership{}
	found := false
	for slot, pending := range a.deferredReservationRelease {
		bit := uint32(1) << slot
		if pending == nil || departed&bit == 0 {
			continue
		}
		a.deferredReservationRelease[slot] = nil
		if pending.Host != a.world || pending.Generation != a.state.Groups || pending.ReservationRevision != a.reservationRevision[slot] || !bytes.Equal(pending.Identity[:], a.state.Slots[slot].Identity) || connected&bit != 0 || reserved&bit == 0 {
			continue
		}
		reserved &^= bit
		delta.Slots[slot] = reusableTowerGroup()
		found = true
	}
	a.mu.Unlock()
	if !found {
		return nil
	}
	delta.Counters[1] = &reserved
	return a.emitMembership(ctx, delta)
}
