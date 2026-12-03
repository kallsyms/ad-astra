package bap

import (
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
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
	sourceMapSlot *uint8                         // Pre-retirement Current; terminal cleanup never restores it.
	entityClaims  *departedEntityAuthorityClaims // Own-source whole-written claims, attached only after successful leave.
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
	descriptiveSnapshot, claimPurge, terminalTowerWithdrawal := false, false, false
	switch req.Kind {
	case SAMembershipAcknowledgement:
		if len(req.Body) != 4 {
			return true, fmt.Errorf("invalid departed membership acknowledgement")
		}
	case SAClientAuthoritativeDataUpdate:
		terminal := receipt.core != nil && receipt.core.Role == SelectedAccountCurrentWorldStream && terminalDepartedWorldWithdrawal(req.Body)
		if receipt.core != nil && receipt.core.Role == SelectedAccountPrimaryStream {
			terminal = terminalDepartedPrimaryWithdrawal(req.Body)
			if !terminal && s.activityBuild() == bapwire.ClientBuildOrbis56578 && receipt.core.MissionParticipantRecorded {
				terminal = terminalDepartedOrbisMissionGuestWithdrawal(req.Body)
			}
			terminalTowerWithdrawal = terminal && isSharedSocialDestination(receipt.selection)
		}
		if !terminal {
			s.mu.Lock()
			descriptiveSnapshot = descriptiveDepartedWorldSnapshot(receipt, req.Body)
			s.mu.Unlock()
		}
		if !terminal && !descriptiveSnapshot {
			return true, fmt.Errorf("departed world withdrawal is not terminal feedback")
		}
	case selectedAccountEntityAbdication:
		if !terminalDepartedEntityAbdication(receipt, req.Body) {
			return true, fmt.Errorf("departed entity abdication is not empty owned auxiliary cleanup")
		}
	case selectedAccountEntityPurge:
		claimPurge = terminalDepartedClaimPurge(receipt, req.Body)
		if !terminalDepartedEntityPurge(receipt.core, req.Body) && !claimPurge {
			return true, fmt.Errorf("departed entity purge is not owned departure cleanup")
		}
	}
	main := s.associatedMain()
	if main == nil || main != owner {
		return true, fmt.Errorf("departed acknowledgement lost investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	main.mu.Lock()
	activity := main.resourceActivity
	selectionMatches := activity.Selection == receipt.selection
	if (claimPurge || terminalTowerWithdrawal) && activity.CharacterDeselected && activity.Selection == (DirectorSelection{}) {
		// Change-character clears P0/P2 before native C0e/C1a or the final
		// empty Tower C15. Both are classified cleanup after the drained
		// leave; neither can restore authority or start a new admission.
		lease, exists := main.activityServiceLeases[s.id]
		selectionMatches = exists && lease.Session == s && lease.Generation == receipt.generation &&
			lease.Role == receipt.core.Role && lease.Token == receipt.token
	}
	current := !main.closed.Load() && activity.Generation == receipt.generation && selectionMatches
	if descriptiveSnapshot {
		lease, exists := main.activityServiceLeases[s.id]
		current = current && exists && lease.Session == s && lease.Role == SelectedAccountCurrentWorldStream &&
			lease.Generation == receipt.generation && lease.Token == receipt.token
	}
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

// C15 is a delta of the native activity-view cache, not a new connection
// request: 0033bde0 -> 00273e50 -> 0027203c/002720e4 can still publish it after
// the manager sends C0e and enters state7. Queen18 frame1422 describes the same
// foreign Current already received by its retired manager. Consume that exact
// descriptive class only after its own whole leave; do not apply Requested,
// Flags or identity0, retain a preload demand, or restore any admission.
// See ttk-special-story/queen18-native-postleave/receipt.json in the audit log.
// Caller holds the source mutex; the retired core supplies history only.
func descriptiveDepartedWorldSnapshot(receipt *selectedAccountDeparture, body []byte) bool {
	if receipt == nil || receipt.core == nil {
		return false
	}
	core := receipt.core
	if core.Role != SelectedAccountCurrentWorldStream || !core.Published || core.Catalog == "" ||
		core.Selection != receipt.selection || core.Join.ServiceToken == 0 ||
		core.Join.ServiceToken != binary.BigEndian.Uint64(receipt.token[:]) {
		return false
	}
	index, found := core.localMembershipGroup()
	if !found || core.Membership.Slots[index].Authority == nil {
		return false
	}
	old := core.Membership.Slots[index].Authority
	current, resident := old.Current, old.Requested
	if current == nil || resident == nil || core.AuxiliaryScene == nil || current.Index < 0 || resident.Index < 0 ||
		current.Index == resident.Index || current.Extra != nil || resident.Extra != nil || core.AuxiliaryScene.Extra != nil ||
		current.Peer == nil || current.Peer.Owner == 0 || current.Peer.Owner == core.Join.ServiceToken ||
		resident.Peer == nil || resident.Peer.Owner != core.Join.ServiceToken ||
		core.AuxiliaryScene.bubbleReference != resident.bubbleReference || !core.VisitedScenes[resident.Index] {
		return false
	}
	authority, ok := decodeWorldAuthority(body)
	if !ok || !authority.WorldPresent || authority.Current != nil || authority.Requested == nil || authority.Flags == nil ||
		authority.State != nil || authority.OtherFlags != nil || authority.ResetState != nil || authority.SliceTransitionState != nil ||
		len(authority.IdentityArrays) != 0 || authority.Requested.Extra != nil || authority.Requested.bubbleReference != current.bubbleReference {
		return false
	}
	for field := range authority.Identity {
		if field != 0 {
			return false
		}
	}
	peer := authority.Requested.Peer
	return peer != nil && peer.Flags == 0 && peer.Role == 0 && peer.Owner == 0 && len(peer.Record) == 0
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

// Tower frame1867 purges the exact claim written at frame1861, after its C0e
// leave at frame1865. The retired stream must not regain a wire or emit another
// authority acknowledgement. Accept only a nonempty matching claim from the
// departed source; the caller still validates owner, token and generation.
func terminalDepartedClaimPurge(receipt *selectedAccountDeparture, body []byte) bool {
	if receipt == nil || receipt.core == nil || !receipt.core.Published ||
		receipt.sourceMapSlot == nil || receipt.entityClaims == nil ||
		receipt.entityClaims.sourceMapSlot != *receipt.sourceMapSlot {
		return false
	}
	purge, err := parseEntityAuthorityPurge(body)
	if err != nil {
		return false
	}
	for _, claim := range receipt.entityClaims.claims {
		if entityPurgeMatchesClaim(purge, claim) {
			return true
		}
	}
	return false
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
	if !ok || !authority.WorldPresent || authority.Requested == nil ||
		authority.State == nil || *authority.State != 0 || authority.OtherFlags != nil ||
		authority.ResetState != nil || authority.SliceTransitionState != nil || len(authority.IdentityArrays) != 0 {
		return false
	}
	for field := range authority.Identity {
		if field != 0 {
			return false
		}
	}
	if !terminalDepartedWorldReference(authority.Requested) {
		return false
	}
	if authority.Current == nil {
		return authority.Flags == nil // Existing sparse auxiliary terminal form.
	}
	// Pair17 frame9404 fully clears both references and explicitly sends
	// flags0/state0. This is inert feedback after its completed owned C0e,
	// not authority to restore either scene or interpret identity field0.
	return authority.Flags != nil && *authority.Flags == 0 && terminalDepartedWorldReference(authority.Current)
}

// After a completed primary leave, cleared Current plus flags0 anchors inert
// withdrawal feedback. Optional references must also be clear; optional state
// and sideband flags must be zero. Omission is a delta, not new authority, and
// none of these fields is applied to the retired core. Trial6 frame6266 and
// Crota frame1965 capture full and sparse instances of this same contract.
func terminalDepartedPrimaryWithdrawal(body []byte) bool {
	authority, ok := decodeWorldAuthority(body)
	if !ok || !authority.WorldPresent || authority.Current == nil ||
		authority.Flags == nil || *authority.Flags != 0 || authority.ResetState != nil || authority.SliceTransitionState != nil ||
		len(authority.Identity) != 0 || len(authority.IdentityArrays) != 0 ||
		!terminalDepartedWorldReference(authority.Current) {
		return false
	}
	return (authority.Requested == nil || terminalDepartedWorldReference(authority.Requested)) &&
		(authority.OtherFlags == nil || *authority.OtherFlags == 0) &&
		(authority.State == nil || *authority.State == 0)
}

// Either Iron Temple guest emits the same sparse C15 after its completed C0e.
// The bare profile discriminator accompanies a cleared Current and is never
// applied. No other identity, scene, flags or reset data belongs to this tail.
func terminalDepartedOrbisMissionGuestWithdrawal(body []byte) bool {
	authority, ok := decodeWorldAuthority(body)
	return ok && authority.WorldPresent && len(authority.Identity) == 1 && authority.Identity[0] == 4 &&
		len(authority.IdentityArrays) == 0 && authority.Current != nil && authority.Current.Peer == nil &&
		terminalDepartedWorldReference(authority.Current) && authority.Requested == nil &&
		authority.Flags != nil && *authority.Flags == 0 && authority.OtherFlags == nil && authority.State == nil &&
		authority.ResetState == nil && authority.SliceTransitionState == nil
}

func terminalDepartedWorldReference(reference *worldReference) bool {
	if reference.Ordinal != -1 || reference.Index != -1 || reference.Hash != EmptyDefinitionHash ||
		reference.Kind != 0 || reference.Mode != 0 || reference.Extra != nil {
		return false
	}
	peer := reference.Peer
	return peer == nil || peer.Flags == 0 && peer.Role == 0 && peer.Owner == 0 && len(peer.Record) == 0
}
