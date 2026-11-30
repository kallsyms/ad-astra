package bap

import (
	"bytes"

	"context"

	"errors"
	"fmt"
	"io"

	"testing"
	"time"
)

func silentFangRegisterForTest(t *testing.T) {
	t.Helper()
	previous, existed := activityDefinitions[silentFangSelection]
	activityDefinitions[silentFangSelection] = silentFangDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[silentFangSelection] = previous
		} else {
			delete(activityDefinitions, silentFangSelection)
		}
	})
}

func TestSilentFangAllActualColdConstructorsStayOnDeclaredMap(t *testing.T) {
	silentFangRegisterForTest(t)
	d := silentFangDefinition()
	scenes, err := silentFangSpec().resolve()
	if err != nil || len(scenes) != 22 {
		t.Fatal("complete own scene resolution", len(scenes), err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: silentFangSelection,
				Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			body, err := core.destinationSensorSnapshot(index, true)
			if err != nil {
				t.Fatal(err)
			}
			records, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, record := range records.Records {
				if record.Key != (StorySensorKey{storyCommonRegistry, 16, 3}) {
					continue
				}
				found = true
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial ||
					life.SpawnOverrideSlice != -1 {
					t.Fatal("cold constructor published another scene/readiness/checkpoint", life, err)
				}
			}
			if !found {
				t.Fatal("cold lifetime authority absent")
			}
		})
	}
}

// Current96/Ordinal96 is constructed from the source slice and the established
// world tuple convention. Player content ordinal12 is a separate field. No
// original217 native Current or readiness capture is claimed by this fixture.
func silentFangCurrentRequest(join SelectedAccountRequest) SelectedAccountRequest {
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 96, Index: 96, Hash: silentFangInitialSpawn, Kind: 1, Mode: 0,
	}}})
	return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
}

func TestSilentFangOrdinaryOuterAdmissionWaitsForStarted(t *testing.T) {
	silentFangRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(silentFangSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, silentFangSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "fang-primary", 217)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, silentFangCurrentRequest(join))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 1, true, false))
	current := primary.towerBubble.current
	if current == nil || current.Index != 96 || current.Ordinal != 96 || core.Story.Started ||
		activity.game.Snapshot().State["phase"] != "loading" ||
		core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).Phase != ActivityLifetimeReady {
		t.Fatal("actual outer handler confused world ordinal with F12 or bypassed Started")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 2, true, true))
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "divide" ||
		activity.game.Snapshot().State["phase"] != "reach-breach" {
		t.Fatal("ordinary Started did not admit own reconstructed Divide")
	}
}

func TestSilentFangHighwayCheckpointProjectionHasSceneAndProgressFences(t *testing.T) {
	for _, scene := range []string{"divide", "breach", "route-2", "highway"} {
		for _, earned := range []bool{false, true} {
			commands, err := silentFangObjectiveCommands("final-wave", map[string]any{"scene": scene, "highwayReached": earned})
			if err != nil {
				t.Fatal(err)
			}
			life := commands[0].State.(ActivityLifetimeState)
			if scene == "highway" && earned {
				if life.SpawnOverrideSlice != 112 || life.SpawnGroupName != silentFangHighwaySpawn {
					t.Fatal("earned checkpoint lost its source spawn", life)
				}
			} else if life.SpawnOverrideSlice != -1 {
				t.Fatal("Vault-style cross-scene override regression", scene, earned, life)
			}
		}
	}
}

func TestSilentFangWholeWriteFailureRetainsFrozenPopulationRetry(t *testing.T) {
	silentFangRegisterForTest(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	d := silentFangDefinition()
	scene, err := destinationPackageScene(d.Catalog, 112)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: silentFangSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: d.Kind}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := silentFangPopulation("wave-1", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "fang-wave", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	receipt := failed.messages[0].missionPublication
	if receipt == nil || receipt.written.Load() {
		t.Fatal("reserved quota was treated as written")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["fang-wave"] || receipt.written.Load() {
		t.Fatal("failed write committed", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "fang-wave", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(retry.messages) != len(failed.messages) {
		t.Fatal("retry changed whole-write shape")
	}
	for i := range retry.messages {
		if retry.messages[i].context != failed.messages[i].context || !bytes.Equal(retry.messages[i].payload, failed.messages[i].payload) {
			t.Fatal("retry regenerated population authority", i)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied["fang-wave"] {
		t.Fatal("successful retry did not commit", err)
	}
	if err := activity.projectStoryCommands(ctx, "fang-wave", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("committed effect resent", err)
	}
}
