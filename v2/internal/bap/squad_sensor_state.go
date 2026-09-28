package bap

import "fmt"

// SquadSensorState is8080071e authority. Optional fields retain previous state
// when absent. The seed feeds native246540's candidate scorer; it is neither
// an entity identity nor an activation clock. Member demand is independent of
// fixed actors explicitly enabled by their own family2 records.
type SquadSensorState struct {
	AIObjective, Unknown08           *SensorReference
	Unknown10                        *[]uint32
	DesiredMemberCounts              *[]int16
	Generation, SpawnSeed, Unknown4C *uint32
	Unknown50, Unknown58             *SensorReference
	Unknown60, Unknown64             *uint32
	Unknown68, ObjectiveAttachment   *int32
	Unknown70                        *uint32
	Unknown74, Unknown75             int8
	Unknown78                        *uint32
}

func (s SquadSensorState) record(reset bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	ref := func(v *SensorReference) error {
		w.WriteBit(v != nil)
		if v != nil {
			return v.write(&w)
		}
		return nil
	}
	scalar := func(v *uint32, width int) error {
		w.WriteBit(v != nil)
		if v != nil {
			if width < 32 && *v>>width != 0 {
				return fmt.Errorf("squad scalar overflow")
			}
			w.WriteUint(uint64(*v), width)
		}
		return nil
	}
	for _, v := range []*SensorReference{s.AIObjective, s.Unknown08} {
		if err := ref(v); err != nil {
			return initialSensorRecord{}, err
		}
	}
	w.WriteBit(s.Unknown10 != nil)
	if s.Unknown10 != nil {
		if len(*s.Unknown10) > 6 {
			return initialSensorRecord{}, fmt.Errorf("squad tag vector overflow")
		}
		w.WriteUint(uint64(len(*s.Unknown10)), 3)
		for _, v := range *s.Unknown10 {
			w.WriteUint(uint64(v), 32)
		}
	}
	w.WriteBit(s.DesiredMemberCounts != nil)
	if s.DesiredMemberCounts != nil {
		if len(*s.DesiredMemberCounts) > 8 {
			return initialSensorRecord{}, fmt.Errorf("squad member vector overflow")
		}
		w.WriteUint(uint64(len(*s.DesiredMemberCounts)), 4)
		for _, v := range *s.DesiredMemberCounts {
			if v < 0 {
				return initialSensorRecord{}, fmt.Errorf("negative squad member demand")
			}
			w.WriteUint(uint64(uint16(v)^0x8000), 16)
		}
	}
	w.WriteBit(false) // optional native+40 is not replaced by demand commands
	for _, v := range []struct {
		p     *uint32
		width int
	}{{s.Generation, 31}, {s.SpawnSeed, 32}, {s.Unknown4C, 32}} {
		if err := scalar(v.p, v.width); err != nil {
			return initialSensorRecord{}, err
		}
	}
	for _, v := range []*SensorReference{s.Unknown50, s.Unknown58} {
		if err := ref(v); err != nil {
			return initialSensorRecord{}, err
		}
	}
	for _, v := range []*uint32{s.Unknown60, s.Unknown64} {
		if err := scalar(v, 31); err != nil {
			return initialSensorRecord{}, err
		}
	}
	for _, v := range []struct {
		p     *int32
		width int
	}{{s.Unknown68, 6}, {s.ObjectiveAttachment, 5}} {
		w.WriteBit(v.p != nil)
		if v.p != nil {
			if *v.p < -1 || *v.p > int32(1<<v.width)-2 {
				return initialSensorRecord{}, fmt.Errorf("squad routing enum overflow")
			}
			w.WriteUint(uint64(*v.p+1), v.width)
		}
	}
	if err := scalar(s.Unknown70, 31); err != nil {
		return initialSensorRecord{}, err
	}
	if s.Unknown74 < -1 || s.Unknown74 > 2 || s.Unknown75 < -1 || s.Unknown75 > 6 {
		return initialSensorRecord{}, fmt.Errorf("squad state enum overflow")
	}
	w.WriteUint(uint64(s.Unknown74+1), 2)
	w.WriteUint(uint64(s.Unknown75+1), 3)
	if err := scalar(s.Unknown78, 32); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteBit(false)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}
