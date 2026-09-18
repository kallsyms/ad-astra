package bap

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

const cityArrivalSource = "captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl"

var cityArrivalSelection = []byte{0x08, 0xd9, 0x92, 0xbc, 0xf5, 0x06, 0x10, 0xae, 0x90, 0xe2, 0xeb, 0x04}

func init() {
	directorActivityStatusFixtureDefs["city-arrival-director"] = directorActivityStatusFixtureDef{name: "city-arrival-director", source: cityArrivalSource, frameOrder: 3489, subtype: DirectorActivitySubtypeDirectorSelection}
	for name, frame := range map[string]int{"city-prep-1": 3540, "city-prep-2": 3541, "city-prep-3": 3543, "city-prep-4": 3544, "city-completion": 3686} {
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: cityArrivalSource, frameOrder: frame}
	}
	for name, pair := range map[string][3]int{
		"setup": {3518, 3, 0}, "heartbeat-1": {3532, 5, 0}, "heartbeat-2": {3535, 7, 0},
		"first-requested": {3556, 12, 0}, "first-loaded": {3562, 14, 0}, "first-snapshot": {3571, 17, 0},
		"first-current": {3577, 19, 0}, "first-unassigned": {3577, 20, 0}, "first-content": {3585, 22, 0}, "first-ready": {3589, 25, 0},
		"player-ready": {3591, 26, 0}, "player-started": {3600, 29, 0},
		"movie-0-ended": {3615, 32, 0}, "movie-0-retired": {3621, 33, 0},
		"second-snapshot": {3633, 37, 0}, "second-ownership": {3643, 41, 0}, "second-loaded": {3656, 43, 0},
		"second-current": {3660, 45, 0}, "second-goal": {3662, 47, 0}, "second-ready": {3680, 50, 0}, "second-start": {3688, 51, 0},
		"movie-1-ended": {3715, 56, 0}, "movie-1-retired": {3718, 57, 0}, "unload": {3726, 59, 3736},
	} {
		n := "city-" + name
		selectedAccountFixtureDefs[n] = selectedAccountBurstDef{name: n, source: cityArrivalSource, conn: 2, frameOrder: pair[0], context: uint32(pair[1]), responseFrameOrder: pair[2]}
	}
}

func (s *Session) cityArrival() bool {
	a := s.missionInstance()
	return a != nil && a.kind == "city-arrival"
}

func cityMovieIncident(schema []byte, key uint64) (int, int, bool) {
	x, e := DecodeStoryIncident(schema)
	if e != nil || len(x.Events) != 1 || len(x.Arguments) != 0 || len(x.Payload) != 53 {
		return 0, 0, false
	}
	p := x.Payload
	if readMSBUintBits(p, 35, 64) != key || readMSBUintBits(p, 303, 32) != 0x2fe7dbe6 || readMSBUintBits(p, 335, 7) != 7 {
		return 0, 0, false
	}
	index := int(readMSBUintBits(p, 342, 16)) - 32768
	event := int(x.Events[0])
	return index, event, (index == 0 || index == 1) && (event == 2120 || event == 1393 || event == 734)
}

