package bap

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidAksisServitorMonitor struct {
	roiRaidObjectMonitorState
	Actor           StorySensorKey
	ActorGeneration uint32
	SceneEpoch      float64
	LoadEpoch       byte
	SenseFloor      uint32
	Admission       [32]byte
	Join            uint64
	DeliveryID      string
}

var roiRaidAksisServitorDirections = [...]string{"left", "mid", "right"}

func roiRaidAksisServitorLocation(index int) (int, int, bool) {
	lane, direction := (index-178)/6, (index-178)%6
	return lane, direction, index >= 178 && lane < 3 && direction < 3
}

func roiRaidAksisServitorFilter(actor StorySensorKey) ObjectFilterState {
	return ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{
		Actor: SensorReference{actor.Key, int8(actor.Variant), int16(actor.Index)},
	}}}
}

// Each of the three Servitor prefabs owns three F27 destination monitors and
// three source filters. The monitor's volume is fixed by its actual F58
// definition. Route choice is independent. Observe only the physical unit
// behind the one current F2 allocation from that prefab.
func (activity *activityInstance) roiRaidAksisServitorCommands(commands []storySensorCommand, state map[string]any, deliveryID string) ([]storySensorCommand, error) {
	if state["phase"] != "guard" && state["phase"] != "guard-boss" {
		return nil, nil
	}
	var changed [3]bool
	var actors [3]StorySensorKey
	for _, command := range commands {
		actor, ok := command.State.(ActorSensorState)
		if !ok || command.Registry != roiRaidAksisRegistry || command.Family != 2 || !command.Restart ||
			!strings.HasPrefix(command.Name, "promise_servitor[") {
			continue
		}
		key, err := command.sensorKey(roiRaidCatalog)
		if err != nil {
			return nil, err
		}
		lane := (key.Index - 75) / 6
		if key.Index < 75 || key.Index > 91 || (key.Index-75)%2 != 0 {
			return nil, fmt.Errorf("aksis Servitor command names a foreign fixed actor")
		}
		changed[lane] = true
		if actor.Enabled {
			if actors[lane] != (StorySensorKey{}) {
				return nil, fmt.Errorf("aksis Servitor prefab requested multiple live alternatives")
			}
			actors[lane] = key
		}
	}
	if changed == [3]bool{} {
		return nil, nil
	}
	source := activity.sockets[0]
	if source == nil {
		return nil, errStoryStreamPending
	}
	epoch, ok := state["sceneEpoch"].(float64)
	if !ok || epoch < 1 {
		return nil, fmt.Errorf("aksis Servitor command has no current encounter epoch")
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	core := source.selectedCore
	if core == nil {
		return nil, errStoryStreamPending
	}
	var monitors []storySensorCommand
	for lane, change := range changed {
		if !change {
			continue
		}
		actor := actors[lane]
		var generation uint32
		if actor != (StorySensorKey{}) {
			generation = 1
			if previous, available := core.MissionAuthority[actor].(ActorSensorState); available && previous.Generation != nil {
				generation = *previous.Generation + 1
			}
			if generation == 0 || generation > 0x7fffffff {
				return nil, fmt.Errorf("aksis Servitor generation overflow")
			}
		}
		for destination, direction := range roiRaidAksisServitorDirections {
			key := StorySensorKey{roiRaidAksisRegistry, 27, 178 + lane*6 + destination}
			filterKey := SensorReference{roiRaidAksisRegistry, 33, int16(181 + lane*6 + destination)}
			monitor := roiRaidAksisServitorMonitor{
				roiRaidObjectMonitorState: roiRaidObjectMonitorState{Filter: nullSensorReference(), Identifier: 1},
				Actor:                     actor, ActorGeneration: generation, SceneEpoch: epoch, LoadEpoch: core.Load.Epoch,
				Admission: core.combatAdmissionIdentity, Join: source.resourceJoinGeneration, DeliveryID: deliveryID,
			}
			if previous, available := core.MissionAuthority[key].(roiRaidAksisServitorMonitor); available {
				if previous.Identifier == 0x7fffffff {
					return nil, fmt.Errorf("aksis Servitor monitor challenge overflow")
				}
				monitor.Identifier = previous.Identifier + 1
			}
			if previous := core.Senses[key]; previous.LoadEpoch == core.Load.Epoch {
				monitor.SenseFloor = previous.Sequence
			}
			var filter ObjectFilterState
			if generation != 0 {
				filter, monitor.Filter = roiRaidAksisServitorFilter(actor), filterKey
			}
			monitors = append(monitors,
				primarySensorCommand(roiRaidAksisRegistry, fmt.Sprintf("promise_servitor[%d].of_destination_%s", lane, direction), 33, filter),
				primarySensorCommand(roiRaidAksisRegistry, fmt.Sprintf("promise_servitor[%d].om_mega_servitor_destination[%d]", lane, destination), 27, monitor))
		}
	}
	return monitors, nil
}

func (activity *activityInstance) roiRaidAksisServitorInput(ctx context.Context, session *Session, update StorySenseUpdate) error {
	for _, record := range update.Records {
		if record.Sensor.Key != roiRaidAksisRegistry || record.Sensor.Variant != 27 ||
			record.NativeFields[0] != 0x80000001 || record.Sequence == 0 {
			continue
		}
		lane, destination, known := roiRaidAksisServitorLocation(record.Sensor.Index)
		if !known {
			continue
		}
		state := activity.game.Snapshot().State
		phase := state["phase"]
		aksis, _ := state["aksis"].(map[string]any)
		if state["interrupted"] == true || state["phaseCleared"] == true ||
			phase != "guard" && (phase != "guard-boss" || aksis["stage"] != "charges") {
			return nil
		}
		event := activity.roiRaidAksisServitorArrival(session, state, record, lane, destination)
		if event != nil {
			return activity.game.Dispatch(ctx, *event)
		}
	}
	return nil
}

func (activity *activityInstance) roiRaidAksisServitorArrival(session *Session, state map[string]any, record StorySenseRecord, lane, destination int) *game.Event {
	session.mu.Lock()
	core := session.selectedCore
	session.mu.Unlock()
	ownership := session.missionGroupSensorOwnershipSnapshot(core)
	session.mu.Lock()
	defer session.mu.Unlock()
	if core == nil || core != session.selectedCore || !core.Published || session.closed.Load() ||
		core.Load.Epoch != record.LoadEpoch || session.restorationWire().sensorEpoch != record.LoadEpoch {
		return nil
	}
	monitor, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(roiRaidAksisServitorMonitor)
	filterKey := StorySensorKey{roiRaidAksisRegistry, 33, 181 + lane*6 + destination}
	wanted := SensorReference{filterKey.Key, int8(filterKey.Variant), int16(filterKey.Index)}
	if !published || monitor.Filter != wanted || monitor.ActorGeneration == 0 || monitor.SceneEpoch != state["sceneEpoch"] ||
		monitor.LoadEpoch != record.LoadEpoch || record.Sequence <= monitor.SenseFloor ||
		monitor.Join == 0 || monitor.Join != session.resourceJoinGeneration || monitor.Admission == ([32]byte{}) ||
		monitor.Admission != core.combatAdmissionIdentity || !activity.storyApplied[monitor.DeliveryID] ||
		record.NativeFields[1] != uint64(uint32(monitor.Identifier)^0x80000000) || !reflect.DeepEqual(core.Senses[record.Sensor], record) {
		return nil
	}
	if !reflect.DeepEqual(activity.publishedStrikeCaptureAuthority(session, core, filterKey), roiRaidAksisServitorFilter(monitor.Actor)) {
		return nil
	}
	demand, enabled := activity.publishedStrikeCaptureAuthority(session, core, monitor.Actor).(ActorSensorState)
	if !enabled || !demand.Enabled || demand.Generation == nil || *demand.Generation != monitor.ActorGeneration {
		return nil
	}
	if sensed := core.Senses[monitor.Actor]; sensed.LoadEpoch == record.LoadEpoch &&
		sensed.NativeFields[0] == uint64(monitor.ActorGeneration) && sensed.NativeFields[10] == 1 {
		return nil
	}
	// The authored F2 and F27 definitions are both map-local. The actual F33
	// filter is a global placement. The reporting simulator must own both.
	for _, definition := range []SensorInitialDefinition{{Variant: 27}, {Variant: 33, Global: true}} {
		if !session.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, 72, definition) {
			return nil
		}
	}
	actor := fmt.Sprintf("%08x:2:%d", monitor.Actor.Key, monitor.Actor.Index)
	actors, _ := state["actors"].(map[string]any)
	value, _ := actors["id:"+actor].(map[string]any)
	if value["kind"] != "servitor" || value["generation"] != float64(monitor.ActorGeneration) ||
		value["terminal"] == true || value["retired"] != false {
		return nil
	}
	if state["phase"] == "guard" {
		containment, _ := state["containment"].(map[string]any)
		if value["containmentRound"] != containment["round"] {
			return nil
		}
	}
	source := fmt.Sprintf("%08x:27:%d/%x", record.Sensor.Key, record.Sensor.Index, monitor.Admission)
	return &game.Event{
		ID:   fmt.Sprintf("roi/aksis/servitor-arrival/%v/%s/%x/%d/%d", monitor.SceneEpoch, source, monitor.Join, monitor.Identifier, record.Sequence),
		Type: "roi.servitor.arrived", Data: map[string]any{
			"epoch": monitor.SceneEpoch, "source": source, "generation": monitor.Identifier, "sequence": record.Sequence,
			"atUnixMilli": time.Now().UnixMilli(), "actor": actor, "actorGeneration": monitor.ActorGeneration, "nativeDestination": true,
		},
	}
}
