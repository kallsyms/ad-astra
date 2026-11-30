package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Only the final incarnation is required. Intro Omnigul and the optional fixed
// pursuit actors keep their own existing allocation and retirement policy.
func willOfCrotaRecoveryAdapter(adapter *activityAdapter) *activityAdapter {
	input := adapter.Input
	adapter.Input = func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		before := activity.game.Snapshot().State
		inputErr := input(ctx, activity, session, request)
		// An unrelated failed drain cannot erase an already committed getter.
		if err := activity.qualifyWillFinalFeedback(ctx, session, request, before); err != nil {
			return err
		}
		return inputErr
	}
	project := adapter.Project
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, snapshot map[string]any) error {
		if command.Type != "encounter.activate" || command.Objective != "recover-final" {
			return project(ctx, activity, command, snapshot)
		}
		id := command.Type + "/" + command.Objective + "/" + command.ID
		if activity.storyApplied[id] {
			return nil
		}
		if activity.storyPending[id] != nil {
			return activity.projectStoryCommands(ctx, id, nil)
		}
		pending, _ := snapshot["finalRecovery"].(map[string]any)
		generation, valid := authoredStrikeCohortUint(pending["generation"], true)
		if !valid || generation >= 0x7fffffff || pending["issued"] != true || pending["epoch"] != snapshot["sceneEpoch"] ||
			snapshot["scene"] != "jovian" || snapshot["phase"] != "omnigul" || snapshot["completed"] == true {
			return nil
		}
		if len(activity.storyPending) != 0 || snapshot["interrupted"] == true {
			return errStoryStreamPending
		}
		session := activity.sockets[0]
		if session == nil || session.closed.Load() {
			return errStoryStreamPending
		}
		session.mu.Lock()
		core, wire := session.selectedCore, session.restorationWire()
		if core == nil || !session.selectedCoreOwned || core.Role != SelectedAccountPrimaryStream ||
			core.Catalog != "will-of-crota" || core.Selection != activity.selection {
			session.mu.Unlock()
			return nil
		}
		if wire.current == nil || wire.current.Index < 0 {
			session.mu.Unlock()
			return errStoryStreamPending
		}
		if wire.current.Index != 80 {
			session.mu.Unlock()
			return nil
		}
		if core.Load.Epoch != wire.sensorEpoch || !missionAdmittedPlayerReady(core, wire) {
			session.mu.Unlock()
			return errStoryStreamPending
		}
		actor, found := activity.publishedStrikeCaptureAuthority(session, core, StorySensorKey{willJovian, 2, 108}).(ActorSensorState)
		if !found || !actor.Enabled || actor.Generation == nil || *actor.Generation != generation || !completeCohortActorCommands(actor) {
			session.mu.Unlock()
			return nil
		}
		session.mu.Unlock()
		actorCommand := willOmnigulActor(true, true)
		actorCommand.State = actor
		return activity.projectStoryCommands(ctx, id, []storySensorCommand{actorCommand})
	}
	return adapter
}

// Acknowledgement joins this accepted input to the successful selected writer.
// New retirement proof comes from shared passive ingress; old receipts still replay.
func (activity *activityInstance) qualifyWillFinalFeedback(ctx context.Context, session *Session, request SelectedAccountRequest, before map[string]any) error {
	if request.Kind != SAKind06 || session == nil || activity.sockets[0] != session {
		return nil
	}
	state := activity.game.Snapshot().State
	if state["scene"] != "jovian" || state["phase"] != "omnigul" || state["completed"] == true {
		return nil
	}
	actors, _ := state["actors"].(map[string]any)
	current, _ := actors["omnigul_final"].(map[string]any)
	oldActors, _ := before["actors"].(map[string]any)
	previous, _ := oldActors["omnigul_final"].(map[string]any)
	generation, valid := authoredStrikeCohortUint(current["generation"], true)
	if !valid || current["generation"] != current["authorityGeneration"] || previous["sequence"] == current["sequence"] {
		return nil
	}
	update, err := DecodeStorySense(request.Body)
	if err != nil {
		return nil
	}
	key := StorySensorKey{willJovian, 2, 108}
	for _, record := range update.Records {
		if record.Sensor != key || current["sequence"] != float64(record.Sequence) {
			continue
		}
		session.mu.Lock()
		core, wire := session.selectedCore, session.restorationWire()
		ready := core != nil && session.selectedCoreOwned && core.Role == SelectedAccountPrimaryStream &&
			core.Catalog == "will-of-crota" && core.Selection == activity.selection && wire.current != nil && wire.current.Index == 80 &&
			core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire)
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
				ID:   fmt.Sprintf("will-final/%s/%v/%v/%d/%d", kind, state["sceneEpoch"], state["observationEpoch"], generation, record.Sequence),
				Type: "strike.will-final." + kind, Data: map[string]any{
					"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					"generation": generation, "sequence": record.Sequence,
				},
			})
		}
		pending, _ := state["finalRecovery"].(map[string]any)
		if pending["issued"] == true && pending["epoch"] == state["sceneEpoch"] && current["generation"] != pending["generation"] {
			if err := emit("recovery.acknowledged"); err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}