func (s *Session) handleCityArrival(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int) error {
	schema := plain.Payload[21:]
	s.mu.Lock()
	second := s.restorationSent["city-movie-0-retired"]
	s.mu.Unlock()
	name := ""
	switch req.Kind {
	case SAJoinRequest:
		if ordinal == 1 {
			name = "setup"
		}
	case SASendClientHeartbeat:
		if ordinal <= 2 {
			name = fmt.Sprintf("heartbeat-%d", ordinal)
		}
	case SAActivityClientKeepaliveRequest:
		s.mu.Lock()
		r := s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)
		s.mu.Unlock()
		return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{r})
	case SAKind06:
		in, err := DecodeStorySense(schema)
		if err == nil && !second {
			for _, rec := range in.Records {
				if rec.Sensor != (StorySensorKey{0x4786c0e0, 12, 5}) || len(rec.PlayerCore) != 9 {
					continue
				}
				core := rec.PlayerCore
				if readMSBUintBits(core, 32, 32) != EmptyDefinitionHash {
					continue
				}
				s.mu.Lock()
				s.guardianPlayerCore = bytes.Clone(core)
				s.mu.Unlock()
				switch readMSBUintBits(core, 64, 2) {
				case 2:
					name = "player-ready"
				case 3:
					name = "player-started"
				}
			}
		}
	case SAIncident:
		key, e := s.guardianCharacterKey(ctx)
		if e != nil {
			return e
		}
		index, event, ok := cityMovieIncident(schema, key)
		if ok {
			s.mu.Lock()
			started := s.restorationSent[fmt.Sprintf("city-movie-%d-started", index)]
			admitted := index == 0 && s.restorationSent["city-player-started"] || index == 1 && s.restorationSent["city-second-start"]
			if event == 2120 && admitted {
				s.restorationSent[fmt.Sprintf("city-movie-%d-started", index)] = true
			}
			s.mu.Unlock()
			if event == 1393 && started {
				name = fmt.Sprintf("movie-%d-ended", index)
			}
			// Natural playback retires directly; the1393 skip/stop event
			// observed in the hardware capture is optional.
			if event == 734 && started {
				name = fmt.Sprintf("movie-%d-retired", index)
			}
		}
	case SAActivityClientRequestRefresh:
		if len(schema) == 8 {
			v := int32(uint32(readMSBUintBits(schema, 32, 32)) ^ 0x80000000)
			s.mu.Lock()
			if v >= 0 {
				s.guardianShipContentOrdinal = &v
			}
			s.mu.Unlock()
		}
		if !second && len(schema) == 8 && uint32(readMSBUintBits(schema, 32, 32))&0x80000000 != 0 {
			name = "first-content"
		}
	case SelectedAccountKind(0x20):
		if second {
			s.mu.Lock()
			done := s.restorationSent["city-movie-1-retired"]
			s.mu.Unlock()
			if done {
				name = "unload"
			} else {
				name = "second-snapshot"
			}
		} else {
			name = "first-snapshot"
		}
	case SelectedAccountKind(0x24):
		if second {
			name = "second-start"
		}
	case SelectedAccountKind(0x1a):
		if second {
			name = "second-ownership"
		}
	case SAClientAuthoritativeDataUpdate:
		goalPhase := ""
		s.noteSelectedAccountClientPeerRecord(plain.Payload)
		d, ok := decodeWorldAuthority(schema)
		if !ok {
			break
		}
		if len(d.GoalState) > 0 {
			r := newBubbleReader(d.GoalState)
			phase := int(r.u(3)) - 1
			kind := r.u(8)
			index := int(r.u(10)) - 1
			hash := r.u(32)
			value := uint32(r.u(32))
			if r.padding() && hash == EmptyDefinitionHash && ((index == 25 && kind == 1) || (index == 26 && kind == 2)) {
				s.mu.Lock()
				s.guardianLoadGoal = &guardianLoadGoal{State: int8(phase), Kind: uint8(kind), Index: int32(index), Hash: uint32(hash), Value: value}
				s.mu.Unlock()
				if phase == 0 {
					if index == 25 {
						goalPhase = "first-ready"
					} else {
						goalPhase = "second-ready"
					}
				}
				if phase == 3 && index == 26 {
					goalPhase = "second-goal"
				}
			}
		}
		if d.Requested != nil && d.Requested.Index == 25 && d.State != nil && *d.State == 2 {
			name = "first-requested"
		}
		if d.State != nil && *d.State == 4 {
			if second {
				name = "second-loaded"
			} else {
				name = "first-loaded"
			}
		}
		if !second && d.Current != nil && d.Current.Index == 25 && d.State != nil && *d.State == 2 {
			name = "first-current"
		}
		if !second && d.OtherFlags != nil && *d.OtherFlags == 1 {
			name = "first-unassigned"
		}
		if second && d.Current != nil && d.Current.Index == 26 && d.State != nil && *d.State == 0 {
			name = "second-current"
		}
		// Scene ownership/current and the load goal are independent fields.
		// RPCS3 can coalesce them into one delta. Apply current before its
		// goal acknowledgement rather than discarding either transition.
		if goalPhase != "" {
			if name != "" {
				if err := s.sendCityStage(ctx, plain, req, name, ordinal); err != nil {
					return err
				}
			}
			name = goalPhase
		}
	}
	if name == "" {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "city_silent", nil, nil)
		return nil
	}
	return s.sendCityStage(ctx, plain, req, name, ordinal)
}

