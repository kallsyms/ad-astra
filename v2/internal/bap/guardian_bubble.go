package bap

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// The typed global schema carries the active slice independently of membership.
func guardianGlobalBubble(body []byte, ref bubbleReference) []byte {
	state, err := ParseGlobalActivityState(body)
	if err != nil {
		return body
	}
	state.InsertionPoint, state.SpawnHash = ref.Index, ref.Hash
	out, err := state.Marshal()
	if err != nil {
		return body
	}
	return out
}

// Same-authority private travel uses live memberships and entity masks. The
// activity supplies only its new scene; public-peer admission remains separate.
func (s *Session) handlePrivateBubble(ctx context.Context, req SelectedAccountRequest, schema []byte, sceneFor func(bubbleReference) ([]byte, error)) (bool, error) {
	if req.UnknownHeader != 0 {
		return false, nil
	}
	if req.Kind != SAClientAuthoritativeDataUpdate && req.Kind != 0x20 && req.Kind != 0x19 && req.Kind != 0x1a && req.Kind != SAMembershipAcknowledgement {
		return false, nil
	}
	s.bubbleMu.Lock()
	defer s.bubbleMu.Unlock()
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
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		d, ok := parseBubbleDelta(schema)
		if !ok {
			s.mu.Unlock()
			return false, nil
		}
		if d.Current != nil && b.pending != nil && b.pending.source != nil && d.Current.Index != b.pending.source.Index {
			responses = append(responses, b.releaseResponses(req.ServiceToken, b.pending)...)
		}
		if d.Current != nil {
			b.current = d.Current
			b.global = guardianGlobalBubble(b.global, *d.Current)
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
		state := int8(2)
		if d.State != nil {
			state = *d.State
		}
		full := d.Requested != nil && d.Current == nil || d.State != nil && (*d.State == 3 || *d.State == 2 && b.membersDirty)
		if current != nil && scene != nil && b.handoff {
			b.pendingScene = scene
		}
		if current != nil && b.handoff {
			d.State = nil
			full = state == 3 && !b.referencedMembersReady()
			b.handoff = false
		}
		if full {
			b.reconcileMembers(state)
			b.membersDirty = state == 3
		}
		responses = append(responses, b.updates(req.ServiceToken, d, full)...)
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
	case 0x20:
		mask, err := parseEntityAuthorityMask(schema, false)
		if err != nil {
			s.mu.Unlock()
			return true, err
		}
		source := b.current
		if b.pending != nil {
			source = b.pending.source
		}
		if (source == nil || source.Index < 0) && mask.Entities != ([entityMaskBytes]byte{}) {
			s.mu.Unlock()
			return true, fmt.Errorf("nonempty entity release before source scene")
		}
		if b.pending == nil {
			p := &bubbleRelease{}
			if b.current != nil && b.current.Index >= 0 {
				source := *b.current
				p.source = &source
			}
			b.pending = p
			p.timer = time.AfterFunc(100*time.Millisecond, func() {
				if err := s.flushGuardianBubbleRelease(ctx, req.ServiceToken, p); err != nil && ctx.Err() == nil {
					slog.Warn("Guardian bubble authority release", "error", err)
				}
			})
		}
		b.pending.addEntityAuthorityMask(mask)
	case 0x19:
		if len(schema) != entityMaskBytes+2 || b.pending == nil {
			s.mu.Unlock()
			return false, nil
		}
		mask, err := parseEntityAuthorityMask(schema, req.Kind == 0x19)
		if err != nil {
			s.mu.Unlock()
			return true, err
		}
		if (b.pending.source == nil || b.pending.source.Index < 0) && mask.Entities != ([entityMaskBytes]byte{}) {
			s.mu.Unlock()
			return true, fmt.Errorf("nonempty entity abandonment before source scene")
		}
		b.pending.addEntityAuthorityMask(mask)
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
		b.purgeReceived = true
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
	}
	s.mu.Unlock()
	return true, s.sendSelectedAccountResponsesAndWait(ctx, responses)
}

func (s *Session) flushGuardianBubbleRelease(ctx context.Context, token [8]byte, p *bubbleRelease) error {
	s.bubbleMu.Lock()
	defer s.bubbleMu.Unlock()
	s.mu.Lock()
	b := s.restorationWire()
	if ctx.Err() != nil || s.closed.Load() || b.pending != p {
		s.mu.Unlock()
		return nil
	}
	responses := b.releaseResponses(token, p)
	s.mu.Unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, responses)
}
