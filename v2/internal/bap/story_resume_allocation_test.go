package bap

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
)

func resumeAllocationFixture(t *testing.T) (*activityInstance, *Session, *storyPartialWriteConn, <-chan []outboundMessage) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	activity := &activityInstance{kind: "sword-crota"}
	connection := &storyPartialWriteConn{}
	session := &Session{activity: activity, restorationSocket: 1, selectedCoreOwned: true, resourceJoinGeneration: 1,
		selectedCore: &selectedAccountCore{Catalog: "sword-crota", Role: SelectedAccountPrimaryStream, MissionSeed: 99},
		outbound:     make(chan outboundBatch, 4), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	written := make(chan []outboundMessage, 8)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-session.outbound:
				written <- batch.messages
				err := session.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return activity, session, connection, written
}

func resumeAllocationCommand(actor bool) storySensorCommand {
	command := storySensorCommand{Role: 1, Registry: 0x502ef696, Name: "sq_chainroom_wave1_melee1", Family: 1,
		State: SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0, 0})}, ResumeAllocation: true}
	if actor {
		command.Name = "sq_chainroom_wave1_major1__major_knight_cleaver"
		command.Family = 2
		command.State = ActorSensorState{Enabled: true}
	}
	return command
}

func resumeAllocationRecord(t *testing.T, messages []outboundMessage, key StorySensorKey) initialSensorRecord {
	t.Helper()
	for _, message := range messages {
		if message.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key == key {
				return record.initialSensorRecord
			}
		}
	}
	t.Fatal("actual selected writer omitted allocation", key)
	return initialSensorRecord{}
}

func TestStoryResumeAllocationUsesPublishedGenerationThroughWriter(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name       string
		actor      bool
		previous   missionSensorState
		generation uint32
		allocate   bool
	}{
		{"missing_squad", false, nil, 1, true},
		{"zero_generation_squad", false, SquadSensorState{Generation: resourcePointer(uint32(0))}, 1, true},
		{"zero_demand_fixed_parent", false, SquadSensorState{Generation: resourcePointer(uint32(7)), SpawnSeed: resourcePointer(uint32(123)), DesiredMemberCounts: resourcePointer([]int16{0, 0})}, 7, false},
		{"live_squad", false, SquadSensorState{Generation: resourcePointer(uint32(7)), SpawnSeed: resourcePointer(uint32(123)), DesiredMemberCounts: resourcePointer([]int16{1, 1})}, 7, false},
		{"missing_actor", true, nil, 1, true},
		{"zero_generation_actor", true, ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(0))}, 1, true},
		{"disabled_actor", true, ActorSensorState{Enabled: false, Generation: resourcePointer(uint32(7))}, 8, true},
		{"live_actor", true, ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(7))}, 7, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			activity, session, _, written := resumeAllocationFixture(t)
			command := resumeAllocationCommand(test.actor)
			key, err := command.sensorKey("sword-crota")
			if err != nil {
				t.Fatal(err)
			}
			if test.previous != nil {
				session.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{key: test.previous}
			}
			if err := activity.projectStoryCommands(t.Context(), "resume", []storySensorCommand{command}); err != nil {
				t.Fatal(err)
			}
			record := resumeAllocationRecord(t, <-written, key)
			if test.actor {
				state := session.selectedCore.MissionAuthority[key].(ActorSensorState)
				if state.Generation == nil || *state.Generation != test.generation || !state.Enabled {
					t.Fatal("wrong retained actor", state)
				}
				authority, err := readDevilsLairActorAuthority(record)
				if err != nil || (authority.Field0 != nil) != test.allocate || authority.Field0 != nil && *authority.Field0 != test.generation {
					t.Fatal("wrong native actor generation presence/value", authority, err)
				}
			} else {
				state := session.selectedCore.MissionAuthority[key].(SquadSensorState)
				if state.Generation == nil || *state.Generation != test.generation || state.SpawnSeed == nil {
					t.Fatal("wrong retained squad", state)
				}
				generation, seed, _ := wolvesGambitSquadWireIdentity(t, record)
				if (generation != nil) != test.allocate || (seed != nil) != test.allocate || generation != nil && *generation != test.generation {
					t.Fatal("wrong native squad allocation presence", generation, seed)
				}
				if !test.allocate && *state.SpawnSeed != 123 {
					t.Fatal("resume changed existing candidate seed", state)
				}
			}
		})
	}
}

