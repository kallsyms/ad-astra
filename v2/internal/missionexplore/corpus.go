package missionexplore

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type RecordedEvent struct {
	Event          game.Event     `json:"event"`
	Error          string         `json:"error"`
	Phase          any            `json:"phase"`
	Completed      any            `json:"completed"`
	StateSHA256    string         `json:"state_sha256"`
	SnapshotSHA256 string         `json:"snapshot_sha256,omitempty"`
	Commands       []game.Command `json:"commands"`
}

type DrainAttempt struct {
	Command game.Command `json:"command"`
	Error   string       `json:"error"`
}

// RecordedOperation occurs immediately before Events[BeforeEvent], or after
// the last event when BeforeEvent equals len(Events). Reopens remain separately
// scoped restored seeds; we do not infer an unobserved durable lineage.
type RecordedOperation struct {
	Kind           string         `json:"kind"`
	BeforeEvent    int            `json:"before_event"`
	Source         string         `json:"source,omitempty"`
	Attempts       []DrainAttempt `json:"attempts,omitempty"`
	Error          string         `json:"error"`
	SnapshotSHA256 string         `json:"snapshot_sha256"`
}

type Seed struct {
	Token      int                 `json:"token"`
	Test       string              `json:"test"`
	Definition game.Definition     `json:"definition"`
	Initial    game.Snapshot       `json:"initial"`
	Events     []RecordedEvent     `json:"events"`
	Operations []RecordedOperation `json:"operations,omitempty"`
	Passing    bool                `json:"passing"`
}

type Collection struct {
	FormatVersion      int               `json:"format_version"`
	ObservedOperations []string          `json:"observed_operations,omitempty"`
	RuntimeSHA256      string            `json:"runtime_sha256"`
	CollectorSHA256    string            `json:"collector_sha256"`
	TraceSHA256        string            `json:"trace_sha256"`
	ReturnCode         int               `json:"return_code"`
	Truncated          bool              `json:"truncated"`
	TestOutcomes       map[string]string `json:"test_outcomes"`
	Seeds              []Seed            `json:"-"`
}

func ReadCollection(directory string) (Collection, error) {
	var collection Collection
	manifest, err := os.ReadFile(filepath.Join(directory, "collection.json"))
	if err != nil {
		return collection, err
	}
	if err = json.Unmarshal(manifest, &collection); err != nil {
		return collection, err
	}
	if collection.FormatVersion > 2 {
		return collection, fmt.Errorf("unsupported collection format %d", collection.FormatVersion)
	}
	if collection.FormatVersion == 2 && !reflect.DeepEqual(collection.ObservedOperations, []string{"open", "dispatch", "drain", "reload"}) {
		return collection, fmt.Errorf("format 2 collection does not declare the complete operation observer")
	}
	trace, err := os.ReadFile(filepath.Join(directory, "domain-seeds.jsonl"))
	if err != nil {
		return collection, err
	}
	if digest(trace) != collection.TraceSHA256 {
		return collection, fmt.Errorf("collection trace fingerprint mismatch")
	}
	byToken := map[int]*Seed{}
	scanner := bufio.NewScanner(bytes.NewReader(trace))
	scanner.Buffer(make([]byte, 4096), 4<<20)
	for scanner.Scan() {
		var row struct {
			Kind       string          `json:"kind"`
			Token      int             `json:"token"`
			Test       string          `json:"test"`
			Definition game.Definition `json:"definition"`
			Initial    game.Snapshot   `json:"initial"`
			RecordedEvent
			BeforeEvent int            `json:"before_event"`
			Source      string         `json:"source"`
			Attempts    []DrainAttempt `json:"attempts"`
		}
		if err = json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return collection, err
		}
		switch row.Kind {
		case "open":
			if row.Token <= 0 || byToken[row.Token] != nil {
				return collection, fmt.Errorf("invalid or duplicate open token %d", row.Token)
			}
			byToken[row.Token] = &Seed{
				Token: row.Token, Test: row.Test, Definition: row.Definition, Initial: row.Initial,
				Passing: collection.TestOutcomes[row.Test] == "pass",
			}
		case "event":
			seed := byToken[row.Token]
			if seed == nil {
				return collection, fmt.Errorf("event has no observed open: token %d", row.Token)
			}
			if collection.FormatVersion == 2 && row.SnapshotSHA256 == "" {
				return collection, fmt.Errorf("format 2 event lacks exact snapshot fingerprint")
			}
			seed.Events = append(seed.Events, row.RecordedEvent)
		case "drain", "reload":
			seed := byToken[row.Token]
			if seed == nil || row.BeforeEvent != len(seed.Events) {
				return collection, fmt.Errorf("operation has no current observed position: token %d", row.Token)
			}
			if row.SnapshotSHA256 == "" {
				return collection, fmt.Errorf("operation lacks exact snapshot fingerprint")
			}
			seed.Operations = append(seed.Operations, RecordedOperation{Kind: row.Kind,
				BeforeEvent: row.BeforeEvent, Source: row.Source, Attempts: row.Attempts,
				Error: row.Error, SnapshotSHA256: row.SnapshotSHA256})
		case "truncated":
			collection.Truncated = true
		default:
			return collection, fmt.Errorf("unknown collection record %q", row.Kind)
		}
	}
	if err = scanner.Err(); err != nil {
		return collection, err
	}
	for _, seed := range byToken {
		collection.Seeds = append(collection.Seeds, *seed)
	}
	sort.Slice(collection.Seeds, func(i, j int) bool { return collection.Seeds[i].Token < collection.Seeds[j].Token })
	return collection, nil
}

