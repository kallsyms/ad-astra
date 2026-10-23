package bap

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const dreadPatrolScoutName = "plant0sight_breach_phase.patrol_sighting0.pm_bubble"
const dreadPatrolHuntMusicMonitorName = "taken_hunt_shroud._blight_group[0].pm_blight_group_trigger"

var dreadPatrolHuntMusicMonitorKey = StorySensorKey{dreadPatrolHunt, 28, 40}

func dreadPatrolHuntMusicMonitor(revision int32) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: dreadPatrolHunt, Name: dreadPatrolHuntMusicMonitorName, Family: 28,
		State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}}
}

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
		event := activity.dreadPatrolMonitorEvent(session, update)
		if event == nil {
			return nil
		}
		if err := activity.game.Dispatch(ctx, *event); err != nil {
			return err
		}
		return activity.drain(ctx)
	}
}

// The ordinary adapter deliberately has no binding for these F28 producers. A matching
// current challenge after settled publication, owned player Started and actual
// positive occupancy can begin a qualified occupancy interval. Empty AllMatched
// observations and earlier resource joins do not establish occupancy.
func (activity *activityInstance) dreadPatrolMonitorEvent(session *Session, update StorySenseUpdate) *game.Event {
	if activity.game == nil || session == nil || session.closed.Load() {
		return nil
	}
	state := activity.game.Snapshot().State
	value, ok := state["scoutRevision"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) ||
		state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	key, scene, name, kind, current := StorySensorKey{dreadPatrolMission, 28, 47}, "hull", "scout", "dread-patrol.scout", int32(8)
	if state["scene"] == "trench" && state["phase"] == "hunt" && state["musicHuntCombatEarned"] != true {
		key, scene, name, kind, current = dreadPatrolHuntMusicMonitorKey, "trench", "hunt-arena", "dread-patrol.hunt-arena", 128
	} else if state["scene"] != "hull" || state["phase"] != "scout" {
		return nil
	}
	revision := int32(value)
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 &&
		activity.sockets[0] == session && session.activity == activity &&
		core.Role == SelectedAccountPrimaryStream && core.Catalog == "dread-patrol" &&
		core.Selection == dreadPatrolSelection && activity.selection == dreadPatrolSelection &&
		missionAdmittedPlayerReady(core, wire) && wire.current.Index == current
	var event *game.Event
	if valid {
		for _, record := range update.Records {
			if record.Sensor != key || record.Sequence == 0 ||
				record.LoadEpoch != wire.sensorEpoch || record.LoadEpoch != core.Load.Epoch {
				continue
			}
			retained, accepted := core.Senses[record.Sensor]
			demand, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(PlayerMonitorState)
			observed, present := playerMonitorSense(record)
			if !accepted || retained.Sequence != record.Sequence || retained.LoadEpoch != record.LoadEpoch ||
				!maps.Equal(retained.NativeFields, record.NativeFields) || !published || demand.Filter != nullSensorReference() || demand.Unknown08 != revision || !present ||
				observed.Unknown08 != revision || observed.MatchedCount < 0 || observed.AnyMatched != (observed.MatchedCount > 0) {
				continue
			}
			// Only the accepted final retained observation in this batch is
			// usable. A transient earlier positive cannot start the deadline.
			event = &game.Event{
				ID: fmt.Sprintf("dread-patrol/scout/%v/%v/%d/%d/%d/%d", state["sceneEpoch"], state["observationEpoch"],
					session.resourceJoinGeneration, record.LoadEpoch, revision, record.Sequence),
				Type: kind, Data: map[string]any{"name": name, "scene": scene,
					"epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					"revision": revision, "sequence": record.Sequence, "count": observed.MatchedCount,
					"atUnixMilli": time.Now().UnixMilli()},
			}
		}
	}
	session.mu.Unlock()
	return event
}
