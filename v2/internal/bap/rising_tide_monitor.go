package bap

import (
	"context"
	"fmt"
	"maps"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var risingTideNearConfluxMonitor = StorySensorKey{risingTideBattleground, 28, 67}

func risingTideMonitorRevision(state map[string]any) (int32, bool) {
	r, ok := state["bgMonitorRevision"].(float64)
	return int32(r), ok && r >= 1 && r <= 2147483647 && r == float64(int32(r))
}

func risingTideMonitorCommands(state map[string]any) []storySensorCommand {
	revision, valid := risingTideMonitorRevision(state)
	if !valid || state["scene"] != "battleground" || state["bgTravelPresented"] != false || state["scanScanned"] == true {
		return nil
	}
	return []storySensorCommand{{Role: 2, Registry: risingTideBattleground, Name: "pm_m06_pocket_near", Family: 28,
		State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}}}
}

// Config80d123a8 binds this public F28 to61f2c2cd:58:103, a smaller
// polygon inside the narrative travel cue's04e6ac69:58:19. The later
// positive occupancy is a bounded source-backed producer, not a claim that
// these two volumes are identical. Unknown08 is a native echoed challenge.
func risingTideMonitorInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, a *activityInstance, session *Session, request SelectedAccountRequest) error {
		ordinaryErr := ordinary(ctx, a, session, request)
		if request.Kind != SAKind06 || a.game == nil || session == nil || session.closed.Load() {
			return ordinaryErr
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			return ordinaryErr
		}
		if event := a.risingTideNearConfluxEvent(session, update); event != nil {
			if err := a.game.Dispatch(ctx, *event); err != nil {
				return err
			}
			// Persist the earned input even while an unrelated output is frozen.
			if ordinaryErr != nil {
				return ordinaryErr
			}
			return a.drain(ctx)
		}
		return ordinaryErr
	}
}

func (a *activityInstance) risingTideNearConfluxEvent(session *Session, update StorySenseUpdate) *game.Event {
	state := a.game.Snapshot().State
	revision, valid := risingTideMonitorRevision(state)
	primary := a.sockets[0]
	if !valid || state["scene"] != "battleground" || state["interrupted"] == true || state["completed"] == true ||
		state["scanScanned"] == true || state["bgTravelPresented"] != false || a.selection != marsRisingTideActivity ||
		primary == nil || primary == session || primary.closed.Load() {
		return nil
	}
	primary.mu.Lock()
	pc, pw := primary.selectedCore, primary.restorationWire()
	valid = pc != nil && primary.selectedCoreOwned && primary.activity == a &&
		pc.Role == SelectedAccountPrimaryStream && pc.Selection == marsRisingTideActivity && pc.Catalog == "rising-tide" &&
		missionAdmittedPlayerReady(pc, pw) && pw.current.Index == 8
	var character uint64
	if valid {
		character = pc.Join.Identity.CharacterKey
	}
	primary.mu.Unlock()
	if !valid {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || !session.selectedCoreOwned || a.sockets[1] != session || session.activity != a ||
		session.restorationSocket != 2 || core.Role != SelectedAccountCurrentWorldStream || core.Catalog != "mars_world" ||
		core.Selection != marsRisingTideActivity || core.Join.Identity.CharacterKey != character || !core.Published ||
		!core.ClientSceneInitialized || core.PeerWithdrawn || core.PendingMissionSceneLoad != nil ||
		core.Load.GoalPhase != 0 || core.Publication.loadPending() || !wire.active || wire.current == nil ||
		wire.current.Index != 8 || wire.pendingScene != nil || wire.handoff && !wire.purgeReceived || core.PublicWorld == nil {
		return nil
	}
	core.PublicWorld.mu.Lock()
	owned := core.PublicWorld.Owners[8].matches(session, core)
	core.PublicWorld.mu.Unlock()
	if !owned {
		return nil
	}
	for _, record := range update.Records {
		if record.Sensor != risingTideNearConfluxMonitor || record.Sequence == 0 ||
			record.LoadEpoch != wire.sensorEpoch || record.LoadEpoch != core.Load.Epoch {
			continue
		}
		retained, accepted := core.Senses[record.Sensor]
		demand, published := a.publishedStrikeCaptureAuthority(session, core, record.Sensor).(PlayerMonitorState)
		observed, present := playerMonitorSense(record)
		if !accepted || retained.Sequence != record.Sequence || retained.LoadEpoch != record.LoadEpoch ||
			!maps.Equal(retained.NativeFields, record.NativeFields) || !published || demand.Filter != nullSensorReference() ||
			demand.Unknown08 != revision || !present || observed.Unknown08 != revision || observed.MatchedCount <= 0 || !observed.AnyMatched {
			continue
		}
		return &game.Event{ID: fmt.Sprintf("rising/near-conflux/%v/%v/%d/%d/%d/%d", state["sceneEpoch"], state["observationEpoch"],
			session.resourceJoinGeneration, record.LoadEpoch, revision, record.Sequence), Type: "rising-tide.near-conflux",
			Data: map[string]any{"scene": "battleground", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				"revision": revision, "sequence": record.Sequence, "count": observed.MatchedCount}}
	}
	return nil
}
