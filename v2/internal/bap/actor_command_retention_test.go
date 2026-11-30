package bap

import (
	"reflect"
	"testing"
)

func guardianUnloadedCoreForTest(t *testing.T) *selectedAccountCore {
	t.Helper()
	core := guardianCoreForTest(t)
	if _, err := core.destinationSensorSnapshot(96, true); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"divide-entry", "divide-enemies", "divide-first-drop", "divide-first-unloaded"} {
		commands, err := guardianEffectCommands(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, _, err := core.applyGuardianCommand(command, 100); err != nil {
				t.Fatal(err)
			}
		}
	}
	return core
}

func TestGuardianCommandRefreshRetainsOmittedNativeSlot(t *testing.T) {
	t.Parallel()
	core := guardianUnloadedCoreForTest(t)
	key := StorySensorKey{0x9243dffb, 2, 5}
	// Independent May28 and July30 initial-command/unload publications:
	// revision2 omits slot3, preserving revision1's type80800335 pair(3,3).
	// Omitting that slot in a fresh reset snapshot would construct a different
	// command. Re-entry must instead publish the retained value explicitly.
	for _, reset := range []bool{false, true, true} {
		body, err := core.buildDestinationSensorSnapshot(96, reset, reset)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil || (bitAt(records[key].Data, 0) == 1) != reset {
			t.Fatal("snapshot did not use the requested client authority lifetime", err)
		}
		assertGuardianUnloadSlotPublished(t, records[key])
		actor := core.MissionAuthority[key].(ActorSensorState)
		commands := actor.Commands
		if commands.Revision != 2 || commands.StartingCursor != 0 || len(commands.Entries) != 5 {
			t.Fatalf("refresh changed command execution: %+v", commands)
		}
		entry := commands.Entries[3]
		if entry == nil || entry.Key != (ActorPairCommand{Unknown00: 3, Unknown01: 3}) || entry.Value != (ActorEmptyValue{Schema: 0x808007b3}) {
			t.Fatalf("refresh lost retained native slot3: %+v", entry)
		}
		if actor.Passengers.Generation != 1 || len(actor.Passengers.Squads) != 0 {
			t.Fatal("refresh rearmed the unloaded cohort")
		}
	}
}

// Focused native-layout read of the unload vector, independently established by
// the May/July captures and actor-descriptors.json. No production writer is
// used to construct expected bytes, and unrelated record fields are not golden.
func assertGuardianUnloadSlotPublished(t *testing.T, record initialSensorRecord) {
	t.Helper()
	r := newBubbleReader(record.Data)
	r.bit() // authority reset
	if !r.bit() {
		t.Fatal("refresh omitted actor authority")
	}
	if r.bit() {
		r.u(31) // generation
	}
	r.u(6) // two enums and enabled
	if r.bit() {
		t.Fatal("unexpected transform in command refresh")
	}
	if r.bit() {
		r.u(31 + 5 + 5)
		for count := r.u(3); count > 0; count-- {
			r.u(32)
		}
		r.u(32 + 7 + 16) // reference
		r.u(32)          // operation
		for count := r.u(3); count > 0; count-- {
			for range 5 { // argument hash and four real bit patterns
				r.u(32)
			}
		}
	}
	if !r.bit() || r.u(31) != 2 || r.u(6) != 0 || r.u(6) != 5 {
		t.Fatal("refresh changed native command revision/cursor/count")
	}
	// Native unload entries0..2: pair, argument, reference-with-flag. The
	// independently captured entry3 is absent, retaining the earlier pair.
	for _, entry := range []struct{ selector, payloadBits int }{{6, 10}, {8, 160}, {4, 64}} {
		if !r.bit() || r.u(4) != uint64(entry.selector) || r.u(2) != 1 {
			t.Fatal("unexpected preceding unload command")
		}
		for remaining := entry.payloadBits; remaining > 0; remaining-- {
			r.bit()
		}
	}
	if !r.bit() || r.u(4) != 6 || r.u(2) != 1 || r.u(5) != 3 || r.u(5) != 3 || r.err != nil {
		t.Fatal("emitted reset snapshot omitted or changed retained command slot3", r.err)
	}
}

func TestActorCommandsDistinguishOmissionClearAndInactiveSlots(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{9, 2, 4}
	core := selectedAccountCore{}
	apply := func(entries []*ActorCommand) *ActorCommandChanges {
		t.Helper()
		_, state, err := core.applyMissionSensorCommand(key, ActorSensorState{Enabled: true, Commands: &ActorCommandChanges{Entries: entries}}, false, 1)
		if err != nil {
			t.Fatal(err)
		}
		return state.Retained.(ActorSensorState).Commands
	}
	first := &ActorCommand{Key: ActorPairCommand{Unknown00: 1, Unknown01: 2}, Value: ActorEmptyValue{Schema: 0x808007b3}}
	tail := &ActorCommand{Key: ActorHashCommand{Unknown00: 99}, Value: ActorEmptyValue{Schema: 0x808007b3}}
	original := apply([]*ActorCommand{first, tail})
	shrunk := apply([]*ActorCommand{nil})
	if len(shrunk.Entries) != 1 || shrunk.Entries[0] != first {
		t.Fatal("shrink erased an omitted active slot or activated the tail")
	}
	cleared := apply([]*ActorCommand{})
	if len(cleared.Entries) != 0 {
		t.Fatal("zero count did not stop the command vector")
	}
	grown := apply([]*ActorCommand{nil, nil})
	if !reflect.DeepEqual(grown.Entries, []*ActorCommand{first, tail}) || grown.Revision != 4 {
		t.Fatal("regrowth lost inactive native storage")
	}
	empty := &ActorCommand{Key: ActorEmptyCommand{}, Value: ActorEmptyValue{Schema: 0x808007b3}}
	replaced := apply([]*ActorCommand{empty, nil})
	if replaced.Entries[0] != empty || replaced.Entries[1] != tail {
		t.Fatal("explicit empty command was treated as omission")
	}
	if original.Entries[0] != first || shrunk.Entries[0] != first || grown.Entries[0] != first {
		t.Fatal("later publication mutated an earlier retained snapshot")
	}
	_, repeated, err := core.applyMissionSensorCommand(key, ActorSensorState{Enabled: true}, false, 2)
	if err != nil || repeated.Retained.(ActorSensorState).Commands.Revision != 5 {
		t.Fatal("unrelated actor update restarted commands", err)
	}
	fresh := selectedAccountCore{}
	_, state, err := fresh.applyMissionSensorCommand(key, ActorSensorState{Commands: &ActorCommandChanges{Entries: []*ActorCommand{nil}}}, false, 3)
	if err != nil || state.Retained.(ActorSensorState).Commands.Entries[0] != nil {
		t.Fatal("fresh actor inherited a previous actor's omitted slot", err)
	}
}
