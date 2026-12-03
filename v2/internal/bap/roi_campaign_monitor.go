package bap

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Native player monitors echo the published challenge word. A mission-local
// ingress requires that echo, current scene/player admission and actual matched
// occupancy before allowing one of the chapter's declared monitor conditions.
func (chapter roiCampaignChapter) monitorInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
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
		return chapter.monitorSense(ctx, activity, session, update)
	}
}

func (chapter roiCampaignChapter) monitorSense(ctx context.Context, activity *activityInstance, session *Session, update StorySenseUpdate) error {
	if activity.game == nil || session == nil || session.closed.Load() || len(activity.storyPending) != 0 {
		return nil
	}
	state := activity.game.Snapshot().State
	stage, err := chapter.stage(state)
	if err != nil || state["completed"] == true || state["interrupted"] == true {
		return nil
	}
	index, admitted := roiCampaignSceneIndex(state)
	revision, ok := state["interactionRevision"].(float64)
	if !admitted || stage.Map*8 != index || !ok || revision < 1 || revision > 2147483647 || revision != float64(int32(revision)) {
		return nil
	}
	scene, err := destinationPackageScene(chapter.Catalog, index)
	if err != nil {
		return err
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 &&
		activity.sockets[0] == session && core.Role == SelectedAccountPrimaryStream && core.Catalog == chapter.Catalog &&
		core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn && !core.MissionPublishing &&
		core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.active && wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == index &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) && core.Story != nil && core.Story.Started
	if valid {
		player := core.Senses[core.primaryPlayerSensorKey()]
		valid = player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	var events []game.Event
	if valid {
		at := time.Now().UnixMilli()
		for _, witness := range stage.Witnesses {
			if witness.Type != "monitor" || witness.Family != 28 {
				continue
			}
			definition, err := scene.sensorNamed(strconv.FormatUint(uint64(witness.Registry), 16), witness.Name, 28)
			if err != nil {
				session.mu.Unlock()
				return err
			}
			key := StorySensorKey{Key: witness.Registry, Variant: 28, Index: definition.Index}
			for _, record := range update.Records {
				if record.Sensor != key || record.Sequence == 0 || core.Senses[key].Sequence != record.Sequence {
					continue
				}
				demand, published := core.MissionAuthority[key].(PlayerMonitorState)
				observed, present := playerMonitorSense(record)
				if !published || demand.Filter != nullSensorReference() || demand.Unknown08 != int32(revision) || !present ||
					observed.Unknown08 != int32(revision) || observed.MatchedCount <= 0 || !observed.AnyMatched {
					continue
				}
				sequence, current := core.authoredTravelSenseSequence(record)
				if !current {
					continue
				}
				if sequence == 0 {
					sequence = uint64(record.Sequence)
				}
				events = append(events, game.Event{ID: fmt.Sprintf("roi/monitor/%v/%v/%d/%d/%s/%d", state["sceneEpoch"],
					state["observationEpoch"], session.resourceJoinGeneration, int32(revision), witness.ID, sequence),
					Type: "roi.monitor", Data: map[string]any{"trusted": true, "name": witness.ID, "scene": state["scene"],
						"epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": sequence,
						"revision": int32(revision), "count": observed.MatchedCount, "atUnixMilli": at}})
			}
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
