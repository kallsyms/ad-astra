package missiondoors

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/missionexplore"
)

// The builder supplies synthetic domain inputs with the real runtime's current
// scope. Baseline fingerprints check replay fidelity; the independent contract
// and withheld-command mutation supply the behavioral assertion.
type seedBuilder struct {
	t    *testing.T
	run  *game.Instance
	seed missionexplore.Seed
}

func newSeedBuilder(t *testing.T, definition game.Definition) *seedBuilder {
	t.Helper()
	run, err := game.OpenDefinitionWithClock(t.Context(), "door-audit-control", "guardian", definition, nil, func() time.Time { return time.UnixMilli(1700000000000) })
	if err != nil {
		t.Fatal(err)
	}
	return &seedBuilder{t: t, run: run, seed: missionexplore.Seed{Token: 1, Test: t.Name(), Definition: definition, Initial: run.Snapshot(), Passing: true}}
}

func (builder *seedBuilder) send(kind string, data map[string]any) {
	builder.t.Helper()
	if data == nil {
		data = map[string]any{}
	}
	before := builder.run.Snapshot()
	for key, value := range map[string]any{"scene": before.State["scene"], "epoch": before.State["sceneEpoch"], "observationEpoch": before.State["observationEpoch"], "sequence": len(builder.seed.Events) + 1} {
		if _, exists := data[key]; !exists {
			data[key] = value
		}
	}
	event := game.Event{ID: fmt.Sprintf("control/%d", len(builder.seed.Events)+1), Type: kind, Data: data}
	if err := builder.run.Dispatch(builder.t.Context(), event); err != nil {
		builder.t.Fatal(err)
	}
	after := builder.run.Snapshot()
	state, err := json.Marshal(after.State)
	if err != nil {
		builder.t.Fatal(err)
	}
	builder.seed.Events = append(builder.seed.Events, missionexplore.RecordedEvent{Event: event, StateSHA256: Digest(state), Commands: after.Pending[len(before.Pending):]})
}

func sourceControl() []Source {
	return []Source{{Path: "control", SHA256: strings.Repeat("a", 64), Claim: "Test-only explicitly finite independent event prerequisite"}}
}

func auditSeed(t *testing.T, seed missionexplore.Seed, activity Activity) Result {
	t.Helper()
	result, err := AuditPolicy(t.Context(), seed.Definition, activity, missionexplore.Collection{Seeds: []missionexplore.Seed{seed}}, Limits{Seeds: 1, SearchStates: 16, SearchDispatches: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if result.VerifiedBaselines != 1 {
		t.Fatalf("baseline not verified: %+v", result.Trials)
	}
	return result
}

func finiteGate(initial string) Activity {
	return Activity{Kind: "door-control", ReviewStatus: "reviewed", Sources: sourceControl(), Gates: []Gate{{
		ID: "gate", InitialState: initial, ControllerKeys: []string{"control:4:1"},
		Commands:      []CommandRule{{Type: "encounter.activate", Args: map[string]any{"id": "release"}, State: "open"}, {Type: "encounter.activate", Args: map[string]any{"id": "close"}, State: "closed"}},
		FarSideEvents: []EventRule{{ID: "enter", Type: "enter", RequiresOpen: true, SourceKeys: []string{"control:29:2"}, SpatialBasis: "reviewed-source-route", Claim: "Explicit finite test fixture puts enter beyond gate"}},
	}}}
}

func TestDoorAuditCurrentStateInitialOpenAlternateRouteAndCloseBehind(t *testing.T) {
	definition := game.Definition{Activity: "door-control", Source: `(function(ctx) {
        ctx.on("release", function() { ctx.emit("encounter.activate", {id:"release"}); });
        ctx.on("close", function() { ctx.emit("encounter.activate", {id:"close"}); });
        ctx.on("enter", function() { ctx.state.entries = (ctx.state.entries || 0) + 1; });
        ctx.on("enter-close", function() { ctx.state.entries = (ctx.state.entries || 0) + 1; ctx.emit("encounter.activate", {id:"close"}); });
    })`, Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"release", "close"}}}}
	t.Run("initial-open", func(t *testing.T) {
		builder := newSeedBuilder(t, definition)
		builder.send("enter", nil)
		result := auditSeed(t, builder.seed, finiteGate("open"))
		if result.OpenChecks != 1 || result.OrderCandidates != 0 {
			t.Fatal(result)
		}
	})
	t.Run("alternate-route", func(t *testing.T) {
		builder := newSeedBuilder(t, definition)
		builder.send("enter", nil)
		activity := finiteGate("closed")
		activity.Gates[0].FarSideEvents[0].AlternateRoute = true
		result := auditSeed(t, builder.seed, activity)
		if result.OrderCandidates != 0 || result.Gates[0].AlternateChecks != 1 {
			t.Fatal(result)
		}
	})
	t.Run("close-overwrites-open-history", func(t *testing.T) {
		builder := newSeedBuilder(t, definition)
		builder.send("release", nil)
		builder.send("close", nil)
		builder.send("enter", nil)
		result := auditSeed(t, builder.seed, finiteGate("closed"))
		if result.OrderCandidates != 1 || result.OpenChecks != 0 {
			t.Fatal(result)
		}
	})
	t.Run("closes-behind-entry", func(t *testing.T) {
		builder := newSeedBuilder(t, definition)
		builder.send("release", nil)
		builder.send("enter-close", nil)
		activity := finiteGate("closed")
		activity.Gates[0].FarSideEvents[0].Type = "enter-close"
		result := auditSeed(t, builder.seed, activity)
		check := result.Trials[0].Checks[0]
		if result.OpenChecks != 1 || result.OrderCandidates != 0 || check.StateAfter != "closed" {
			t.Fatal(result)
		}
	})
}

