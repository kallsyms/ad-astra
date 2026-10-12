package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const theDreadnaughtChasm uint32 = 0xe617722b

type dreadnaughtTraversalDefinition struct {
	scene, phase, prefix            string
	index                           int32
	registry                        uint32
	highlight, activate, deactivate int
}

// Logical controller scope is separate from physical placement scope. The
// later scanner template is also placed in landing resources, but its F63:20
// belongs only to the admitted cores scene. Source fixtures retain both facts.
func theDreadnaughtTraversalForScene(scene string) (dreadnaughtTraversalDefinition, bool) {
	switch scene {
	case "landing":
		return dreadnaughtTraversalDefinition{scene: scene, phase: "infiltrate", index: 128,
			registry: theDreadnaughtChasm, highlight: 0, activate: 4, deactivate: 5}, true
	case "cores":
		return dreadnaughtTraversalDefinition{scene: scene, phase: "cores", index: 72,
			registry: theDreadnaughtMission, prefix: "phase_touchdown_disable_core.",
			highlight: 20, activate: 66, deactivate: 67}, true
	default:
		return dreadnaughtTraversalDefinition{}, false
	}
}

func (row dreadnaughtTraversalDefinition) bindings() []authoredStrikeBinding {
	return []authoredStrikeBinding{
		{ID: "traversal:highlight", Registry: row.registry, Family: 63, Name: row.prefix + "invisible_highlight1_ghostlink"},
		{ID: "traversal:activate", Registry: row.registry, Family: 28, Name: row.prefix + "ghostlink_activate_monitor"},
		{ID: "traversal:deactivate", Registry: row.registry, Family: 28, Name: row.prefix + "ghostlink_deactivate_monitor"},
	}
}

func (row dreadnaughtTraversalDefinition) commands(revision int32, enabled bool) []storySensorCommand {
	// Null Filter uses the native participant mask. Unknown08 is an echoed
	// revision challenge, not a recovered retail scheduling instruction.
	if !enabled {
		revision = 0
	}
	return []storySensorCommand{
		{Role: 1, Registry: row.registry, Family: 63, Name: row.prefix + "invisible_highlight1_ghostlink",
			State: GhostLinkState{Enabled: enabled, RestartRevision: revision}},
		{Role: 1, Registry: row.registry, Family: 28, Name: row.prefix + "ghostlink_activate_monitor",
			State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}},
		{Role: 1, Registry: row.registry, Family: 28, Name: row.prefix + "ghostlink_deactivate_monitor",
			State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}},
	}
}

func theDreadnaughtTraversalInitial(scene packageSceneDefinition) []storySensorCommand {
	for _, id := range []string{"landing", "cores"} {
		row, _ := theDreadnaughtTraversalForScene(id)
		if scene.MapBubble*8+scene.StateIndex == row.index {
			return row.commands(0, false)
		}
	}
	return nil
}

func theDreadnaughtTraversalRevision(state map[string]any) (int32, error) {
	value, ok := state["traversalRevision"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
		return 0, fmt.Errorf("invalid dreadnaught traversal revision %v", state["traversalRevision"])
	}
	return int32(value), nil
}

func theDreadnaughtTraversalCommands(state map[string]any) ([]storySensorCommand, error) {
	scene, _ := state["scene"].(string)
	row, found := theDreadnaughtTraversalForScene(scene)
	if !found {
		return nil, fmt.Errorf("dreadnaught traversal outside admitted source scene")
	}
	if state["phase"] != row.phase {
		return row.commands(0, false), nil
	}
	revision, err := theDreadnaughtTraversalRevision(state)
	if err != nil {
		return nil, err
	}
	// Enabling the authored highlight after admission is reconstruction. The
	// native interaction/reports must qualify it; no bridge endpoint is changed.
	return row.commands(revision, true), nil
}

func theDreadnaughtTraversalInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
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
		return activity.theDreadnaughtTraversalSense(ctx, session, update)
	}
}

// MissionAuthority is prepared before transport success. A matching revision
// alone therefore cannot qualify a report. Require settled whole publication,
// the current primary core and actual player Started, then the native echo.
func (activity *activityInstance) theDreadnaughtTraversalSense(ctx context.Context, session *Session, update StorySenseUpdate) error {
	if activity.game == nil || session == nil || session.closed.Load() || len(activity.storyPending) != 0 {
		return nil
	}
	state := activity.game.Snapshot().State
	scene, _ := state["scene"].(string)
	row, found := theDreadnaughtTraversalForScene(scene)
	revision, err := theDreadnaughtTraversalRevision(state)
	if !found || err != nil || state["phase"] != row.phase || state["completed"] == true {
		return nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 &&
		activity.sockets[0] == session && session.activity == activity &&
		core.Role == SelectedAccountPrimaryStream && core.Catalog == "the-dreadnaught" &&
		core.Selection == theDreadnaughtSelection && core.Published && core.ClientSceneInitialized &&
		!core.PeerWithdrawn && !core.MissionPublishing && core.PendingMissionSceneLoad == nil &&
		core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.active && wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == row.index &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Story != nil && core.Story.Ready && core.Story.Started
	if valid {
		player := core.Senses[core.primaryPlayerSensorKey()]
		valid = player.Sequence > 0 && player.PlayerState != nil &&
			player.PlayerState.Core.ContentOrdinal == row.index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	var events []game.Event
	if valid {
		for _, record := range update.Records {
			if record.Sensor.Key != row.registry || record.Sequence == 0 {
				continue
			}
			data := map[string]any{"scene": row.scene, "epoch": state["sceneEpoch"],
				"observationEpoch": state["observationEpoch"], "revision": revision, "sequence": record.Sequence}
			name := ""
			if record.Sensor.Variant == 63 && record.Sensor.Index == row.highlight {
				demand, published := core.MissionAuthority[record.Sensor].(GhostLinkState)
				observed, present := ghostLinkSense(record)
				if !published || !demand.Enabled || demand.RestartRevision != revision || !present || observed.RestartRevision != revision {
					continue
				}
				name = "highlight"
				data["scanning"], data["normalizedProgress"] = observed.Scanning, observed.NormalizedProgress
			} else if record.Sensor.Variant == 28 && (record.Sensor.Index == row.activate || record.Sensor.Index == row.deactivate) {
				demand, published := core.MissionAuthority[record.Sensor].(PlayerMonitorState)
				observed, present := playerMonitorSense(record)
				if !published || demand.Filter != nullSensorReference() || demand.Unknown08 != revision || !present ||
					observed.Unknown08 != revision || observed.MatchedCount < 0 || observed.AnyMatched != (observed.MatchedCount > 0) {
					continue
				}
				name = "activate"
				if record.Sensor.Index == row.deactivate {
					name = "deactivate"
				}
				data["count"] = observed.MatchedCount
			} else {
				continue
			}
			data["name"] = name
			events = append(events, game.Event{
				ID: fmt.Sprintf("dreadnaught/traversal/%v/%v/%d/%d/%s/%d", state["sceneEpoch"], state["observationEpoch"],
					session.resourceJoinGeneration, revision, name, record.Sequence),
				Type: "the-dreadnaught.traversal", Data: data,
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
