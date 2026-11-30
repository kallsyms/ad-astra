package bap

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func pendingWakeningCohort(t *testing.T, partial bool) *wakeningAVTrial {
	t.Helper()
	trial := wakeningAVChamber(t, "wakers")
	for _, index := range []int{37, 39, 41, 43} {
		trial.nativeActor(t, index, 100, false)
	}
	if partial {
		trial.native(t, wakeningAVWakerTerminal(t, trial, 24001))
		trial.nativeActor(t, 37, 101, true)
	}
	state := trial.activity.game.Snapshot().State
	trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": map[string]any{"scene": "chamber", "phase": state["phase"], "index": 80, "epoch": state["sceneEpoch"]}})
	return trial
}

func TestAuthoredCohortCheckpointPausePreservesProvenPartialGroup(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"none", "live", "known-retired", "duplicate-terminal"} {
		t.Run(input, func(t *testing.T) {
			trial := pendingWakeningCohort(t, true)
			before := trial.population(t)
			switch input {
			case "live":
				trial.nativeActor(t, 39, 102, false)
			case "known-retired":
				trial.nativeActor(t, 37, 102, true)
			case "duplicate-terminal":
				trial.native(t, wakeningAVWakerTerminal(t, trial, 24001))
			}
			if len(trial.activity.game.Snapshot().State["actorCohortRecoveryRequests"].(map[string]any)) != 0 {
				t.Fatal("healthy pause invented recovery receipt", input)
			}
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
			after := trial.population(t)
			for _, index := range []int{37, 39, 41, 43} {
				key := StorySensorKey{wakeningSelection, 2, index}
				if after[key].Generation != before[key].Generation || after[key].ActorCommandRevision != before[key].ActorCommandRevision {
					t.Fatal("healthy cancellation recreated cohort", input, key, before[key], after[key])
				}
			}
			for n, index := range []int{39, 41, 43} {
				trial.native(t, wakeningAVWakerTerminal(t, trial, uint32(24002+n)))
				trial.nativeActor(t, index, 103, true)
			}
			if trial.activity.game.Snapshot().State["wakersCleared"] != true {
				t.Fatal("retained partial proof cannot complete", input)
			}
		})
	}
}

func TestAuthoredCohortCheckpointUnavailableMemberRequestsOneWholeRefight(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"new-terminal", "new-retired", "both", "duplicate-rejected"} {
		t.Run(input, func(t *testing.T) {
			trial := pendingWakeningCohort(t, true)
			before := trial.population(t)
			music := trial.sequence(t, 3)
			if input != "new-retired" {
				trial.native(t, wakeningAVWakerTerminal(t, trial, 25001))
			}
			if input != "new-terminal" {
				trial.nativeActor(t, 39, 102, true)
			}
			if input == "duplicate-rejected" {
				trial.native(t, wakeningAVWakerTerminal(t, trial, 25001))
			}
			if trial.activity.game.Snapshot().State["wakersCleared"] == true {
				t.Fatal("interrupted report earned progress")
			}
			requests := trial.activity.game.Snapshot().State["actorCohortRecoveryRequests"].(map[string]any)
			if len(requests) != 1 {
				t.Fatal("actual unavailable member lacks one durable receipt", input, requests)
			}
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
			after := trial.population(t)
			for _, index := range []int{37, 39, 41, 43} {
				key := StorySensorKey{wakeningSelection, 2, index}
				if after[key].Generation != before[key].Generation+1 || !after[key].ActorEnabled {
					t.Fatal("required whole refight missing", input, key, before[key], after[key])
				}
			}
			for key, old := range before {
				if key.Variant == 1 && (after[key].Generation != old.Generation || after[key].Seed != old.Seed || !reflect.DeepEqual(after[key].Counts, old.Counts)) {
					t.Fatal("cancellation changed parent/support demand", key, old, after[key])
				}
			}
			if !equalRetailPresentationState(trial.sequence(t, 3), music, true) {
				t.Fatal("cohort refight restarted retained music")
			}
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
			duplicate := trial.population(t)
			for _, index := range []int{37, 39, 41, 43} {
				key := StorySensorKey{wakeningSelection, 2, index}
				if duplicate[key].Generation != after[key].Generation {
					t.Fatal("duplicate cancellation repeated allocation")
				}
			}
			// Rejected producer serial remains rejected in the fresh generation.
			for _, index := range []int{37, 39, 41, 43} {
				trial.nativeActor(t, index, 200, false)
			}
			if input != "new-retired" {
				trial.native(t, wakeningAVWakerTerminal(t, trial, 25001))
			}
			collected := trial.activity.actorCohorts["wakers"]
			if collected != nil && len(collected.serials) != 0 {
				t.Fatal("rejected paused occurrence upgraded after refight")
			}
			for n, index := range []int{37, 39, 41, 43} {
				trial.native(t, wakeningAVWakerTerminal(t, trial, uint32(25101+n)))
				trial.nativeActor(t, index, 201, true)
			}
			if trial.activity.game.Snapshot().State["wakersCleared"] != true {
				t.Fatal("fresh whole refight cannot finish", input)
			}
		})
	}
}

