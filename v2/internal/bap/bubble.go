package bap

// Tower bubble changes stay on the existing selected-account connection. The
// codecs below follow the June 16 Tower/Hangar round trip and the 1.24 schemas
// 0x80800c56, 0x80800d9f, 0x80800d82, 0x808009ed and 0x80800c6f.
// See notes/bubble-transitions.md for wire boundaries and scope.

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

const entityMaskBytes = 3 * 512

// selectedAccountSchemaBody exposes C08's header and complete native schema.
func selectedAccountSchemaBody(req SelectedAccountRequest) (uint32, []byte, bool) {
	return req.UnknownHeader, req.Body, true
}

type bubbleReader struct {
	*SchemaBitReader
	build bapwire.ClientBuild
	err   error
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
	Ordinal int32
	Hash    uint32
	Index   int32
	// The normal native builder derives Kind 0/1 from "in-public-bubble".
	// Kind -1 and 2, and Mode meanings, remain unresolved. No social or
	// join-privacy equivalence is established.
	Kind, Mode int8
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
	authority := readWorldDelta(r)
	d := bubbleDelta{Flags: authority.Flags, OtherFlags: authority.OtherFlags, State: authority.State}
	// The reference-only adapter intentionally rejects richer authority changes.
	// The shared decoder still validates every nested field before this policy.
	if len(authority.Identity) != 0 || len(authority.IdentityArrays) != 0 || authority.ResetState != nil || authority.SliceTransitionState != nil {
		r.err = fmt.Errorf("unsupported bubble authority fields")
	}
	reference := func(v *worldReference) *bubbleReference {
		if v == nil {
			return nil
		}
		if v.Peer != nil || v.Extra != nil {
			r.err = fmt.Errorf("unsupported extended bubble reference")
		}
		return &v.bubbleReference
	}
	d.Current, d.Requested = reference(authority.Current), reference(authority.Requested)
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
	// Unknown20 is a native unsigned 20-bit field. The server populates
	// local-group membership bits; the native bit-index meaning is unresolved.
	Unknown20   uint32 `json:"Count"`
	Status      byte
	Counter     uint32
	GroupStates [20]byte
	Name        []byte
	Tail        uint64
}

