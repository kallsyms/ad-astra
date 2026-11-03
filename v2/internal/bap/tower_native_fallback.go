package bap

import (
	"bytes"
	"fmt"
	"log/slog"
)

// A retained native self-host fallback reports profile 3 with its own hardware
// identity; the connected guest reports profile 2 with the original host's
// identity. See progress_logs/2026-10-26-visual-semantics/infrastructure/
// tower-native-fallback130/join-hardware162.json. The accompanying UnknownAC
// values are preserved without assigning them general meanings.
func nativeTowerHostFallback(join SelectedAccountJoin) bool {
	return join.Profile.Unknown00 != nil && *join.Profile.Unknown00 == 3 &&
		join.Profile.HardwareID != nil && *join.Profile.HardwareID == join.Identity.HardwareID
}

// A Director offer is provisional: it does not prove that the native client
// joined that host's mesh. Preserve an explicit native self-host fallback by
// giving it its own room before publishing any guest reservation or admission.
func (s *Session) honorTowerNativeHostFallback(a *towerInstance, join SelectedAccountJoin) (*towerInstance, error) {
	if !nativeTowerHostFallback(join) || s.server == nil || s.server.Registry == nil {
		return a, nil
	}
	r := s.server.Registry
	r.towerMu.Lock()
	defer r.towerMu.Unlock()
	// bindTowerStream uses this same tower-to-registry lock order. Hold the
	// binding lock before taking the snapshot: a newly registered stream can
	// otherwise bind to the old room between the snapshot and replacement.
	streams := r.sessionsForRole("activity")
	main := s.sharedTowerMain
	if s.sharedTower != a || main == nil || main.closed.Load() || main.sharedTower != a {
		return nil, fmt.Errorf("native Tower fallback lost its original binding")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if main == a.host || !a.directorMembers[main] {
		return a, nil
	}
	if a.retired || !a.members[main] {
		return nil, fmt.Errorf("native Tower fallback lost its provisional membership")
	}
	for peer := range a.streams {
		if peer.sharedTowerMain == main {
			return nil, fmt.Errorf("native Tower fallback cannot replace an admitted stream")
		}
	}
	for peer := range a.admissions {
		if peer.sharedTowerMain == main {
			return nil, fmt.Errorf("native Tower fallback cannot replace an admission")
		}
	}
	for _, pending := range a.pendingAdmissions {
		if pending.main == main {
			return nil, fmt.Errorf("native Tower fallback cannot replace a pending admission")
		}
	}
	if a.directorReservations[main].host != nil {
		return nil, fmt.Errorf("native Tower fallback cannot replace a published reservation")
	}
	identity := join.Identity.Marshal()
	for _, group := range a.state.Slots {
		if len(group.Identity) == 40 && bytes.Equal(group.Identity[:32], identity[:32]) {
			return nil, fmt.Errorf("native Tower fallback cannot replace a wire reservation")
		}
	}
	next := &towerInstance{host: main, members: map[*Session]bool{main: true}}
	delete(a.members, main)
	delete(a.directorMembers, main)
	r.towers = append(r.towers, next)
	main.sharedTower, main.sharedTowerMain = next, main
	for _, peer := range streams {
		if peer.sharedTower == a && peer.sharedTowerMain == main {
			peer.sharedTower = next
		}
	}
	s.sharedTower, s.sharedTowerMain = next, main
	a.notifyTowerAdmissionLocked()
	s.server.Metrics.WorldEvent("tower", "created")
	slog.Info("native Tower host fallback retained", "session", s.id, "main", main.id)
	return next, nil
}

func nativeTowerGuestMatchesHost(join SelectedAccountJoin, owner []byte) bool {
	return join.Profile.Unknown00 != nil && *join.Profile.Unknown00 == 2 &&
		join.Profile.HardwareID != nil && len(owner) == len(join.Identity.HardwareID) &&
		bytes.Equal(join.Profile.HardwareID[:], owner)
}

// Caller holds a.mu. Actual in-progress Fireteam joins can report profile0,
// while ordinary public Director guests report profile2. Profile0 alone does
// not authorize a guest: retain the exact live host's C0c reservation and the
// account/selected-character binding established by bindTowerFireteamGuest.
func (a *towerInstance) nativeGuestAdmissionMatchesHostLocked(main *Session, join SelectedAccountJoin) bool {
	if nativeTowerGuestMatchesHost(join, a.state.Owner) {
		return true
	}
	if join.Profile.Unknown00 == nil || *join.Profile.Unknown00 != 0 ||
		join.Profile.HardwareID == nil || len(a.state.Owner) != len(join.Identity.HardwareID) ||
		!bytes.Equal(join.Profile.HardwareID[:], a.state.Owner) ||
		main == nil || main == a.host || a.directorMembers[main] ||
		len(a.members) > worldPlayerLimit("tower") || a.world == nil {
		return false
	}
	hostSlot, exists := a.streams[a.world]
	if !exists || hostSlot < 0 || hostSlot >= worldPlayerLimit("tower") {
		return false
	}
	identity := join.Identity.Marshal()
	ready, err := a.guestAdmissionReadyLocked(main, identity)
	if err != nil || !ready || a.state.Counters[1] == nil {
		return false
	}
	matches := 0
	for slot, group := range a.state.Slots {
		if slot >= worldPlayerLimit("tower") || slot == hostSlot ||
			*a.state.Counters[1]&(1<<slot) == 0 || len(group.Identity) != len(identity) ||
			!bytes.Equal(group.Identity[:32], identity[:32]) {
			continue
		}
		for stream, occupiedSlot := range a.streams {
			if occupiedSlot == slot && !stream.closed.Load() {
				return false
			}
		}
		matches++
	}
	return matches == 1
}