func TestDoorTrackerDoesNotOpenFromEarnedFlagWithoutCommand(t *testing.T) {
	activity := finiteGate("closed")
	activity.Gates[0].StateRules = []StateRule{{WhenState: map[string]any{"earned": true}, State: "open"}}
	current := newTracker(activity)
	current.apply(activity, missionexplore.ReplayStep{Event: game.Event{Type: "earned"}, After: game.Snapshot{State: map[string]any{"earned": true}}})
	if current.gates["gate"].state != "closed" {
		t.Fatal("state flag replaced a missing projector command")
	}
}

func TestDoorAuditUnknownInputsAndMissingCoverageRemainUnresolved(t *testing.T) {
	definition := game.Definition{Activity: "door-control", Source: `(function(ctx) {
        ctx.on("enter", function() { ctx.state.entered = true; });
        ctx.on("ignored", function() {});
    })`, Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"release", "close"}}}}
	t.Run("unknown-current-state", func(t *testing.T) {
		builder := newSeedBuilder(t, definition)
		builder.send("enter", nil)
		result := auditSeed(t, builder.seed, finiteGate("unknown"))
		if result.UnknownChecks != 1 || result.OrderCandidates != 0 || result.OpenChecks != 0 {
			t.Fatal(result)
		}
	})
	t.Run("no-effect-is-not-open-pass", func(t *testing.T) {
		builder := newSeedBuilder(t, definition)
		builder.send("ignored", nil)
		activity := finiteGate("open")
		activity.Gates[0].FarSideEvents[0].Type = "ignored"
		result := auditSeed(t, builder.seed, activity)
		if result.OpenChecks != 0 || result.IgnoredNegatives != 1 || result.GatesWithoutExercisedChecks != 1 {
			t.Fatal(result)
		}
	})
	t.Run("one-pass-does-not-cover-other-gate", func(t *testing.T) {
		builder := newSeedBuilder(t, definition)
		builder.send("enter", nil)
		activity := finiteGate("open")
		activity.Gates = append(activity.Gates, Gate{ID: "unmodeled", InitialState: "closed", ControllerKeys: []string{"control:4:3"}})
		result := auditSeed(t, builder.seed, activity)
		if result.OpenChecks != 1 || result.GatesWithoutEventContracts != 1 || result.GatesWithoutExercisedChecks != 1 || result.Gates[1].Status != "unresolved-no-source-bound-event-contract" {
			t.Fatal(result)
		}
	})
}

