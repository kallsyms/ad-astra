package missiondoors

import (
	"context"
	"fmt"
	"reflect"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/missionexplore"
)

type EventCheck struct {
	GateID            string          `json:"gate_id"`
	EventRule         string          `json:"event_rule"`
	EventIndex        int             `json:"event_index"`
	Event             game.Event      `json:"event"`
	SourceKeys        []string        `json:"source_keys"`
	Phase             any             `json:"phase,omitempty"`
	Scene             any             `json:"scene,omitempty"`
	StateBefore       string          `json:"desired_state_before"`
	StateAfter        string          `json:"desired_state_after"`
	Status            string          `json:"status"`
	SourceScope       string          `json:"source_scope"`
	SpatialBasis      string          `json:"spatial_basis"`
	GeometryStatus    string          `json:"geometry_status"`
	GeometryCases     []GeometryEvent `json:"geometry_cases,omitempty"`
	ChangedFields     []string        `json:"changed_state_fields,omitempty"`
	Commands          []game.Command  `json:"emitted_commands,omitempty"`
	OrderWitness      []Transition    `json:"order_witness,omitempty"`
	ManualDisposition string          `json:"manual_disposition,omitempty"`
	Assumptions       []string        `json:"assumptions,omitempty"`
	ScenarioScope     string          `json:"scenario_scope,omitempty"`
	Claim             string          `json:"claim"`
	Limits            []string        `json:"limits,omitempty"`
	Search            *SearchResult   `json:"bounded_release_search,omitempty"`
}

type GateCoverage struct {
	ID                string          `json:"id"`
	ControllerKeys    []string        `json:"controller_keys"`
	InitialState      string          `json:"initial_state"`
	CommandMappings   int             `json:"command_mappings"`
	EventContracts    int             `json:"event_contracts"`
	MatchedEvents     int             `json:"matched_events"`
	OpenChecks        int             `json:"open_checks"`
	UnknownChecks     int             `json:"unknown_checks"`
	OrderCandidates   int             `json:"order_candidates"`
	AlternateChecks   int             `json:"alternate_route_checks"`
	GeometryStatus    string          `json:"geometry_status"`
	GeometryCases     []GeometryEvent `json:"geometry_cases,omitempty"`
	ResetUnresolved   bool            `json:"checkpoint_reconstruction_unresolved"`
	Status            string          `json:"status"`
	UnexercisedEvents []string        `json:"unexercised_event_contracts,omitempty"`
	Limits            []string        `json:"limits"`
}

type Trial struct {
	SeedToken          int                     `json:"seed_token"`
	SeedTest           string                  `json:"seed_test"`
	BaselineVerified   bool                    `json:"baseline_verified"`
	Dispatches         int                     `json:"dispatches"`
	CompletionCommands int                     `json:"completion_commands"`
	Checks             []EventCheck            `json:"checks"`
	Transitions        map[string][]Transition `json:"controller_transitions"`
	Failures           []string                `json:"failures,omitempty"`
}

type Result struct {
	Kind                        string         `json:"kind"`
	AssumptionTier              string         `json:"assumption_tier"`
	ReviewStatus                string         `json:"source_review_status"`
	ScriptSHA256                string         `json:"script_sha256"`
	CandidateSeeds              int            `json:"candidate_seeds"`
	VerifiedBaselines           int            `json:"verified_baselines"`
	RejectedSeeds               map[string]int `json:"rejected_seed_reasons"`
	Gates                       []GateCoverage `json:"gates"`
	Trials                      []Trial        `json:"trials"`
	OrderCandidates             int            `json:"order_candidates"`
	OpenChecks                  int            `json:"open_checks"`
	UnknownChecks               int            `json:"unknown_checks"`
	IgnoredNegatives            int            `json:"ignored_negative_inputs"`
	GatesWithoutEventContracts  int            `json:"gates_without_event_contracts"`
	GatesWithoutExercisedChecks int            `json:"gates_without_exercised_checks"`
	GatesWithResetUncertainty   int            `json:"gates_with_reset_uncertainty"`
	Status                      string         `json:"status"`
	Unresolved                  []string       `json:"unresolved"`
}

type Limits struct {
	Seeds            int `json:"seeds_per_activity"`
	SearchStates     int `json:"search_states"`
	SearchDispatches int `json:"search_replay_dispatches"`
}

