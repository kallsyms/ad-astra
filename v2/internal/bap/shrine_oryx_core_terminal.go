package bap

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A bounded reconstructed correlation, not a decoded retail timer. The bare
// incident has no object identifier and cannot qualify an arbitrarily later loss.
const shrineOryxCoreTerminalFreshness = 5 * time.Second

// Copied cores and persisted policy state cannot adopt this transient proof.
// A newly committed, qualified incident must create it in the current producer.
type shrineOryxCoreTerminalProof struct {
	scope  shrineOryxCoreObservationScope
	epoch  uint32
	serial string
}

func shrineOryxCoreTerminalInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	resolve := sync.OnceValues(shrineOryxSpec().resolve)
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		scenes, err := resolve()
		if err != nil {
			return err
		}
		if request.Kind == SAIncident {
			// Record this producer occurrence before an ordinary pending write
			// can fail. A rejected serial cannot gain eligibility after retry.
			if err := activity.shrineOryxCoreTerminalInput(ctx, session, request, scenes[72]); err != nil {
				return err
			}
			return ordinary(ctx, activity, session, request)
		}
		if err := ordinary(ctx, activity, session, request); err != nil {
			return err
		}
		if request.Kind != SAKind06 {
			return nil
		}
		return activity.shrineOryxCoreTerminalInput(ctx, session, request, scenes[72])
	}
}

