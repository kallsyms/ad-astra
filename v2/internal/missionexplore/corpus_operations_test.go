package missionexplore

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func operationControlSeed(t *testing.T) Seed {
	t.Helper()
	definition := game.Definition{
		Activity: "operation-control",
		Source: `(function(ctx) {
            var calls = 0;
            ctx.on("activity.created", function() {
                ctx.state.phase = "playing";
                ctx.emit("objective.activate", {id:"first"});
                ctx.emit("objective.activate", {id:"second"});
            });
            ctx.on("tick", function() { ctx.state.calls = ++calls; });
            ctx.on("finish", function() {
                if (ctx.state.completed) return;
                ctx.state.phase = "postgame";
                ctx.state.completed = true;
                ctx.emit("activity.complete", {id:"done"});
            });
        })`,
		Commands: []game.CommandCapability{
			{Type: "objective.activate", Names: []string{"first", "second"}},
			{Type: "activity.complete", Names: []string{"done"}},
		},
	}
	run, err := game.OpenDefinitionWithClock(t.Context(), "operation-instance", "owner", definition, newMemoryStore(),
		func() time.Time { return time.UnixMilli(1234567890000) })
	if err != nil {
		t.Fatal(err)
	}
	seed := Seed{Token: 1, Test: t.Name(), Definition: definition, Initial: run.Snapshot(), Passing: true}
	snapshotHash := func() string {
		snapshot, err := json.Marshal(run.Snapshot())
		if err != nil {
			t.Fatal(err)
		}
		return digest(snapshot)
	}
	send := func(kind string) {
		before := len(run.Snapshot().Pending)
		event := game.Event{ID: fmt.Sprintf("%s/%d", kind, len(seed.Events)), Type: kind}
		if err := run.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		snapshot := run.Snapshot()
		state, _ := json.Marshal(snapshot.State)
		seed.Events = append(seed.Events, RecordedEvent{Event: event, StateSHA256: digest(state),
			SnapshotSHA256: snapshotHash(), Commands: snapshot.Pending[before:]})
	}
	drain := func(failAt int) {
		operation := RecordedOperation{Kind: "drain", BeforeEvent: len(seed.Events)}
		err := run.Drain(t.Context(), func(command game.Command) error {
			attempt := DrainAttempt{Command: command}
			if len(operation.Attempts) == failAt {
				attempt.Error = "transport down"
			}
			operation.Attempts = append(operation.Attempts, attempt)
			if attempt.Error != "" {
				return errors.New(attempt.Error)
			}
			return nil
		})
		if err != nil {
			operation.Error = err.Error()
		}
		operation.SnapshotSHA256 = snapshotHash()
		seed.Operations = append(seed.Operations, operation)
	}
	send("activity.created")
	drain(1) // First delivery commits; the second remains pending after failure.
	send("tick")
	if err := run.Reload(t.Context(), definition.Source); err != nil {
		t.Fatal(err)
	}
	seed.Operations = append(seed.Operations, RecordedOperation{Kind: "reload", BeforeEvent: len(seed.Events),
		Source: definition.Source, SnapshotSHA256: snapshotHash()})
	send("tick")
	send("finish")
	drain(-1)
	return seed
}

func TestCorpusReplaysPartialDrainReloadAndTrailingDelivery(t *testing.T) {
	seed := operationControlSeed(t)
	trial, err := ReplayBaseline(t.Context(), seed, nil)
	if err != nil {
		t.Fatal(err)
	}
	if trial.BaselineStateMismatches != 0 || trial.BaselineCommandMismatches != 0 || trial.BaselineSnapshotMismatches != 0 || trial.BaselineOperationMismatches != 0 || len(trial.UnexpectedErrors) != 0 {
		t.Fatal("original runtime operations did not replay exactly", trial)
	}
	if len(trial.finalPending) != 0 || trial.CompletionCommands != 1 || trial.Operations != 3 {
		t.Fatal("delivered completion was lost or output remained pending", trial)
	}
	result, err := ExploreCorpus(t.Context(), "control", seed.Definition, Collection{Seeds: []Seed{seed}}, CorpusLimits{Seeds: 1, Dispatches: 100})
	if err != nil || len(result.Failures) != 0 || !result.CompletionReached {
		t.Fatal("mandatory retransmit/reopen changed the operation contract", result, err)
	}
}

func TestCorpusOmittedDrainCannotHideBehindEqualState(t *testing.T) {
	seed := operationControlSeed(t)
	seed.Operations = seed.Operations[1:2] // Keep Reload; deliberately omit both Drains.
	trial, err := ReplayBaseline(t.Context(), seed, nil)
	if err != nil {
		t.Fatal(err)
	}
	if trial.BaselineStateMismatches != 0 || trial.BaselineCommandMismatches != 0 || trial.BaselineSnapshotMismatches == 0 || len(trial.finalPending) == 0 {
		t.Fatal("omitted delivery was concealed by state/emission equality", trial)
	}
}

func TestCorpusOmittedReloadLosesClosureReset(t *testing.T) {
	seed := operationControlSeed(t)
	seed.Operations = append(seed.Operations[:1], seed.Operations[2:]...)
	trial, err := ReplayBaseline(t.Context(), seed, nil)
	if err != nil {
		t.Fatal(err)
	}
	if trial.BaselineStateMismatches == 0 || trial.BaselineSnapshotMismatches == 0 || trial.StateEqualsSeed {
		t.Fatal("omitted Reload lost no observable closure behavior", trial)
	}
}