func readBubbleMember(r *bubbleReader) bubbleMember {
	m := bubbleMember{Index: int32(uint32(r.u(32)) ^ 0x80000000), Kind: int8(r.u(2)) - 1, Flags: byte(r.u(8)), Owner: int8(r.u(2)) - 1, Group: int8(r.u(5)) - 1, Ready: r.bit(), Unknown20: uint32(r.u(20)), Status: byte(r.u(8)), Counter: uint32(r.u(20))}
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
	w.WriteUint(uint64(m.Unknown20), 20)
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
	orbisPlayerAssignments map[uint64]int32 // Admitted character -> actually observed signed native word.
	build                  bapwire.ClientBuild
	admittedGroup          bool // Core-bound cache; legacy shared-room observers retain their solo guard.
	localGroup             int  // Admitted membership slot; legacy solo construction owns slot zero.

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
	sensorReleased            [65]bool // Source maps awaiting reacquisition before scene publication.
	sensorOwner               uint64
	purgeReceived             bool // C1a request received and the server S18 purge queued.
	pendingScene              []byte
	pendingDestinationScene   *pendingDestinationScene
	sharedScene               *bubbleReference // Last successfully initialized shared client scene.
	current, requested        *bubbleReference
	members                   []bubbleMember
	global, world             []byte
	entityReleases            map[byte]*entityAuthorityRelease
	claimEpochStarted         bool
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
		if state, err := parseGlobalActivityForBuild(resp.Body, b.build); err == nil && state.ActiveActivityIndex == 1 && string(bytes.TrimRight(state.ActivityIdentifier[:], "\x00")) == activityDefinitions[towerActivity].Global.ActivityIdentifier {
			b.tower = true
		}
	case 0x02:
		b.world = append([]byte(nil), resp.Body...)
	case 0x2a:
		if len(resp.Body) == 2 {
			b.epoch = resp.Body[0]
		}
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
		// Decode the complete row before updating the admitted group cache.
		m, ok := decodeTowerMembership(resp.Body)
		if !ok {
			return
		}
		if m.Revision > b.revision {
			b.revision = m.Revision
		}
		if !b.admittedGroup {
			if m.Groups != 1 {
				return
			}
			for _, group := range m.Slots[1:] {
				if group.Identity != nil || group.Authority != nil || group.DisconnectReason != nil {
					return
				}
			}
		}
		if b.localGroup < 0 || b.localGroup >= len(m.Slots) {
			return
		}
		if d := m.Slots[b.localGroup].Authority; d != nil {
			if d.Current != nil {
				v := d.Current.bubbleReference
				b.setCurrent(&v)
			}
			if d.Requested != nil {
				v := d.Requested.bubbleReference
				b.requested = &v
			}
		}
		if m.Members != nil {
			b.members = m.Members
			for _, member := range m.Members {
				if member.Index >= 0 && member.Unknown20&(1<<b.localGroup) != 0 {
					b.memberVersion = member.GroupStates[b.localGroup]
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
		(MembershipLoadState{Goal: WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}}).write(&w)
		w.WriteBit(false)
	}
	w.WriteUint(0, 3)
	return w.Bytes()
}

// Stages 3 and 4 both permit the requested member to become ready. Stage 4
// can follow 3 or arrive directly for a private scene (retail July30 frame27878).
// The native symbolic stage names are unresolved; higher values are not assumed
// to imply readiness. An omitted stage leaves existing readiness unchanged.
const (
	worldMemberReadyStage3 int8 = 3
	worldMemberReadyStage4 int8 = 4
)

func worldMemberReadyAtStage(state int8) bool {
	return state == worldMemberReadyStage3 || state == worldMemberReadyStage4
}

func (b *towerBubbleState) reconcileMembers(state *int8) {
	if b.localGroup < 0 || b.localGroup >= 20 {
		return
	}
	groupMask := uint32(1) << b.localGroup
	retained := make(map[int32]bubbleMember)
	for _, m := range b.members {
		if m.Index >= 0 {
			retained[m.Index] = m
		}
	}
	// This group retains its current/requested bubbles. Other groups keep
	// their participation when this admission moves to another scene.
	byIndex := make(map[int32]bubbleMember)
	for index, member := range retained {
		member.Unknown20 &^= groupMask
		if member.Unknown20 != 0 {
			byIndex[index] = member
		}
	}
	used := make(map[int32]bool)
	for _, ref := range []*bubbleReference{b.current, b.requested} {
		if ref == nil || ref.Index < 0 {
			continue
		}
		used[ref.Index] = true
		if m, ok := retained[ref.Index]; ok {
			m.Unknown20 |= groupMask
			byIndex[ref.Index] = m
		} else {
			byIndex[ref.Index] = bubbleMember{Index: ref.Index, Flags: 1, Owner: 1, Group: int8(b.localGroup), Unknown20: groupMask}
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
		if used[m.Index] && m.Group == int8(b.localGroup) && state != nil {
			m.Ready = worldMemberReadyAtStage(*state)
		}
		if m.Group == int8(b.localGroup) && b.current != nil && m.Index == b.current.Index {
			m.Ready = true
		}
		if used[m.Index] {
			m.GroupStates[b.localGroup] = b.memberVersion
		}
		b.members = append(b.members, m)
	}
	for len(b.members) < 40 {
		b.members = append(b.members, bubbleMember{Index: -1, Group: -1})
	}
}

// Compare all encoded member state. Nil and empty descriptor bytes have the
// same wire representation; no other presence or generation is discarded.
func sameBubbleMembers(a, b []bubbleMember) bool {
	if len(a) != len(b) {
		return false
	}
	for i, left := range a {
		right := b[i]
		if left.Index != right.Index || left.Kind != right.Kind || left.Flags != right.Flags ||
			left.Owner != right.Owner || left.Group != right.Group || left.Ready != right.Ready ||
			left.Unknown20 != right.Unknown20 || left.Status != right.Status || left.Counter != right.Counter ||
			left.GroupStates != right.GroupStates || left.Tail != right.Tail || !bytes.Equal(left.Name, right.Name) {
			return false
		}
	}
	return true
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
	destination := s.selectedCore != nil && s.selectedCore.Catalog != ""
	if !destination && (!b.tower || s.cosmodromePatrolSelected) {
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
			b.setCurrent(d.Current)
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
		reconcileState := d.State
		state := int8(2)
		if d.State != nil {
			state = *d.State
		}
		if d.Current != nil && (!b.snapshotSent || b.handoff) {
			var characters [20]uint64
			if s.resourceJoin != nil {
				characters[0] = s.resourceJoin.Identity.CharacterKey
			}
			body, err := towerBubbleSensorSnapshot(d.Current.Index, characters)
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
				b.setPendingScene(body)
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
			b.reconcileMembers(reconcileState)
			b.membersDirty = state == 3
		}
		responses = append(responses, b.updates(req.ServiceToken, d, full)...)
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
		handled = true
	case 0x20, 0x19:
		mask, err := parseEntityAuthorityMask(data, req.Kind == 0x19)
		if !b.active || err != nil {
			break
		}
		next, rows := b.prepareEntityAuthority(req.ServiceToken, mask, req.Kind == 0x20)
		core := s.selectedCore
		s.mu.Unlock()
		s.traceSelectedAccountResolution(req, ordinal, requestContext, "tower_bubble", rows)
		return true, s.publishEntityAuthority(ctx, b, core, next, rows)
	case 0x1a:
		purge, err := parseEntityAuthorityPurge(data)
		if !b.active || err != nil {
			break
		}
		b.epoch++
		responses = []SelectedAccountResponse{b.response(req.ServiceToken, 0x18, purge.acknowledgement(b.epoch))}
		b.acknowledgeEntityPurge(purge)
		responses = append(responses, b.readySceneResponses(req.ServiceToken)...)
		handled = true
	case SAActivityClientRequestRefresh, SAMembershipAcknowledgement:
		handled = b.active
	case SAActivityClientKeepaliveRequest:
		if b.active && s.ownsSensorIdle(s.sensorIdle) {
			handled = true
		} else if b.active {
			status := newSelectedAccountMinimalStatusResponse(req)
			responses = []SelectedAccountResponse{b.sensorResponse(req.ServiceToken, status.Body)}
			handled = true
		}
	case SASendClientHeartbeat, SAIncident, SAHighWater:
		handled = b.active
	case SAPeerLeaveRequest:
		s.stopSensorIdle()
		*b = towerBubbleState{build: b.build, responseContext: b.responseContext}
	}
	s.mu.Unlock()
	if !handled {
		return false, nil
	}
	s.traceSelectedAccountResolution(req, ordinal, requestContext, "tower_bubble", responses)
	if len(responses) == 0 {
		return true, nil
	}
	return true, s.sendSelectedAccountResponsesAndWait(ctx, responses)
}
