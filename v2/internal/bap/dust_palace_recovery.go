package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func dustPalaceRecoveryActor(id string) (dustPalaceFlayer, bool) {
	for _, actor := range dustPalaceFlayers {
		if actor.ID == id {
			return actor, true
		}
	}
	return dustPalaceFlayer{}, false
}

func dustPalaceFlayerRecoveryCommands(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	id := strings.TrimPrefix(command.Objective, "flayer-recover/")
	actor, found := dustPalaceRecoveryActor(id)
	if !found {
		return nil, fmt.Errorf("unknown required Dust Flayer %q", id)
	}
	deaths, _ := snapshot["deadFlayers"].(map[string]any)
	if snapshot["scene"] != "cortex" || snapshot["phase"] != "flayers" ||
		snapshot["completed"] == true || deaths[id] == true {
		return nil, nil
	}
	return []storySensorCommand{{Role: 1, Registry: dustPalaceCortex, Name: actor.Actor, Family: 2,
		State: ActorSensorState{Enabled: true}, Restart: true}}, nil
}

// Each Flayer has its own member/combatant identity. A qualified unavailable
// life is renewed independently; earned peers, living peers and F1 parents stay.
func dustPalaceRequiredFlayerAdapter(adapter *activityAdapter) *activityAdapter {
	input := adapter.Input
	adapter.Input = func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		before := activity.game.Snapshot().State
		inputErr := input(ctx, activity, session, request)
		if err := activity.qualifyDustFlayerRecovery(ctx, session, request, before); err != nil {
			return err
		}
		return inputErr
	}
	project := adapter.Project
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, snapshot map[string]any) error {
		if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "flayer-recover/") {
			return project(ctx, activity, command, snapshot)
		}
		publication := command.Type + "/" + command.Objective + "/" + command.ID
		if activity.storyApplied[publication] {
			return nil
		}
		if activity.storyPending[publication] != nil {
			return activity.projectStoryCommands(ctx, publication, nil)
		}
		id := strings.TrimPrefix(command.Objective, "flayer-recover/")
		actor, found := dustPalaceRecoveryActor(id)
		requests, _ := snapshot["flayerRecoveries"].(map[string]any)
		request, _ := requests[id].(map[string]any)
		generation, valid := authoredStrikeCohortUint(request["generation"], true)
		epoch, epochValid := authoredStrikeCohortUint(request["epoch"], true)
		currentEpoch, current := authoredStrikeCohortUint(snapshot["sceneEpoch"], true)
		deaths, _ := snapshot["deadFlayers"].(map[string]any)
		if !found || !valid || generation == 0 || generation >= 0x7fffffff || !epochValid || !current ||
			epoch != currentEpoch || request["issued"] != true || deaths[id] == true ||
			snapshot["scene"] != "cortex" || snapshot["phase"] != "flayers" || snapshot["completed"] == true {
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
			core.Catalog != "dust-palace" || core.Selection != activity.selection {
			session.mu.Unlock()
			return nil
		}
		// A temporarily unknown Current is a readiness wait, not departure.
		if wire.current == nil || wire.current.Index < 0 {
			session.mu.Unlock()
			return errStoryStreamPending
		}
		if wire.current.Index != 40 {
			session.mu.Unlock()
			return nil
		}
		ready := core.Published && !core.PeerWithdrawn && core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire)
		if !ready {
			session.mu.Unlock()
			return errStoryStreamPending
		}
		key, err := (storySensorCommand{Registry: dustPalaceCortex, Name: actor.Actor, Family: 2}).sensorKey("dust-palace")
		if err != nil {
			session.mu.Unlock()
			return err
		}
		published, owned := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
		if !owned || !published.Enabled || published.Generation == nil || *published.Generation != generation {
			session.mu.Unlock()
			return nil
		}
		session.mu.Unlock()
		commands, err := dustPalaceFlayerRecoveryCommands(command, snapshot)
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, publication, commands)
	}
	return adapter
}

func (activity *activityInstance) qualifyDustFlayerRecovery(ctx context.Context, session *Session, request SelectedAccountRequest, before map[string]any) error {
	if request.Kind != SAKind06 || session == nil || activity.sockets[0] != session {
		return nil
	}
	state := activity.game.Snapshot().State
	if state["scene"] != "cortex" || state["phase"] != "flayers" || state["completed"] == true {
		return nil
	}
	update, err := DecodeStorySense(request.Body)
	if err != nil {
		return nil
	}
	actors, _ := state["actors"].(map[string]any)
	previousActors, _ := before["actors"].(map[string]any)
	requests, _ := state["flayerRecoveries"].(map[string]any)
	for _, actor := range dustPalaceFlayers {
		current, _ := actors[actor.ID].(map[string]any)
		previous, _ := previousActors[actor.ID].(map[string]any)
		pending, _ := requests[actor.ID].(map[string]any)
		generation, valid := authoredStrikeCohortUint(current["generation"], true)
		if !valid || generation == 0 || current["generation"] != current["authorityGeneration"] || current["sequence"] == previous["sequence"] {
			continue
		}
		key, err := (storySensorCommand{Registry: dustPalaceCortex, Name: actor.Actor, Family: 2}).sensorKey("dust-palace")
		if err != nil {
			return err
		}
		for _, record := range update.Records {
			if record.Sensor != key || current["sequence"] != float64(record.Sequence) {
				continue
			}
			session.mu.Lock()
			core, wire := session.selectedCore, session.restorationWire()
			ready := core != nil && session.selectedCoreOwned && core.Role == SelectedAccountPrimaryStream &&
				core.Catalog == "dust-palace" && core.Selection == activity.selection && core.Published && !core.PeerWithdrawn &&
				wire.current != nil && wire.current.Index == 40 && core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire)
			if ready {
				published, _ := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
				sense := core.Senses[key]
				ready = sense.Sequence == record.Sequence && sense.LoadEpoch == wire.sensorEpoch && published.Enabled &&
					published.Generation != nil && *published.Generation == generation
			}
			session.mu.Unlock()
			if !ready {
				continue
			}
			emit := func(kind string) error {
				return activity.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("dust/%s/%s/%v/%v/%d/%d", actor.ID, kind,
					state["sceneEpoch"], state["observationEpoch"], generation, record.Sequence), Type: "strike.flayer." + kind,
					Data: map[string]any{"name": actor.ID, "scene": state["scene"], "epoch": state["sceneEpoch"],
						"observationEpoch": state["observationEpoch"], "generation": generation, "sequence": record.Sequence}})
			}
			if pending["issued"] == true && pending["epoch"] == state["sceneEpoch"] && pending["generation"] != current["generation"] {
				if err := emit("recovery-acknowledged"); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
