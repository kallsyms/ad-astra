package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"time"
)

func (s *Session) bindStrikeGuest(req SelectedAccountRequest) error {
	if s.server == nil || !s.server.ExperimentalStrikePeers || s.server.Registry == nil || s.role != "activity" || s.strikeGuest {
		return nil
	}
	main := s.associatedMain()
	if main == nil {
		return nil
	}
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok || len(data) < 52 {
		return nil
	}
	for _, owner := range s.server.Registry.matchmaker.participants(main) {
		if owner == main {
			continue
		}
		a := owner.missionInstance()
		if a == nil || a.kind != "devils-lair" {
			continue
		}
		a.mu.Lock()
		if a.retired {
			a.mu.Unlock()
			continue
		}
		for n := range a.strikeAdmission {
			w := &a.strikeAdmission[n]
			if w.host == nil || w.host.closed.Load() {
				continue
			}
			occupied := false
			for peer := range w.guests {
				if s.matchesActivityAccount(peer) {
					occupied = true
				}
			}
			if occupied {
				continue
			}
			for slot, id := range w.reserved {
				if len(id) != 40 || !bytes.Equal(id[:32], data[12:44]) {
					continue
				}
				old := s.missionInstance()
				// The provisional service selection used this account's solo profile.
				// The reservation now supplies an explicit shared-world binding.
				s.mu.Lock()
				s.activity = a
				s.strikeGuest = true
				s.restorationSocket = n + 1
				s.restorationSelected = true
				s.restorationProfileBound = true
				s.mu.Unlock()
				if w.guests == nil {
					w.guests = make(map[*Session]int)
				}
				w.guests[s] = slot
				a.mu.Unlock()
				if old != nil && old != a {
					old.mu.Lock()
					for i, p := range old.sockets {
						if p == s {
							old.sockets[i] = nil
						}
					}
					old.mu.Unlock()
				}
				slog.Info("strike guest bound to reservation", "session", s.id, "host", w.host.id, "world", n+1, "slot", slot)
				return nil
			}
		}
		a.mu.Unlock()
	}
	return nil
}

func strikePlayerLayout(world int) (uint32, int) {
	if world == 2 {
		return 0xeaaf16e2, 0
	}
	return 0x4786c0e0, 5
}
func (w *strikeAdmissionState) characters() (keys [20]uint64) {
	for i, g := range w.membership.Slots {
		if len(g.Identity) == 40 && w.membership.Counters[0] != nil && *w.membership.Counters[0]&(1<<i) != 0 {
			keys[i] = binary.BigEndian.Uint64(g.Identity[24:32])
		}
	}
	return
}
func strikeMemberUse(m *towerMembership, slot int, auth *worldAuthority) {
	if auth == nil {
		return
	}
	for i := range m.Members {
		b := &m.Members[i]
		if b.Index < 0 {
			continue
		}
		used := auth.Current != nil && auth.Current.Index == b.Index || auth.Requested != nil && auth.Requested.Index == b.Index
		if used {
			b.Count |= 1 << slot
			if auth.Flags != nil {
				b.GroupStates[slot] = *auth.Flags
			}
		} else {
			b.Count &^= 1 << slot
		}
	}
}

// Runs only on host fixture rows under the activity lock.
func (s *Session) projectStrikeWorldRows(rows []SelectedAccountResponse) []SelectedAccountResponse {
	w := s.strikeAdmission()
	if w == nil || s.strikeGuest {
		return rows
	}
	w.host = s
	key, first := strikePlayerLayout(s.restorationSocket)
	for i, row := range rows {
		if row.RowKind == 0 && len(row.Body) == entityMaskBytes {
			for j, b := range row.Body {
				w.allocated[j] |= b
			}
		}
		if row.RowKind != SASensorAuthUpdate || len(row.Body) < 6 || row.Body[1]&0x80 != 0 {
			continue
		}
		body, err := worldPlayerScene(row.Body, -1, w.characters(), w.playerSense, key, first)
		if err != nil {
			continue
		}
		if bitAt(row.Body, 41) != 0 {
			w.scene = append([]byte(nil), row.Body...)
		}
		rows[i].Body = body
	}
	return rows
}

