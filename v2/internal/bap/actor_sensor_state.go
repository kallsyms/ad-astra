package bap

import (
	"fmt"
	"math"
)

// ActorSensorState is authority80800868. Commands and route/passenger counters
// belong to one actor generation; updating a route must not respawn the actor.
// Unknown04/05 are separate native enums, not readiness or completion flags.
type ActorSensorState struct {
	// Generation identifies the fixed-actor allocation lifetime. The qualified
	// Shank Restart transition 1 to 2 replaced the actor with Enabled held true;
	// replacement does not establish death.
	// Evidence: progress_logs/2026-10-26-visual-semantics/actors/f2-generation-restart.md.
	Generation           *uint32
	Unknown04, Unknown05 int8
	// Enabled permits authored fixed-actor allocation. It is not a general
	// despawn or visibility command: false at unchanged Generation retained the
	// actor and visible attacks in the qualified Shank fixture (native 00256e30).
	// Evidence: progress_logs/2026-10-26-visual-semantics/actors/f2-enabled-single.md.
	Enabled    bool
	Route      *ActorRouteState
	Commands   *ActorCommandChanges
	Passengers *ActorPassengerState
}

type ActorRouteState struct {
	Unknown00            uint32 // Native route+00; not the sensed path-progress counter.
	Unknown04, Unknown05 uint8
	Unknown08            []uint32
	Reference            SensorReference
	// ParameterIndex selects a referenced float for conditional transform
	// initialization. This authority path queues it only when no actor handle
	// exists at the allocation check; updates retaining an existing actor clear
	// that pending input
	// (00257034..0025712c). -1 also leaves no pending parameter. Native route+2c.
	// Authored bounds and visible effects require a qualified recipient.
	ParameterIndex int64 `json:"Operation"`
	// Native0025697c writes these names to expression inputs and scalar
	// variables. They are retained configuration, not AI performance arguments.
	Arguments []ActorRouteArgument
}

type ActorRouteArgument struct {
	Name   uint32
	Values [4]float32
}
type ActorPassengerState struct {
	Squads     []SensorReference
	Generation uint32 // Native+44: a different value rearms passenger processing; equality alone retains completion.
}

// ActorCommandChanges is80800512. Nil entries encode absent vector elements,
// distinct from an empty command selected by type38. Native256e30 loads the
// six-bit native+04 starting cursor only when the revision changes; an equal
// revision refresh does not restart command execution.
type ActorCommandChanges struct {
	Revision uint32
	// StartingCursor is an initial sequence position. Native initializes a
	// command only below the active Entries count; at/past-end has no current
	// command. The six-bit values 32..63 do not add command slots.
	StartingCursor uint8
	Entries        []*ActorCommand
	// Native storage has 32 slots even when Entries exposes a shorter active
	// vector. Omission after a later grow preserves those inactive slots too.
	// They are retained by the server, not serialized past the active count.
	inactiveEntries []*ActorCommand
}

// ActorCommand contains native type38's independently selected key/value.
// The key variants below retain their schema IDs where command intent is still
// unresolved. The native registry is selected by00e45744→00289f30/00289ec4.
type ActorCommand struct {
	Key   ActorCommandKey
	Value ActorCommandValue
}
type ActorCommandKey interface{ actorCommandKey(*SchemaBitWriter) error }
type ActorCommandValue interface{ actorCommandValue(*SchemaBitWriter) error }

type ActorReferenceCommand struct {
	Schema    uint32
	Reference SensorReference
	Unknown08 uint8
	Unknown0C bool
}
type ActorHashCommand struct{ Unknown00 uint32 }
type ActorRealCommand struct{ Unknown00 float32 }
type ActorEmptyCommand struct{}
type ActorPairCommand struct{ Unknown00, Unknown01 uint8 }

// ActorToggleCommand adds or removes a named AI input in the actor's retained
// six-entry set. Native002892bc dispatches to0022fd44/0022fe58;00237718 resolves
// these names against the authored80801341 input table before AI evaluation.
type ActorToggleCommand struct {
	NameHash uint32
	Enabled  bool
}

