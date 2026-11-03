package bap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func strangerPlayerTokenCommand(t *testing.T, commands []storySensorCommand) storySensorCommand {
	t.Helper()
	var result storySensorCommand
	count := 0
	for _, command := range commands {
		if command.PlayerTokens == nil {
			continue
		}
		key, err := command.sensorKey("a-strangers-call")
		if err != nil || command.Role != 1 || key != (StorySensorKey{storyCommonRegistry, 12, 5}) {
			t.Fatal("interaction authorization did not target the current primary player", command, key, err)
		}
		result, count = command, count+1
	}
	if count != 1 {
		t.Fatalf("phase published %d primary player token updates, want one", count)
	}
	return result
}

func TestAStrangersCallPhasePlayerTokensMatchInstalledFilters(t *testing.T) {
	fixture := strangerFixture(t)
	expected := map[string][]uint32{"academy": {}, "entry_clear": {}, "defense": {}}
	for _, source := range fixture.Interactions {
		id := "conflux"
		if source.Key == "22859cf8" {
			switch source.Index {
			case 30:
				id = "sensor_1"
			case 31:
				id = "sensor_2"
			default:
				t.Fatal("unexpected installed Coast interaction", source)
			}
		}
		expected[id] = []uint32{fixture.word(t, source.Config, source.DefinitionOffset+52)}
	}
	for phase, tokens := range expected {
		t.Run(phase, func(t *testing.T) {
			commands, err := aStrangersCallObjective(phase)
			if err != nil {
				t.Fatal(err)
			}
			command := strangerPlayerTokenCommand(t, commands)
			if !reflect.DeepEqual(*command.PlayerTokens, tokens) {
				t.Fatal("phase tokens differ from the installed object filter", *command.PlayerTokens, tokens)
			}
		})
	}
	finished, err := aStrangersCallPopulation("finished")
	if err != nil {
		t.Fatal(err)
	}
	if tokens := strangerPlayerTokenCommand(t, finished).PlayerTokens; len(*tokens) != 0 {
		t.Fatal("outro retained an interaction authorization", *tokens)
	}
	if commands, err := aStrangersCallObjective("inactive"); err == nil || len(commands) != 0 {
		t.Fatal("unknown phase published interaction authority", commands, err)
	}
}

func TestAStrangersCallPhaseTokensPreservePlayerAndRetryWholeWrite(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	key := StorySensorKey{storyCommonRegistry, 12, 5}
	live := initialPlayerSensorState(0x2000000011f35ec8)
	live.LevelMetric = 40
	live.Core = PlayerCore{ContentOrdinal: 13, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.Adjustments = []PlayerAdjustment{{Unknown00: 3, Unknown04: 4}}
	live.ObjectTokens = []uint32{0xdeadbeef}
	core := &selectedAccountCore{Catalog: "a-strangers-call", Role: SelectedAccountPrimaryStream,
		PlayerCharacterKey: live.CharacterKey, Story: &storyMissionState{Kind: "a-strangers-call"},
		Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 77, PlayerState: &live}}}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "a-strangers-call"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := aStrangersCallObjective("sensor_1")
	if err != nil {
		t.Fatal(err)
	}
	strangerPlayerTokenCommand(t, commands)
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "sensor-1-owned-publication", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("control did not fail through the actual partial transport write", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["sensor-1-owned-publication"] {
		t.Fatal("partial write acknowledged the phase", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "sensor-1-owned-publication", commands) }()
	retried := nextStoryBatch(t, ctx, session)
	if len(retried.messages) != len(failed.messages) {
		t.Fatal("retry changed the frozen whole phase batch")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retried.messages[index].payload) || message.context != retried.messages[index].context {
			t.Fatal("retry changed the frozen player/objective publication", index)
		}
	}
	if err := finishStoryBatch(session, retried); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	current := core.MissionAuthority[key].(missionPlayerState).PlayerSensorState
	if current.LevelMetric != live.LevelMetric || current.Core != live.Core || current.CharacterKey != live.CharacterKey ||
		!reflect.DeepEqual(current.Adjustments, live.Adjustments) || core.Senses[key].Sequence != 77 ||
		!reflect.DeepEqual(*core.Senses[key].PlayerState, live) {
		t.Fatal("token update replaced current identity, Ready, sequence or player observations")
	}
	if !reflect.DeepEqual(current.ObjectTokens, []uint32{0x6c824792}) ||
		!activity.storyApplied["sensor-1-owned-publication"] || len(activity.storyPending) != 0 {
		t.Fatal("successful whole-write receipt did not publish the exact first-console token", current.ObjectTokens)
	}
	if err := activity.projectStoryCommands(ctx, "sensor-1-owned-publication", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate phase resent acknowledged authority", err)
	}
}

