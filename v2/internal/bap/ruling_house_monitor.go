package bap

import (
	"context"
	"fmt"
	"maps"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var rulingHouseExitMonitor = StorySensorKey{rulingHouseMission, 28, 48}

func rulingHouseMonitorRevision(snapshot map[string]any) (int32, bool) {
	revision, ok := snapshot["rulingMonitorRevision"].(float64)
	return int32(revision), ok && revision >= 1 && revision <= math.MaxInt32 && math.Trunc(revision) == revision
}

func rulingHouseMonitorCommands(snapshot map[string]any) []storySensorCommand {
	revision, valid := rulingHouseMonitorRevision(snapshot)
	if !valid || snapshot["scene"] != "refinery" || snapshot["servitorBCleared"] != true {
		return nil
	}
	return []storySensorCommand{{Role: 1, Registry: rulingHouseMission, Name: "pm_m7_o3a", Family: 28,
		State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}}}
}

// F28:48 config80cc0a1a binds the exit F58:53 polygon, overlapping the
// narrative cue's smaller native F58:81. Positive occupancy after the earned
// Servitor clear is an inferred producer, not an exact native-volume crossing
// or a recovered playback clock. Native pending/elapsed seek remains in force.
func rulingHouseMonitorInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		ordinaryErr := ordinary(ctx, activity, session, request)
		if request.Kind != SAKind06 || activity.game == nil || session == nil || session.closed.Load() {
			return ordinaryErr
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			return ordinaryErr
		}
		if event := activity.rulingHouseExitEvent(session, update); event != nil {
			if err := activity.game.Dispatch(ctx, *event); err != nil {
				return err
			}
			if ordinaryErr != nil {
				return ordinaryErr
			}
			return activity.drain(ctx)
		}
		return ordinaryErr
	}
}

func (activity *activityInstance) rulingHouseExitEvent(session *Session, update StorySenseUpdate) *game.Event {
	snapshot := activity.game.Snapshot().State
	revision, valid := rulingHouseMonitorRevision(snapshot)
	if !valid || snapshot["scene"] != "refinery" || snapshot["servitorBCleared"] != true ||
		snapshot["interrupted"] == true || snapshot["completed"] == true || activity.selection != rulingHouseSelection {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || !session.selectedCoreOwned || session.restorationSocket != 1 || activity.sockets[0] != session ||
		session.activity != activity || core.Catalog != "ruling-house" || core.Selection != rulingHouseSelection ||
		core.Role != SelectedAccountPrimaryStream || !missionAdmittedPlayerReady(core, wire) || wire.current.Index != 152 {
		return nil
	}
	for _, record := range update.Records {
		if record.Sensor != rulingHouseExitMonitor || record.Sequence == 0 || record.LoadEpoch != wire.sensorEpoch || record.LoadEpoch != core.Load.Epoch {
			continue
		}
		retained, accepted := core.Senses[record.Sensor]
		demand, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(PlayerMonitorState)
		observed, present := playerMonitorSense(record)
		if !accepted || retained.Sequence != record.Sequence || retained.LoadEpoch != record.LoadEpoch ||
			!maps.Equal(retained.NativeFields, record.NativeFields) || !published || demand.Filter != nullSensorReference() ||
			demand.Unknown08 != revision || !present || observed.Unknown08 != revision || observed.MatchedCount <= 0 || !observed.AnyMatched {
			continue
		}
		return &game.Event{ID: fmt.Sprintf("ruling/exit/%v/%v/%d/%d/%d/%d", snapshot["sceneEpoch"], snapshot["observationEpoch"],
			session.resourceJoinGeneration, record.LoadEpoch, revision, record.Sequence), Type: "ruling-house.monitor",
			Data: map[string]any{"scene": "refinery", "epoch": snapshot["sceneEpoch"], "observationEpoch": snapshot["observationEpoch"],
				"name": "refinery-exit", "revision": revision, "sequence": record.Sequence, "count": observed.MatchedCount}}
	}
	return nil
}
