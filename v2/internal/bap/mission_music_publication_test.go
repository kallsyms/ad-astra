package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
)

func TestMusicCommandsRequireCompleteSourceQualifiedChoiceMasks(t *testing.T) {
	t.Parallel()
	for _, source := range []struct {
		registry uint32
		name     string
		mask     uint32
	}{
		{0x0234f6c3, "music", 63},
		{0xde6a20d5, "ms_music", 63},
		{0x43d0e587, "music", 1023},
		{0x822c64ec, "ms_pandora", 1023},
		{0xd1edbe7a, "ms_overlord", 8191},
	} {
		t.Run(source.name, func(t *testing.T) {
			for _, mask := range []uint32{0, 1, source.mask} {
				arguments := []uint32{mask}
				command, err := primaryMusicCommand(source.registry, source.name, arguments...)
				if err != nil || command.Role != 1 || command.Family != 11 || command.Restart ||
					!reflect.DeepEqual(command.State, MusicSensorState{Arguments: []uint32{mask}}) {
					t.Fatal("qualified complete music vector rejected or changed", command, err)
				}
				arguments[0] ^= 1
				if command.State.(MusicSensorState).Arguments[0] != mask {
					t.Fatal("command aliases the caller's mutable argument slice")
				}
			}
			for _, arguments := range [][]uint32{nil, {}, {0, 0}, {source.mask + 1}, {0xffffffff}} {
				if _, err := primaryMusicCommand(source.registry, source.name, arguments...); err == nil {
					t.Fatal("empty, wrong-arity or undeclared mask accepted", arguments)
				}
			}
		})
	}
	for _, source := range []struct {
		registry uint32
		name     string
	}{{0x43d0e587, "cue1"}, {0xde6a20d5, "missing"}, {0x12345678, "music"}} {
		if _, err := primaryMusicCommand(source.registry, source.name, 1); err == nil {
			t.Fatal("unqualified controller or independently owned F5 path accepted", source)
		}
	}
}

func TestStoppedMusicConstructorsRequireExactPrimarySourceAndRetainAuthority(t *testing.T) {
	t.Parallel()
	_, _, session := echoOptionalPublicationTrial(t)
	scene, err := destinationPackageScene("echo-chamber", session.towerBubble.current.Index)
	if err != nil {
		t.Fatal(err)
	}
	constructors, err := stoppedMusicInitialCommands(scene, 0xde6a20d5, "ms_music")
	if err != nil || len(constructors) != 1 || !reflect.DeepEqual(constructors[0].State, MusicSensorState{Arguments: []uint32{0}}) {
		t.Fatal("music constructor did not explicitly zero its configured word", constructors, err)
	}
	key := StorySensorKey{0xde6a20d5, 11, 11}
	core := session.selectedCore
	if err := core.initializeMissionScene(scene, nil, constructors); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(core.MissionAuthority[key], constructors[0].State) {
		t.Fatal("cold music constructor not retained")
	}
	active, err := primaryMusicCommand(0xde6a20d5, "ms_music", 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := core.applyMissionSensorCommand(key, active.State, false, 100); err != nil {
		t.Fatal(err)
	}
	if err := core.initializeMissionScene(scene, nil, constructors); err != nil || !reflect.DeepEqual(core.MissionAuthority[key], active.State) {
		t.Fatal("scene refresh replaced already-owned music", core.MissionAuthority[key], err)
	}
	definition, err := scene.sensorNamed("de6a20d5", "ms_music", 11)
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*SensorInitialDefinition){
		func(definition *SensorInitialDefinition) { definition.ResourceGroups = []uint8{1} },
		func(definition *SensorInitialDefinition) { definition.AuthSchema = nil },
		func(definition *SensorInitialDefinition) { definition.AuthSchema = resourcePointer("808029a1") },
		func(definition *SensorInitialDefinition) { definition.SenseSchema = resourcePointer("80800387") },
		func(definition *SensorInitialDefinition) { definition.Key = "12345678" },
		func(definition *SensorInitialDefinition) { definition.Index++ },
		func(definition *SensorInitialDefinition) { definition.Variant = 5 },
	} {
		changed := definition
		mutate(&changed)
		if _, err := stoppedMusicInitialCommands(packageSceneDefinition{Sensors: []SensorInitialDefinition{changed}}, 0xde6a20d5, "ms_music"); err == nil {
			t.Fatal("unqualified source received a music constructor", changed)
		}
	}
	for _, names := range [][]string{{"missing"}, {"ms_music", "ms_music"}, {""}} {
		if _, err := stoppedMusicInitialCommands(scene, 0xde6a20d5, names...); err == nil {
			t.Fatal("missing or duplicate music source accepted", names)
		}
	}
}

