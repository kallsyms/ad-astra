package bap

import (
	"context"
	"fmt"
	"maps"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type lastArrayMonitorBinding struct {
	ID       string
	Registry uint32
	Index    int
	Name     string
}

// The installed F28 configs bind these exact local F58 volumes. Monitor70
// precedes the corridor01d demand twice in the corrected ordinary capture;
// the nearby monitor71 remains a competing original callback, not an alias.
var lastArrayMonitors = []lastArrayMonitorBinding{
	{"corridor-ambush", lastArrayRoom, 70, "pm_corridor01c_spawn"},
	{"outdoor", lastArrayRoom, 72, "pm_outdoor_enc_start"},
	{"station", lastArrayRoom, 73, "pm_outdoor_enc_wave02"},
	{"guards", lastArrayRoom, 74, "pm_spawn_guards01"},
	{"assault", lastArrayMission, 22, "cosmo_m4_phase02_dome_c.pm_assault_start"},
}

func lastArrayMonitorRevision(state map[string]any) (int32, error) {
	revision, ok := state["arrayMonitorRevision"].(float64)
	if !ok || revision < 1 || revision > math.MaxInt32 || math.Trunc(revision) != revision {
		return 0, fmt.Errorf("invalid Last Array monitor revision %v", state["arrayMonitorRevision"])
	}
	return int32(revision), nil
}

func lastArrayMonitorCommands(state map[string]any) ([]storySensorCommand, error) {
	revision, err := lastArrayMonitorRevision(state)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, binding := range lastArrayMonitors {
		commands = append(commands, storySensorCommand{Role: 1, Registry: binding.Registry,
			Name: binding.Name, Family: 28, State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}})
	}
	return commands, nil
}

// Use the same admitted, actually published monitor contract as Fist/Dread.
// No generic F28 binding is installed: its looser path is not a new producer.
func lastArrayMonitorInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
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
		for _, event := range activity.lastArrayMonitorEvents(session, update) {
			if err := activity.game.Dispatch(ctx, event); err != nil {
				return err
			}
		}
		return activity.drain(ctx)
	}
}

func (activity *activityInstance) lastArrayMonitorEvents(session *Session, update StorySenseUpdate) []game.Event {
	state := activity.game.Snapshot().State
	revision, err := lastArrayMonitorRevision(state)
	if err != nil || state["scene"] != "array" || state["ready"] != true ||
		state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || !session.selectedCoreOwned || session.restorationSocket != 1 ||
		activity.sockets[0] != session || session.activity != activity || core.Catalog != "last-array" ||
		core.Role != SelectedAccountPrimaryStream || core.Selection != lastArraySelection ||
		activity.selection != lastArraySelection || !missionAdmittedPlayerReady(core, wire) || wire.current.Index != 72 {
		return nil
	}
	var events []game.Event
	for _, record := range update.Records {
		if record.Sequence == 0 || record.LoadEpoch != wire.sensorEpoch || record.LoadEpoch != core.Load.Epoch {
			continue
		}
		for _, binding := range lastArrayMonitors {
			if record.Sensor != (StorySensorKey{binding.Registry, 28, binding.Index}) {
				continue
			}
			retained, accepted := core.Senses[record.Sensor]
			demand, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(PlayerMonitorState)
			observed, present := playerMonitorSense(record)
			if !accepted || retained.Sequence != record.Sequence || retained.LoadEpoch != record.LoadEpoch ||
				!maps.Equal(retained.NativeFields, record.NativeFields) || !published ||
				demand.Filter != nullSensorReference() || demand.Unknown08 != revision || !present ||
				observed.Unknown08 != revision || observed.MatchedCount < 0 || observed.AnyMatched != (observed.MatchedCount > 0) {
				continue
			}
			events = append(events, game.Event{ID: fmt.Sprintf("last-array/monitor/%v/%v/%d/%d/%s/%d", state["sceneEpoch"],
				state["observationEpoch"], session.resourceJoinGeneration, revision, binding.ID, record.Sequence),
				Type: "last-array.monitor", Data: map[string]any{"name": binding.ID, "sequence": record.Sequence,
					"count": observed.MatchedCount, "revision": revision, "scene": "array",
					"epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}})
		}
	}
	return events
}
