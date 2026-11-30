package missionconstraints

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func reviewedModel(t *testing.T, activity string) Model {
	t.Helper()
	models, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, model := range models {
		if model.Activity == activity {
			return model
		}
	}
	t.Fatalf("missing model %s", activity)
	return Model{}
}

func observed(value any, evidence string) Fact {
	return Fact{Value: value, Tier: Proven, Evidence: []string{evidence}}
}

func TestValidateSourcesDetectsDigestMismatch(t *testing.T) {
	root := t.TempDir()
	evidencePath := filepath.Join(root, "evidence.json")
	content := []byte(`{"fixture":true}`)
	if err := os.WriteFile(evidencePath, content, 0600); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(content))
	models := []Model{{
		Activity: "synthetic",
		Actions: []Action{{
			ID: "synthetic:check",
			Evidence: []Evidence{{
				Path:   "evidence.json",
				SHA256: digest,
				Tier:   Proven,
				Claim:  "synthetic evidence fixture",
			}},
		}},
	}}
	if err := ValidateSources(root, models); err != nil {
		t.Fatal(err)
	}
	// A source name alone cannot silently accept changed evidence.
	models[0].Actions[0].Evidence[0].SHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
	if ValidateSources(root, models) == nil {
		t.Fatal("changed source digest was accepted")
	}
}

func TestLifetimeIdentityComparisonPreservesUint64(t *testing.T) {
	action := Action{ID: "identity", Evidence: []Evidence{{Tier: Proven}}, Requires: []Requirement{{
		Fact: "report", Predicate: "same", Other: "current", Why: "must bind the current lifetime",
	}}}
	state := State{
		"report":  observed(uint64(9007199254740992), "fixture"),
		"current": observed(uint64(9007199254740993), "fixture"),
	}
	if result := Evaluate(action, state); result.Disposition != Blocked {
		t.Fatalf("distinct identities above 2^53 collapsed: %+v", result)
	}
	state["report"] = observed(json.Number("9007199254740993"), "fixture")
	if result := Evaluate(action, state); result.Disposition != Allowed {
		t.Fatalf("exact JSON identity did not match uint64: %+v", result)
	}
	if equal("1", 1) || equal(true, 1) || equal(uint64(math.MaxUint64), uint64(math.MaxUint64-1)) {
		t.Fatal("unrelated scalar or full-width identity was coerced")
	}
	if !equal(json.Number("1e3"), int64(1000)) {
		t.Fatal("equal exact finite numbers were treated as different identities")
	}
}

func TestShadowGateCannotBeEarnedByEnteringItsLockedRoom(t *testing.T) {
	model := reviewedModel(t, "shadow-thief")
	external := "v2/internal/missionconstraints/testdata/reviewed-boundaries.json"
	placements := "testdata/research/rpcs3/analysis/20261010-shadow-depot-overlap/native-and-placement-v2.json"
	state := State{
		"state.scene":                      observed("ketch", "runtime:snapshot"),
		"state.walkerComplete":             observed(true, "runtime:snapshot"),
		"state.retreats.chase-taniks":      observed(true, "runtime:snapshot"),
		"source.final-room.registered":     observed(true, external),
		"scene.source-owned":               observed(true, external),
		"gate.depot.alias-group-qualified": observed(true, placements),
		"gate.depot.single-controller":     observed(true, external),
		"gate.depot.published-open":        observed(false, external),
		"gate.depot.endpoint-open":         observed(false, external),
	}
	// The handler's earned-state inputs are all present. The independent gate
	// prerequisite still blocks the room event; feeding that event to a policy
	// in order to open this same gate would be a circular justification.
	if result := model.Evaluate("shadow-thief:enter-final", state); result.Disposition != Blocked {
		t.Fatalf("closed final gate admitted room event: %+v", result)
	}
	state["gate.depot.published-open"] = observed(true, external)
	delete(state, "gate.depot.endpoint-open")
	if result := model.Evaluate("shadow-thief:enter-final", state); result.Disposition != Unresolved {
		t.Fatalf("commanded motion substituted for current physical endpoint: %+v", result)
	}
	state["gate.depot.endpoint-open"] = observed(true, external)
	if result := model.Evaluate("shadow-thief:enter-final", state); result.Disposition != Allowed {
		t.Fatalf("separately witnessed current passage prerequisites refused: %+v", result)
	}
	state["gate.depot.endpoint-open"] = Fact{Value: true, Tier: Reconstruction, Evidence: []string{external}}
	if result := model.Evaluate("shadow-thief:enter-final", state); result.Disposition != Unresolved {
		t.Fatalf("assumed geometry was promoted to possible passage: %+v", result)
	}
}