func (activity *activityInstance) shrineOryxCoreTerminalInput(ctx context.Context, session *Session, request SelectedAccountRequest, scene resolvedStrikeScene) error {
	if activity.game == nil || session == nil || session.closed.Load() || activity.selection != shrineOryxSelection {
		return nil
	}
	snapshot := activity.game.Snapshot()
	state := snapshot.State
	runtimeOwned := activity.id != "" && activity.owner != "" && snapshot.ID == activity.id && snapshot.Owner == activity.owner &&
		snapshot.Activity == activity.kind && snapshot.ActivityHash == activity.selection.ActivityHash
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	ready := core != nil && core.Story != nil && core.Story.Ready && core.Story.Started
	admission := activity.authoredStrikeActorCohortAdmission(session, core, scene, ready, runtimeOwned, state)
	admitted := admission.admitted && core.Catalog == "shrine-oryx"
	eligible := admitted && admission.eligible && admission.ready && state["phase"] == "destroy-shrine" && state["sardokDefeated"] == true &&
		core.ClientSceneInitialized && shrineOryxCorePublicationSettled(activity, core) && wire.active &&
		wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == 72 && wire.pendingScene == nil &&
		(!wire.handoff || wire.purgeReceived)
	var demand ObjectInitialState
	var generation int32
	var source shrineOryxCoreObservationScope
	if eligible {
		player := core.Senses[core.primaryPlayerSensorKey()]
		binding, bound := scene.bindings[shrineOryxCoreKey]
		var declared bool
		demand, declared = core.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
		requests := 0
		for _, argument := range demand.Arguments {
			if argument.ReportBoundEntity {
				requests++
			}
		}
		eligible = bound && binding.ID == "core" && binding.key == shrineOryxCoreKey && binding.sourceRole() == 1 && binding.Family == 4 &&
			declared && demand.Enabled && demand.Generation > 0 && requests == 1 &&
			player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == 9 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
		if eligible {
			generation = demand.Generation
			var scoped bool
			source, scoped = activity.shrineOryxCoreObservationScope(session, scene, snapshot)
			eligible = scoped
		}
	}
	var terminalProof *shrineOryxCoreTerminalProof
	if core != nil {
		terminalProof = getActivityExtension[shrineOryxCoreTerminalProof](&core.extensions)
	}
	proofValid := eligible && terminalProof != nil &&
		terminalProof.scope == source && terminalProof.epoch == admission.epoch
	if pending, present := state["pendingCoreTerminal"].(map[string]any); proofValid {
		proofValid = present && pending["serial"] == terminalProof.serial
	}
	if admitted && !proofValid {
		clearActivityExtension[shrineOryxCoreTerminalProof](&core.extensions)
	}
	character, join := admission.character, fmt.Sprintf("%016x", session.resourceJoinGeneration)
	session.mu.Unlock()
	if !admitted {
		return nil
	}
	event := func(kind, id string, data map[string]any) error {
		if data == nil {
			data = map[string]any{}
		}
		data["scene"], data["epoch"], data["observationEpoch"] = "shrine", state["sceneEpoch"], state["observationEpoch"]
		data["resourceJoin"], data["atUnixMilli"] = join, time.Now().UnixMilli()
		return activity.game.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data})
	}
	if request.Kind == SAIncident {
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			return nil
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || report.Context.Header.Subject.Key != character || report.Context.Header.Subject.Kind != 1 || report.Context.Header.Serial == 0 {
			return nil
		}
		// Reuse only the decoded class predicate. Shrine-specific source,
		// admission, phase and core-lifetime qualification remain above/below.
		qualified := theDreadnaughtBareObjectTerminal(incident, report)
		if !qualified && state["pendingCoreTerminal"] == nil {
			return nil
		}
		serial := fmt.Sprintf("%08x", report.Context.Header.Serial)
		if err := event("shrine-oryx.core-terminal", fmt.Sprintf("shrine/core-terminal/%016x/%s", character, serial), map[string]any{
			"serial": serial, "qualified": qualified && eligible, "generation": generation,
			"expiresAtUnixMilli": time.Now().Add(shrineOryxCoreTerminalFreshness).UnixMilli(),
		}); err != nil {
			return err
		}
		after := activity.game.Snapshot()
		pending, _ := after.State["pendingCoreTerminal"].(map[string]any)
		session.mu.Lock()
		if after.Revision > snapshot.Revision && pending["serial"] == serial && qualified && eligible && session.selectedCore == core {
			setActivityExtension(&core.extensions, &shrineOryxCoreTerminalProof{scope: source, epoch: admission.epoch, serial: serial})
		} else if after.Revision > snapshot.Revision {
			clearActivityExtension[shrineOryxCoreTerminalProof](&core.extensions)
		}
		session.mu.Unlock()
		return nil
	}
	if !eligible {
		return nil
	}
	update, err := DecodeStorySense(request.Body)
	if err != nil {
		return nil
	}
	var record StorySenseRecord
	count := 0
	for _, candidate := range update.Records {
		if candidate.Sensor == shrineOryxCoreKey {
			record, count = candidate, count+1
		}
	}
	if count == 0 {
		return nil
	}
	invalidate := func() error {
		session.mu.Lock()
		if session.selectedCore == core {
			clearActivityExtension[shrineOryxCoreTerminalProof](&core.extensions)
		}
		session.mu.Unlock()
		return event("shrine-oryx.core-terminal.invalidated", fmt.Sprintf("shrine/core-invalidation/%d/%s/%d", snapshot.Revision, join, record.Sequence), nil)
	}
	if count != 1 || record.Sequence == 0 || !proofValid {
		if state["pendingCoreTerminal"] != nil {
			return invalidate()
		}
		return nil
	}
	object, valid := record.ObjectState()
	parent, getter := authoredStrikeAttachmentParent(record, demand)
	if !valid || object.Generation != generation || !getter {
		return invalidate()
	}
	removed := !object.HasLiveEntity && getter && !parent.HasParent && parent.ParentCharacterKey == 0 &&
		record.Counter == 0 && record.Words == [2]uint32{1, 0}
	id := fmt.Sprintf("shrine/core-observation/%v/%v/%s/%d/%d", state["sceneEpoch"], state["observationEpoch"], join, generation, record.Sequence)
	if err := event("shrine-oryx.core-observation", id, map[string]any{
		"name": "core", "generation": generation, "sequence": record.Sequence, "removed": removed,
	}); err != nil {
		return err
	}
	return activity.drain(ctx)
}
