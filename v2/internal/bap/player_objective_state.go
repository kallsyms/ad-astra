package bap

import (
	"fmt"
	"math"
)

// PlayerObjectiveState encodes owned presentation and progress fields of 80802a1b.
// Other optional fields are absent, preserving the authored/native state. Phase
// values 1 and 2 remain raw numbers; 3 presents the supplied waypoint list.
// The distinct native meanings of 1 and 2 are unqualified; retain numbers.
type PlayerObjectiveState struct {
	Phase     int8
	OmitPhase bool
	Completed *int32 // native +30, current objective progress
	Required  *int32 // native +34, authored objective target
	// Native003a72a4 resolves this source for live objective progress. Type4
	// queries the object's progress interface; null uses Completed/Required.
	ProgressSource *SensorReference `json:"Unknown38"`
	Unknown04      *SensorReference
	Waypoints      *[10]ObjectiveWaypoint
	Unknown0C      *int32
	Timer          *ActivityTimerState // native +10, core 80800ab3 only
	// Native003a6e38/003a72a4 consume +2c as a timer presentation request,
	// independently of Timer.Running. Phase and owning-scene gates still apply.
	// Retain the legacy JSON key for previously serialized objective states.
	ShowTimer  *bool                `json:"Unknown2C"`
	PlayerMask *ObjectivePlayerMask `json:"Unknown2C0"` // native +2c0; reserved GROUP bits
	// Native widget +184 consumes this independent integer HUD value.
	// The Category1 Moon Warsat HUD uses it as a tier-row selector; other
	// category consumers remain unqualified.
	ObjectiveCount *int32 `json:"Unknown2C4"` // native +2c4; preserve legacy JSON
	Unknown2C8     *float32
	Unknown2CC     *uint64
	Unknown2D4     *SensorReference
	Unknown2DC     *float32
	Unknown2E0     *uint32
}

// ObjectiveWaypoint is 8080293c, the fixed ten-entry 80804fa3 child.
// Native 00811390 selects marker styles from Kind. The verified 3/9 glyph
// contrast is scoped to the Restoration opening HUD, not a universal area type.
// Native 003a6ca8 replaces each effective Source from parent Unknown04 before
// registration; the child wire field remains part of the native layout.
type ObjectiveWaypoint struct {
	Kind, Unknown01 int8
	Source          SensorReference
	MapBubble       int32
	Position        [3]float32
	Target          SensorReference
}

func emptyObjectiveWaypoints() [10]ObjectiveWaypoint {
	var out [10]ObjectiveWaypoint
	for i := range out {
		out[i] = ObjectiveWaypoint{MapBubble: -1, Source: nullSensorReference(), Target: nullSensorReference()}
	}
	return out
}
func objectiveWaypoints(active ...ObjectiveWaypoint) *[10]ObjectiveWaypoint {
	points := emptyObjectiveWaypoints()
	copy(points[:], active)
	return &points
}

