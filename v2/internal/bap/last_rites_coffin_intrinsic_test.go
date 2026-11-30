package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"
)

func assertLastRitesCoffinEligibility(t *testing.T, state ObjectInitialState, enabled bool) {
	t.Helper()
	if state.Enabled != enabled || len(state.Arguments) != 2 {
		t.Fatal("coffin lost phase enablement or explicit eligibility", state)
	}
	filter := state.Arguments[0].Filter
	fields := state.Arguments[1].Fields
	if filter == nil || filter.Field0 != ObjectFilterIntrinsicOnly || filter.Reference != nil ||
		filter.Field2 <= 0 || filter.Field3 || fields == nil || fields.Channel0Target != 1 {
		t.Fatal("coffin retained a null required filter or acquired guessed authorization", state)
	}
}

// Read the complete published authority independently of the policy object.
func assertLastRitesCoffinWire(t *testing.T, record initialSensorRecord, enabled bool) {
	t.Helper()
	reader := NewSchemaBitReader(record.Data)
	read := func(width int) uint64 {
		t.Helper()
		value, err := reader.ReadUint(width)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	nullReference := func() {
		t.Helper()
		if read(32) != EmptyDefinitionHash || read(7) != 0 || read(16) != 0x7fff {
			t.Fatal("intrinsic-only coffin acquired an invented external reference")
		}
	}
	read(1)
	if read(1) != 1 || read(32) < 0x80000000 || (read(1) == 1) != enabled {
		t.Fatal("coffin wire changed authority, generation or phase enablement")
	}
	nullReference()
	if read(2) != 2 || read(1) != 1 || read(32) != 0x80802140 || read(2) != 3 {
		t.Fatal("coffin wire kept the constructor external-filter requirement")
	}
	nullReference()
	if read(32) <= 0x80000000 || read(1) != 0 {
		t.Fatal("coffin eligibility must await its own positive revision acknowledgement")
	}
	if read(1) != 1 || read(32) != 0x8080279a {
		t.Fatal("coffin wire omitted the existing physical interaction argument")
	}
	for channel := 0; channel < 3; channel++ {
		read(32)
		read(32)
		target := uint64(0)
		if channel == 0 {
			target = 0x3f800000
		}
		if read(32) != target {
			t.Fatal("coffin changed an unrelated physical target", channel)
		}
	}
	if read(1) != 0 || reader.BitOffset() != record.Bits {
		t.Fatal("coffin supplied sensed progress or left an unread authority tail")
	}
	if read(len(record.Data)*8-record.Bits) != 0 {
		t.Fatal("coffin authority left nonzero padding")
	}
}

func TestIntrinsicInteractionFactoryPreservesLostLightWireAndOtherDefaults(t *testing.T) {
	t.Parallel()
	for _, enabled := range []bool{false, true} {

		original := ObjectInitialState{Enabled: enabled, Arguments: []ObjectInitialArgument{
			{Filter: &ObjectFilterArgument{Field0: 2, Field2: 1}},
			{Fields: &ObjectArgumentFields{Channel0Target: 1}},
		}}
		before, err := original.record(false)
		if err != nil {
			t.Fatal(err)
		}
		after, err := lostToLightCrystal(enabled).State.(ObjectInitialState).record(false)
		if err != nil || !reflect.DeepEqual(before, after) {
			t.Fatal("shared refactor changed accepted235 complete wire", err)
		}
		assertLastRitesCoffinWire(t, after, enabled)
	}
	filterKey := StorySensorKey{lastRitesMission, 33, 40}
	filtered := initialFilteredInteraction(filterKey)
	if filtered.Arguments[0].Filter.Field0 != ObjectFilterRequireExternal ||
		filtered.Arguments[0].Filter.Reference == nil || *filtered.Arguments[0].Filter.Reference != filterKey ||
		ObjectFilterKeepExternalRequirement != 0 || ObjectFilterRequireExternal != 1 || ObjectFilterIntrinsicOnly != 2 {
		t.Fatal("existing required-filter modes changed")
	}
	if len((ObjectInitialState{Enabled: true}).Arguments) != 0 {
		t.Fatal("ordinary default objects acquired intrinsic eligibility")
	}
}

func TestLastRitesCoffinWholeWriteEligibilityAndFrozenRetry(t *testing.T) {
	t.Parallel()
	trial := newLastRitesInputTrial(t)
	earnLastRitesFuneralInput(t, trial)
	activity, core, session := trial.activity, trial.core, trial.primary
	before := activity.game.Snapshot()
	connection := session.conn.(*storyPartialWriteConn)
	connection.fail = true
	restore, err := lastRitesRestore(before.State, false)
	if err != nil {
		t.Fatal(err)
	}
	var commands []storySensorCommand
	for _, command := range restore {
		if command.Family == 4 && command.Registry == lastRitesMission && command.Name == "lens_funeral_phase.sarcophagus_object" {
			commands = append(commands, command)
		}
	}
	if len(commands) != 1 {
		t.Fatal("missing unique source coffin projection")
	}
	const id = "fixture-coffin-eligibility-publication"
	if err := activity.projectStoryCommands(t.Context(), id, commands); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial whole write was accepted", err)
	}
	plan := activity.storyPending[id]
	if plan == nil || len(plan.batches) != 1 || plan.batches[0].receipt.written.Load() || activity.storyApplied[id] {
		t.Fatal("failed coffin intent lost its frozen pending receipt")
	}
	batch := plan.batches[0]
	rows := append([]SelectedAccountResponse(nil), batch.rows...)
	found := false
	for _, row := range batch.rows {
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key == (StorySensorKey{lastRitesMission, 4, 34}) {
				assertLastRitesCoffinWire(t, record.initialSensorRecord, true)
				found = true
			}
		}
	}
	if !found {
		t.Fatal("actual projector omitted explicit intrinsic wire")
	}
	connection.fail = false
	if err := activity.projectStoryCommands(t.Context(), id, commands); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rows, batch.rows) || !batch.receipt.written.Load() || !activity.storyApplied[id] || activity.storyPending[id] != nil {
		t.Fatal("retry changed bytes or failed to commit the exact whole-write receipt")
	}
	assertLastRitesCoffinEligibility(t, core.MissionAuthority[StorySensorKey{lastRitesMission, 4, 34}].(ObjectInitialState), true)
	writes := connection.writes
	if err := activity.projectStoryCommands(t.Context(), id, commands); err != nil || connection.writes != writes {
		t.Fatal("duplicate publication repeated a write", err)
	}
	if after := activity.game.Snapshot(); !reflect.DeepEqual(before, after) || after.State["coffinScanned"] == true {
		t.Fatal("eligibility presentation modified gameplay or manufactured scan credit")
	}
}