// ValidateCollectionSources refuses a trace produced by another runtime or
// observer even when that trace still matches its own manifest digest.
func ValidateCollectionSources(repoRoot string, collection Collection) error {
	for _, source := range []struct {
		path string
		hash string
	}{
		{"v2/internal/game/runtime.go", collection.RuntimeSHA256},
		{"tools/collect_mission_domain_seeds.py", collection.CollectorSHA256},
	} {
		data, err := os.ReadFile(filepath.Join(repoRoot, source.path))
		if err != nil {
			return err
		}
		if source.hash == "" || digest(data) != source.hash {
			return fmt.Errorf("collection source fingerprint mismatch: %s", source.path)
		}
	}
	return nil
}

type CorpusLimits struct {
	Seeds      int `json:"seeds_per_policy"`
	Dispatches int `json:"dispatches_per_policy"`
	Reorders   int `json:"adjacent_reorder_cases_per_seed"`
}

type ReplayTrial struct {
	PerturbationAt              int                  `json:"perturbation_at"`
	SwappedEvents               []game.Event         `json:"swapped_events,omitempty"`
	ScopeRebindings             []ScopeRebinding     `json:"scope_rebindings,omitempty"`
	Name                        string               `json:"name"`
	SeedTest                    string               `json:"seed_test"`
	SeedToken                   int                  `json:"seed_token"`
	Dispatches                  int                  `json:"dispatches"`
	ExecutionStates             int                  `json:"execution_states"`
	EventTypes                  []string             `json:"event_types"`
	FinalPhase                  any                  `json:"final_phase,omitempty"`
	Completed                   bool                 `json:"completed"`
	CompletionCommands          int                  `json:"completion_commands"`
	ResultsCommands             int                  `json:"results_commands"`
	StateEqualsSeed             bool                 `json:"state_equals_seed"`
	OutboxEqualsBaseline        bool                 `json:"outbox_equals_baseline"`
	ReceiptsEqualBaseline       bool                 `json:"receipts_equal_baseline"`
	BaselineStateMismatches     int                  `json:"baseline_state_mismatches"`
	BaselineCommandMismatches   int                  `json:"baseline_command_mismatches"`
	BaselineSnapshotMismatches  int                  `json:"baseline_snapshot_mismatches"`
	Operations                  int                  `json:"runtime_operations"`
	BaselineOperationMismatches int                  `json:"baseline_operation_mismatches"`
	BaselineMismatchDetails     []string             `json:"baseline_mismatch_details,omitempty"`
	UnexpectedErrors            []string             `json:"unexpected_errors,omitempty"`
	PropertyFailures            []string             `json:"property_failures,omitempty"`
	Classification              string               `json:"classification"`
	PerturbationEffects         []PerturbationEffect `json:"perturbation_effects,omitempty"`
	stateHashes                 map[string]bool
	before                      []map[string]any
	finalPending                []game.Command
	finalReceipts               map[string]bool
}

type ScopeRebinding struct {
	EventID  string `json:"event_id"`
	Field    string `json:"field"`
	Original any    `json:"original"`
	Current  any    `json:"current"`
}

// A receipt/revision alone is not an observable mission recovery effect.
type PerturbationEffect struct {
	EventType           string   `json:"event_type"`
	ChangedStateFields  []string `json:"changed_state_fields"`
	EmittedCommands     int      `json:"emitted_commands"`
	InterruptionCleared bool     `json:"interruption_cleared"`
	Error               string   `json:"error,omitempty"`
}

