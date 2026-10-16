// Package missionconstraints describes independently witnessed prerequisites for
// offline mission events. A script accepting an event does not establish that a
// client can produce it. This package deliberately has no mission-runtime or
// emulator dependency.
package missionconstraints

import (
	"bytes"
	"encoding/json"
	"math/big"
	"reflect"
)

type Tier string

const (
	Extracted      Tier = "extracted"
	Proven         Tier = "proven"
	Reconstruction Tier = "reconstruction"
	Unknown        Tier = "unknown"
)

type Disposition string

const (
	Allowed    Disposition = "allowed"
	Blocked    Disposition = "blocked"
	Unresolved Disposition = "unknown"
)

// Evidence identifies an existing source or original capture. A source proving
// placement or command delivery must not be promoted into physical passage.
type Evidence struct {
	Path     string   `json:"path"`
	SHA256   string   `json:"sha256"`
	Tier     Tier     `json:"tier"`
	Claim    string   `json:"claim"`
	Limits   string   `json:"limits,omitempty"`
	Supports []string `json:"supports"`
}

// Fact is a state observation, with the observation's own qualification. Runtime
// snapshots may prove command intent; an endpoint fact needs its own witness.
type Fact struct {
	Value    any      `json:"value"`
	Tier     Tier     `json:"tier"`
	Evidence []string `json:"evidence,omitempty"`
}

type State map[string]Fact

type Sensor struct {
	Registry string `json:"registry"`
	Family   int    `json:"family"`
	Index    int    `json:"index"`
	Map      string `json:"map,omitempty"`
	Name     string `json:"name,omitempty"`
}

// Requirement accepts independently qualified state only. Reconstruction and
// unknown facts remain unresolved even when their assumed values match.
// "same" compares two facts (for example report and authority generation),
// keeping current-lifetime identity separate from positive/zero counters.
type Requirement struct {
	Fact      string `json:"fact"`
	Predicate string `json:"predicate"`
	Value     any    `json:"value,omitempty"`
	Other     string `json:"other,omitempty"`
	Why       string `json:"why"`
}

type Action struct {
	ID       string        `json:"id"`
	Kind     string        `json:"kind"`
	Sensor   *Sensor       `json:"sensor,omitempty"`
	Requires []Requirement `json:"requires"`
	Evidence []Evidence    `json:"evidence"`
	Limits   []string      `json:"limits,omitempty"`
}

type Model struct {
	ID         string   `json:"id"`
	Activity   string   `json:"activity"`
	Actions    []Action `json:"actions"`
	Unresolved []string `json:"unresolved"`
}

type Reason struct {
	Fact        string      `json:"fact"`
	Disposition Disposition `json:"disposition"`
	Detail      string      `json:"detail"`
}

type Result struct {
	ActionID    string      `json:"action_id"`
	Disposition Disposition `json:"disposition"`
	Reasons     []Reason    `json:"reasons,omitempty"`
}

func (m Model) Evaluate(actionID string, state State) Result {
	for _, action := range m.Actions {
		if action.ID == actionID {
			result := Evaluate(action, m.QualifyState(state))
			if m.Activity == "*" && result.Disposition == Allowed {
				result.Disposition = Unresolved
				result.Reasons = append(result.Reasons, Reason{Disposition: Unresolved, Detail: "lifecycle template is not bound to a concrete activity source"})
			}
			return result
		}
	}
	return Result{ActionID: actionID, Disposition: Unresolved, Reasons: []Reason{{
		Disposition: Unresolved, Detail: "action has no reviewed client dependency contract",
	}}}
}

