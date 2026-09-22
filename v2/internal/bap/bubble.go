package bap

// Tower bubble changes stay on the existing selected-account connection. The
// codecs below follow the June 16 Tower/Hangar round trip and the 1.24 schemas
// 0x80800c56, 0x80800d9f, 0x80800d82, 0x808009ed and 0x80800c6f.
// See notes/bubble-transitions.md for wire boundaries and scope.

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"sort"
	"time"
)

const entityMaskBytes = 3 * 512

// Request.Body/Trailer are the historical envelope split. On the wire the
// extra word precedes, rather than follows, the length-delimited schema body.
func selectedAccountSchemaBody(req SelectedAccountRequest) (uint32, []byte, bool) {
	b := append(append([]byte(nil), req.Body...), req.Trailer[:]...)
	if len(b) < 4 {
		return 0, nil, false
	}
	return binary.BigEndian.Uint32(b), b[4:], true
}

type bubbleReader struct {
	*SchemaBitReader
	err error
}

func newBubbleReader(b []byte) *bubbleReader {
	return &bubbleReader{SchemaBitReader: NewSchemaBitReader(b)}
}
func (r *bubbleReader) u(n int) uint64 {
	if r.err != nil {
		return 0
	}
	v, err := r.ReadUint(n)
	r.err = err
	return v
}
func (r *bubbleReader) bit() bool { return r.u(1) != 0 }
func (r *bubbleReader) absent() {
	if r.bit() {
		r.err = fmt.Errorf("unsupported bubble field at bit %d", r.BitOffset()-1)
	}
}
func (r *bubbleReader) padding() bool {
	if r.err != nil || len(r.Data)*8-r.Position > 7 {
		return false
	}
	for r.Position < len(r.Data)*8 {
		if r.u(1) != 0 {
			return false
		}
	}
	return r.err == nil
}

type bubbleReference struct {
	Ordinal    int32
	Hash       uint32
	Index      int32
	Kind, Mode int8
}

func readBubbleReference(r *bubbleReader) *bubbleReference {
	if !r.bit() {
		return nil
	}
	v := &bubbleReference{Ordinal: int32(r.u(10)) - 1, Hash: uint32(r.u(32)), Index: int32(uint32(r.u(32)) ^ 0x80000000), Kind: int8(r.u(2)) - 1, Mode: int8(r.u(2)) - 1}
	r.absent() // Optional extended reference data is outside the solo codec.
	r.absent()
	return v
}

func writeBubbleReference(w *SchemaBitWriter, v *bubbleReference) {
	w.WriteBit(v != nil)
	if v == nil {
		return
	}
	w.WriteUint(uint64(v.Ordinal+1), 10)
	w.WriteUint(uint64(v.Hash), 32)
	w.WriteUint(uint64(uint32(v.Index)^0x80000000), 32)
	w.WriteUint(uint64(v.Kind+1), 2)
	w.WriteUint(uint64(v.Mode+1), 2)
	w.WriteUint(0, 2)
}

type bubbleDelta struct {
	Current, Requested *bubbleReference
	Flags, OtherFlags  *byte
	State              *int8
}

func readBubbleDelta(r *bubbleReader) bubbleDelta {
	r.absent() // Identity (0x80800b1f), retained from the join.
	var d bubbleDelta
	if r.bit() {
		d.Current, d.Requested = readBubbleReference(r), readBubbleReference(r)
		if r.bit() {
			v := byte(r.u(8))
			d.Flags = &v
		}
		if r.bit() {
			v := byte(r.u(8))
			d.OtherFlags = &v
		}
		if r.bit() {
			v := int8(r.u(3)) - 1
			d.State = &v
		}
	}
	r.absent()
	r.absent()
	return d
}

func parseBubbleDelta(b []byte) (bubbleDelta, bool) {
	r := newBubbleReader(b)
	if !r.bit() {
		return bubbleDelta{}, false
	}
	d := readBubbleDelta(r)
	return d, r.padding()
}

