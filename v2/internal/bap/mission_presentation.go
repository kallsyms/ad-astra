package bap

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type missionPresentationSource struct {
	owner string
	scene string
	epoch float64
}

func readMissionPresentationSource(state map[string]any, name string) (missionPresentationSource, error) {
	cues, _ := state["presentationCues"].(map[string]any)
	entry, _ := cues[name].(map[string]any)
	owner, _ := entry["owner"].(string)
	if owner == "activity" {
		return missionPresentationSource{owner: owner}, nil
	}
	scene, _ := entry["scene"].(string)
	epoch, ok := entry["epoch"].(float64)
	if owner != "scene" || scene == "" || !ok || math.IsNaN(epoch) || math.IsInf(epoch, 0) || epoch < 0 || math.Trunc(epoch) != epoch || epoch > 9007199254740991 {
		return missionPresentationSource{}, fmt.Errorf("presentation %q lacks durable source ownership", name)
	}
	return missionPresentationSource{owner, scene, epoch}, nil
}

// This guard follows the retained native occurrence across transport replacement.
// Script scene/epoch supersession is checked by the projector, which owns the
// runtime lock; the writer never tries to reacquire that lock from Session.mu.
type missionPresentationGuard struct {
	selection  DirectorSelection
	seed       uint64
	scene      int32
	occurrence uint64
	epoch      byte
}

func (guard missionPresentationGuard) validateStoryPublication(session *Session, core *selectedAccountCore) error {
	if core == nil || core.Selection != guard.selection || core.MissionSeed != guard.seed || core.PeerWithdrawn {
		return errStoryPublicationScope
	}
	wire := session.restorationWire()
	if guard.scene >= 0 {
		if wire.current == nil || wire.current.Index < 0 {
			return errStoryStreamPending
		}
		if wire.current.Index != guard.scene || wire.sensorEpoch != guard.epoch || core.PhaseScenes.occurrence != guard.occurrence {
			return errStoryPublicationScope
		}
	}
	if !missionPresentationPlayerReady(session, core, wire) {
		return errStoryStreamPending
	}
	return nil
}

// Presentation uses the established scene-admission proof, not the stricter
// living-player interaction affordance. In particular, initial scene admission
// can precede an idle Goal, transport active bit or restriction constructor
// floor. Waiting on those unrelated gates can hold the opening encounter behind
// its arrival narration. This inspection never consumes the scene's Started.
func missionPresentationPlayerReady(session *Session, core *selectedAccountCore, wire *towerBubbleState) bool {
	if core == nil || wire == nil || core.Role != SelectedAccountPrimaryStream || !core.Published ||
		!core.ClientSceneInitialized || core.PeerWithdrawn || core.Story == nil || !core.Story.Started ||
		wire.current == nil || wire.current.Index < 0 || wire.current.Ordinal < 0 || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived || core.ResumedMission && core.Load.GoalPhase != 0 {
		return false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if player.Sequence == 0 || player.PlayerState == nil || player.LoadEpoch != wire.sensorEpoch ||
		player.PlayerState.Core.ContentOrdinal != wire.current.Index>>3 ||
		!player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
		return false
	}
	clock, world := core.publicationGameplayClock()
	if !clock.started || clock.stopped || world == 0 || clock.worldID != world {
		return false
	}
	// A manager pause freezes cumulative scoreboard time. Sequence activation
	// uses its owning sensor-publication clock, so pause alone is not another
	// readiness gate; Current, reset epoch and Started still qualify the source.
	// Authored scene admission has its own Current/Started freshness floor,
	// independent of the restriction publisher. Legacy Lair instead admits its
	// source through exact Current/hash/purge plus local controller feedback.
	if ready := core.missionSceneReadiness; ready != nil {
		observation := missionSceneObservation{session: session, generation: session.resourceJoinGeneration,
			identity: core.Join.Identity, service: core.Join.ServiceToken, selection: core.Selection, catalog: core.Catalog,
			occurrence: core.PhaseScenes.occurrence, sensorEpoch: wire.sensorEpoch, index: wire.current.Index}
		return ready.observation == observation && player.Sequence > ready.after
	}
	return true
}

