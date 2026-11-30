package bap

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func darkBeyondEarnedTempleTrial(t *testing.T, phase string) actorLifecycleTrial {
	t.Helper()
	trial, _ := darkBeyondTemplePolicyTrial(t)
	if phase != "temple-hive" {
		frames := make(map[int]actorLifecycleFrame)
		for _, captured := range trial.fixture.Cases {
			for _, frame := range []actorLifecycleFrame{captured.Initial, captured.Before, captured.Terminal, captured.After} {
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
	}
	if phase == "collect-ghost" {
		// These are ordinary policy-fixture observations, not native acceptance
		// of Vurok or the remaining Court cohort in the live trial.
		send := func(kind string, data map[string]any) {
			t.Helper()
			state := trial.activity.game.Snapshot().State
			data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
			if err := trial.activity.game.Dispatch(t.Context(), game.Event{
				ID: fmt.Sprintf("court/%d", trial.activity.game.Snapshot().Revision), Type: kind, Data: data,
			}); err != nil {
				t.Fatal(err)
			}
		}
		send("strike.squad", map[string]any{"name": "sq_court_low_b", "sequence": 1,
			"authorityGeneration": 1, "generation": 1, "quota": []int{3, 1}, "consumedByTemplate": []int{3, 1}})
		send("strike.actor", map[string]any{"name": "vurok", "sequence": 1,
			"authorityGeneration": 1, "generation": 1, "bodyVitality": 14, "retired": false})
		send("strike.actor.killed", map[string]any{"name": "vurok", "authorityGeneration": 1,
			"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
		send("strike.actor", map[string]any{"name": "vurok", "sequence": 2,
			"authorityGeneration": 1, "generation": 1, "bodyVitality": 0, "retired": true})
	}
	if state := trial.activity.game.Snapshot().State; state["phase"] != phase || state["guardianMovieRetired"] != true {
		t.Fatal("normal earned policy setup did not reach the requested phase", phase, state)
	}
	if err := trial.activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return trial
}

func assertDarkBeyondTempleGate(t *testing.T, core *selectedAccountCore, open bool) {
	t.Helper()
	gateKey, err := (storySensorCommand{Registry: darkBeyondTemple, Name: "o_gate_intro", Family: 4}).sensorKey("moon")
	if err != nil {
		t.Fatal(err)
	}
	gate, ok := core.MissionAuthority[gateKey].(ObjectInitialState)
	if !ok || !gate.Enabled || len(gate.Arguments) != 1 || gate.Arguments[0].Fields == nil {
		t.Fatal("missing initialized intro gate", gate)
	}
	fields := gate.Arguments[0].Fields
	wantTarget, wantRevision := float32(0), int32(1)
	if open {
		wantTarget, wantRevision = 1, 2
	}
	if fields.Channel2Target != wantTarget || fields.Channel2Revision != wantRevision ||
		fields.Channel0Target != 1 || fields.Channel0Revision != 1 || gate.Generation != 1 {
		t.Fatal("gate motion or retained channels differ from earned cold restoration", gate)
	}
	for _, name := range []string{"o_gate_lock01", "o_gate_lock02", "o_gate_lock03"} {
		key, err := (storySensorCommand{Registry: darkBeyondTemple, Name: name, Family: 4}).sensorKey("moon")
		if err != nil {
			t.Fatal(err)
		}
		lock, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || lock.Enabled == open || lock.Generation != 1 {
			t.Fatal("earned restoration missed a persistent gate lock", name, lock)
		}
	}
}

func TestDarkBeyondColdTempleReentryRestoresPersistentGates(t *testing.T) {
	t.Parallel()
	for _, phase := range []string{"temple-hive", "temple-court", "collect-ghost"} {
		t.Run(phase, func(t *testing.T) {
			trial := darkBeyondEarnedTempleTrial(t, phase)
			definition := darkBeyondDefinition()
			adapter := *definition.Adapter
			definition.Adapter = &adapter
			core := &selectedAccountCore{Catalog: "moon", Selection: moonDarkBeyondActivity,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream, Published: true,
				ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
			scene, err := destinationPackageScene("moon", 24)
			if err != nil {
				t.Fatal(err)
			}
			if err := adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			assertDarkBeyondTempleGate(t, core, false)
			coldAnnotations, coldAuthority := maps.Clone(core.SensorAuthority), maps.Clone(core.MissionAuthority)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
				resourceJoinGeneration: 1, outbound: make(chan outboundBatch, 1), activity: trial.activity}
			trial.activity.sockets[0], trial.activity.policy = session, &definition
			go func() {
				for {
					select {
					case batch := <-session.outbound:
						batch.done <- nil
					case <-ctx.Done():
						return
					}
				}
			}()
			var projected []game.Command
			adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
				projected = append(projected, command)
				commands, err := darkBeyondEffects(command, state)
				if err != nil {
					return err
				}
				return activity.projectStoryCommands(ctx, command.ID, commands)
			}
			if err := adapter.Resume(ctx, trial.activity, "cold-temple-primary"); err != nil {
				t.Fatal(err)
			}
			if err := adapter.ReconcileScene(ctx, trial.activity, session); err != nil || len(projected) != 0 {
				t.Fatal("retained earned phase bypassed native Current admission", err, projected)
			}
			session.restorationWire().current = resourcePointer(phaseSceneReferenceForTest(t, "moon", 24))
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 3, Unknown08: true}
			key := core.primaryPlayerSensorKey()
			core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
			if err := adapter.ReconcileScene(ctx, trial.activity, session); err != nil || len(projected) != 0 {
				t.Fatal("Ready-only prematurely restored the earned gate", err, projected)
			}
			assertDarkBeyondTempleGate(t, core, false)
			player.Core.Unknown09, player.Core.ContentOrdinal = true, 1
			if err := adapter.ReconcileScene(ctx, trial.activity, session); err != nil || len(projected) != 0 {
				t.Fatal("stale other-scene readiness restored the Temple gate", err, projected)
			}
			player.Core.ContentOrdinal = 3
			if err := adapter.ReconcileScene(ctx, trial.activity, session); err != nil {
				t.Fatal(err)
			}
			assertDarkBeyondTempleGate(t, core, true)
			// These other declared gates have no earned motion policy in this
			// mission. Reentry retains their constructor state rather than
			// inventing an open target from their names.
			for _, name := range []string{"o_gate_exit_ketch", "o_gate_exit", "o_gate_blocker"} {
				key, err := (storySensorCommand{Registry: darkBeyondTemple, Name: name, Family: 4}).sensorKey("moon")
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(coldAnnotations[key], core.SensorAuthority[key]) ||
					!reflect.DeepEqual(coldAuthority[key], core.MissionAuthority[key]) {
					t.Fatal("earned restoration changed a baseline-only gate", name)
				}
			}
			state := trial.activity.game.Snapshot().State
			if state["phase"] != phase || state["scene"] != "temple" || state["needsRestore"] != false || state["completed"] == true {
				t.Fatal("cold restoration changed the earned progression", state)
			}
			for _, actor := range darkBeyondFixedActors {
				if actor.Map != 3 {
					continue
				}
				key, err := (storySensorCommand{Registry: actor.Registry, Name: actor.Name, Family: 2}).sensorKey("moon")
				if err != nil {
					t.Fatal(err)
				}
				current, ok := core.MissionAuthority[key].(ActorSensorState)
				wantEnabled := phase == "temple-hive" && actor.ID != "vurok" || phase == "temple-court" && actor.ID == "vurok"
				if (!ok && wantEnabled) || current.Enabled != wantEnabled {
					t.Fatal("gate restoration re-admitted an earned earlier population", actor.ID, current)
				}
			}
			before := maps.Clone(core.MissionAuthority)
			count := len(projected)
			if err := adapter.ReconcileScene(ctx, trial.activity, session); err != nil || len(projected) != count || !reflect.DeepEqual(before, core.MissionAuthority) {
				t.Fatal("duplicate native readiness repeated persistent reconstruction", err)
			}
		})
	}
}

func TestDarkBeyondTempleGateCommandsRequireEarnedPhase(t *testing.T) {
	t.Parallel()
	for _, encounter := range []struct{ name, phase string }{
		{"temple-hive", "temple-hive"}, {"temple-court", "temple-court"}, {"final-ghost", "collect-ghost"},
	} {
		for _, state := range []map[string]any{
			{"scene": "anchor", "phase": encounter.phase, "guardianMovieRetired": true},
			{"scene": "temple", "phase": encounter.phase, "guardianMovieRetired": false},
			{"scene": "temple", "phase": "guardian-cinematic", "guardianMovieRetired": true},
		} {
			commands, err := darkBeyondEffects(game.Command{Type: "encounter.activate", Objective: encounter.name}, state)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				if command.Registry == darkBeyondTemple && command.Family == 4 {
					t.Fatal("unearned or other-scene phase projected a persistent gate", encounter.name, state, command)
				}
			}
		}
	}
}
