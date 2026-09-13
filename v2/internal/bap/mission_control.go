package bap

import "fmt"

// 80800725/80800ab3 carries a bounded, clock-sampled countdown. Native Dark
// Within uses 300 ticks (30 seconds), then sends zero at the next sample.
// SampleTick uses the activity launch clock, not the family-15 stats clock.
func buildMissionTimerRecord(remaining, sampleTick int32) ([]byte, int, error) {
	if remaining < 0 || sampleTick < 0 {
		return nil, 0, fmt.Errorf("negative mission timer")
	}
	var w SchemaBitWriter
	w.WriteUint(3, 2)
	w.WriteBit(true)
	for _, value := range []int32{0, remaining, 0, remaining, sampleTick} {
		w.WriteUint(uint64(uint32(value)^0x80000000), 32)
	}
	w.WriteUint(0x3f800000, 32)
	w.WriteBit(false)
	w.WriteUint(0x80000000, 32)
	return w.Bytes(), w.BitLen(), nil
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
