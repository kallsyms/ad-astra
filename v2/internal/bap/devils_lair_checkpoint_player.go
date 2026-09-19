package bap

import (
	"context"
	"encoding/json"
	"fmt"
)

// July27 primary9799/9839 initialize all sixteen player sensors, common state
// and the timer. Scene filtering must be followed by owned replacements: even
// unassigned player slots participate in the client's initial-sensor barrier.
func devilsCheckpointResetPlayer(key uint64) initialSensorRecord {
	data, _ := guardianEmptyPlayerRecord()
	writeMSBUintBits(data, 112, 64, key)
	writeMSBUintBits(data, 176, 8, 0) // initial member byte, not resume's one
	if key != 0 {
		writeMSBUintBits(data, 211, 32, 0x80000000) // owned root4 value zero
	}
	// Authority reset does not reset the sensed buffer: native 1df88c skips
	// that independent branch when absent. Same-session reloads need the
	// neutral 80802c30 sensed value and sequence zero (July27 9799/9839).
	var w SchemaBitWriter
	copySchemaBits(&w, data, 0, 243)
	w.WriteBit(true)            // sensed state present
	w.WriteBit(false)           // separate sensor+0x16 flag; meaning unresolved
	w.WriteBit(true)            // reset sensed buffer
	w.WriteBit(true)            // full sensed schema follows
	w.WriteUint(0x7fffffff, 32) // root0: invalid content ordinal
	w.WriteUint(EmptyDefinitionHash, 32)
	w.WriteUint(5, 8)           // root0 default flags/enums
	w.WriteUint(0, 3)           // root1 adjustment count
	w.WriteUint(0, 32)          // root1 level
	w.WriteUint(0, 3)           // root1 flags
	w.WriteUint(0, 64)          // root2 has no sensed character identity
	w.WriteUint(0, 8)           // root2 member byte
	w.WriteUint(3, 6)           // root2 team zero
	w.WriteUint(0, 4)           // root2 object-token count
	w.WriteBit(false)           // root3 flag
	w.WriteUint(0, 16)          // root3 scalar (distinct from authority's 0xbc00)
	w.WriteUint(0x7fffffff, 32) // root4 invalid value
	w.WriteUint(0, 32)          // new sensed sequence
	return initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}
}

func devilsCheckpointPlayerRecords(key uint64, stats missionStats, resume *initialSensorRecord) ([]orderedInitialSensorRecord, error) {
	if key == 0 {
		return nil, fmt.Errorf("missing checkpoint character key")
	}
	var out []orderedInitialSensorRecord
	add := func(family, index int, record initialSensorRecord) {
		out = append(out, orderedInitialSensorRecord{StorySensorKey{0x4786c0e0, family, index}, record})
	}
	active := devilsCheckpointResetPlayer(key)
	empty := devilsCheckpointResetPlayer(0)
	if resume != nil {
		if resume.Bits != 244 || len(resume.Data) != 31 || readMSBUintBits(resume.Data, 112, 64) != key || readMSBUintBits(resume.Data, 176, 8) != 1 || bitAt(resume.Data, 243) != 0 {
			return nil, fmt.Errorf("invalid checkpoint owned resume record")
		}
		active = *resume
		data, bits := guardianEmptyPlayerRecord()
		empty = initialSensorRecord{data, bits}
	}
	add(12, 5, active)
	for index := 6; index <= 20; index++ {
		add(12, index, empty)
	}
	if resume == nil {
		common, bits, err := guardianCommonPlayerRecord(key, stats)
		if err != nil {
			return nil, err
		}
		add(15, 0, initialSensorRecord{common, bits})
		timer, bits := guardianInactiveTimerRecord()
		add(17, 2, initialSensorRecord{timer, bits})
	}
	return out, nil
}