func TestUnreviewedEvidenceCannotQualifyPhysicalFact(t *testing.T) {
	model := reviewedModel(t, "shadow-thief")
	state := State{
		"gate.depot.endpoint-open":  observed(true, "runtime:command"),
		"gate.depot.published-open": observed(true, "invented-capture"),
		"state.scene":               observed("ketch", "runtime:snapshot"),
	}
	qualifiedState := model.QualifyState(state)
	if qualifiedState["gate.depot.endpoint-open"].Tier != Unknown || qualifiedState["gate.depot.published-open"].Tier != Unknown {
		t.Fatal("unreviewed or generic command reference qualified physical state", qualifiedState)
	}
	if qualifiedState["state.scene"].Tier != Proven || state["gate.depot.endpoint-open"].Tier != Proven {
		t.Fatal("qualification changed the caller's state or lost real runtime observation")
	}
}

func TestEchoRequiresBothOwnRevisionEndpoints(t *testing.T) {
	model := reviewedModel(t, "echo-chamber")
	external := "v2/internal/missionconstraints/testdata/reviewed-boundaries.json"
	state := State{
		"scene.source-owned":            observed(true, external),
		"wall.south.allocated":          observed(true, external),
		"wall.north.allocated":          observed(true, external),
		"wall.south.report-generation":  observed(1, external),
		"wall.south.current-generation": observed(1, external),
		"wall.north.report-generation":  observed(4, external),
		"wall.north.current-generation": observed(4, external),
		"wall.south.command-revision":   observed(2, external),
		"wall.south.applied-revision":   observed(2, external),
		"wall.north.command-revision":   observed(7, external),
		"wall.north.applied-revision":   observed(6, external),
		"wall.south.endpoint":           observed(1, external),
		"wall.north.endpoint":           observed(0, external),
	}
	if result := model.Evaluate("echo-chamber:renew-walls", state); result.Disposition != Blocked {
		t.Fatalf("one device's current endpoint hid stale partner ACK: %+v", result)
	}
	state["wall.north.applied-revision"] = observed(7, external)
	if result := model.Evaluate("echo-chamber:renew-walls", state); result.Disposition != Unresolved {
		t.Fatalf("F22 endpoints invented a source-qualified F4 generation binding: %+v", result)
	}
	for _, side := range []string{"south", "north"} {
		prefix := "wall." + side + "."
		requirement := Requirement{Fact: prefix + "applied-revision", Predicate: "same", Other: prefix + "command-revision"}
		if disposition, _ := evaluateRequirement(requirement, state); disposition != Allowed {
			t.Fatal("own revision ACKs wrongly required equal paired revisions")
		}
	}
	delete(state, "wall.south.applied-revision")
	if result := model.Evaluate("echo-chamber:renew-walls", state); result.Disposition != Unresolved {
		t.Fatalf("sparse endpoint invented an omitted ACK: %+v", result)
	}
}

func TestDistinctLifecycleWitnessesCannotSubstituteForEachOther(t *testing.T) {
	model := reviewedModel(t, "*")
	fixed := "v2/internal/bap/testdata/fixed-actor-terminal-lifecycle.json"
	state := State{
		"source.registered": observed(true, fixed), "scene.source-owned": observed(true, fixed),
		"actor.allocated": observed(true, fixed), "actor.report-generation": observed(1, fixed),
		"actor.current-generation": observed(2, fixed), "actor.terminal": observed(true, fixed),
		"actor.retired-zero": observed(true, fixed),
	}
	if result := model.Evaluate("common:f2-destroyed", state); result.Disposition != Blocked {
		t.Fatalf("previous-life terminal admitted destruction: %+v", result)
	}
	state["actor.report-generation"] = observed(2, fixed)
	state["actor.terminal"] = observed(false, fixed)
	if result := model.Evaluate("common:f2-destroyed", state); result.Disposition != Blocked {
		t.Fatalf("zero getter substituted for actual terminal: %+v", result)
	}
	// Quota exhaustion and actor death contain no pickup callback.
	pickupModel := reviewedModel(t, "last-array")
	if result := pickupModel.Evaluate("last-array:recover-ghost", state); result.Disposition != Unresolved {
		t.Fatalf("actor destruction supplied a pickup: %+v", result)
	}
}

