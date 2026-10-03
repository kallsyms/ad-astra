package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"time"
)

// The trailing 20-bit membership fields are bit masks, not counts:
// retail reserves slot 1 by changing the second mask from 1 to 3.
func mergeTowerMembership(dst *towerMembership, d towerMembership) {
	dst.Revision, dst.Groups = d.Revision, d.Groups
	for i, g := range d.Slots {
		p := &dst.Slots[i]
		if g.Identity != nil {
			p.Identity = g.Identity
		}
		if g.DisconnectReason != nil {
			p.DisconnectReason = g.DisconnectReason
		}
		if g.Authority != nil {
			if p.Authority == nil {
				p.Authority = &worldAuthority{}
			}
			mergeWorldAuthority(p.Authority, *g.Authority)
		}
	}
	if d.Members != nil {
		dst.Members = d.Members
		dst.Load = d.Load
	}
	if d.Owner != nil {
		dst.Owner = d.Owner
	}
	for i, p := range d.Counters {
		if p != nil {
			dst.Counters[i] = p
		}
	}
}
func mergeWorldAuthority(dst *worldAuthority, d worldAuthority) {
	if dst.Identity == nil {
		dst.Identity = map[int]uint64{}
	}
	if dst.IdentityArrays == nil {
		dst.IdentityArrays = map[int][]byte{}
	}
	for k, v := range d.Identity {
		dst.Identity[k] = v
	}
	for k, v := range d.IdentityArrays {
		dst.IdentityArrays[k] = v
	}
	if d.Current != nil {
		dst.Current = d.Current
	}
	if d.Requested != nil {
		dst.Requested = d.Requested
	}
	if d.Flags != nil {
		dst.Flags = d.Flags
	}
	if d.OtherFlags != nil {
		dst.OtherFlags = d.OtherFlags
	}
	if d.State != nil {
		dst.State = d.State
	}
	dst.WorldPresent = dst.WorldPresent || d.WorldPresent
	if d.ExtraState != nil {
		dst.ExtraState = d.ExtraState
	}
	if d.GoalState != nil {
		dst.GoalState = d.GoalState
	}
}
func (s *Session) towerRoom() *towerInstance {
	if s.server == nil || !s.server.SharedTower {
		return nil
	}
	s.server.Registry.towerMu.Lock()
	defer s.server.Registry.towerMu.Unlock()
	return s.sharedTower
}