// Merge only generated owned records after validating the whole scene. Keep
// its epoch/map/clock/start bit and unrelated authoritative records unchanged.
func devilsCheckpointAppendPlayers(body []byte, records []orderedInitialSensorRecord) ([]byte, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	seen := make(map[StorySensorKey]bool, len(parsed.Records)+len(records))
	for _, r := range parsed.Records {
		seen[r.Key] = true
	}
	for _, r := range records {
		if r.Key.Key != 0x4786c0e0 || !(r.Key.Variant == 12 && r.Key.Index >= 5 && r.Key.Index <= 20 || r.Key.Variant == 15 && r.Key.Index == 0 || r.Key.Variant == 17 && r.Key.Index == 2) || seen[r.Key] || r.Bits <= 0 || r.Bits > len(r.Data)*8 {
			return nil, fmt.Errorf("invalid checkpoint player supplement %+v", r.Key)
		}
		seen[r.Key] = true
	}
	var w SchemaBitWriter
	copySchemaBits(&w, body, 0, parsed.HeaderBits)
	all := append(append([]orderedInitialSensorRecord(nil), parsed.Records...), records...)
	for _, r := range all {
		w.WriteBit(true)
		w.WriteUint(uint64(r.Key.Key), 32)
		w.WriteUint(uint64(r.Key.Variant+1), 7)
		w.WriteUint(uint64(r.Key.Index+32768), 16)
		w.WriteUint(uint64(r.Bits), 32)
		writeOpaqueBits(&w, r.Data, r.Bits)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}

// Caller holds a.mu; use the launch owner and persisted game counters, never
// a captured character/score or the newly selected character of another launch.
func devilsCheckpointOwnedPlayerState(ctx context.Context, a *activityInstance, s *Session) (uint64, missionStats, error) {
	var stats missionStats
	if a == nil || a.game == nil || s == nil || s.server == nil || s.server.Store == nil {
		return 0, stats, fmt.Errorf("checkpoint player store unavailable")
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return 0, stats, err
	}
	if a.owner != account.ID+"/"+character.ID || character.AccountID != account.ID {
		return 0, stats, fmt.Errorf("checkpoint character ownership changed")
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || key == 0 {
		return 0, stats, fmt.Errorf("invalid checkpoint character key")
	}
	b, err := json.Marshal(a.game.Snapshot().State["stats"])
	if err != nil {
		return 0, stats, err
	}
	if err = json.Unmarshal(b, &stats); err != nil {
		return 0, stats, err
	}
	return key, stats, nil
}

// These inputs belong only to one armed operation. C11 unload invalidates its
// previous content, and C06 may precede or follow the new ordinal independently.
type devilsCheckpointPlayerAdmission struct {
	ordinal  *int32
	core     []byte
	sequence uint32
}

func (p *devilsCheckpointPlayerAdmission) observe(kind SelectedAccountKind, body []byte) {
	switch kind {
	case SAActivityClientRequestRefresh:
		if len(body) != 8 {
			return
		}
		ordinal := int32(uint32(readMSBUintBits(body, 32, 32)) ^ 0x80000000)
		p.ordinal = nil
		if ordinal < 0 {
			p.core = nil
			p.sequence = 0
			return
		}
		p.ordinal = &ordinal
	case SAKind06:
		sense, err := DecodeStorySense(body)
		if err != nil {
			return
		}
		for _, r := range sense.Records {
			if r.Sensor != (StorySensorKey{0x4786c0e0, 12, 5}) || len(r.PlayerCore) != 9 || r.Sequence <= p.sequence {
				continue
			}
			p.core = append([]byte(nil), r.PlayerCore...)
			p.sequence = r.Sequence
		}
	}
}

func (p devilsCheckpointPlayerAdmission) ready() bool {
	return p.ordinal != nil && len(p.core) == 9 && p.sequence > 0 &&
		int32(uint32(readMSBUintBits(p.core, 0, 32))^0x80000000) == *p.ordinal &&
		readMSBUintBits(p.core, 32, 32) == EmptyDefinitionHash && readMSBUintBits(p.core, 64, 2) == 3
}

func devilsCheckpointResumePlayer(ctx context.Context, s *Session, p devilsCheckpointPlayerAdmission, key uint64) (initialSensorRecord, error) {
	if !p.ready() {
		return initialSensorRecord{}, fmt.Errorf("checkpoint player admission incomplete")
	}
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return initialSensorRecord{}, err
	}
	current, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || current != key {
		return initialSensorRecord{}, fmt.Errorf("checkpoint resume character changed")
	}
	var profile struct {
		Initial [][3]int32 `json:"initial_progressions"`
	}
	if err = json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		return initialSensorRecord{}, err
	}
	values := make([][3]int32, 127)
	copy(values, profile.Initial)
	progress, err := s.server.Store.ListRewardProgressions(ctx, character.ID)
	if err != nil {
		return initialSensorRecord{}, err
	}
	for _, v := range progress {
		if v.Slot < 0 || v.Slot >= len(values) {
			return initialSensorRecord{}, fmt.Errorf("invalid checkpoint progression slot")
		}
		values[v.Slot] = v.Values
	}
	data, bits, err := buildGuardianShipPlayer(p.core, *p.ordinal, key, float32(character.Level)+storedLevelFraction(values))
	return initialSensorRecord{data, bits}, err
}

// A checkpoint retry's barrier effect includes dynamic interaction tokens.
// Keep those tokens and every unrelated field, replacing only root0 and the
// level in root1 from the immutable generated resume admission. The caller
// restricts this to the pending checkpoint retry, never ordinary projections.
func devilsCheckpointProjectPlayer(body []byte, live initialSensorRecord) ([]byte, error) {
	if live.Bits != 244 || len(live.Data) != 31 || readMSBUintBits(live.Data, 176, 8) != 1 || readMSBUintBits(live.Data, 112, 64) == 0 {
		return nil, fmt.Errorf("invalid checkpoint resume projection")
	}
	if _, _, err := playerObjectTokenSpan(live); err != nil {
		return nil, err
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	changes := map[StorySensorKey]initialSensorRecord{}
	for _, r := range parsed.Records {
		if r.Key != (StorySensorKey{0x4786c0e0, 12, 5}) {
			continue
		}
		if _, _, err := playerObjectTokenSpan(r.initialSensorRecord); err != nil {
			return nil, err
		}
		reader := newBubbleReader(r.Data)
		reader.u(2)
		if _, err := scanSelectedSchema(reader, 0x80800540, -1, 0); err != nil {
			return nil, err
		}
		fields, err := scanSelectedSchema(reader, 0x80802619, -1, 0)
		if err != nil {
			return nil, err
		}
		level := fields[1]
		if level.End-level.Start != 32 {
			return nil, fmt.Errorf("invalid checkpoint player level extent")
		}
		data := append([]byte(nil), r.Data...)
		for bit := 2; bit < 74; bit++ {
			setBit(data, bit, bitAt(live.Data, bit))
		}
		writeMSBUintBits(data, level.Start, 32, readMSBUintBits(live.Data, 77, 32))
		changes[r.Key] = initialSensorRecord{data, r.Bits}
	}
	return replaceInitialSensorRecords(body, parsed, changes)
}