func (s *Session) sendCityStage(ctx context.Context, plain Plaintext, req SelectedAccountRequest, phase string, ordinal int) error {
	name := "city-" + phase
	s.mu.Lock()
	sent := s.restorationSent[name]
	ready := s.restorationSent["city-setup"]
	s.mu.Unlock()
	prereq := map[string]string{
		"heartbeat-2":      "heartbeat-1",
		"first-requested":  "heartbeat-2",
		"first-loaded":     "first-requested",
		"first-snapshot":   "first-loaded",
		"first-unassigned": "first-snapshot",
		"first-content":    "first-unassigned",
		"player-ready":     "first-content",
		"player-started":   "player-ready",
		"second-snapshot":  "movie-0-retired",
		"second-ownership": "second-snapshot",
		"second-loaded":    "second-ownership",
		"second-current":   "second-loaded",
		"second-goal":      "second-current",
		"second-ready":     "second-goal",
		"second-start":     "second-ready",
		"unload":           "movie-1-retired",
	}[phase]
	s.mu.Lock()
	prerequisite := prereq == "" || s.restorationSent["city-"+prereq]
	s.mu.Unlock()
	if sent || !prerequisite || (!ready && phase != "setup") {
		return nil
	}
	f, ok, e := LoadSelectedAccountBurstFixture(name)
	if e != nil {
		return e
	}
	if !ok {
		return fmt.Errorf("missing City phase %s", phase)
	}
	if phase == "setup" {
		s.noteSelectedAccountSetup(f.CapturedRequestPayload, plain.Payload)
	}
	rs := s.rewriteSelectedAccountResponsesWithClientPeerRecord(s.rewriteSelectedAccountResponsesWithSetup(f.ResponsesForLiveRequest(plain.Payload)))
	rs, e = s.rewriteGuardianCharacter(ctx, rs)
	if e != nil {
		return e
	}
	for i := range rs {
		if rs[i].RowKind == SASensorAuthUpdate {
			rs[i].Body, e = s.projectCitySensors(ctx, rs[i].Body)
			if e != nil {
				return e
			}
		}
	}
	s.mu.Lock()
	for i := range rs {
		b := s.restorationWire()
		if rs[i].RowKind == SASensorAuthUpdate {
			if len(rs[i].Body) >= 6 && rs[i].Body[1]&0x80 == 0 {
				captured := uint32(readMSBUintBits(rs[i].Body, 9, 32))
				if captured > b.sensorSequence {
					b.sensorSequence = captured - 1
				}
			}
			rs[i] = b.sensorResponse(req.ServiceToken, rs[i].Body)
			rs[i].Body = rebaseCityCinematicClock(rs[i].Body)
		} else {
			rs[i] = b.response(req.ServiceToken, rs[i].RowKind, rs[i].Body)
		}
		if rs[i].RowKind == SAReplicateMembership && s.guardianLoadGoal != nil {
			g := s.guardianLoadGoal
			rs[i].Body = rewriteCityGoalValue(rs[i].Body, *g)
		}
	}
	s.mu.Unlock()
	if phase == "heartbeat-2" {
		if len(rs) != 7 {
			return fmt.Errorf("city preparation has %d rows", len(rs))
		}
		if e = s.sendSelectedAccountResponsesAndWait(ctx, rs[:6]); e != nil {
			return e
		}
		if e = s.sendRestorationPrep(ctx, "city-prep-1", "city-prep-2", "city-prep-3", "city-prep-4"); e != nil {
			return e
		}
		rs = rs[6:]
	}
	if phase == "second-ready" {
		if e = s.completeCityArrival(ctx); e != nil {
			return e
		}
	}
	if e = s.sendSelectedAccountResponsesAndWait(ctx, rs); e != nil {
		return e
	}
	s.mu.Lock()
	if s.restorationSent == nil {
		s.restorationSent = map[string]bool{}
	}
	s.restorationSent[name] = true
	s.mu.Unlock()
	s.traceSelectedAccountResolution(req, ordinal, plain.Context, "city_transition", []string{name}, rs)
	slog.Info("city arrival transition", "phase", phase, "responses", len(rs))
	return nil
}

func rewriteCityGoalValue(body []byte, g guardianLoadGoal) []byte {
	out := bytes.Clone(body)
	for bit := 0; bit+82 <= len(out)*8; bit++ {
		if readMSBUintBits(out, bit, 8) == uint64(g.Kind) && readMSBUintBits(out, bit+8, 10) == uint64(g.Index+1) && readMSBUintBits(out, bit+18, 32) == uint64(g.Hash) {
			writeMSBUintBits(out, bit+50, 32, uint64(g.Value))
			bit += 81
		}
	}
	return out
}