func TestDoorTrackerPreservesReentryAndScopesCheckpointEligibility(t *testing.T) {
	activity := finiteGate("open")
	gate := &activity.Gates[0]
	gate.ResetScenes = []string{"engineering"}
	gate.ResetWhenState = map[string]any{"phase": "servitors"}
	gate.ResetPolicy = "initial"
	gate.InitialState = "closed"
	current := newTracker(activity)
	current.gates["gate"].state = "open"
	step := missionexplore.ReplayStep{Event: game.Event{Type: "strike.scene.ready"}, Before: game.Snapshot{State: map[string]any{"scene": "engineering", "phase": "travel", "sceneEpoch": 1}}, After: game.Snapshot{State: map[string]any{"scene": "engineering", "phase": "travel", "sceneEpoch": 2}}}
	current.apply(activity, step)
	if current.gates["gate"].state != "open" {
		t.Fatal("ordinary scene-ready invented a constructor reset")
	}
	step.Event.Type = "strike.checkpoint.retry"
	// An ineligible retry has no effect in the actual script.
	step.After = step.Before
	current.apply(activity, step)
	if current.gates["gate"].state != "open" {
		t.Fatal("ineligible synthetic checkpoint reset completed engineering authority")
	}
	step.Before.State["phase"] = "servitors"
	step.After = game.Snapshot{State: map[string]any{"scene": "engineering", "phase": "servitors", "sceneEpoch": 2}}
	current.apply(activity, step)
	if current.gates["gate"].state != "closed" {
		t.Fatal("reviewed eligible reset failed to close active gate")
	}
	current.gates["gate"].state = "open"
	step.Before.State["scene"] = "ruins"
	current.apply(activity, step)
	if current.gates["gate"].state != "open" {
		t.Fatal("checkpoint in another scene reset upstream gate")
	}
}

func TestEffectiveRetryOutsideReviewedPhaseCannotReuseAuthority(t *testing.T) {
	activity := finiteGate("open")
	activity.Gates[0].ResetScenes = []string{"engineering"}
	activity.Gates[0].ResetWhenState = map[string]any{"phase": "servitors"}
	activity.Gates[0].ResetPolicy = "initial"
	current := newTracker(activity)
	current.apply(activity, missionexplore.ReplayStep{
		Event:  game.Event{Type: "strike.checkpoint.retry"},
		Before: game.Snapshot{State: map[string]any{"scene": "engineering", "phase": "travel", "sceneEpoch": 1}},
		After:  game.Snapshot{State: map[string]any{"scene": "engineering", "phase": "travel", "sceneEpoch": 2}},
	})
	if gate := current.gates["gate"]; gate.state != "unknown" || !gate.resetUnknown || !gate.resetGap {
		t.Fatal("effective retry in newly supported phase reused prior authority", gate)
	}
}

func TestCurrentBlackGardenMappingRejectsMusicAndActorRecovery(t *testing.T) {
	contracts, err := Load("testdata/story-doors.json")
	if err != nil {
		t.Fatal(err)
	}
	var activity Activity
	for _, row := range contracts {
		if row.Kind == "black-garden" {
			activity = row
		}
	}
	if len(activity.Gates) == 0 {
		t.Fatal("missing real Black Garden contract")
	}
	activity.Gates = activity.Gates[:1]
	activity.Gates[0].InitialState = "closed"
	current := newTracker(activity)
	step := missionexplore.ReplayStep{After: game.Snapshot{State: map[string]any{"scene": "valley", "gateGuardsCleared": true}}}
	for _, name := range []string{"music/garden", "presentation/seq_dialog_valley_teleport", "recover-actor/cyclops"} {
		step.Commands = []game.Command{{Type: "encounter.activate", Objective: name}}
		current.apply(activity, step)
		if current.gates[activity.Gates[0].ID].state != "closed" {
			t.Fatalf("%s borrowed earned flag as door authority", name)
		}
	}
	// Preserve the historical false pass: a wildcard applies the snapshot gate
	// rule to music even though blackGardenEffects returns before population.
	legacy := activity
	legacy.Gates = append([]Gate(nil), activity.Gates...)
	legacy.Gates[0].Commands = append([]CommandRule(nil), activity.Gates[0].Commands...)
	legacy.Gates[0].Commands[0].Objectives = nil
	old := newTracker(legacy)
	step.Commands = []game.Command{{Type: "encounter.activate", Objective: "music/garden"}}
	old.apply(legacy, step)
	if old.gates[legacy.Gates[0].ID].state != "open" {
		t.Fatal("historical wildcard false-pass control no longer reproduced")
	}
	t.Log("historical wildcard: music/garden falsely opened valley gate; current explicit mapping keeps it closed")
	step.Commands = []game.Command{{Type: "encounter.activate", Objective: "gate"}}
	current.apply(activity, step)
	if current.gates[activity.Gates[0].ID].state != "open" {
		t.Fatal("actual gameplay projector opportunity did not open gate")
	}
}