type CorpusResult struct {
	PolicyID                 string         `json:"policy_id"`
	Activity                 string         `json:"activity"`
	ActivityHash             uint32         `json:"activity_hash"`
	ScriptSHA256             string         `json:"script_sha256"`
	OperationFidelity        string         `json:"operation_fidelity"`
	CandidateSeeds           int            `json:"candidate_seeds"`
	VerifiedBaselines        int            `json:"verified_baselines"`
	Rejected                 map[string]int `json:"rejected_seed_reasons"`
	Trials                   []ReplayTrial  `json:"trials"`
	ExecutionStates          int            `json:"distinct_execution_states"`
	Dispatches               int            `json:"dispatches"`
	EventTypes               []string       `json:"event_types"`
	BaselineEventTypes       []string       `json:"verified_baseline_event_types"`
	CompletionReached        bool           `json:"mission_domain_completion_reached"`
	ScriptPostgameReached    bool           `json:"script_postgame_reached"`
	DiagnosticErrorTrials    int            `json:"diagnostic_error_trials"`
	Diagnostics              []string       `json:"diagnostics,omitempty"`
	SkippedPerturbations     []string       `json:"skipped_perturbations,omitempty"`
	InterruptionClearEffects int            `json:"observed_interruption_clear_effects"`
	NoEffectInjections       int            `json:"injected_events_without_observable_effect"`
	Status                   string         `json:"status"`
	Failures                 []string       `json:"failures,omitempty"`
	Unresolved               []string       `json:"unresolved"`
}

