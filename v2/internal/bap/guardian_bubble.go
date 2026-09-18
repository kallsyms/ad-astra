package bap

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"time"
)

// The global activity schema (80800b8f fields6/7) carries the active slice
// independently of membership. Keep it consistent with the live scene instead
// of continuing to advertise the Breach after a late bubble or cinematic load.
func guardianGlobalBubble(body []byte, ref bubbleReference) []byte {
	if len(body) != 383 || ref.Index < 0 || ref.Index > 1022 {
		return body
	}
	out := append([]byte(nil), body...)
	writeMSBUintBits(out, 0x263, 10, uint64(ref.Index+1))
	writeMSBUintBits(out, 0x26d, 32, uint64(ref.Hash))
	return out
}

// May28 intro: Breach -> Divide -> Dock13. The native scene's sensor owner
// slots select the SOURCE map bubble, independently of entity authority masks.
func guardianBubbleScene(index int32) (guardianRow, uint32, bool) {
	switch index {
	case 96:
		return guardianRow{2225, 384}, 0x9243dffb, true
	case 104:
		return guardianRow{2909, 520}, 0x062dd95d, true
	}
	return guardianRow{}, 0, false
}

func init() {
	guardianEffects["divide-snapshot"] = []guardianRow{{2225, 384}}
	guardianEffects["dock-snapshot"] = []guardianRow{{2909, 520}}
}

// Strip the captured ownership header before projecting a scene. Ownership,
// counters and player state remain live, and previous encounter resources must
// not be reinstated from the recording after the player has killed their units.
func guardianBubbleSnapshot(body []byte, resource uint32) ([]byte, error) {
	r := newBubbleReader(body)
	r.u(8)
	if r.bit() {
		for range 65 {
			r.bit()
		}
		if r.bit() {
			if r.bit() {
				r.u(32)
			}
			for range 65 {
				if r.bit() {
					r.u(64)
				}
				if r.bit() {
					r.u(16)
				}
				r.bit()
			}
		}
	}
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteBit(false)
	w.WriteUint(r.u(32), 32)
	w.WriteBit(r.bit())
	for r.bit() && r.err == nil {
		w.WriteBit(true)
		w.WriteUint(r.u(32), 32)
		w.WriteUint(r.u(7), 7)
		w.WriteUint(r.u(16), 16)
		n := r.u(32)
		if r.err != nil || n > uint64(len(body)*8-r.BitOffset()) {
			return nil, fmt.Errorf("invalid Guardian snapshot record")
		}
		w.WriteUint(n, 32)
		for range n {
			w.WriteBit(r.bit())
		}
	}
	if !r.padding() {
		return nil, fmt.Errorf("invalid Guardian snapshot padding")
	}
	w.WriteBit(false)
	out, _, err := filterSensorRecords(w.Bytes(), func(k StorySensorKey) bool {
		if k.Key == 0x4786c0e0 {
			return k.Variant != 12 && k.Variant != 15 && k.Variant != 17
		}
		return k.Key == resource || k.Key == 0x992bb471 || k.Key == 0x3c2f5ed5
	})
	return out, err
}

func (s *Session) handleGuardianBubble(ctx context.Context, req SelectedAccountRequest, schema []byte) (bool, error) {
	// The initial cinematic, outside spawn and wall entrance still have their
	// dedicated adapter. From the Divide preload onward, synthesize handshake
	// state from each live request rather than replaying that wall's responses.
	s.mu.Lock()
	active := s.restorationSent["guardian-late-bubbles"]
	if !active && req.Kind == SAClientAuthoritativeDataUpdate {
		if d, ok := parseBubbleDelta(schema); ok && d.Requested != nil && d.Requested.Index == 96 && d.Requested.Hash == 0x10ff7418 && s.restorationSent["guardian-weapon-granted"] {
			active = true
			s.restorationSent["guardian-late-bubbles"] = true
		}
	}
	s.mu.Unlock()
	if !active {
		return false, nil
	}
	return s.handlePrivateBubble(ctx, req, schema, func(ref bubbleReference) ([]byte, error) {
		row, resource, ok := guardianBubbleScene(ref.Index)
		if !ok {
			return nil, nil
		}
		rows, err := loadGuardianRows()
		if err != nil {
			return nil, err
		}
		scene, err := guardianBubbleSnapshot(rows[row].Body, resource)
		if err != nil {
			return nil, err
		}
		rs, err := s.rewriteGuardianCharacter(ctx, s.rewriteSelectedAccountResponsesWithSetup([]SelectedAccountResponse{{Body: scene}}))
		if err != nil {
			return nil, err
		}
		return rs[0].Body, nil
	})
}

