package bap

import "fmt"

// SensorInitialDefinition is content metadata, not a mission script. In
// particular an authored name does not imply that an encounter is active.
type SensorInitialDefinition struct {
	ResourceGroups []uint8 `json:"resource_groups,omitempty"`
	Key            string  `json:"key"`
	Variant        int     `json:"variant"`
	Index          int     `json:"index"`
	Name           string  `json:"name"`
	Global         bool    `json:"global_placement"`
	AuthSchema     *string `json:"auth_schema"`
	SenseSchema    *string `json:"sense_schema"`
	ObjectToken    *string `json:"object_token,omitempty"` // Authored family4 descriptor token, used by hash-filter predicates.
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
	Generation int32                   `json:"generation"`
	Enabled    bool                    `json:"enabled"`
	Source     *StorySensorKey         `json:"source,omitempty"`
	Arguments  []ObjectInitialArgument `json:"arguments,omitempty"`
}

type TriggerInitialState struct {
	Enabled bool `json:"enabled"`
	// Time-like signed field; zero matches the observed enabled triggers.
	// Its behavior for nonzero values has not been established.
	ActivationTick int32 `json:"activation_tick"`
}

// SquadInitialState restores an authored AI-objective binding and optional
// member demand. It does not reconstruct sensed actors or an activation ID.
type SquadInitialState struct {
	AIObjective StorySensorKey `json:"ai_objective"`
	// Native field3: up to eight signed-short desired member counts. A nil
	// pointer omits the field; a pointer to an empty slice clears its vector.
	DesiredMemberCounts *[]int16 `json:"desired_member_counts,omitempty"`
	// Native field5: changing this value resets local squad state. The broader
	// lifecycle is unresolved, so retain the field number rather than a name.
	Field5 *uint32 `json:"field5,omitempty"`
	// Native optional routing fields: biased signed scalars, six/five bits.
	// Field13 selects an AI-objective policy-row attachment; field12's full
	// behavior remains unresolved. Omission preserves constructor/live state.
	Field12 *int32 `json:"field12,omitempty"`
	Field13 *int32 `json:"field13,omitempty"`
}

// AIObjectiveInitialState describes schema808004fa. The fixed24 scalar entries
// in808040b9 each have a presence bit and a seven-bit wire value. Nil retains
// that entry's constructor/live value; it is not a signed-byte sentinel.
// The entries' mission-specific interpretation and second field remain unnamed.
type AIObjectiveInitialState struct {
	Values [24]*uint8 `json:"values"`
	Field1 uint32     `json:"field1"`
}

// zeroAIObjectiveInitialState publishes the complete present-zero startup
// vector observed in authored encounter initialization, without sensed state.
func zeroAIObjectiveInitialState() *AIObjectiveInitialState {
	state := &AIObjectiveInitialState{}
	for i := range state.Values {
		state.Values[i] = resourcePointer(uint8(0))
	}
	return state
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
	return encodeSensorState(def, state, true)
}

func encodeSensorState(def SensorInitialDefinition, state SensorInitialState, reset bool) ([]byte, int, error) {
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
		w.WriteBit(reset) // reset through 001dbcbc -> 002785e4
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
			arguments := []PerformanceArgument{}
			command := PerformanceSensorState{
				Command:   &PerformanceCommand{Task: state.Performance.Task, State: state.Performance.State, Generation: state.Performance.Generation},
				Arguments: &arguments,
			}
			if err := command.write(&w); err != nil {
				return nil, 0, err
			}
		case state.Object != nil:
			if *def.AuthSchema != "808007d9" {
				return nil, 0, fmt.Errorf("invalid object schema for %s", def.Name)
			}
			w.WriteUint(uint64(uint32(state.Object.Generation)^0x80000000), 32)
			w.WriteBit(state.Object.Enabled)
			if err := writeObjectInitialArguments(&w, state.Object); err != nil {
				return nil, 0, fmt.Errorf("invalid object initialization for %s: %w", def.Name, err)
			}
		case state.Trigger != nil:
			if *def.AuthSchema != "80800463" {
				return nil, 0, fmt.Errorf("invalid trigger schema for %s", def.Name)
			}
			w.WriteBit(state.Trigger.Enabled)
			w.WriteUint(uint64(uint32(state.Trigger.ActivationTick)^0x80000000), 32)
		case state.Squad != nil:
			squad := state.Squad
			ref := squad.AIObjective
			if *def.AuthSchema != "8080071e" || ref.Variant != 3 || ref.Index < 0 || ref.Index > 32767 {
				return nil, 0, fmt.Errorf("invalid squad AI-objective initialization for %s", def.Name)
			}
			if squad.DesiredMemberCounts != nil {
				if len(*squad.DesiredMemberCounts) > 8 {
					return nil, 0, fmt.Errorf("too many squad member counts for %s", def.Name)
				}
				for _, count := range *squad.DesiredMemberCounts {
					if count < 0 {
						return nil, 0, fmt.Errorf("negative squad member count for %s", def.Name)
					}
				}
			}
			if squad.Field5 != nil && *squad.Field5 > 0x7fffffff {
				return nil, 0, fmt.Errorf("invalid squad field5 for %s", def.Name)
			}
			if squad.Field12 != nil && (*squad.Field12 < -1 || *squad.Field12 > 62) {
				return nil, 0, fmt.Errorf("invalid squad field12 for %s", def.Name)
			}
			if squad.Field13 != nil && (*squad.Field13 < -1 || *squad.Field13 > 30) {
				return nil, 0, fmt.Errorf("invalid squad field13 for %s", def.Name)
			}
			w.WriteBit(true) // field0: authored AI-objective reference
			w.WriteUint(uint64(ref.Key), 32)
			w.WriteUint(uint64(ref.Variant+1), 7)
			w.WriteUint(uint64(ref.Index+32768), 16)
			w.WriteUint(0, 2) // optional fields1..2
			w.WriteBit(squad.DesiredMemberCounts != nil)
			if squad.DesiredMemberCounts != nil {
				counts := *squad.DesiredMemberCounts
				w.WriteUint(uint64(len(counts)), 4)
				for _, count := range counts {
					w.WriteUint(uint64(uint16(count)^0x8000), 16)
				}
			}
			w.WriteBit(false) // optional field4
			w.WriteBit(squad.Field5 != nil)
			if squad.Field5 != nil {
				w.WriteUint(uint64(*squad.Field5), 31)
			}
			w.WriteUint(0, 6) // optional fields6..11 retain constructor values
			w.WriteBit(squad.Field12 != nil)
			if squad.Field12 != nil {
				w.WriteUint(uint64(*squad.Field12+1), 6)
			}
			w.WriteBit(squad.Field13 != nil)
			if squad.Field13 != nil {
				w.WriteUint(uint64(*squad.Field13+1), 5)
			}
			w.WriteBit(false) // optional field14
			w.WriteUint(1, 2) // mandatory field15: native decoded0, biased+1
			w.WriteUint(1, 3) // mandatory field16: native decoded0, biased+1
			w.WriteBit(false) // optional field17
		case state.AIObjective != nil:
			if *def.AuthSchema != "808004fa" || state.AIObjective.Field1 > 0x7fffffff {
				return nil, 0, fmt.Errorf("invalid AI-objective initialization for %s", def.Name)
			}
			w.WriteBit(true) // field0: fixed24 optional scalar entries
			for _, value := range state.AIObjective.Values {
				w.WriteBit(value != nil)
				if value != nil {
					if *value > 127 {
						return nil, 0, fmt.Errorf("invalid AI-objective entry for %s", def.Name)
					}
					w.WriteUint(uint64(*value), 7)
				}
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
