package bap

import (
	"encoding/binary"
	"fmt"
)

// Native Results exit sends C0e, receives the final membership publication,
// then acknowledges that revision with C24 (Cayde frames3900..3903). Keeping
// this receipt does not preserve admission or permit any gameplay request.
type selectedAccountDeparture struct {
	core       *selectedAccountCore // Identity of the completed leave, never used as authority.
	owner      *Session             // Assigned only after leave retirement succeeds.
	token      [8]byte
	generation uint64
	selection  DirectorSelection
	revision   uint32
}

func (s *Session) handleDepartedMembershipAcknowledgement(req SelectedAccountRequest) (bool, error) {
	if s.role != "activity" || req.Kind != SAMembershipAcknowledgement {
		return false, nil
	}
	s.mu.Lock()
	receipt := s.selectedDeparture
	var owner *Session
	if receipt != nil {
		owner = receipt.owner
	}
	departed := s.selectedCore == nil && owner != nil
	s.mu.Unlock()
	if !departed {
		return false, nil
	}
	if len(req.Body) != 4 {
		return true, fmt.Errorf("invalid departed membership acknowledgement")
	}
	main := s.associatedMain()
	if main == nil || main != owner {
		return true, fmt.Errorf("departed acknowledgement lost investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	main.mu.Lock()
	current := !main.closed.Load() && main.resourceActivity.Generation == receipt.generation && main.resourceActivity.Selection == receipt.selection
	main.mu.Unlock()
	s.mu.Lock()
	valid := current && !s.closed.Load() && s.selectedCore == nil && s.resourceJoin == nil &&
		s.selectedDeparture == receipt && s.resourceJoinGeneration == receipt.generation &&
		req.ServiceToken == receipt.token && s.serviceToken == receipt.token &&
		binary.BigEndian.Uint32(req.Body) <= receipt.revision
	s.mu.Unlock()
	if !valid {
		return true, fmt.Errorf("departed acknowledgement does not match its completed leave")
	}
	return true, nil
}
