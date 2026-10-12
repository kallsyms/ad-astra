package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var caydeStashLifts = []string{"a", "b", "c"}

func caydeStashLiftName(lift, member string) string {
	return "specops_ball_elevator_" + lift + "." + member
}

// These wrappers have their own physical entity components and F22 GUIDs.
// The unrelated mission elevator_device does not allocate these cars.
func caydeStashLiftInitial() []storySensorCommand {
	var commands []storySensorCommand
	for _, lift := range caydeStashLifts {
		for _, object := range []string{"o_elevator", "o_door_bottom", "o_door_top"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: caydeStashBall,
				Name: caydeStashLiftName(lift, object), Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	return commands
}

func caydeStashLiftRevision(state map[string]any) (int32, error) {
	value, ok := state["liftRevision"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
		return 0, fmt.Errorf("invalid cayde lift revision %v", state["liftRevision"])
	}
	return int32(value), nil
}

func caydeStashLiftCommands(state map[string]any) ([]storySensorCommand, error) {
	if state["scene"] != "spire" {
		return nil, fmt.Errorf("cayde lift outside admitted Spire")
	}
	revision, err := caydeStashLiftRevision(state)
	if err != nil {
		return nil, err
	}
	selected, _ := state["selectedLift"].(string)
	mode, _ := state["liftMode"].(string)
	if selected != "" && (state["elevatorCleared"] != true ||
		(selected != "a" && selected != "b" && selected != "c") ||
		(mode != "ascending" && mode != "arrived")) {
		return nil, fmt.Errorf("cayde lift motion lacks earned selected occupancy")
	}
	commands := caydeStashLiftInitial()
	for _, lift := range caydeStashLifts {
		// Endpoint polarity is a reconstructed native candidate: cars0/lower,
		// cars1/upper and doors1/open require physical settlement and a ride.
		car, bottom, top := float32(0), float32(1), float32(0)
		if lift == selected {
			car, bottom = 1, 0
			if mode == "arrived" {
				top = 1
			}
		}
		for _, target := range []struct {
			name  string
			value float32
		}{{"d_door_top", top}, {"d_door_bottom", bottom}, {"d_elevator", car}} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: caydeStashBall,
				Name: caydeStashLiftName(lift, target.name), Family: 22,
				DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target.value}}})
		}
		for _, level := range []string{"bottom", "top"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: caydeStashBall,
				Name: caydeStashLiftName(lift, "pm_"+level), Family: 28,
				State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}})
		}
	}
	return commands, nil
}

// Only this mission-local path consumes the lift monitors. The shared generic
// ingress stays unchanged. A native echo of the current published challenge
// qualifies the report after authority application, without naming the word's
// retail role or treating a sequence/reset as evidence of player occupancy.
func caydeStashLiftInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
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
		return activity.caydeStashLiftSense(ctx, session, update)
	}
}

func (activity *activityInstance) caydeStashLiftSense(ctx context.Context, session *Session, update StorySenseUpdate) error {
	if activity.game == nil || session == nil || session.closed.Load() || len(activity.storyPending) != 0 {
		return nil
	}
	state := activity.game.Snapshot().State
	revision, err := caydeStashLiftRevision(state)
	if err != nil || state["scene"] != "spire" {
		return nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 &&
		activity.sockets[0] == session && core.Role == SelectedAccountPrimaryStream && core.Catalog == "cayde-stash" &&
		core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn && !core.MissionPublishing &&
		core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.active && wire.current != nil && wire.current.Ordinal >= 0 && wire.current.Index == 8 &&
		wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) && core.Story != nil && core.Story.Started
	if valid {
		player := core.Senses[core.primaryPlayerSensorKey()]
		valid = player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == 1 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	var events []game.Event
	if valid {
		for _, record := range update.Records {
			if record.Sensor.Key != caydeStashBall || record.Sensor.Variant != 28 || record.Sensor.Index < 55 || record.Sensor.Index > 60 || record.Sequence == 0 {
				continue
			}
			demand, published := core.MissionAuthority[record.Sensor].(PlayerMonitorState)
			observed, present := playerMonitorSense(record)
			if !published || demand.Filter != nullSensorReference() || demand.Unknown08 != revision || !present ||
				observed.Unknown08 != revision || observed.MatchedCount < 0 || observed.AnyMatched != (observed.MatchedCount > 0) {
				continue
			}
			index := record.Sensor.Index - 55
			level := "bottom"
			if index%2 != 0 {
				level = "top"
			}
			name := caydeStashLifts[index/2] + ":" + level
			events = append(events, game.Event{
				ID:   fmt.Sprintf("cayde/lift/%v/%v/%d/%d/%s/%d", state["sceneEpoch"], state["observationEpoch"], session.resourceJoinGeneration, revision, name, record.Sequence),
				Type: "cayde.lift.monitor", Data: map[string]any{"scene": "spire", "epoch": state["sceneEpoch"],
					"observationEpoch": state["observationEpoch"], "name": name, "sequence": record.Sequence,
					"revision": revision, "count": observed.MatchedCount, "atUnixMilli": time.Now().UnixMilli()},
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