func TestAuthoredCohortCheckpointRecoveryFrozenFailedWrite(t *testing.T) {
	t.Parallel()
	trial := pendingWakeningCohort(t, true)
	trial.nativeActor(t, 39, 102, true)
	state := trial.activity.game.Snapshot().State
	trial.connections[1].fail.Store(true)
	trial.activity.mu.Lock()
	err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "shared-cohort-failed-cancel", Type: "player.respawned", Data: map[string]any{"scene": "chamber", "epoch": state["sceneEpoch"], "checkpointCancelled": true}})
	if err == nil {
		err = trial.activity.drain(trial.ctx)
	}
	trial.activity.mu.Unlock()
	if !errors.Is(err, io.ErrClosedPipe) || len(trial.activity.storyPending) != 1 {
		t.Fatal("recovery did not retain failed immutable write", err)
	}
	var pending *storyDeliveryPlan
	for _, plan := range trial.activity.storyPending {
		pending = plan
	}
	frozen, err := json.Marshal(pending.batches[0].rows)
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	key := StorySensorKey{wakeningSelection, 2, 37}
	session.mu.Lock()
	published := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState)
	session.mu.Unlock()
	if published.Generation == nil || *published.Generation != 1 {
		t.Fatal("failed recovery became published earning", published)
	}
	trial.connections[1].fail.Store(false)
	trial.activity.mu.Lock()
	err = trial.activity.drain(trial.ctx)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	retried, _ := json.Marshal(pending.batches[0].rows)
	if !bytes.Equal(frozen, retried) {
		t.Fatal("failed recovery plan was recomputed")
	}
	after := trial.population(t)
	if after[key].Generation != 2 || len(trial.activity.storyPending) != 0 || len(trial.activity.game.Snapshot().Pending) != 0 {
		t.Fatal("retry allocated more than once", after[key])
	}
}

func TestAuthoredCohortCompletePublishedCommandVectorKinds(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		commands *ActorCommandChanges
		valid    bool
	}{
		{"none", nil, true}, {"empty", &ActorCommandChanges{}, true}, {"full", resumeActorVector(0x12345678), true},
		{"sparse", &ActorCommandChanges{Entries: []*ActorCommand{nil}}, false},
		{"cursor", &ActorCommandChanges{StartingCursor: 1}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if completeCohortActorCommands(ActorSensorState{Commands: test.commands}) != test.valid {
				t.Fatal("complete/no-command distinction lost")
			}
		})
	}
}

func TestAuthoredCohortCheckpointRecoveryRejectsObsoleteScope(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"current", "scene", "epoch", "observation", "join", "character", "generation", "interrupted", "completed", "selection", "unpublished", "disabled", "emitted", "new-core", "sparse-vector"} {
		t.Run(name, func(t *testing.T) {
			trial := pendingWakeningCohort(t, true)
			trial.nativeActor(t, 39, 102, true)
			snapshot := trial.activity.game.Snapshot().State
			snapshot["interrupted"] = false
			delete(snapshot, "checkpointTarget")
			request := snapshot["actorCohortRecoveryRequests"].(map[string]any)["wakers"].(map[string]any)
			request["requested"] = true
			session := trial.sessions[1]
			core := session.selectedCore
			key := StorySensorKey{wakeningSelection, 2, 37}
			switch name {
			case "scene":
				request["scene"] = "grave"
			case "epoch":
				request["epoch"] = float64(0)
			case "observation":
				request["observationEpoch"] = float64(999)
			case "join":
				request["resourceJoin"] = "0000000000000000"
			case "character":
				request["character"] = "0000000000000000"
			case "generation":
				request["authorityGeneration"] = float64(2)
			case "interrupted":
				snapshot["interrupted"] = true
			case "completed":
				snapshot["completed"] = true
			case "selection":
				core.Selection = worldsGraveSelection
			case "unpublished":
				core.Published = false
			case "disabled":
				actor := core.MissionAuthority[key].(ActorSensorState)
				actor.Enabled = false
				core.MissionAuthority[key] = actor
			case "emitted":
				trial.activity.actorCohorts["wakers"].emitted = true
			case "new-core":
				session.resourceJoinGeneration++
			case "sparse-vector":
				actor := core.MissionAuthority[key].(ActorSensorState)
				actor.Commands = &ActorCommandChanges{Entries: []*ActorCommand{nil}}
				core.MissionAuthority[key] = actor
			}
			scenes, err := theWakeningSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			commands, err := trial.activity.authoredStrikeCohortRecoveryCommands(snapshot, scenes)
			if err != nil || (len(commands) == 4) != (name == "current") {
				t.Fatal("obsolete/incomplete recovery was not a safe no-op", name, len(commands), err)
			}
		})
	}
}