// A newly elected host can be any local profile. Correct the solo bootstrap
// before it initializes the shared model; later multi-player rows retain all
// participants' identities and must not undergo self-key substitutions.
func (s *Session) observeSharedTower(response SelectedAccountResponse) {
	a := s.towerRoom()
	if a == nil || s.role != "activity" {
		return
	}
	// Transfer typed admission ownership before taking the room lock. Never
	// inspect another live session under that lock, including during promotion.
	var initialBoard *ActivityScoreboard
	var clock sensorClockState
	if response.RowKind == SASensorAuthUpdate {
		s.mu.Lock()
		clock = s.towerBubble.sensorClock()
		if core := s.selectedCore; core != nil && core.Catalog == "" && core.Role == SelectedAccountPrimaryStream {
			if board, ok := core.admissionScoreboard(StorySensorKey{0x40aebf90, 15, 0}).(ActivityScoreboard); ok {
				initialBoard = &board
			}
		}
		s.mu.Unlock()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired || s.sharedTowerMain != a.host {
		return
	}
	if a.world == nil {
		a.world = s
		a.streams = map[*Session]int{s: 0}
	}
	if a.world != s {
		return
	}
	if response.RowKind == 0 && len(response.Body) == entityMaskBytes {
		for i, b := range response.Body {
			a.allocated[i] |= b
		}
	}
	if response.RowKind == SASensorAuthUpdate {
		a.clock.retain(clock)
	}
	if a.scoreboard == nil && initialBoard != nil {
		a.scoreboard = initialBoard
	}
	if response.RowKind == SAReplicateMembership {
		if m, ok := decodeTowerMembership(response.Body); ok {
			mergeTowerMembership(&a.state, m)
		}
	}
}

// A peer request contains the 32-bit membership generation, a five-bit array
// count, and that many 40-byte identities (80800c2d). July 28 frame 1256
// reserves the identity subsequently echoed in frame 1283, slot 1.
// Native 273ff8 -> 13db80 copies membership+4 (Groups), not its revision.
func decodeTowerReservations(data []byte) (uint32, [][]byte, bool) {
	r := newBubbleReader(data)
	generation := uint32(r.u(32))
	n := int(r.u(5))
	if n < 1 || n > 20 {
		return 0, nil, false
	}
	ids := make([][]byte, n)
	for i := range ids {
		ids[i] = readOpaqueBits(r, 320)
	}
	return generation, ids, r.padding()
}
func (s *Session) handleSharedTower(ctx context.Context, req SelectedAccountRequest, ordinal int, requestContext uint32) (bool, error) {
	s.bindTowerStream()
	a := s.towerRoom()
	if a == nil {
		return false, nil
	}
	a.events.Lock()
	defer a.events.Unlock()
	if req.Kind == SAPeerLeaveRequest {
		s.leaveSharedTower()
		s.retireSelectedAccountCore()
		return true, nil
	}
	if req.Kind == SAClientIdentityUpdate {
		_, identity, ok := selectedAccountSchemaBody(req)
		if !ok {
			return true, fmt.Errorf("missing Tower client identity")
		}
		return true, s.updateTowerIdentity(ctx, a, identity)
	}
	if err := a.flushDepartures(ctx); err != nil {
		return true, err
	}
	a.mu.Lock()
	isGuest := s.sharedTowerMain != a.host
	isWorld := a.world == s
	hostSlot := a.streams[a.world]
	hostAuth := a.state.Slots[hostSlot].Authority
	hostLoaded := hostAuth != nil && hostAuth.Current != nil && hostAuth.Current.Index >= 0
	_, joined := a.streams[s]
	shared := a.managed || len(a.streams) > 1 || req.Kind == 0x13 && a.world == s
	a.mu.Unlock()
	// Reserving a peer changes the host's identity revision before that peer
	// opens its activity stream. The solo bubble handler does not mirror these
	// identity-only deltas. Keep them in the shared snapshot even with one
	// participant, otherwise the guest receives the host's stale revision.
	if req.Kind == SAClientAuthoritativeDataUpdate && isWorld && hostLoaded && !shared {
		_, data, valid := selectedAccountSchemaBody(req)
		auth, decoded := decodeWorldAuthority(data)
		if valid && decoded && !auth.WorldPresent && auth.ExtraState == nil && auth.GoalState == nil && (len(auth.Identity) != 0 || len(auth.IdentityArrays) != 0) {
			d := towerMembership{}
			d.Slots[hostSlot].Authority = &auth
			return true, a.emitMembership(ctx, d)
		}
	}
	if req.Kind == SAKind06 {
		_, data, _ := selectedAccountSchemaBody(req)
		if slot, fresh := a.observePlayerSense(s, data); fresh {
			if shared {
				body, err := towerBubbleSensorSnapshot(24)
				if err != nil {
					return true, err
				}
				body, err = a.playerScene(body, slot)
				if err != nil {
					return true, err
				}
				a.mu.Lock()
				var targets []*Session
				for peer := range a.streams {
					targets = append(targets, peer)
				}
				a.mu.Unlock()
				for _, peer := range targets {
					peer.mu.Lock()
					row := peer.towerBubble.sensorResponse(peer.serviceToken, body)
					peer.mu.Unlock()
					if err := a.publishToPeer(ctx, peer, []SelectedAccountResponse{row}); err != nil {
						return true, err
					}
				}
			}
		}
	}
	if req.Kind == SAJoinRequest && isGuest {
		return s.joinSharedTower(ctx, a, req)
	}
	if (isGuest && joined) || shared {
		if handled, err := s.updateSharedTower(ctx, a, req); handled || err != nil {
			return handled, err
		}
	}
	if req.Kind == SAReleasePeerReservation {
		return true, s.releaseTowerReservation(ctx, a, req)
	}
	if req.Kind != SARequestPeerReservation {
		return false, nil
	}
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok {
		return true, fmt.Errorf("missing Tower reservation selector")
	}
	seq, ids, ok := decodeTowerReservations(data)
	if !ok {
		return true, fmt.Errorf("invalid Tower reservation")
	}
	a.mu.Lock()
	if a.retired || s != a.world {
		a.mu.Unlock()
		return true, fmt.Errorf("tower reservation from non-host stream")
	}
	m, err := reserveTowerPeers(a.state, hostSlot, ids)
	if err != nil {
		a.mu.Unlock()
		return true, err
	}
	// Catch up the solo bootstrap's omitted recipient-mask delta. Reservations
	// do not themselves become replication recipients.
	a.state.enableRequestedRecipients()
	m.Counters[2] = a.state.Counters[2]
	a.mu.Unlock()
	s.bubbleMu.Lock()
	s.mu.Lock()
	s.towerBubble.revision++
	m.Revision = s.towerBubble.revision
	resp := s.towerBubble.response(req.ServiceToken, SAReplicateMembership, m.marshal())
	s.mu.Unlock()
	s.bubbleMu.Unlock()
	slog.Info("shared Tower reserved peers", "session", s.id, "request", seq, "mask", *m.Counters[1])
	s.traceSelectedAccountResolution(req, ordinal, requestContext, "shared_tower_reservation", []SelectedAccountResponse{resp})
	return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{resp})
}

