package bap

import "fmt"

// SquadSensorState is8080071e authority. Optional fields retain previous state
// when absent. The seed feeds native246540's candidate scorer; it is neither
// an entity identity nor an activation clock. Member demand is independent of
// fixed actors explicitly enabled by their own family2 records.
type SquadSensorState struct {
	// These annotations are server provenance, never native schema fields.
	// They travel with an already earned allocation across supported recovery.
	passengerAllocationEpoch string
	passengerAllocation      *earnedPassengerSquadAllocation
	AIObjective, Unknown08   *SensorReference
	Unknown10                *[]uint32
	// DesiredMemberCounts is quota for each template, not an instantaneous
	// living count. Lowering it alone retained existing actors in the qualified
	// Refinery fixture.
	DesiredMemberCounts *[]int16
	MemberSelection     *SquadMemberSelection
	// Generation identifies the allocation lifetime. A fresh lifetime retired
	// and reallocated the qualified cohort; retirement does not establish death.
	// Evidence: progress_logs/2026-10-26-visual-semantics/actors/f1-controlled-core.md.
	Generation           *uint32
	SpawnSeed, Unknown4C *uint32
	// PlacementSource names another authored squad whose direct points/regions
	// supply candidates. Native 0020e7b8 reads authority+0x50; 00247530 resolves
	// it through 002106c0 before selection. The historical JSON key is retained.
	// Evidence: captures/ps3/analysis/20261009-winter-reinforcement-review/
	// lower01-authored-placement-native.txt.
	PlacementSource                *SensorReference `json:"Unknown50"`
	Unknown58                      *SensorReference
	Unknown60, Unknown64           *uint32
	Unknown68, ObjectiveAttachment *int32
	Unknown70                      *uint32
	Unknown74, Unknown75           int8
	Unknown78                      *uint32
}

// SquadMemberSelection is native808015e1 at squad authority+40. Native
// 0020de90/00247530 use CandidateSet to select one of the three authored
// member arrays. The remaining bytes also update existing actors through
// 0020cff0; their meanings remain unresolved. Zero matches native defaults.
type SquadMemberSelection struct {
	CandidateSet                    int8
	Unknown01, Unknown02, Unknown03 int8
}

func (s SquadMemberSelection) write(w *SchemaBitWriter) error {
	for _, field := range []struct {
		value int8
		width int
	}{{s.CandidateSet, 2}, {s.Unknown01, 2}, {s.Unknown02, 2}, {s.Unknown03, 3}} {
		if field.value < -1 || int(field.value) > (1<<field.width)-2 {
			return fmt.Errorf("squad member selection enum overflow")
		}
		w.WriteUint(uint64(field.value+1), field.width)
	}
	return nil
}

func (s SquadSensorState) record(reset bool) (initialSensorRecord, error) {
	return s.recordWithPassengerInitializer(reset, false)
}

// Only the exact declared generation0 passenger controllers opt into this
// constructor. It initializes receiver identity, never population/consumption.
// Original Exclusion connection20 full cold S05 carries sensed reset/gen0/seq0.
func (s SquadSensorState) recordWithPassengerInitializer(reset, initialize bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	if err := s.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteBit(initialize)
	if initialize {
		if s.Generation == nil || *s.Generation != 0 {
			return initialSensorRecord{}, fmt.Errorf("passenger initializer requires generation0")
		}
		w.WriteBit(false) // Native sensed wrapper flag.
		w.WriteBit(true)  // Reset the new recipient's sensed schema.
		w.WriteBit(true)  // Sensed state present.
		w.WriteBit(true)
		w.WriteUint(0, 31) // Explicit generation0 identity.
		for range 5 {
			w.WriteBit(false)
		} // No live/consumed population scalars.
		w.WriteUint(1, 2)
		w.WriteUint(1, 3) // Native constructor enum defaults.
		w.WriteBit(false)
		w.WriteBit(false)
		w.WriteBit(false)  // Omit consumed-by-template counters.
		w.WriteBit(false)  // Omit native24-value vector.
		w.WriteUint(0, 32) // New recipient's sequence initializer.
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

func (s SquadSensorState) write(w *SchemaBitWriter) error {
	ref := func(v *SensorReference) error {
		w.WriteBit(v != nil)
		if v != nil {
			return v.write(w)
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
			return err
		}
	}
	w.WriteBit(s.Unknown10 != nil)
	if s.Unknown10 != nil {
		if len(*s.Unknown10) > 6 {
			return fmt.Errorf("squad tag vector overflow")
		}
		w.WriteUint(uint64(len(*s.Unknown10)), 3)
		for _, v := range *s.Unknown10 {
			w.WriteUint(uint64(v), 32)
		}
	}
	w.WriteBit(s.DesiredMemberCounts != nil)
	if s.DesiredMemberCounts != nil {
		if len(*s.DesiredMemberCounts) > 8 {
			return fmt.Errorf("squad member vector overflow")
		}
		w.WriteUint(uint64(len(*s.DesiredMemberCounts)), 4)
		for _, v := range *s.DesiredMemberCounts {
			if v < 0 {
				return fmt.Errorf("negative squad member demand")
			}
			w.WriteUint(uint64(uint16(v)^0x8000), 16)
		}
	}
	w.WriteBit(s.MemberSelection != nil)
	if s.MemberSelection != nil {
		if err := s.MemberSelection.write(w); err != nil {
			return err
		}
	}
	for _, v := range []struct {
		p     *uint32
		width int
	}{{s.Generation, 31}, {s.SpawnSeed, 32}, {s.Unknown4C, 32}} {
		if err := scalar(v.p, v.width); err != nil {
			return err
		}
	}
	for _, v := range []*SensorReference{s.PlacementSource, s.Unknown58} {
		if err := ref(v); err != nil {
			return err
		}
	}
	for _, v := range []*uint32{s.Unknown60, s.Unknown64} {
		if err := scalar(v, 31); err != nil {
			return err
		}
	}
	for _, v := range []struct {
		p     *int32
		width int
	}{{s.Unknown68, 6}, {s.ObjectiveAttachment, 5}} {
		w.WriteBit(v.p != nil)
		if v.p != nil {
			if *v.p < -1 || *v.p > int32(1<<v.width)-2 {
				return fmt.Errorf("squad routing enum overflow")
			}
			w.WriteUint(uint64(*v.p+1), v.width)
		}
	}
	if err := scalar(s.Unknown70, 31); err != nil {
		return err
	}
	if s.Unknown74 < -1 || s.Unknown74 > 2 || s.Unknown75 < -1 || s.Unknown75 > 6 {
		return fmt.Errorf("squad state enum overflow")
	}
	w.WriteUint(uint64(s.Unknown74+1), 2)
	w.WriteUint(uint64(s.Unknown75+1), 3)
	if err := scalar(s.Unknown78, 32); err != nil {
		return err
	}
	return nil
}