func (s *Session) strikeGuestSensorMap() []byte {
	w := s.strikeAdmission()
	host := w.host
	host.mu.Lock()
	owners := host.restorationWire().sensorOwners
	epoch := host.restorationWire().sensorEpoch
	count, countPresent := host.restorationWire().sensorCount, host.restorationWire().sensorCountPresent
	host.mu.Unlock()
	var b SchemaBitWriter
	b.WriteUint(uint64(epoch), 8)
	b.WriteBit(true)
	for range 65 {
		b.WriteBit(false)
	}
	b.WriteBit(true)
	b.WriteBit(countPresent)
	if countPresent {
		b.WriteUint(uint64(count), 32)
	}
	for _, o := range owners {
		b.WriteBit(o.owner != 0)
		if o.owner != 0 {
			b.WriteUint(o.owner, 64)
		}
		b.WriteBit(o.owner != 0)
		if o.owner != 0 {
			b.WriteUint(uint64(o.generation), 16)
		}
		b.WriteBit(o.ready)
	}
	s.mu.Lock()
	seq := s.restorationWire().sensorSequence + 1
	s.mu.Unlock()
	b.WriteUint(uint64(seq), 32)
	b.WriteBit(false)
	b.WriteBit(false)
	return b.Bytes()
}

func (s *Session) publishStrikeRows(ctx context.Context, rows []SelectedAccountResponse, includeSelf bool) error {
	w := s.strikeAdmission()
	if w == nil {
		return nil
	}
	targets := []*Session{w.host}
	for peer := range w.guests {
		targets = append(targets, peer)
	}
	for _, target := range targets {
		if target == nil || target.closed.Load() || target == s && !includeSelf {
			continue
		}
		var batch []SelectedAccountResponse
		for _, row := range rows {
			if row.RowKind == 0 || row.RowKind == 4 {
				continue
			}
			body := append([]byte(nil), row.Body...)
			if target.strikeGuest && row.RowKind == SASensorAuthUpdate && len(body) > 1 && body[1]&0x80 == 0 && !target.strikeSceneSent {
				if !target.strikeSceneReady || len(w.scene) == 0 {
					continue
				}
				key, first := strikePlayerLayout(target.restorationSocket)
				var err error
				body, err = worldPlayerScene(w.scene, -1, w.characters(), w.playerSense, key, first)
				if err != nil {
					return err
				}
				target.strikeSceneSent = true
			}
			if row.RowKind == SASensorAuthUpdate && len(body) > 1 && body[1]&0x80 != 0 && target.strikeGuest {
				body = target.strikeGuestSensorMap()
			}
			target.mu.Lock()
			var r SelectedAccountResponse
			if row.RowKind == SASensorAuthUpdate && len(body) > 1 && body[1]&0x80 == 0 {
				r = target.restorationWire().sensorResponse(target.serviceToken, body)
			} else {
				r = target.restorationWire().response(target.serviceToken, row.RowKind, body)
			}
			target.mu.Unlock()
			batch = append(batch, r)
		}
		if len(batch) == 0 {
			continue
		}
		sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := target.sendSelectedAccountResponsesAndWait(sendCtx, batch)
		cancel()
		if err != nil {
			if target.conn != nil {
				_ = target.conn.Close()
			}
			slog.Warn("strike peer publication failed", "session", target.id, "error", err)
		}
	}
	return nil
}