// Build an all-or-nothing reservation delta. The membership schema has twenty
// slots, but that is not permission to admit twenty players to a Tower.
func reserveTowerPeers(state towerMembership, hostSlot int, ids [][]byte) (towerMembership, error) {
	limit := worldPlayerLimit("tower")
	if hostSlot < 0 || hostSlot >= limit {
		return towerMembership{}, fmt.Errorf("tower host slot outside player limit")
	}
	mask := uint32(1) << hostSlot
	if p := state.Counters[1]; p != nil {
		mask |= *p
	}
	if mask>>limit != 0 {
		return towerMembership{}, fmt.Errorf("tower reservation mask outside player limit")
	}
	m := towerMembership{Groups: state.Groups}
	identities := state.Slots
	for _, id := range ids {
		if len(id) != 40 {
			return towerMembership{}, fmt.Errorf("invalid Tower peer identity")
		}
		slot := -1
		for i := 0; i < limit; i++ {
			if mask&(1<<i) != 0 && len(identities[i].Identity) == 40 && bytes.Equal(identities[i].Identity[:32], id[:32]) {
				slot = i
				break
			}
		}
		if slot < 0 {
			for i := 0; i < limit; i++ {
				if mask&(1<<i) == 0 {
					slot = i
					break
				}
			}
		}
		if slot < 0 {
			return towerMembership{}, fmt.Errorf("tower reservation capacity exceeded")
		}
		identities[slot].Identity = append([]byte(nil), id...)
		m.Slots[slot].Identity = identities[slot].Identity
		none := towerDisconnectNone
		m.Slots[slot].DisconnectReason = &none
		mask |= 1 << slot
	}
	m.Counters[1] = &mask
	return m, nil
}

// A broadcast failure belongs to its destination, not to the client whose
// event caused the broadcast. Bound acknowledgement waits even if that peer's
// writer has exited while its reader is still waiting for TCP input.
func (a *towerInstance) publishToPeer(ctx context.Context, peer *Session, rows []SelectedAccountResponse) error {
	a.mu.Lock()
	active := !a.retired && a.members[peer.sharedTowerMain]
	a.mu.Unlock()
	if !active {
		return nil
	}
	sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := peer.sendSelectedAccountResponsesAndWait(sendCtx, rows); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		slog.Warn("shared Tower peer write failed", "session", peer.id, "error", err)
		peer.closeTowerGeneration()
		if peer.conn != nil {
			_ = peer.conn.Close()
		}
	}
	return nil
}