// AuditPolicy executes the original canonical corpus through the real runtime.
// It observes source-independent proposed event prerequisites BEFORE dispatch,
// while baseline dispatch still proceeds to preserve the exact original trace.
func AuditPolicy(ctx context.Context, definition game.Definition, activity Activity, collection missionexplore.Collection, limits Limits) (Result, error) {
	result := Result{Kind: activity.Kind, AssumptionTier: Assumption, ReviewStatus: activity.ReviewStatus, ScriptSHA256: Digest([]byte(definition.Source)),
		Unresolved: []string{"Desired controller state uses reviewed serving mappings and an explicitly assumed successful endpoint; no native publication, motion or physical passage proof.", "Only listed source event prerequisites constrain production; absent event contracts and unextracted routes remain unresolved.", "Test combat, interactions, pickups and timer inputs remain synthetic domain assumptions. Bounded search cannot establish a whole-mission deadlock."}}
	result.Unresolved = append(result.Unresolved, activity.Limits...)
	if limits.Seeds < 1 {
		return result, fmt.Errorf("positive seed bound required")
	}
	if err := ValidateDefinition(definition, activity); err != nil {
		return result, err
	}
	seeds, rejected := missionexplore.CanonicalSeeds(definition, collection)
	result.CandidateSeeds, result.RejectedSeeds = len(seeds), rejected
	coverage := map[string]*GateCoverage{}
	exercised := map[string]map[string]bool{}
	for _, gate := range activity.Gates {
		exercised[gate.ID] = map[string]bool{}
		row := GateCoverage{ID: gate.ID, ControllerKeys: gate.ControllerKeys, InitialState: gate.InitialState, CommandMappings: len(gate.Commands), EventContracts: len(gate.FarSideEvents), GeometryStatus: "not-partitioned; reviewed source-route claims remain separate", Limits: gate.Limits}
		coverage[gate.ID] = &row
	}
	for index, seed := range seeds {
		if index >= limits.Seeds {
			break
		}
		trial := Trial{SeedToken: seed.Token, SeedTest: seed.Test, Transitions: map[string][]Transition{}}
		current := newTracker(activity)
		baseline, err := missionexplore.ReplayBaseline(ctx, seed, func(step missionexplore.ReplayStep) {
			var matches []EventCheck
			changed := changedFields(step.Before.State, step.After.State)
			for _, gate := range activity.Gates {
				for _, rule := range gate.FarSideEvents {
					if !matchesEvent(rule, step.Event, step.Before.State) {
						continue
					}
					state := current.gates[gate.ID]
					check := EventCheck{GateID: gate.ID, EventRule: rule.ID, EventIndex: step.Index, Event: step.Event, SourceKeys: rule.SourceKeys, Phase: step.Before.State["phase"], Scene: step.Before.State["scene"], StateBefore: state.state, SourceScope: sourceScope(step.Event, step.Before.State), SpatialBasis: rule.SpatialBasis, GeometryStatus: "not-partitioned", ChangedFields: changed, Commands: step.Commands, ManualDisposition: rule.ManualDisposition, Assumptions: rule.Assumptions, ScenarioScope: rule.ScenarioScope, Claim: rule.Claim, Limits: rule.Limits}
					if len(state.transitions) > 0 {
						check.OrderWitness = append(check.OrderWitness, state.transitions[len(state.transitions)-1])
					}
					switch {
					case check.SourceScope == "foreign-scene-or-lifetime" || (len(changed) == 0 && len(step.Commands) == 0) || step.Error != "":
						check.Status = "ignored-negative-input"
					case rule.AlternateRoute || !rule.RequiresOpen:
						check.Status = "alternate-route-or-nonmandatory"
					case !qualifiedSpatial(rule):
						check.Status = "unresolved-spatial-prerequisite"
					case state.resetUnknown:
						check.Status = "unknown-checkpoint-controller-scope"
					case state.state == "open":
						check.Status = "open-before-far-side-event"
					case state.state == "closed":
						check.Status = "closed-before-far-side-event-candidate"
					default:
						check.Status = "unknown-current-controller-state"
					}
					matches = append(matches, check)
				}
			}
			current.apply(activity, step)
			for _, check := range matches {
				check.StateAfter = current.gates[check.GateID].state
				for _, transition := range current.gates[check.GateID].transitions {
					if transition.EventIndex == step.Index {
						check.OrderWitness = append(check.OrderWitness, transition)
					}
				}
				if check.Status == "closed-before-far-side-event-candidate" && check.StateAfter == "open" {
					check.Status = "same-event-circular-release-candidate"
				}
				trial.Checks = append(trial.Checks, check)
			}
		})
		if err != nil {
			return result, err
		}
		trial.Dispatches, trial.CompletionCommands = baseline.Dispatches, baseline.CompletionCommands
		trial.BaselineVerified = baseline.BaselineStateMismatches == 0 && baseline.BaselineCommandMismatches == 0 && baseline.BaselineSnapshotMismatches == 0 && baseline.BaselineOperationMismatches == 0 && len(baseline.UnexpectedErrors) == 0
		if !trial.BaselineVerified {
			trial.Failures = append(trial.Failures, fmt.Sprintf("%d state, %d command, %d snapshot, %d operation and %d error mismatches", baseline.BaselineStateMismatches, baseline.BaselineCommandMismatches, baseline.BaselineSnapshotMismatches, baseline.BaselineOperationMismatches, len(baseline.UnexpectedErrors)))
		} else {
			result.VerifiedBaselines++
		}
		for _, gate := range activity.Gates {
			trial.Transitions[gate.ID] = current.gates[gate.ID].transitions
			coverage[gate.ID].ResetUnresolved = coverage[gate.ID].ResetUnresolved || current.gates[gate.ID].resetGap
		}
		if trial.BaselineVerified {
			for checkIndex := range trial.Checks {
				check := &trial.Checks[checkIndex]
				row := coverage[check.GateID]
				row.MatchedEvents++
				if check.Status != "ignored-negative-input" {
					exercised[check.GateID][check.EventRule] = true
				}
				switch check.Status {
				case "open-before-far-side-event":
					result.OpenChecks++
					row.OpenChecks++
				case "closed-before-far-side-event-candidate", "same-event-circular-release-candidate":
					result.OrderCandidates++
					row.OrderCandidates++
					if limits.SearchStates > 0 && limits.SearchDispatches > 0 {
						search, searchErr := SearchRelease(ctx, definition, activity, seed, *check, limits)
						if searchErr != nil {
							check.Limits = append(check.Limits, "Bounded release search failed: "+searchErr.Error())
						} else {
							check.Search = &search
						}
					}
				case "alternate-route-or-nonmandatory":
					row.AlternateChecks++
				case "ignored-negative-input":
					result.IgnoredNegatives++
				default:
					result.UnknownChecks++
					row.UnknownChecks++
				}
			}
		}
		result.Trials = append(result.Trials, trial)
	}
	for _, gate := range activity.Gates {
		row := coverage[gate.ID]
		if row.ResetUnresolved {
			result.GatesWithResetUncertainty++
		}
		for _, event := range gate.FarSideEvents {
			if !exercised[gate.ID][event.ID] {
				row.UnexercisedEvents = append(row.UnexercisedEvents, event.ID)
			}
		}
		switch {
		case len(gate.FarSideEvents) == 0:
			row.Status = "unresolved-no-source-bound-event-contract"
			result.GatesWithoutEventContracts++
		case len(exercised[gate.ID]) == 0:
			row.Status = "unresolved-no-effective-contracted-event-exercised"
		case row.OrderCandidates > 0:
			row.Status = "order-candidates-require-review"
		case row.UnknownChecks > 0 || row.ResetUnresolved || len(row.UnexercisedEvents) > 0:
			row.Status = "partly-exercised-with-unresolved-prerequisites"
		default:
			row.Status = "listed-assumed-prerequisites-exercised"
		}
		if len(exercised[gate.ID]) == 0 {
			result.GatesWithoutExercisedChecks++
		}
		result.Gates = append(result.Gates, *coverage[gate.ID])
	}
	switch {
	case result.VerifiedBaselines == 0:
		result.Status = "unresolved-no-verified-canonical-baseline"
	case result.OrderCandidates > 0:
		result.Status = "order-candidates-require-independent-spatial-and-source-review"
	case len(activity.Gates) == 0:
		result.Status = "source-reviewed-without-modeled-door-checks"
	case result.OpenChecks == 0:
		result.Status = "unresolved-no-mandatory-far-side-event-exercised"
	case result.UnknownChecks > 0 || result.GatesWithoutExercisedChecks > 0 || result.GatesWithResetUncertainty > 0:
		result.Status = "assumed-open-checks-and-unresolved-prerequisites"
	default:
		result.Status = "listed-assumed-door-order-checks-passed; coverage-partial"
	}
	return result, nil
}

func changedFields(before, after map[string]any) []string {
	keys := map[string]bool{}
	for key := range before {
		keys[key] = true
	}
	for key := range after {
		keys[key] = true
	}
	var changed []string
	for key := range keys {
		if !reflect.DeepEqual(before[key], after[key]) {
			changed = append(changed, key)
		}
	}
	sort.Strings(changed)
	return changed
}
