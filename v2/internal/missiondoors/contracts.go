// Package missiondoors checks explicitly assumed progression barriers. It is
// separate from missionconstraints: a hypothetical door endpoint never gains
// the extracted or proven evidence tier used by that package.
package missiondoors

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const Assumption = "assumed_progression_barrier"

type Source struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Claim  string `json:"claim"`
	Limits string `json:"limits,omitempty"`
}

type Catalog struct {
	FormatVersion int        `json:"format_version"`
	Activities    []Activity `json:"activities"`
	Limits        []string   `json:"limits"`
}

type Activity struct {
	Kind         string   `json:"kind"`
	ReviewStatus string   `json:"review_status"`
	Gates        []Gate   `json:"gates"`
	Sources      []Source `json:"sources"`
	Limits       []string `json:"limits"`
}

type Geometry struct {
	DeviceGroup      string `json:"device_group,omitempty"`
	PhysicalTemplate string `json:"physical_template,omitempty"`
	PlacementTable   string `json:"placement_table,omitempty"`
	PlacementRow     int    `json:"placement_row,omitempty"`
}

type Gate struct {
	ID               string         `json:"id"`
	ControllerKeys   []string       `json:"controller_keys"`
	InitialState     string         `json:"initial_state"`
	ResetPolicy      string         `json:"reset_policy,omitempty"`
	ResetScenes      []string       `json:"reset_scenes,omitempty"`
	ResetWhenState   map[string]any `json:"reset_when_state,omitempty"`
	ResetConditions  []Condition    `json:"reset_conditions,omitempty"`
	Commands         []CommandRule  `json:"commands"`
	StateRules       []StateRule    `json:"state_rules,omitempty"`
	FarSideEvents    []EventRule    `json:"far_side_events"`
	Geometry         *Geometry      `json:"geometry,omitempty"`
	GeometryArtifact string         `json:"geometry_artifact,omitempty"`
	Sources          []Source       `json:"sources"`
	Limits           []string       `json:"limits"`
}

type Condition struct {
	Path  string `json:"path"`
	Op    string `json:"op"`
	Value any    `json:"value,omitempty"`
}

type StateRule struct {
	WhenState  map[string]any `json:"when_state,omitempty"`
	Conditions []Condition    `json:"conditions,omitempty"`
	State      string         `json:"state"`
}

// Args.id names game.Command.Objective. Other supported fields are the exact
// flattened command fields: amount and participant. Conditions see the state
// AFTER dispatch, as the serving command projector does. All matching rules are
// applied in order; a later close overwrites an earlier open.
type CommandRule struct {
	Type       string         `json:"type"`
	Args       map[string]any `json:"args"`
	Objectives []string       `json:"objectives,omitempty"`
	WhenState  map[string]any `json:"when_state,omitempty"`
	Conditions []Condition    `json:"conditions,omitempty"`
	State      string         `json:"state"`
}

type EventRule struct {
	ID                     string         `json:"id"`
	Type                   string         `json:"type"`
	Data                   map[string]any `json:"data"`
	WhenState              map[string]any `json:"when_state,omitempty"`
	Conditions             []Condition    `json:"conditions,omitempty"`
	SourceKeys             []string       `json:"source_keys"`
	RequiresOpen           bool           `json:"requires_open"`
	AlternateRoute         bool           `json:"alternate_route"`
	SpatialBasis           string         `json:"spatial_basis,omitempty"`
	GeometryArtifact       string         `json:"geometry_artifact,omitempty"`
	GeometryArtifactSHA256 string         `json:"geometry_artifact_sha256,omitempty"`
	Claim                  string         `json:"claim"`
	ManualDisposition      string         `json:"manual_disposition,omitempty"`
	Assumptions            []string       `json:"assumptions,omitempty"`
	ScenarioScope          string         `json:"scenario_scope,omitempty"`
	partitionQualified     bool
	Limits                 []string `json:"limits,omitempty"`
}

func Load(paths ...string) ([]Activity, error) {
	var activities []Activity
	seen := map[string]bool{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var catalog Catalog
		if err := json.Unmarshal(data, &catalog); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if catalog.FormatVersion != 1 {
			return nil, fmt.Errorf("%s: unsupported contract version", path)
		}
		for _, activity := range catalog.Activities {
			if activity.Kind == "" || seen[activity.Kind] {
				return nil, fmt.Errorf("empty or duplicate activity contract %q", activity.Kind)
			}
			seen[activity.Kind] = true
			if err := validateActivity(activity); err != nil {
				return nil, fmt.Errorf("%s: %w", activity.Kind, err)
			}
			activities = append(activities, activity)
		}
	}
	return activities, nil
}

