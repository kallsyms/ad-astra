package bap

import (
	"fmt"
	"math"
	"time"
)

type missionObjectiveTimerPublication struct {
	index             int
	state             PlayerObjectiveState
	deadlineUnixMilli int64
}

// Both object timers and objective HUD timers use the same native scene-clock
// sample. Wall time advances the durable deadline even during disconnection.
func sampleMissionDeadline(timer ActivityTimerState, publication uint32, deadline int64, now time.Time) (ActivityTimerState, error) {
	if publication > math.MaxInt32 {
		return timer, fmt.Errorf("timer publication exceeds native clock range")
	}
	timer.SampleTick = int32(publication)
	if deadline == 0 {
		return timer, nil
	}
	if deadline < 0 || deadline > 9007199254740991 || timer.MaxElapsedTicks < 0 {
		return timer, fmt.Errorf("invalid mission timer deadline or duration")
	}
	remainingMillis := max(int64(0), deadline-now.UnixMilli())
	tickMillis := int64(sensorClockTick / time.Millisecond)
	remaining := min(int64(timer.MaxElapsedTicks), (remainingMillis+tickMillis-1)/tickMillis)
	timer.ElapsedTicks = timer.MaxElapsedTicks - int32(remaining)
	timer.RemainingTicks = int32(remaining)
	return timer, nil
}

func (s missionPublicationStage) bindObjectiveTimerPublications(records []orderedInitialSensorRecord, publication uint32, now time.Time) (map[StorySensorKey]missionSensorState, error) {
	changed := make(map[StorySensorKey]missionSensorState, len(s.objectiveTimers))
	for _, command := range s.objectiveTimers {
		if command.index < 0 || command.index >= len(records) || records[command.index].Key.Variant != 32 || command.state.Timer == nil {
			return nil, fmt.Errorf("objective timer stage has invalid record")
		}
		timer, err := sampleMissionDeadline(*command.state.Timer, publication, command.deadlineUnixMilli, now)
		if err != nil {
			return nil, err
		}
		next := command.state
		next.Timer = &timer
		record, err := missionCommandRecord(next, bitAt(records[command.index].Data, 0) != 0)
		if err != nil {
			return nil, err
		}
		records[command.index].initialSensorRecord = record
		changed[records[command.index].Key] = next
	}
	return changed, nil
}
