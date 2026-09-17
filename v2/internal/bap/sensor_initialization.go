package bap

import "fmt"

// SensorInitialDefinition is content metadata, not a mission script. In
// particular an authored name does not imply that an encounter is active.
type SensorInitialDefinition struct {
	Key         string  `json:"key"`
	Variant     int     `json:"variant"`
	Index       int     `json:"index"`
	Name        string  `json:"name"`
	Global      bool    `json:"global_placement"`
	AuthSchema  *string `json:"auth_schema"`
	SenseSchema *string `json:"sense_schema"`
}

type ActorInitialState struct {
	Generation uint32 `json:"generation"`
	Enabled    bool   `json:"enabled"`
}

type PerformanceInitialState struct {
	Task       uint32 `json:"task"`
	State      uint32 `json:"state"`
	Generation int32  `json:"generation"`
}

type ObjectInitialState struct {
	Generation int32 `json:"generation"`
	Enabled    bool  `json:"enabled"`
}

type TriggerInitialState struct {
	Enabled bool `json:"enabled"`
	// Time-like signed field; zero matches the observed enabled triggers.
	// Its behavior for nonzero values has not been established.
	ActivationTick int32 `json:"activation_tick"`
}

// These are explicit activity defaults. Mission scripts must instead supply
// their current instance values when activating or restoring encounters.
type SensorInitialState struct {
	Actor       *ActorInitialState       `json:"actor,omitempty"`
	Performance *PerformanceInitialState `json:"performance,omitempty"`
	Object      *ObjectInitialState      `json:"object,omitempty"`
	Trigger     *TriggerInitialState     `json:"trigger,omitempty"`
}

// encodeSensorInitial requests the client's schema constructor, followed by
// only the fields the server owns. Never synthesize a zero-filled wire body:
// biased enums, null references and arrays have their own encodings. The final
// false bit leaves world-host observations alone instead of replaying senses.
func encodeSensorInitial(def SensorInitialDefinition, state SensorInitialState) ([]byte, int, error) {
	var w SchemaBitWriter
	annotations := 0
	if state.Actor != nil {
		annotations++
	}
	if state.Performance != nil {
		annotations++
	}
	if state.Object != nil {
		annotations++
	}
	if state.Trigger != nil {
		annotations++
	}
	if annotations > 1 || annotations != 0 && def.AuthSchema == nil {
		return nil, 0, fmt.Errorf("conflicting initialization for %s", def.Name)
	}
	if def.AuthSchema != nil {
		w.WriteBit(true) // reset through 001dbcbc -> 002785e4
		w.WriteBit(annotations != 0)
		switch {
		case state.Actor != nil:
			if *def.AuthSchema != "80800868" || state.Actor.Generation > 0x7fffffff {
				return nil, 0, fmt.Errorf("invalid actor initialization for %s", def.Name)
			}
			// 80800868 fields 0..3; leave optional fields 4..7 at their
			// constructor defaults. The activation serial and enabled bit
			// are sufficient to instantiate the authored actor in the Tower.
			w.WriteBit(true)
			w.WriteUint(uint64(state.Actor.Generation), 31)
			w.WriteUint(1, 2) // field 1 enum: observed value 0, biased by one
			w.WriteUint(1, 3) // field 2 enum: observed value 0, biased by one
			w.WriteBit(state.Actor.Enabled)
			w.WriteUint(0, 4)
		case state.Performance != nil:
			if *def.AuthSchema != "80800556" {
				return nil, 0, fmt.Errorf("invalid performance schema for %s", def.Name)
			}
			w.WriteBit(true) // field 0: 80800538 task, state and serial
			w.WriteUint(uint64(state.Performance.Task), 32)
			w.WriteUint(uint64(state.Performance.State), 32)
			w.WriteUint(uint64(uint32(state.Performance.Generation)^0x80000000), 32)
			w.WriteBit(true) // field 1: empty argument vector
			w.WriteUint(0, 3)
		case state.Object != nil:
			if *def.AuthSchema != "808007d9" {
				return nil, 0, fmt.Errorf("invalid object schema for %s", def.Name)
			}
			w.WriteUint(uint64(uint32(state.Object.Generation)^0x80000000), 32)
			w.WriteBit(state.Object.Enabled)
			w.WriteUint(EmptyDefinitionHash, 32) // no source resource
			w.WriteUint(0, 7)
			w.WriteUint(0x7fff, 16)
			w.WriteUint(0, 2) // no transform overrides
		case state.Trigger != nil:
			if *def.AuthSchema != "80800463" {
				return nil, 0, fmt.Errorf("invalid trigger schema for %s", def.Name)
			}
			w.WriteBit(state.Trigger.Enabled)
			w.WriteUint(uint64(uint32(state.Trigger.ActivationTick)^0x80000000), 32)
		}
	}
	if def.SenseSchema != nil {
		w.WriteBit(false)
	}
	if w.BitLen() == 0 {
		return nil, 0, fmt.Errorf("%s is not a network sensor", def.Name)
	}
	return w.Bytes(), w.BitLen(), nil
}
