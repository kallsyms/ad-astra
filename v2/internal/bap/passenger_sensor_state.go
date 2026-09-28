package bap

import "fmt"

// PassengerSensorState is family 37 authority 80802213 (root 011efa68).
// The native twelve-byte object is a 31-bit scalar at +00 and a sensor reference
// at +04. The scalar advances on attach/release, independently of the actor's
// passenger cohort. Its consumer meaning remains unresolved.
type PassengerSensorState struct {
	Unknown00 uint32
	Actor     SensorReference
}

func (s PassengerSensorState) record(reset bool) (initialSensorRecord, error) {
	if s.Unknown00 > 0x7fffffff {
		return initialSensorRecord{}, fmt.Errorf("passenger serial outside native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteUint(uint64(s.Unknown00), 31)
	if err := s.Actor.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteBit(false) // observation is owned by the live host
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}
