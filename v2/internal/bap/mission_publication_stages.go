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
	stages          []missionPublicationStage
	current         []orderedInitialSensorRecord
	keys            map[StorySensorKey]bool
	bits            int
	commands        uint32
	sequences       []missionSequencePublication
	cinematics      []missionCinematicPublication
	objectTimers    []missionObjectTimerPublication
	objectiveTimers []missionObjectiveTimerPublication
}

// Keep a stage within the existing BAP frame budget, including selected-account
// envelope, plaintext header and GCM tag. This is a server framing budget, not a
// newly inferred client allocation limit. Oversize is an error, never a split.
const maxMissionStageBody = defaultMaxBody - 17 - plaintextHeadLen - bapGCMTagSize

func (s *missionPublicationStages) add(key StorySensorKey, record initialSensorRecord) error {
	return s.addRecord(key, record, true)
}

// A derived authority (for example the timer accompanying a results command)
// shares the command's application stage without inventing another command tick.
func (s *missionPublicationStages) addDerived(key StorySensorKey, record initialSensorRecord) error {
	return s.addRecord(key, record, false)
}

func (s *missionPublicationStages) addRecord(key StorySensorKey, record initialSensorRecord, command bool) error {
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
	if command {
		s.commands++
	}
	return nil
}

// An explicit role transition is also a boundary: never combine publications
// across a command that belongs to another service stream.
func (s *missionPublicationStages) barrier() {
	if len(s.current) != 0 {
		s.stages = append(s.stages, missionPublicationStage{records: s.current, commands: s.commands, sequences: s.sequences, cinematics: s.cinematics, objectTimers: s.objectTimers, objectiveTimers: s.objectiveTimers})
	}
	s.current, s.keys, s.bits = nil, nil, 0
	s.commands = 0
	s.sequences = nil
	s.cinematics = nil
	s.objectTimers = nil
	s.objectiveTimers = nil
}

// A typed startup handshake is an application boundary of its own. Its roster
// records share one lifetime transition rather than reserving one tick per slot.
func (s *missionPublicationStages) addStartup(stage missionPublicationStage) {
	s.barrier()
	s.stages = append(s.stages, stage)
}

type missionPublicationStage struct {
	body     []byte
	commands uint32
	// Startup and explicit clock publications keep typed late-sampling intent.
	// Other stages retain their existing immutable generated body.
	startsGameplay bool
	pausesGameplay bool
	stopsGameplay  bool
	frozenClock    gameplayClockState
	clockRecord    *int
	wipeTimer      *HardWipeState // Bind a running hard-wipe timer to the final reserved header.
	countdown      *int32         // Remaining ticks; bind the timer sample after reserving this stage.
	records        []orderedInitialSensorRecord
	// Typed sequence intent is resolved against the preceding authority only
	// after this stage reserves its owning world's publication clock.
	sequences       []missionSequencePublication
	cinematics      []missionCinematicPublication
	objectTimers    []missionObjectTimerPublication
	objectiveTimers []missionObjectiveTimerPublication
	worldTick       bool
}

