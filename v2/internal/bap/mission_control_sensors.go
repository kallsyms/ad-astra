package bap

import (
	"fmt"
)

// HolderSensorState is8080065c. The reference at native+08 selects the
// target used by ho_ghostlight and Sepiks holders. Native+10 is an optional tagged value;
// the implemented Ghost policy clears it. The sensed8080048a tail is absent.
type HolderSensorState struct {
	Unknown00 bool
	Unknown04 int32
	Filter    SensorReference
}

func (s HolderSensorState) record(reset bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(s.Unknown00)
	w.WriteUint(uint64(uint32(s.Unknown04)^0x80000000), 32)
	if err := s.Filter.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteBit(false)
	w.WriteBit(false)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// TriggerGroupState is8080040e: a source reference and native+08 enum.
// Authored trigger-group names establish routing, not the enum's full meaning.
type TriggerGroupState struct {
	Source    SensorReference
	Unknown08 int8
}

func (s TriggerGroupState) record(reset bool) (initialSensorRecord, error) {
	if s.Unknown08 < -1 || s.Unknown08 > 2 {
		return initialSensorRecord{}, fmt.Errorf("trigger group enum outside native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	if err := s.Source.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteUint(uint64(s.Unknown08+1), 2)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// ObjectFilterState is80800750, a capacity8 vector of tagged predicates.
// ActorFilterPredicate is its8080091d variant, used by the authored Ghost light.
type ObjectFilterState struct{ Predicates []ObjectFilterPredicate }
type ObjectFilterPredicate interface{ writeFilter(*SchemaBitWriter) error }
type ActorFilterPredicate struct {
	Unknown00 int8
	Actor     SensorReference
}
type HashFilterPredicate struct {
	Unknown00 int8
	Hash      uint32
}

func (p ActorFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	if p.Unknown00 < -1 || p.Unknown00 > 2 {
		return fmt.Errorf("object filter enum outside native bounds")
	}
	w.WriteUint(0x8080091d, 32)
	w.WriteUint(uint64(p.Unknown00+1), 2)
	return p.Actor.write(w)
}
func (p HashFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	if p.Unknown00 < -1 || p.Unknown00 > 2 {
		return fmt.Errorf("object filter enum outside native bounds")
	}
	w.WriteUint(0x80800952, 32)
	w.WriteUint(uint64(p.Unknown00+1), 2)
	w.WriteUint(uint64(p.Hash), 32)
	return nil
}
func (s ObjectFilterState) record(reset bool) (initialSensorRecord, error) {
	if len(s.Predicates) > 8 {
		return initialSensorRecord{}, fmt.Errorf("object filter capacity")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Predicates)), 4)
	for _, predicate := range s.Predicates {
		w.WriteBit(predicate != nil)
		if predicate != nil {
			if err := predicate.writeFilter(&w); err != nil {
				return initialSensorRecord{}, err
			}
		}
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// HardWipeState is808004a4. Its embedded80800ab3 timer is the same native
// timer used by80800725, without the latter's native+1c/+20 extension.
type HardWipeState struct {
	Unknown00, Unknown01 bool
	Unknown02            int8
	Timer                ActivityTimerState
}

func (s HardWipeState) record(reset bool) (initialSensorRecord, error) {
	if s.Unknown02 < -1 || s.Unknown02 > 2 {
		return initialSensorRecord{}, fmt.Errorf("hard wipe enum outside native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(s.Unknown00)
	w.WriteBit(s.Unknown01)
	w.WriteUint(uint64(s.Unknown02+1), 2)
	s.Timer.writeCore(&w)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}
