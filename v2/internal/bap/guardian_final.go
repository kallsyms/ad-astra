package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const guardianShipCinematicBubble int32 = 105

func decodeGuardianShipGoal(data []byte) (int8, error) {
	r := newBubbleReader(data)
	phase := int8(r.u(3)) - 1
	kind := r.u(8)
	index := int32(r.u(10)) - 1
	hash := uint32(r.u(32))
	r.u(32) // Client load-operation counter.
	if !r.padding() || phase < 0 || phase > 3 || kind != 3 || index != guardianShipCinematicBubble || hash != EmptyDefinitionHash {
		return 0, fmt.Errorf("unexpected Guardian final load goal")
	}
	return phase, nil
}

func guardianShipLoad(state int8) []byte {
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteUint(1, 3)
	w.WriteUint(0x80000000, 32)
	w.WriteUint(uint64(state+1), 3)
	w.WriteUint(3, 8)
	w.WriteUint(uint64(guardianShipCinematicBubble+1), 10)
	w.WriteUint(EmptyDefinitionHash, 32)
	return w.Bytes()
}

// Caller holds Session.mu. Preserve this launch's members and revision while
// changing only the explicitly requested cinematic load operation.
func (s *Session) guardianFinalMembership(req SelectedAccountRequest, d *worldAuthority, state int8) SelectedAccountResponse {
	b := s.restorationWire()
	b.revision++
	m := towerMembership{Revision: b.revision, Groups: 1, Members: append([]bubbleMember(nil), b.members...), Load: guardianShipLoad(state)}
	m.Slots[0].Authority = d
	return b.response(req.ServiceToken, SAReplicateMembership, m.marshal())
}

func (s *Session) startGuardianShipLoad(ctx context.Context, req SelectedAccountRequest) error {
	s.mu.Lock()
	s.guardianShipLoadPhase = 2
	responses := []SelectedAccountResponse{s.guardianFinalMembership(req, nil, 1), s.guardianFinalMembership(req, nil, 2)}
	s.mu.Unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, responses)
}

func (s *Session) handleGuardianFinalLoad(ctx context.Context, req SelectedAccountRequest, schema []byte) (bool, error) {
	s.mu.Lock()
	active := s.restorationSent["guardian-effect/ship-ready"]
	phase := s.guardianShipLoadPhase
	s.mu.Unlock()
	if !active {
		return false, nil
	}
	if req.Kind == SAActivityClientRequestRefresh && len(schema) == 8 {
		ordinal := int32(uint32(readMSBUintBits(schema, 32, 32)) ^ 0x80000000)
		s.mu.Lock()
		s.guardianShipContentOrdinal = nil
		if ordinal >= 0 {
			s.guardianShipContentOrdinal = &ordinal
		}
		admitted := s.restorationSent["guardian-ship-snapshot"]
		s.mu.Unlock()
		if admitted {
			if err := s.sendGuardianShipPlayer(ctx, req); err != nil {
				return true, err
			}
			return true, s.tryGuardianShipCinematic(ctx, req)
		}
		return true, nil
	}
	if req.Kind == SAKind06 {
		s.mu.Lock()
		admitted := s.restorationSent["guardian-ship-snapshot"]
		s.mu.Unlock()
		if !admitted {
			return false, nil
		}
		in, err := DecodeStorySense(schema)
		if err != nil {
			return false, nil
		}
		for _, record := range in.Records {
			if record.Sensor == (StorySensorKey{0x4786c0e0, 12, 5}) {
				if err := s.sendGuardianShipPlayer(ctx, req); err != nil {
					return true, err
				}
				return true, s.tryGuardianShipCinematic(ctx, req)
			}
		}
		return false, nil
	}
	if req.Kind == SAIncident {
		key, err := s.guardianCharacterKey(ctx)
		if err != nil {
			return true, err
		}
		name := guardianCinematicIncident(schema, key)
		switch name {
		case "guardian-cinematic-29-ended":
			return true, s.sendGuardianEffect(ctx, req, "ship-cinematic-ended")
		case "guardian-cinematic-29-retired":
			if err := s.sendGuardianEffect(ctx, req, "ship-cinematic-retired"); err != nil {
				return true, err
			}
			a := s.missionInstance()
			if a == nil {
				return true, fmt.Errorf("intro instance unavailable")
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			// Native3399 enables the zero-remaining results timer. The scene
			// filter removes captured family17 clocks, so publish a live one.
			if err := a.sendMissionCountdown(ctx, 0); err != nil {
				return true, err
			}
			if err := a.game.Dispatch(ctx, game.Event{ID: "ship-cinematic-retired", Type: "guardian.cinematic.retired"}); err != nil {
				return true, err
			}
			return true, a.drain(ctx)
		}
		return false, nil
	}
	if req.Kind != SAClientAuthoritativeDataUpdate {
		return false, nil
	}
	d, ok := decodeWorldAuthority(schema)
	if !ok {
		return false, nil
	}
	if len(d.GoalState) > 0 {
		var err error
		phase, err = decodeGuardianShipGoal(d.GoalState)
		if err != nil {
			return true, err
		}
	}
	s.mu.Lock()
	s.guardianShipLoadPhase = phase
	b := s.restorationWire()
	if d.Current != nil {
		v := d.Current.bubbleReference
		b.current = &v
		b.global = guardianGlobalBubble(b.global, v)
	}
	if d.Requested != nil {
		v := d.Requested.bubbleReference
		b.requested = &v
	}
	if d.Flags != nil {
		b.memberVersion = *d.Flags
	}
	state := int8(2)
	if d.State != nil && *d.State == 4 {
		state = 3
		ack := int8(3)
		d.State = &ack
	}
	if b.current != nil && b.current.Index == guardianShipCinematicBubble {
		state = 3
	}
	b.reconcileMembers(state)
	responses := []SelectedAccountResponse{s.guardianFinalMembership(req, &d, phase)}
	for _, v := range []struct {
		k    SelectedAccountKind
		data []byte
	}{{1, b.global}, {2, b.world}} {
		if len(v.data) > 0 {
			responses = append(responses, b.response(req.ServiceToken, v.k, v.data))
		}
	}
	ready := len(d.GoalState) > 0 && phase == 0
	if ready {
		s.guardianShipGoalReady = true
	}
	s.mu.Unlock()
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
		return true, err
	}
	if d.Current != nil && d.Current.Index == guardianShipCinematicBubble {
		if err := s.sendGuardianShipSnapshot(ctx, req); err != nil {
			return true, err
		}
	}
	if ready {
		a := s.missionInstance()
		if a == nil {
			return true, fmt.Errorf("intro instance unavailable")
		}
		a.mu.Lock()
		err := a.completeMission(ctx)
		a.mu.Unlock()
		if err != nil {
			return true, err
		}
		return true, s.tryGuardianShipCinematic(ctx, req)
	}
	return true, nil
}

