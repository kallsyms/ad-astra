package bap

import "math"

// Family22 sense80803167 fields0/1 are optional float32 motion current and
// optional signed32 applied revision (bias80000000). Native00c8aa24 reads
// physical+190/+3f0 into runtime+158/+15c. Authority uses a different signed16
// revision. Missing fields remain absent; publication alone is not an ACK.
func deviceControllerMotionSenseData(record StorySenseRecord, demand DeviceControllerState) (map[string]any, bool) {
	motion := demand.Channels[deviceControllerMotionChannel]
	if record.Sensor.Variant != 22 || record.Sequence == 0 || motion.Revision <= 0 ||
		math.IsNaN(float64(motion.Target)) || math.IsInf(float64(motion.Target), 0) || motion.Target < 0 || motion.Target > 1 {
		return nil, false
	}
	data := map[string]any{
		"sequence": record.Sequence, "authorityRevision": motion.Revision, "authorityTarget": motion.Target,
	}
	found := false
	if raw, present := record.NativeFields[0]; present {
		if raw > math.MaxUint32 {
			return nil, false
		}
		current := math.Float32frombits(uint32(raw))
		if math.IsNaN(float64(current)) || math.IsInf(float64(current), 0) || current < 0 || current > 1 {
			return nil, false
		}
		data["motionCurrent"], found = current, true
	}
	if raw, present := record.NativeFields[1]; present {
		if raw > math.MaxUint32 {
			return nil, false
		}
		data["appliedRevision"], found = int32(uint32(raw)^0x80000000), true
	}
	return data, found
}