func validateActivity(activity Activity) error {
	switch activity.ReviewStatus {
	case "reviewed", "no-objective-door-found", "unresolved":
	default:
		return fmt.Errorf("unsupported review status %q", activity.ReviewStatus)
	}
	seen := map[string]bool{}
	for _, gate := range activity.Gates {
		if gate.ID == "" || seen[gate.ID] {
			return fmt.Errorf("empty or duplicate gate %q", gate.ID)
		}
		seen[gate.ID] = true
		if !validState(gate.InitialState) {
			return fmt.Errorf("%s: invalid initial state", gate.ID)
		}
		if gate.ResetPolicy != "" && gate.ResetPolicy != "unknown" && gate.ResetPolicy != "initial" && gate.ResetPolicy != "preserve" {
			return fmt.Errorf("%s: invalid reset policy", gate.ID)
		}
		if len(gate.ResetScenes) > 0 && len(gate.ResetWhenState)+len(gate.ResetConditions) == 0 {
			return fmt.Errorf("%s: reset scene lacks independently reviewed checkpoint eligibility", gate.ID)
		}
		if err := validateConditions(gate.ResetConditions); err != nil {
			return err
		}
		for _, command := range gate.Commands {
			if command.Type == "" || !validState(command.State) {
				return fmt.Errorf("%s: invalid command mapping", gate.ID)
			}
			for key := range command.Args {
				if key != "id" && key != "objective" && key != "amount" && key != "participant" {
					return fmt.Errorf("%s: unsupported command field %q", gate.ID, key)
				}
			}
			if err := validateConditions(command.Conditions); err != nil {
				return err
			}
		}
		for _, rule := range gate.StateRules {
			if !validState(rule.State) {
				return fmt.Errorf("%s: invalid state rule", gate.ID)
			}
			if err := validateConditions(rule.Conditions); err != nil {
				return err
			}
		}
		for _, event := range gate.FarSideEvents {
			if event.ID == "" || event.Type == "" {
				return fmt.Errorf("%s: event lacks identity", gate.ID)
			}
			if event.RequiresOpen && !event.AlternateRoute && len(event.SourceKeys) == 0 {
				return fmt.Errorf("%s/%s: required event lacks independent source identity", gate.ID, event.ID)
			}
			switch event.SpatialBasis {
			case "", "unresolved", "reviewed-source-route", "closed-open-partition":
			default:
				return fmt.Errorf("%s/%s: unrecognized spatial basis %q", gate.ID, event.ID, event.SpatialBasis)
			}
			if event.RequiresOpen && !event.AlternateRoute && len(activity.Sources)+len(gate.Sources) == 0 {
				return fmt.Errorf("%s/%s: required event has no reviewed source provenance", gate.ID, event.ID)
			}
			if event.SpatialBasis == "closed-open-partition" && (event.GeometryArtifact == "" || event.GeometryArtifactSHA256 == "") {
				return fmt.Errorf("%s/%s: partition basis lacks artifact fingerprint", gate.ID, event.ID)
			}
			if err := validateConditions(event.Conditions); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateConditions(conditions []Condition) error {
	for _, condition := range conditions {
		if condition.Path == "" {
			return fmt.Errorf("empty state condition path")
		}
		switch condition.Op {
		case "equals", "not-equals", "at-least", "exists", "falsy", "truthy", "in":
		default:
			return fmt.Errorf("unsupported condition %q", condition.Op)
		}
	}
	return nil
}

// ValidateSources binds every claim to the exact reviewed repository fixture.
// It checks provenance, not the truth or completeness of a spatial assertion.
func ValidateSources(root string, activities []Activity) error {
	for _, activity := range activities {
		lists := [][]Source{activity.Sources}
		for _, gate := range activity.Gates {
			lists = append(lists, gate.Sources)
			for index := range gate.FarSideEvents {
				event := &gate.FarSideEvents[index]
				if event.SpatialBasis == "closed-open-partition" {
					lists = append(lists, []Source{{Path: event.GeometryArtifact, SHA256: event.GeometryArtifactSHA256}})
					geometry, err := LoadGeometry(root, event.GeometryArtifact)
					if err != nil {
						return err
					}
					if !partitionSupports(geometry, activity.Kind, gate, *event) {
						return fmt.Errorf("%s/%s/%s: geometry artifact does not bind controller, physical instance, event and origin scenario", activity.Kind, gate.ID, event.ID)
					}
					event.partitionQualified = true
				}
			}
		}
		for _, sources := range lists {
			for _, source := range sources {
				clean := filepath.Clean(source.Path)
				if source.Path == "" || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
					return fmt.Errorf("%s: non-repository source %q", activity.Kind, source.Path)
				}
				data, err := os.ReadFile(filepath.Join(root, clean))
				if err != nil {
					return err
				}
				if source.SHA256 == "" || Digest(data) != source.SHA256 {
					return fmt.Errorf("%s: source fingerprint mismatch: %s", activity.Kind, source.Path)
				}
			}
		}
	}
	return nil
}

func qualifiedSpatial(rule EventRule) bool {
	return rule.SpatialBasis == "reviewed-source-route" || (rule.SpatialBasis == "closed-open-partition" && rule.partitionQualified)
}

func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func validState(state string) bool { return state == "open" || state == "closed" || state == "unknown" }

func matchesEvent(rule EventRule, event game.Event, state map[string]any) bool {
	return rule.Type == event.Type && subset(event.Data, rule.Data) && subset(state, rule.WhenState) && conditionsMatch(state, rule.Conditions)
}

func matchesCommand(rule CommandRule, command game.Command, state map[string]any) bool {
	if len(rule.Objectives) > 0 && !contains(rule.Objectives, command.Objective) {
		return false
	}
	fields := map[string]any{"id": command.Objective, "objective": command.Objective, "amount": command.Amount, "participant": command.Participant}
	return rule.Type == command.Type && subset(fields, rule.Args) && subset(state, rule.WhenState) && conditionsMatch(state, rule.Conditions)
}

// ValidateDefinition refuses obsolete named mappings even if a replay happens
// not to exercise them. Capability membership only establishes that a command
// can exist; the reviewed BAP source still owns its controller interpretation.
func ValidateDefinition(definition game.Definition, activity Activity) error {
	for _, gate := range activity.Gates {
		for _, rule := range gate.Commands {
			names := append([]string(nil), rule.Objectives...)
			if name, ok := rule.Args["id"].(string); ok {
				names = append(names, name)
			}
			for _, name := range names {
				allowed := false
				for _, capability := range definition.Commands {
					if capability.Type == rule.Type && contains(capability.Names, name) {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("%s/%s: command mapping %s/%s absent from current definition", activity.Kind, gate.ID, rule.Type, name)
				}
			}
		}
	}
	return nil
}

func subset(object, pattern map[string]any) bool {
	for key, expected := range pattern {
		actual, exists := lookup(object, key)
		if !exists {
			return false
		}
		if nested, ok := expected.(map[string]any); ok {
			child, ok := actual.(map[string]any)
			if !ok || !subset(child, nested) {
				return false
			}
		} else if !same(actual, expected) {
			return false
		}
	}
	return true
}

func lookup(object map[string]any, path string) (any, bool) {
	if value, exists := object[path]; exists {
		return value, true
	}
	var value any = object
	for _, part := range strings.Split(path, ".") {
		child, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		value, ok = child[part]
		if !ok {
			return nil, false
		}
	}
	return value, true
}

func conditionsMatch(state map[string]any, conditions []Condition) bool {
	for _, condition := range conditions {
		value, exists := lookup(state, condition.Path)
		switch condition.Op {
		case "equals":
			if !exists || !same(value, condition.Value) {
				return false
			}
		case "not-equals":
			if !exists || same(value, condition.Value) {
				return false
			}
		case "in":
			values, ok := condition.Value.([]any)
			if !exists || !ok {
				return false
			}
			matched := false
			for _, candidate := range values {
				matched = matched || same(value, candidate)
			}
			if !matched {
				return false
			}
		case "exists":
			if !exists {
				return false
			}
		case "falsy":
			if exists && truthy(value) {
				return false
			}
		case "truthy":
			if !exists || !truthy(value) {
				return false
			}
		case "at-least":
			left, ok := numeric(value)
			right, rightOK := numeric(condition.Value)
			if !exists || !ok || !rightOK || left < right {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func numeric(value any) (float64, bool) {
	switch number := value.(type) {
	case float64:
		return number, true
	case int:
		return float64(number), true
	case int32:
		return float64(number), true
	case json.Number:
		n, err := number.Float64()
		return n, err == nil
	default:
		return 0, false
	}
}

func truthy(value any) bool {
	if value == nil || value == false || value == "" {
		return false
	}
	if number, ok := numeric(value); ok {
		return number != 0
	}
	return true
}

func same(left, right any) bool {
	// JSON normalization joins decoder float64 values to typed command amounts.
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && reflect.DeepEqual(leftJSON, rightJSON)
}
