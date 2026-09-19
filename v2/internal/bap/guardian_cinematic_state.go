package bap

import (
	"context"
	"encoding/json"
	"fmt"
)

// A newly loaded scene cannot apply any sensor updates until every initial
// sensor is supplied (client 1df358, sensor +15). Empty player slots are real
// initial records too; omitting them stalls the entire departure cinematic.
func guardianEmptyPlayerRecord() ([]byte, int) {
	var w SchemaBitWriter
	w.WriteUint(3, 2)
	w.WriteUint(0x7fffffff, 32) // no content ordinal
	w.WriteUint(EmptyDefinitionHash, 32)
	w.WriteUint(5, 8)  // false readiness flags, default biased enums
	w.WriteUint(0, 3)  // adjustments
	w.WriteUint(0, 32) // level
	w.WriteUint(0, 3)
	w.WriteUint(0, 64) // no character assigned
	w.WriteUint(1, 8)
	w.WriteUint(3, 6) // team 0
	w.WriteUint(0, 4)
	w.WriteBit(false)
	w.WriteUint(0xbc00, 16)
	w.WriteUint(0x7fffffff, 32)
	w.WriteBit(false) // no sensed-state override
	return w.Bytes(), w.BitLen()
}

func guardianInactiveTimerRecord() ([]byte, int) {
	var w SchemaBitWriter
	w.WriteUint(3, 2)
	w.WriteBit(false)
	for _, value := range []uint32{0, 0xffffffff, 0x80000000, 0x80000000, 0x80000000, 0x3f800000} {
		w.WriteUint(uint64(value), 32)
	}
	w.WriteBit(false)
	w.WriteUint(0x80000000, 32)
	return w.Bytes(), w.BitLen()
}

func guardianCommonPlayerRecord(key uint64, stats missionStats) ([]byte, int, error) {
	if key == 0 {
		return nil, 0, fmt.Errorf("missing Guardian character key")
	}
	// Reuse the validated live counter encoder, adding a full initial identity.
	body, err := buildMissionStatsSensorState(stats, true)
	if err != nil {
		return nil, 0, err
	}
	// The encoder emits exactly one family15 record, with a 130-bit envelope.
	const recordStart = 130
	r := newBubbleReader(body)
	readOpaqueBits(r, recordStart)
	r.u(2)
	r.u(6)  // player-vector presence and count
	r.bit() // absent identity in the ordinary statistics delta
	var w SchemaBitWriter
	w.WriteUint(7, 3) // reset, auth, player list
	w.WriteUint(1, 5)
	w.WriteBit(true)
	w.WriteUint(key, 64)
	// Player flag and all 23 supplied statistics. Rewards start empty; the
	// completion transaction subsequently publishes the live ship reference.
	for range 1 + 1 + 7 + 23*33 {
		w.WriteBit(r.bit())
	}
	w.WriteBit(true)
	w.WriteUint(0, 3) // no initial reward references
	w.WriteBit(true)  // one solo team
	w.WriteUint(1, 4)
	w.WriteBit(true)
	w.WriteUint(3, 6) // team 0
	w.WriteBit(false) // no team statistics
	for range 4 {
		w.WriteBit(false) // remaining optional common fields
	}
	// 808008d0 has no sensed schema. A trailing zero here would terminate
	// a batched sensor stream before the following record.
	return w.Bytes(), w.BitLen(), nil
}

func (s *Session) guardianShipInitialRecords(ctx context.Context) ([][]byte, error) {
	key, err := s.guardianCharacterKey(ctx)
	if err != nil {
		return nil, err
	}
	a := s.missionInstance()
	if a == nil {
		return nil, fmt.Errorf("intro instance unavailable")
	}
	a.mu.Lock()
	state, err := json.Marshal(a.game.Snapshot().State["stats"])
	a.mu.Unlock()
	var stats missionStats
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(state, &stats); err != nil {
		return nil, err
	}
	return guardianShipInitialRecordBodies(key, stats)
}

func guardianShipInitialRecordBodies(key uint64, stats missionStats) ([][]byte, error) {
	common, bits, err := guardianCommonPlayerRecord(key, stats)
	if err != nil {
		return nil, err
	}
	var bodies [][]byte
	add := func(family, index int, record []byte, n int) error {
		body, err := buildMissionRecordBody(StorySensorKey{0x4786c0e0, family, index}, record, n)
		if err == nil {
			bodies = append(bodies, body)
		}
		return err
	}
	if err = add(15, 0, common, bits); err != nil {
		return nil, err
	}
	timer, n := guardianInactiveTimerRecord()
	if err = add(17, 2, timer, n); err != nil {
		return nil, err
	}
	empty, n := guardianEmptyPlayerRecord()
	for index := 6; index <= 20; index++ {
		if err = add(12, index, empty, n); err != nil {
			return nil, err
		}
	}
	return bodies, nil
}
