package bap

import (
	"fmt"
	"math"
)

type missionSequencePublication struct {
	index   int
	state   SequenceSensorState
	restart bool
}

type missionCinematicPublication struct {
	index int
	state CinematicSensorState
	// An observed Ended incident may follow a partially written activation.
	// Its frozen sample survives restoration of an earlier Idle baseline.
	pendingActivation *int32
}

// Cinematic starts use the final sensor publication tick even before gameplay
// time begins. The two Guardian captures contain eight independent starts at
// header-1; Stopping retains that activation and Retired clears its sample.
func (s missionPublicationStage) bindCinematicPublications(records []orderedInitialSensorRecord, prior map[StorySensorKey]missionSensorState, publication uint32) (map[StorySensorKey]missionSensorState, error) {
	if publication == 0 || publication-1 > math.MaxInt32 || prior == nil {
		return nil, fmt.Errorf("cinematic stage lacks a valid clock or preceding authority")
	}
	changed := make(map[StorySensorKey]missionSensorState, len(s.cinematics))
	for _, command := range s.cinematics {
		if command.index < 0 || command.index >= len(records) || records[command.index].Key.Variant != 6 {
			return nil, fmt.Errorf("cinematic stage has invalid record index")
		}
		key := records[command.index].Key
		next := command.state
		old, exists := prior[key].(CinematicSensorState)
		switch next.Phase {
		case CinematicPlaying:
			if exists && old.Phase == CinematicPlaying {
				next.Unknown00 = old.Unknown00
			} else {
				next.Unknown00 = int32(publication - 1)
			}
		case CinematicStopping:
			if exists && (old.Phase == CinematicPlaying || old.Phase == CinematicStopping) {
				next.Unknown00 = old.Unknown00
			} else if command.pendingActivation != nil {
				next.Unknown00 = *command.pendingActivation
			} else {
				return nil, fmt.Errorf("cinematic stop lacks its activation")
			}
		case CinematicRetired:
			next.Unknown00 = 0
		}
		record, err := missionCommandRecord(next, bitAt(records[command.index].Data, 0) != 0)
		if err != nil {
			return nil, err
		}
		records[command.index].initialSensorRecord = record
		changed[key] = next
	}
	return changed, nil
}

// A running primary world publishes one sampled gameplay clock with each
// application stage. Controller count does not advance that world clock.
// Startup's Playing row establishes the origin without adding a clock record.
func (s *missionPublicationStage) includeGameplayClock(clock gameplayClockState, scoreboardKey StorySensorKey) error {
	if clock.started && !clock.stopped {
		for _, record := range s.records {
			lifetimeKey := StorySensorKey{scoreboardKey.Key, 16, 3}
			if scoreboardKey == socialActivityScoreboardKey {
				lifetimeKey.Index = 2
			}
			if record.Key != lifetimeKey {
				continue
			}
			life, err := readActivityLifetimeRecord(record.initialSensorRecord)
			if err != nil {
				return err
			}
			s.pausesGameplay = life.Phase == ActivityLifetimeInitial
			if clock.paused && life.Phase == ActivityLifetimePlaying {
				s.startsGameplay = true
			}
		}
	}
	if !clock.started || clock.stopped || s.startsGameplay {
		return nil
	}
	s.worldTick = true
	if s.clockRecord != nil {
		return nil
	}
	for index, record := range s.records {
		if record.Key == scoreboardKey {
			s.clockRecord = &index
			return nil
		}
	}
	record, err := (ActivityScoreboard{ClockReference: &ActivityClockReference{}}).marshal(false)
	if err != nil {
		return err
	}
	index := len(s.records)
	s.records = append(append([]orderedInitialSensorRecord(nil), s.records...), orderedInitialSensorRecord{Key: scoreboardKey, initialSensorRecord: record})
	s.clockRecord = &index
	return nil
}

// Native00c8d988 computes playback age from this sample. Independent startup
// windows in five captures give every newly activated sequence age one at its
// publication, including multiple activations sharing the same stage. Existing
// updates with the same marker and no restart retain their earlier start; a
// marker change or explicit restart establishes a new sample.
func (s missionPublicationStage) bindSequencePublications(records []orderedInitialSensorRecord, prior map[StorySensorKey]missionSensorState, publication uint32) (map[StorySensorKey]missionSensorState, error) {
	if publication == 0 || publication-1 > math.MaxInt32 {
		return nil, fmt.Errorf("sequence activation sample outside native range")
	}
	if prior == nil {
		return nil, fmt.Errorf("sequence stage lacks preceding typed authority")
	}
	changed := make(map[StorySensorKey]missionSensorState, len(s.sequences))
	for _, command := range s.sequences {
		if command.index < 0 || command.index >= len(records) || records[command.index].Key.Variant != 5 {
			return nil, fmt.Errorf("sequence stage has invalid record index")
		}
		key := records[command.index].Key
		next := command.state
		old, exists := prior[key].(SequenceSensorState)
		switch {
		case next.Marker == SequenceStoppedMarker:
			next.StartTick = -1
			if next.Arguments == nil {
				next.Arguments = old.Arguments
			}
		case exists && old.Marker == next.Marker && !command.restart:
			next.StartTick = old.StartTick
		default:
			next.StartTick = int32(publication - 1)
		}
		record, err := missionCommandRecord(next, bitAt(records[command.index].Data, 0) != 0)
		if err != nil {
			return nil, err
		}
		records[command.index].initialSensorRecord = record
		changed[key] = next
	}
	return changed, nil
}
