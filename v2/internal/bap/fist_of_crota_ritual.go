package bap

import (
	"context"
	"fmt"
	"maps"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var fistOfCrotaRitualMonitor = StorySensorKey{fistCrotaRefinery, 28, 19}

func fistOfCrotaRitualRevision(state map[string]any) (int32, error) {
	value, ok := state["sceneEpoch"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
		return 0, fmt.Errorf("invalid Fist ritual admission epoch %v", state["sceneEpoch"])
	}
	return int32(value), nil
}

// Config80cc0538 binds this local monitor to478ee338:58:42. The shared
// generic F28 adapter does not currently fence accepted load records. Consume
// this new gameplay producer only here, after normal scene reconciliation.
// Unknown08 is an echoed authority word (native00c13308), used as a challenge;
// this does not assign it a recovered retail mission-policy meaning.
func fistOfCrotaRitualInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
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
		event := activity.fistOfCrotaRitualEvent(session, update)
		if event == nil {
			return nil
		}
		if err := activity.game.Dispatch(ctx, *event); err != nil {
			return err
		}
		return activity.drain(ctx)
	}
}

// Only authority with a completed immutable write may admit this producer. An
// unrelated pending voice must not block the already-published local monitor.
func (activity *activityInstance) fistOfCrotaRitualEvent(session *Session, update StorySenseUpdate) *game.Event {
	state := activity.game.Snapshot().State
	revision, err := fistOfCrotaRitualRevision(state)
	if err != nil || state["scene"] != "refinery" || state["phase"] != "ritual" || state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 && activity.sockets[0] == session &&
		core.Catalog == "fist-of-crota" && core.Role == SelectedAccountPrimaryStream && core.Published &&
		core.ClientSceneInitialized && !core.PeerWithdrawn && core.PendingMissionSceneLoad == nil &&
		core.Load.GoalPhase == 0 && !core.Publication.loadPending() && wire.active && wire.current != nil &&
		wire.current.Index == 152 && wire.current.Ordinal >= 0 && wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Story != nil && core.Story.Started
	if valid {
		player := core.Senses[core.primaryPlayerSensorKey()]
		valid = player.LoadEpoch == wire.sensorEpoch && player.Sequence > 0 && player.PlayerState != nil &&
			player.PlayerState.Core.ContentOrdinal == 19 && player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	var event *game.Event
	if valid {
		for _, record := range update.Records {
			if record.Sensor != fistOfCrotaRitualMonitor || record.Sequence == 0 || record.LoadEpoch != wire.sensorEpoch || record.LoadEpoch != core.Load.Epoch {
				continue
			}
			retained, accepted := core.Senses[record.Sensor]
			demand, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(PlayerMonitorState)
			observed, present := playerMonitorSense(record)
			if !accepted || retained.Sequence != record.Sequence || retained.LoadEpoch != record.LoadEpoch ||
				!maps.Equal(retained.NativeFields, record.NativeFields) || !published || demand.Filter != nullSensorReference() ||
				demand.Unknown08 != revision || !present || observed.Unknown08 != revision || observed.MatchedCount < 0 ||
				observed.AnyMatched != (observed.MatchedCount > 0) {
				continue
			}
			// Only the final retained observation of this monitor in a batch
			// qualifies. A transient earlier positive is not reconstructed.
			event = &game.Event{ID: fmt.Sprintf("fist/ritual/%v/%v/%d/%d/%d", state["sceneEpoch"], state["observationEpoch"],
				session.resourceJoinGeneration, record.LoadEpoch, record.Sequence), Type: "strike.monitor", Data: map[string]any{
				"scene": "refinery", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				"name": "ritual_approach", "sequence": record.Sequence, "count": observed.MatchedCount,
			}}
		}
	}
	session.mu.Unlock()
	return event
}
