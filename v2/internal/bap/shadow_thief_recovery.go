package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func shadowThiefRecoveryActor(id string) (shadowFixedActor, bool) {
	for _, actor := range shadowFixedActors {
		if actor.ID == id {
			return actor, true
		}
	}
	return shadowFixedActor{}, false
}

func shadowThiefRecoveryCommands(id string) ([]storySensorCommand, error) {
	actor, found := shadowThiefRecoveryActor(id)
	if !found {
		return nil, fmt.Errorf("unsupported Shadow Thief recovery actor %q", id)
	}
	// F2 owns this unique allocation. Its zero-demand F1 parent, continuity
	// holder and surrounding support keep their existing published lifetimes.
	return []storySensorCommand{{Role: 1, Registry: actor.Registry, Name: actor.Actor,
		Family: 2, State: ActorSensorState{Enabled: true}, Restart: true}}, nil
}

func shadowThiefRecoveryPhase(id, phase string) bool {
	switch id {
	case "warrens-taniks":
		return phase == "warrens-taniks"
	case "eye-taniks":
		return phase == "eye"
	case "walker":
		return phase == "walker"
	case "chase-taniks":
		return phase == "chase"
	case "final-taniks":
		return phase == "final"
	}
	return false
}

// Recovery is a durable named request retaining the unavailable generation.
// Revalidate before preparing it; a valid temporarily unready owner must retry,
// while an obsolete generation/phase cannot renew a different required life.
func shadowThiefRecoveryAdapter(adapter *activityAdapter) *activityAdapter {
	input := adapter.Input
	adapter.Input = func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		if activity.game == nil {
			return input(ctx, activity, session, request)
		}
		before := activity.game.Snapshot().State
		inputErr := input(ctx, activity, session, request)
		feedbackErr := activity.shadowThiefRecoveryFeedback(ctx, session, request, before)
		if inputErr != nil {
			return inputErr // A later unrelated failed drain does not revoke committed input.
		}
		return feedbackErr
	}
	project := adapter.Project
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, snapshot map[string]any) error {
		if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "recover/") {
			return project(ctx, activity, command, snapshot)
		}
		id := command.Type + "/" + command.Objective + "/" + command.ID
		if activity.storyApplied[id] {
			return nil
		}
		if activity.storyPending[id] != nil {
			return activity.projectStoryCommands(ctx, id, nil) // Frozen whole-write retry owns its prepared generation.
		}
		name := strings.TrimPrefix(command.Objective, "recover/")
		actor, found := shadowThiefRecoveryActor(name)
		phase, _ := snapshot["phase"].(string)
		retreats, _ := snapshot["retreats"].(map[string]any)
		request, _ := snapshot["actorRecoveryPending"].(map[string]any)
		generation, qualified := authoredStrikeCohortUint(request["generation"], true)
		scene := "ketch"
		if name == "warrens-taniks" {
			scene = "warrens"
		}
		if !found || !qualified || generation == 0 || request["name"] != name || request["scene"] != scene ||
			request["epoch"] != snapshot["sceneEpoch"] || request["issued"] != true ||
			retreats[name] == true || !shadowThiefRecoveryPhase(name, phase) || snapshot["scene"] != scene ||
			snapshot["completed"] == true {
			return nil
		}
		if len(activity.storyPending) != 0 || snapshot["interrupted"] == true {
			return fmt.Errorf("%w: Shadow recovery waits for current delivery", errStoryStreamPending)
		}
		session := activity.sockets[0]
		if session == nil || session.closed.Load() {
			return errStoryStreamPending
		}
		session.mu.Lock()
		core, wire := session.selectedCore, session.restorationWire()
		if core == nil || !session.selectedCoreOwned || core.Role != SelectedAccountPrimaryStream ||
			core.Catalog != "shadow-thief" || core.Selection != activity.selection {
			session.mu.Unlock()
			return nil
		}
		if wire.current == nil || wire.current.Index < 0 {
			session.mu.Unlock()
			return fmt.Errorf("%w: Shadow recovery waits for Current", errStoryStreamPending)
		}
		if wire.current.Index != actor.Map*8 {
			session.mu.Unlock()
			return nil
		}
		key := StorySensorKey{actor.Registry, 2, actor.ActorIndex}
		demand, owned := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
		if !owned || !demand.Enabled || demand.Generation == nil || *demand.Generation != generation {
			session.mu.Unlock()
			return nil
		}
		ready := core.Published && !core.PeerWithdrawn && !core.MissionPublishing &&
			core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire)
		session.mu.Unlock()
		if !ready {
			return fmt.Errorf("%w: Shadow recovery waits for admitted player", errStoryStreamPending)
		}
		commands, err := shadowThiefRecoveryCommands(name)
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, id, commands)
	}
	return adapter
}

// The ordinary collector may see a staged allocation during an uncertain write.
// Shared passive capture qualifies new unavailable lives. Retire old intent
// only after fresh admitted active feedback matches successfully written F2.
func (activity *activityInstance) shadowThiefRecoveryFeedback(ctx context.Context, session *Session, request SelectedAccountRequest, before map[string]any) error {
	if request.Kind != SAKind06 || session == nil || activity.sockets[0] != session {
		return nil
	}
	update, err := DecodeStorySense(request.Body)
	if err != nil {
		return nil
	}
	state := activity.game.Snapshot().State
	actors, _ := state["actors"].(map[string]any)
	previousActors, _ := before["actors"].(map[string]any)
	pending, _ := state["actorRecoveryPending"].(map[string]any)
	for _, record := range update.Records {
		for _, actor := range shadowFixedActors {
			key := StorySensorKey{actor.Registry, 2, actor.ActorIndex}
			if record.Sensor != key {
				continue
			}
			current, _ := actors[actor.ID].(map[string]any)
			previous, _ := previousActors[actor.ID].(map[string]any)
			generation, valid := authoredStrikeCohortUint(current["generation"], true)
			if !valid || generation == 0 || current["generation"] != current["authorityGeneration"] ||
				current["sequence"] != float64(record.Sequence) || previous["sequence"] == current["sequence"] {
				continue
			}
			kind := ""
			if pending["name"] == actor.ID && pending["epoch"] == state["sceneEpoch"] &&
				pending["scene"] == state["scene"] && pending["generation"] != current["generation"] {
				kind = "acknowledged"
			}
			if kind == "" {
				continue
			}
			session.mu.Lock()
			core, wire := session.selectedCore, session.restorationWire()
			ready := core != nil && session.selectedCoreOwned && core.Role == SelectedAccountPrimaryStream &&
				core.Catalog == "shadow-thief" && core.Selection == activity.selection && core.ClientSceneInitialized &&
				core.Published && !core.PeerWithdrawn && core.Load.Epoch == wire.sensorEpoch &&
				wire.current != nil && wire.current.Index == actor.Map*8 && missionAdmittedPlayerReady(core, wire)
			if ready {
				published, _ := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
				ready = core.Senses[key].Sequence == record.Sequence && core.Senses[key].LoadEpoch == wire.sensorEpoch &&
					published.Enabled && published.Generation != nil && *published.Generation == generation
			}
			session.mu.Unlock()
			if !ready {
				continue
			}
			if err := activity.game.Dispatch(ctx, game.Event{
				ID:   fmt.Sprintf("shadow/recovery-%s/%v/%v/%s/%d/%d", kind, state["sceneEpoch"], state["observationEpoch"], actor.ID, generation, record.Sequence),
				Type: "strike.actor.recovery." + kind, Data: map[string]any{
					"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					"name": actor.ID, "generation": generation, "sequence": record.Sequence,
				},
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