// ExploreCorpus replays canonical, cold, passing test seeds and bounded local
// perturbations. It does not admit them to the evidence-qualified graph: all
// client inputs remain explicit synthetic assumptions. Reorder/wipe outcomes
// are diagnostics, not proof that recovery is impossible.
func ExploreCorpus(ctx context.Context, policyID string, definition game.Definition, collection Collection, limits CorpusLimits) (CorpusResult, error) {
	result := CorpusResult{
		PolicyID: policyID, Activity: definition.Activity, ActivityHash: definition.ActivityHash,
		ScriptSHA256: digest([]byte(definition.Source)), Rejected: map[string]int{},
		Unresolved: []string{
			"Room entry, combat, interaction, pickup and timer inputs are synthetic domain assumptions, not client feasibility witnesses.",
			"Local perturbations do not exhaust legal continuations; differing or unfinished branches are unresolved, not proved soft locks.",
			"Command outbox idempotence does not establish DB rewards, quest credit, BAP allocation, endpoint ACK or native lifecycle admission.",
			"Original Drain/Reload outcomes are replayed when collected in format 2; reopen lineages and external store faults remain separate, unmodeled inputs.",
		},
	}
	if collection.FormatVersion < 2 {
		result.OperationFidelity = "legacy-event-state-and-emission-only"
		result.Unresolved = append(result.Unresolved, "Legacy or hand-built collection omits original Drain/Reload operations and exact snapshot fingerprints; only event-state/emission replay is qualified.")
	} else {
		result.OperationFidelity = "observed-dispatch-drain-reload-and-exact-snapshots"
	}
	if limits.Seeds < 1 || limits.Dispatches < 1 || limits.Reorders < 0 {
		return result, fmt.Errorf("positive corpus bounds required")
	}
	seeds, rejected := CanonicalSeeds(definition, collection)
	result.Rejected = rejected
	result.CandidateSeeds = len(seeds)
	states := map[string]bool{}
	events := map[string]bool{}
	baselineEvents := map[string]bool{}
	appendTrial := func(trial ReplayTrial) {
		result.Dispatches += trial.Dispatches
		for key := range trial.stateHashes {
			states[key] = true
		}
		for _, kind := range trial.EventTypes {
			events[kind] = true
		}
		if trial.Name != "baseline" && len(trial.UnexpectedErrors) > 0 {
			result.DiagnosticErrorTrials++
			for _, diagnostic := range trial.UnexpectedErrors {
				result.Diagnostics = append(result.Diagnostics, trial.Name+": "+diagnostic)
			}
		}
		for _, failure := range trial.PropertyFailures {
			result.Failures = append(result.Failures, trial.Name+": "+failure)
		}
		for _, effect := range trial.PerturbationEffects {
			if effect.InterruptionCleared {
				result.InterruptionClearEffects++
			}
			if len(effect.ChangedStateFields) == 0 && effect.EmittedCommands == 0 && effect.Error == "" {
				result.NoEffectInjections++
			}
		}
		result.Trials = append(result.Trials, trial)
	}
	for seedIndex, seed := range seeds {
		if seedIndex >= limits.Seeds {
			break
		}
		if result.Dispatches+len(seed.Events) > limits.Dispatches {
			result.Unresolved = append(result.Unresolved, "Per-policy dispatch budget exhausted before another seed.")
			break
		}
		baseline, err := replaySeed(ctx, seed, "baseline", -1, nil)
		if err != nil {
			return result, err
		}
		appendTrial(baseline)
		if baseline.BaselineStateMismatches > 0 || baseline.BaselineCommandMismatches > 0 || baseline.BaselineSnapshotMismatches > 0 || baseline.BaselineOperationMismatches > 0 || len(baseline.UnexpectedErrors) > 0 {
			result.Failures = append(result.Failures, fmt.Sprintf("baseline %s: %d state mismatches; %d command mismatches; %d snapshot mismatches; %d operation mismatches; %d error mismatches", seed.Test, baseline.BaselineStateMismatches, baseline.BaselineCommandMismatches, baseline.BaselineSnapshotMismatches, baseline.BaselineOperationMismatches, len(baseline.UnexpectedErrors)))
			continue
		}
		result.VerifiedBaselines++
		for _, kind := range baseline.EventTypes {
			baselineEvents[kind] = true
		}
		result.CompletionReached = result.CompletionReached || baseline.CompletionCommands > 0
		result.ScriptPostgameReached = result.ScriptPostgameReached || baseline.FinalPhase == "postgame"
		variants := []struct {
			name string
			at   int
		}{
			{"same-id-retransmit-every-event", -1}, {"durable-reopen-every-event", -1}, {"fresh-id-semantic-duplicates", -1},
			{"observation-restart-readmit", len(seed.Events) / 2}, {"death-personal-respawn", len(seed.Events) / 2}, {"death-checkpoint-retry", len(seed.Events) / 2},
		}
		var reorderPoints []int
		for index := 1; index < len(seed.Events)-1; index++ {
			kind := seed.Events[index].Event.Type
			if kind == "strike.scene.ready" || kind == "strike.trigger" || kind == "strike.interaction" || kind == "strike.actor.killed" {
				reorderPoints = append(reorderPoints, index)
			}
		}
		for index := 0; index < limits.Reorders && index < len(reorderPoints); index++ {
			variants = append(variants, struct {
				name string
				at   int
			}{"adjacent-reorder", reorderPoints[index]})
		}
		for _, variant := range variants {
			if reason := perturbationPrerequisite(variant.name, variant.at, baseline.before, seed.Events); reason != "" {
				result.SkippedPerturbations = append(result.SkippedPerturbations,
					fmt.Sprintf("seed %d %s: %s", seed.Token, variant.name, reason))
				continue
			}
			cost := len(seed.Events) + 3
			if variant.name == "same-id-retransmit-every-event" || variant.name == "fresh-id-semantic-duplicates" {
				cost = len(seed.Events) * 2
			}
			if result.Dispatches+cost > limits.Dispatches {
				result.Unresolved = append(result.Unresolved, "Per-policy dispatch budget exhausted before all selected perturbations.")
				break
			}
			trial, err := replaySeed(ctx, seed, variant.name, variant.at, baseline.before)
			if err != nil {
				return result, err
			}
			trial.OutboxEqualsBaseline = sameCommands(trial.finalPending, baseline.finalPending)
			trial.ReceiptsEqualBaseline = reflect.DeepEqual(trial.finalReceipts, baseline.finalReceipts)
			if variant.name == "same-id-retransmit-every-event" || variant.name == "durable-reopen-every-event" {
				if !trial.StateEqualsSeed || !trial.OutboxEqualsBaseline || !trial.ReceiptsEqualBaseline || len(trial.UnexpectedErrors) > 0 {
					trial.PropertyFailures = append(trial.PropertyFailures, "receipt retransmit or durable reopen changed state, pending commands, receipts or expected errors")
				}
			}
			appendTrial(trial)
			if variant.name == "fresh-id-semantic-duplicates" && reachedScriptGoal(baseline) && !reachedScriptGoal(trial) {
				// Keep the original failed fixed suffix intact. This separate
				// diagnostic asks whether freshly scoped reports, as required
				// after a genuinely new manager, recover the original goal.
				if result.Dispatches+len(seed.Events)*2 > limits.Dispatches {
					result.Unresolved = append(result.Unresolved, "Per-policy dispatch budget exhausted before current-scope duplicate continuation.")
					continue
				}
				continued, err := replaySeed(ctx, seed, "fresh-id-current-scope-continuation", -1, baseline.before)
				if err != nil {
					return result, err
				}
				continued.Classification = "bounded synthetic continuation with originally-current scene/epoch fields refreshed; original stale fields retained; native admission and future feasibility unproved"
				appendTrial(continued)
			}
		}
	}
	result.ExecutionStates = len(states)
	for kind := range events {
		result.EventTypes = append(result.EventTypes, kind)
	}
	sort.Strings(result.EventTypes)
	for kind := range baselineEvents {
		result.BaselineEventTypes = append(result.BaselineEventTypes, kind)
	}
	sort.Strings(result.BaselineEventTypes)
	switch {
	case len(result.Failures) > 0:
		result.Status = "domain-regression-or-fixture-mismatch"
	case len(result.Trials) == 0:
		result.Status = "unmodeled-no-canonical-cold-passing-seed"
		result.Unresolved = append(result.Unresolved, "No eligible original test trace; inventory-only coverage must not be called validated.")
	case result.CompletionReached:
		result.Status = "synthetic-domain-completion-and-perturbations-only"
	case result.ScriptPostgameReached:
		result.Status = "synthetic-script-postgame-external-completion-unresolved"
	default:
		result.Status = "synthetic-domain-prefix-and-perturbations-only"
		result.Unresolved = append(result.Unresolved, "No selected synthetic seed issued activity.complete; completion reachability remains unresolved.")
	}
	return result, nil
}

