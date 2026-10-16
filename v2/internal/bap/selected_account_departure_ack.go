package bap

import (
	"encoding/binary"
	"fmt"
)

// Native Results exit sends C0e then C24 (Cayde frames3900..3903). A public
// world also sends its terminal empty C15 after C0e (Chamber frames9996..9997).
// This receipt preserves neither admission nor gameplay authority.
type selectedAccountDeparture struct {
	core          *selectedAccountCore // Identity of the completed leave, never used as authority.
	owner         *Session             // Assigned only after leave retirement succeeds.
	token         [8]byte
	generation    uint64
	selection     DirectorSelection
	revision      uint32
	sourceMapSlot *uint8 // Pre-retirement Current; terminal cleanup never restores it.
}

const selectedAccountEntityPurge SelectedAccountKind = 0x1a
const selectedAccountEntityAbdication SelectedAccountKind = 0x20

func (s *Session) handleDepartedSelectedAccountTail(req SelectedAccountRequest) (bool, error) {
	if s.role != "activity" || (req.Kind != SAMembershipAcknowledgement &&
		req.Kind != SAClientAuthoritativeDataUpdate && req.Kind != selectedAccountEntityPurge && req.Kind != selectedAccountEntityAbdication) {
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
	switch req.Kind {
	case SAMembershipAcknowledgement:
		if len(req.Body) != 4 {
			return true, fmt.Errorf("invalid departed membership acknowledgement")
		}
	case SAClientAuthoritativeDataUpdate:
		terminal := receipt.core != nil && receipt.core.Role == SelectedAccountCurrentWorldStream && terminalDepartedWorldWithdrawal(req.Body)
		if receipt.core != nil && receipt.core.Role == SelectedAccountPrimaryStream {
			terminal = terminalDepartedPrimaryWithdrawal(req.Body)
		}
		if !terminal {
			return true, fmt.Errorf("departed world withdrawal is not terminal feedback")
		}
	case selectedAccountEntityAbdication:
		if !terminalDepartedEntityAbdication(receipt, req.Body) {
			return true, fmt.Errorf("departed entity abdication is not empty owned auxiliary cleanup")
		}
	case selectedAccountEntityPurge:
		if !terminalDepartedEntityPurge(receipt.core, req.Body) {
			return true, fmt.Errorf("departed entity purge is not owned Results cleanup")
		}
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
		req.ServiceToken == receipt.token && s.serviceToken == receipt.token
	if req.Kind == SAMembershipAcknowledgement {
		valid = valid && binary.BigEndian.Uint32(req.Body) <= receipt.revision
	} else {
		valid = valid && s.resourceServiceOwned
	}
	s.mu.Unlock()
	if !valid {
		return true, fmt.Errorf("departed acknowledgement does not match its completed leave")
	}
	return true, nil
}

// Native fireteam idle exit sends auxiliary C0e then an empty C20 for its old
// Current map (trial6 frames6245/6253). There are no entities to claim and no
// remaining map authority after leave. Consume only that exact inert tail.
func terminalDepartedEntityAbdication(receipt *selectedAccountDeparture, body []byte) bool {
	if receipt == nil || receipt.core == nil || receipt.core.Role != SelectedAccountCurrentWorldStream || receipt.sourceMapSlot == nil {
		return false
	}
	mask, err := parseEntityAuthorityMask(body, false)
	return err == nil && mask.SourceMapSlot == *receipt.sourceMapSlot && mask.Entities == ([entityMaskBytes]byte{})
}

// Gate Lord's completed Results leave sends C0e1995, C241998, then C1a1999.
// The last body has native kind5 and only entity49 set. Its kind's broader
// meaning is unresolved. Accept only this captured shape class after committed
// Results and a successful primary leave, and only previously granted entities.
// Nothing is allocated, acknowledged or applied to gameplay after retirement.
func terminalDepartedEntityPurge(core *selectedAccountCore, body []byte) bool {
	if core == nil || core.Role != SelectedAccountPrimaryStream || !core.Published || core.Story == nil {
		return false
	}
	definition, found := activityDefinitions[core.Selection]
	if !found || !definition.Completes {
		return false
	}
	lifetime, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	if !ok || lifetime.Phase != ActivityLifetimeResults {
		return false
	}
	purge, err := parseEntityAuthorityPurge(body)
	if err != nil || purge.UnknownKind != 5 || purge.Entities == ([entityMaskBytes]byte{}) {
		return false
	}
	for index, mask := range purge.Entities {
		if mask&^core.Allocated[index] != 0 {
			return false
		}
	}
	return true
}

// Only the normalized end-of-stream reference is harmless after retirement.
// Identity field0 is an opaque four-bit discriminator and is never applied.
// A new Current/Requested, identity binding or reset still requires admission.
func terminalDepartedWorldWithdrawal(body []byte) bool {
	authority, ok := decodeWorldAuthority(body)
	if !ok || !authority.WorldPresent || authority.Current != nil || authority.Requested == nil ||
		authority.State == nil || *authority.State != 0 || authority.Flags != nil || authority.OtherFlags != nil ||
		authority.ResetState != nil || authority.SliceTransitionState != nil || len(authority.IdentityArrays) != 0 {
		return false
	}
	for field := range authority.Identity {
		if field != 0 {
			return false
		}
	}
	return terminalDepartedWorldReference(authority.Requested)
}

// Trial6 primary idle exit (frames6265/6266) clears both references and the
// membership flags. Preserve this explicit normalized shape separately from
// the earlier auxiliary tail, which omits Current and Flags entirely.
func terminalDepartedPrimaryWithdrawal(body []byte) bool {
	authority, ok := decodeWorldAuthority(body)
	return ok && authority.WorldPresent && authority.Current != nil && authority.Requested != nil &&
		authority.Flags != nil && *authority.Flags == 0 && authority.State != nil && *authority.State == 0 &&
		authority.OtherFlags == nil && authority.ResetState == nil && authority.SliceTransitionState == nil &&
		len(authority.Identity) == 0 && len(authority.IdentityArrays) == 0 &&
		terminalDepartedWorldReference(authority.Current) && terminalDepartedWorldReference(authority.Requested)
}

func terminalDepartedWorldReference(reference *worldReference) bool {
	if reference.Ordinal != -1 || reference.Index != -1 || reference.Hash != EmptyDefinitionHash ||
		reference.Kind != 0 || reference.Mode != 0 || reference.Extra != nil {
		return false
	}
	peer := reference.Peer
	return peer == nil || peer.Flags == 0 && peer.Role == 0 && peer.Owner == 0 && len(peer.Record) == 0
}
