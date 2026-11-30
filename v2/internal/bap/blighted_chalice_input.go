package bap

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Replacements start after the entire admitted C06 has settled. Every getter
// in that packet describes the authority copied before record dispatch, so an
// old polyp death must finish before a same-packet Malok refresh rearms it.
func blightedChaliceAdapter(spec authoredStrikeSpec) *activityAdapter {
	adapter := spec.adapter()
	input := adapter.Input
	scenes := sync.OnceValues(spec.resolve)
	adapter.Input = func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		resolved, err := scenes()
		if err != nil {
			return err
		}
		batch, decodeErr := DecodeStorySense(request.Body)
		join, admitted := blightedChaliceRefreshBatchScope(activity, session, request, batch, decodeErr == nil, resolved)
		var before map[string]any
		if admitted {
			before = activity.game.Snapshot().State
		}
		if err := input(ctx, activity, session, request); err != nil {
			return err
		}
		if !admitted {
			return nil
		}
		currentJoin, current := blightedChaliceRefreshBatchScope(activity, session, request, batch, decodeErr == nil, resolved)
		state := activity.game.Snapshot().State
		if !current || currentJoin != join || state["sceneEpoch"] != before["sceneEpoch"] ||
			state["observationEpoch"] != before["observationEpoch"] || state["blightRefreshPending"] != true {
			return nil
		}
		digest := sha256.Sum256(request.Body)
		id := fmt.Sprintf("chalice/blights/batch/%v/%v/%d/%x", state["sceneEpoch"], state["observationEpoch"], join, digest)
		if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.chalice.sense-complete",
			Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
				"observationEpoch": state["observationEpoch"]}}); err != nil {
			return err
		}
		return activity.drain(ctx)
	}
	return adapter
}

func blightedChaliceRefreshBatchScope(activity *activityInstance, session *Session, request SelectedAccountRequest, batch StorySenseUpdate, decoded bool, scenes map[int32]resolvedStrikeScene) (uint64, bool) {
	if request.Kind != SAKind06 || !decoded || activity.game == nil || session == nil || session.closed.Load() ||
		session.restorationSocket != 1 || activity.sockets[0] != session {
		return 0, false
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || core.Role != SelectedAccountPrimaryStream || !core.ClientSceneInitialized ||
		wire.current == nil || wire.current.Ordinal < 0 || wire.pendingScene != nil || (wire.handoff && !wire.purgeReceived) {
		return 0, false
	}
	scene, found := scenes[wire.current.Index]
	if !found || scene.ID != "shrine" || !authoredStrikeSceneMatches(core, wire.current, scene) {
		return 0, false
	}
	for _, record := range batch.Records {
		binding, bound := scene.bindings[record.Sensor]
		demand, owned := core.MissionAuthority[record.Sensor]
		if !bound || !owned || binding.sourceRole() != 1 || (binding.Catalog != "" && binding.Catalog != core.Catalog) {
			continue
		}
		if actor, ok := demand.(ActorSensorState); ok {
			if generation, present := record.NativeFields[0]; present &&
				(actor.Generation == nil || generation != uint64(*actor.Generation)) {
				continue
			}
		}
		if _, _, accepted := authoredStrikeSenseData(record, demand); accepted {
			return session.resourceJoinGeneration, true
		}
	}
	return 0, false
}