// CanonicalSeeds uses the same source, capability, identity and cold-state
// checks for every consumer of the collected original domain inputs.
func CanonicalSeeds(definition game.Definition, collection Collection) ([]Seed, map[string]int) {
	var seeds []Seed
	rejected := map[string]int{}
	for _, seed := range collection.Seeds {
		if seed.Definition.Activity != definition.Activity {
			continue
		}
		switch {
		case seed.Definition.Source != definition.Source:
			rejected["noncanonical-script"]++
		case seed.Definition.ActivityHash != definition.ActivityHash || seed.Initial.ActivityHash != seed.Definition.ActivityHash:
			rejected["different-activity-hash"]++
		case !reflect.DeepEqual(seed.Definition.Commands, definition.Commands):
			rejected["different-capability-definition"]++
		case hasNoncanonicalReload(seed, definition.Source):
			rejected["noncanonical-reload-source"]++
		case !seed.Passing:
			rejected["test-not-passing"]++
		case seed.Initial.Activity != definition.Activity || seed.Initial.ID == "" || seed.Initial.Owner == "":
			rejected["different-instance-identity"]++
		case seed.Initial.Revision != 0 || len(seed.Initial.State) != 1 || seed.Initial.State["phase"] != "loading" || len(seed.Initial.Pending) != 0 || len(seed.Initial.Seen) != 0:
			rejected["restored-or-preinitialized-prefix"]++
		case len(seed.Events) == 0:
			rejected["no-input-events"]++
		default:
			seeds = append(seeds, seed)
		}
	}

	// Completion first, then longer inputs; these remain synthetic assumptions.
	sort.SliceStable(seeds, func(i, j int) bool { return seedScore(seeds[i]) > seedScore(seeds[j]) })
	return seeds, rejected
}

// ReplayStep contains snapshots surrounding an actual VM dispatch. Observers
// receive copies and cannot change the mission or its expected baseline.
type ReplayStep struct {
	Index    int
	Event    game.Event
	Before   game.Snapshot
	After    game.Snapshot
	Commands []game.Command
	Error    string
}

// ReplayBaseline reuses the corpus's original clock, identity and fingerprint
// verification. Its observer adds independently scoped audits without creating
// another subtly different replay implementation.
func ReplayBaseline(ctx context.Context, seed Seed, observe func(ReplayStep)) (ReplayTrial, error) {
	return replaySeedObserved(ctx, seed, "baseline", -1, nil, observe)
}

func hasNoncanonicalReload(seed Seed, source string) bool {
	for _, operation := range seed.Operations {
		if operation.Kind == "reload" && operation.Source != source {
			return true
		}
	}
	return false
}

func replaySeed(ctx context.Context, seed Seed, name string, at int, baselineBefore []map[string]any) (ReplayTrial, error) {
	return replaySeedObserved(ctx, seed, name, at, baselineBefore, nil)
}

