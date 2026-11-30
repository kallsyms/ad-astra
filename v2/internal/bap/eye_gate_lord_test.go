package bap

import (
	"bytes"
	"context"

	"errors"

	"io"

	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEyeGateLordScanTokenPreservesPlayerAndFrozenRetry(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	key := StorySensorKey{storyCommonRegistry, 12, 5}
	live := initialPlayerSensorState(0x2000000011f35ec8)
	live.LevelMetric = 40
	live.Core = PlayerCore{ContentOrdinal: 4, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.Adjustments = []PlayerAdjustment{{Unknown00: 3, Unknown04: 4}}
	live.ObjectTokens = []uint32{0xdeadbeef}
	core := &selectedAccountCore{Catalog: "eye-of-a-gate-lord", Role: SelectedAccountPrimaryStream,
		PlayerCharacterKey: live.CharacterKey, Story: &storyMissionState{Kind: "eye-of-a-gate-lord"},
		Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 77, PlayerState: &live}}}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "eye-of-a-gate-lord"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := gateLordObjectiveCommands("scan-node", map[string]any{
		"scene": "citadel", "clearedGroups": map[string]any{"conflux-guards": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "earned-conflux-scan", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("whole-write control did not fail", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["earned-conflux-scan"] {
		t.Fatal("failed scan publication acknowledged the gate", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "earned-conflux-scan", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(retry.messages) != len(failed.messages) {
		t.Fatal("retry changed frozen message count")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
			t.Fatal("retry changed frozen authority bytes", index)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	current := core.MissionAuthority[key].(missionPlayerState).PlayerSensorState
	if current.CharacterKey != live.CharacterKey || current.Core != live.Core || current.LevelMetric != live.LevelMetric ||
		!reflect.DeepEqual(current.Adjustments, live.Adjustments) || core.Senses[key].Sequence != 77 ||
		!reflect.DeepEqual(*core.Senses[key].PlayerState, live) || !reflect.DeepEqual(current.ObjectTokens, []uint32{gateLordScanToken}) {
		t.Fatal("scan token replaced native identity, readiness or player observation")
	}
	if err := activity.projectStoryCommands(ctx, "earned-conflux-scan", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("acknowledged scan resent its authority", err)
	}
}

func gateLordScanIncidentRequest(t *testing.T, session *Session, target, serial uint32) SelectedAccountRequest {
	t.Helper()
	character := session.selectedCore.Join.Identity.CharacterKey
	var payload SchemaBitWriter
	if err := (SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: character}}).write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := (SensorIncidentPlayer{CharacterKey: character}).write(&payload); err != nil {
		t.Fatal(err)
	}
	payload.WriteUint(uint64(target), 32)
	for range 4 {
		payload.WriteUint(0, 32)
	}
	body, err := (StoryIncident{Events: []uint16{2805}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil || !interaction.ownedBy(character) || interaction.Target != target || interaction.Header.Serial != serial {
		t.Fatal("encoded interaction did not retain the owned native schema", err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)
}

func TestEyeGateLordPublicScanBindsThroughNormalAdmission(t *testing.T) {
	gateLordTestDefinition(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	primary, join := admitTriggerReporter(t, main, "gate-lord-primary", 190)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 24, 0x2ea8fb98))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 2, true, true))
	world, worldJoin := admitTriggerReporter(t, main, "gate-lord-citadel-world", 191)
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, world, movieCurrentRequest(worldJoin, 32, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 32, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "citadel" {
		t.Fatal("public Current and Ready-only admitted the mission scene")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 4, true, true))
	if world.activity != activity || world.restorationSocket != 2 || activity.sockets[1] != world ||
		world.selectedCore.Catalog != "venus_world" || world.selectedCore.Role != SelectedAccountCurrentWorldStream {
		t.Fatal("normal public C03/Current did not acquire the exact reporter socket")
	}
	state := activity.game.Snapshot().State
	if state["scene"] != "citadel" || state["phase"] != "clear-conflux" {
		t.Fatal("normal public scene admission did not arm the conflux guard", state)
	}

	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "trusted-conflux-quota", Type: "strike.squad", Data: map[string]any{
		"name": "conflux-guards", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": []int{1, 2}, "consumedByTemplate": []int{1, 2},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	objectKey := StorySensorKey{gateLordCitadel, 4, 41}
	if _, exists := primary.selectedCore.MissionAuthority[objectKey]; exists {
		t.Fatal("primary acquired public object authority")
	}
	object, ok := world.selectedCore.MissionAuthority[objectKey].(ObjectInitialState)
	if !ok || !object.Enabled || object.Generation <= 0 ||
		!reflect.DeepEqual(primary.selectedCore.MissionAuthority[primary.selectedCore.primaryPlayerSensorKey()].(missionPlayerState).ObjectTokens, []uint32{gateLordScanToken}) {
		t.Fatal("earned scan did not publish public object and exact primary token")
	}
	runTriggerAdmissionRequest(t, primary, gateLordScanIncidentRequest(t, primary, gateLordScanToken, 1))
	runTriggerAdmissionRequest(t, world, gateLordScanIncidentRequest(t, world, gateLordScanToken+1, 2))
	if activity.game.Snapshot().State["scanned"] == true {
		t.Fatal("wrong source transport or target admitted the scan")
	}
	runTriggerAdmissionRequest(t, world, gateLordScanIncidentRequest(t, world, gateLordScanToken, 3))
	if activity.game.Snapshot().State["scanned"] != true {
		scenes, err := eyeGateLordSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		_, _, admitted := activity.authoredStrikeWorldObservationScene(world, scenes)
		wire := world.restorationWire()
		state := activity.game.Snapshot().State
		t.Fatalf("correct encoded public scan did not reach mission policy: scene=%v phase=%v primaryAdmitted=%v worldInitialized=%v pending=%v handoff=%v purge=%v current=%v",
			state["scene"], state["phase"], admitted, world.selectedCore.ClientSceneInitialized, wire.pendingScene != nil, wire.handoff, wire.purgeReceived, wire.current.Index)
	}
	if tokens := primary.selectedCore.MissionAuthority[primary.selectedCore.primaryPlayerSensorKey()].(missionPlayerState).ObjectTokens; len(tokens) != 0 {
		t.Fatal("earned scan left a stale player token", tokens)
	}
}

func gateLordTestDefinition(t *testing.T) activityDefinition {
	t.Helper()
	definition := eyeGateLordDefinition()
	old, present := activityDefinitions[eyeGateLordSelection]
	activityDefinitions[eyeGateLordSelection] = definition
	t.Cleanup(func() {
		if present {
			activityDefinitions[eyeGateLordSelection] = old
		} else {
			delete(activityDefinitions, eyeGateLordSelection)
		}
	})
	return definition
}