func (s PlayerObjectiveState) record(reset bool) (initialSensorRecord, error) {
	if s.Phase < -1 || s.Phase > 6 {
		return initialSensorRecord{}, fmt.Errorf("objective phase outside native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(!s.OmitPhase)
	if !s.OmitPhase {
		w.WriteUint(uint64(s.Phase+1), 3)
	}
	w.WriteBit(s.Unknown04 != nil)
	if s.Unknown04 != nil {
		if err := s.Unknown04.write(&w); err != nil {
			return initialSensorRecord{}, err
		}
	}
	w.WriteBit(s.Unknown0C != nil)
	if s.Unknown0C != nil {
		w.WriteUint(uint64(uint32(*s.Unknown0C)^0x80000000), 32)
	}
	w.WriteBit(s.Timer != nil)
	if s.Timer != nil {
		s.Timer.writeCore(&w)
	}
	w.WriteBit(s.ShowTimer != nil)
	if s.ShowTimer != nil {
		w.WriteBit(*s.ShowTimer)
	}
	for _, value := range []*int32{s.Completed, s.Required} {
		w.WriteBit(value != nil)
		if value != nil {
			w.WriteUint(uint64(uint32(*value)^0x80000000), 32)
		}
	}
	w.WriteBit(s.ProgressSource != nil)
	if s.ProgressSource != nil {
		if err := s.ProgressSource.write(&w); err != nil {
			return initialSensorRecord{}, err
		}
	}
	w.WriteBit(s.Waypoints != nil)
	if s.Waypoints != nil {
		for _, p := range s.Waypoints {
			if p.Kind < -1 || p.Kind > 30 || p.Unknown01 < -1 || p.Unknown01 > 6 {
				return initialSensorRecord{}, fmt.Errorf("objective waypoint enum outside native bounds")
			}
			w.WriteUint(uint64(p.Kind+1), 5)
			w.WriteUint(uint64(p.Unknown01+1), 3)
			if err := p.Source.write(&w); err != nil {
				return initialSensorRecord{}, err
			}
			w.WriteUint(uint64(uint32(p.MapBubble)^0x80000000), 32)
			for _, v := range p.Position {
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					return initialSensorRecord{}, fmt.Errorf("non-finite objective waypoint")
				}
				w.WriteUint(uint64(math.Float32bits(v)), 32)
			}
			if err := p.Target.write(&w); err != nil {
				return initialSensorRecord{}, err
			}
		}
	}
	w.WriteBit(s.PlayerMask != nil)
	if s.PlayerMask != nil {
		w.WriteUint(uint64(uint32(*s.PlayerMask)^0x80000000), 32)
	}
	w.WriteBit(s.ObjectiveCount != nil)
	if s.ObjectiveCount != nil {
		w.WriteUint(uint64(uint32(*s.ObjectiveCount)^0x80000000), 32)
	}
	w.WriteBit(s.Unknown2C8 != nil)
	if s.Unknown2C8 != nil {
		w.WriteUint(uint64(math.Float32bits(*s.Unknown2C8)), 32)
	}
	w.WriteBit(s.Unknown2CC != nil)
	if s.Unknown2CC != nil {
		w.WriteUint(*s.Unknown2CC, 64)
	}
	w.WriteBit(s.Unknown2D4 != nil)
	if s.Unknown2D4 != nil {
		if err := s.Unknown2D4.write(&w); err != nil {
			return initialSensorRecord{}, err
		}
	}
	w.WriteBit(s.Unknown2DC != nil)
	if s.Unknown2DC != nil {
		w.WriteUint(uint64(math.Float32bits(*s.Unknown2DC)), 32)
	}
	w.WriteBit(s.Unknown2E0 != nil)
	if s.Unknown2E0 != nil {
		w.WriteUint(uint64(*s.Unknown2E0), 32)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// initialPlayerObjectiveState explicitly initializes every optional native field.
// A checkpoint must clear a previous marker, timer, counters and references;
// a normal sparse objective command instead preserves omitted fields.
func initialPlayerObjectiveState() PlayerObjectiveState {
	return PlayerObjectiveState{
		Waypoints:      objectiveWaypoints(),
		Unknown04:      resourcePointer(nullSensorReference()),
		Unknown0C:      resourcePointer(int32(0)),
		Timer:          resourcePointer(inactiveActivityTimer()),
		ShowTimer:      resourcePointer(false),
		Completed:      resourcePointer(int32(0)),
		Required:       resourcePointer(int32(0)),
		ProgressSource: resourcePointer(nullSensorReference()),
		PlayerMask:     resourcePointer(ObjectivePlayerMask(0)),
		ObjectiveCount: resourcePointer(int32(0)),
		Unknown2C8:     resourcePointer(float32(0)),
		Unknown2CC:     resourcePointer(uint64(0)),
		Unknown2D4:     resourcePointer(nullSensorReference()),
		Unknown2DC:     resourcePointer(float32(0)),
		Unknown2E0:     resourcePointer(uint32(EmptyDefinitionHash)),
	}
}
