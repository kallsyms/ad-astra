package bap

import (
	"context"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The installed catalog and independently retained 80cc1269 descriptor name
// F32:21 separately from goto-boss. This does not assert an F29 prerequisite.
func caydeStashCheckpointObjective(t *testing.T, commands []storySensorCommand) (PlayerObjectiveState, bool) {
	t.Helper()
	key := StorySensorKey{caydeStashMission, 32, 21}
	var objective PlayerObjectiveState
	found := false
	for _, command := range commands {
		if command.Family != 32 {
			continue
		}
		actual, err := command.sensorKey("cayde-stash")
		if err != nil {
			t.Fatal(err)
		}
		if actual != key {
			continue
		}
		if found || command.Role != 1 || command.Name != "climb_ball_phase.checkpoint_trigger_volume_objective._player_objective" {
			t.Fatal("checkpoint projection lost its unique installed binding", command)
		}
		objective, found = command.State.(PlayerObjectiveState)
		if !found {
			t.Fatal("checkpoint projection is not a typed player objective")
		}
		if _, err := objective.record(false); err != nil {
			t.Fatal(err)
		}
	}
	return objective, found
}

func TestCaydeStashCheckpointObjectiveRequiresEarnedClimbAndResidentSpire(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, scene, phase, objective string
		powered, checkpoint           bool
		present                       bool
		presentation                  int8
	}{
		{"earned climb", "spire", "climb", "climb", true, false, true, 3},
		{"before power", "spire", "climb", "climb", false, false, true, 0},
		{"already crossed", "spire", "climb", "climb", true, true, true, 0},
		{"scan", "spire", "scan", "scan", false, false, true, 0},
		{"later boss", "spire", "boss", "boss", true, true, true, 0},
		{"mismatched objective", "spire", "boss", "climb", true, false, true, 0},
		{"source Blast", "blast", "climb", "climb", true, false, false, 0},
		{"intermediate Lair", "lair", "climb", "climb", true, false, false, 0},
		{"unadmitted reentry", "", "climb", "climb", true, false, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := map[string]any{"scene": tc.scene, "phase": tc.phase,
				"bridgePowered": tc.powered, "climbCheckpoint": tc.checkpoint}
			commands, err := caydeStashObjective(tc.objective, state)
			if err != nil {
				t.Fatal(err)
			}
			objective, found := caydeStashCheckpointObjective(t, commands)
			if found != tc.present || objective.Phase != tc.presentation {
				t.Fatal("checkpoint presentation does not match earned scene/phase", found, objective)
			}
			if state["climbCheckpoint"] != tc.checkpoint {
				t.Fatal("presentation manufactured checkpoint credit")
			}
		})
	}
}

func TestCaydeStashCheckpointObjectiveRestoresOnlyAfterFreshAdmission(t *testing.T) {
	t.Parallel()
	definition := caydeStashDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", adapter.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sequence := 0
	send := func(kind string, fields map[string]any) {
		t.Helper()
		sequence++
		state := runtime.Snapshot().State
		data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
			"observationEpoch": state["observationEpoch"], "sequence": sequence}
		for key, value := range fields {
			data[key] = value
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "blast"})
	send("strike.trigger", map[string]any{"name": "goto-ship"})
	send("strike.scene.ready", map[string]any{"id": "spire"})
	send("strike.trigger", map[string]any{"name": "goto-ball"})
	send("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
	oldLiftRevision := runtime.Snapshot().State["liftRevision"]
	send("cayde.lift.monitor", map[string]any{"name": "b:bottom", "revision": oldLiftRevision, "count": 1})
	send("cayde.lift.monitor", map[string]any{"name": "b:top", "revision": oldLiftRevision, "count": 1})
	send("strike.trigger", map[string]any{"name": "goto-bridge"})
	scanRevision := runtime.Snapshot().State["scanRevision"]
	send("strike.ghost-link", map[string]any{"name": "gantry-ghost", "authorityRevision": scanRevision,
		"restartRevision": scanRevision, "scanning": false, "normalizedProgress": 1.0})
	state := runtime.Snapshot().State
	if state["phase"] != "climb" || state["bridgePowered"] != true || state["climbCheckpoint"] == true {
		t.Fatal("real quota/arrival/scan fixture did not earn only climb", state)
	}
	commands, err := caydeStashObjective("climb", state)
	if err != nil {
		t.Fatal(err)
	}
	objective, found := caydeStashCheckpointObjective(t, commands)
	if !found || objective.Phase != 3 {
		t.Fatal("earned power scan omitted the checkpoint presentation")
	}
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	oldEpoch, oldObservation := state["sceneEpoch"], state["observationEpoch"]
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: caydeStashSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream,
		ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 1, Unknown08: true, Unknown09: true}
	key := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
	session.towerBubble.current = &bubbleReference{Index: 8, Ordinal: 1, Hash: EmptyDefinitionHash}
	activity := &activityInstance{kind: definition.Kind, selection: caydeStashSelection,
		policy: &definition, game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	var projected []storySensorCommand
	adapter.Project = func(_ context.Context, _ *activityInstance, command game.Command, state map[string]any) error {
		commands, err := caydeStashEffects(command, state)
		projected = append(projected, commands...)
		return err
	}
	if err := adapter.Resume(t.Context(), activity, "fresh-climb"); err != nil {
		t.Fatal(err)
	}
	if runtime.Snapshot().State["scene"] != "" || len(projected) != 0 {
		t.Fatal("Resume published checkpoint before fresh native readiness")
	}
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil {
		t.Fatal(err)
	}
	objective, found = caydeStashCheckpointObjective(t, projected)
	var life ActivityLifetimeState
	for _, command := range projected {
		if command.Family == 16 {
			life = command.State.(ActivityLifetimeState)
		}
	}
	state = runtime.Snapshot().State
	if !found || objective.Phase != 3 || state["phase"] != "climb" || state["bridgePowered"] != true ||
		state["climbCheckpoint"] == true || state["selectedLift"] != "b" ||
		life.SpawnOverrideSlice != 8 || life.SpawnGroupName != 0x4fbe0667 {
		t.Fatal("fresh climb reentry lost the earned cue or advanced recovery", state, objective, life)
	}
	send("strike.trigger", map[string]any{"name": "checkpoint", "epoch": oldEpoch, "observationEpoch": oldObservation})
	send("cayde.lift.monitor", map[string]any{"name": "a:bottom", "revision": oldLiftRevision, "count": 1})
	if runtime.Snapshot().State["climbCheckpoint"] == true || runtime.Snapshot().State["selectedLift"] != "b" {
		t.Fatal("old observations changed earned checkpoint/arrival after replacement")
	}
	send("strike.trigger", map[string]any{"name": "checkpoint"})
	state = runtime.Snapshot().State
	commands, err = caydeStashObjective("climb", state)
	if err != nil {
		t.Fatal(err)
	}
	objective, found = caydeStashCheckpointObjective(t, commands)
	if state["climbCheckpoint"] != true || !found || objective.Phase != 0 {
		t.Fatal("real current checkpoint did not retire its presentation", state, objective)
	}
}
