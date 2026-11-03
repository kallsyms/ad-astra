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
	// Signed rearm stamp; native evaluates only when its last report clock is lower.
	// True publications stamp the publication clock; units and stamp-only effects remain unverified.
	ActivationTick int32 `json:"activation_tick"`
}

// SquadInitialState restores an authored AI-objective binding and optional
// member demand. It does not reconstruct sensed actors or an activation ID.
type SquadInitialState struct {
	AIObjective StorySensorKey `json:"ai_objective"`
	// Native field3: up to eight signed-short desired member counts. A nil
	// pointer omits the field; a pointer to an empty slice clears its vector.
	DesiredMemberCounts *[]int16 `json:"desired_member_counts,omitempty"`
	// Generation resets local squad state. JSON retains the legacy field label
	// for compatibility with authored startup catalogs.
	Generation *uint32 `json:"field5,omitempty"`
	// Native optional routing fields: biased signed scalars, six/five bits.
	// ObjectiveAttachment selects an AI-objective policy-row attachment; field12's full
	// behavior remains unresolved. Omission preserves constructor/live state.
	Unknown68           *int32 `json:"field12,omitempty"`
	ObjectiveAttachment *int32 `json:"field13,omitempty"`
}

// AIObjectiveInitialState describes schema808004fa. The fixed24 scalar entries
// in808040b9 each have a presence bit and a seven-bit wire value. Nil retains
// that entry's constructor/live value; it is not a signed-byte sentinel.
// Native00198fbc compares each authored policy row revision and resets its
// cached subtask state when it changes. Changing TriggerRevision clears the
// latched trigger mask, which00198d08 fills from the authored trigger list.
// These are reset revisions, not Boolean policy enable flags.
type AIObjectiveInitialState struct {
	PolicyRevisions [24]*uint8 `json:"values"`
	TriggerRevision uint32     `json:"field1"`
}

// zeroAIObjectiveInitialState publishes the complete present-zero startup
// vector observed in authored encounter initialization, without sensed state.
func zeroAIObjectiveInitialState() *AIObjectiveInitialState {
	state := &AIObjectiveInitialState{}
	for i := range state.PolicyRevisions {
		state.PolicyRevisions[i] = resourcePointer(uint8(0))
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
			actor := ActorSensorState{Generation: &state.Actor.Generation, Enabled: state.Actor.Enabled}
			if err := actor.write(&w); err != nil {
				return nil, 0, err
			}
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
			objective := SensorReference{ref.Key, int8(ref.Variant), int16(ref.Index)}
			command := SquadSensorState{AIObjective: &objective, DesiredMemberCounts: squad.DesiredMemberCounts,
				Generation: squad.Generation, Unknown68: squad.Unknown68, ObjectiveAttachment: squad.ObjectiveAttachment}
			if err := command.write(&w); err != nil {
				return nil, 0, err
			}
		case state.AIObjective != nil:
			if *def.AuthSchema != "808004fa" || state.AIObjective.TriggerRevision > 0x7fffffff {
				return nil, 0, fmt.Errorf("invalid AI-objective initialization for %s", def.Name)
			}
			w.WriteBit(true) // field0: fixed24 optional scalar entries
			for _, value := range state.AIObjective.PolicyRevisions {
				w.WriteBit(value != nil)
				if value != nil {
					if *value > 127 {
						return nil, 0, fmt.Errorf("invalid AI-objective entry for %s", def.Name)
					}
					w.WriteUint(uint64(*value), 7)
				}
			}
			w.WriteBit(true)
			w.WriteUint(uint64(state.AIObjective.TriggerRevision), 31)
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
