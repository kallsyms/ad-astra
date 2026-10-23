package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Only a classified, cancellable same-scene proposal pauses collection. Legacy
// interruption, forced failure and a committed reload keep their old invalidation.
func authoredStrikePendingCohortCheckpoint(state map[string]any, scene resolvedStrikeScene) bool {
	if state["interrupted"] != true || state["completed"] == true || state["checkpointRequired"] == true || state["scene"] != scene.ID {
		return false
	}
	phase, hasPhase := state["phase"].(string)
	if !hasPhase || phase == "" {
		return false
	}
	target, _ := state["checkpointTarget"].(map[string]any)
	epoch, valid := authoredStrikeCohortUint(state["sceneEpoch"], true)
	targetEpoch, matching := authoredStrikeCohortUint(target["epoch"], true)
	return valid && matching && epoch == targetEpoch && target["scene"] == scene.ID && target["phase"] == phase && target["index"] == float64(scene.Index)
}

func authoredStrikeCohortRecoveryBinding(scene resolvedStrikeScene, key StorySensorKey) bool {
	for _, cohort := range scene.actorCohorts {
		if !cohort.RecoverCancelledCheckpoint {
			continue
		}
		for _, actor := range cohort.Actors {
			if actor.key == key {
				return true
			}
		}
	}
	return false
}

// A durable receipt reports lost collection opportunity, never death progress.
// The occurrence stays rejected in the ordinary terminal receipt ledger.
func (a *activityInstance) recordActorCohortCheckpointRecovery(ctx context.Context, cohort resolvedStrikeActorCohort, scope authoredStrikeActorCohortScope) error {
	if !cohort.RecoverCancelledCheckpoint || !scope.admitted || !scope.eligible || !scope.pendingCheckpoint || scope.generation == 0 || scope.generation >= 0x7fffffff {
		return nil
	}
	id := fmt.Sprintf("strike/cohort-recovery/%s/%d/%d/%d/%d", cohort.ID, scope.epoch, scope.observation, scope.join, scope.generation)
	return a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.actor.cohort.recovery-required", Data: map[string]any{
		"id": cohort.ID, "qualified": true, "scene": a.game.Snapshot().State["scene"], "epoch": scope.epoch, "observationEpoch": scope.observation,
		"authorityGeneration": scope.generation, "resourceJoin": fmt.Sprintf("%016x", scope.join), "character": fmt.Sprintf("%016x", scope.character),
	}})
}

func completeCohortActorCommands(actor ActorSensorState) bool {
	// Nil is an authoritative no-command state; an empty complete vector is
	// valid too. Sparse cursor/entries cannot reconstruct a whole vector.
	if actor.Commands == nil {
		return true
	}
	if actor.Commands.StartingCursor != 0 {
		return false
	}
	for _, entry := range actor.Commands.Entries {
		if entry == nil {
			return false
		}
	}
	return true
}

// Recovery is opt-in to a finite source declaration. Copy complete published F2
// authority, replace only its allocation, and retain fixed zero-demand parents.
// Obsolete/new-core requests become no-ops; an existing immutable delivery plan
// is retried by projectStoryCommands without deciding a new generation again.
func (a *activityInstance) authoredStrikeCohortRecoveryCommands(snapshot map[string]any, scenes map[int32]resolvedStrikeScene) ([]storySensorCommand, error) {
	if snapshot["completed"] == true || snapshot["interrupted"] == true {
		return nil, nil
	}
	requests, _ := snapshot["actorCohortRecoveryRequests"].(map[string]any)
	session := a.sockets[0]
	if len(requests) == 0 || session == nil || session.closed.Load() {
		return nil, nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || !session.selectedCoreOwned || session.activity != a || session.restorationSocket != 1 || core.Role != SelectedAccountPrimaryStream || core.Selection != a.selection || !core.Published || core.PeerWithdrawn || wire.current == nil {
		return nil, nil
	}
	scene, found := scenes[wire.current.Index]
	if !found || snapshot["scene"] != scene.ID {
		return nil, nil
	}
	ready := missionPresentationPlayerReady(session, core, wire)
	scope := a.authoredStrikeActorCohortAdmission(session, core, scene, ready, true, snapshot)
	if !scope.admitted || !scope.eligible {
		return nil, nil
	}
	var commands []storySensorCommand
	for _, cohort := range scene.actorCohorts {
		if !cohort.RecoverCancelledCheckpoint {
			continue
		}
		if collected := a.actorCohorts[cohort.ID]; collected != nil && collected.emitted {
			continue
		}
		request, _ := requests[cohort.ID].(map[string]any)
		generation, valid := authoredStrikeCohortUint(request["authorityGeneration"], true)
		if !valid || generation >= 0x7fffffff || request["requested"] != true || !authoredCarryRecoveryEpochMatches(snapshot, request, session.resourceJoinGeneration) || request["character"] != fmt.Sprintf("%016x", core.Join.Identity.CharacterKey) {
			continue
		}
		published := map[StorySensorKey]missionSensorState{}
		for _, binding := range append(append([]resolvedStrikeBinding(nil), cohort.Actors...), cohort.DisabledPeers...) {
			published[binding.key] = a.publishedStrikeCaptureAuthority(session, core, binding.key)
		}
		qualified := scope.forCohort(cohort, published)
		if !qualified.eligible || qualified.generation != generation {
			continue
		}
		batch := make([]storySensorCommand, 0, len(cohort.Actors))
		for _, binding := range cohort.Actors {
			actor, enabled := published[binding.key].(ActorSensorState)
			if !enabled || !actor.Enabled || actor.Generation == nil || *actor.Generation != generation || !completeCohortActorCommands(actor) {
				batch = nil
				break
			}
			batch = append(batch, storySensorCommand{Role: 1, Registry: binding.Registry, Name: binding.Name, Family: 2, State: actor, Restart: true,
				PublicationGuard: missionPresentationGuard{selection: a.selection, seed: core.MissionSeed, scene: scene.Index, occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch}})
		}
		commands = append(commands, batch...)
	}
	if len(commands) != 0 && !scope.ready {
		// A still-owned request waits for its current player rather than
		// consuming the one-shot recovery outbox during a temporary pause.
		return nil, errStoryStreamPending
	}
	return commands, nil
}