func writeBubbleDelta(w *SchemaBitWriter, d bubbleDelta) {
	w.WriteBit(false)
	w.WriteBit(true)
	writeBubbleReference(w, d.Current)
	writeBubbleReference(w, d.Requested)
	for _, v := range []*byte{d.Flags, d.OtherFlags} {
		w.WriteBit(v != nil)
		if v != nil {
			w.WriteUint(uint64(*v), 8)
		}
	}
	w.WriteBit(d.State != nil)
	if d.State != nil {
		w.WriteUint(uint64(*d.State+1), 3)
	}
	w.WriteUint(0, 2)
}

// A member's opaque fields are retained from the live bootstrap. Empty/new
// solo records use the defaults observed on both sides of the Tower crossing.
type bubbleMember struct {
	Index        int32
	Kind         int8
	Flags        byte
	Owner, Group int8
	Ready        bool
	Count        uint32
	Status       byte
	Counter      uint32
	GroupStates  [20]byte
	Name         []byte
	Tail         uint64
}

func readBubbleMember(r *bubbleReader) bubbleMember {
	m := bubbleMember{Index: int32(uint32(r.u(32)) ^ 0x80000000), Kind: int8(r.u(2)) - 1, Flags: byte(r.u(8)), Owner: int8(r.u(2)) - 1, Group: int8(r.u(5)) - 1, Ready: r.bit(), Count: uint32(r.u(20)), Status: byte(r.u(8)), Counter: uint32(r.u(20))}
	for i := range m.GroupStates {
		m.GroupStates[i] = byte(r.u(8))
	}
	n := int(r.u(8))
	if n > 128 {
		r.err = fmt.Errorf("bubble member name too long: %d", n)
		return m
	}
	for i := 0; i < n; i++ {
		m.Name = append(m.Name, byte(r.u(8)))
	}
	m.Tail = r.u(64)
	return m
}

func writeBubbleMember(w *SchemaBitWriter, m bubbleMember) {
	w.WriteUint(uint64(uint32(m.Index)^0x80000000), 32)
	w.WriteUint(uint64(m.Kind+1), 2)
	w.WriteUint(uint64(m.Flags), 8)
	w.WriteUint(uint64(m.Owner+1), 2)
	w.WriteUint(uint64(m.Group+1), 5)
	w.WriteBit(m.Ready)
	w.WriteUint(uint64(m.Count), 20)
	w.WriteUint(uint64(m.Status), 8)
	w.WriteUint(uint64(m.Counter), 20)
	for _, v := range m.GroupStates {
		w.WriteUint(uint64(v), 8)
	}
	w.WriteUint(uint64(len(m.Name)), 8)
	for _, v := range m.Name {
		w.WriteUint(uint64(v), 8)
	}
	w.WriteUint(m.Tail, 64)
}

type towerBubbleState struct {
	tower, active             bool
	membersDirty              bool
	handoff                   bool
	snapshotSent, crossed     bool
	revision, responseContext uint32
	epoch                     byte
	memberVersion             byte
	sensorEpoch               byte
	sensorSequence            uint32
	sensorCount               uint32
	sensorCountPresent        bool
	sensorClockAt             time.Time
	sensorClockFrame          uint32
	sensorOwners              [65]bubbleSensorOwner
	sensorReleased            int // Slot plus one; zero means no pending reacquisition.
	sensorOwner               uint64
	purgeReceived             bool
	pendingScene              []byte
	current, requested        *bubbleReference
	members                   []bubbleMember
	global, world             []byte
	pending                   *bubbleRelease
}

type bubbleRelease struct {
	masks [entityMaskBytes]byte
	timer *time.Timer
	// A cinematic can retire multiple source groups in one batch.
	// Guardian preserves each group's mask in its own S17 response.
	sourceMasks map[byte]*[entityMaskBytes]byte
}