func (s *missionPublicationStages) build() ([]missionPublicationStage, error) {
	s.barrier()
	result := make([]missionPublicationStage, 0, len(s.stages))
	for _, stage := range s.stages {
		body, err := marshalOrderedSensorRecords(stage.records, false)
		if err != nil {
			return nil, err
		}
		stage.body = body
		result = append(result, stage)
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
func (s missionPublicationStage) responseWithGameplayClock(wire *towerBubbleState, token [8]byte, clock gameplayClockState, worldID uint64) (SelectedAccountResponse, gameplayClockState, error) {
	row, next, _, err := s.responseWithWorldState(wire, token, clock, worldID, nil)
	return row, next, err
}

func (s missionPublicationStage) responseWithWorldState(wire *towerBubbleState, token [8]byte, clock gameplayClockState, worldID uint64, prior map[StorySensorKey]missionSensorState) (SelectedAccountResponse, gameplayClockState, map[StorySensorKey]missionSensorState, error) {
	if clock.started && worldID != 0 && clock.worldID != worldID {
		return SelectedAccountResponse{}, clock, nil, fmt.Errorf("gameplay stage belongs to another world")
	}
	if wire.responseContext == math.MaxUint32 {
		return SelectedAccountResponse{}, clock, nil, fmt.Errorf("mission response context exhausted")
	}
	reservations := s.commands
	if s.worldTick {
		reservations = 1
	}
	if err := reserveMissionSequence(wire, reservations); err != nil {
		return SelectedAccountResponse{}, clock, nil, err
	}
	var clockErr error
	switch {
	case s.frozenClock.started:
		clock, clockErr = clock.retain(s.frozenClock)
	case s.pausesGameplay:
		clock, clockErr = clock.pause(wire.sensorSequence)
	case s.startsGameplay && !clock.started:
		clock, clockErr = newGameplayClock(worldID, wire.sensorSequence)
	case s.startsGameplay:
		clock, clockErr = clock.resume(wire.sensorSequence)
	}
	if clockErr != nil {
		return SelectedAccountResponse{}, clock, nil, clockErr
	}
	body := s.body
	records := append([]orderedInitialSensorRecord(nil), s.records...)
	var changed map[StorySensorKey]missionSensorState
	// Sequence activation belongs to the final published header even on older
	// Guardian stages that retain their command-count reservation policy.
	if len(s.sequences) != 0 {
		var err error
		changed, err = s.bindSequencePublications(records, prior, wire.sensorSequence)
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
	}
	if len(s.cinematics) != 0 {
		bound, err := s.bindCinematicPublications(records, prior, wire.sensorSequence)
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
		if changed == nil {
			changed = bound
		} else {
			for key, state := range bound {
				changed[key] = state
			}
		}
	}
	if len(s.objectTimers) != 0 {
		bound, err := s.bindObjectTimerPublications(records, wire.sensorSequence, time.Now())
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
		if changed == nil {
			changed = bound
		} else {
			for key, state := range bound {
				changed[key] = state
			}
		}
	}
	if len(s.objectiveTimers) != 0 {
		bound, err := s.bindObjectiveTimerPublications(records, wire.sensorSequence, time.Now())
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
		if changed == nil {
			changed = make(map[StorySensorKey]missionSensorState)
		}
		for key, state := range bound {
			changed[key] = state
		}
	}
	if s.countdown != nil {
		if wire.sensorSequence > math.MaxInt32 || len(records) == 0 || records[0].Key != missionCountdownKey {
			return SelectedAccountResponse{}, clock, nil, fmt.Errorf("countdown stage has no valid reserved timer")
		}
		timer := missionTimerState{missionCountdownState(*s.countdown, int32(wire.sensorSequence))}
		record, err := missionCommandRecord(timer, true)
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
		records[0].initialSensorRecord = record
		if changed == nil {
			changed = make(map[StorySensorKey]missionSensorState)
		}
		changed[missionCountdownKey] = timer
	}
	if s.wipeTimer != nil {
		if wire.sensorSequence == 0 || wire.sensorSequence > math.MaxInt32 || len(records) != 1 || records[0].Key.Variant != 34 {
			return SelectedAccountResponse{}, clock, nil, fmt.Errorf("hard-wipe stage has no valid reserved timer")
		}
		state := *s.wipeTimer
		if state.Timer.Running {
			state.Timer.SampleTick = int32(wire.sensorSequence) - 1
		}
		record, err := state.record(true)
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
		records[0].initialSensorRecord = record
		if changed == nil {
			changed = make(map[StorySensorKey]missionSensorState)
		}
		changed[records[0].Key] = state
	}
	if s.clockRecord != nil {
		index := *s.clockRecord
		// The caller resolves the scoreboard in its admitted authored registry.
		// Raids use another common registry but the same family15 clock codec.
		if index < 0 || index >= len(records) || records[index].Key.Variant != 15 {
			return SelectedAccountResponse{}, clock, nil, fmt.Errorf("gameplay clock stage has no declared scoreboard record")
		}
		var err error
		if !s.frozenClock.started {
			clock, err = clock.sample(wire.sensorSequence, s.stopsGameplay)
		}
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
		board, reset, err := parseActivityScoreboard(records[index].initialSensorRecord)
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
		if board.ClockReference == nil {
			board.ClockReference = &ActivityClockReference{}
		}
		board.ClockReference.Ticks = clock.ticks
		records[index].initialSensorRecord, err = board.marshal(reset)
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
	}
	if s.clockRecord != nil || len(changed) != 0 {
		var err error
		body, err = marshalOrderedSensorRecords(records, len(s.body) >= 6 && bitAt(s.body, 41) != 0)
		if err != nil {
			return SelectedAccountResponse{}, clock, nil, err
		}
	}
	if len(body) > maxMissionStageBody {
		return SelectedAccountResponse{}, clock, nil, fmt.Errorf("mission application stage exceeds frame budget after clock binding")
	}
	return wire.sensorResponseAtCurrentSequence(token, body), clock, changed, nil
}