// Family6's start frame shares the S05 clock. A slow exploratory run must
// not reuse the recording's5507 tick and seek past the entire movie.
func guardianCinematicStartClock(body []byte) ([]byte, error) {
	out := append([]byte(nil), body...)
	r := newBubbleReader(out)
	r.u(8)
	if r.bit() {
		return nil, fmt.Errorf("cinematic clock requires separate ownership")
	}
	sequence := uint32(r.u(32))
	r.bit()
	found := false
	for r.bit() && r.err == nil {
		key, family, index := r.u(32), r.u(7), r.u(16)
		n := r.u(32)
		if r.err != nil || n > uint64(len(out)*8-r.BitOffset()) {
			return nil, fmt.Errorf("invalid cinematic record")
		}
		if key == 0x992bb471 && family == 7 && index == 32768+29 {
			if found || n != 169 || sequence == 0 {
				return nil, fmt.Errorf("unexpected ship cinematic shape")
			}
			writeMSBUintBits(out, r.BitOffset()+2, 32, uint64((sequence-1)^0x80000000))
			found = true
		}
		readOpaqueBits(r, int(n))
	}
	if !r.padding() || !found {
		return nil, fmt.Errorf("missing ship cinematic start")
	}
	return out, nil
}

func (s *Session) sendGuardianShipSnapshot(ctx context.Context, req SelectedAccountRequest) error {
	s.mu.Lock()
	sent := s.restorationSent["guardian-ship-snapshot"]
	s.mu.Unlock()
	if sent {
		return nil
	}
	rows, err := loadGuardianRows()
	if err != nil {
		return err
	}
	body, err := guardianBubbleSnapshot(rows[guardianRow{3344, 624}].Body, 0)
	if err != nil {
		return err
	}
	rs, err := s.rewriteGuardianCharacter(ctx, s.rewriteSelectedAccountResponsesWithSetup([]SelectedAccountResponse{{Body: body, RowKind: SASensorAuthUpdate}}))
	if err != nil {
		return err
	}
	initial, err := s.guardianShipInitialRecords(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	b := s.restorationWire()
	responses := []SelectedAccountResponse{b.sensorMapResponse(req.ServiceToken, 13, true), b.sensorResponse(req.ServiceToken, rs[0].Body)}
	for _, body := range initial {
		responses = append(responses, b.sensorResponse(req.ServiceToken, body))
	}
	s.mu.Unlock()
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
		return err
	}
	s.mu.Lock()
	s.restorationSent["guardian-ship-snapshot"] = true
	s.mu.Unlock()
	return s.sendGuardianShipPlayer(ctx, req)
}