// observe is called only with Session.mu held, on the final outbound rows.
func (b *towerBubbleState) observe(resp SelectedAccountResponse) {
	if resp.Context > b.responseContext {
		b.responseContext = resp.Context
	}
	switch resp.RowKind {
	case SASensorAuthUpdate:
		b.observeSensorMap(resp.Body)
		if len(resp.Body) >= 6 {
			b.sensorEpoch = resp.Body[0]
			if resp.Body[1]&0x80 == 0 {
				seq := uint32(readMSBUintBits(resp.Body, 9, 32))
				if seq > b.sensorSequence {
					b.sensorSequence = seq
				}
			}
		}
	case SAGlobalActivityState:
		b.global = append([]byte(nil), resp.Body...)
		if len(resp.Body) == 302 && readMSBUintBits(resp.Body, globalActivityBubbleCountBit, 32) == 0x80000005 &&
			readMSBUintBits(resp.Body, globalActivityChecksumBit, 32) == 0xdf967705 {
			b.tower = true
		}
	case 0x02:
		b.world = append([]byte(nil), resp.Body...)
	case 0x17:
		if len(resp.Body) == 1538 {
			b.epoch = resp.Body[0]
		}
	case 0x18:
		if len(resp.Body) == 1538 {
			b.epoch = byte(readMSBUintBits(resp.Body, 3, 8))
		}
	case SAReplicateMembership:
		// Admission references can carry identity and peer optionals, even
		// for a solo player. The legacy bubble delta subset rejects those.
		// Decode the complete row before updating this group0-only cache.
		m, ok := decodeTowerMembership(resp.Body)
		if !ok {
			return
		}
		if m.Revision > b.revision {
			b.revision = m.Revision
		}
		if m.Groups != 1 {
			return
		}
		for _, g := range m.Slots[1:] {
			if g.Identity != nil || g.Authority != nil || g.DisconnectReason != nil {
				return
			}
		}
		if d := m.Slots[0].Authority; d != nil {
			if d.Current != nil {
				v := d.Current.bubbleReference
				b.current = &v
			}
			if d.Requested != nil {
				v := d.Requested.bubbleReference
				b.requested = &v
			}
		}
		if m.Members != nil {
			b.members = m.Members
			for _, member := range m.Members {
				if member.Index >= 0 {
					b.memberVersion = member.GroupStates[0]
					break
				}
			}
		}
	}
}

func (b *towerBubbleState) membership(d bubbleDelta, full bool) []byte {
	b.revision++
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteUint(uint64(b.revision), 32)
	w.WriteUint(1, 32) // Solo group 0.
	w.WriteBit(false)
	w.WriteBit(true)
	writeBubbleDelta(&w, d)
	w.WriteBit(false)
	w.WriteUint(0, 57) // Other 19 groups, three presence bits each.
	w.WriteBit(full)
	if full {
		for _, m := range b.members {
			writeBubbleMember(&w, m)
		}
		// Idle solo load event: 0x80800c93 and 0x80800bf9. No new
		// activity is launched while traversing this Tower instance.
		w.WriteUint(0, 8)
		w.WriteUint(1, 3)
		w.WriteUint(0x80000000, 32)
		w.WriteUint(1, 3)
		w.WriteUint(0, 8)
		w.WriteUint(0, 10)
		w.WriteUint(EmptyDefinitionHash, 32)
		w.WriteBit(false)
	}
	w.WriteUint(0, 3)
	return w.Bytes()
}

func (b *towerBubbleState) reconcileMembers(state int8) {
	retained := make(map[int32]bubbleMember)
	for _, m := range b.members {
		if m.Index >= 0 {
			retained[m.Index] = m
		}
	}
	// The solo peer retains only the current and requested bubble. In the
	// capture, requesting Hangar replaces an earlier pending index 0.
	byIndex := make(map[int32]bubbleMember)
	for _, ref := range []*bubbleReference{b.current, b.requested} {
		if ref == nil || ref.Index < 0 {
			continue
		}
		if m, ok := retained[ref.Index]; ok {
			byIndex[ref.Index] = m
		} else {
			byIndex[ref.Index] = bubbleMember{Index: ref.Index, Flags: 1, Owner: 1, Group: 0, Count: 1}
		}
	}
	indices := make([]int, 0, len(byIndex))
	for index := range byIndex {
		indices = append(indices, int(index))
	}
	sort.Ints(indices)
	b.members = nil
	for _, index := range indices {
		m := byIndex[int32(index)]
		m.Ready = state == 3 || (b.current != nil && m.Index == b.current.Index)
		m.GroupStates[0] = b.memberVersion
		b.members = append(b.members, m)
	}
	for len(b.members) < 40 {
		b.members = append(b.members, bubbleMember{Index: -1, Group: -1})
	}
}

func (b *towerBubbleState) referencedMembersReady() bool {
	for _, ref := range []*bubbleReference{b.current, b.requested} {
		if ref == nil || ref.Index < 0 {
			continue
		}
		ready := false
		for _, member := range b.members {
			if member.Index == ref.Index && member.Ready {
				ready = true
				break
			}
		}
		if !ready {
			return false
		}
	}
	return true
}

