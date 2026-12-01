package bap

import (
	"encoding/binary"
	"fmt"
)

// SelectedAccountHighWater is C2f's fixed nine-word report. It is telemetry,
// not an activity phase transition. Field meanings remain unresolved.
type SelectedAccountHighWater struct {
	Unknown00, Unknown04, Unknown08 uint32
	Unknown0C, Unknown10, Unknown14 uint32
	Unknown18, Unknown1C, Unknown20 uint32
}

func ParseSelectedAccountHighWater(body []byte) (SelectedAccountHighWater, error) {
	var s SelectedAccountHighWater
	if len(body) != 36 {
		return s, fmt.Errorf("invalid selected-account high-water extent")
	}
	for i, field := range []*uint32{&s.Unknown00, &s.Unknown04, &s.Unknown08, &s.Unknown0C, &s.Unknown10, &s.Unknown14, &s.Unknown18, &s.Unknown1C, &s.Unknown20} {
		*field = binary.BigEndian.Uint32(body[i*4:])
	}
	return s, nil
}

// SensorStreamStatus is an empty S05 update: current epoch/sequence, no
// ownership delta, no stream reset, and no sensor records.
type SensorStreamStatus struct {
	Epoch    byte
	Sequence uint32
}

func (s SensorStreamStatus) Marshal() []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(s.Epoch), 8)
	w.WriteBit(false)
	w.WriteUint(uint64(s.Sequence), 32)
	w.WriteBit(false)
	w.WriteBit(false)
	return w.Bytes()
}

func (s *Session) retireSelectedAccountCore() {
	s.retireSelectedAccountCoreIfOwned(nil, 0)
}

// A completion waiter cannot retire a replacement admission.
func (s *Session) retireSelectedAccountCoreIfOwned(expected *selectedAccountCore, generation uint64) bool {
	s.retireOwnedPeerPublicationIfOwned(expected, generation)
	return s.clearSelectedAccountCoreIfOwned(expected, generation)
}

// Core-pointer and generation checks prevent an old completion from retiring
// a replacement. Publication retirement is performed separately by the caller.
func (s *Session) clearSelectedAccountCoreIfOwned(expected *selectedAccountCore, generation uint64) bool {
	s.mu.Lock()
	if expected != nil && (s.selectedCore != expected || s.resourceJoinGeneration != generation) {
		s.mu.Unlock()
		return false
	}
	s.stopSensorIdle()
	if s.selectedCore == nil {
		s.mu.Unlock()
		return false
	}
	// Retirement alone is not a successful leave. leaveSelectedAccount marks
	// this exact receipt only after all owned publications have drained.
	s.selectedDeparture = nil
	if s.selectedCore.Publication.leaving {
		s.selectedDeparture = &selectedAccountDeparture{
			core: s.selectedCore, token: s.serviceToken,
			generation: s.resourceJoinGeneration, selection: s.selectedCore.Selection,
			revision: s.selectedCore.Membership.Revision,
		}
		if current := s.towerBubble.current; current != nil {
			if slot, valid := sensorSlotForBubble(current.Index); valid {
				s.selectedDeparture.sourceMapSlot = resourcePointer(uint8(slot))
			}
		}
	}

	retiredCore := s.selectedCore
	s.releasePublicSceneClaims(retiredCore)
	retiredCore.Publication.stop()
	s.selectedCore = nil
	s.resourceJoin = nil
	s.towerBubble = towerBubbleState{build: s.towerBubble.build, responseContext: s.towerBubble.responseContext}
	s.mu.Unlock()
	s.retireMissionGroupStreamLocked(retiredCore)
	return true
}