func TestHighlightAndInteractionRemainSeparate(t *testing.T) {
	model := reviewedModel(t, "*")
	source := "v2/internal/bap/testdata/queens-ransom-lift-interaction-native.json"
	state := State{
		"source.registered": observed(true, source), "scene.source-owned": observed(true, source),
		"interaction.enabled": observed(true, source), "interaction.proximity": observed(true, source),
		"interaction.held-complete":     observed(false, source),
		"interaction.report-generation": observed(1, source), "interaction.current-generation": observed(1, source),
	}
	if result := model.Evaluate("common:held-interaction", state); result.Disposition != Blocked {
		t.Fatalf("proximity/prompt substituted for held input: %+v", result)
	}
	dread := reviewedModel(t, "the-dreadnaught")
	if result := dread.Evaluate("the-dreadnaught:cross-platform", State{}); result.Disposition != Unresolved {
		t.Fatalf("unknown bridge relationship was called a deadlock or possible route: %+v", result)
	}
}

func TestTimerPauseAndCheckpointRestorationArePrerequisites(t *testing.T) {
	model := reviewedModel(t, "*")
	source := "v2/internal/bap/testdata/queens-ransom-timed-blocks-source-native.json"
	state := State{
		"timer.started": observed(true, source), "timer.paused": observed(true, source),
		"timer.current-scene": observed(true, source), "timer.report-occurrence": observed(2, source),
		"timer.current-occurrence": observed(2, source), "timer.elapsed": observed(999, source),
		"timer.deadline": observed(1000, source),
	}
	paused := Requirement{Fact: "timer.paused", Predicate: "equals", Value: false, Why: "paused timers do not advance"}
	deadline := Requirement{Fact: "timer.elapsed", Predicate: "at-least", Other: "timer.deadline", Why: "actual deadline has not arrived"}
	// These are predicate invariants on supplied clock observations. The
	// platform source does not recover an activity's timer start/pause binding.
	if disposition, _ := evaluateRequirement(paused, state); disposition != Blocked {
		t.Fatal("elapsed time advanced a paused timer")
	}
	state["timer.paused"] = observed(false, source)
	if disposition, _ := evaluateRequirement(deadline, state); disposition != Blocked {
		t.Fatal("unpaused timer fired before its actual deadline")
	}
	state["timer.elapsed"] = observed(1000, source)
	if disposition, _ := evaluateRequirement(deadline, state); disposition != Allowed {
		t.Fatal("actual clock predicate refused the exact deadline")
	}
	if result := model.Evaluate("common:timer-elapse", state); result.Disposition != Unresolved {
		t.Fatalf("unbound template claimed concrete mission feasibility: %+v", result)
	}
	source = "v2/internal/bap/testdata/wolves-gambit-checkpoint-generation-native.json"
	state = State{
		"checkpoint.earned": observed(true, source), "checkpoint.spawn-source-owned": observed(true, source),
		"checkpoint.objective-restored": observed(true, source), "checkpoint.gates-restored": observed(false, source),
		"checkpoint.triggers-restored": observed(true, source), "checkpoint.fresh-lifetimes": observed(true, source),
		"checkpoint.old-serial-rejected": observed(true, source),
	}
	if result := model.Evaluate("common:checkpoint-reentry", state); result.Disposition != Blocked {
		t.Fatalf("earned progression hid missing restored gates: %+v", result)
	}
}

func TestKnownSourceCannotQualifyUnprovedGeometry(t *testing.T) {
	model := reviewedModel(t, "queens-ransom")
	source := "v2/internal/bap/testdata/queens-ransom-timed-blocks-source-native.json"
	state := State{
		"scene.source-owned":         observed(true, source),
		"platform.source-registered": observed(true, source),
		"platform.enabled":           observed(true, source),
		"platform.timer-started":     observed(true, source),
		"platform.timer-expired":     observed(false, source),
		"platform.physical-present":  observed(true, source),
		"platform.support":           observed(true, source),
	}
	if qualifiedState := model.QualifyState(state); qualifiedState["platform.support"].Tier != Unknown {
		t.Fatal("hash-valid timer/placement source was promoted to physical support")
	}
	if result := model.Evaluate("queens-ransom:timed-platform", state); result.Disposition != Unresolved {
		t.Fatalf("known but insufficient evidence admitted unsupported platform: %+v", result)
	}
}