func TestDefinitionValidationRejectsObsoleteCommandName(t *testing.T) {
	activity := finiteGate("closed")
	definition := game.Definition{Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"release", "close"}}}}
	if err := ValidateDefinition(definition, activity); err != nil {
		t.Fatal(err)
	}
	activity.Gates[0].Commands[0].Objectives = []string{"obsolete-release"}
	if err := ValidateDefinition(definition, activity); err == nil {
		t.Fatal("obsolete command mapping was accepted")
	}
}

func TestRegicideCohortRetirementCannotPublishDoorRestore(t *testing.T) {
	contracts, err := Load("testdata/story-doors.json")
	if err != nil {
		t.Fatal(err)
	}
	var activity Activity
	for _, row := range contracts {
		if row.Kind == "regicide" {
			activity = row
		}
	}
	if len(activity.Gates) == 0 {
		t.Fatal("missing Regicide source contract")
	}
	activity.Gates = activity.Gates[:1]
	activity.Gates[0].InitialState = "closed"
	current := newTracker(activity)
	step := missionexplore.ReplayStep{After: game.Snapshot{State: map[string]any{"scene": "mausoleum", "wallReached": true}}, Commands: []game.Command{{Type: "encounter.activate", Objective: "strike.retire-cleared"}}}
	current.apply(activity, step)
	if current.gates[activity.Gates[0].ID].state != "closed" {
		t.Fatal("cohort retirement bypassed adapter interception and opened gate")
	}
	step.Commands[0].Objective = "restore"
	current.apply(activity, step)
	if current.gates[activity.Gates[0].ID].state != "open" {
		t.Fatal("actual Regicide restore was not projected")
	}
}

func TestUnscopedCheckpointCannotReuseHistoricalOpenAsCurrentAuthority(t *testing.T) {
	activity := finiteGate("open")
	current := newTracker(activity)
	step := missionexplore.ReplayStep{
		Event:  game.Event{Type: "strike.checkpoint.retry"},
		Before: game.Snapshot{State: map[string]any{"scene": "arena", "sceneEpoch": 1}},
		After:  game.Snapshot{State: map[string]any{"scene": "arena", "sceneEpoch": 2}},
	}
	current.apply(activity, step)
	gate := current.gates["gate"]
	if !gate.resetGap || !gate.resetUnknown {
		t.Fatal("historical open retained without exposing unknown reset scope")
	}
	step.Event.Type = "release"
	step.Commands = []game.Command{{Type: "encounter.activate", Objective: "release"}}
	current.apply(activity, step)
	if gate.state != "open" || gate.resetUnknown || !gate.resetGap {
		t.Fatal("actual mapped restoration failed to restore current authority separately from persistent extraction gap")
	}
}