func (s *Session) joinStrikeWorld(ctx context.Context, w *strikeAdmissionState, req SelectedAccountRequest) (bool, error) {
	name := "strike-setup"
	if s.restorationSocket == 2 {
		name = "strike-secondary-setup"
	}
	f, ok, err := LoadSelectedAccountBurstFixture(name)
	if err != nil || !ok {
		return true, fmt.Errorf("strike guest bootstrap: %v", err)
	}
	live := req.Marshal()
	s.noteSelectedAccountSetup(f.CapturedRequestPayload, live)
	rows := s.rewriteSelectedAccountResponsesWithSetup(f.ResponsesForLiveRequest(live))
	var local towerGroup
	var join, allocation []byte
	for _, r := range rows {
		switch r.RowKind {
		case 4:
			join = r.Body
		case 0:
			allocation = r.Body
		case SAReplicateMembership:
			m, valid := decodeTowerMembership(r.Body)
			if valid {
				local = m.Slots[0]
			}
		}
	}
	_, data, _ := selectedAccountSchemaBody(req)
	if local.Authority == nil || len(data) < 52 || len(join) == 0 {
		return true, fmt.Errorf("incomplete strike guest setup")
	}
	slot := w.guests[s]
	local.Identity = append([]byte(nil), data[12:52]...)
	w.reserved[slot] = append([]byte(nil), local.Identity...)
	// Preserve the joining client's identity, including its private activity
	// reference when this is the public stream; a solo-template zero would
	// discard that association.
	identity := worldAuthority{Identity: make(map[int]uint64), IdentityArrays: make(map[int][]byte)}
	r := newBubbleReader(data[52:])
	readWorldIdentity(r, &identity)
	if r.err != nil {
		return true, fmt.Errorf("strike join identity: %w", r.err)
	}
	local.Authority = &identity
	connected := uint32(1 << slot)
	if w.membership.Counters[0] != nil {
		connected |= *w.membership.Counters[0]
	}
	delta := towerMembership{}
	delta.Slots[slot] = local
	delta.Counters[0] = &connected
	delta = w.delta(delta)
	counts := [3]int{}
	for bit := 0; bit < len(allocation)*8; bit++ {
		if bitAt(allocation, bit) != 0 {
			counts[bit/4096]++
		}
	}
	grant, err := allocateWorldEntities(&w.allocated, counts)
	if err != nil {
		return true, err
	}
	host := w.host
	host.mu.Lock()
	global := append([]byte(nil), host.restorationWire().global...)
	world := append([]byte(nil), host.restorationWire().world...)
	epoch := host.restorationWire().epoch
	host.mu.Unlock()
	join, err = towerJoinResultEpoch(join, epoch)
	if err != nil {
		return true, err
	}
	sensorMap := s.strikeGuestSensorMap()
	s.mu.Lock()
	b := s.restorationWire()
	b.epoch = epoch
	out := []SelectedAccountResponse{b.response(req.ServiceToken, 4, join), b.response(req.ServiceToken, 5, sensorMap), b.response(req.ServiceToken, 0, grant), b.response(req.ServiceToken, SAReplicateMembership, w.membership.marshal()), b.response(req.ServiceToken, 1, global), b.response(req.ServiceToken, 2, world)}
	s.mu.Unlock()
	if err := s.sendSelectedAccountResponsesAndWait(ctx, out); err != nil {
		return true, err
	}
	if err := s.publishStrikeRows(ctx, []SelectedAccountResponse{{RowKind: SAReplicateMembership, Body: delta.marshal()}}, false); err != nil {
		return true, err
	}
	if len(w.scene) > 0 {
		key, first := strikePlayerLayout(s.restorationSocket)
		scene, err := worldPlayerScene(w.scene, slot, w.characters(), w.playerSense, key, first)
		if err != nil {
			return true, err
		}
		if err := s.publishStrikeRows(ctx, []SelectedAccountResponse{{RowKind: 5, Body: scene}}, false); err != nil {
			return true, err
		}
	}
	slog.Info("strike guest joined world", "session", s.id, "host", host.id, "world", s.restorationSocket, "slot", slot)
	return true, nil
}