// Retail records City history41 when the second scene reports load-goal ready,
// before starting its fly-in movie. Combat completion40 is a distinct activity.
func (s *Session) completeCityArrival(ctx context.Context) error {
	a := s.missionInstance()
	if a == nil || a.kind != "city-arrival" {
		return fmt.Errorf("city arrival instance unavailable")
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 {
		return fmt.Errorf("invalid City arrival owner")
	}
	_, _, err := s.server.Store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: "city-arrival", AccountID: owner[0], CharacterID: owner[1], CompletedHistory: []int{41}})
	if err != nil {
		return err
	}
	for _, main := range s.server.Registry.sessionsForRole("main") {
		if main.missionInstance() == a && !main.closed.Load() {
			return main.sendResourceFixtures(ctx, "city-completion")
		}
	}
	return fmt.Errorf("city arrival investment connection unavailable")
}

func (s *Session) projectCitySensors(ctx context.Context, body []byte) ([]byte, error) {
	if len(body) < 6 || body[1]&0x80 != 0 {
		return body, nil
	}
	_, err := readInitialSensorRecords(body)
	if err != nil {
		return nil, err
	}
	key, err := s.guardianCharacterKey(ctx)
	if err != nil {
		return nil, err
	}
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	core := bytes.Clone(s.guardianPlayerCore)
	ordinal := int32(-1)
	if s.guardianShipContentOrdinal != nil {
		ordinal = *s.guardianShipContentOrdinal
	}
	s.mu.Unlock()
	r := newBubbleReader(body)
	var w SchemaBitWriter
	copySchemaBits(&w, body, 0, 42)
	r.nbit = 42
	for r.bit() && r.err == nil {
		k := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		n := int(r.u(32))
		data := readOpaqueBits(r, n)
		if k.Key == 0x4786c0e0 && bitAt(data, 0) != 0 {
			switch k.Variant {
			case 15:
				// City common state has no statistics/rewards vector. Its
				// remaining fields include admission/load control; retain
				// them while rewriteGuardianCharacter binds the player key.
				if k.Index == 0 && n == 243 && (readMSBUintBits(data, 75, 7) != 0 || readMSBUintBits(data, 83, 3) != 0) {
					return nil, fmt.Errorf("unexpected City common state")
				}
			case 17:
				if k.Index == 2 {
					data, n = guardianInactiveTimerRecord()
				}
			case 12:
				if k.Index >= 6 && k.Index <= 20 {
					data, n = guardianEmptyPlayerRecord()
				}
				if k.Index == 5 {
					if len(core) == 9 && ordinal >= 0 {
						data, n, err = buildGuardianShipPlayer(core, ordinal, key, float32(character.Level))
					} else {
						data, n = guardianEmptyPlayerRecord()
						// Admission exists before the client's content/core
						// report. Keep the owned slot assigned while unset.
						writeMSBUintBits(data, 112, 64, key)
						writeMSBUintBits(data, 77, 32, uint64(math.Float32bits(float32(character.Level))))
					}
				}
			}
		}
		if err != nil {
			return nil, err
		}
		w.WriteBit(true)
		w.WriteUint(uint64(k.Key), 32)
		w.WriteUint(uint64(k.Variant+1), 7)
		w.WriteUint(uint64(k.Index+32768), 16)
		w.WriteUint(uint64(n), 32)
		writeOpaqueBits(&w, data, n)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}

func rebaseCityCinematicClock(body []byte) []byte {
	if len(body) < 6 || body[1]&0x80 != 0 {
		return body
	}
	out := bytes.Clone(body)
	r := newBubbleReader(out)
	r.u(9)
	sequence := uint32(r.u(32))
	r.bit()
	for r.bit() && r.err == nil {
		key, family, index := r.u(32), r.u(7), r.u(16)
		n := int(r.u(32))
		start := r.nbit
		if n < 0 || n > len(out)*8-start {
			return body
		}
		if key == 0x2fe7dbe6 && family == 7 && (index == 32768 || index == 32769) && n == 169 && readMSBUintBits(out, start+34, 32) == 2 && sequence > 0 {
			writeMSBUintBits(out, start+2, 32, uint64((sequence-1)^0x80000000))
		}
		readOpaqueBits(r, n)
	}
	return out
}
