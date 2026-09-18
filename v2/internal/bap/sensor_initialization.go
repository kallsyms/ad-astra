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

// SquadInitialState restores an authored AI-objective binding. It does not
// activate the squad or reconstruct its members, arguments or activation ID.
type SquadInitialState struct {
	AIObjective StorySensorKey `json:"ai_objective"`
}

// AIObjectiveInitialState describes schema808004fa's fixed signed-byte vector
// and second field. Their mission-specific interpretation is not yet proven.
type AIObjectiveInitialState struct {
	Values [24]int8 `json:"values"`
	Field1 uint32   `json:"field1"`
}

// These are explicit activity defaults. Mission scripts must instead supply
// their current instance values when activating or restoring encounters.
type SensorInitialState struct {
	Actor       *ActorInitialState       `json:"actor,omitempty"`
	Performance *PerformanceInitialState `json:"performance,omitempty"`
	Object      *ObjectInitialState      `json:"object,omitempty"`
	Trigger     *TriggerInitialState     `json:"trigger,omitempty"`
	Squad       *SquadInitialState       `json:"squad,omitempty"`
	AIObjective *AIObjectiveInitialState `json:"ai_objective,omitempty"`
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
	if state.Squad != nil {
		annotations++
	}
	if state.AIObjective != nil {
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
		case state.Squad != nil:
			ref := state.Squad.AIObjective
			if *def.AuthSchema != "8080071e" || ref.Variant != 3 || ref.Index < 0 || ref.Index > 32767 {
				return nil, 0, fmt.Errorf("invalid squad AI-objective initialization for %s", def.Name)
			}
			w.WriteBit(true) // field0: authored AI-objective reference
			w.WriteUint(uint64(ref.Key), 32)
			w.WriteUint(uint64(ref.Variant+1), 7)
			w.WriteUint(uint64(ref.Index+32768), 16)
			w.WriteUint(0, 14) // optional fields1..14 retain constructor values
			w.WriteUint(1, 2)  // mandatory field15: native decoded0, biased+1
			w.WriteUint(1, 3)  // mandatory field16: native decoded0, biased+1
			w.WriteBit(false)  // optional field17
		case state.AIObjective != nil:
			if *def.AuthSchema != "808004fa" || state.AIObjective.Field1 > 0x7fffffff {
				return nil, 0, fmt.Errorf("invalid AI-objective initialization for %s", def.Name)
			}
			w.WriteBit(true) // field0: fixed24 values, no per-entry presence
			for _, value := range state.AIObjective.Values {
				w.WriteUint(uint64(int(value)+128), 8)
			}
			w.WriteBit(true)
			w.WriteUint(uint64(state.AIObjective.Field1), 31)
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
