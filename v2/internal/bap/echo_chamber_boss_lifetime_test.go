package bap

import (
	"context"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Reach the summoning capacitor through the real script and attach a current
// Tracker publication owner. The returned dispatcher uses the actual adapter
// and acknowledges complete output batches; it does not preseed boss authority.
func newEchoBossProjectionTrial(t *testing.T) (*earnedCheckpointTrial, *activityInstance, func()) {
	t.Helper()
	trial, current := echoCheckpointTrial(t, "initial_charge")
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene(trial.activity.Catalog, current)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{
		Catalog: trial.activity.Catalog, Role: SelectedAccountPrimaryStream,
		Join:       SelectedAccountJoin{ServiceToken: uint64(1) << 56},
		Definition: trial.activity.Global, Admission: &layout,
		Selection: installedStrikeActivities[294].Selection,
		Published: true, ClientSceneInitialized: true,
	}
	adapter := trial.spec.adapter()
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{echoTracker, 2, 7}
	if prior := core.MissionAuthority[key].(ActorSensorState); prior.Enabled || prior.Generation != nil {
		t.Fatal("test did not start from the actual disabled constructor", prior)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	session := &Session{
		selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
		serviceToken: [8]byte{1}, resourceJoinGeneration: 1,
		outbound: make(chan outboundBatch, 8), lifetime: ctx,
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()),
	}
	session.towerBubble.current = &bubbleReference{Index: current, Hash: EmptyDefinitionHash}
	admitStrikePresentationSceneForTest(t, session)
	activity := &activityInstance{
		kind: trial.activity.Kind, policy: &trial.activity, game: trial.runtime,
		sockets: [4]*Session{session},
	}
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
	project := func() {
		t.Helper()
		state := trial.runtime.Snapshot().State
		if err := trial.runtime.Drain(ctx, func(command game.Command) error {
			return adapter.Project(ctx, activity, command, state)
		}); err != nil {
			t.Fatal(err)
		}
	}
	return trial, activity, project
}

// No preseeded boss generation can conceal an admission that native
// vitality/terminal binding would reject.
func TestEchoInitialDepositPublishesBoundBossLifetime(t *testing.T) {
	t.Parallel()
	trial, activity, project := newEchoBossProjectionTrial(t)
	core := activity.sockets[0].selectedCore
	key := StorySensorKey{echoTracker, 2, 7}
	const current = int32(200)
	echoCheckpointDeposit(trial, "initial_deposit")
	project()
	actor := core.MissionAuthority[key].(ActorSensorState)
	if !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 {
		t.Fatal("earned initial deposit did not create a bindable boss lifetime", actor)
	}
	binding := trial.scenes[current].bindings[key]
	combatant, member := binding.CombatantHash, binding.MemberNameHash
	admitted, generation, found := authoredStrikeReportedActor(trial.scenes[current], core.MissionAuthority,
		CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &combatant}, Unknown10: &member})
	if !found || !admitted.RequireDeathWitness || generation != 1 {
		t.Fatal("fresh boss lifetime did not admit its exact terminal identity", admitted, generation, found)
	}
	// These are typed native getter fields, not a captured Echo boss packet.
	kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{Sensor: key, Sequence: 1,
		NativeFields: map[int]uint64{0: 1, 8: 14, 9: 0, 10: 0}}, actor)
	if !accepted || kind != "actor" || data["authorityGeneration"] != uint32(1) {
		t.Fatal("fresh boss authority rejected its native bound getter", kind, data, accepted)
	}
	data["name"] = "restorative_mind"
	trial.send("strike."+kind, data)
	// A duplicate capacitor delivery and a later earned combat delivery are
	// continuations. Neither may recreate the boss or erase its observed lifetime.
	echoCheckpointDeposit(trial, "initial_deposit")
	project()
	echoCheckpointDeposit(trial, "boss_deposit_0")
	project()
	if retained := core.MissionAuthority[key].(ActorSensorState); retained.Generation == nil || *retained.Generation != 1 {
		t.Fatal("a continuation replaced the boss lifetime", retained)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	project()
	if retained := core.MissionAuthority[key].(ActorSensorState); retained.Generation == nil || *retained.Generation != 1 {
		t.Fatal("ordinary tracker reentry replaced the boss lifetime", retained)
	}
	// Checkpoint Reset retires the whole scene authority before the next scene
	// epoch. The new summoning capacitor must allocate a fresh bindable actor;
	// continuing an old controller or borrowing its old getter is insufficient.
	oldEpoch := trial.runtime.Snapshot().State["sceneEpoch"].(float64)
	trial.death()
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.Checkpoints.Reset(core, "tracker"); err != nil {
		t.Fatal(err)
	}
	if reset := core.MissionAuthority[key].(ActorSensorState); reset.Enabled || reset.Generation != nil {
		t.Fatal("checkpoint constructor retained the old boss", reset)
	}
	trial.send("strike.checkpoint.retry", map[string]any{"scene": "tracker", "epoch": oldEpoch + 1})
	project()
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	project()
	echoCheckpointDeposit(trial, "initial_deposit")
	project()
	replacement := core.MissionAuthority[key].(ActorSensorState)
	if !replacement.Enabled || replacement.Generation == nil || *replacement.Generation != 1 {
		t.Fatal("fresh checkpoint scene did not allocate its own boss lifetime", replacement)
	}
	if state := trial.runtime.Snapshot().State; state["sceneEpoch"] != oldEpoch+1 || state["actors"].(map[string]any)["restorative_mind"] != nil {
		t.Fatal("fresh summon inherited an old observed actor", state)
	}
	trial.send("strike.actor.killed", map[string]any{
		"name": "restorative_mind", "authorityGeneration": 1, "killed": true,
		"requiresDeathWitness": true, "epoch": oldEpoch,
	})
	trial.send("strike.actor", map[string]any{
		"name": "restorative_mind", "generation": 1, "authorityGeneration": 1,
		"bodyVitality": 0, "retired": false, "epoch": oldEpoch,
	})
	if trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("old-scene terminal/getter completed a fresh summon")
	}
}