// Same-authority private travel uses live memberships and entity masks. The
// activity supplies only its new scene; public-peer admission remains separate.
func (s *Session) handlePrivateBubble(ctx context.Context, req SelectedAccountRequest, schema []byte, sceneFor func(bubbleReference) ([]byte, error)) (bool, error) {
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
		if len(schema) != entityMaskBytes+1 || b.current == nil {
			s.mu.Unlock()
			return false, nil
		}
		if b.pending == nil {
			p := &bubbleRelease{}
			b.pending = p
			p.timer = time.AfterFunc(100*time.Millisecond, func() {
				if err := s.flushGuardianBubbleRelease(ctx, req.ServiceToken, p); err != nil && ctx.Err() == nil {
					slog.Warn("Guardian bubble authority release", "error", err)
				}
			})
		}
		b.pending.addGuardianMask(schema)
	case 0x19:
		if len(schema) != entityMaskBytes+2 || b.pending == nil {
			s.mu.Unlock()
			return false, nil
		}
		b.pending.addGuardianMask(schema)
	case 0x1a:
		if len(schema) != entityMaskBytes+1 {
			s.mu.Unlock()
			return false, nil
		}
		r := newBubbleReader(schema)
		var w SchemaBitWriter
		w.WriteUint(r.u(3), 3)
		b.epoch++
		w.WriteUint(uint64(b.epoch), 8)
		for range entityMaskBytes {
			w.WriteUint(r.u(8), 8)
		}
		if !r.padding() {
			s.mu.Unlock()
			return true, fmt.Errorf("invalid Guardian authority purge")
		}
		responses = append(responses, b.response(req.ServiceToken, 0x18, w.Bytes()))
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
	if ctx.Err() != nil || s.closed.Load() || b.pending != p || b.current == nil {
		s.mu.Unlock()
		return nil
	}
	b.pending = nil
	b.handoff, b.purgeReceived, b.pendingScene = true, false, nil
	ref := *b.current
	ref.Ordinal = -1
	b.current = &ref
	var responses []SelectedAccountResponse
	if b.sensorOwner != 0 {
		if slot, ok := sensorSlotForBubble(ref.Index); ok {
			responses = append(responses, b.sensorMapResponse(token, slot, false))
			b.sensorReleased = slot + 1
		}
	}
	responses = append(responses, b.response(token, SAReplicateMembership, b.membership(bubbleDelta{Current: &ref}, false)))
	b.epoch++
	for _, body := range p.guardianReleaseBodies(b.epoch) {
		responses = append(responses, b.response(token, 0x17, body))
	}
	s.mu.Unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, responses)
}

func (p *bubbleRelease) addGuardianMask(schema []byte) {
	if p.sourceMasks == nil {
		p.sourceMasks = make(map[byte]*[entityMaskBytes]byte)
	}
	mask := p.sourceMasks[schema[0]]
	if mask == nil {
		mask = new([entityMaskBytes]byte)
		p.sourceMasks[schema[0]] = mask
	}
	for i := range mask {
		mask[i] |= schema[i+1]
		p.masks[i] |= schema[i+1]
	}
}

func (p *bubbleRelease) guardianReleaseBodies(epoch byte) [][]byte {
	keys := make([]int, 0, len(p.sourceMasks))
	for key := range p.sourceMasks {
		keys = append(keys, int(key))
	}
	sort.Ints(keys)
	var bodies [][]byte
	for _, key := range keys {
		body := append([]byte{epoch}, p.sourceMasks[byte(key)][:]...)
		bodies = append(bodies, append(body, 0xa0))
	}
	return bodies
}
