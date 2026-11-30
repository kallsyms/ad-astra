package bap

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestGuardianEffectPublishesSparseCohortAndRetainsResetCommands(t *testing.T) {
	t.Parallel()
	core := guardianCoreForTest(t)
	if _, err := core.destinationSensorSnapshot(96, true); err != nil {
		t.Fatal(err)
	}
	var wire towerBubbleState
	for _, effect := range []string{"divide-entry", "divide-enemies", "divide-first-drop", "divide-first-unloaded"} {
		commands, err := guardianEffectCommands(effect)
		if err != nil {
			t.Fatal(err)
		}
		prepared := core.prepareMissionCommands()
		responses, err := prepareGuardianEffect(prepared, &wire, [8]byte{}, commands)
		if err != nil {
			t.Fatal(err)
		}
		prepared.commit(core)
		if effect != "divide-first-drop" {
			continue
		}
		// Independent May28 frame2339: cohort-only actor104 bits and demand/
		// routing squad71 bits. Prior generation, route and command vector are
		// absent, although needed in a later reset snapshot.
		if len(responses) != 2 {
			t.Fatalf("drop must preserve route boundary then apply cohort and demand together: %d messages", len(responses))
		}
		records, err := readInitialSensorRecords(responses[1].Body)
		if err != nil {
			t.Fatal(err)
		}
		record := records[StorySensorKey{0x9243dffb, 2, 5}]
		r := newBubbleReader(record.Data)
		if record.Bits != 104 || r.bit() || !r.bit() || r.bit() {
			t.Fatal("cohort republished generation or changed authority lifetime")
		}
		r.u(6) // mandatory enums and enabled
		for _, field := range []string{"transform", "route", "commands"} {
			if r.bit() {
				t.Fatalf("cohort republished %s", field)
			}
		}
		if !r.bit() || r.u(4) != 1 {
			t.Fatal("cohort republished route/commands or omitted its squad")
		}
		if r.u(32) != 0x9243dffb || r.u(7) != 2 || r.u(16) != 32782 || r.u(31) != 1 || r.err != nil {
			t.Fatal("cohort lost current squad identity or resolved generation")
		}
		demand := records[StorySensorKey{0x9243dffb, 1, 14}]
		if demand.Bits != 71 {
			t.Fatal("demand republished retained objective/seed")
		}
		r = newBubbleReader(demand.Data)
		if r.bit() || !r.bit() {
			t.Fatal("cohort dependency changed authority lifetime")
		}
		for range 3 {
			if r.bit() {
				t.Fatal("demand unexpectedly replaced retained objective/tags")
			}
		}
		if !r.bit() || r.u(4) != 2 || r.u(16) != 0x8003 || r.u(16) != 0x8001 || r.err != nil {
			t.Fatal("cohort application boundary lacks the referenced squad's positive demand")
		}
	}
	body, err := core.buildDestinationSensorSnapshot(96, true, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	assertGuardianUnloadSlotPublished(t, records[StorySensorKey{0x9243dffb, 2, 5}])
}

func TestStoryObjectiveDeltaAndDuplicateKeepRetainedProgress(t *testing.T) {
	t.Parallel()
	commands, err := devilsLairEffectCommands("objective.complete/devils_lair_refinery_wave_1")
	if err != nil {
		t.Fatal(err)
	}
	command := commands[0]
	key, err := command.sensorKey("devils-lair")
	if err != nil {
		t.Fatal(err)
	}
	initial := initialPlayerObjectiveState()
	initial.Phase, initial.Required = 2, resourcePointer(int32(3))
	core := &selectedAccountCore{Catalog: "devils-lair", MissionAuthority: map[StorySensorKey]missionSensorState{key: initial}}
	a := &activityInstance{kind: "devils-lair"}
	target := &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
	a.sockets[0] = target
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- a.projectStoryCommands(ctx, "wave-one", []storySensorCommand{command}) }()
	select {
	case batch := <-target.outbound:
		response, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		record := records[key]
		r := newBubbleReader(record.Data)
		if r.bit() || !r.bit() {
			t.Fatal("ordinary objective command reset authority")
		}
		for range 5 {
			if r.bit() {
				t.Fatal("progress command republished retained phase/marker/timer")
			}
		}
		if !r.bit() || r.u(32) != 0x80000001 {
			t.Fatal("progress delta omitted completed count")
		}
		for remaining := record.Bits - r.Position; remaining > 0; remaining-- {
			if r.bit() {
				t.Fatal("progress delta republished another field")
			}
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("no objective publication")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	clock := core.MissionClock
	if err := a.projectStoryCommands(ctx, "wave-one", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if len(target.outbound) != 0 || core.MissionClock != clock {
		t.Fatal("duplicate effect published or advanced its clock")
	}
	// Independently read the retained reset record's phase and counters; the
	// sparse update must not erase the earlier target or presentation phase.
	retained := core.MissionAuthority[key].(PlayerObjectiveState)
	if retained.Phase != 2 || *retained.Required != 3 || *retained.Completed != 1 || retained.Waypoints == nil {
		t.Fatal("delta erased retained objective state")
	}
	reset, err := retained.record(true)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(reset.Data)
	for _, field := range []string{"reset", "authority", "phase"} {
		if !r.bit() {
			t.Fatalf("reset omitted %s", field)
		}
	}
	if r.u(3) != 3 {
		t.Fatal("reset omitted retained phase2")
	}
	for _, width := range []int{55, 32, 193, 1} { // reference, scalar, timer core, boolean
		if !r.bit() {
			t.Fatal("reset omitted initialized objective field")
		}
		for range width {
			r.bit()
		}
	}
	if !r.bit() || r.u(32) != 0x80000001 || !r.bit() || r.u(32) != 0x80000003 || r.err != nil {
		t.Fatal("reset omitted retained completed/required progress")
	}

}

func TestMissionCommandPreparationDoesNotLeakOnLaterFailure(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{7, 20, 1}
	first := &NewUserExperienceEntry{Unknown10: 1, DefinitionHash: 17}
	tail := &NewUserExperienceEntry{Unknown10: 1, DefinitionHash: 19}
	initial := NewUserExperienceState{Entries: []*NewUserExperienceEntry{first, tail}, Unknown284: []*uint32{resourcePointer(uint32(9))}}
	world := &publicWorldState{Scenes: map[int32]*publicSceneState{1: {Authority: map[StorySensorKey]missionSensorState{key: initial}}}}
	core := &selectedAccountCore{PublicWorld: world, MissionAuthority: map[StorySensorKey]missionSensorState{key: initial}}
	incoming := NewUserExperienceState{Entries: []*NewUserExperienceEntry{nil}, Unknown284: []*uint32{nil}}
	for range 2 {
		prepared := core.prepareMissionCommands()
		if _, err := prepared.apply(key, incoming, false, 10); err != nil {
			t.Fatal(err)
		}
		if _, err := prepared.apply(StorySensorKey{7, 1, 2}, SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{-1})}, true, 11); err == nil {
			t.Fatal("invalid later command accepted")
		}
		if !reflect.DeepEqual(core.MissionAuthority[key], initial) || !reflect.DeepEqual(world.Scenes[1].Authority[key], initial) || incoming.Entries[0] != nil || incoming.Unknown284[0] != nil {
			t.Fatal("aborted effect changed world, prior state or sparse input")
		}
	}
	// A real shrink followed by regrowth must publish hidden values: a fresh
	// reset client cannot have retained the inactive tail from an earlier life.
	if _, _, err := core.applyMissionSensorCommand(key, incoming, false, 10); err != nil {
		t.Fatal(err)
	}
	_, growth, err := core.applyMissionSensorCommand(key, NewUserExperienceState{Entries: []*NewUserExperienceEntry{nil, nil}}, false, 11)
	if err != nil {
		t.Fatal(err)
	}
	delta := growth.Publication.(NewUserExperienceState)
	if delta.Entries[0] != nil || delta.Entries[1] != tail {
		t.Fatal("regrowth failed to hydrate the newly active slot or filled an active omission")
	}
	if initial.Entries[0] != first || initial.Entries[1] != tail {
		t.Fatal("retention aliased earlier tutorial state")
	}
}

func TestInitialObjectiveProgressLeavesNativePhaseUnspecified(t *testing.T) {
	t.Parallel()
	core := &selectedAccountCore{}
	_, result, err := core.applyMissionSensorCommand(StorySensorKey{1, 32, 0}, PlayerObjectiveState{OmitPhase: true, Completed: resourcePointer(int32(1))}, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []missionSensorState{result.Publication, result.Retained} {
		record, err := state.record(true)
		if err != nil {
			t.Fatal(err)
		}
		if bitAt(record.Data, 2) != 0 {
			t.Fatal("first sparse progress command invented a native phase")
		}
	}
}

func TestPerformanceArgumentClearRetainsTaskWithoutRepublishingIt(t *testing.T) {
	t.Parallel()
	core := &selectedAccountCore{}
	key := StorySensorKey{1, 40, 0}
	initial := PerformanceSensorState{Command: &PerformanceCommand{Task: 7, State: 9}, Arguments: resourcePointer([]PerformanceArgument{{Unknown00: 11, Unknown04: 13}})}
	if _, _, err := core.applyMissionSensorCommand(key, initial, false, 10); err != nil {
		t.Fatal(err)
	}
	_, result, err := core.applyMissionSensorCommand(key, PerformanceSensorState{Arguments: resourcePointer([]PerformanceArgument{})}, false, 11)
	if err != nil {
		t.Fatal(err)
	}
	record, err := result.Publication.record(false)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(record.Data)
	if r.bit() || !r.bit() || r.bit() || !r.bit() || r.u(3) != 0 || r.err != nil {
		t.Fatal("argument clear republished task or omitted explicit empty count")
	}
	retained := result.Retained.(PerformanceSensorState)
	if retained.Command.Generation != 1 || retained.Command.Task != 7 || len(*retained.Arguments) != 0 {
		t.Fatal("argument clear changed task generation or retained old arguments")
	}
	_, result, err = core.applyMissionSensorCommand(key, PerformanceSensorState{Command: &PerformanceCommand{Task: 17, State: 19}}, false, 12)
	if err != nil {
		t.Fatal(err)
	}
	record, err = result.Publication.record(false)
	if err != nil {
		t.Fatal(err)
	}
	r = newBubbleReader(record.Data)
	r.u(2)
	if !r.bit() || r.u(32) != 17 || r.u(32) != 19 || r.u(32) != 0x80000002 || r.bit() || r.err != nil {
		t.Fatal("task delta lost resolved generation or retransmitted arguments")
	}
}
