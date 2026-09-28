package bap

import (
	"fmt"
	"math"
)

// IncidentSubject is808009b8. Kind1 is a character; other subject domains are
// retained by the decoder but cannot authorize a player-owned sensor event.
type IncidentSubject struct {
	Kind int8
	Key  uint64
}

// SensorIncidentHeader is8080056f. Serial belongs to the reporting client,
// independently of the sensor clock or a server command's identity.
type SensorIncidentHeader struct {
	Serial  uint32
	Subject IncidentSubject
}

// SensorIncidentPlayer is80800d28. Unknown offsets are relative to this child,
// not the enclosing incident. The two u64 values are not assumed to be tickets.
type SensorIncidentPlayer struct {
	CharacterKey         uint64
	Team                 int8
	Unknown10, Unknown18 uint64
	Unknown20            bool
	Unknown21, Unknown22 int8
}

// SensorIncidentContext is the common prefix of80800792 and808008b6.
type SensorIncidentContext struct {
	Header SensorIncidentHeader
	Player SensorIncidentPlayer
	Sensor SensorReference
}

// CinematicIncident is80800792 (native80 bytes,422 wire bits). Unknown48 is
// deliberately not an operation ID: started/ended/retired reports differ even
// for the same cinematic activation. Unknown4C is a native float.
type CinematicIncident struct {
	SensorIncidentContext
	Unknown48 int32
	Unknown4C float32
}

// TriggerIncident is808008b6. The trailing native+48 word's purpose is
// unresolved; it is not used as an ownership token or authority sequence.
type TriggerIncident struct {
	SensorIncidentContext
	Unknown48 uint32
}

func DecodeTriggerIncident(in StoryIncident) (TriggerIncident, error) {
	var x TriggerIncident
	if len(in.Events) != 1 || in.Events[0] != 2665 || len(in.Arguments) != 0 {
		return x, fmt.Errorf("unsupported sensor incident event")
	}
	r := newBubbleReader(in.Payload)
	x.SensorIncidentContext = readSensorIncidentContext(r)
	x.Unknown48 = uint32(r.u(32))
	if err := storyPadding(r, len(in.Payload)); err != nil {
		return x, err
	}
	if x.Sensor.Family != 29 || x.Sensor.Index < 0 {
		return x, fmt.Errorf("invalid trigger incident reference")
	}
	return x, nil
}

const (
	IncidentCinematicStarted uint16 = 2120
	IncidentCinematicEnded   uint16 = 1393
	IncidentCinematicRetired uint16 = 734
)

func readSensorReference(r *bubbleReader) SensorReference {
	return SensorReference{Registry: uint32(r.u(32)), Family: int8(r.u(7)) - 1, Index: int16(uint16(r.u(16)) ^ 0x8000)}
}
func readSensorIncidentContext(r *bubbleReader) SensorIncidentContext {
	var x SensorIncidentContext
	x.Header.Serial = uint32(r.u(32))
	x.Header.Subject = IncidentSubject{int8(r.u(3)) - 1, r.u(64)}
	x.Player = SensorIncidentPlayer{CharacterKey: r.u(64), Team: int8(r.u(6)) - 3, Unknown10: r.u(64), Unknown18: r.u(64), Unknown20: r.bit(), Unknown21: int8(r.u(3)) - 1, Unknown22: int8(r.u(2)) - 1}
	x.Sensor = readSensorReference(r)
	return x
}
func DecodeCinematicIncident(in StoryIncident) (CinematicIncident, error) {
	var x CinematicIncident
	if len(in.Events) != 1 || len(in.Arguments) != 0 {
		return x, fmt.Errorf("cinematic incident requires one event without arguments")
	}
	switch in.Events[0] {
	case IncidentCinematicStarted, IncidentCinematicEnded, IncidentCinematicRetired:
	default:
		return x, fmt.Errorf("not a cinematic incident")
	}
	r := newBubbleReader(in.Payload)
	x.SensorIncidentContext = readSensorIncidentContext(r)
	x.Unknown48 = int32(uint32(r.u(32)) ^ 0x80000000)
	x.Unknown4C = math.Float32frombits(uint32(r.u(32)))
	if err := storyPadding(r, len(in.Payload)); err != nil {
		return x, err
	}
	if x.Sensor.Family != 6 || x.Sensor.Index < 0 || math.IsNaN(float64(x.Unknown4C)) || math.IsInf(float64(x.Unknown4C), 0) {
		return x, fmt.Errorf("invalid cinematic incident state")
	}
	return x, nil
}
func (x SensorIncidentContext) ownedBy(character uint64) bool {
	return x.Header.Subject.Kind == 1 && x.Header.Subject.Key == character && x.Player.CharacterKey == character
}