// Disconnect callbacks may run while another stream holds events. Queue their
// removals under mu, then publish on the next serialized activity request.
func (a *towerInstance) flushDepartures(ctx context.Context) error {
	a.mu.Lock()
	mask := a.departed
	if mask == 0 || a.retired {
		a.mu.Unlock()
		return nil
	}
	a.departed = 0
	d := towerMembership{Members: append([]bubbleMember(nil), a.state.Members...), Load: append([]byte(nil), a.state.Load...)}
	for i, value := range a.state.Counters {
		if value != nil {
			copy := *value
			d.Counters[i] = &copy
		}
	}
	for i := range d.Slots {
		if mask&(1<<i) != 0 {
			d.Slots[i].Authority = clearedTowerAuthority()
			// BAP departure and P2P transport lifetime are independent. The
			// native host needs this reason to retire its reservation cache.
			reason := towerDisconnectRemoved
			d.Slots[i].DisconnectReason = &reason
		}
	}
	if a.promoted {
		a.promoted = false
		slot := a.streams[a.world]
		d.Owner = append([]byte(nil), a.state.Slots[slot].Identity[:8]...)
		a.state.Groups++
		d.Slots[slot].Authority = &worldAuthority{Identity: map[int]uint64{0: 3, 7: 0x80000001}, IdentityArrays: map[int][]byte{8: d.Owner}}
		for i := range d.Members {
			m := &d.Members[i]
			if m.Index < 0 || m.Group < 0 || mask&(1<<m.Group) == 0 {
				continue
			}
			m.Group, m.Owner = int8(slot), 1
			m.Flags++
			for _, pair := range []struct {
				source      *worldReference
				destination **worldReference
			}{
				{a.state.Slots[slot].Authority.Current, &d.Slots[slot].Authority.Current},
				{a.state.Slots[slot].Authority.Requested, &d.Slots[slot].Authority.Requested},
			} {
				if pair.source != nil && pair.source.Index == m.Index {
					ref := *pair.source
					ref.Peer = &worldPeer{Flags: m.Flags - 1, Role: 0}
					*pair.destination = &ref
				}
			}
		}
		slog.Info("shared Tower world host migrated", "host", a.host.id, "slot", slot, "generation", a.state.Groups)
	}
	a.mu.Unlock()
	// Retail advances the replication epoch before withdrawing an established
	// recipient (September 11 frames 2084 and 15865). Without that barrier the
	// native replication view may treat the lost send gate as a fatal failure.
	if err := a.advanceEpoch(ctx); err != nil {
		return err
	}
	if err := a.emitMembership(ctx, d); err != nil {
		return err
	}
	for slot := range d.Slots {
		if mask&(1<<slot) == 0 {
			continue
		}
		body, err := towerBubbleSensorSnapshot(24)
		if err == nil {
			body, err = a.playerScene(body, slot)
		}
		if err != nil {
			return err
		}
		if err := a.publishPlayerScene(ctx, body); err != nil {
			return err
		}
	}
	return a.beginRecovery(ctx)
}

// The native host remembers reservations by MAC (275690/271174). It only
// removes that cache entry after sending C0d and observing reservation loss
// (2758a8). Clearing the mask at TCP loss suppresses every future C0c for it.
func (s *Session) releaseTowerReservation(ctx context.Context, a *towerInstance, req SelectedAccountRequest) error {
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok || len(data) != 16 {
		return fmt.Errorf("invalid Tower reservation release")
	}
	a.mu.Lock()
	if a.world != s {
		// A fireteam follower can retire its old peer-reservation cache after
		// joining (live C0d targets the still-connected leader). It has no
		// authority to revoke another world's reservations. Ignore this stale
		// cleanup instead of tearing down its healthy activity and main streams.
		a.mu.Unlock()
		return nil
	}
	reserved, connected := uint32(0), uint32(0)
	if a.state.Counters[1] != nil {
		reserved = *a.state.Counters[1]
	}
	if a.state.Counters[0] != nil {
		connected = *a.state.Counters[0]
	}
	d := towerMembership{}
	found := false
	for slot, group := range a.state.Slots {
		bit := uint32(1) << slot
		if reserved&bit == 0 || connected&bit != 0 || len(group.Identity) != 40 || !bytes.Equal(group.Identity[:8], data[8:16]) {
			continue
		}
		reserved &^= bit
		d.Slots[slot].Identity = make([]byte, 40)
		d.Slots[slot].Authority = releasedTowerAuthority()
		none := towerDisconnectNone
		d.Slots[slot].DisconnectReason = &none
		found = true
	}
	a.mu.Unlock()
	if !found {
		return nil
	}
	d.Counters[1] = &reserved
	return a.emitMembership(ctx, d)
}

