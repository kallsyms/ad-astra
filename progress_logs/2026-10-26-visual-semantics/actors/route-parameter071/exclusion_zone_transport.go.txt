package bap

import (
	"context"
	"fmt"
	"slices"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type exclusionZoneTransport struct {
	ID, Scene, Squad, Pilot string
	Registry                uint32
	SquadIndex, PilotIndex  int
	Arrival, Departure      int16
	Performance             uint32
}

// Original connection20 supplies these three independent pilot/route bindings.
// Arrival path acknowledgements are1/1/3; passenger acknowledgements are separate.
// The retail intervals between those reports and cohort changes remain unmodeled.
var exclusionZoneTransports = []exclusionZoneTransport{
	{"base", "bunker", "sq_dropship_base", "sq_dropship_base__pilot", exclusionZoneBunker, 5, 6, 66, 67, 0x5783b29a},
	{"sand", "bunker", "sq_dropship_sand", "sq_dropship_sand__pilot", exclusionZoneBunker, 7, 8, 68, 69, 0x052c60a0},
	{"boss", "checkpoint", "sq_dropship_boss", "sq_dropship_boss__pilot", exclusionZoneCheckpoint, 24, 25, 85, 86, 0x4482a76d},
}

const exclusionZoneShipInput uint32 = 0x80296344

func exclusionZoneTransportFor(id string) (exclusionZoneTransport, bool) {
	for _, transport := range exclusionZoneTransports {
		if transport.ID == id {
			return transport, true
		}
	}
	return exclusionZoneTransport{}, false
}

func exclusionZoneShipCommand(key ActorCommandKey) *ActorCommand {
	return &ActorCommand{Key: key, Value: ActorEmptyValue{Schema: 0x808007b3}}
}

func exclusionZoneTransportCommands(id, action string, passengers []SensorReference) ([]storySensorCommand, error) {
	transport, found := exclusionZoneTransportFor(id)
	if !found {
		return nil, fmt.Errorf("unknown Exclusion Zone transport %q", id)
	}
	actor := ActorSensorState{Enabled: true}
	command := primarySensorCommand(transport.Registry, transport.Pilot, 2, actor)
	switch action {
	case "start":
		entries := []*ActorCommand{
			exclusionZoneShipCommand(ActorReferenceCommand{Schema: 0x80800547,
				Reference: SensorReference{transport.Registry, 56, transport.Arrival}}),
			exclusionZoneShipCommand(ActorPerformanceCommand{Unknown00: 0x07ebf354, Unknown04: transport.Performance,
				Unknown08: EmptyDefinitionHash, Reference: nullSensorReference(), Unknown14: -1}),
		}
		if id == "sand" {
			// The original sand actor has two identical performance entries.
			entries = append(entries, entries[1])
		}
		if id == "boss" {
			entries = append(entries,
				exclusionZoneShipCommand(ActorReferenceCommand{Schema: 0x8080040b,
					Reference: SensorReference{transport.Registry, 56, transport.Arrival}, Unknown08: 1}),
				exclusionZoneShipCommand(ActorReferenceCommand{Schema: 0x8080040b,
					Reference: SensorReference{transport.Registry, 56, transport.Arrival}, Unknown08: 2, Unknown0C: true}))
		}
		entries = append(entries, exclusionZoneShipCommand(ActorArgumentCommand{
			Name: exclusionZoneShipInput, Values: [4]float32{1, 1, 1, 1}}))
		actor.Commands = &ActorCommandChanges{Entries: entries}
		actor.Route = &ActorRouteState{Reference: SensorReference{transport.Registry, 56, transport.Arrival}, ParameterIndex: 0}
		command.State, command.Restart = actor, true
		// The fixed pilot is the sole member. Zero dynamic demand does not
		// duplicate it, and its parent intentionally has no AI objective.
		null := nullSensorReference()
		parent := primarySensorCommand(transport.Registry, transport.Squad, 1, SquadSensorState{
			AIObjective: &null, DesiredMemberCounts: resourcePointer([]int16{0})})
		parent.Restart = true
		return []storySensorCommand{parent, command}, nil
	case "approach":
		actor.Route = &ActorRouteState{Reference: SensorReference{transport.Registry, 56, transport.Arrival}, ParameterIndex: 1}
	case "attach":
		parameterIndex := int64(0)
		if id == "boss" {
			parameterIndex = 2
		}
		actor.Route = &ActorRouteState{Reference: SensorReference{transport.Registry, 56, transport.Arrival}, ParameterIndex: parameterIndex,
			Arguments: []ActorRouteArgument{{Name: exclusionZoneShipInput, Values: [4]float32{1, 1, 1, 1}}}}
		actor.Passengers = &ActorPassengerState{Squads: slices.Clone(passengers)}
	case "depart":
		actor.Commands = &ActorCommandChanges{Entries: []*ActorCommand{
			exclusionZoneShipCommand(ActorReferenceCommand{Schema: 0x8080040b,
				Reference: SensorReference{transport.Registry, 56, transport.Departure}}),
			exclusionZoneShipCommand(ActorArgumentCommand{Name: exclusionZoneShipInput}),
			exclusionZoneShipCommand(ActorReferenceCommand{Schema: 0x8080040b,
				Reference: SensorReference{transport.Registry, 56, transport.Departure}, Unknown08: 1}),
			exclusionZoneShipCommand(ActorPerformanceCommand{Unknown00: 0x07ebf354, Unknown04: 0x7d0d39a9,
				Unknown08: EmptyDefinitionHash, Reference: nullSensorReference(), Unknown14: -1}),
		}}
		actor.Passengers = &ActorPassengerState{Squads: []SensorReference{}}
		actor.Route = &ActorRouteState{Reference: SensorReference{transport.Registry, 56, transport.Departure}, ParameterIndex: 0,
			Arguments: []ActorRouteArgument{{Name: exclusionZoneShipInput}}}
	case "advance":
		actor.Route = &ActorRouteState{Reference: SensorReference{transport.Registry, 56, transport.Departure}, ParameterIndex: 1,
			Arguments: []ActorRouteArgument{{Name: exclusionZoneShipInput}}}
	case "restore":
		// Supported primary replacement copies full retained actor authority.
		// Reissuing Commands or Passengers would increment their execution
		// revision/cohort even when the actor generation stayed unchanged.
		command.ResumeAllocation = true
	case "stop":
		actor.Enabled = false
		command.Restart = true
		command.State = actor
		parent := primarySensorCommand(transport.Registry, transport.Squad, 1, SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})})
		parent.Restart = true
		return []storySensorCommand{parent, command}, nil
	default:
		return nil, fmt.Errorf("unknown Exclusion Zone transport action %q", action)
	}
	command.State = actor
	return []storySensorCommand{command}, nil
}

func exclusionZoneTransportInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		var events []game.Event
		if request.Kind == SAKind06 && activity.game != nil && session != nil && !session.closed.Load() {
			if update, err := DecodeStorySense(request.Body); err == nil {
				// Ordinary actor dispatch consumes its accepted-record receipts.
				// Reserve only our three pilot records first; every other actor
				// and its terminal path stays with the ordinary adapter.
				events = activity.exclusionZoneTransportEvents(session, update)
			}
		}
		if err := ordinary(ctx, activity, session, request); err != nil {
			return err
		}
		for _, event := range events {
			if err := activity.game.Dispatch(ctx, event); err != nil {
				return err
			}
		}
		if len(events) != 0 {
			return activity.drain(ctx)
		}
		return nil
	}
}

func (activity *activityInstance) exclusionZoneTransportEvents(session *Session, update StorySenseUpdate) []game.Event {
	state := activity.game.Snapshot().State
	if state["completed"] == true || state["interrupted"] == true || state["scene"] != "bunker" && state["scene"] != "checkpoint" {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 && activity.sockets[0] == session &&
		session.activity == activity && activity.selection == marsExclusionZoneActivity &&
		core.Catalog == "exclusion-zone" && core.Selection == marsExclusionZoneActivity && core.Role == SelectedAccountPrimaryStream &&
		core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn && core.PendingMissionSceneLoad == nil &&
		core.Load.GoalPhase == 0 && !core.Publication.loadPending() && wire.active && wire.current != nil &&
		wire.current.Ordinal >= 0 && wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
		core.Story != nil && core.Story.Started
	if !valid {
		return nil
	}
	index := int32(144)
	if state["scene"] == "checkpoint" {
		index = 24
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if wire.current.Index != index || player.Sequence == 0 || player.PlayerState == nil || player.LoadEpoch != wire.sensorEpoch ||
		player.PlayerState.Core.ContentOrdinal != index>>3 || !player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
		return nil
	}
	authority := map[StorySensorKey]missionSensorState{}
	pilots := map[StorySensorKey]exclusionZoneTransport{}
	filtered := update
	filtered.Records = slices.Clone(update.Records)
	for position, record := range update.Records {
		filtered.Records[position] = StorySenseRecord{}
		for _, transport := range exclusionZoneTransports {
			key := StorySensorKey{transport.Registry, 2, transport.PilotIndex}
			if record.Sensor != key || state["scene"] != transport.Scene || record.LoadEpoch != wire.sensorEpoch || record.LoadEpoch != core.Load.Epoch {
				continue
			}
			demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
			if !published || !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 {
				continue
			}
			filtered.Records[position] = record
			authority[key], pilots[key] = demand, transport
		}
	}
	accepted := core.committedStrikeActorSenses(filtered, authority)
	var events []game.Event
	for position, original := range filtered.Records {
		record, fresh := accepted[committedActorSenseKey{original.Sensor, original.Sequence, position}]
		if !fresh || record.Sequence == 0 {
			continue
		}
		retired, present := record.NativeFields[10]
		if !present || retired != 0 {
			continue
		}
		demand := authority[record.Sensor].(ActorSensorState)
		data := map[string]any{"name": pilots[record.Sensor].ID, "scene": state["scene"], "epoch": state["sceneEpoch"],
			"observationEpoch": state["observationEpoch"], "sequence": record.Sequence,
			"generation": record.NativeFields[0], "authorityGeneration": *demand.Generation}
		if value, present := record.NativeFields[2]; present {
			data["path"] = value
		}
		// A passenger acknowledgment must refer to the vector actually
		// published for this pilot. Route progress is independently admitted.
		if generation, present := record.NativeFields[5]; present && demand.Passengers != nil && generation == uint64(demand.Passengers.Generation) {
			data["passengerGeneration"] = generation
			if value, present := record.NativeFields[7]; present {
				data["passengers"] = value
			}
		}
		events = append(events, game.Event{ID: fmt.Sprintf("exclusion/ship/%v/%v/%d/%d/%d/%d", state["sceneEpoch"], state["observationEpoch"],
			session.resourceJoinGeneration, record.Sensor.Index, *demand.Generation, record.Sequence), Type: "exclusion.transport", Data: data})
	}
	return events
}