func TestMusicSelectedWriterRetainsCompleteVectorsAndFreezesFailedRetry(t *testing.T) {
	t.Parallel()
	_, activity, session := echoOptionalPublicationTrial(t)
	key := StorySensorKey{0xde6a20d5, 11, 11}
	command := func(mask uint32) storySensorCommand {
		t.Helper()
		command, err := primaryMusicCommand(0xde6a20d5, "ms_music", mask)
		if err != nil {
			t.Fatal(err)
		}
		return command
	}
	project := func(id string, mask uint32) ([]orderedInitialSensorRecord, error) {
		return runEchoOptionalPublication(t, session, func(ctx context.Context) error {
			return activity.projectStoryCommands(ctx, id, []storySensorCommand{command(mask)})
		})
	}
	musicRecord := func(records []orderedInitialSensorRecord, mask uint32) initialSensorRecord {
		t.Helper()
		var found []initialSensorRecord
		for _, record := range records {
			if record.Key == key {
				state, err := readMusicSensorRecord(record.initialSensorRecord)
				if err != nil || !reflect.DeepEqual(state.Arguments, []uint32{mask}) || record.Bits != 36 || bitAt(record.Data, 0) != 1 {
					t.Fatal("selected writer did not deliver the exact complete vector", record, state, err)
				}
				found = append(found, record.initialSensorRecord)
			}
		}
		if len(found) != 1 {
			t.Fatal("selected writer omitted or duplicated music authority", records)
		}
		return found[0]
	}
	first, err := project("music-early", 2)
	if err != nil {
		t.Fatal(err)
	}
	initial := musicRecord(first, 2)
	session.towerBubble.restoreSensorClock(sensorClockState{Sequence: 60000, Frame: 60000, At: time.Now()})
	refreshed, err := project("music-refresh", 2)
	if err != nil {
		t.Fatal(err)
	}
	refresh := musicRecord(refreshed, 2)
	if initial.Bits != refresh.Bits || !bytes.Equal(initial.Data, refresh.Data) {
		t.Fatal("music refresh acquired a fabricated playback clock")
	}
	connection := session.conn.(*storyPartialWriteConn)
	connection.fail = true
	failed, err := project("music-branch", 32)
	if !errors.Is(err, io.ErrClosedPipe) || len(activity.storyPending) != 1 || activity.storyApplied["music-branch"] {
		t.Fatal("failed music publication lost its pending delivery", err)
	}
	frozen := musicRecord(failed, 32)
	connection.fail = false
	session.towerBubble.restoreSensorClock(sensorClockState{Sequence: 90000, Frame: 90000, At: time.Now()})
	retried, err := runEchoOptionalPublication(t, session, session.resumePendingMissionPublications)
	if err != nil || len(activity.storyPending) != 0 || !activity.storyApplied["music-branch"] {
		t.Fatal("music retry did not acquire its successful receipt", err)
	}
	retry := musicRecord(retried, 32)
	if frozen.Bits != retry.Bits || !bytes.Equal(frozen.Data, retry.Data) {
		t.Fatal("music retry changed its frozen argument vector")
	}
	if _, err := project("music-branch", 32); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate intent replayed music", err)
	}
	stopped, err := project("music-owned-stop", 0)
	if err != nil {
		t.Fatal(err)
	}
	musicRecord(stopped, 0)
	if !reflect.DeepEqual(session.selectedCore.MissionAuthority[key], MusicSensorState{Arguments: []uint32{0}}) {
		t.Fatal("explicit stop did not replace retained music authority")
	}
	// A fresh/reset snapshot carries the complete vector, not an empty update
	// that would leave old native backing slots available to the consumer.
	body, err := session.selectedCore.buildDestinationSensorSnapshot(session.towerBubble.current.Index, true, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := readMusicSensorRecord(records[key])
	if err != nil || bitAt(records[key].Data, 0) != 1 || !reflect.DeepEqual(restored.Arguments, []uint32{0}) {
		t.Fatal("reset snapshot omitted the explicit stopped word", restored, err)
	}
}

func TestMusicActualWriterObservationsAndRefreshHaveNoSequenceFields(t *testing.T) {
	t.Parallel()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "echo-chamber", Selection: installedStrikeActivities[294].Selection, Scenes: map[int]int32{1: 80},
	})
	command, err := primaryMusicCommand(0xde6a20d5, "ms_music", 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.projectStoryCommands(t.Context(), "typed-music-authority", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	observations := trial.MusicObservations()
	if len(observations) != 1 || observations[0].Key != (StorySensorKey{0xde6a20d5, 11, 11}) ||
		!reflect.DeepEqual(observations[0].State.Arguments, []uint32{2}) || observations[0].Refresh || len(trial.Observations()) != 0 {
		t.Fatal("actual writer mixed or lost Family11 authority", observations, trial.Observations())
	}
	observations[0].State.Arguments[0] = 0
	if trial.MusicObservations()[0].State.Arguments[0] != 2 {
		t.Fatal("music observation exposes the recorder's mutable vector")
	}
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	refreshed := trial.MusicObservations()[mark:]
	if len(refreshed) != 1 || !refreshed[0].Refresh || !reflect.DeepEqual(refreshed[0].State.Arguments, []uint32{2}) {
		t.Fatal("actual refresh omitted or restarted typed music authority", refreshed)
	}
}