func Evaluate(action Action, state State) Result {
	result := Result{ActionID: action.ID, Disposition: Allowed}
	if len(action.Evidence) == 0 || len(action.Requires) == 0 {
		result.Disposition = Unresolved
		result.Reasons = append(result.Reasons, Reason{Disposition: Unresolved, Detail: "action lacks evidence or prerequisites"})
	}
	for _, evidence := range action.Evidence {
		if !qualified(evidence.Tier) {
			result.Disposition = Unresolved
			result.Reasons = append(result.Reasons, Reason{Disposition: Unresolved, Detail: evidence.Claim})
		}
	}
	for _, requirement := range action.Requires {
		disposition, detail := evaluateRequirement(requirement, state)
		if disposition == Allowed {
			continue
		}
		result.Reasons = append(result.Reasons, Reason{Fact: requirement.Fact, Disposition: disposition, Detail: detail})
		// A definite violated prerequisite blocks an event even when another
		// prerequisite is unknown. Unknowns alone never establish deadlock.
		if disposition == Blocked || result.Disposition == Allowed {
			result.Disposition = disposition
		}
	}
	return result
}

func evaluateRequirement(requirement Requirement, state State) (Disposition, string) {
	fact, ok := state[requirement.Fact]
	if !ok || !qualified(fact.Tier) || len(fact.Evidence) == 0 {
		return Unresolved, "missing independently qualified observation: " + requirement.Why
	}
	var matches bool
	switch requirement.Predicate {
	case "equals":
		matches = equal(fact.Value, requirement.Value)
	case "same":
		other, exists := state[requirement.Other]
		if !exists || !qualified(other.Tier) || len(other.Evidence) == 0 {
			return Unresolved, "missing comparison observation " + requirement.Other + ": " + requirement.Why
		}
		matches = equal(fact.Value, other.Value)
	case "positive":
		value, valid := number(fact.Value)
		if !valid {
			return Unresolved, "observation is not a finite number: " + requirement.Fact
		}
		matches = value.Sign() > 0
	case "at-least":
		value, valid := number(fact.Value)
		minimumValue := requirement.Value
		if requirement.Other != "" {
			other, exists := state[requirement.Other]
			if !exists || !qualified(other.Tier) || len(other.Evidence) == 0 {
				return Unresolved, "missing deadline observation " + requirement.Other + ": " + requirement.Why
			}
			minimumValue = other.Value
		}
		minimum, validMinimum := number(minimumValue)
		if !valid || !validMinimum {
			return Unresolved, "comparison is not finite numeric data: " + requirement.Fact
		}
		matches = value.Cmp(minimum) >= 0
	default:
		return Unresolved, "unsupported prerequisite predicate: " + requirement.Predicate
	}
	if !matches {
		return Blocked, requirement.Why
	}
	return Allowed, ""
}

func qualified(tier Tier) bool { return tier == Extracted || tier == Proven }

func equal(left, right any) bool {
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	if leftErr != nil || rightErr != nil {
		return false
	}
	// Preserve integers above 2^53: actor/lifetime identities are not floats.
	var normalizedLeft, normalizedRight any
	leftDecoder := json.NewDecoder(bytes.NewReader(leftJSON))
	rightDecoder := json.NewDecoder(bytes.NewReader(rightJSON))
	leftDecoder.UseNumber()
	rightDecoder.UseNumber()
	if leftDecoder.Decode(&normalizedLeft) != nil || rightDecoder.Decode(&normalizedRight) != nil {
		return false
	}
	leftNumber, leftNumeric := normalizedLeft.(json.Number)
	rightNumber, rightNumeric := normalizedRight.(json.Number)
	if leftNumeric && rightNumeric {
		leftRational, leftOK := new(big.Rat).SetString(string(leftNumber))
		rightRational, rightOK := new(big.Rat).SetString(string(rightNumber))
		return leftOK && rightOK && leftRational.Cmp(rightRational) == 0
	}
	return reflect.DeepEqual(normalizedLeft, normalizedRight)
}

func number(value any) (*big.Rat, bool) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, false
	}
	var result any
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	if decoder.Decode(&result) != nil {
		return nil, false
	}
	numeric, ok := result.(json.Number)
	if !ok {
		return nil, false
	}
	return new(big.Rat).SetString(string(numeric))
}
