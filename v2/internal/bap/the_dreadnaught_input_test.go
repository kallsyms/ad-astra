package bap

import (
	"context"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The observations below are complete encoded native F4 schemas through the
// normal definition's Input wrapper. They are protocol fixtures, not a claim
// that a native core has already been allocated or destroyed in mission272.
func TestTheDreadnaughtNormalInputRequiresRequestedCurrentLiveBoundCoreDeath(t *testing.T) {
	t.Parallel()
	definition := theDreadnaughtDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	trial := newEarnedCheckpointTrial(t, definition, theDreadnaughtSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true,
		newSessionCryptoFromPlaintext(sessionPlaintext())
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-main.outbound:
				err := main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-writerDone })
	if _, err := main.resourceActivity.selectActivity(theDreadnaughtSelection); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: definition.Kind, selection: theDreadnaughtSelection,
		policy: &definition, game: trial.runtime}
	main.activity = activity
	session, join := admitGeneratedMissionForTest(t, main, "core-primary", theDreadnaughtSelection)
	session.lifetime, session.outbound = ctx, make(chan outboundBatch, 8)
	activity.sockets[0], session.activity = session, activity
	runCheckpointExpiryRequest(t, session, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := session.selectedCore
	scene, err := destinationPackageScene("the-dreadnaught", 72)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal("ordinary cold constructor failed", err)
	}
	core.ClientSceneInitialized = true
	core.Story.Ready, core.Story.Started = true, true
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 9, Unknown08: true, Unknown09: true}
	playerKey := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 2, PlayerState: &player}}
	session.selectedCoreOwned, session.restorationSocket = true, 1
	session.resourceJoinGeneration = 3
	session.towerBubble.active = true
	session.towerBubble.current = &bubbleReference{Index: 72, Ordinal: 1, Hash: EmptyDefinitionHash}
	key := StorySensorKey{theDreadnaughtMission, 4, 10}
	core.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 3,
		Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
	var projected []storySensorCommand
	adapter.Project = func(_ context.Context, _ *activityInstance, command game.Command, state map[string]any) error {
		commands, err := theDreadnaughtEffects(command, state)
		projected = append(projected, commands...)
		return err
	}
	sequence := uint32(10)
	input := func(generation int32, live bool, values []StoryValue) {
		t.Helper()
		sequence++
		body := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: generation, Enabled: live,
			Sequence: sequence, Values: values})
		decoded, err := DecodeStorySense(body)
		if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key {
			t.Fatal("complete encoded F4 lost its exact core identity", err)
		}
		request := NewSelectedAccountRequest(join.ServiceToken, SAKind06, body, 0)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		if err := adapter.Input(ctx, activity, session, request); err != nil {
			t.Fatal(err)
		}
	}
	dead := []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
	coreDead := func() bool { return theDreadnaughtCoreFlag(trial.runtime.Snapshot().State, "coreDead", "breech") }
	key = StorySensorKey{theDreadnaughtMission, 4, 12}
	core.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 3,
		Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
	trial.send("strike.ghost-link", map[string]any{"name": "scan:wall", "authorityRevision": 1,
		"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	input(3, false, dead)
	if theDreadnaughtCoreFlag(trial.runtime.Snapshot().State, "coreDead", "wall") || len(projected) != 0 {
		t.Fatal("scanned but never-live cold getter credited a core")
	}
	key = StorySensorKey{theDreadnaughtMission, 4, 10}
	input(3, false, dead) // Cold, never live; also not scanned.
	input(3, true, dead)
	input(3, false, dead) // Valid getter before scan cannot credit the core.
	if coreDead() || len(projected) != 0 {
		t.Fatal("cold or pre-scan native getter credited core destruction")
	}
	trial.send("strike.ghost-link", map[string]any{"name": "scan:breech", "authorityRevision": 1,
		"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	input(2, false, dead)
	input(3, false, nil)
	input(3, false, append(dead, dead...))
	if coreDead() || len(projected) != 0 {
		t.Fatal("stale generation, missing getter or ambiguous duplicate getter credited the core")
	}
	input(3, false, dead)
	if !coreDead() || len(projected) == 0 || trial.runtime.Snapshot().State["phase"] != "cores" {
		t.Fatal("normal Input did not admit one current scanned live-to-dead core", trial.runtime.Snapshot().State)
	}
	count := len(projected)
	input(3, false, dead)
	if len(projected) != count {
		t.Fatal("repeated bound death projected another earned core withdrawal")
	}
}
