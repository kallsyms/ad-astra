package bap

import "math"

// GhostLinkState is family63 authority808030cc. Native00c83780→00c84020
// applies a newer signed revision by resetting physical scan progress; Enabled
// arms the interaction only while that progress is below the authored duration.
// Repeating an enabled completed revision does not restart the scan.
type GhostLinkState struct {
	RestartRevision int32
	Enabled         bool
}

func (state GhostLinkState) record(reset bool) (initialSensorRecord, error) {
	var writer SchemaBitWriter
	writer.WriteBit(reset)
	writer.WriteBit(true)
	writer.WriteUint(uint64(uint32(state.RestartRevision)^0x80000000), 32)
	writer.WriteBit(state.Enabled)
	writer.WriteBit(false) // The client owns the separate sensed scan progress.
	return initialSensorRecord{writer.Bytes(), writer.BitLen()}, nil
}

// GhostLinkSense is8080315e. Native00c838d4→00c84124 reports physical
// scanning, progress/duration and the acknowledged restart revision. Completion
// clears Scanning; the last progress can exceed1 because the tick is unclamped.
type GhostLinkSense struct {
	Scanning           bool
	NormalizedProgress float32
	RestartRevision    int32
}

func ghostLinkSense(record StorySenseRecord) (GhostLinkSense, bool) {
	if record.Sensor.Variant != 63 {
		return GhostLinkSense{}, false
	}
	for field := range 3 {
		value, present := record.NativeFields[field]
		if !present || value > math.MaxUint32 || field == 0 && value > 1 {
			return GhostLinkSense{}, false
		}
	}
	progress := math.Float32frombits(uint32(record.NativeFields[1]))
	if math.IsNaN(float64(progress)) || math.IsInf(float64(progress), 0) || progress < 0 {
		return GhostLinkSense{}, false
	}
	return GhostLinkSense{
		Scanning:           record.NativeFields[0] != 0,
		NormalizedProgress: progress,
		RestartRevision:    int32(uint32(record.NativeFields[2]) ^ 0x80000000),
	}, true
}
