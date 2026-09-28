package bap

import "fmt"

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
	var w SchemaBitWriter
	w.WriteUint(1, 2)
	for range 5 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(ticks)^0x80000000), 32)
	w.WriteBit(false)
	return w.Bytes(), w.BitLen(), nil
}

func missionCountdownState(remaining, sampleTick int32) ActivityTimerState {
	return ActivityTimerState{Running: true, Unknown08: remaining, Unknown10: remaining, Unknown14: sampleTick, Rate: 1}
}

type missionTimerState struct{ ActivityTimerState }

func (s missionTimerState) record(reset bool) (initialSensorRecord, error) {
	return s.ActivityTimerState.record(reset), nil
}
