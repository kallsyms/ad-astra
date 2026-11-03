package bap

import "fmt"

// PassengerSensorState is family 37 authority 80802213 (root 011efa68).
// The native twelve-byte object is a 31-bit scalar at +00 and a sensor reference
// at +04. The scalar advances on attach/release, independently of the actor's
// passenger cohort. Its consumer meaning remains unresolved.
type PassengerSensorState struct {
	Unknown00 uint32
	// In the installed F2 path, Actor selects the passenger; the component
	// definition supplies its carrier separately.
	Actor SensorReference
	// Immutable fresh sensed state belongs to this mission controller's
	// lifetime, not to a replacement socket. Validated host feedback retires it.
	initialSense *PassengerSensorSense
}

// PassengerSensorSense is the separate native schema8080228d. Its mandatory
// fields use the same scalar/reference layout, not the same ownership as auth.
type PassengerSensorSense struct {
	Unknown00 uint32
	// Actor exports the cached passenger reference, not the authored carrier.
	Actor SensorReference
}

func freshPassengerSense() *PassengerSensorSense {
	return &PassengerSensorSense{Actor: nullSensorReference()}
}

func initialPassengerSensorState() PassengerSensorState {
	return PassengerSensorState{Actor: nullSensorReference(), initialSense: freshPassengerSense()}
}

func (core *selectedAccountCore) preservePassengerSenseLifetime(key StorySensorKey, state missionSensorState) missionSensorState {
	if passenger, ok := state.(PassengerSensorState); ok {
		_, observed := core.Senses[key]
		if observed || core.passengerSenseRetired[key] {
			passenger.initialSense = nil
			return passenger
		}
	}
	return state
}

func (s PassengerSensorState) record(reset bool) (initialSensorRecord, error) {
	return s.recordWithInitialSense(reset, false)
}

func (s PassengerSensorState) recordWithInitialSense(reset, initialize bool) (initialSensorRecord, error) {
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
	w.WriteBit(initialize && s.initialSense != nil)
	if initialize && s.initialSense != nil {
		// Fresh null initialization is independently observed before any
		// passenger C06. Live feedback is never converted to guessed metadata.
		w.WriteBit(false)
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteUint(uint64(s.initialSense.Unknown00), 31)
		if err := s.initialSense.Actor.write(&w); err != nil {
			return initialSensorRecord{}, err
		}
		w.WriteUint(0, 32)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}
