package bap

import (
	"context"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Core restoration normally retains the native lifetime. A current bound-dead
// getter can instead require replacement after observation invalidation removed
// the live witness. That replacement never supplies destruction credit.
func theDreadnaughtCoreRecoveryProjector(ordinary func(context.Context, *activityInstance, game.Command, map[string]any) error) func(context.Context, *activityInstance, game.Command, map[string]any) error {
	return func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		if command.Type != "encounter.activate" || command.Objective != "core-state" {
			return ordinary(ctx, activity, command, state)
		}
		id := command.Type + "/" + command.Objective + "/" + command.ID
		if activity.retiredMissionPublications[id] {
			return nil
		}
		// A failed whole write owns its original allocation and guards. Do not
		// decide a second replacement while retrying its immutable plan.
		if activity.storyApplied[id] || activity.storyPending[id] != nil {
			err := activity.projectStoryCommands(ctx, id, nil)
			if errors.Is(err, errStoryPublicationScope) {
				activity.retireMissionPublication(id, theDreadnaughtCoreRecoveryFamily)
				return nil
			}
			return err
		}
		if state["completed"] == true || state["scene"] != "cores" ||
			state["phase"] != "cores" && !(state["phase"] == "beacon" && theDreadnaughtAllCoresDead(state)) {
			// An unplanned request can outlive its source while Started is
			// held. Real scene admission retires it without publishing into
			// the next resident room or blocking subsequent mission effects.
			activity.retireMissionPublication(id, theDreadnaughtCoreRecoveryFamily)
			return nil
		}
		commands, err := theDreadnaughtEffects(command, state)
		if err != nil {
			return err
		}
		if err := activity.theDreadnaughtCoreRecoveryCommands(command, state, commands); err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, id, commands)
	}
}

func theDreadnaughtCoreRecoveryFamily(key StorySensorKey) bool {
	return key.Key == theDreadnaughtMission && (key.Variant == 4 || key.Variant == 22 || key.Variant == 63)
}

func (activity *activityInstance) theDreadnaughtCoreRecoveryCommands(command game.Command, state map[string]any, commands []storySensorCommand) error {
	requests, _ := state["coreRecoveryRequests"].(map[string]any)
	if len(requests) == 0 || state["completed"] == true || state["interrupted"] == true ||
		state["scene"] != "cores" || state["phase"] != "cores" {
		return nil
	}
	session := activity.sockets[0]
	if session == nil || session.closed.Load() {
		return errStoryStreamPending
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core != nil {
		ownsRequest := false
		for _, value := range requests {
			request, _ := value.(map[string]any)
			if theDreadnaughtCoreRecoverySource(request, core, session.resourceJoinGeneration) {
				ownsRequest = true
			}
		}
		if !ownsRequest {
			// Another participant owns this replacement. Ordinary core-state
			// intent still projects here, but this receiver's room/readiness
			// must not hold the source's shared outbox or restart its own life.
			return nil
		}
	}
	if core == nil || !session.selectedCoreOwned || session.restorationSocket != 1 || session.activity != activity ||
		core.Role != SelectedAccountPrimaryStream || core.Catalog != "the-dreadnaught" ||
		core.Selection != theDreadnaughtSelection || core.Selection != activity.selection ||
		!core.Published || core.PeerWithdrawn || !core.ClientSceneInitialized ||
		wire.current == nil || wire.current.Index != 72 || wire.current.Ordinal < 0 ||
		wire.pendingScene != nil || wire.handoff && !wire.purgeReceived {
		return errStoryStreamPending
	}
	objects, _ := state["objects"].(map[string]any)
	lives, _ := state["coreRecoveryLives"].(map[string]any)
	currentLives, _ := state["coreLive"].(map[string]any)
	ready := missionPresentationPlayerReady(session, core, wire)
	for index, name := range theDreadnaughtCoreNames {
		request, _ := requests[name].(map[string]any)
		object, _ := objects[name].(map[string]any)
		prior, _ := lives[name].(map[string]any)
		current, _ := currentLives[name].(map[string]any)
		generation, valid := authoredStrikeCohortUint(request["generation"], true)
		sequence, validSequence := authoredStrikeCohortUint(request["sequence"], true)
		if !theDreadnaughtCoreRecoverySource(request, core, session.resourceJoinGeneration) ||
			!valid || generation >= 0x7fffffff || !validSequence ||
			!theDreadnaughtCoreFlag(state, "coreScanned", name) || theDreadnaughtCoreFlag(state, "coreDead", name) ||
			request["scene"] != "cores" || request["epoch"] != state["sceneEpoch"] ||
			request["observationEpoch"] != state["observationEpoch"] ||
			prior["generation"] != float64(generation) ||
			current["generation"] == float64(generation) && current["observationEpoch"] == state["observationEpoch"] ||
			object["generation"] != float64(generation) || object["authorityGeneration"] != float64(generation) ||
			object["hasLiveEntity"] != false || object["boundDead"] != true {
			continue
		}
		// Normal Input gives this single effect the source event's stable
		// command ID. Bind to its original admitted getter, while allowing a
		// newer getter below to resume temporarily held delivery. An unrelated
		// core-state cannot adopt a later request, even after process restart.
		identity := authoredStrikeObjectSourceEventIdentity(name, generation, sequence, core.Join.Identity.CharacterKey)
		source := authoredStrikeObservationEventID(request["epoch"], request["observationEpoch"],
			session.resourceJoinGeneration, 72, "object", identity) + "/0"
		if command.ID != source {
			continue
		}
		key := StorySensorKey{theDreadnaughtMission, 4, 10 + index}
		demand, enabled := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
		if enabled && demand.Generation > int32(generation) {
			// The original replacement (or an owned reset) already allocated
			// a newer life. A retained request cannot replace that life again.
			continue
		}
		if !enabled || !demand.Enabled || demand.Generation != int32(generation) ||
			len(demand.Arguments) != 1 || !demand.Arguments[0].ReportBoundEntity {
			return errStoryStreamPending
		}
		record := core.Senses[key]
		if record.LoadEpoch != wire.sensorEpoch || record.Sequence < sequence ||
			object["sequence"] != float64(record.Sequence) {
			return errStoryStreamPending
		}
		kind, getter, accepted := authoredStrikeSenseData(record, demand)
		if !accepted || kind != "object" || getter["boundDead"] != true || getter["hasLiveEntity"] != false {
			return errStoryStreamPending
		}
		if !ready {
			return errStoryStreamPending
		}
		for i := range commands {
			command := &commands[i]
			if command.Role == 1 && command.Registry == theDreadnaughtMission && command.Family == 4 &&
				command.Name == fmt.Sprintf("phase_touchdown_disable_core.%s_shell", name) {
				command.State, command.Restart, command.ResumeAllocation = demand, true, false
				command.PublicationGuard = missionPresentationGuard{selection: activity.selection, seed: core.MissionSeed,
					scene: 72, occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch}
			}
		}
	}
	return nil
}

func theDreadnaughtCoreRecoverySource(request map[string]any, core *selectedAccountCore, join uint64) bool {
	return core != nil && core.Join.Identity.CharacterKey != 0 &&
		request["producerCharacter"] == fmt.Sprintf("%016x", core.Join.Identity.CharacterKey) &&
		request["resourceJoin"] == fmt.Sprintf("%016x", join)
}
