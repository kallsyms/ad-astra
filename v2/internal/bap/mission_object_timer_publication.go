package bap

import (
	"fmt"
	"math"
	"slices"
	"time"
)

type missionObjectTimerPublication struct {
	index             int
	state             ObjectInitialState
	deadlineUnixMilli int64
}

// The timer component evaluates its sample against the owning scene's clock.
// Sampling during command construction would age it by unrelated pending
// publications. Keep this intent until the final S05 tick has been reserved,
// and retain that same sample for retransmission and reconnect snapshots.
func (s missionPublicationStage) bindObjectTimerPublications(records []orderedInitialSensorRecord, publication uint32, now time.Time) (map[StorySensorKey]missionSensorState, error) {
	if publication > math.MaxInt32 {
		return nil, fmt.Errorf("object timer publication exceeds native clock range")
	}
	changed := make(map[StorySensorKey]missionSensorState, len(s.objectTimers))
	for _, command := range s.objectTimers {
		if command.index < 0 || command.index >= len(records) || records[command.index].Key.Variant != 4 {
			return nil, fmt.Errorf("object timer stage has invalid record index")
		}
		next := command.state
		next.Arguments = slices.Clone(next.Arguments)
		found := false
		for index, argument := range next.Arguments {
			if argument.Timer == nil {
				continue
			}
			if found {
				return nil, fmt.Errorf("object timer stage has multiple timer arguments")
			}
			found = true
			timer := *argument.Timer
			timer.Timer.SampleTick = int32(publication)
			if command.deadlineUnixMilli != 0 {
				if command.deadlineUnixMilli < 0 || command.deadlineUnixMilli > 9007199254740991 || timer.Timer.MaxElapsedTicks < 0 {
					return nil, fmt.Errorf("object timer has invalid deadline or duration")
				}
				// Compute in milliseconds first: safe JS timestamps can exceed
				// time.Duration's range, and a late command must never restart.
				remainingMillis := max(int64(0), command.deadlineUnixMilli-now.UnixMilli())
				tickMillis := int64(sensorClockTick / time.Millisecond)
				remaining := min(int64(timer.Timer.MaxElapsedTicks), (remainingMillis+tickMillis-1)/tickMillis)
				timer.Timer.ElapsedTicks = timer.Timer.MaxElapsedTicks - int32(remaining)
				timer.Timer.RemainingTicks = int32(remaining)
			}
			next.Arguments[index].Timer = &timer
		}
		if !found {
			return nil, fmt.Errorf("object timer stage lacks timer argument")
		}
		record, err := missionCommandRecord(next, bitAt(records[command.index].Data, 0) != 0)
		if err != nil {
			return nil, err
		}
		records[command.index].initialSensorRecord = record
		changed[records[command.index].Key] = next
	}
	return changed, nil
}