func (s *Session) handleStrikeWorld(ctx context.Context, w *strikeAdmissionState, req SelectedAccountRequest) (bool, error) {
	if s.strikeGuest && req.Kind == SAJoinRequest {
		return s.joinStrikeWorld(ctx, w, req)
	}
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok {
		return false, nil
	}
	if req.Kind == 0x13 && len(data) == 4 {
		count := int(binary.BigEndian.Uint32(data) ^ 0x80000000)
		grant, err := allocateWorldEntities(&w.allocated, [3]int{count, 0, 0})
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		r := s.restorationWire().response(req.ServiceToken, 0, grant)
		s.mu.Unlock()
		return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
	}
	if req.Kind == SAKind06 && len(w.scene) > 0 {
		key, first := strikePlayerLayout(s.restorationSocket)
		slot, valid := worldPlayerSenseIndex(data, key, first)
		if valid && w.membership.Counters[0] != nil && *w.membership.Counters[0]&(1<<slot) != 0 && (!s.strikeGuest || w.guests[s] == slot) {
			if sense, decoded := decodeWorldPlayerSense(data, slot, key, first); decoded && (w.playerSense[slot] == nil || sense.Sequence > w.playerSense[slot].Sequence) {
				w.playerSense[slot] = sense
				scene, err := worldPlayerScene(w.scene, slot, w.characters(), w.playerSense, key, first)
				if err != nil {
					return true, err
				}
				if err = s.publishStrikeRows(ctx, []SelectedAccountResponse{{RowKind: 5, Body: scene}}, true); err != nil {
					return true, err
				}
			}
		}
	}
	if !s.strikeGuest {
		return false, nil
	}
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		d, valid := decodeWorldAuthority(data)
		if !valid {
			return true, fmt.Errorf("unsupported strike guest authority")
		}
		slot := w.guests[s]
		m := towerMembership{}
		m.Slots[slot].Authority = &d
		m.Members = append([]bubbleMember(nil), w.membership.Members...)
		m.Load = append([]byte(nil), w.membership.Load...)
		combined := worldAuthority{}
		if w.membership.Slots[slot].Authority != nil {
			mergeWorldAuthority(&combined, *w.membership.Slots[slot].Authority)
		}
		mergeWorldAuthority(&combined, d)
		strikeMemberUse(&m, slot, &combined)
		m = w.delta(m)
		w.membership.enableRequestedRecipients()
		m.Counters[2] = w.membership.Counters[2]
		s.strikeSceneReady = true
		if err := s.publishStrikeRows(ctx, []SelectedAccountResponse{{RowKind: SAReplicateMembership, Body: m.marshal()}}, true); err != nil {
			return true, err
		}
		return true, s.sendStrikeGuestScene(ctx, w, false)
	case SAActivityClientRequestRefresh:
		// The client can discard an early scene while creating the slice and
		// explicitly asks for it again. An empty keepalive cannot satisfy C11.
		s.strikeSceneReady = true
		return true, s.sendStrikeGuestScene(ctx, w, true)
	case SAActivityClientKeepaliveRequest, SAKind06:
		s.mu.Lock()
		r := s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)
		s.mu.Unlock()
		return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
	case SASendClientHeartbeat:
		if s.selectedKindCounts[SASendClientHeartbeat] == 2 {
			return true, s.sendRestorationPrep(ctx, "strike-prep-1", "strike-prep-2", "strike-prep-3", "strike-prep-4")
		}
		return true, nil
	case SAMembershipAcknowledgement, SAClientIdentityUpdate, SAIncident, SAHighWater:
		return true, nil
	}
	return true, nil
}

// Initial scene data follows the client's authority announcement. Sending the
// large public-world scene follows the same readiness boundary as Tower.
func (s *Session) sendStrikeGuestScene(ctx context.Context, w *strikeAdmissionState, refresh bool) error {
	if !s.strikeSceneReady || (s.strikeSceneSent && !refresh) || len(w.scene) == 0 {
		return nil
	}
	key, first := strikePlayerLayout(s.restorationSocket)
	body, err := worldPlayerScene(w.scene, -1, w.characters(), w.playerSense, key, first)
	if err != nil {
		return err
	}
	s.mu.Lock()
	row := s.restorationWire().sensorResponse(s.serviceToken, body)
	s.mu.Unlock()
	if err = s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row}); err != nil {
		return err
	}
	s.strikeSceneSent = true
	return nil
}