func replaySeedObserved(ctx context.Context, seed Seed, name string, at int, baselineBefore []map[string]any, observe func(ReplayStep)) (ReplayTrial, error) {
	result := ReplayTrial{Name: name, PerturbationAt: at, SeedTest: seed.Test, SeedToken: seed.Token, stateHashes: map[string]bool{}, Classification: "synthetic-domain diagnostic; physical feasibility unknown"}
	store := newMemoryStore()
	now := int64(1700000000000)
	openRun := func() (*game.Instance, error) {
		return game.OpenDefinitionWithClock(ctx, seed.Initial.ID, seed.Initial.Owner, seed.Definition, store, func() time.Time { return time.UnixMilli(now) })
	}
	run, err := openRun()
	if err != nil {
		return result, err
	}
	eventTypes := map[string]bool{}
	dispatch := func(event game.Event, expectedError string, expectedState string, expectedCommands []game.Command) {
		result.Dispatches++
		eventTypes[event.Type] = true
		before := run.Snapshot()
		beforePending := len(before.Pending)
		err := run.Dispatch(ctx, event)
		actualError := ""
		if err != nil {
			actualError = err.Error()
		}
		if actualError != expectedError {
			result.UnexpectedErrors = append(result.UnexpectedErrors, fmt.Sprintf("%s/%s: expected=%q actual=%q", event.ID, event.Type, expectedError, actualError))
		}
		snapshot := run.Snapshot()
		var emitted []game.Command
		if len(snapshot.Pending) >= beforePending {
			emitted = snapshot.Pending[beforePending:]
		}
		for _, command := range emitted {
			if command.Type == "activity.complete" {
				result.CompletionCommands++
			}
			if command.Type == "activity.results" {
				result.ResultsCommands++
			}
		}
		if observe != nil {
			observe(ReplayStep{Index: result.Dispatches - 1, Event: copyJSON(event), Before: copyJSON(before), After: copyJSON(snapshot), Commands: copyJSON(emitted), Error: actualError})
		}
		if strings.HasPrefix(event.ID, "perturb/") {
			result.PerturbationEffects = append(result.PerturbationEffects, PerturbationEffect{
				EventType: event.Type, ChangedStateFields: changedStateFields(before.State, snapshot.State),
				EmittedCommands: len(emitted), Error: actualError,
				InterruptionCleared: before.State["interrupted"] == true && snapshot.State["interrupted"] == false,
			})
		}
		if before.State["completed"] == true && snapshot.State["completed"] != true {
			result.PropertyFailures = append(result.PropertyFailures, event.Type+" cleared terminal completion")
		}
		state, _ := json.Marshal(snapshot.State)
		if name == "baseline" && expectedState != "" && digest(state) != expectedState {
			result.BaselineStateMismatches++
			result.BaselineMismatchDetails = append(result.BaselineMismatchDetails, "state after "+event.ID+"/"+event.Type)
		}
		if name == "baseline" && expectedState != "" {
			if !sameCommands(emitted, expectedCommands) {
				result.BaselineCommandMismatches++
				result.BaselineMismatchDetails = append(result.BaselineMismatchDetails, "emitted commands after "+event.ID+"/"+event.Type)
			}
		}
		// Exact semantic execution state includes durable receipts and outbox IDs,
		// generations/deadlines. Seed instance identity is retained for ctx.seed.
		payload, _ := json.Marshal(struct {
			State    map[string]any
			Pending  []game.Command
			Receipts map[string]bool
			Now      int64
		}{snapshot.State, snapshot.Pending, store.receipts, now})
		result.stateHashes[digest(payload)] = true
	}
	operationIndex := 0
	applyOperations := func(position int) error {
		for operationIndex < len(seed.Operations) && seed.Operations[operationIndex].BeforeEvent == position {
			operation := seed.Operations[operationIndex]
			operationIndex++
			result.Operations++
			var actualAttempts []DrainAttempt
			var operationError error
			switch operation.Kind {
			case "drain":
				operationError = run.Drain(ctx, func(command game.Command) error {
					attempt := DrainAttempt{Command: command}
					if len(actualAttempts) < len(operation.Attempts) {
						attempt.Error = operation.Attempts[len(actualAttempts)].Error
					}
					actualAttempts = append(actualAttempts, attempt)
					if attempt.Error != "" {
						return errors.New(attempt.Error)
					}
					return nil
				})
			case "reload":
				operationError = run.Reload(ctx, operation.Source)
			default:
				return fmt.Errorf("unsupported runtime operation %q", operation.Kind)
			}
			actualError := ""
			if operationError != nil {
				actualError = operationError.Error()
			}
			if actualError != operation.Error {
				result.UnexpectedErrors = append(result.UnexpectedErrors, fmt.Sprintf("%s before event %d: expected=%q actual=%q", operation.Kind, position, operation.Error, actualError))
			}
			if name == "baseline" {
				if operation.Kind == "drain" && !sameDrainAttempts(actualAttempts, operation.Attempts) {
					result.BaselineOperationMismatches++
					result.BaselineMismatchDetails = append(result.BaselineMismatchDetails, fmt.Sprintf("drain attempts before event %d", position))
				}
				snapshot, _ := json.Marshal(run.Snapshot())
				if operation.SnapshotSHA256 != "" && digest(snapshot) != operation.SnapshotSHA256 {
					result.BaselineSnapshotMismatches++
					result.BaselineMismatchDetails = append(result.BaselineMismatchDetails, fmt.Sprintf("snapshot after %s before event %d", operation.Kind, position))
				}
			}
		}
		return nil
	}
	indices := make([]int, len(seed.Events))
	for i := range indices {
		indices[i] = i
	}
	if name == "adjacent-reorder" && at >= 0 && at+1 < len(indices) {
		result.SwappedEvents = []game.Event{copyJSON(seed.Events[at].Event), copyJSON(seed.Events[at+1].Event)}
		indices[at], indices[at+1] = indices[at+1], indices[at]
	}
	for position, index := range indices {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if err := applyOperations(position); err != nil {
			return result, err
		}
		if position == at {
			state := run.Snapshot().State
			data := func() map[string]any {
				return map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": 1000000 + position}
			}
			switch name {
			case "observation-restart-readmit":
				scene := state["scene"]
				dispatch(game.Event{ID: "perturb/restart", Type: "strike.observation.restarted", Data: map[string]any{}}, "", "", nil)
				state = run.Snapshot().State
				values := data()
				values["id"] = scene
				dispatch(game.Event{ID: "perturb/readmit", Type: "strike.scene.ready", Data: values}, "", "", nil)
			case "death-personal-respawn", "death-checkpoint-retry":
				values := data()
				values["kind"] = "death"
				values["solo"] = true
				dispatch(game.Event{ID: "perturb/death", Type: "combat.report", Data: values}, "", "", nil)
				state = run.Snapshot().State
				values = data()
				kind := "player.respawned"
				if name == "death-checkpoint-retry" {
					kind = "strike.checkpoint.retry"
					if epoch, ok := state["sceneEpoch"].(float64); ok {
						values["epoch"] = epoch + 1
					}
				}
				dispatch(game.Event{ID: "perturb/recovery", Type: kind, Data: values}, "", "", nil)
			}
		}
		recorded := seed.Events[index]
		// Preserve original issue timestamps for command comparison. Absolute
		// event timestamps/deadlines stay in their original event data.
		if len(recorded.Commands) > 0 {
			now = recorded.Commands[0].IssuedAtUnixMilli
		}
		event := copyJSON(recorded.Event)
		before := run.Snapshot().State
		result.before = append(result.before, copyJSON(before))
		rebindCurrentScope := name == "fresh-id-current-scope-continuation" ||
			((name == "observation-restart-readmit" || name == "death-personal-respawn" || name == "death-checkpoint-retry") && position >= at)
		if rebindCurrentScope && index < len(baselineBefore) {
			// Rebind only fields that were current in the original baseline.
			// Deliberately stale/foreign negative fixtures retain their old values.
			for _, binding := range []struct{ field, key string }{
				{"scene", "scene"}, {"epoch", "sceneEpoch"}, {"observationEpoch", "observationEpoch"},
			} {
				field, key := binding.field, binding.key
				original, exists := event.Data[field]
				originalCurrent, existedBefore := baselineBefore[index][key]
				if exists && existedBefore && original != nil && reflect.DeepEqual(original, originalCurrent) {
					event.Data[field] = before[key]
					if !reflect.DeepEqual(original, before[key]) {
						result.ScopeRebindings = append(result.ScopeRebindings, ScopeRebinding{EventID: event.ID, Field: field, Original: original, Current: before[key]})
					}
				}
			}
		}
		dispatch(event, recorded.Error, recorded.StateSHA256, recorded.Commands)
		if name == "baseline" && recorded.SnapshotSHA256 != "" {
			snapshot, _ := json.Marshal(run.Snapshot())
			if digest(snapshot) != recorded.SnapshotSHA256 {
				result.BaselineSnapshotMismatches++
				result.BaselineMismatchDetails = append(result.BaselineMismatchDetails, "snapshot after "+event.ID+"/"+event.Type)
			}
		}
		if name == "same-id-retransmit-every-event" {
			dispatch(event, recorded.Error, "", nil)
		}
		if (name == "fresh-id-semantic-duplicates" || name == "fresh-id-current-scope-continuation") && event.Type != "activity.created" {
			event.ID = "fresh/" + event.ID
			dispatch(event, recorded.Error, "", nil)
		}
		if name == "durable-reopen-every-event" {
			run, err = openRun()
			if err != nil {
				return result, err
			}
		}
	}
	if err := applyOperations(len(seed.Events)); err != nil {
		return result, err
	}
	if operationIndex != len(seed.Operations) {
		return result, fmt.Errorf("runtime operations have invalid or unordered event positions")
	}
	final := run.Snapshot()
	state, _ := json.Marshal(final.State)
	result.StateEqualsSeed = len(seed.Events) > 0 && digest(state) == seed.Events[len(seed.Events)-1].StateSHA256
	result.FinalPhase = final.State["phase"]
	result.Completed = final.State["completed"] == true
	result.finalPending = final.Pending
	result.finalReceipts = copyJSON(store.receipts)
	if result.CompletionCommands > 1 || result.ResultsCommands > 1 {
		result.PropertyFailures = append(result.PropertyFailures, "more than one mission completion or Results command in one launch")
	}
	result.ExecutionStates = len(result.stateHashes)
	for kind := range eventTypes {
		result.EventTypes = append(result.EventTypes, kind)
	}
	sort.Strings(result.EventTypes)
	return result, nil
}

