package bap

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The setup exercises normal policy transitions, rather than assigning actor
// clears. The captured requests below supply every Temple destruction proof.
func darkBeyondTemplePolicyTrial(t *testing.T) (actorLifecycleTrial, *[]game.Command) {
	t.Helper()
	fixture := loadActorLifecycleFixture(t)
	trial := newActorLifecycleTrial(t, fixture.Cases[0])
	definition := darkBeyondDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", adapter.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.game = runtime
	trial.activity.kind = definition.Kind
	trial.activity.policy = &definition
	var projected []game.Command
	adapter.Project = func(_ context.Context, _ *activityInstance, command game.Command, _ map[string]any) error {
		// This is an offline policy fixture, not native authority delivery.
		projected = append(projected, command)
		return nil
	}
	send := func(kind string, data map[string]any) {
		t.Helper()
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("setup/%d", runtime.Snapshot().Revision), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "accelerator"})
	send("strike.interaction", map[string]any{"name": "accelerator-scan"})
	for _, cohort := range []struct {
		name   string
		counts []int
	}{{"sq_drop_initial", []int{3, 1}}, {"sq_drop_d", []int{3, 1, 1, 1}}} {
		send("strike.squad", map[string]any{"name": cohort.name, "sequence": 1,
			"authorityGeneration": 1, "generation": 1, "quota": cohort.counts, "consumedByTemplate": cohort.counts})
	}
	send("strike.scene.ready", map[string]any{"id": "anchor"})
	send("strike.interaction", map[string]any{"name": "anchor-scan"})
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.interaction", map[string]any{"name": "dead-guardian"})
	send("dark-beyond.guardian-cinematic-retired", nil)
	if runtime.Snapshot().State["phase"] != "temple-hive" {
		t.Fatal("normal policy setup did not admit Temple Hive")
	}
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for key, binding := range trial.scenes[24].bindings {
		for _, captured := range fixture.Cases {
			if binding.ID == captured.Name {
				trial.session.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(fixture.Birth.Generation)}
			}
		}
	}
	return trial, &projected
}

func TestDarkBeyondCapturedTemplePopulationDestruction(t *testing.T) {
	t.Parallel()
	trial, projected := darkBeyondTemplePolicyTrial(t)
	frames := make(map[int]actorLifecycleFrame)
	for _, captured := range trial.fixture.Cases {
		for _, frame := range []actorLifecycleFrame{captured.Initial, captured.Before, captured.Terminal, captured.After} {
			if previous, found := frames[frame.Frame]; found && previous.SHA256 != frame.SHA256 {
				t.Fatal("same native frame has conflicting payloads")
			}
			frames[frame.Frame] = frame
		}
	}
	var order []int
	for frame := range frames {
		order = append(order, frame)
	}
	sort.Ints(order)
	for _, frame := range order {
		trial.send(t, frames[frame])
	}
	state := trial.activity.game.Snapshot().State
	if state["phase"] != "temple-court" || state["hiveCleared"] != true {
		t.Fatal("real mission did not consume captured population destruction", state)
	}
	cleared := state["clearedActors"].(map[string]any)
	for _, captured := range trial.fixture.Cases {
		if cleared[captured.Name] != true {
			t.Fatal("captured actor was not cleared", captured.Name)
		}
		actor := state["actors"].(map[string]any)[captured.Name].(map[string]any)
		if !captured.PriorIntermediate && actor["boundWitness"] == true {
			t.Fatal("one-shot invented a positive vitality witness", captured.Name)
		}
		if captured.Name == "gate-thrall-a" || captured.Name == "gate-thrall-b" || captured.Name == "gate-thrall-c" {
			if actor["destructionReported"] != true || actor["killReported"] == true {
				t.Fatal("NPC destruction became personal kill credit", captured.Name, actor)
			}
		}
	}
	stats := state["stats"].(map[string]any)
	if stats["kills"] != float64(0) || stats["deaths"] != float64(0) || state["completed"] == true {
		t.Fatal("destruction fixture changed personal statistics or completed the mission", state)
	}
	for _, frame := range order {
		trial.send(t, frames[frame])
	}
	court := 0
	for _, command := range *projected {
		if command.Type == "encounter.activate" && command.Objective == "temple-court" {
			court++
		}
	}
	if court != 1 {
		t.Fatal("duplicate native prefix repeated the court admission", court)
	}
}
