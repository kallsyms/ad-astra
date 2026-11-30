package bap

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasCouncilSongPreservesLiveBossAndRetirementClearsDemand(t *testing.T) {
	t.Parallel()
	core := selectedAccountCore{}
	key := StorySensorKey{crotasEndCouncilRegistry, 2, 37}
	generation := uint32(1)
	route := &ActorRouteState{Unknown00: 3, Reference: SensorReference{crotasEndCouncilRegistry, 16, 0}, ParameterIndex: 0}
	initial := ActorSensorState{Enabled: true, Generation: &generation, Route: route}
	if _, _, err := core.applyMissionSensorCommand(key, initial, true, 1); err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{"council-song-start", "council-boss-retire"} {
		commands, ok := crotasEndCouncilPopulation(name)
		if !ok || len(commands) != 1 {
			t.Fatal("missing named song input")
		}
		command := commands[0]
		actualKey, err := command.sensorKey("crotas-end")
		if err != nil || actualKey != key {
			t.Fatal("song did not address authored Ir Yut actor", actualKey, err)
		}
		_, state, err := core.applyMissionSensorCommand(key, command.State, false, uint32(index+2))
		if err != nil {
			t.Fatal(err)
		}
		actor := state.Retained.(ActorSensorState)
		if actor.Generation == nil || *actor.Generation != generation || !reflect.DeepEqual(actor.Route, route) {
			t.Fatal("song input recreated or rerouted the live boss")
		}
		if actor.Enabled != (index == 0) {
			t.Fatal("boss retirement retained an independent actor allocation demand")
		}
		if actor.Commands.Revision != uint32(index+1) || len(actor.Commands.Entries) != 1 {
			t.Fatal("song transition did not advance native command execution")
		}
		if got := actor.Commands.Entries[0].Key; got != (ActorToggleCommand{NameHash: 0x06434647, Enabled: index == 0}) {
			t.Fatal("retained actor snapshot lost named input or cancellation", got)
		}
		if _, err := actor.record(true); err != nil {
			t.Fatal("replacement observer cannot receive song state", err)
		}
	}
}

func TestCrotasCouncilCompletionRetiresEveryRequestedPopulation(t *testing.T) {
	t.Parallel()
	spawned := map[StorySensorKey]bool{}
	for _, capability := range game.CrotasEndDefinition(false).Commands {
		if capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if !strings.HasPrefix(name, "council-") {
				continue
			}
			commands, _ := crotasEndCouncilPopulation(name)
			for _, command := range commands {
				squad, ok := command.State.(SquadSensorState)
				if !ok || squad.DesiredMemberCounts == nil {
					continue
				}
				key, err := command.sensorKey("crotas-end")
				if err != nil {
					t.Fatal(err)
				}
				for _, count := range *squad.DesiredMemberCounts {
					if count > 0 {
						spawned[key] = true
					}
				}
			}
		}
	}
	commands, ok := crotasEndCouncilPopulation("council-cleared")
	if !ok || len(spawned) == 0 {
		t.Fatal("Council populations or cleanup unavailable")
	}
	for _, command := range commands {
		key, err := command.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		squad, ok := command.State.(SquadSensorState)
		if !ok || squad.DesiredMemberCounts == nil {
			continue
		}
		for _, count := range *squad.DesiredMemberCounts {
			if count != 0 {
				t.Fatalf("completion requested a replacement population at %v", key)
			}
		}
		delete(spawned, key)
	}
	if len(spawned) != 0 {
		t.Fatalf("reconnecting during Finale would recreate Council squads: %v", spawned)
	}
}

func TestCrotasCouncilRequestsOnlyItsAuthoredBoss(t *testing.T) {
	t.Parallel()
	commands, ok := crotasEndCouncilPopulation("council-opening")
	if !ok {
		t.Fatal("missing Council opening")
	}
	core := selectedAccountCore{}
	actorKey := StorySensorKey{crotasEndCouncilRegistry, 2, 37}
	squadKey := StorySensorKey{crotasEndCouncilRegistry, 1, 36}
	for _, command := range commands {
		key, err := command.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
			t.Fatal(err)
		}
	}
	actor, ok := core.MissionAuthority[actorKey].(ActorSensorState)
	if !ok || !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 {
		t.Fatal("opening did not request the authored actor")
	}
	squad, ok := core.MissionAuthority[squadKey].(SquadSensorState)
	if !ok || squad.DesiredMemberCounts == nil || !reflect.DeepEqual(*squad.DesiredMemberCounts, []int16{0}) {
		t.Fatal("opening requested a second dynamic Ir Yut")
	}
	if squad.AIObjective == nil || *squad.AIObjective != (SensorReference{crotasEndCouncilRegistry, 3, 6}) ||
		squad.Unknown68 == nil || *squad.Unknown68 != 1 || squad.ObjectiveAttachment == nil || *squad.ObjectiveAttachment != 0 {
		t.Fatal("fixed actor lost its authored parent-squad AI route")
	}
	song, _ := crotasEndCouncilPopulation("council-song-start")
	for _, command := range song {
		key, err := command.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 2); err != nil {
			t.Fatal(err)
		}
	}
	later := core.MissionAuthority[actorKey].(ActorSensorState)
	if *later.Generation != *actor.Generation || !later.Enabled {
		t.Fatal("starting the song replaced the existing fixed boss")
	}
}