// Re-admit the owned player into the movie scene. Filtering capture-time
// player data without replacing this record leaves a loaded, black scene.
func buildGuardianShipPlayer(core []byte, ordinal int32, key uint64, level float32) ([]byte, int, error) {
	if len(core) != 9 || ordinal < 0 || key == 0 || level < 1 || level > 41 || math.IsNaN(float64(level)) {
		return nil, 0, fmt.Errorf("invalid ship player state")
	}
	var w SchemaBitWriter
	w.WriteUint(3, 2) // reset + authoritative state
	w.WriteUint(uint64(uint32(ordinal)^0x80000000), 32)
	w.WriteUint(EmptyDefinitionHash, 32)
	for bit := 64; bit < 72; bit++ {
		w.WriteBit(bitAt(core, bit) != 0)
	}
	w.WriteUint(0, 3) // no captured combat adjustments
	w.WriteUint(uint64(math.Float32bits(level)), 32)
	w.WriteUint(0, 3)
	w.WriteUint(key, 64)
	w.WriteUint(1, 8) // solo member
	w.WriteUint(3, 6) // team0, biased encoding
	w.WriteUint(0, 4) // no assignment modifiers
	w.WriteBit(false)
	w.WriteUint(0xbc00, 16) // native unset scalar
	w.WriteUint(0x80000000, 32)
	w.WriteBit(false) // do not overwrite client sensed state
	return w.Bytes(), w.BitLen(), nil
}

func (s *Session) sendGuardianShipPlayer(ctx context.Context, req SelectedAccountRequest) error {
	s.mu.Lock()
	core := append([]byte(nil), s.guardianPlayerCore...)
	ordinal := int32(-1)
	if s.guardianShipContentOrdinal != nil {
		ordinal = *s.guardianShipContentOrdinal
	}
	s.mu.Unlock()
	// C11's content ordinal and C06's player core are independent inputs.
	// Either can arrive after the world snapshot. Wait for both instead of
	// treating an incomplete admission as a malformed player and closing BAP.
	if ordinal < 0 || len(core) != 9 {
		return nil
	}
	_, c, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	key, err := parseHexUint64(c.RuntimeKeyHex)
	if err != nil {
		return err
	}
	var profile struct {
		Initial [][3]int32 `json:"initial_progressions"`
	}
	if err := json.Unmarshal([]byte(c.ProgressionJSON), &profile); err != nil {
		return err
	}
	values := make([][3]int32, 127)
	copy(values, profile.Initial)
	progress, err := s.server.Store.ListRewardProgressions(ctx, c.ID)
	if err != nil {
		return err
	}
	for _, p := range progress {
		if p.Slot < 0 || p.Slot >= len(values) {
			return fmt.Errorf("invalid progression slot")
		}
		values[p.Slot] = p.Values
	}
	record, n, err := buildGuardianShipPlayer(core, ordinal, key, float32(c.Level)+storedLevelFraction(values))
	if err != nil {
		return err
	}
	body, err := buildMissionRecordBody(StorySensorKey{0x4786c0e0, 12, 5}, record, n)
	if err != nil {
		return err
	}
	s.mu.Lock()
	response := s.restorationWire().sensorResponse(req.ServiceToken, body)
	s.mu.Unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
}

func (s *Session) tryGuardianShipCinematic(ctx context.Context, req SelectedAccountRequest) error {
	s.mu.Lock()
	core := s.guardianPlayerCore
	ready := s.guardianShipGoalReady && s.guardianShipContentOrdinal != nil && len(core) == 9 &&
		int32(uint32(readMSBUintBits(core, 0, 32))^0x80000000) == *s.guardianShipContentOrdinal &&
		readMSBUintBits(core, 32, 32) == EmptyDefinitionHash && readMSBUintBits(core, 64, 2) == 3
	s.mu.Unlock()
	if !ready {
		return nil
	}
	return s.sendGuardianEffect(ctx, req, "ship-cinematic")
}
