package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const dreadPatrolScoutName = "plant0sight_breach_phase.patrol_sighting0.pm_bubble"

func dreadPatrolScoutMonitor(revision int32) storySensorCommand {
	// Null Filter selects actual participants intersecting the source volume.
	// Unknown08 is an echoed challenge, not a claimed retail scheduling role.
	return storySensorCommand{Role: 1, Registry: dreadPatrolMission, Name: dreadPatrolScoutName, Family: 28,
		State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}}
}

func dreadPatrolScoutInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		if err := ordinary(ctx, activity, session, request); err != nil {
			return err
		}
		if request.Kind != SAKind06 || activity.game == nil || session == nil || session.closed.Load() {
			return nil
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			return nil
		}
		return activity.dreadPatrolScoutSense(ctx, session, update)
	}
}

// The ordinary adapter deliberately has no F28 scout binding. Only a matching
// current challenge after settled publication, owned player Started and actual
// positive occupancy can begin its continuous deadline. Empty AllMatched
// observations and earlier resource joins do not establish occupancy.
func (activity *activityInstance) dreadPatrolScoutSense(ctx context.Context, session *Session, update StorySenseUpdate) error {
	if activity.game == nil || session == nil || session.closed.Load() || len(activity.storyPending) != 0 {
		return nil
	}
	state := activity.game.Snapshot().State
	value, ok := state["scoutRevision"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) ||
		state["scene"] != "hull" || state["phase"] != "scout" ||
		state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	revision := int32(value)
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 &&
		activity.sockets[0] == session && session.activity == activity &&
		core.Role == SelectedAccountPrimaryStream && core.Catalog == "dread-patrol" &&
		core.Selection == dreadPatrolSelection && core.Published && core.ClientSceneInitialized &&
		!core.PeerWithdrawn && !core.MissionPublishing && core.PendingMissionSceneLoad == nil &&
		core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.active && wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == 8 &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Story != nil && core.Story.Ready && core.Story.Started
	if valid {
		player := core.Senses[core.primaryPlayerSensorKey()]
		valid = player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == 1 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	var events []game.Event
	if valid {
		for _, record := range update.Records {
			if record.Sensor != (StorySensorKey{dreadPatrolMission, 28, 47}) || record.Sequence == 0 {
				continue
			}
			demand, published := core.MissionAuthority[record.Sensor].(PlayerMonitorState)
			observed, present := playerMonitorSense(record)
			if !published || demand.Filter != nullSensorReference() || demand.Unknown08 != revision || !present ||
				observed.Unknown08 != revision || observed.MatchedCount < 0 || observed.AnyMatched != (observed.MatchedCount > 0) {
				continue
			}
			events = append(events, game.Event{
				ID: fmt.Sprintf("dread-patrol/scout/%v/%v/%d/%d/%d", state["sceneEpoch"], state["observationEpoch"],
					session.resourceJoinGeneration, revision, record.Sequence),
				Type: "dread-patrol.scout", Data: map[string]any{"name": "scout", "scene": "hull",
					"epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					"revision": revision, "sequence": record.Sequence, "count": observed.MatchedCount,
					"atUnixMilli": time.Now().UnixMilli()},
			})
		}
	}
	session.mu.Unlock()
	for _, event := range events {
		if err := activity.game.Dispatch(ctx, event); err != nil {
			return err
		}
	}
	return activity.drain(ctx)
}
