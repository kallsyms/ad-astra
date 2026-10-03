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
	_, join, err := ParseSelectedAccountJoinRequest(req.Marshal())
	if err != nil {
		return err
	}
	identity := join.Identity.Marshal()
	role := s.selectedAccountStreamRole()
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
			if (n == 0) != (role == SelectedAccountPrimaryStream) {
				continue
			}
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
				if len(id) != 40 || !bytes.Equal(id[:32], identity[:32]) {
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

// Projects generated host rows under the activity lock.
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
		target.mu.Lock()
		joined, owned := target.resourceJoin, target.resourceServiceOwned
		target.mu.Unlock()
		if owned && (joined == nil || target.validateActivityServiceLease(*joined) != nil) {
			continue
		}
		var batch []SelectedAccountResponse
		for _, row := range rows {
			if row.RowKind == 0 || row.RowKind == 4 {
				continue
			}
			body := append([]byte(nil), row.Body...)
			if target.strikeGuest && row.RowKind == SASensorAuthUpdate && len(body) > 1 && body[1]&0x80 == 0 && !target.strikeSceneSent {
				if !target.strikeSceneReady {
					continue
				}
				key, first := strikePlayerLayout(target.restorationSocket)
				var err error
				scene, err := w.currentScene(true)
				if err != nil {
					return err
				}
				if len(scene) == 0 {
					continue
				}
				body, err = worldPlayerScene(scene, -1, w.characters(), w.playerSense, key, first)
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

func (s *Session) handleStrikeWorld(ctx context.Context, w *strikeAdmissionState, req SelectedAccountRequest) (bool, error) {
	if s.strikeGuest && req.Kind == SAJoinRequest {
		return true, fmt.Errorf("strike join must pass generated admission")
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
	if req.Kind == SAKind06 && w.host != nil {
		key, first := strikePlayerLayout(s.restorationSocket)
		slot, valid := worldPlayerSenseIndex(data, key, first)
		if valid && w.membership.Counters[0] != nil && *w.membership.Counters[0]&(1<<slot) != 0 && (!s.strikeGuest || w.guests[s] == slot) {
			if sense, decoded := decodeWorldPlayerSense(data, slot, key, first); decoded && (w.playerSense[slot] == nil || sense.Sequence > w.playerSense[slot].Sequence) {
				w.playerSense[slot] = sense
				base, err := w.currentScene(false)
				if err != nil {
					return true, err
				}
				if len(base) == 0 {
					return false, nil
				}
				scene, err := worldPlayerScene(base, slot, w.characters(), w.playerSense, key, first)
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
		if err := s.validateStrikeGuestReferences(d); err != nil {
			return true, err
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
		if _, err := ParseActivityClientRefresh(req.Body); err != nil {
			return true, err
		}
		// The client can discard an early scene while creating the slice and
		// explicitly asks for it again. An empty keepalive cannot satisfy C11.
		s.strikeSceneReady = true
		return true, s.sendStrikeGuestScene(ctx, w, true)
	case SAActivityClientKeepaliveRequest, SAKind06:
		s.mu.Lock()
		if s.ownsSensorIdle(s.sensorIdle) {
			s.mu.Unlock()
			return true, nil
		}
		r := s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)
		s.mu.Unlock()
		return true, s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
	case SASendClientHeartbeat:
		if s.selectedCore != nil && s.selectedCore.Published {
			return true, s.publishActivityPreparation(ctx)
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
	if !s.strikeSceneReady || (s.strikeSceneSent && !refresh) {
		return nil
	}
	scene, err := w.currentScene(!s.strikeSceneSent)
	if err != nil {
		return err
	}
	if len(scene) == 0 {
		return nil
	}
	key, first := strikePlayerLayout(s.restorationSocket)
	body, err := worldPlayerScene(scene, -1, w.characters(), w.playerSense, key, first)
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

// Full refreshes come from retained host authority. Reusing the first-entry
// snapshot here would resurrect cleared squads after a late guest refresh.
func (w *strikeAdmissionState) currentScene(start bool) ([]byte, error) {
	if w.host == nil {
		return nil, nil
	}
	w.host.mu.Lock()
	defer w.host.mu.Unlock()
	core := w.host.selectedCore
	if core == nil {
		return nil, fmt.Errorf("strike host has no generated scene owner")
	}
	if !core.Published {
		return nil, nil
	}
	index := core.Definition.InitialInsertion
	if current := w.host.restorationWire().current; current != nil && current.Index >= 0 {
		index = current.Index
	}
	snapshot := *core
	if start {
		snapshot.Published = false
		snapshot.VisitedSensors = map[StorySensorKey]bool{}
	}
	// Guest fanout has its existing independent owner and best-effort policy.
	snapshot.MissionPublishing = false
	return snapshot.destinationSensorSnapshot(index, start)
}