// Retail frame 2086 follows invalidation (2084) with an empty reusable slot.
// The biased revision defaults differ from the invalid -1 sentinels above.
func releasedTowerAuthority() *worldAuthority {
	return &worldAuthority{
		Identity: map[int]uint64{5: 0, 6: 0x80000000, 7: 0x80000000},
		Current:  &worldReference{}, Requested: &worldReference{}, WorldPresent: true,
		GoalState: []byte{0x20, 0, 8, 0, 0, 0, 4, 0, 0, 0, 0},
	}
}

// Retail's departed-group delta (September 11 frame 15865) invalidates the
// peer revisions and both bubble references, not just its role and address.
func clearedTowerAuthority() *worldAuthority {
	zero, state := byte(0), int8(0)
	emptyReference := func() *worldReference {
		return &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Hash: 2166136261, Index: -1}, Peer: &worldPeer{Record: []byte{}}}
	}
	return &worldAuthority{
		Identity:       map[int]uint64{0: 0, 2: 0, 3: 0, 5: ^uint64(0), 6: 0x7fffffff, 7: 0x7fffffff},
		IdentityArrays: map[int][]byte{1: bytes.Repeat([]byte{0x80}, 128), 8: make([]byte, 8)},
		Current:        emptyReference(), Requested: emptyReference(), Flags: &zero, State: &state, WorldPresent: true,
	}
}

func (a *towerInstance) publishPlayerScene(ctx context.Context, body []byte) error {
	a.mu.Lock()
	var peers []*Session
	for peer := range a.streams {
		peers = append(peers, peer)
	}
	a.mu.Unlock()
	for _, peer := range peers {
		peer.mu.Lock()
		row := peer.towerBubble.sensorResponse(peer.serviceToken, body)
		peer.mu.Unlock()
		if err := a.publishToPeer(ctx, peer, []SelectedAccountResponse{row}); err != nil {
			return err
		}
	}
	return nil
}

func (a *towerInstance) advanceEpoch(ctx context.Context) error {
	a.mu.Lock()
	var targets []*Session
	for peer := range a.streams {
		targets = append(targets, peer)
	}
	world := a.world
	a.mu.Unlock()
	if world == nil {
		return nil
	}
	world.mu.Lock()
	epoch := world.towerBubble.epoch + 1
	world.mu.Unlock()
	for _, peer := range targets {
		peer.mu.Lock()
		peer.towerBubble.epoch = epoch
		row := peer.towerBubble.response(peer.serviceToken, 0x2a, []byte{epoch, 0})
		peer.mu.Unlock()
		if err := a.publishToPeer(ctx, peer, []SelectedAccountResponse{row}); err != nil {
			return err
		}
	}
	return nil
}

