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

// SensorIncidentHeader is8080056f, shared by client C12 and server S12.
// Serial belongs to the event producer, independently of the sensor clock.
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
// for the same cinematic activation. Emitter00580640 obtains it through
// 0020fb58 and the separate sampled supplier001da668, not the F6 revision or
// activation word. It does not authorize a command generation. Unknown4C is a
// native float.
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
	x.Header = readIncidentHeader(r)
	x.Player = readIncidentPlayer(r)
	x.Sensor = readSensorReference(r)
	return x
}

func readIncidentHeader(r *bubbleReader) SensorIncidentHeader {
	return SensorIncidentHeader{Serial: uint32(r.u(32)), Subject: IncidentSubject{int8(r.u(3)) - 1, r.u(64)}}
}

func readIncidentPlayer(r *bubbleReader) SensorIncidentPlayer {
	return SensorIncidentPlayer{
		CharacterKey: r.u(64),
		Team:         int8(r.u(6)) - 3,
		Unknown10:    r.u(64),
		Unknown18:    r.u(64),
		Unknown20:    r.bit(),
		Unknown21:    int8(r.u(3)) - 1,
		Unknown22:    int8(r.u(2)) - 1,
	}
}

func (x SensorIncidentHeader) write(w *SchemaBitWriter) error {
	if x.Subject.Kind < -1 || x.Subject.Kind > 6 {
		return fmt.Errorf("incident subject kind exceeds native bounds")
	}
	w.WriteUint(uint64(x.Serial), 32)
	w.WriteUint(uint64(x.Subject.Kind+1), 3)
	w.WriteUint(x.Subject.Key, 64)
	return nil
}

func (x SensorIncidentPlayer) write(w *SchemaBitWriter) error {
	if x.Team < -3 || x.Team > 60 || x.Unknown21 < -1 || x.Unknown21 > 6 || x.Unknown22 < -1 || x.Unknown22 > 2 {
		return fmt.Errorf("incident player enum exceeds native bounds")
	}
	w.WriteUint(x.CharacterKey, 64)
	w.WriteUint(uint64(x.Team+3), 6)
	w.WriteUint(x.Unknown10, 64)
	w.WriteUint(x.Unknown18, 64)
	w.WriteBit(x.Unknown20)
	w.WriteUint(uint64(x.Unknown21+1), 3)
	w.WriteUint(uint64(x.Unknown22+1), 2)
	return nil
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