// ActorArgumentCommand writes a named expression input on the actor entity.
// Native00289640 calls001fe454, which resolves the authored writable-name
// index before updating its retained vector. Native getter-only channels are
// separate and cannot be written by naming them here.
type ActorArgumentCommand ActorRouteArgument
type ActorPerformanceCommand struct {
	Unknown00, Unknown04, Unknown08 uint32
	Reference                       SensorReference
	Unknown14, Unknown15            int8
}
type ActorEmptyValue struct{ Schema uint32 }
type ActorQuantizedValue struct{ Code uint16 }

func (c ActorReferenceCommand) actorCommandKey(w *SchemaBitWriter) error {
	selector := uint64(0)
	switch c.Schema {
	case 0x80800547:
	case 0x8080040b:
		selector = 3
	case 0x80800661:
		selector = 8
	default:
		return fmt.Errorf("unsupported actor reference command schema")
	}
	w.WriteUint(selector+1, 4)
	return nil
}
func (ActorHashCommand) actorCommandKey(w *SchemaBitWriter) error     { w.WriteUint(2, 4); return nil }
func (ActorRealCommand) actorCommandKey(w *SchemaBitWriter) error     { w.WriteUint(3, 4); return nil }
func (ActorEmptyCommand) actorCommandKey(w *SchemaBitWriter) error    { w.WriteUint(5, 4); return nil }
func (ActorPairCommand) actorCommandKey(w *SchemaBitWriter) error     { w.WriteUint(6, 4); return nil }
func (ActorToggleCommand) actorCommandKey(w *SchemaBitWriter) error   { w.WriteUint(7, 4); return nil }
func (ActorArgumentCommand) actorCommandKey(w *SchemaBitWriter) error { w.WriteUint(8, 4); return nil }
func (ActorPerformanceCommand) actorCommandKey(w *SchemaBitWriter) error {
	w.WriteUint(10, 4)
	return nil
}
func (v ActorEmptyValue) actorCommandValue(w *SchemaBitWriter) error {
	switch v.Schema {
	case 0x808007b3:
		w.WriteUint(1, 2)
	case 0x80800453:
		w.WriteUint(2, 2)
	default:
		return fmt.Errorf("unsupported empty actor command value")
	}
	return nil
}
func (v ActorQuantizedValue) actorCommandValue(w *SchemaBitWriter) error {
	if v.Code > 2047 {
		return fmt.Errorf("actor quantized value exceeds11bits")
	}
	w.WriteUint(3, 2)
	return nil
}
func writeActorReals(w *SchemaBitWriter, values []float32) error {
	for _, v := range values {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return fmt.Errorf("nonfinite actor command value")
		}
		w.WriteUint(uint64(math.Float32bits(v)), 32)
	}
	return nil
}
func (c ActorCommand) write(w *SchemaBitWriter) error {
	if c.Key == nil || c.Value == nil {
		return fmt.Errorf("actor command requires key and value")
	}
	if err := c.Key.actorCommandKey(w); err != nil {
		return err
	}
	if err := c.Value.actorCommandValue(w); err != nil {
		return err
	}
	switch k := c.Key.(type) {
	case ActorReferenceCommand:
		if err := k.Reference.write(w); err != nil {
			return err
		}
		w.WriteUint(uint64(k.Unknown08), 8)
		if k.Schema == 0x8080040b {
			w.WriteBit(k.Unknown0C)
		}
	case ActorHashCommand:
		w.WriteUint(uint64(k.Unknown00), 32)
	case ActorRealCommand:
		if err := writeActorReals(w, []float32{k.Unknown00}); err != nil {
			return err
		}
	case ActorEmptyCommand:
	case ActorPairCommand:
		if k.Unknown00 > 31 || k.Unknown01 > 31 {
			return fmt.Errorf("actor pair exceeds5bits")
		}
		w.WriteUint(uint64(k.Unknown00), 5)
		w.WriteUint(uint64(k.Unknown01), 5)
	case ActorToggleCommand:
		w.WriteUint(uint64(k.NameHash), 32)
		w.WriteBit(k.Enabled)
	case ActorArgumentCommand:
		w.WriteUint(uint64(k.Name), 32)
		if err := writeActorReals(w, k.Values[:]); err != nil {
			return err
		}
	case ActorPerformanceCommand:
		if k.Unknown14 < -1 || k.Unknown14 > 6 {
			return fmt.Errorf("actor performance enum outside bounds")
		}
		for _, v := range []uint32{k.Unknown00, k.Unknown04, k.Unknown08} {
			w.WriteUint(uint64(v), 32)
		}
		if err := k.Reference.write(w); err != nil {
			return err
		}
		w.WriteUint(uint64(k.Unknown14+1), 3)
		w.WriteUint(uint64(int(k.Unknown15)+128), 8)
	default:
		return fmt.Errorf("unsupported actor command key")
	}
	if v, ok := c.Value.(ActorQuantizedValue); ok {
		w.WriteUint(uint64(v.Code), 11)
	}
	return nil
}
func (s ActorSensorState) record(reset bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	if err := s.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteBit(false) // Sensed state belongs to the client.
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

func (s ActorSensorState) write(w *SchemaBitWriter) error {
	if s.Unknown04 < -1 || s.Unknown04 > 2 || s.Unknown05 < -1 || s.Unknown05 > 6 {
		return fmt.Errorf("actor enum outside bounds")
	}
	w.WriteBit(s.Generation != nil)
	if s.Generation != nil {
		if *s.Generation > 0x7fffffff {
			return fmt.Errorf("actor generation overflow")
		}
		w.WriteUint(uint64(*s.Generation), 31)
	}
	w.WriteUint(uint64(s.Unknown04+1), 2)
	w.WriteUint(uint64(s.Unknown05+1), 3)
	w.WriteBit(s.Enabled)
	w.WriteBit(false) // optional native+08 transform is not changed by these commands
	w.WriteBit(s.Route != nil)
	if r := s.Route; r != nil {
		if r.Unknown00 > 0x7fffffff || r.Unknown04 > 31 || r.Unknown05 > 31 || len(r.Unknown08) > 6 || len(r.Arguments) > 4 || r.ParameterIndex < -1 || r.ParameterIndex > 0xfffffffe {
			return fmt.Errorf("actor route outside bounds")
		}
		w.WriteUint(uint64(r.Unknown00), 31)
		w.WriteUint(uint64(r.Unknown04), 5)
		w.WriteUint(uint64(r.Unknown05), 5)
		w.WriteUint(uint64(len(r.Unknown08)), 3)
		for _, v := range r.Unknown08 {
			w.WriteUint(uint64(v), 32)
		}
		if err := r.Reference.write(w); err != nil {
			return err
		}
		w.WriteUint(uint64(r.ParameterIndex+1), 32)
		w.WriteUint(uint64(len(r.Arguments)), 3)
		for _, a := range r.Arguments {
			w.WriteUint(uint64(a.Name), 32)
			if err := writeActorReals(w, a.Values[:]); err != nil {
				return err
			}
		}
	}
	w.WriteBit(s.Commands != nil)
	if c := s.Commands; c != nil {
		if c.Revision > 0x7fffffff || c.StartingCursor > 63 || len(c.Entries) > 32 {
			return fmt.Errorf("actor command changes outside bounds")
		}
		w.WriteUint(uint64(c.Revision), 31)
		w.WriteUint(uint64(c.StartingCursor), 6)
		w.WriteUint(uint64(len(c.Entries)), 6)
		for _, entry := range c.Entries {
			w.WriteBit(entry != nil)
			if entry != nil {
				if err := entry.write(w); err != nil {
					return err
				}
			}
		}
	}
	w.WriteBit(s.Passengers != nil)
	if p := s.Passengers; p != nil {
		if len(p.Squads) > 8 || p.Generation > 0x7fffffff {
			return fmt.Errorf("actor passengers outside bounds")
		}
		w.WriteUint(uint64(len(p.Squads)), 4)
		for _, ref := range p.Squads {
			if err := ref.write(w); err != nil {
				return err
			}
		}
		w.WriteUint(uint64(p.Generation), 31)
	}
	return nil
}
