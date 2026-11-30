package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"
)

func resumeActorVector(hash uint32) *ActorCommandChanges {
	return &ActorCommandChanges{Revision: 123, Entries: []*ActorCommand{{
		Key: ActorHashCommand{Unknown00: hash}, Value: ActorEmptyValue{Schema: 0x808007b3},
	}}}
}

func TestStoryResumeActorCommandsPreserveOnlyCompleteSameLifetimeVector(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"missing", "enabled", "disabled", "zero_generation", "changed_hash", "changed_cursor", "changed_count", "sparse", "explicit_update", "explicit_restart"} {
		t.Run(name, func(t *testing.T) {
			activity, session, _, written := resumeAllocationFixture(t)
			command := resumeAllocationCommand(true)
			command.State = ActorSensorState{Enabled: true, Commands: resumeActorVector(0xb16e26c0)}
			key, err := command.sensorKey("sword-crota")
			if err != nil {
				t.Fatal(err)
			}
			old := ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(7)), Commands: resumeActorVector(0xb16e26c0)}
			old.Commands.Revision = 7
			old.Commands.inactiveEntries = []*ActorCommand{{Key: ActorEmptyCommand{}, Value: ActorEmptyValue{Schema: 0x808007b3}}}
			next := command.State.(ActorSensorState)
			switch name {
			case "disabled":
				old.Enabled = false
			case "zero_generation":
				old.Generation = resourcePointer(uint32(0))
			case "changed_hash":
				next.Commands = resumeActorVector(0x4ecfa2f9)
			case "changed_cursor":
				next.Commands.StartingCursor = 1
			case "changed_count":
				next.Commands.Entries = []*ActorCommand{}
			case "sparse":
				next.Commands.Entries[0] = nil
			case "explicit_update":
				command.ResumeAllocation = false
			case "explicit_restart":
				command.ResumeAllocation, command.Restart = false, true
			}
			command.State = next
			if name != "missing" {
				session.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{key: old}
			}
			if err := activity.projectStoryCommands(t.Context(), name, []storySensorCommand{command}); err != nil {
				t.Fatal(err)
			}
			record := resumeAllocationRecord(t, <-written, key)
			wire, err := readDevilsLairActorAuthority(record)
			if err != nil {
				t.Fatal(err)
			}
			state := session.selectedCore.MissionAuthority[key].(ActorSensorState)
			expectedRevision := uint32(8)
			if name == "missing" {
				expectedRevision = 1
			}
			if name == "enabled" {
				expectedRevision = 7
			}
			if state.Commands == nil || state.Commands.Revision != expectedRevision || wire.Field6Present != (name != "enabled") || wire.Field6Present && wire.Field6Revision != expectedRevision {
				t.Fatal("restore replayed a command or suppressed an actual update", name, state.Commands, wire)
			}
			if name == "enabled" && (!reflect.DeepEqual(state.Commands, old.Commands) || wire.Field0 != nil) {
				t.Fatal("same lifetime did not retain exact commands", state)
			}
			if next.Commands.Revision != 123 {
				t.Fatal("preparation mutated caller command")
			}
		})
	}
}

func TestStoryResumeActorCommandsFrozenFailedFirstWriteThenRestore(t *testing.T) {
	t.Parallel()
	activity, session, connection, written := resumeAllocationFixture(t)
	command := resumeAllocationCommand(true)
	command.State = ActorSensorState{Enabled: true, Commands: resumeActorVector(0xb16e26c0)}
	key, err := command.sensorKey("sword-crota")
	if err != nil {
		t.Fatal(err)
	}
	connection.fail = true
	if err := activity.projectStoryCommands(t.Context(), "first-actor", []storySensorCommand{command}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	first := <-written
	if wire, err := readDevilsLairActorAuthority(resumeAllocationRecord(t, first, key)); err != nil || wire.Field6Revision != 1 || wire.Field0 == nil || *wire.Field0 != 1 {
		t.Fatal("failed plan omitted initial command/allocation", wire, err)
	}
	if err := activity.projectStoryCommands(t.Context(), "competing-actor", []storySensorCommand{command}); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("unwritten plan became restore baseline", err)
	}
	connection.fail = false
	if err := activity.projectStoryCommands(t.Context(), "first-actor", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, <-written) {
		t.Fatal("failed command plan was recomputed")
	}
	if err := activity.projectStoryCommands(t.Context(), "restore-actor", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	wire, err := readDevilsLairActorAuthority(resumeAllocationRecord(t, <-written, key))
	if err != nil || wire.Field6Present || wire.Field0 != nil {
		t.Fatal("successful resume replayed initial command", wire, err)
	}
	state := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	if state.Commands.Revision != 1 || state.Generation == nil || *state.Generation != 1 {
		t.Fatal("restore changed command or actor lifetime", state)
	}
}
