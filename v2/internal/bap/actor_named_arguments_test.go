package bap

import (
	"math"
	"reflect"
	"testing"
)

func TestActorNamedPhasePreservesLiveAuthority(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0xd420fc29, 2, 56}
	const phaseName uint32 = 0xed8750e2
	const otherName uint32 = 0x11223344
	initial := ActorSensorState{Enabled: true, Unknown04: 1, Unknown05: 2,
		Route: &ActorRouteState{Unknown00: 4, Unknown04: 3, Unknown05: 7,
			Unknown08: []uint32{0x55667788}, Reference: SensorReference{key.Key, 3, 32}, ParameterIndex: 9,
			Arguments: []ActorRouteArgument{{Name: otherName, Values: [4]float32{5, 6, 7, 8}}}},
		Commands: &ActorCommandChanges{StartingCursor: 1, Entries: []*ActorCommand{
			{Key: ActorEmptyCommand{}, Value: ActorEmptyValue{Schema: 0x808007b3}},
		}},
		Passengers: &ActorPassengerState{Squads: []SensorReference{{key.Key, 1, 55}}},
	}
	core := selectedAccountCore{}
	if _, _, err := core.applyMissionSensorCommand(key, initial, true, 1); err != nil {
		t.Fatal(err)
	}
	before := core.MissionAuthority[key].(ActorSensorState)
	for step, phase := range []float32{1, 2, 2} {
		delta, err := core.actorNamedArgumentState(key, []ActorRouteArgument{{Name: phaseName, Values: [4]float32{phase}}})
		if err != nil {
			t.Fatal(err)
		}
		_, application, err := core.applyMissionSensorCommand(key, delta, false, uint32(step+2))
		if err != nil {
			t.Fatal(err)
		}
		published := application.Publication.(ActorSensorState)
		if published.Generation != nil || published.Commands != nil || published.Passengers != nil {
			t.Fatal("phase update republishes allocation or executable command/cohort state")
		}
		after := application.Retained.(ActorSensorState)
		if !after.Enabled || *after.Generation != *before.Generation ||
			!reflect.DeepEqual(after.Commands, before.Commands) || !reflect.DeepEqual(after.Passengers, before.Passengers) {
			t.Fatal("phase update changed the live actor lifetime")
		}
		if after.Route.Reference != before.Route.Reference || after.Route.ParameterIndex != before.Route.ParameterIndex ||
			after.Route.Unknown04 != before.Route.Unknown04 ||
			after.Route.Unknown05 != before.Route.Unknown05 || !reflect.DeepEqual(after.Route.Unknown08, before.Route.Unknown08) {
			t.Fatal("phase update changed unrelated routing/configuration")
		}
		if after.Route.Unknown00 != []uint32{5, 6, 6}[step] {
			t.Fatal("changed arguments did not invalidate native inputs, or duplicate rearmed them", after.Route.Unknown00)
		}
		if len(after.Route.Arguments) != 2 || after.Route.Arguments[0] != before.Route.Arguments[0] ||
			after.Route.Arguments[1].Values[0] != phase {
			t.Fatal("phase update discarded another named argument or accumulated duplicate names")
		}
		if len(before.Route.Arguments) != 1 {
			t.Fatal("phase update mutated the previous publication snapshot")
		}
		if _, err := after.record(true); err != nil {
			t.Fatalf("replacement observer cannot restore retained phase: %v", err)
		}
	}
}

func TestActorNamedArgumentsRejectInvalidOrUnownedWrites(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{1, 2, 3}
	core := selectedAccountCore{}
	argument := ActorRouteArgument{Name: 0xed8750e2, Values: [4]float32{1}}
	if _, err := core.actorNamedArgumentState(key, []ActorRouteArgument{argument}); err == nil {
		t.Fatal("phase write created an unallocated actor")
	}
	if _, _, err := core.applyMissionSensorCommand(key, ActorSensorState{Enabled: true}, true, 1); err != nil {
		t.Fatal(err)
	}
	for _, arguments := range [][]ActorRouteArgument{
		{argument, argument},
		{{Name: EmptyDefinitionHash}},
		{{Name: 1, Values: [4]float32{float32(math.Inf(1))}}},
		{{Name: 1}, {Name: 2}, {Name: 3}, {Name: 4}, {Name: 5}},
	} {
		if _, err := core.actorNamedArgumentState(key, arguments); err == nil {
			t.Fatal("accepted invalid named argument update", arguments)
		}
	}
	if _, _, err := core.applyMissionSensorCommand(key, ActorSensorState{Enabled: false}, false, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := core.actorNamedArgumentState(key, []ActorRouteArgument{argument}); err == nil {
		t.Fatal("phase write resurrected a retired actor")
	}
}
