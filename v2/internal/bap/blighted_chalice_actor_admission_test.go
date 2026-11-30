package bap

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Keep the production disabled constructors and project the actual script's
// outbox. No test helper supplies the actor's admission generation.
func newChaliceActorProjectionTrial(t *testing.T, node int16) (*earnedCheckpointTrial, *activityInstance, func(int32), func() []game.Command) {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, activityDefinitions[installedStrikeActivities[node].Selection], blightedChaliceSpec())
	core := &selectedAccountCore{
		Catalog: trial.activity.Catalog, Role: SelectedAccountPrimaryStream,
		Join:       SelectedAccountJoin{ServiceToken: uint64(1) << 56},
		Definition: trial.activity.Global, Published: true, ClientSceneInitialized: true,
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	session := &Session{
		selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
		serviceToken: [8]byte{1}, resourceJoinGeneration: 1,
		outbound: make(chan outboundBatch, 8), lifetime: ctx,
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()),
	}
	activity := &activityInstance{kind: trial.activity.Kind, policy: &trial.activity,
		game: trial.runtime, sockets: [4]*Session{session}}
	session.activity = activity
	go func() {
		for {
			select {
			case batch := <-session.outbound:
				if batch.done != nil {
					batch.done <- nil
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	initialize := func(current int32) {
		t.Helper()
		scene, err := destinationPackageScene(trial.activity.Catalog, current)
		if err != nil {
			t.Fatal(err)
		}
		scene, err = trial.spec.SceneGlobals(scene)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		core.Admission = &layout
		if err := trial.activity.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		session.towerBubble.current = &bubbleReference{Index: current, Ordinal: current, Hash: EmptyDefinitionHash}
		admitStrikePresentationSceneForTest(t, session)
	}
	project := func() []game.Command {
		t.Helper()
		state := trial.runtime.Snapshot().State
		var projected []game.Command
		if err := trial.runtime.Drain(ctx, func(command game.Command) error {
			projected = append(projected, command)
			if command.Type == "activity.stats" {
				return activity.projectMissionStatsState(ctx, state["stats"])
			}
			return trial.activity.Adapter.Project(ctx, activity, command, state)
		}); err != nil {
			t.Fatal(err)
		}
		return projected
	}
	initialize(112)
	return trial, activity, initialize, project
}

func chaliceActorAuthority(t *testing.T, core *selectedAccountCore, current int32, registry uint32, name string) (StorySensorKey, ActorSensorState) {
	t.Helper()
	scene, err := destinationPackageScene("blighted-chalice", current)
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, 2)
	if err != nil {
		t.Fatal(err)
	}
	key, err := sensor.sensorKey()
	if err != nil {
		t.Fatal(err)
	}
	owned, exists := core.MissionAuthority[key]
	if !exists {
		// The disabled constructor has not acquired mission-owned authority.
		// applyMissionSensorCommand likewise starts from this zero prior actor.
		return key, ActorSensorState{}
	}
	state, ok := owned.(ActorSensorState)
	if !ok {
		t.Fatal("fixed actor authority missing", key)
	}
	return key, state
}

func requireChaliceActorAdmission(t *testing.T, core *selectedAccountCore, current int32, registry uint32, name string) (StorySensorKey, ActorSensorState) {
	t.Helper()
	key, actor := chaliceActorAuthority(t, core, current, registry, name)
	if !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 {
		t.Fatal("earned summon did not establish the first actor lifetime", key, actor)
	}
	kind, data, admitted := authoredStrikeSenseData(StorySenseRecord{Sensor: key, Sequence: 1,
		NativeFields: map[int]uint64{0: 1, 8: 14, 9: 0, 10: 0}}, actor)
	if !admitted || kind != "actor" || data["authorityGeneration"] != uint32(1) {
		t.Fatal("first authority cannot bind its native getter", kind, data, admitted)
	}
	return key, actor
}

func TestBlightedChaliceIntroductionEstablishesActorLifetime(t *testing.T) {
	t.Parallel()
	for _, node := range []int16{87, 327, 335, 336} {
		t.Run(fmt.Sprint(node), func(t *testing.T) {
			trial, activity, _, project := newChaliceActorProjectionTrial(t, node)
			core := activity.sockets[0].selectedCore
			_, initial := chaliceActorAuthority(t, core, 112, blightedChalicePits, "sq_boss__knight")
			if initial.Enabled || initial.Generation != nil {
				t.Fatal("test did not retain the disabled constructor", initial)
			}
			trial.send("strike.scene.ready", map[string]any{"id": "pits"})
			commands := project()
			requireChaliceActorAdmission(t, core, 112, blightedChalicePits, "sq_boss__knight")
			for _, command := range commands {
				if command.Type == "encounter.activate" && command.Objective == "chalice-introduction" {
					if err := trial.activity.Adapter.Project(t.Context(), activity, command, trial.runtime.Snapshot().State); err != nil {
						t.Fatal(err)
					}
				}
			}
			requireChaliceActorAdmission(t, core, 112, blightedChalicePits, "sq_boss__knight")
			trial.send("strike.observation.restarted", nil)
			project()
			requireChaliceActorAdmission(t, core, 112, blightedChalicePits, "sq_boss__knight")
			trial.send("strike.scene.ready", map[string]any{"id": "pits"})
			project()
			requireChaliceActorAdmission(t, core, 112, blightedChalicePits, "sq_boss__knight")
			oldEpoch := trial.runtime.Snapshot().State["sceneEpoch"].(float64)
			trial.death()
			project()
			if err := trial.activity.Checkpoints.Reset(core, "pits"); err != nil {
				t.Fatal(err)
			}
			_, reset := chaliceActorAuthority(t, core, 112, blightedChalicePits, "sq_boss__knight")
			if reset.Enabled || reset.Generation != nil {
				t.Fatal("pits reset retained an old introduction actor", reset)
			}
			trial.send("strike.checkpoint.retry", map[string]any{"scene": "pits", "epoch": oldEpoch + 1})
			project()
			requireChaliceActorAdmission(t, core, 112, blightedChalicePits, "sq_boss__knight")
			trial.send("strike.trigger", map[string]any{"name": "malok-introduction", "epoch": oldEpoch})
			project()
			if trial.runtime.Snapshot().State["introRetreated"] == true {
				t.Fatal("old introduction trigger retired the replacement actor")
			}
			trial.send("strike.trigger", map[string]any{"name": "malok-introduction"})
			project()
			_, retired := chaliceActorAuthority(t, core, 112, blightedChalicePits, "sq_boss__knight")
			if retired.Enabled || retired.Generation == nil || *retired.Generation != 1 {
				t.Fatal("introduction retreat replaced its lifetime", retired)
			}
		})
	}
}

func TestBlightedChaliceMalokSummonAndContinuationsKeepActorLifetime(t *testing.T) {
	t.Parallel()
	trial, activity, initialize, project := newChaliceActorProjectionTrial(t, 87)
	core := activity.sockets[0].selectedCore
	trial.send("strike.scene.ready", map[string]any{"id": "pits"})
	project()
	trial.clear("opening-taken-left", "opening-taken-right")
	project()
	for lock := 1; lock <= 3; lock++ {
		groups := []string{fmt.Sprintf("hive-thrall-%d", lock), fmt.Sprintf("hive-floor-%d", lock)}
		if lock > 1 {
			groups = append(groups, fmt.Sprintf("hive-upper-%d", lock))
		}
		trial.clear(groups...)
		project()
		trial.send("strike.object", map[string]any{
			"name": fmt.Sprintf("husk-lock-%d", lock), "generation": 4, "authorityGeneration": 4,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false,
			"interactionRevision": 1, "interactionActive": true,
		})
		project()
	}
	initialize(72)
	_, initial := chaliceActorAuthority(t, core, 72, blightedChaliceShrine, "sq_kingpin_boss__knight")
	if initial.Enabled || initial.Generation != nil {
		t.Fatal("test supplied a boss generation before admission", initial)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "shrine"})
	project()
	trial.send("strike.object", map[string]any{"name": "entrance-blight", "generation": 4,
		"authorityGeneration": 4, "boundDead": true})
	project()
	trial.clear("shrine-worshipers")
	commands := project()
	key, actor := requireChaliceActorAdmission(t, core, 72, blightedChaliceShrine, "sq_kingpin_boss__knight")
	binding := trial.scenes[72].bindings[key]
	combatant, member := binding.CombatantHash, binding.MemberNameHash
	admitted, generation, found := authoredStrikeReportedActor(trial.scenes[72], core.MissionAuthority,
		CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &combatant}, Unknown10: &member})
	if !found || !admitted.RequireDeathWitness || generation != 1 {
		t.Fatal("fresh Malok cannot bind its exact terminal identity", admitted, generation, found)
	}
	for _, command := range commands {
		if command.Type == "encounter.activate" && command.Objective == "chalice-malok" {
			if err := trial.activity.Adapter.Project(t.Context(), activity, command, trial.runtime.Snapshot().State); err != nil {
				t.Fatal(err)
			}
		}
	}
	for sequence, vitality := range []uint64{14, 10, 2} {
		kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{Sensor: key, Sequence: uint32(sequence + 1),
			NativeFields: map[int]uint64{0: 1, 8: vitality, 9: 0, 10: 0}}, actor)
		if !accepted {
			t.Fatal("current typed actor getter rejected")
		}
		data["name"] = "malok"
		trial.send("strike."+kind, data)
		project()
		requireChaliceActorAdmission(t, core, 72, blightedChaliceShrine, "sq_kingpin_boss__knight")
	}
	if state := trial.runtime.Snapshot().State; state["malokPhase"] != float64(2) || state["completed"] == true {
		t.Fatal("typed getters did not drive both phase continuations", state)
	}
	trial.send("strike.observation.restarted", nil)
	project()
	requireChaliceActorAdmission(t, core, 72, blightedChaliceShrine, "sq_kingpin_boss__knight")
	// A genuine checkpoint reset replaces the scene constructor. Its next
	// earned summon must allocate a lifetime rather than inherit old authority.
	oldEpoch := trial.runtime.Snapshot().State["sceneEpoch"].(float64)
	trial.death()
	project()
	if err := trial.activity.Checkpoints.Reset(core, "shrine"); err != nil {
		t.Fatal(err)
	}
	_, reset := chaliceActorAuthority(t, core, 72, blightedChaliceShrine, "sq_kingpin_boss__knight")
	if reset.Enabled || reset.Generation != nil {
		t.Fatal("reset retained an old actor lifetime", reset)
	}
	trial.send("strike.checkpoint.retry", map[string]any{"scene": "shrine", "epoch": oldEpoch + 1})
	project()
	trial.send("strike.object", map[string]any{"name": "entrance-blight", "generation": 5,
		"authorityGeneration": 5, "boundDead": true})
	project()
	trial.clear("shrine-worshipers")
	project()
	requireChaliceActorAdmission(t, core, 72, blightedChaliceShrine, "sq_kingpin_boss__knight")
	trial.send("strike.actor.killed", map[string]any{"name": "malok", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "epoch": oldEpoch})
	trial.send("strike.actor", map[string]any{"name": "malok", "generation": 1, "authorityGeneration": 1,
		"bodyVitality": 0, "retired": false, "epoch": oldEpoch})
	if state := trial.runtime.Snapshot().State; state["completed"] == true || state["sceneEpoch"] != oldEpoch+1 {
		t.Fatal("replacement borrowed an old scene's actor evidence", state)
	}
}