func (a *towerInstance) emitMembership(ctx context.Context, d towerMembership) error {
	a.mu.Lock()
	if a.retired {
		a.mu.Unlock()
		return nil
	}
	d.Revision = a.state.Revision + 1
	d.Groups = a.state.Groups
	mergeTowerMembership(&a.state, d)
	if a.state.enableRequestedRecipients() {
		d.Counters[2] = a.state.Counters[2]
	}
	targets := make([]*Session, 0, len(a.streams))
	for s := range a.streams {
		targets = append(targets, s)
	}
	a.mu.Unlock()
	body := d.marshal()
	for _, s := range targets {
		s.bubbleMu.Lock()
		s.mu.Lock()
		b := &s.towerBubble
		r := b.response(s.serviceToken, SAReplicateMembership, body)
		responses := []SelectedAccountResponse{r}
		if len(b.global) != 0 {
			responses = append(responses, b.response(s.serviceToken, 1, append([]byte(nil), b.global...)))
		}
		if len(b.world) != 0 {
			responses = append(responses, b.response(s.serviceToken, 2, append([]byte(nil), b.world...)))
		}
		s.mu.Unlock()
		s.bubbleMu.Unlock()
		if err := a.publishToPeer(ctx, s, responses); err != nil {
			return err
		}
	}
	return nil
}
func (s *Session) joinSharedTower(ctx context.Context, a *towerInstance, req SelectedAccountRequest) (bool, error) {
	_, join, err := ParseSelectedAccountJoinRequest(req.Marshal())
	if err != nil {
		return true, err
	}
	local := newSelectedAccountGroup(join)
	a.mu.Lock()
	if a.scoreboard == nil {
		a.mu.Unlock()
		return true, fmt.Errorf("shared Tower has no admitted room scoreboard")
	}
	if a.retired || !a.members[s.sharedTowerMain] {
		a.mu.Unlock()
		return true, fmt.Errorf("tower join is not admitted by Director")
	}
	if admitted, exists := a.admissions[s]; exists {
		if admitted.Identity != join.Identity || admitted.ServiceToken != join.ServiceToken {
			a.mu.Unlock()
			return true, fmt.Errorf("shared Tower stream already has another admitted identity")
		}
		membership := a.state.marshal()
		clock := a.clock
		a.mu.Unlock()
		clock.advance(time.Now())
		s.mu.Lock()
		epoch := s.towerBubble.epoch
		clock.retain(s.towerBubble.sensorClock())
		s.mu.Unlock()
		result, err := s.selectedAccountHostState(epoch, clock.Sequence).JoinResult(join)
		if err != nil {
			return true, err
		}
		body, err := result.Marshal()
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		rows := []SelectedAccountResponse{s.towerBubble.generatedResponse(req.ServiceToken, 4, body), s.towerBubble.generatedResponse(req.ServiceToken, SAReplicateMembership, membership)}
		s.mu.Unlock()
		return true, s.sendSelectedAccountResponsesAndWait(ctx, rows)
	}
	slot := -1
	for i, g := range a.state.Slots {
		if i < worldPlayerLimit("tower") && i != a.streams[a.world] && len(g.Identity) == 40 && bytes.Equal(g.Identity[:32], local.Identity[:32]) {
			slot = i
			break
		}
	}
	if slot < 0 {
		a.mu.Unlock()
		return true, fmt.Errorf("tower join has no peer reservation")
	}
	local.Authority.Identity[0] = 2 // connected to an existing world host
	local.Authority.Identity[3] = 0
	local.Authority.IdentityArrays[8] = append([]byte(nil), a.state.Owner...)
	a.state.Slots[slot] = local
	a.heldReservations &^= 1 << slot
	a.playerSense[slot] = nil
	mask := uint32(1 << slot)
	if p := a.state.Counters[0]; p != nil {
		mask |= *p
	}
	a.state.Counters[0] = &mask
	reserved := uint32(1 << slot)
	if p := a.state.Counters[1]; p != nil {
		reserved |= *p
	}
	a.state.Counters[1] = &reserved
	a.state.Revision++
	if a.streams == nil {
		a.streams = map[*Session]int{a.world: 0}
	}
	a.streams[s] = slot
	if a.admissions == nil {
		a.admissions = map[*Session]SelectedAccountJoin{}
	}
	a.admissions[s] = join
	a.managed = true
	snapshot, ok := decodeTowerMembership(a.state.marshal())
	host := a.world
	clock := a.clock
	board, boardErr := a.scoreboardRecordLocked()
	a.mu.Unlock()
	if boardErr != nil {
		return true, boardErr
	}
	if !ok {
		return true, fmt.Errorf("invalid shared Tower snapshot")
	}
	// Allocate from the shared world pool; the host may already have
	// hundreds of indices beyond its initial hundred-slot bootstrap grant.
	shifted, err := a.allocateEntities([3]int{initialPlayerEntityGrant, 0, 0})
	if err != nil {
		return true, err
	}
	host.mu.Lock()
	global := append([]byte(nil), host.towerBubble.global...)
	world := append([]byte(nil), host.towerBubble.world...)
	owners := host.towerBubble.sensorOwners
	epoch := host.towerBubble.epoch
	clock.retain(host.towerBubble.sensorClock())
	host.mu.Unlock()
	clock.advance(time.Now())
	result, err := s.selectedAccountHostState(epoch, clock.Sequence).JoinResult(join)
	if err != nil {
		return true, err
	}
	joinResult, err := result.Marshal()
	if err != nil {
		return true, err
	}
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteBit(true)
	for range 65 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteUint(0x80000005, 32)
	for _, o := range owners {
		w.WriteBit(o.owner != 0)
		if o.owner != 0 {
			w.WriteUint(o.owner, 64)
		}
		w.WriteBit(o.owner != 0)
		if o.owner != 0 {
			w.WriteUint(uint64(o.generation), 16)
		}
		w.WriteBit(o.ready)
	}
	w.WriteUint(uint64(clock.Sequence+1), 32)
	w.WriteBit(true) // a fresh client stream receives the current room scoreboard
	w.WriteBit(true)
	w.WriteUint(0x40aebf90, 32)
	w.WriteUint(16, 7)
	w.WriteUint(32768, 16)
	w.WriteUint(uint64(board.Bits), 32)
	writeOpaqueBits(&w, board.Data, board.Bits)
	w.WriteBit(false)
	s.mu.Lock()
	b := &s.towerBubble
	s.selectedCoreOwned = true
	b.generated = true
	b.revision = snapshot.Revision
	b.epoch = epoch
	b.restoreSensorClock(clock)
	b.sensorSequence++
	responses := []SelectedAccountResponse{b.response(req.ServiceToken, 4, joinResult), b.response(req.ServiceToken, 5, w.Bytes()), b.response(req.ServiceToken, 0, shifted), b.response(req.ServiceToken, SAReplicateMembership, snapshot.marshal()), b.response(req.ServiceToken, 1, global), b.response(req.ServiceToken, 2, world)}
	for i := 0; i < 4; i++ {
		responses[i].generated = true
	}
	s.mu.Unlock()
	slog.Info("shared Tower joined existing world", "session", s.id, "host", host.id, "slot", slot)
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
		return true, err
	}
	// Notify existing streams that the reservation now has a live participant.
	d := towerMembership{}
	d.Slots[slot] = local
	d.Counters[0] = &mask
	d.Counters[1] = &reserved
	if err := a.emitMembership(ctx, d); err != nil {
		return true, err
	}
	body, err := towerBubbleSensorSnapshot(24)
	if err != nil {
		return true, err
	}
	body, err = a.playerScene(body, slot)
	if err != nil {
		return true, err
	}
	host.mu.Lock()
	row := host.towerBubble.sensorResponse(host.serviceToken, body)
	host.mu.Unlock()
	return true, a.publishToPeer(ctx, host, []SelectedAccountResponse{row})
}