func (b *towerBubbleState) response(token [8]byte, kind SelectedAccountKind, body []byte) SelectedAccountResponse {
	b.responseContext++
	r := NewSelectedAccountResponse(token, kind, body)
	r.Context = b.responseContext
	return r
}

func (b *towerBubbleState) updates(token [8]byte, d bubbleDelta, full bool) []SelectedAccountResponse {
	out := []SelectedAccountResponse{b.response(token, SAReplicateMembership, b.membership(d, full))}
	for _, v := range []struct {
		k    SelectedAccountKind
		body []byte
	}{{0x01, b.global}, {0x02, b.world}} {
		if len(v.body) != 0 {
			out = append(out, b.response(token, v.k, append([]byte(nil), v.body...)))
		}
	}
	return out
}

func (s *Session) handleTowerBubble(ctx context.Context, req SelectedAccountRequest, ordinal int, requestContext uint32) (bool, error) {
	s.bubbleMu.Lock()
	defer s.bubbleMu.Unlock()
	selector, data, ok := selectedAccountSchemaBody(req)
	if !ok || selector != 0 {
		return false, nil
	}
	s.mu.Lock()
	b := &s.towerBubble
	if !b.tower || s.worldMissionSelected || s.worldMissionSecondaryActivity || s.worldMissionHostActivity || s.moonMissionSelected || s.marsMissionSelected || s.cosmodromePatrolSelected {
		s.mu.Unlock()
		return false, nil
	}
	var responses []SelectedAccountResponse
	handled := false
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		d, valid := parseBubbleDelta(data)
		if !valid {
			break
		}
		// Observe bootstrap references without replacing its existing join path.
		if d.Current != nil {
			b.current = d.Current
			b.membersDirty = true
		}
		if d.Requested != nil {
			b.requested = d.Requested
			b.membersDirty = true
		}
		if d.Flags != nil {
			// This byte is mirrored in each member's group-0 version.
			b.memberVersion = *d.Flags
		}
		if !b.active && b.current != nil && b.current.Index >= 0 && b.revision >= 5 && len(b.members) == 40 {
			b.active = true
		}
		if !b.active {
			break
		}
		// During a crossing this readiness write is immediately followed by
		// the new current/requested pair. Retail coalesces it into that update.
		if d.State != nil && *d.State == 4 && d.Current == nil && d.Requested == nil {
			handled = true
			break
		}
		full := d.Requested != nil && d.Current == nil || d.State != nil && (*d.State == 3 || *d.State == 2 && b.membersDirty)
		state := int8(2)
		if d.State != nil {
			state = *d.State
		}
		if d.Current != nil && (!b.snapshotSent || b.handoff) {
			body, err := towerBubbleSensorSnapshot(d.Current.Index, req.ServiceToken)
			if err != nil {
				s.mu.Unlock()
				return true, err
			}
			if b.handoff {
				// Initialize destination-local resources on a crossing, while
				// preserving activity-wide player/cinematic registries. Replaying
				// initial admission here rolls their live generations backwards.
				body, _, err = filterSensorRecords(body, func(k StorySensorKey) bool {
					return k.Key != 0x40aebf90 && k.Key != 0xf2d88bd0
				})
				if err != nil {
					s.mu.Unlock()
					return true, err
				}
				b.pendingScene = body
			} else {
				responses = append(responses, b.sceneResponses(req.ServiceToken, body)...)
			}
			b.snapshotSent = true
		}
		if d.Current != nil && b.handoff {
			d.State = nil
			// The capture already acknowledged state 3 before the crossing.
			// A fast crossing can combine it with the new references instead.
			full = state == 3 && !b.referencedMembersReady()
			b.handoff = false
		}
		if full {
			b.reconcileMembers(state)
			b.membersDirty = state == 3
		}
		responses = append(responses, b.updates(req.ServiceToken, d, full)...)
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
		handled = true
	case 0x20:
		if !b.active || len(data) != 1+entityMaskBytes || b.current == nil {
			break
		}
		if b.pending == nil {
			p := &bubbleRelease{}
			b.pending = p
			p.timer = time.AfterFunc(100*time.Millisecond, func() {
				if err := s.flushTowerBubbleRelease(ctx, p); err != nil && ctx.Err() == nil {
					slog.Warn("Tower bubble authority release", "error", err)
				}
			})
		}
		for i := range b.pending.masks {
			b.pending.masks[i] |= data[i+1]
		}
		handled = true
	case 0x19:
		if !b.active || len(data) != entityMaskBytes+2 || b.pending == nil {
			break
		}
		for i := range b.pending.masks {
			b.pending.masks[i] |= data[i+1]
		}
		handled = true
	case 0x1a:
		if !b.active || len(data) != entityMaskBytes+1 {
			break
		}
		r := newBubbleReader(data)
		kind := r.u(3)
		var w SchemaBitWriter
		w.WriteUint(kind, 3)
		b.epoch++
		w.WriteUint(uint64(b.epoch), 8)
		for i := 0; i < entityMaskBytes; i++ {
			w.WriteUint(r.u(8), 8)
		}
		if !r.padding() {
			b.epoch--
			break
		}
		responses = []SelectedAccountResponse{b.response(req.ServiceToken, 0x18, w.Bytes())}
		b.purgeReceived = true
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
		handled = true
	case SAActivityClientRequestRefresh, SAMembershipAcknowledgement:
		handled = b.active
	case SAKind06:
		if b.active {
			// Preserve initial Tower sensor behavior without allowing its
			// bundled membership fixtures to overwrite live bubble state.
			if !b.crossed {
				for _, name := range selectedAccountKind06FixtureNamesForPayload(req.Marshal()) {
					fixture, ok, err := LoadSelectedAccountBurstFixture(name)
					if err != nil {
						s.mu.Unlock()
						return true, err
					}
					if ok {
						for _, resp := range fixture.ResponsesForLiveRequest(req.Marshal()) {
							if resp.RowKind == SASensorAuthUpdate {
								responses = append(responses, b.sensorResponse(req.ServiceToken, resp.Body))
							}
						}
					}
				}
			}
			handled = true
		}
	case SAActivityClientKeepaliveRequest:
		if b.active {
			status := newSelectedAccountMinimalStatusResponse(req)
			responses = []SelectedAccountResponse{b.sensorResponse(req.ServiceToken, status.Body)}
			handled = true
		}
	case SASendClientHeartbeat, SAIncident, SAHighWater:
		handled = b.active
	case SAPeerLeaveRequest:
		if b.pending != nil {
			b.pending.timer.Stop()
		}
		*b = towerBubbleState{responseContext: b.responseContext}
	}
	s.mu.Unlock()
	if !handled {
		return false, nil
	}
	s.traceSelectedAccountResolution(req, ordinal, requestContext, "tower_bubble", nil, responses)
	if len(responses) == 0 {
		return true, nil
	}
	return true, s.sendSelectedAccountResponsesAndWait(ctx, responses)
}

