package missionexplore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func recordedControlSeed(t *testing.T, lateHandler string, eventTypes ...string) Seed {
	t.Helper()
	definition := game.Definition{
		Activity: "corpus-control",
		Source: `(function(ctx) {
            ctx.on("activity.created", function() { ctx.state.phase = "playing"; });
            ctx.on("finish", function() {
                if (ctx.state.completed) return;
                ctx.state.completed = true;
                ctx.state.phase = "postgame";
                ctx.emit("activity.complete", {id:"original"});
            });
            ` + lateHandler + `
        })`,
		Commands: []game.CommandCapability{{Type: "activity.complete", Names: []string{"original", "wrong"}}},
	}
	run, err := game.OpenDefinitionWithClock(t.Context(), "original-instance", "original-owner", definition, nil,
		func() time.Time { return time.UnixMilli(1234567890000) })
	if err != nil {
		t.Fatal(err)
	}
	seed := Seed{Token: 1, Test: t.Name(), Definition: definition, Initial: run.Snapshot(), Passing: true}
	for index, kind := range eventTypes {
		before := len(run.Snapshot().Pending)
		event := game.Event{ID: fmt.Sprintf("%s/%d", kind, index), Type: kind}
		if err := run.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		snapshot := run.Snapshot()
		state, err := json.Marshal(snapshot.State)
		if err != nil {
			t.Fatal(err)
		}
		seed.Events = append(seed.Events, RecordedEvent{
			Event: event, StateSHA256: digest(state), Commands: snapshot.Pending[before:],
		})
	}
	return seed
}

func TestCorpusComparesEmittedCommandsWithoutStateChange(t *testing.T) {
	seed := recordedControlSeed(t, "", "activity.created", "finish")
	seed.Events[1].Commands[0].Objective = "wrong"
	result, err := ExploreCorpus(t.Context(), "control", seed.Definition, Collection{Seeds: []Seed{seed}},
		CorpusLimits{Seeds: 1, Dispatches: 100, Reorders: 0})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trials) != 1 || result.Trials[0].BaselineStateMismatches != 0 || result.Trials[0].BaselineCommandMismatches != 1 || len(result.Failures) == 0 {
		t.Fatal("state-only equality concealed the changed command", result)
	}
	if result.CompletionReached || result.VerifiedBaselines != 0 {
		t.Fatal("failed baseline inflated completion coverage", result)
	}
}

func TestCorpusPreservesOutboxAndReceiptsAcrossRetransmitAndReopen(t *testing.T) {
	seed := recordedControlSeed(t, "", "activity.created", "finish")
	result, err := ExploreCorpus(t.Context(), "control", seed.Definition, Collection{Seeds: []Seed{seed}},
		CorpusLimits{Seeds: 1, Dispatches: 100, Reorders: 0})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failures) != 0 || !result.CompletionReached {
		t.Fatal(result)
	}
	checked := 0
	for _, trial := range result.Trials {
		if trial.Name == "same-id-retransmit-every-event" || trial.Name == "durable-reopen-every-event" {
			checked++
			if !trial.StateEqualsSeed || !trial.OutboxEqualsBaseline || !trial.ReceiptsEqualBaseline || trial.CompletionCommands != 1 {
				t.Fatal("durable state or exact pending output changed", trial)
			}
		}
	}
	if checked != 2 {
		t.Fatal("both durable perturbations did not run", result)
	}
}

func TestCorpusRejectsChangedVariantScriptAndRestoredPrefix(t *testing.T) {
	seed := recordedControlSeed(t, "", "activity.created", "finish")
	variant := copyJSON(seed)
	variant.Token = 2
	variant.Definition.ActivityHash = 123
	variant.Initial.ActivityHash = 123
	mutant := copyJSON(seed)
	mutant.Token = 3
	mutant.Definition.Source += " // intentionally different source"
	restored := copyJSON(seed)
	restored.Token = 4
	restored.Initial.Revision = 1
	result, err := ExploreCorpus(t.Context(), "control", seed.Definition,
		Collection{Seeds: []Seed{variant, mutant, restored}}, CorpusLimits{Seeds: 1, Dispatches: 100})
	if err != nil {
		t.Fatal(err)
	}
	for _, reason := range []string{"different-activity-hash", "noncanonical-script", "restored-or-preinitialized-prefix"} {
		if result.Rejected[reason] != 1 {
			t.Fatal("noncanonical seed qualified", reason, result)
		}
	}
	if result.CandidateSeeds != 0 || len(result.Trials) != 0 {
		t.Fatal(result)
	}
}

