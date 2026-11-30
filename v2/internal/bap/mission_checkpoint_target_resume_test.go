package bap

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Reopen the real persisted script, then use its registered ordinary Resume.
// No target/earned fields are patched into the snapshot by this fixture.
func TestCheckpointTargetColdAdapterResume(t *testing.T) {
	t.Parallel()
	legacy, _ := activityDefinitionByKind("dark-within")
	lair, _ := activityDefinitionByKind("devils-lair")
	cases := []struct {
		name        string
		definition  activityDefinition
		targetScene string
		targetIndex int32
		setup       []game.Event
		forced      bool
	}{
		{"legacy", legacy, "lunar", 64, []game.Event{
			{Type: "strike.scene.ready", Data: map[string]any{"id": "route-6-0"}},
			{Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:13"}},
			{Type: "interaction.evidence", Data: map[string]any{"incident": 2934}},
		}, false},
		{"authored", queensRansomDefinition(), "juncture", 96, []game.Event{
			{Type: "strike.scene.ready", Data: map[string]any{"id": "citadel"}},
		}, false},
		{"lair", lair, "refinery", 152, []game.Event{
			{Type: "strike.route.arrived", Data: map[string]any{"id": "refinery", "epoch": 1}},
			{Type: "strike.interaction.completed", Data: map[string]any{"id": "barrier", "epoch": 1}},
			{Type: "strike.squad.state", Data: map[string]any{"name": "sq_objective_fallen01a", "state": 3, "sequence": 7, "memberCount": 2}},
		}, false},
		{"forced", shadowCallDefinition(), "spire", 8, []game.Event{
			{Type: "strike.scene.ready", Data: map[string]any{"id": "spire", "atUnixMilli": 1000}},
		}, true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			store, _, _ := checkpointPlayerTestStore(t, t.Context())
			definition, ok := test.definition.gameDefinition()
			if !ok {
				t.Fatal("missing definition")
			}
			run, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
			if err != nil {
				t.Fatal(err)
			}
			serial := 0
			send := func(kind string, values map[string]any) {
				t.Helper()
				serial++
				data := map[string]any{}
				for key, value := range values {
					data[key] = value
				}
				state := run.Snapshot().State
				for field, source := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
					if _, present := data[field]; !present {
						data[field] = state[source]
					}
				}
				if _, present := data["sequence"]; !present {
					data["sequence"] = serial
				}
				if err := run.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			send("activity.created", nil)
			send("activity.ready", nil)
			for _, event := range test.setup {
				send(event.Type, event.Data)
			}
			state := run.Snapshot().State
			send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
				"checkpointTarget": map[string]any{"scene": test.targetScene, "index": test.targetIndex, "phase": state["phase"], "epoch": state["sceneEpoch"]}})
			if test.forced {
				send("strike.shadow.elapsed", map[string]any{"deadline": 241000, "atUnixMilli": 241000})
			}
			before := run.Snapshot()
			if before.State["checkpointTarget"] == nil || before.State["interrupted"] != true {
				t.Fatal("no accepted modern interruption", before.State)
			}
			if test.name == "lair" {
				squad := before.State["squads"].(map[string]any)["sq_objective_fallen01a"].(map[string]any)
				if squad["populationWitness"] != true || squad["memberCount"] != float64(2) || squad["sequence"] != float64(7) || before.State["checkpointPending"] != true {
					t.Fatal("fixture lacks actual live population witness", squad)
				}
			}
			cold, err := game.OpenDefinition(t.Context(), before.ID, before.Owner, definition, store)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, cold.Snapshot()) {
				t.Fatal("cold open changed durable state")
			}
			activity := &activityInstance{kind: test.definition.Kind, policy: &test.definition, game: cold}
			if err := test.definition.Adapter.Resume(t.Context(), activity, "replacement-transport"); err != nil {
				t.Fatal(err)
			}
			after := cold.Snapshot()
			if after.State["checkpointTarget"] != nil || after.State["interrupted"] != test.forced || after.State["phase"] != before.State["phase"] {
				t.Fatal("ordinary Resume retained native-life target or changed earned phase", after.State)
			}
			if test.forced && after.State["checkpointRequired"] != true {
				t.Fatal("Resume cancelled independent deadline failure")
			}
			if test.name == "legacy" && !reflect.DeepEqual(before.State["ghost"], after.State["ghost"]) {
				t.Fatal("Resume reset earned Ghost evidence")
			}
			if test.name == "lair" {
				expected := before.State
				delete(expected, "checkpointTarget")
				delete(expected, "checkpointPending")
				expected["interrupted"] = false
				if !reflect.DeepEqual(expected, after.State) || !reflect.DeepEqual(before.Pending, after.Pending) {
					t.Fatal("Lair Resume changed surviving population/watermarks/earned commands", after.State)
				}
			} else {
				if after.State["scene"] != "" {
					t.Fatal("Resume selected obsolete local target instead of awaiting actual admission", after.State)
				}
				// These scripts reject an old retry after ordinary Resume. Lair
				// preserves its older retry API; transport/controller retirement
				// supplies that guard rather than rewriting its historical rule.
				retryBefore := cold.Snapshot()
				if err := cold.Dispatch(t.Context(), game.Event{ID: "obsolete-retry", Type: "strike.checkpoint.retry", Data: map[string]any{"scene": test.targetScene, "epoch": before.State["sceneEpoch"].(float64) + 1}}); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(retryBefore.State, cold.Snapshot().State) {
					t.Fatal("old target authorized a retry after Resume")
				}
			}
		})
	}
}

