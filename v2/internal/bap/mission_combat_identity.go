package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// Native C03 is80800e98: its correlation, service token and80800c2d identity
// precede the mutable profile. A newly admitted C03 can restart the combat
// serial while retaining the same service token and character. Hash the full
// fixed prefix so receipts never expose its account or hardware identifiers.
func missionCombatAdmissionIdentity(join SelectedAccountJoin) [32]byte {
	var prefix SchemaBitWriter
	prefix.WriteUint(uint64(join.CorrelationID), 32)
	prefix.WriteUint(join.ServiceToken, 64)
	join.Identity.write(&prefix)
	return sha256.Sum256(prefix.Bytes())
}

// The generated-story caller holds a.mu and has validated the authenticated
// service lease. Repeat its current-role fence before constructing a receipt;
// a retired stream cannot contribute a new admission's combat statistics.
func (a *activityInstance) missionCombatEventIdentity(s *Session, req SelectedAccountRequest, kind, serial string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if core == nil {
		if s.resourceServiceOwned || s.closed.Load() || a.retired {
			return "", false
		}
		// Older mission adapters do not have a generated selected-account core.
		return fmt.Sprintf("combat/%d/%s/%s", s.restorationSocket, kind, serial), true
	}
	role := s.restorationSocket
	if a.retired || s.closed.Load() || !core.Published || core.PeerWithdrawn ||
		s.activity != a || role < 1 || role > len(a.sockets) || a.sockets[role-1] != s ||
		binary.BigEndian.Uint64(req.ServiceToken[:]) != core.Join.ServiceToken {
		return "", false
	}
	if core.combatAdmissionIdentity == ([32]byte{}) {
		// The C03 constructor establishes this identity before publication.
		// An uninitialized core has no proven combat receipt namespace.
		return "", false
	}
	return fmt.Sprintf("combat/%d/%016x/%x/%s/%s", role, s.resourceJoinGeneration,
		core.combatAdmissionIdentity, kind, serial), true
}