// Only named one-shot presentation intents opt into this policy. A scene-owned
// cue waits for its own current player, survives same-occurrence reconnect, and
// is retired after a crossing/reset rather than replayed in the next room.
// Sustained music/environment state continues through projectStoryCommands.
func (activity *activityInstance) projectMissionPresentationCommands(ctx context.Context, command game.Command, state map[string]any, commands []storySensorCommand, scenes []authoredStrikeScene) error {
	id := command.Type + "/" + command.Objective + "/" + command.ID
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return activity.projectStoryCommands(ctx, id, commands)
	}
	guard, handled, err := activity.prepareMissionPresentation(command, state, scenes)
	if handled || err != nil {
		return err
	}
	session := activity.sockets[0]
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	if err := guard.validateStoryPublication(session, core); err != nil {
		session.mu.Unlock()
		if errors.Is(err, errStoryPublicationScope) {
			activity.retireMissionPresentation(id)
			return nil
		}
		return err
	}
	scene, err := destinationPackageScene(core.Catalog, wire.current.Index)
	if err == nil {
		if adapter := core.activityAdapter(); adapter != nil && adapter.SceneGlobals != nil {
			scene, err = adapter.SceneGlobals(scene)
		}
	}
	session.mu.Unlock()
	if err != nil {
		return err
	}
	if len(commands) == 0 {
		return fmt.Errorf("presentation %q has no authored commands", command.Objective)
	}
	commands = append([]storySensorCommand(nil), commands...)
	for position := range commands {
		cue := &commands[position]
		if cue.Role != 1 || cue.Family != 5 || cue.Restart || cue.PublicationGuard != nil {
			return fmt.Errorf("presentation %q requires primary sequence intent", command.Objective)
		}
		if _, ok := cue.State.(SequenceSensorState); !ok {
			return fmt.Errorf("presentation %q has incompatible sequence state", command.Objective)
		}
		if _, err := stoppedSequenceInitialCommands(scene, cue.Registry, cue.Name); err != nil {
			return err
		}
		cue.PublicationGuard = guard
	}
	err = activity.projectStoryCommands(ctx, id, commands)
	if errors.Is(err, errStoryPublicationScope) {
		activity.retireMissionPresentation(id)
		return nil
	}
	return err
}

// Adapters call this before evaluating mutable earned predicates. Once a source
// has retired, cleared transient combat/interaction fields must not prevent its
// obsolete narrative intent from releasing later gameplay outbox commands.
func (activity *activityInstance) preflightMissionPresentation(command game.Command, state map[string]any, scenes []authoredStrikeScene) (bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return false, nil
	}
	_, handled, err := activity.prepareMissionPresentation(command, state, scenes)
	return handled, err
}