func TestAStrangersCallReconnectPublishesOnlyEarnedPhaseTokensAfterReady(t *testing.T) {
	selection := DirectorSelection{0xcaa57e48, directorActivityTypeStory}
	definition := activityDefinitions[selection]
	adapter := *definition.Mission
	definition.Mission = &adapter
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", adapter.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: selection, Definition: definition.Global,
		Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	scene, err := destinationPackageScene(core.Catalog, 160)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
	session.towerBubble.current = &bubbleReference{Index: 160, Ordinal: 1, Hash: EmptyDefinitionHash}
	activity := &activityInstance{kind: definition.Kind, selection: selection, policy: &definition,
		game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	var projectedTokens []uint32
	publications := 0
	adapter.Project = func(_ context.Context, _ *activityInstance, command game.Command, state map[string]any) error {
		commands, err := aStrangersCallEffects(command, state)
		if err != nil {
			return err
		}
		missionPolicyRecords(t, core, commands)
		for _, sensor := range commands {
			if sensor.PlayerTokens != nil {
				projectedTokens = append([]uint32{}, (*sensor.PlayerTokens)...)
				publications++
			}
		}
		return nil
	}
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 20, Unknown08: true, Unknown09: true}
	key := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	if err := activity.ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil {
		t.Fatal(err)
	}
	before := runtime.Snapshot().State
	if !reflect.DeepEqual(projectedTokens, []uint32{0x6c824792}) || before["phase"] != "sensor_1" {
		t.Fatal("first native-ready phase omitted console1 authorization", projectedTokens, before)
	}
	// This is a policy regression, not a native interaction claim. Earn the
	// ordered first-console event through the same runtime before reconnecting.
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "console-1", Type: "strike.interaction",
		Data: map[string]any{"name": "sensor_1", "scene": "coast", "epoch": before["sceneEpoch"],
			"observationEpoch": before["observationEpoch"], "sequence": 2}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(projectedTokens, []uint32{0x6c824791}) {
		t.Fatal("accepted first console retained its old token", projectedTokens)
	}
	if err := adapter.Resume(t.Context(), activity, "fresh-primary"); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	count := publications
	core.Senses = nil
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil || publications != count {
		t.Fatal("reconnect published authorization before a fresh player", err)
	}
	player.Core.Unknown09 = false
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 3, PlayerState: &player}}
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil || publications != count {
		t.Fatal("Ready without Started republished authorization", err)
	}
	player.Core.Unknown09 = true
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil {
		t.Fatal(err)
	}
	after := runtime.Snapshot().State
	if publications != count+1 || !reflect.DeepEqual(projectedTokens, []uint32{0x6c824791}) ||
		after["phase"] != "sensor_2" || after["sensor1Complete"] != true || after["sensor2Complete"] == true ||
		after["observationEpoch"] != float64(1) {
		t.Fatal("fresh reconnect lost the earned console or authorized another phase", fmt.Sprint(after), projectedTokens)
	}
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil || publications != count+1 {
		t.Fatal("duplicate fresh Ready repeated phase token publication", err)
	}
}
