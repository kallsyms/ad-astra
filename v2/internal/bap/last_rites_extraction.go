package bap

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The echo is a mission-local publication challenge; its retail meaning stays
// unnamed. A generic positive F28 report cannot complete this mission.
func lastRitesInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		ordinaryErr := ordinary(ctx, activity, session, request)
		if request.Kind != SAKind06 || activity.game == nil || session == nil || session.closed.Load() {
			return ordinaryErr
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			return ordinaryErr
		}
		return errors.Join(ordinaryErr, activity.lastRitesExtractionSense(ctx, session, update, ordinaryErr == nil))
	}
}

// Caller holds Session.mu. Source ownership is separate from Playing/Started
// eligibility, so a rejected owned occurrence cannot become valid on replay.
func (activity *activityInstance) lastRitesSource(session *Session, state map[string]any) (bool, bool) {
	core, wire := session.selectedCore, session.restorationWire()
	snapshot := activity.game.Snapshot()
	admitted := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 &&
		session.activity == activity && activity.sockets[0] == session &&
		activity.id != "" && activity.owner != "" && snapshot.ID == activity.id && snapshot.Owner == activity.owner &&
		activity.kind == "last-rites" && snapshot.Activity == activity.kind && snapshot.ActivityHash == lastRitesSelection.ActivityHash &&
		activity.selection == lastRitesSelection && core.Selection == lastRitesSelection &&
		core.Catalog == "last-rites" && core.Role == SelectedAccountPrimaryStream &&
		session.resourceJoin != nil && core.Join.Identity.AccountKey != 0 && core.Join.Identity.CharacterKey != 0 &&
		core.Join.Identity.AccountKey == session.resourceJoin.Identity.AccountKey &&
		core.Join.Identity.CharacterKey == session.resourceJoin.Identity.CharacterKey &&
		core.PlayerCharacterKey == core.Join.Identity.CharacterKey
	if admitted {
		player, owned := core.MissionAuthority[core.primaryPlayerSensorKey()].(missionPlayerState)
		admitted = owned && player.CharacterKey == core.Join.Identity.CharacterKey
	}
	eligible := admitted && !activity.retired && len(activity.storyPending) == 0 &&
		state["scene"] == "lens" && state["completed"] != true && state["interrupted"] != true &&
		core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn && !core.MissionPublishing &&
		core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.active && wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == 32 &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Story != nil && core.Story.Ready && core.Story.Started
	if eligible {
		player := core.Senses[core.primaryPlayerSensorKey()]
		life, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		eligible = playing && life.Phase == ActivityLifetimePlaying && life.MapBubble == 4 &&
			player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == 4 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	return admitted, eligible
}

func (activity *activityInstance) lastRitesExtractionSense(ctx context.Context, session *Session, update StorySenseUpdate, delivered bool) error {
	state := activity.game.Snapshot().State
	session.mu.Lock()
	admitted, eligible := activity.lastRitesSource(session, state)
	core := session.selectedCore
	eligible = eligible && delivered
	var events []game.Event
	if eligible && state["phase"] == "survive" && state["coffinScanned"] == true && state["survivalDeadline"] == nil {
		events = append(events, game.Event{
			ID:   fmt.Sprintf("last-rites/clock/%v/%v/%d", state["sceneEpoch"], state["observationEpoch"], session.resourceJoinGeneration),
			Type: "last-rites.clock", Data: map[string]any{"scene": "lens", "epoch": state["sceneEpoch"],
				"observationEpoch": state["observationEpoch"], "atUnixMilli": time.Now().UnixMilli()},
		})
	}
	monitor := StorySensorKey{lastRitesMission, 28, 46}
	occurrences := 0
	for _, record := range update.Records {
		if record.Sensor == monitor {
			occurrences++
		}
	}
	if admitted && occurrences == 1 {
		for _, record := range update.Records {
			wire := session.restorationWire()
			demand, published := core.MissionAuthority[monitor].(PlayerMonitorState)
			if record.Sensor != monitor || record.Sequence == 0 || !published || wire.current == nil || wire.current.Index != 32 ||
				delivered && !reflect.DeepEqual(core.Senses[monitor], record) {
				continue
			}
			observed, present := playerMonitorSense(record)
			if !present || observed.MatchedCount < 0 || observed.AnyMatched != (observed.MatchedCount > 0) {
				continue
			}
			revision, err := lastRitesRevision(state, "extractionRevision")
			qualified := eligible && state["phase"] == "extract" && state["coffinScanned"] == true &&
				state["survivalElapsed"] == true && err == nil && published && demand.Filter == nullSensorReference() &&
				demand.Unknown08 == revision && observed.Unknown08 == revision
			events = append(events, game.Event{
				// Identity includes the native echo and join, not readiness or
				// the later eligibility decision. Rejected occurrences are seen.
				ID:   fmt.Sprintf("last-rites/extraction/%d/%d/%d", session.resourceJoinGeneration, observed.Unknown08, record.Sequence),
				Type: "last-rites.extraction", Data: map[string]any{"scene": "lens", "epoch": state["sceneEpoch"],
					"observationEpoch": state["observationEpoch"], "eligible": qualified, "revision": observed.Unknown08,
					"sequence": record.Sequence, "count": observed.MatchedCount},
			})
		}
	}
	session.mu.Unlock()
	for _, event := range events {
		if err := activity.game.Dispatch(ctx, event); err != nil {
			return err
		}
	}
	if delivered {
		return activity.drain(ctx)
	}
	// A failed ordinary write may already have updated sensed memory. Consume
	// this exact owned occurrence as rejected without retrying that write here.
	return nil
}

func lastRitesSchedule(ctx context.Context, activity *activityInstance) {
	if activity.game == nil || activity.kind != "last-rites" {
		return
	}
	state := activity.game.Snapshot().State
	rearm := func(next context.Context) { lastRitesSchedule(next, activity) }
	at, valid := state["survivalDeadline"].(float64)
	if state["scene"] != "lens" || state["phase"] != "survive" || state["interrupted"] == true ||
		state["completed"] == true || !valid || at <= 0 || at != float64(int64(at)) {
		activity.scheduleMissionDeadline(ctx, nil, rearm)
		return
	}
	deadline := int64(at)
	activity.scheduleMissionDeadline(ctx, &missionDeadline{At: deadline, RequiredStreams: []int{0},
		Event: game.Event{ID: fmt.Sprintf("last-rites/survival/%v/%v/%v/%d", state["sceneEpoch"], state["observationEpoch"], state["survivalRevision"], deadline),
			Type: "last-rites.survival.elapsed", Data: map[string]any{"scene": "lens", "epoch": state["sceneEpoch"],
				"observationEpoch": state["observationEpoch"], "revision": state["survivalRevision"]}},
	}, rearm)
}