func (activity *activityInstance) prepareMissionPresentation(command game.Command, state map[string]any, scenes []authoredStrikeScene) (missionPresentationGuard, bool, error) {
	id := command.Type + "/" + command.Objective + "/" + command.ID
	if activity.storyApplied[id] || activity.presentationRetired[id] {
		return missionPresentationGuard{}, true, nil
	}
	source, err := readMissionPresentationSource(state, command.Objective)
	if err != nil {
		return missionPresentationGuard{}, false, err
	}
	startup, err := activity.startupPresentationProof(command, state)
	if err != nil {
		return missionPresentationGuard{}, false, err
	}
	observationEpoch, _ := state["observationEpoch"].(float64)
	observationChanged := startup != nil && observationEpoch > startup.issuedObservationEpoch
	currentScene, _ := state["scene"].(string)
	scriptMissing := source.owner == "scene" && currentScene == "" && (state["sceneEpoch"] == source.epoch || observationChanged)
	if source.owner == "scene" && !scriptMissing && (state["scene"] != source.scene || state["sceneEpoch"] != source.epoch && !observationChanged) {
		activity.retireMissionPresentation(id)
		return missionPresentationGuard{}, true, nil
	}
	index := int32(-1)
	if source.owner == "scene" {
		matches := 0
		for _, scene := range scenes {
			if scene.ID == source.scene {
				index = scene.Index
				matches++
			}
		}
		if matches != 1 || index < 0 {
			return missionPresentationGuard{}, false, fmt.Errorf("presentation %q has no exact source scene", command.Objective)
		}
	}
	session := activity.sockets[0]
	if session == nil {
		return missionPresentationGuard{}, false, errStoryStreamPending
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || session.closed.Load() {
		session.mu.Unlock()
		return missionPresentationGuard{}, false, errStoryStreamPending
	}
	guard := missionPresentationGuard{selection: core.Selection, seed: core.MissionSeed, scene: index,
		occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch}
	if startup != nil {
		guard.scene, guard.seed, guard.occurrence, guard.epoch = startup.scene, startup.seed, startup.occurrence, startup.epoch
	}
	// A frozen plan keeps its original occurrence, including a same-map reset.
	if plan := activity.storyPending[id]; plan != nil {
		for _, owner := range plan.owners {
			for _, candidate := range owner.guards {
				if original, ok := candidate.(missionPresentationGuard); ok {
					guard = original
				}
			}
		}
	}
	err = guard.validateStoryPublication(session, core)
	if errors.Is(err, errStoryPublicationScope) {
		session.mu.Unlock()
		activity.retireMissionPresentation(id)
		return missionPresentationGuard{}, true, nil
	}
	if err != nil {
		session.mu.Unlock()
		return missionPresentationGuard{}, false, err
	}
	session.mu.Unlock()
	// A configured startup retains its original native source independently of
	// the legacy Resume clearing script scene. Fresh native readmission can
	// release its frozen write before MissionPublishing permits scene restore.
	if scriptMissing && startup == nil {
		return missionPresentationGuard{}, false, errStoryStreamPending
	}
	return guard, false, nil
}

// Retiring an uncertain prefix never manufactures a successful write. Preserve
// written stages and later scene constructors, restore only matching speculative
// authority, release the exact plan, and keep deferred normal scene demand.
func (activity *activityInstance) retireMissionPresentation(id string) {
	activity.retireMissionPublication(id, func(key StorySensorKey) bool { return key.Variant == 5 })
	if activity.presentationRetired == nil {
		activity.presentationRetired = make(map[string]bool)
	}
	activity.presentationRetired[id] = true
}

// Callers name the authority families their optional request may restore. A
// later constructor or successfully written stage always keeps its authority.
func (activity *activityInstance) retireMissionPublication(id string, restore func(StorySensorKey) bool) {
	if plan := activity.storyPending[id]; plan != nil {
		for _, owner := range plan.owners {
			session := owner.target
			session.mu.Lock()
			for _, batch := range plan.batches {
				if plan.owners[batch.role] != owner {
					continue
				}
				batch.receipt.retired.Store(true)
				if batch.receipt.written.Load() {
					maps.Copy(owner.baseline, batch.after)
				}
			}
			core := session.selectedCore
			if core == owner.core && session.resourceJoinGeneration == owner.generation {
				owner.advanceWrittenSnapshot()
				for _, batch := range plan.batches {
					for key, prepared := range batch.after {
						if !restore(key) || !reflect.DeepEqual(core.MissionAuthority[key], prepared) {
							continue
						}
						if prior := owner.baseline[key]; prior != nil {
							core.MissionAuthority[key] = prior
						} else {
							delete(core.MissionAuthority, key)
						}
					}
				}
				if core.StoryRecovery == owner.recovery {
					core.StoryRecovery = nil
					if owner.recovery != nil {
						owner.recovery.receipt.retired.Store(true)
					}
				}
				if owner.snapshot != nil {
					owner.snapshot.receipt.retired.Store(true)
				}
				if owner.snapshotDemand != nil {
					if core.DeferredMissionSnapshot == nil {
						core.DeferredMissionSnapshot = owner.snapshotDemand.clone()
					} else {
						core.DeferredMissionSnapshot.retainEarlier(owner.snapshotDemand)
					}
				}
				core.MissionPublishing = false
			}
			session.mu.Unlock()
		}
		delete(activity.storyPending, id)
	}
	if activity.retiredMissionPublications == nil {
		activity.retiredMissionPublications = make(map[string]bool)
	}
	activity.retiredMissionPublications[id] = true
}