func (s *Session) updateSharedTower(ctx context.Context, a *towerInstance, req SelectedAccountRequest) (bool, error) {
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok {
		return false, nil
	}
	a.mu.Lock()
	slot, joined := a.streams[s]
	isWorld := s == a.world
	a.mu.Unlock()
	if !joined {
		return false, nil
	}
	if handled, err := s.handleTowerRecovery(ctx, a, req.Kind, data); handled || err != nil {
		return handled, err
	}
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		auth, ok := decodeWorldAuthority(data)
		if !ok {
			return true, fmt.Errorf("unsupported shared Tower authority update")
		}
		d := towerMembership{}
		d.Slots[slot].Authority = &auth
		if auth.Current != nil || auth.Requested != nil || auth.Flags != nil {
			a.mu.Lock()
			d.Members = append([]bubbleMember(nil), a.state.Members...)
			d.Load = append([]byte(nil), a.state.Load...)
			current, requested := a.state.Slots[slot].Authority.Current, a.state.Slots[slot].Authority.Requested
			if auth.Current != nil {
				current = auth.Current
			}
			if auth.Requested != nil {
				requested = auth.Requested
			}
			for i := range d.Members {
				m := &d.Members[i]
				if m.Index < 0 {
					continue
				}
				used := current != nil && current.Index == m.Index || requested != nil && requested.Index == m.Index
				if used {
					m.Count |= 1 << slot
					if auth.Flags != nil {
						m.GroupStates[slot] = *auth.Flags
					}
				} else {
					m.Count &^= 1 << slot
				}
			}
			a.mu.Unlock()
		}
		if err := a.emitMembership(ctx, d); err != nil {
			return true, err
		}
		s.mu.Lock()
		b := &s.towerBubble
		committed := auth.Current != nil && auth.Current.Index >= 0
		needsScene := !isWorld && (!b.snapshotSent || committed && !b.active)
		b.snapshotSent = true
		if committed && !isWorld {
			// Loading constructs a new local sensor manager (001de590).
			// Its stream-start gate is independent of the already active
			// shared world and the guest's pre-load snapshot.
			b.active = true
			current := auth.Current.bubbleReference
			b.current = &current
		}
		index := int32(24)
		if b.current != nil && b.current.Index >= 0 {
			index = b.current.Index
		}
		s.mu.Unlock()
		if needsScene {
			body, err := towerBubbleSensorSnapshot(index)
			if err == nil {
				body, err = a.playerScene(body, -1)
			}
			if err != nil {
				return true, err
			}
			s.mu.Lock()
			r := s.towerBubble.sensorResponse(req.ServiceToken, body)
			s.mu.Unlock()
			return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
		}
		return true, nil
	case SAActivityClientRequestRefresh:
		if _, err := ParseActivityClientRefresh(req.Body); err != nil {
			return true, err
		}
		s.mu.Lock()
		index := int32(24)
		if s.towerBubble.current != nil && s.towerBubble.current.Index >= 0 {
			index = s.towerBubble.current.Index
		}
		s.mu.Unlock()
		body, err := towerCurrentSensorSnapshot(index, [20]uint64{})
		if err == nil {
			body, err = a.playerScene(body, -1)
		}
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		r := s.towerBubble.sensorResponse(req.ServiceToken, body)
		s.mu.Unlock()
		return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
	case SAClientIdentityUpdate, SAMembershipAcknowledgement, SAKind06, SAIncident, SAHighWater:
		return true, nil
	case SAConnectivityFailure, SAReportLagSwitch, SAConnectionQualityReport:
		// Native message table 01898168 names these advisory reports.
		// Preserve solo handling: transport/departure owns peer lifetime,
		// and the server does not use client quality metrics. This is not
		// a complete decoding of their telemetry. A joined peer belongs to
		// this shared world, not the solo selected-account core; consuming
		// the report here must not fall through to solo admission checks.
		return true, nil
	case SARefreshInspirations:
		if len(data) != 4 {
			return true, fmt.Errorf("invalid inspiration refresh")
		}
		// Shared worlds, like solo worlds, currently own no inspirations.
		return true, nil
	case SASendClientHeartbeat:
		return true, s.publishActivityPreparation(ctx)
	case SAActivityClientKeepaliveRequest:
		status := newSelectedAccountMinimalStatusResponse(req)
		s.mu.Lock()
		if s.ownsSensorIdle(s.sensorIdle) {
			s.mu.Unlock()
			return true, nil
		}
		r := s.towerBubble.sensorResponse(req.ServiceToken, status.Body)
		s.mu.Unlock()
		return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
	case 0x13:
		if len(data) != 4 {
			return true, fmt.Errorf("invalid entity allocation request")
		}
		count := int(binary.BigEndian.Uint32(data) ^ 0x80000000)
		if count < 1 || count > 4096 {
			return true, fmt.Errorf("invalid entity allocation count %d", count)
		}
		mask, err := a.allocateEntities([3]int{count, 0, 0})
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		r := s.towerBubble.response(req.ServiceToken, 0, mask)
		s.mu.Unlock()
		return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
	}
	return false, nil
}

func (a *towerInstance) allocateEntities(counts [3]int) ([]byte, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return allocateWorldEntities(&a.allocated, counts)
}

func allocateWorldEntities(allocated *[entityMaskBytes]byte, counts [3]int) ([]byte, error) {
	grant := make([]byte, entityMaskBytes)
	for pool, count := range counts {
		if count < 0 || count > 4096 {
			return nil, fmt.Errorf("invalid entity pool allocation")
		}
		for bit := pool * 4096; bit < (pool+1)*4096 && count > 0; bit++ {
			if bitAt(allocated[:], bit) == 0 {
				setBit(grant, bit, 1)
				count--
			}
		}
		if count != 0 {
			return nil, fmt.Errorf("tower entity pool %d exhausted", pool)
		}
	}
	for i, b := range grant {
		allocated[i] |= b
	}
	return grant, nil
}