func reachedScriptGoal(trial ReplayTrial) bool {
	return trial.CompletionCommands > 0 || trial.FinalPhase == "postgame"
}

func seedScore(seed Seed) int {
	score := len(seed.Events)
	for _, event := range seed.Events {
		for _, command := range event.Commands {
			if command.Type == "activity.complete" {
				score += 100000
			}
		}
	}
	return score
}

func sameCommands(left, right []game.Command) bool {
	// Empty and nil vectors both mean no output. Every command field remains
	// exact, including identity, arguments, deadlines and original issue time.
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if !reflect.DeepEqual(left[index], right[index]) {
			return false
		}
	}
	return true
}

func sameDrainAttempts(left, right []DrainAttempt) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if !reflect.DeepEqual(left[index], right[index]) {
			return false
		}
	}
	return true
}

func changedStateFields(before, after map[string]any) []string {
	keys := map[string]bool{}
	for key := range before {
		keys[key] = true
	}
	for key := range after {
		keys[key] = true
	}
	var changed []string
	for key := range keys {
		oldValue, oldExists := before[key]
		newValue, newExists := after[key]
		if oldExists != newExists || !reflect.DeepEqual(oldValue, newValue) {
			changed = append(changed, key)
		}
	}
	sort.Strings(changed)
	return changed
}