func TestDevilsRouteProducerUsesNextEpochRatherThanCurrentSensorEpoch(t *testing.T) {
	state := map[string]any{"phase": "reach_blast", "scene": "refinery", "sceneEpoch": float64(1)}
	event := game.Event{Type: "strike.route.arrived", Data: map[string]any{"id": "blast", "epoch": float64(2)}}
	if sourceScope(event, state) == "foreign-scene-or-lifetime" {
		t.Fatal("actual next-epoch arrival rejected as stale sensor")
	}
	event.Data["epoch"] = float64(1)
	if sourceScope(event, state) != "foreign-scene-or-lifetime" {
		t.Fatal("stale route epoch admitted")
	}
	event.Data["epoch"] = float64(3)
	if sourceScope(event, state) != "foreign-scene-or-lifetime" {
		t.Fatal("invented skipped producer epoch admitted")
	}
	event.Data["epoch"] = float64(2)
	event.Data["id"] = "lair"
	if sourceScope(event, state) != "foreign-scene-or-lifetime" {
		t.Fatal("foreign destination admitted")
	}
	event.Data["id"] = "blast"
	state["phase"] = "blast"
	if sourceScope(event, state) != "foreign-scene-or-lifetime" {
		t.Fatal("nonexistent producer phase admitted")
	}
	state["phase"] = "reach_blast"
	state["sceneEpoch"] = 1.5
	event.Data["epoch"] = 2.5
	if sourceScope(event, state) != "foreign-scene-or-lifetime" {
		t.Fatal("fractional scene lifetime admitted")
	}
	state["sceneEpoch"] = float64(1)
	event.Type = "strike.sensor.signal"
	event.Data = map[string]any{"scene": "refinery", "epoch": float64(2)}
	if sourceScope(event, state) != "foreign-scene-or-lifetime" {
		t.Fatal("route exception loosened ordinary sensor scope")
	}
}