func TestStoryResumeAllocationRejectsAmbiguousOrUnrelatedCommandsBeforePublication(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"restart", "world", "role2", "player", "arguments", "device", "timer", "generation", "seed", "actor_generation", "wrong_state", "wrong_family", "disabled_actor", "duplicate_resume", "resume_then_restart", "restart_then_resume"} {
		t.Run(name, func(t *testing.T) {
			activity, session, _, _ := resumeAllocationFixture(t)
			command := resumeAllocationCommand(false)
			commands := []storySensorCommand{command}
			switch name {
			case "restart":
				commands[0].Restart = true
			case "world":
				commands[0].RetainWorld = true
			case "role2":
				commands[0].Role = 2
				activity.sockets[1] = session
			case "player":
				commands[0].PlayerTokens = resourcePointer([]uint32{})
			case "arguments":
				commands[0].ActorArguments = []ActorRouteArgument{}
			case "device":
				commands[0].DeviceTargets = []DeviceChannelTarget{}
			case "timer":
				commands[0].SampleObjectTimer = true
			case "generation":
				commands[0].State = SquadSensorState{Generation: resourcePointer(uint32(88))}
			case "seed":
				commands[0].State = SquadSensorState{SpawnSeed: resourcePointer(uint32(88))}
			case "actor_generation":
				commands[0] = resumeAllocationCommand(true)
				commands[0].State = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(88))}
			case "wrong_state":
				commands[0].State = MusicSensorState{Arguments: []uint32{1}}
			case "wrong_family":
				commands[0].Family = 2
				commands[0].Name = "sq_chainroom_wave1_major1__major_knight_cleaver"
			case "disabled_actor":
				commands[0] = resumeAllocationCommand(true)
				commands[0].State = ActorSensorState{Enabled: false}
			case "duplicate_resume":
				commands = append(commands, command)
			case "resume_then_restart":
				next := command
				next.ResumeAllocation = false
				next.Restart = true
				commands = append(commands, next)
			case "restart_then_resume":
				commands[0].ResumeAllocation = false
				commands[0].Restart = true
				commands = append(commands, command)
			}
			if err := activity.projectStoryCommands(t.Context(), "invalid", commands); err == nil {
				t.Fatal("invalid allocation policy accepted")
			}
			if len(session.selectedCore.MissionAuthority) != 0 || len(session.outbound) != 0 || len(activity.storyPending) != 0 || len(activity.storyApplied) != 0 {
				t.Fatal("rejected plan changed allocation/delivery")
			}
		})
	}
}

func TestStoryResumeAllocationFailedWholeWriteRetainsOneFrozenFirstAllocation(t *testing.T) {
	t.Parallel()
	activity, session, connection, written := resumeAllocationFixture(t)
	command := resumeAllocationCommand(false)
	key, err := command.sensorKey("sword-crota")
	if err != nil {
		t.Fatal(err)
	}
	connection.fail = true
	if err := activity.projectStoryCommands(t.Context(), "first", []storySensorCommand{command}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failure not retained", err)
	}
	first := <-written
	planned := session.selectedCore.MissionAuthority[key].(SquadSensorState)
	if planned.Generation == nil || *planned.Generation != 1 || activity.storyApplied["first"] {
		t.Fatal("missing staged/unpublished first allocation")
	}
	if err := activity.projectStoryCommands(t.Context(), "competing", []storySensorCommand{command}); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("planned generation became a new published resume premise", err)
	}
	connection.fail = false
	if err := activity.projectStoryCommands(t.Context(), "first", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, <-written) {
		t.Fatal("immutable failed plan was recomputed")
	}
	state := session.selectedCore.MissionAuthority[key].(SquadSensorState)
	if !reflect.DeepEqual(planned, state) || !activity.storyApplied["first"] || len(activity.storyPending) != 0 {
		t.Fatal("retry allocated twice or lost receipt")
	}
	if err := activity.projectStoryCommands(t.Context(), "later-resume", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	generation, seed, _ := wolvesGambitSquadWireIdentity(t, resumeAllocationRecord(t, <-written, key))
	if generation != nil || seed != nil {
		t.Fatal("successful later resume allocated again")
	}
	// Existing explicit reset behavior remains independent of opt-in resume.
	command.ResumeAllocation = false
	command.Restart = true
	if err := activity.projectStoryCommands(t.Context(), "explicit-reset", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	generation, seed, _ = wolvesGambitSquadWireIdentity(t, resumeAllocationRecord(t, <-written, key))
	if generation == nil || *generation != 2 || seed == nil || *seed == *state.SpawnSeed {
		t.Fatal("explicit restart lost its new generation/seed", generation, seed)
	}
}