func TestAuthoredCohortCheckpointCancellationWaitsForCurrentReadyOrUnrelatedWrite(t *testing.T) {
	t.Parallel()
	for _, pause := range []string{"current-not-started", "unrelated-frozen-write"} {
		t.Run(pause, func(t *testing.T) {
			trial := pendingWakeningCohort(t, true)
			trial.nativeActor(t, 39, 102, true)
			session := trial.sessions[1]
			var unrelated []storySensorCommand
			if pause == "current-not-started" {
				// Explicit same-owner readiness fixture; published actors and
				// current scene/join remain fixed while Started is unavailable.
				session.selectedCore.Story.Started = false
			} else {
				unrelated = []storySensorCommand{theWakeningTrigger(wakeningPhase, "moon_m7_phase_selection.pt_selection_phase_dialog_a", false)}
				trial.connections[1].fail.Store(true)
				trial.activity.mu.Lock()
				err := trial.activity.projectStoryCommands(trial.ctx, "cohort-unrelated", unrelated)
				trial.activity.mu.Unlock()
				if !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("unrelated writer pause missing", err)
				}
			}
			state := trial.activity.game.Snapshot().State
			trial.activity.mu.Lock()
			err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "cohort-delayed-cancel", Type: "player.respawned", Data: map[string]any{"scene": "chamber", "epoch": state["sceneEpoch"], "checkpointCancelled": true}})
			if err == nil {
				err = trial.activity.drain(trial.ctx)
			}
			trial.activity.mu.Unlock()
			if !errors.Is(err, errStoryStreamPending) || len(trial.activity.game.Snapshot().Pending) != 1 {
				t.Fatal("valid transiently unready recovery was consumed", pause, err, trial.activity.game.Snapshot().Pending)
			}
			if pause == "current-not-started" {
				session.selectedCore.Story.Started = true
			} else {
				trial.connections[1].fail.Store(false)
				trial.activity.mu.Lock()
				err = trial.activity.projectStoryCommands(trial.ctx, "cohort-unrelated", unrelated)
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
			}
			trial.activity.mu.Lock()
			err = trial.activity.drain(trial.ctx)
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			after := trial.population(t)
			for _, index := range []int{37, 39, 41, 43} {
				if after[StorySensorKey{wakeningSelection, 2, index}].Generation != 2 {
					t.Fatal("deferred current recovery did not renew once", pause, index)
				}
			}
			if len(trial.activity.game.Snapshot().Pending) != 0 {
				t.Fatal("ready recovery outbox did not settle")
			}
		})
	}
}

func TestAuthoredCohortCheckpointOptInAndClassifiedTargetBounds(t *testing.T) {
	t.Parallel()
	trial := newActorCohortTrial(t)
	core := trial.primary.selectedCore
	state := trial.activity.game.Snapshot().State
	state["phase"] = "active"
	state["interrupted"] = true
	target := map[string]any{"scene": trial.scene.ID, "phase": "active", "index": float64(trial.scene.Index), "epoch": state["sceneEpoch"]}
	state["checkpointTarget"] = target
	scope := trial.activity.authoredStrikeActorCohortAdmission(trial.primary, core, trial.scene, true, true, state)
	if !scope.pendingCheckpoint || scope.ready {
		t.Fatal("classified pending proposal did not pause readiness", scope)
	}
	declaration := trial.scene.actorCohorts[0]
	if got := scope.forCohort(declaration, core.MissionAuthority); got.eligible {
		t.Fatal("default declaration silently acquired cancellation policy")
	}
	declaration.RecoverCancelledCheckpoint = true
	if got := scope.forCohort(declaration, core.MissionAuthority); !got.eligible {
		t.Fatal("explicit finite declaration did not retain lifetime")
	}
	for _, field := range []string{"phase", "epoch", "index", "scene"} {
		t.Run(field, func(t *testing.T) {
			before := target[field]
			target[field] = nil
			if authoredStrikePendingCohortCheckpoint(state, trial.scene) {
				t.Fatal("incomplete proposal qualified", field)
			}
			target[field] = before
		})
	}
	delete(state, "checkpointTarget")
	if authoredStrikePendingCohortCheckpoint(state, trial.scene) {
		t.Fatal("legacy interruption gained pending semantics")
	}
	state["checkpointTarget"] = target
	state["checkpointRequired"] = true
	if authoredStrikePendingCohortCheckpoint(state, trial.scene) {
		t.Fatal("committed required reset became cancellable")
	}
}
