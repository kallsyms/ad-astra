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

func TestStoppedSequenceInitialCommandsRequireExactPrimarySources(t *testing.T) {
	t.Parallel()
	scene, err := destinationPackageScene("restoration", activityDefinitions[restorationActivity].Global.InitialInsertion)
	if err != nil {
		t.Fatal(err)
	}
	const registry = uint32(0x0de80b0d)
	const name = "seq_m_intro"
	definition, err := scene.sensorNamed("0de80b0d", name, 5)
	if err != nil {
		t.Fatal(err)
	}
	commands, err := stoppedSequenceInitialCommands(scene, registry, name)
	if err != nil || len(commands) != 1 || !reflect.DeepEqual(commands[0], stopSequenceCommand(registry, name)) {
		t.Fatal("registered primary sequence could not receive a targeted stopped constructor", commands, err)
	}
	for _, mutate := range []func(*SensorInitialDefinition){
		func(definition *SensorInitialDefinition) { definition.ResourceGroups = []uint8{1} },
		func(definition *SensorInitialDefinition) { definition.AuthSchema = nil },
		func(definition *SensorInitialDefinition) { definition.AuthSchema = resourcePointer("808007d9") },
		func(definition *SensorInitialDefinition) { definition.SenseSchema = resourcePointer("80800387") },
		func(definition *SensorInitialDefinition) { definition.Key = "12345678" },
		func(definition *SensorInitialDefinition) { definition.Variant = 4 },
	} {
		changed := definition
		mutate(&changed)
		if _, err := stoppedSequenceInitialCommands(packageSceneDefinition{Sensors: []SensorInitialDefinition{changed}}, registry, name); err == nil {
			t.Fatal("invalid source received sequence authority", changed)
		}
	}
	for _, names := range [][]string{{"missing"}, {name, name}, {""}} {
		if _, err := stoppedSequenceInitialCommands(scene, registry, names...); err == nil {
			t.Fatal("missing or ambiguous source accepted", names)
		}
	}
	if _, err := stoppedSequenceInitialCommands(packageSceneDefinition{Sensors: []SensorInitialDefinition{definition, definition}}, registry, name); err == nil {
		t.Fatal("duplicate registration accepted")
	}
}

func TestMissionSequenceCommandsKeepAgeAndFreezeStopStartRetry(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	activity := &activityInstance{kind: "restoration", id: t.Name()}
	main.activity = activity
	session, request := admitGeneratedMissionForTest(t, main, "presentation-primary", restorationActivity)
	if err := session.attachGeneratedMission(activity.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := session.publishSelectedAccountCore(request); err != nil {
		t.Fatal(err)
	}
	core := session.selectedCore
	_, world := core.publicationGameplayClock()
	clock, err := newGameplayClock(world, 800)
	if err != nil {
		t.Fatal(err)
	}
	core.commitGameplayClock(clock)
	session.towerBubble.restoreSensorClock(sensorClockState{Sequence: 50000, Frame: 50000, At: time.Now()})
	arguments := []uint32{7}
	update := primarySequenceCommand(0x0de80b0d, "seq_m_intro", 0, arguments...)
	arguments[0] = 99 // Caller-owned tables cannot mutate a queued cue.
	key, err := update.sensorKey(core.Catalog)
	if err != nil {
		t.Fatal(err)
	}
	// This declared prior-playing fixture isolates the native marker/clock
	// contract. It does not claim these argument values are retail music policy.
	core.MissionAuthority[key] = SequenceSensorState{StartTick: 900, Marker: 0, Arguments: []uint32{3}, Source: nullSensorReference()}
	commands := []storySensorCommand{update, stopSequenceCommand(key.Key, update.Name), primarySequenceCommand(key.Key, update.Name, 0, 7)}
	connection := &storyPartialWriteConn{fail: true}
	session.conn, session.cryptoReady = connection, true
	session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	session.outbound = make(chan outboundBatch, 1)
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "cue-event", commands) }()
	first := nextStoryBatch(t, ctx, session)
	rows := feedbackBatchRows(t, first)
	if len(rows) != 3 {
		t.Fatal("same-controller update, stop and start lost application boundaries", len(rows))
	}
	var finalStart int32
	for index, row := range rows {
		stream, _, header, _ := admissionStreamForTest(t, row.Body)
		found, board := false, false
		for _, record := range stream.Records {
			if record.Key == core.scoreboardSensorKey() {
				board = true
			}
			if record.Key != key {
				continue
			}
			found = true
			expected := SequenceSensorState{Marker: 0, StartTick: 900, Arguments: []uint32{7}, Source: nullSensorReference()}
			if index == 1 {
				expected.Marker, expected.StartTick = SequenceStoppedMarker, -1
			} else if index == 2 {
				expected.StartTick = int32(header - 1)
				finalStart = expected.StartTick
			}
			assertPublicSequenceAuthority(t, record.initialSensorRecord, expected)
			if bitAt(record.Data, 0) != 1 {
				t.Fatal("complete sequence authority omitted native schema reset")
			}
		}
		if !found || !board {
			t.Fatal("sequence stage lost its exact controller or world clock companion", index)
		}
	}
	if err := finishStoryBatch(session, first); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	plan := activity.storyPending["cue-event"]
	if plan == nil || activity.storyApplied["cue-event"] || plan.batches[0].receipt.written.Load() {
		t.Fatal("partial write acquired a whole-write receipt")
	}
	if committed, _ := core.publicationGameplayClock(); committed != clock {
		t.Fatal("failed cue burst committed world progress")
	}
	connection.fail = false
	session.towerBubble.restoreSensorClock(sensorClockState{Sequence: 60000, Frame: 60000, At: time.Now()})
	go func() { done <- activity.projectStoryCommands(ctx, "cue-event", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	for index, row := range feedbackBatchRows(t, retry) {
		if !bytes.Equal(row.Body, rows[index].Body) {
			t.Fatal("retry resampled or reordered an uncertain stop/start burst", index)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !activity.storyApplied["cue-event"] || len(activity.storyPending) != 0 || core.MissionAuthority[key].(SequenceSensorState).StartTick != finalStart {
		t.Fatal("successful retry lost final sampled authority or durable delivery")
	}
	if err := activity.projectStoryCommands(ctx, "cue-event", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate intent replayed the sequence burst", err)
	}
}
