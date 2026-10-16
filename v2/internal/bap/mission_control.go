package bap

import (
	"fmt"
	"math"
)

var missionCountdownKey = StorySensorKey{storyCommonRegistry, 17, 2}

// The terminal sample is the retained countdown's deadline, not the later
// publication time. The three observed mission completions preserve Running
// and Rate while moving the sample forward by the prior remaining ticks.
func terminalMissionCountdown(prior ActivityTimerState) (ActivityTimerState, error) {
	if !prior.Running || prior.Rate != 1 || prior.MinElapsedTicks != 0 || prior.ElapsedTicks != 0 || prior.MaxElapsedTicks < 0 || prior.RemainingTicks != prior.MaxElapsedTicks || prior.SampleTick < 0 || prior.Unknown1C || prior.Unknown20 != 0 {
		return ActivityTimerState{}, fmt.Errorf("unsupported mission countdown state")
	}
	deadline := int64(prior.SampleTick) + int64(prior.MaxElapsedTicks)
	if deadline > math.MaxInt32 {
		return ActivityTimerState{}, fmt.Errorf("mission countdown deadline outside wire range")
	}
	return missionCountdownState(0, int32(deadline)), nil
}

// 80800725/80800ab3 carries a bounded, clock-sampled countdown. Native Dark
// Within uses 300 ticks (30 seconds), then sends zero at the next sample.
// SampleTick uses the activity launch clock, not the family-15 stats clock.
func buildMissionTimerRecord(remaining, sampleTick int32) ([]byte, int, error) {
	if remaining < 0 || sampleTick < 0 {
		return nil, 0, fmt.Errorf("negative mission timer")
	}
	record := missionCountdownState(remaining, sampleTick).record(true)
	return record.Data, record.Bits, nil
}

// Family15's independent elapsed gameplay clock is a sparse field5 update.
func buildMissionClockRecord(ticks int32) ([]byte, int, error) {
	if ticks < 0 {
		return nil, 0, fmt.Errorf("negative mission clock")
	}
	record, err := (ActivityScoreboard{
		ClockReference: &ActivityClockReference{Ticks: ticks},
	}).marshal(false)
	if err != nil {
		return nil, 0, err
	}
	return record.Data, record.Bits, nil
}

func missionCountdownState(remaining, sampleTick int32) ActivityTimerState {
	return ActivityTimerState{Running: true, MaxElapsedTicks: remaining, RemainingTicks: remaining, SampleTick: sampleTick, Rate: 1}
}

type missionTimerState struct{ ActivityTimerState }

func (s missionTimerState) record(reset bool) (initialSensorRecord, error) {
	return s.ActivityTimerState.record(reset), nil
}