func shadowSeed(t *testing.T, definition game.Definition) missionexplore.Seed {
	builder := newSeedBuilder(t, definition)
	builder.send("activity.created", nil)
	builder.send("activity.ready", nil)
	builder.send("strike.scene.ready", map[string]any{"id": "warrens"})
	for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
		builder.send("strike.squad", map[string]any{"name": name, "authorityGeneration": 7, "generation": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	actor := func(name string, sequence, vitality int) {
		builder.send("strike.actor", map[string]any{"name": name, "sequence": sequence, "authorityGeneration": 7, "generation": 7, "bodyVitality": vitality, "retired": false})
	}
	kill := func(name string) {
		builder.send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
	}
	actor("warrens-taniks", 1, 14)
	actor("warrens-taniks", 2, 6)
	builder.send("strike.scene.ready", map[string]any{"id": "ketch"})
	actor("eye-taniks", 1, 14)
	actor("eye-taniks", 2, 6)
	for _, name := range []string{"sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"} {
		builder.send("strike.squad", map[string]any{"name": name, "authorityGeneration": 7, "generation": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	kill("walker")
	actor("walker", 1, 0)
	kill("chase-taniks")
	actor("chase-taniks", 1, 0)
	builder.send("strike.trigger", map[string]any{"name": "final-room"})
	return builder.seed
}

func TestShadowActualScriptCircularGateMutation(t *testing.T) {
	contracts, err := Load("testdata/strike-doors.json")
	if err != nil {
		t.Fatal(err)
	}
	var activity Activity
	for _, contract := range contracts {
		if contract.Kind == "shadow-thief" {
			activity = contract
		}
	}
	if len(activity.Gates) == 0 {
		t.Fatal("Shadow source contract missing")
	}
	definition := game.ShadowThiefDefinition()
	baseline := auditSeed(t, shadowSeed(t, definition), activity)
	if baseline.OpenChecks == 0 || baseline.OrderCandidates != 0 {
		t.Fatal("correct upstream release not recognized", baseline)
	}
	anchor := `retireBoss(name, "chase-retreat");`
	if strings.Count(definition.Source, anchor) != 1 {
		t.Fatal("actual Shadow mutation anchor changed")
	}
	definition.Source = strings.Replace(definition.Source, anchor, `ctx.state.retreats[name] = true;`, 1)
	mutant := auditSeed(t, shadowSeed(t, definition), activity)
	if mutant.OrderCandidates != 1 {
		t.Fatal("withheld upstream release did not produce circular candidate", mutant)
	}
	var candidate *EventCheck
	for index := range mutant.Trials[0].Checks {
		check := &mutant.Trials[0].Checks[index]
		if check.Status == "same-event-circular-release-candidate" {
			candidate = check
		}
	}
	if candidate == nil || candidate.StateBefore != "closed" || candidate.StateAfter != "open" {
		t.Fatal("final-room-trigger → final-door-release ordering witness absent", mutant)
	}
	if candidate.Search == nil || candidate.Search.BlockedInputs == 0 || len(candidate.Search.ReleaseWitness) > 0 {
		t.Fatal("constrained finite suffix injected forbidden room input", candidate)
	}
	// The unconstrained baseline reaches final anyway; the source-independent
	// barrier is what makes this specific hypothetical starting-region cone fail.
	if mutant.Trials[0].CompletionCommands != 0 || mutant.Trials[0].BaselineVerified != true {
		t.Fatal(mutant)
	}
	limited, err := SearchRelease(t.Context(), definition, activity, shadowSeed(t, definition), *candidate, Limits{SearchStates: 8, SearchDispatches: 1})
	if err != nil || limited.ReplayDispatches > 1 || limited.Status != "bounded-search-frontier-unresolved" {
		t.Fatal("prefix exceeded bounded work", limited, err)
	}
}

func TestWarmindUpstreamClearSeparatesReducedFixtureFromEarnedEntry(t *testing.T) {
	contracts, err := Load("testdata/story-doors.json")
	if err != nil {
		t.Fatal(err)
	}
	var activity Activity
	for _, row := range contracts {
		if row.Kind == "warmind" {
			activity = row
		}
	}
	if len(activity.Gates) != 1 {
		t.Fatal("missing Warmind pipe-room contract")
	}
	build := func(clear bool) missionexplore.Seed {
		builder := newSeedBuilder(t, game.WarmindDefinition())
		builder.send("activity.created", nil)
		builder.send("activity.ready", nil)
		interact := func(sensor string) {
			builder.send("interaction.evidence", map[string]any{"incident": 2934})
			builder.send("interaction.evidence", map[string]any{"incident": 2805})
			builder.send("interaction.evidence", map[string]any{"sensor": sensor})
		}
		interact("sparrow_link")
		builder.send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
		interact("amplifier_ship")
		interact("amplifier_coast")
		if clear {
			builder.send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "sequence": 1, "state": 4})
			builder.send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "sequence": 2, "state": 2})
		}
		interact("skywatch_terminal")
		if builder.run.Snapshot().State["phase"] != "defend_wave_1" {
			t.Fatal("actual script did not accept terminal")
		}
		return builder.seed
	}
	reduced := auditSeed(t, build(false), activity)
	if reduced.OrderCandidates != 1 {
		t.Fatal("historical omitted upstream clear was not detected", reduced)
	}
	earned := auditSeed(t, build(true), activity)
	if earned.OrderCandidates != 0 || earned.OpenChecks != 1 {
		t.Fatal("earned upstream release did not precede terminal", earned)
	}
	t.Log("actual Warmind script accepts both synthetic terminal inputs; independent door audit rejects omitted upstream clear and accepts earned release")
}

func TestShrineMissingWisdomPublicationRemainsUnknown(t *testing.T) {
	contracts, err := Load("testdata/story-doors.json")
	if err != nil {
		t.Fatal(err)
	}
	var activity Activity
	for _, row := range contracts {
		if row.Kind == "shrine-oryx" {
			activity = row
		}
	}
	if len(activity.Gates) == 0 {
		t.Fatal("missing Shrine source contract")
	}
	build := func(ordinaryRoute bool) missionexplore.Seed {
		builder := newSeedBuilder(t, game.ShrineOryxDefinition())
		builder.send("activity.created", nil)
		builder.send("activity.ready", nil)
		builder.send("strike.scene.ready", map[string]any{"id": "gatehouse"})
		builder.send("strike.actor", map[string]any{"name": "frigoris", "sequence": 1, "authorityGeneration": 1, "generation": 1, "bodyVitality": 14, "retired": false})
		builder.send("strike.actor.killed", map[string]any{"name": "frigoris", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
		builder.send("strike.actor", map[string]any{"name": "frigoris", "sequence": 2, "authorityGeneration": 1, "generation": 1, "bodyVitality": 0, "retired": true})
		if builder.run.Snapshot().State["frigorisDefeated"] != true {
			t.Fatal("current-life Frigoris terminal did not earn onward travel")
		}
		if ordinaryRoute {
			builder.send("strike.scene.ready", map[string]any{"id": "route-14"})
			builder.send("strike.scene.ready", map[string]any{"id": "wisdom"})
		}
		builder.send("strike.scene.ready", map[string]any{"id": "shrine"})
		return builder.seed
	}
	omitted := auditSeed(t, build(false), activity)
	if omitted.UnknownChecks != 1 || omitted.OrderCandidates != 0 {
		t.Fatal("missing Wisdom publication was promoted to passage or a closed-door defect", omitted)
	}
	ordinary := auditSeed(t, build(true), activity)
	if ordinary.UnknownChecks != 0 || ordinary.OrderCandidates != 0 || ordinary.OpenChecks != 2 {
		t.Fatal("ordinary admitted route failed to restore each own-scene door", ordinary)
	}
}

func TestContractProvenanceAndGeometryIdentity(t *testing.T) {
	activity := finiteGate("closed")
	activity.Sources = nil
	if err := validateActivity(activity); err == nil {
		t.Fatal("required event accepted absent provenance")
	}
	activity = finiteGate("closed")
	activity.Gates[0].FarSideEvents[0].SpatialBasis = "closed-open-partition"
	if err := validateActivity(activity); err == nil {
		t.Fatal("partition accepted without fingerprint")
	}
	root := t.TempDir()
	path := filepath.Join(root, "evidence.json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	activity.Sources = []Source{{Path: "evidence.json", SHA256: Digest([]byte("{}")), Claim: "Fixture identity"}}
	if err := ValidateSources(root, []Activity{{Kind: "control", Sources: activity.Sources}}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{\"mutated\":true}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSources(root, []Activity{{Kind: "control", Sources: activity.Sources}}); err == nil {
		t.Fatal("mutated evidence fingerprint accepted")
	}
	geometry := Geometry{DeviceGroup: "door", PhysicalTemplate: "template", PlacementTable: "table", PlacementRow: 1}
	gate := activity.Gates[0]
	gate.Geometry = &geometry
	rule := gate.FarSideEvents[0]
	rule.ScenarioScope = "south-origin"
	yes := true
	report := GeometryReport{Activity: activity.Kind, Gates: []GeometryGate{{ID: gate.ID, ControllerKeys: gate.ControllerKeys, Geometry: &geometry, Events: []GeometryEvent{{ContractEventID: rule.ID, ScenarioScope: rule.ScenarioScope, SourceKeys: rule.SourceKeys, RequiresOpen: &yes}}}}}
	if !partitionSupports(report, activity.Kind, gate, rule) {
		t.Fatal("exact scoped geometry identity rejected")
	}
	report.Gates[0].Events[0].ScenarioScope = "north-origin"
	if partitionSupports(report, activity.Kind, gate, rule) {
		t.Fatal("unrelated starting-region geometry qualified barrier")
	}
	report.Gates[0].Events[0].ScenarioScope = rule.ScenarioScope
	wrong := geometry
	wrong.PlacementRow = 2
	report.Gates[0].Geometry = &wrong
	if partitionSupports(report, activity.Kind, gate, rule) {
		t.Fatal("wrong physical placed instance qualified barrier")
	}
}

func TestGeometryModelSourceMutationInvalidatesReport(t *testing.T) {
	root := t.TempDir()
	writeFixture := func(name, content string) Source {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return Source{Path: name, SHA256: Digest([]byte(content))}
	}
	input := writeFixture("scene.json", "{}")
	model := writeFixture("placed-model.json", `{"template":"fixture"}`)
	release := writeFixture("projector.go", "fixture release mapping")
	report := GeometryReport{Version: 1, Activity: "door-control", Tier: Assumption, InputSources: map[string]Source{"scene": input}, Gates: []GeometryGate{{ID: "gate", ModelSource: model, ReleaseSources: []Source{release}}}}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "report.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadGeometry(root, "report.json"); err != nil {
		t.Fatal(err)
	}
	writeFixture(model.Path, `{"template":"different-placement"}`)
	if _, err := LoadGeometry(root, "report.json"); err == nil {
		t.Fatal("stale placed-model receipt accepted despite unchanged four main input sources")
	}
}

func TestReviewedRosterContractCoverageAndFingerprints(t *testing.T) {
	contracts, err := Load("testdata/strike-doors.json", "testdata/story-doors.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(contracts) != 53 {
		t.Fatalf("current gameplay contract roster: %d, expected 53", len(contracts))
	}
	if err := ValidateSources("../../..", contracts); err != nil {
		t.Fatal(err)
	}
}