func TestCorpusRejectsChangedReloadSource(t *testing.T) {
	seed := operationControlSeed(t)
	seed.Operations[1].Source += " // changed policy"
	eligible, rejected := CanonicalSeeds(seed.Definition, Collection{Seeds: []Seed{seed}})
	if len(eligible) != 0 || rejected["noncanonical-reload-source"] != 1 {
		t.Fatal("changed policy after cold Open qualified as canonical", rejected)
	}
}

func TestCorpusDrainAttemptRetainsExactCommandTimeAndIdentity(t *testing.T) {
	seed := operationControlSeed(t)
	seed.Operations[0].Attempts[0].Command.IssuedAtUnixMilli++
	trial, err := ReplayBaseline(t.Context(), seed, nil)
	if err != nil {
		t.Fatal(err)
	}
	if trial.BaselineOperationMismatches != 1 || trial.BaselineSnapshotMismatches != 0 || trial.BaselineStateMismatches != 0 {
		t.Fatal("changed delivered command time was ignored", trial)
	}
}

func TestCorpusReorderProvenanceSurvivesSkippedCandidate(t *testing.T) {
	handlers := `
        ctx.on("activity.created", function() { ctx.state.scene = ""; ctx.state.sceneEpoch = 0; });
        ctx.on("strike.scene.ready", function() { ctx.state.scene = "room"; ctx.state.sceneEpoch = 1; });
    `
	seed := recordedControlSeed(t, handlers, "activity.created", "strike.scene.ready", "strike.actor.killed", "strike.trigger", "tick")
	seed.Events[2].Event.Data = map[string]any{"scene": "room", "epoch": float64(1)}
	result, err := ExploreCorpus(t.Context(), "control", seed.Definition, Collection{Seeds: []Seed{seed}},
		CorpusLimits{Seeds: 1, Dispatches: 100, Reorders: 3})
	if err != nil {
		t.Fatal(err)
	}
	var reordered []ReplayTrial
	for _, trial := range result.Trials {
		if trial.Name == "adjacent-reorder" {
			reordered = append(reordered, trial)
		}
	}
	if len(reordered) != 2 || len(result.SkippedPerturbations) != 1 {
		t.Fatal("destination prerequisite did not skip the first candidate", result)
	}
	if reordered[0].PerturbationAt != 2 || len(reordered[0].SwappedEvents) != 2 ||
		reordered[0].SwappedEvents[0].ID != seed.Events[2].Event.ID || reordered[0].SwappedEvents[1].ID != seed.Events[3].Event.ID ||
		reordered[1].PerturbationAt != 3 {
		t.Fatal("skipped candidate shifted reported reorder identity", reordered)
	}
}

func TestCorpusCurrentScopeContinuationKeepsOriginalStaleNegative(t *testing.T) {
	definition := game.Definition{Activity: "scope-control", Source: `(function(ctx) {
        ctx.on("activity.created", function() {
            ctx.state.phase = "playing"; ctx.state.scene = "room";
            ctx.state.sceneEpoch = 1; ctx.state.observationEpoch = 0;
        });
        ctx.on("strike.observation.restarted", function() { ctx.state.observationEpoch++; });
        ctx.on("stale", function(event) {
            if (event.observationEpoch === ctx.state.observationEpoch) ctx.state.staleAdvanced = true;
        });
        ctx.on("finish", function(event) {
            if (event.observationEpoch !== ctx.state.observationEpoch || ctx.state.completed) return;
            ctx.state.phase = "postgame"; ctx.state.completed = true;
            ctx.emit("activity.complete", {id:"done"});
        });
    })`, Commands: []game.CommandCapability{{Type: "activity.complete", Names: []string{"done"}}}}
	run, err := game.OpenDefinitionWithClock(t.Context(), "scope-instance", "owner", definition, nil,
		func() time.Time { return time.UnixMilli(1234567890000) })
	if err != nil {
		t.Fatal(err)
	}
	seed := Seed{Token: 1, Test: t.Name(), Definition: definition, Initial: run.Snapshot(), Passing: true}
	for index, event := range []game.Event{
		{Type: "activity.created"}, {Type: "strike.observation.restarted"},
		{Type: "stale", Data: map[string]any{"observationEpoch": 0}},
		{Type: "finish", Data: map[string]any{"observationEpoch": 1}},
	} {
		event.ID = fmt.Sprint(index)
		before := len(run.Snapshot().Pending)
		if err := run.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		snapshot := run.Snapshot()
		state, _ := json.Marshal(snapshot.State)
		seed.Events = append(seed.Events, RecordedEvent{Event: copyJSON(event), StateSHA256: digest(state), Commands: snapshot.Pending[before:]})
	}
	result, err := ExploreCorpus(t.Context(), "scope", definition, Collection{Seeds: []Seed{seed}}, CorpusLimits{Seeds: 1, Dispatches: 100})
	if err != nil || len(result.Failures) != 0 {
		t.Fatal(result, err)
	}
	var raw, continued *ReplayTrial
	for index := range result.Trials {
		trial := &result.Trials[index]
		if trial.Name == "fresh-id-semantic-duplicates" {
			raw = trial
		}
		if trial.Name == "fresh-id-current-scope-continuation" {
			continued = trial
		}
	}
	if raw == nil || continued == nil || reachedScriptGoal(*raw) || !reachedScriptGoal(*continued) {
		t.Fatal("raw stale suffix or distinct continuation was lost", result)
	}
	if len(continued.ScopeRebindings) != 1 || continued.ScopeRebindings[0].EventID != "3" || continued.ScopeRebindings[0].Field != "observationEpoch" {
		t.Fatal("original stale input was rebound or current follow-up was missed", continued)
	}
}
