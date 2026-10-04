package bap

import "fmt"

// SequenceSensorState is family5/schema808029a1. Native00c8e164 applies a
// changed Marker;255 stops it.00c8d988 computes playback age from StartTick
// using the owning activity's tick interval. Refresh must retain both values.
// Native playback mode2 bypasses expiry, not elapsed-time advancement; these
// activation ticks are separate from checkpoint ticks and mission wall time.
const SequenceStoppedMarker uint8 = 255

type SequenceSensorState struct {
	StartTick int32
	Marker    uint8
	Arguments []uint32
	Source    SensorReference
}

func (s SequenceSensorState) record(reset bool) (initialSensorRecord, error) {
	if len(s.Arguments) > 3 {
		return initialSensorRecord{}, fmt.Errorf("sequence has more than three arguments")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(s.StartTick)^0x80000000), 32)
	w.WriteUint(uint64(s.Marker), 8)
	w.WriteUint(uint64(len(s.Arguments)), 2)
	for _, arg := range s.Arguments {
		w.WriteUint(uint64(arg), 32)
	}
	if err := s.Source.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// PerformanceCommand is80800538, the task/state/generation value at native+00
// of80800556. Task and State identify authored performance graph nodes; the
// generation belongs to this sensor's current mission instance.
type PerformanceCommand struct {
	Task       uint32
	State      uint32
	Generation int32
}

// PerformanceArgument is808003a1: a fixed pair of definition hashes. Its
// descriptor011772ec gives capacity2 and stride4, nested in8080432e's counted
// vector of at most four pairs. The precise role of each hash remains unknown.
type PerformanceArgument struct {
	Unknown00 uint32
	Unknown04 uint32
}

// PerformanceSensorState is family40/schema80800556. Absent fields retain
// existing state; an explicit empty Arguments vector clears it. Lighting and
// animation updates commonly change arguments without restarting the task.
// Guardian captures append argument pairs while retaining earlier pairs.
// These are server-published commands, not client completion callbacks or a
// recovered duration table; neither hash in PerformanceArgument has a proven role.
type PerformanceSensorState struct {
	Command   *PerformanceCommand
	Arguments *[]PerformanceArgument
}

func (s PerformanceSensorState) write(w *SchemaBitWriter) error {
	if s.Arguments != nil && len(*s.Arguments) > 4 {
		return fmt.Errorf("performance has more than four arguments")
	}
	w.WriteBit(s.Command != nil)
	if c := s.Command; c != nil {
		w.WriteUint(uint64(c.Task), 32)
		w.WriteUint(uint64(c.State), 32)
		w.WriteUint(uint64(uint32(c.Generation)^0x80000000), 32)
	}
	w.WriteBit(s.Arguments != nil)
	if s.Arguments != nil {
		w.WriteUint(uint64(len(*s.Arguments)), 3)
		for _, arg := range *s.Arguments {
			w.WriteUint(uint64(arg.Unknown00), 32)
			w.WriteUint(uint64(arg.Unknown04), 32)
		}
	}
	return nil
}

func (s PerformanceSensorState) record(reset bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	if err := s.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

func (s ObjectInitialState) record(reset bool) (initialSensorRecord, error) {
	auth, sense := "808007d9", "80800387"
	data, bits, err := encodeSensorState(SensorInitialDefinition{AuthSchema: &auth, SenseSchema: &sense}, SensorInitialState{Object: &s}, reset)
	return initialSensorRecord{data, bits}, err
}
func (s TriggerInitialState) record(reset bool) (initialSensorRecord, error) {
	auth := "80800463"
	data, bits, err := encodeSensorState(SensorInitialDefinition{AuthSchema: &auth}, SensorInitialState{Trigger: &s}, reset)
	return initialSensorRecord{data, bits}, err
}
