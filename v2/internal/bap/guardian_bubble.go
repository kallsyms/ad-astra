package bap

import (
	"context"
)

// The typed global schema carries the active slice independently of membership.
func (b *towerBubbleState) guardianGlobalBubble(ref bubbleReference) []byte {
	body := b.global
	state, err := parseGlobalActivityForBuild(body, b.build)
	if err != nil {
		return body
	}
	state.ReferenceIndex, state.ReferenceHash = ref.Index, ref.Hash
	out, err := state.Marshal()
	if err != nil {
		return body
	}
	return out
}

// Same-authority private travel uses live memberships and entity masks. The
// activity supplies only its new scene; public-peer admission remains separate.
func (s *Session) handlePrivateBubble(ctx context.Context, req SelectedAccountRequest, schema []byte, sceneFor func(bubbleReference) ([]byte, error)) (bool, error) {
	release := s.prepareCheckpointAuxiliarySourceRelease(ctx, req, schema)
	s.bubbleMu.Lock()
	handled, err := s.handlePrivateBubbleLocked(ctx, req, schema, sceneFor)
	s.bubbleMu.Unlock()
	if handled && err == nil && release != nil {
		s.commitCheckpointAuxiliarySourceRelease(ctx, release)
	}
	return handled, err
}

// Caller owns bubbleMu. Strike control takes it before activity.mu so release
// publication and checkpoint reconstruction share the existing lifecycle lock
// without introducing activity.mu -> bubbleMu against admission's lock order.
func (s *Session) handlePrivateBubbleLocked(ctx context.Context, req SelectedAccountRequest, schema []byte, sceneFor func(bubbleReference) ([]byte, error)) (bool, error) {
	if req.Kind != SAClientAuthoritativeDataUpdate && req.Kind != 0x20 && req.Kind != 0x19 && req.Kind != 0x1a && req.Kind != SAMembershipAcknowledgement {
		return false, nil
	}
	if req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a {
		s.mu.Lock()
		core := s.selectedCore
		var pending *selectedAccountPreparedPublication
		if core != nil && core.Publication.prepared != nil && core.Publication.prepared.entity != nil {
			pending = core.Publication.prepared
		}
		s.mu.Unlock()
		if pending != nil {
			if err := s.awaitSelectedAccountPublication(ctx, core, pending); err != nil {
				return true, err
			}
		}
	}
	var scene []byte
	var current *bubbleReference
	if req.Kind == SAClientAuthoritativeDataUpdate {
		if d, ok := parseBubbleDelta(schema); ok && d.Current != nil {
			current = d.Current
			var err error
			scene, err = sceneFor(*current)
			if err != nil {
				return true, err
			}
		}
	}
	s.mu.Lock()
	b := s.restorationWire()
	var responses []SelectedAccountResponse
	var purgeCore *selectedAccountCore
	var purgeTravel *authoredTravelReadmission
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		d, ok := parseBubbleDelta(schema)
		if !ok {
			s.mu.Unlock()
			return false, nil
		}
		if d.Current != nil {
			b.setCurrent(d.Current)
			b.global = b.guardianGlobalBubble(*d.Current)
			b.membersDirty = true
		}
		if d.Requested != nil {
			b.requested = d.Requested
			b.membersDirty = true
		}
		if d.Flags != nil {
			b.memberVersion = *d.Flags
		}
		if d.State != nil && *d.State == 4 && d.Current == nil && d.Requested == nil {
			s.mu.Unlock()
			return true, nil
		}
		reconcileState := d.State
		state := int8(2)
		if d.State != nil {
			state = *d.State
		}
		full := d.Requested != nil && d.Current == nil || d.State != nil && (*d.State == 3 || *d.State == 2 && b.membersDirty)
		if current != nil && scene != nil && b.handoff {
			b.setPendingScene(scene)
		}
		if current != nil && b.handoff {
			d.State = nil
			full = state == 3 && !b.referencedMembersReady()
			b.handoff = false
		}
		if full {
			b.reconcileMembers(reconcileState)
			b.membersDirty = state == 3
		}
		responses = append(responses, b.updates(req.ServiceToken, d, full)...)
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
	case 0x20, 0x19:
		mask, err := parseEntityAuthorityMask(schema, req.Kind == 0x19)
		if err != nil {
			s.mu.Unlock()
			return true, err
		}
		core := s.selectedCore
		if prepared := s.prepareCompoundWithdrawalLocked(core, req.ServiceToken, mask, req.Kind == 0x20); prepared != nil {
			s.mu.Unlock()
			return true, s.flushPreparedSelectedAccountPublication(ctx, core, prepared)
		}
		next, rows := b.prepareEntityAuthority(req.ServiceToken, mask, req.Kind == 0x20)
		s.mu.Unlock()
		return true, s.publishEntityAuthority(ctx, b, core, next, rows)
	case 0x1a:
		if len(schema) != entityMaskBytes+1 {
			s.mu.Unlock()
			return false, nil
		}
		purge, err := parseEntityAuthorityPurge(schema)
		if err != nil {
			s.mu.Unlock()
			return true, err
		}
		b.epoch++
		responses = append(responses, b.response(req.ServiceToken, 0x18, purge.acknowledgement(b.epoch)))
		b.acknowledgeEntityPurge(purge)
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
		purgeCore = s.selectedCore
		if purgeCore != nil {
			purgeTravel = purgeCore.authoredTravelReadmission
		}
	}
	s.mu.Unlock()
	err := s.sendSelectedAccountResponsesAndWait(ctx, responses)
	if err == nil && purgeTravel != nil {
		s.mu.Lock()
		if s.selectedCore == purgeCore && purgeCore.authoredTravelReadmission == purgeTravel {
			s.noteAuthoredTravelPurge()
		}
		s.mu.Unlock()
	}
	return true, err
}