func TestCheckpointTargetResumeWaitsForActualFreshCurrentPlayer(t *testing.T) {
	t.Parallel()
	trial := localTargetSurvivorTrial(t)
	participantRestrictionEvent(t, trial, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	participantRestrictionEvent(t, trial, "interaction.evidence", map[string]any{"incident": 2934})
	fallbackDeath(t, trial, 0x9b1)
	localTargetStopCountdown(t, trial)
	before := trial.activity.game.Snapshot()
	trial.session.closeMissionCheckpoint(nil)
	definition, _ := trial.activity.activityDefinition()
	script, _ := definition.gameDefinition()
	script.ActivityHash = before.ActivityHash
	cold, err := game.OpenDefinition(t.Context(), before.ID, before.Owner, script, trial.session.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.game = cold
	trial.activity.mu.Lock()
	err = definition.Adapter.Resume(t.Context(), trial.activity, "fresh-current-resume")
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if state := cold.Snapshot().State; state["checkpointTarget"] != nil || state["interrupted"] != false || state["scene"] != "" || !reflect.DeepEqual(state["ghost"], before.State["ghost"]) {
		t.Fatal("cold Resume did not retire only modern hold", state)
	}
	observeMissionScene(t, trial)
	if cold.Snapshot().State["scene"] != "" {
		t.Fatal("old dead Started restored after Resume")
	}
	feedbackObservedMissionScene(t, trial, 4, false)
	if cold.Snapshot().State["scene"] != "" {
		t.Fatal("Ready-only restored after Resume")
	}
	feedbackObservedMissionScene(t, trial, 5, true)
	state := cold.Snapshot().State
	if state["scene"] != "lunar" || state["phase"] != before.State["phase"] || !reflect.DeepEqual(state["ghost"], before.State["ghost"]) {
		t.Fatal("fresh own actual Current/F12 did not restore earned encounter", state)
	}
	if len(fallbackLifecycleTrial(t, trial).events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("ordinary Resume reconstructed checkpoint")
	}
}

func TestCheckpointTargetPrearmFailureActualRespawnCancelsLocalHold(t *testing.T) {
	t.Parallel()
	trial := localTargetSurvivorTrial(t)
	participantRestrictionEvent(t, trial, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	participantRestrictionEvent(t, trial, "interaction.evidence", map[string]any{"incident": 2934})
	policy := *trial.activity.policy
	checkpoint := *policy.Checkpoints
	originalGenerate := checkpoint.Generate
	rejected := errors.New("injected scene generation failure")
	checkpoint.Generate = func(string) ([]byte, error) { return nil, rejected }
	policy.Checkpoints = &checkpoint
	trial.activity.policy = &policy
	lifecycle := fallbackLifecycleTrial(t, trial)
	lifecycle.player(t, 3, true)
	if err := trial.session.handleGeneratedStory(t.Context(), fallbackDeathRequest(t, trial, 0x9b2)); !errors.Is(err, rejected) {
		t.Fatal("actual death did not retain the failed arm", err)
	}
	before := trial.activity.game.Snapshot()
	if trial.activity.checkpoint.state != nil || trial.activity.checkpointLife.target == nil || before.State["interrupted"] != true || before.State["scene"] != "route-6-0" {
		t.Fatal("failed pre-arm did not retain exact durable target", before.State)
	}
	checkpoint.Generate = originalGenerate
	lifecycle.player(t, 4, false)
	runTriggerAdmissionRequest(t, trial.session, lifecycle.respawnRequest(t, trial.session))
	after := trial.activity.game.Snapshot()
	if after.State["interrupted"] != false || after.State["checkpointTarget"] != nil || after.State["scene"] != before.State["scene"] || !reflect.DeepEqual(after.State["ghost"], before.State["ghost"]) {
		t.Fatal("accepted actual resurrection did not cancel only the local hold", after.State)
	}
	if len(lifecycle.events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("pre-arm revive reconstructed NPCs")
	}
	respawns := lifecycle.events(t, "player.respawned")
	if len(respawns) != 1 || respawns[0].Data["checkpointCancelled"] != true || respawns[0].Data["scene"] != "lunar" {
		t.Fatal("native resurrection was not scoped to its retained local target", respawns)
	}
}

func TestCheckpointTargetOneShotDeathSurvivesFailedCountdown(t *testing.T) {
	t.Parallel()
	trial := localTargetSurvivorTrial(t)
	participantRestrictionEvent(t, trial, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	participantRestrictionEvent(t, trial, "interaction.evidence", map[string]any{"incident": 2934})
	if !trial.activity.effectiveRespawnRestriction(trial.session) {
		t.Fatal("fixture did not deliver an effective restricted Playing encounter")
	}
	lifecycle := fallbackLifecycleTrial(t, trial)
	lifecycle.player(t, 3, true)
	writer := &lifecycleCountdownFailureConn{missionMembershipCaptureConn: trial.conn, failCountdown: true}
	trial.session.mu.Lock()
	trial.session.conn = writer
	trial.session.mu.Unlock()
	if err := trial.session.handleGeneratedStory(t.Context(), fallbackDeathRequest(t, trial, 0x9b3)); err == nil {
		t.Fatal("countdown writer did not fail")
	}
	before := trial.activity.game.Snapshot()
	if before.State["checkpointTarget"] == nil || before.State["interrupted"] != true {
		t.Fatal("one-shot death lost durable target", before.State)
	}
	writer.mu.Lock()
	writer.failCountdown = false
	writer.mu.Unlock()
	// Only a newer actual player report resumes the retained lifecycle. The
	// captured death incident is not sent again.
	lifecycle.player(t, 4, true)
	localTargetStopCountdown(t, trial)
	if trial.activity.checkpoint.state == nil || !trial.activity.checkpoint.countdownPublished || trial.activity.checkpoint.state.scene != "lunar" {
		t.Fatal("ordinary continuation did not complete failed local countdown")
	}
	if len(lifecycle.events(t, "combat.report")) != 1 || !reflect.DeepEqual(before.State, trial.activity.game.Snapshot().State) {
		t.Fatal("publication recovery redispatched death or changed earned target")
	}
}

func TestCheckpointTargetReturnCannotBorrowPriorCurrentOccurrence(t *testing.T) {
	t.Parallel()
	trial := localTargetSurvivorTrial(t)
	fallbackDeath(t, trial, 0x9b4)
	localTargetStopCountdown(t, trial)
	before := trial.activity.game.Snapshot()
	target := trial.activity.checkpointLife.target
	if target == nil {
		t.Fatal("fixture did not qualify local target")
	}
	// Real C15 out-and-back, without any intervening F12 or policy evaluation.
	// The final reference/core/load epoch match; the constructor occurrence is
	// the independent fact that prevents old target/control reuse.
	reportObservedMissionCurrent(t, trial, 56)
	trial.session.mu.Lock()
	current := target.participant.current
	trial.session.mu.Unlock()
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: current}})
	if handled, err := trial.session.handleSelectedAccountCore(t.Context(), NewSelectedAccountRequest(trial.session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)); !handled || err != nil {
		t.Fatal("actual return Current", handled, err)
	}
	trial.activity.mu.Lock()
	_, _, _, accepted := trial.activity.checkpointRecoveryScene(trial.activity.game.Snapshot().State, trial.session)
	alive := trial.activity.checkpoint.alive(t.Context(), trial.activity, trial.session)
	trial.activity.mu.Unlock()
	if accepted || alive || !reflect.DeepEqual(before.State, trial.activity.game.Snapshot().State) {
		t.Fatal("new Current occurrence borrowed previous target or mutated earned state")
	}
}
