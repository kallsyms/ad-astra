package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The script retains the unavailable F2 lifetime until a new allocation's
// admitted getter acknowledges it. Delay valid intent through readiness or
// writer failures, and ignore obsolete requests.
func nexusRecoveryAdapter(adapter *activityAdapter) *activityAdapter {
	input := adapter.Input
	adapter.Input = func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		before := activity.game.Snapshot().State
		inputErr := input(ctx, activity, session, request)
		// A later unrelated drain error does not undo a committed input. The
		// acknowledgement independently requires fresh script and published proof.
		if err := activity.qualifyNexusRecoveryFeedback(ctx, session, request, before); err != nil {
			return err
		}
		return inputErr
	}
	project := adapter.Project
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, snapshot map[string]any) error {
		if command.Type != "encounter.activate" || command.Objective != "nexus_recover_sekrion" {
			return project(ctx, activity, command, snapshot)
		}
		id := command.Type + "/" + command.Objective + "/" + command.ID
		if activity.storyApplied[id] {
			return nil
		}
		if activity.storyPending[id] != nil {
			return activity.projectStoryCommands(ctx, id, nil)
		}
		request, _ := snapshot["sekrionRecovery"].(map[string]any)
		generation, valid := authoredStrikeCohortUint(request["generation"], true)
		epoch, validEpoch := authoredStrikeCohortUint(request["epoch"], true)
		currentEpoch, current := authoredStrikeCohortUint(snapshot["sceneEpoch"], true)
		if !valid || generation >= 0x7fffffff || !validEpoch || !current || epoch != currentEpoch ||
			request["issued"] != true || snapshot["scene"] != "ruins" ||
			snapshot["phase"] != "boss" || snapshot["completed"] == true {
			return nil
		}
		if len(activity.storyPending) != 0 || snapshot["interrupted"] == true {
			return fmt.Errorf("%w: Nexus recovery waits for current delivery", errStoryStreamPending)
		}
		session := activity.sockets[0]
		if session == nil || session.closed.Load() {
			return errStoryStreamPending
		}
		session.mu.Lock()
		core, wire := session.selectedCore, session.restorationWire()
		if core == nil || !session.selectedCoreOwned || core.Role != SelectedAccountPrimaryStream ||
			core.Catalog != "nexus" || core.Selection != activity.selection {
			session.mu.Unlock()
			return nil
		}
		if wire.current == nil || wire.current.Index < 0 {
			session.mu.Unlock()
			return errStoryStreamPending
		}
		if wire.current.Index != nexusRuinsScene {
			session.mu.Unlock()
			return nil
		}
		ready := core.Published && !core.PeerWithdrawn &&
			core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire)
		if !ready {
			session.mu.Unlock()
			return fmt.Errorf("%w: Nexus recovery waits for admitted player", errStoryStreamPending)
		}
		key := StorySensorKey{nexusRegistry, 2, 41}
		demand, owned := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
		if !owned || !demand.Enabled || demand.Generation == nil || *demand.Generation != generation {
			session.mu.Unlock()
			return nil
		}
		session.mu.Unlock()
		commands, err := nexusEffects(command, snapshot)
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, id, commands)
	}
	return adapter
}

// Legacy retirement receipts remain replayable; new retirement proof is
// collected by the opted-in shared passive ingress. This helper only ACKs.
func (activity *activityInstance) qualifyNexusRecoveryFeedback(ctx context.Context, session *Session, request SelectedAccountRequest, before map[string]any) error {
	if request.Kind != SAKind06 || session == nil || activity.sockets[0] != session {
		return nil
	}
	state := activity.game.Snapshot().State
	pending, _ := state["sekrionRecovery"].(map[string]any)
	if state["scene"] != "ruins" || state["phase"] != "boss" || state["completed"] == true {
		return nil
	}
	actors, _ := state["actors"].(map[string]any)
	current, _ := actors["sekrion"].(map[string]any)
	previousActors, _ := before["actors"].(map[string]any)
	previous, _ := previousActors["sekrion"].(map[string]any)
	generation, valid := authoredStrikeCohortUint(current["generation"], true)
	if !valid || generation == 0 || current["generation"] != current["authorityGeneration"] ||
		previous["sequence"] == current["sequence"] {
		return nil
	}
	update, err := DecodeStorySense(request.Body)
	if err != nil {
		return nil
	}
	key := StorySensorKey{nexusRegistry, 2, 41}
	for _, record := range update.Records {
		if record.Sensor != key || current["sequence"] != float64(record.Sequence) {
			continue
		}
		session.mu.Lock()
		core, wire := session.selectedCore, session.restorationWire()
		ready := core != nil && session.selectedCoreOwned && core.Role == SelectedAccountPrimaryStream &&
			core.Catalog == "nexus" && core.Selection == activity.selection && core.Published && !core.PeerWithdrawn &&
			wire.current != nil && wire.current.Index == nexusRuinsScene && core.Load.Epoch == wire.sensorEpoch &&
			missionAdmittedPlayerReady(core, wire)
		if ready {
			published, _ := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
			sense := core.Senses[key]
			ready = sense.Sequence == record.Sequence && sense.LoadEpoch == wire.sensorEpoch && published.Enabled &&
				published.Generation != nil && *published.Generation == generation
		}
		session.mu.Unlock()
		if !ready {
			return nil
		}
		emit := func(kind string) error {
			return activity.game.Dispatch(ctx, game.Event{
				ID:   fmt.Sprintf("nexus/%s/%v/%v/%d/%d", kind, state["sceneEpoch"], state["observationEpoch"], generation, record.Sequence),
				Type: "strike.sekrion." + kind, Data: map[string]any{
					"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					"generation": generation, "sequence": record.Sequence,
				},
			})
		}
		if pending["issued"] == true && pending["epoch"] == state["sceneEpoch"] && current["generation"] != pending["generation"] {
			if err := emit("recovery.acknowledged"); err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}
