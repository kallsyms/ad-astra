package bap

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWillOfCrotaAuthoredBindingsAndSingleBossOwner(t *testing.T) {
	t.Parallel()
	spec := willOfCrotaSpec()
	bindings, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, binding := range bindings[80].bindings {
		if binding.CombatantHash == willOmnigulCombatant && !binding.RequireDeathWitness {
			t.Fatal("shared introduction/final identity lacks exact-controller corroboration")
		}
	}
	for _, capability := range game.WillOfCrotaDefinition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "objective.complete" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := willOfCrotaEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s/%s: %v", capability.Type, name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey(spec.Catalog); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if command.PlayerTokens != nil || command.DeviceTargets != nil {
					continue
				}
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
			}
		}
	}
	for _, final := range []bool{false, true} {
		commands, err := willOmnigulCommands(final)
		if err != nil {
			t.Fatal(err)
		}
		live, disabled := 0, 0
		for _, command := range commands {
			switch state := command.State.(type) {
			case SquadSensorState:
				for _, count := range *state.DesiredMemberCounts {
					if count != 0 {
						t.Fatal("fixed Omnigul also has dynamic squad demand")
					}
				}
			case ActorSensorState:
				if state.Enabled {
					live++
				} else {
					disabled++
				}
			}
		}
		if live != 1 || disabled != 1 {
			t.Fatal("introduction and final allocation lifetimes overlap", live, disabled)
		}
	}
	for name := range willOfCrotaDefinition().Checkpoints.Scenes {
		if _, err := willOfCrotaDefinition().Checkpoints.Generate(name); err != nil {
			t.Fatalf("checkpoint %s: %v", name, err)
		}
	}
}

func TestWillOfCrotaGhostAuthorizationEndsAfterDoorOpens(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"jovian", "pursuit"} {
		commands, err := willOfCrotaObjective(name)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, command := range commands {
			if command.PlayerTokens == nil {
				continue
			}
			found = true
			tokens := *command.PlayerTokens
			if name == "jovian" && (len(tokens) != 1 || tokens[0] != willGhostToken) || name == "pursuit" && len(tokens) != 0 {
				t.Fatalf("%s interaction authorization: %v", name, tokens)
			}
		}
		if !found {
			t.Fatalf("%s omitted the player's interaction authorization", name)
		}
	}
}

func TestWillOfCrotaDoorCanReopenAfterCheckpointRetry(t *testing.T) {
	t.Parallel()
	initial := willOfCrotaDoorInitial(willScenario, "o_dome_hive_gate01", false)
	key, err := initial.sensorKey("will-of-crota")
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "will-of-crota"}
	if _, _, err := core.applyMissionSensorCommand(key, initial.State, false, 1); err != nil {
		t.Fatal(err)
	}
	original := core.MissionAuthority[key].(ObjectInitialState)
	activity := &activityInstance{kind: "will-of-crota"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
		restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
	activity.sockets[0] = session
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for step, open := range []bool{true, false, true, true} {
		done := make(chan error, 1)
		go func() {
			done <- activity.projectStoryCommands(ctx, fmt.Sprintf("door-%d", step),
				[]storySensorCommand{willOfCrotaDoor(willScenario, initial.Name, open)})
		}()
		select {
		case batch := <-session.outbound:
			batch.done <- nil
		case <-ctx.Done():
			t.Fatal("device change was not published")
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	final := core.MissionAuthority[key].(ObjectInitialState)
	fields := final.Arguments[0].Fields
	if !final.Enabled || final.Generation != original.Generation || fields.Channel2Target != 1 ||
		fields.Channel2Revision != 4 || fields.Channel0Revision != 1 || fields.Channel0Target != 1 {
		t.Fatalf("checkpoint retry lost door state or reopening: %+v", final)
	}
}