func (s *Session) flushTowerBubbleRelease(ctx context.Context, p *bubbleRelease) error {
	s.bubbleMu.Lock()
	defer s.bubbleMu.Unlock()
	s.mu.Lock()
	b := &s.towerBubble
	if ctx.Err() != nil || s.closed.Load() || b.pending != p {
		s.mu.Unlock()
		return nil
	}
	b.pending = nil
	b.handoff = true
	b.purgeReceived = false
	b.pendingScene = nil
	b.crossed = true
	ref := *b.current
	ref.Ordinal = -1
	b.current = &ref
	var responses []SelectedAccountResponse
	if b.sensorOwner != 0 {
		if slot, ok := sensorSlotForBubble(ref.Index); ok {
			// Withdraw the source bubble owner before the entity claim.
			responses = append(responses, b.sensorMapResponse(s.serviceToken, slot, false))
			b.sensorReleased = slot + 1
		}
	}
	responses = append(responses, b.response(s.serviceToken, SAReplicateMembership, b.membership(bubbleDelta{Current: &ref}, false)))
	b.epoch++
	body := append([]byte{b.epoch}, p.masks[:]...)
	body = append(body, 0xa0) // 3-bit authority kind 1 (biased by four), padding.
	responses = append(responses, b.response(s.serviceToken, 0x17, body))
	s.mu.Unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, responses)
}
