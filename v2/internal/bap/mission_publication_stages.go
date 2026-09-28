package bap

import (
	"fmt"
	"math"
	"time"
)

// One S05 is one native decode/apply/callback boundary (001df644). A repeat key
// starts a new stage so its intermediate authority is applied, not overwritten
// during the same decode pass. Distinct dependent controllers stay together.
type missionPublicationStages struct {
	stages  [][]orderedInitialSensorRecord
	current []orderedInitialSensorRecord
	keys    map[StorySensorKey]bool
	bits    int
}

// Keep a stage within the existing BAP frame budget, including selected-account
// envelope, plaintext header and GCM tag. This is a server framing budget, not a
// newly inferred client allocation limit. Oversize is an error, never a split.
const maxMissionStageBody = defaultMaxBody - 17 - plaintextHeadLen - bapGCMTagSize

func (s *missionPublicationStages) add(key StorySensorKey, record initialSensorRecord) error {
	if s.keys[key] {
		s.barrier()
	}
	if s.keys == nil {
		s.keys = make(map[StorySensorKey]bool)
		s.bits = 43 // epoch, ownership absent, sequence, start, end-of-chain
	}
	if key.Variant < 0 || key.Variant > 125 || key.Index < 0 || key.Index > 32767 || record.Bits <= 0 || record.Bits > len(record.Data)*8 {
		return fmt.Errorf("invalid mission sensor update %v", key)
	}
	const recordHeaderBits = 1 + 32 + 7 + 16 + 32
	if record.Bits > maxMissionStageBody*8-s.bits-recordHeaderBits {
		return fmt.Errorf("mission application stage exceeds %d-byte frame budget", maxMissionStageBody)
	}
	s.bits += recordHeaderBits + record.Bits
	s.keys[key] = true
	s.current = append(s.current, orderedInitialSensorRecord{key, record})
	return nil
}

// An explicit role transition is also a boundary: never combine publications
// across a command that belongs to another service stream.
func (s *missionPublicationStages) barrier() {
	if len(s.current) != 0 {
		s.stages = append(s.stages, s.current)
	}
	s.current, s.keys, s.bits = nil, nil, 0
}

type missionPublicationStage struct {
	body     []byte
	commands uint32
}

func (s *missionPublicationStages) build() ([]missionPublicationStage, error) {
	s.barrier()
	result := make([]missionPublicationStage, 0, len(s.stages))
	for _, records := range s.stages {
		body, err := marshalOrderedSensorRecords(records, false)
		if err != nil {
			return nil, err
		}
		result = append(result, missionPublicationStage{body: body, commands: uint32(len(records))})
	}
	return result, nil
}

func reserveMissionSequence(wire *towerBubbleState, commands uint32) error {
	wire.advanceSensorClock(time.Now())
	if commands > math.MaxUint32-wire.sensorSequence {
		return fmt.Errorf("mission sensor sequence exhausted")
	}
	wire.sensorSequence += commands
	return nil
}

// Sequence is a simulation-clock high-water value, not a dense packet ordinal:
// advanceSensorClock already skips ticks after elapsed wall time. Reserve the
// same logical command progress as before batching, then publish its final tick
// once per stage. Context advances only for the S05 actually emitted.
func (s missionPublicationStage) response(wire *towerBubbleState, token [8]byte) (SelectedAccountResponse, error) {
	if wire.responseContext == math.MaxUint32 {
		return SelectedAccountResponse{}, fmt.Errorf("mission response context exhausted")
	}
	if err := reserveMissionSequence(wire, s.commands); err != nil {
		return SelectedAccountResponse{}, err
	}
	return wire.sensorResponseAtCurrentSequence(token, s.body), nil
}