func perturbationPrerequisite(name string, at int, before []map[string]any, events []RecordedEvent) string {
	if name == "adjacent-reorder" {
		if at < 0 || at+1 >= len(events) || at+1 >= len(before) || events[at].Event.Type != "strike.scene.ready" {
			return ""
		}
		// A report emitted only after the destination is admitted cannot precede
		// the Ready input that establishes its scene/epoch. This is a producer
		// ordering constraint, not a claim about the physical route.
		for field, key := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
			value, exists := events[at+1].Event.Data[field]
			if exists && value != nil && reflect.DeepEqual(value, before[at+1][key]) && !reflect.DeepEqual(value, before[at][key]) {
				return "following report requires destination scene/epoch established by preceding Ready"
			}
		}
		return ""
	}
	if name != "observation-restart-readmit" && name != "death-personal-respawn" && name != "death-checkpoint-retry" {
		return ""
	}
	if at <= 0 || at >= len(before) {
		return "no initialized prefix before the proposed lifecycle perturbation"
	}
	state := before[at]
	scene, hasScene := state["scene"].(string)
	epoch, hasEpoch := state["sceneEpoch"].(float64)
	if !hasScene || scene == "" || !hasEpoch || epoch <= 0 || state["phase"] == "loading" {
		return "no nonempty initialized scene/epoch; custom adapter lifecycle is not modeled"
	}
	return ""
}

func digest(value []byte) string { sum := sha256.Sum256(value); return hex.EncodeToString(sum[:]) }