func TestCorpusContinuesCheckingAfterTerminal(t *testing.T) {
	seed := recordedControlSeed(t, `ctx.on("late", function() { ctx.state.completed = false; });`,
		"activity.created", "finish", "late")
	trial, err := replaySeed(t.Context(), seed, "baseline", -1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if trial.Dispatches != 3 || len(trial.PropertyFailures) != 1 || !strings.Contains(trial.PropertyFailures[0], "cleared terminal") {
		t.Fatal("terminal early exit concealed a late regression", trial)
	}
}

func TestCollectionFingerprintsRejectCurrentSourceDrift(t *testing.T) {
	root := t.TempDir()
	sources := map[string]string{
		"v2/internal/game/runtime.go": "observed runtime", "tools/collect_mission_domain_seeds.py": "observed collector",
	}
	for name, value := range sources {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	collection := Collection{RuntimeSHA256: digest([]byte(sources["v2/internal/game/runtime.go"])),
		CollectorSHA256: digest([]byte(sources["tools/collect_mission_domain_seeds.py"]))}
	if err := ValidateCollectionSources(root, collection); err != nil {
		t.Fatal(err)
	}
	collection.CollectorSHA256 = strings.Repeat("0", 64)
	if err := ValidateCollectionSources(root, collection); err == nil {
		t.Fatal("collector drift accepted")
	}
	collection.CollectorSHA256 = digest([]byte(sources["tools/collect_mission_domain_seeds.py"]))
	collection.RuntimeSHA256 = strings.Repeat("0", 64)
	if err := ValidateCollectionSources(root, collection); err == nil {
		t.Fatal("runtime drift accepted")
	}
}

func TestCorpusDoesNotFabricateRestartBeforeCreation(t *testing.T) {
	seed := recordedControlSeed(t, "", "activity.created")
	result, err := ExploreCorpus(t.Context(), "control", seed.Definition, Collection{Seeds: []Seed{seed}},
		CorpusLimits{Seeds: 1, Dispatches: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.SkippedPerturbations) != 3 {
		t.Fatal("uninitialized lifecycle inputs were fabricated", result)
	}
	for _, trial := range result.Trials {
		if trial.Name == "observation-restart-readmit" || trial.Name == "death-personal-respawn" || trial.Name == "death-checkpoint-retry" {
			t.Fatal("invalid lifecycle variant ran", trial)
		}
	}
}

func TestCorpusReorderRetainsDestinationAdmissionPrerequisite(t *testing.T) {
	events := []RecordedEvent{
		{Event: game.Event{Type: "strike.scene.ready", Data: map[string]any{"id": "hold"}}},
		{Event: game.Event{Type: "strike.actor.killed", Data: map[string]any{"scene": "hold", "epoch": float64(1)}}},
	}
	before := []map[string]any{
		{"scene": "", "sceneEpoch": float64(0)},
		{"scene": "hold", "sceneEpoch": float64(1)},
	}
	if reason := perturbationPrerequisite("adjacent-reorder", 0, before, events); reason == "" {
		t.Fatal("new-scene report was permitted before the input admitting that scene")
	}
	events[1].Event.Data = map[string]any{"scene": "", "epoch": float64(0)}
	if reason := perturbationPrerequisite("adjacent-reorder", 0, before, events); reason != "" {
		t.Fatal("an already-produced source-scene report was incorrectly excluded", reason)
	}
}

func TestCorpusLabelsInjectedNoOpSeparatelyFromRecovery(t *testing.T) {
	handlers := `
        ctx.on("activity.created", function() { ctx.state.scene = "room"; ctx.state.sceneEpoch = 1; });
        ctx.on("combat.report", function() { ctx.state.interrupted = true; });
        ctx.on("player.respawned", function() { ctx.state.interrupted = false; });
    `
	seed := recordedControlSeed(t, handlers, "activity.created", "tick", "finish")
	result, err := ExploreCorpus(t.Context(), "control", seed.Definition, Collection{Seeds: []Seed{seed}},
		CorpusLimits{Seeds: 1, Dispatches: 100})
	if err != nil {
		t.Fatal(err)
	}
	if result.InterruptionClearEffects != 1 || result.NoEffectInjections == 0 {
		t.Fatal("no-op callbacks were reported as recovery", result)
	}
	for _, kind := range result.BaselineEventTypes {
		if kind == "combat.report" || kind == "player.respawned" || kind == "strike.checkpoint.retry" {
			t.Fatal("injected input inflated baseline coverage", result.BaselineEventTypes)
		}
	}
}
