package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func saberMineCapturedRequests(t *testing.T, session *Session) map[int]SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261010-saber-mine-scene-handoff/native-mine-handoff.json")
	if err != nil {
		t.Fatal(err)
	}
	if digest := sha256.Sum256(data); hex.EncodeToString(digest[:]) != "7a63417f55536ae81abd5bc12debc354da5c53f5b0e92b43f24d3ab7d7fe5fdf" {
		t.Fatal("independent Mine handoff fixture changed")
	}
	var fixture struct {
		Packets []struct {
			Frame         int
			Kind          SelectedAccountKind
			UnknownHeader uint32
			Body          string `json:"body_hex"`
			Size          int    `json:"body_bytes"`
			Hash          string `json:"body_sha256"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	requests := make(map[int]SelectedAccountRequest)
	for _, packet := range fixture.Packets {
		body, err := hex.DecodeString(packet.Body)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(body)
		if len(body) != packet.Size || hex.EncodeToString(digest[:]) != packet.Hash {
			t.Fatal("captured schema body changed", packet.Frame)
		}
		request, err := ParseSelectedAccountEnvelope(NewSelectedAccountRequest(session.serviceToken, packet.Kind, body, packet.UnknownHeader).Marshal())
		if err != nil {
			t.Fatal(err)
		}
		requests[packet.Frame] = request
	}
	if len(requests) != 7 {
		t.Fatal("missing captured source Ready or crossing records")
	}
	return requests
}

// This is ordinary installed285 admission, without the private earned-restore
// flag/helper. Earlier Warsat and Scan policy is exercised by normal script
// events; the independent schema bytes then drive the real crossing handler.
func runSaberMineRequest(t *testing.T, session *Session, request SelectedAccountRequest) {
	t.Helper()
	wait, cancel := context.WithTimeout(session.lifetime, 10*time.Second)
	defer cancel()
	session.conn, session.cryptoReady, session.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- session.handleGeneratedStory(session.lifetime, request) }()
	for {
		select {
		case batch := <-session.outbound:
			err := session.writeMessages(batch.messages)
			if batch.done != nil {
				batch.done <- err
			}
			if err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return
		case <-wait.Done():
			t.Fatal(wait.Err())
		}
	}
}

func saberMineHandoffTrial(t *testing.T) (*Session, map[int]SelectedAccountRequest) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	ctx, cancel := context.WithCancel(t.Context())
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	mainWriterDone := make(chan struct{})
	go func() {
		defer close(mainWriterDone)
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
	t.Cleanup(func() { cancel(); <-mainWriterDone })
	selection := installedStrikeActivities[285].Selection
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 4321, selection); err != nil {
		t.Fatal(err)
	}
	session, join := admitGeneratedMissionForTest(t, main, "mine-primary", selection)
	session.lifetime, session.outbound = ctx, make(chan outboundBatch, 8)
	t.Cleanup(func() {
		cancel()
		session.mu.Lock()
		session.stopSensorIdle()
		if session.selectedCore != nil {
			session.selectedCore.Publication.stop()
		}
		session.mu.Unlock()
	})
	runSaberMineRequest(t, session, join)
	runSaberMineRequest(t, session, NewSelectedAccountRequest(session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	initial := bubbleReference{Ordinal: 88, Index: 88, Hash: session.selectedCore.Definition.InitialSpawnHash, Kind: 1}
	runSaberMineRequest(t, session, postResetPreloadRequest(session, worldAuthority{Current: &worldReference{bubbleReference: initial}, State: resourcePointer(int8(5))}))
	// Ordinary startup precedes the independent source15 stream. Sequence0 is
	// an explicit earlier baseline, leaving captured source sequences1..3 intact.
	runSaberMineRequest(t, session, startupPlayerSensorRequest(t, join, session.selectedCore.primaryPlayerSensorKey(), 11, 0, true, true))
	current := phaseSceneReferenceForTest(t, session.selectedCore.Catalog, 120)
	runSaberMineRequest(t, session, postResetPreloadRequest(session, worldAuthority{Current: &worldReference{bubbleReference: current}, State: resourcePointer(int8(5))}))
	requests := saberMineCapturedRequests(t, session)
	// These two actual source records are necessary: new map Ready alone does
	// not establish an earlier mission startup or erase its publication fence.
	for _, frame := range []int{324, 351} {
		runSaberMineRequest(t, session, requests[frame])
	}
	activity := main.missionInstance()
	trial := &earnedCheckpointTrial{t: t, runtime: activity.game, activity: fallenSaberDefinition(), spec: fallenSaberSpec(), serial: 100}
	trial.send("strike.object", map[string]any{"name": "warsat_ghost", "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	trial.send("strike.monitor", map[string]any{"name": "warsat_ring", "count": 1, "atUnixMilli": 1000})
	trial.send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
	trial.send("strike.ghost-link", map[string]any{"name": "shore_ghost", "restartRevision": 1,
		"authorityRevision": 1, "scanning": false, "normalizedProgress": 1.05})
	runSaberMineRequest(t, session, NewSelectedAccountRequest(session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	state := activity.game.Snapshot().State
	if state["scene"] != "warsat" || state["phase"] != "reach_bunker" || state["shoreScanComplete"] != true {
		t.Fatal("ordinary source baseline did not earn the preceding scan", state)
	}
	for _, frame := range []int{4478, 4482, 4484} {
		runSaberMineRequest(t, session, requests[frame])
	}
	wire := session.restorationWire()
	if wire.pendingScene == nil || wire.pendingDestinationScene == nil || wire.pendingDestinationScene.index != 120 || wire.purgeReceived {
		t.Fatal("captured State4 did not retain the independently reproduced source demand")
	}
	return session, requests
}

func TestSaberMineCapturedHandoffRetiresDeliveredSourceDemand(t *testing.T) {
	session, requests := saberMineHandoffTrial(t)
	runSaberMineRequest(t, session, requests[4488])
	if session.restorationWire().pendingScene != nil || session.restorationWire().current.Index != 128 {
		t.Fatal("delivered Mine snapshot retained obsolete Warsat demand")
	}
	runSaberMineRequest(t, session, requests[4495])
	state := session.activity.game.Snapshot().State
	if state["scene"] != "bunker" || state["phase"] != "bunker_defense" {
		t.Fatal("actual Ready16 did not start the Mine encounter", state)
	}
}

func TestSaberMineFailedWriteRetainsDemandUntilFrozenRetry(t *testing.T) {
	session, requests := saberMineHandoffTrial(t)
	pending := session.restorationWire().pendingDestinationScene
	ctx, cancel := context.WithTimeout(session.lifetime, 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- session.handleGeneratedStory(ctx, requests[4488]) }()
	batch := nextStoryBatch(t, ctx, session)
	frozen := feedbackBatchRows(t, batch)
	if session.restorationWire().pendingDestinationScene != pending {
		t.Fatal("Mine preparation retired the source before delivery")
	}
	session.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(session, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("missing real writer failure", err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if session.restorationWire().pendingDestinationScene != pending {
		t.Fatal("failed write retired source demand")
	}
	// A Ready record cannot cross the retained publication fence.
	if err := session.activity.policy.Mission.Input(ctx, session.activity, session, requests[4495]); err != nil {
		t.Fatal(err)
	}
	if session.activity.game.Snapshot().State["phase"] != "reach_bunker" {
		t.Fatal("undelivered Mine allowed gameplay admission")
	}
	session.conn = &storyPartialWriteConn{}
	if err := session.writeMessages(batch.messages); err != nil {
		t.Fatal(err)
	}
	if session.restorationWire().pendingScene != nil {
		t.Fatal("identical frozen write did not retire source demand")
	}
	if retry := feedbackBatchRows(t, batch); len(retry) != len(frozen) {
		t.Fatal("frozen row count changed")
	} else {
		for i := range retry {
			if !bytes.Equal(retry[i].Marshal(), frozen[i].Marshal()) {
				t.Fatal("retry changed frozen scene bytes")
			}
		}
	}
	runSaberMineRequest(t, session, requests[4495])
	if session.activity.game.Snapshot().State["phase"] != "bunker_defense" {
		t.Fatal("delivered frozen retry did not permit Ready16")
	}
}

func destinationSupersessionTestSession() *Session {
	core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, VisitedScenes: make(map[int32]bool)}
	session := &Session{selectedCore: core, resourceJoinGeneration: 1, serviceToken: [8]byte{1},
		conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	wire := session.restorationWire()
	wire.current = &bubbleReference{Index: 120, Ordinal: 120, Hash: 1}
	core.PhaseScenes.observeCurrent(*wire.current)
	wire.handoff = true
	destinationSceneRows(core, wire, session.serviceToken, 120, true, []byte{0xaa})
	return session
}

func TestDestinationSceneSupersessionPublicationBoundaries(t *testing.T) {
	for _, name := range []string{"committed", "purge_already_received", "same_scene", "preload", "legacy", "changed_current", "changed_hash", "changed_occurrence", "replaced_demand", "replaced_core", "replaced_generation"} {
		t.Run(name, func(t *testing.T) {
			session := destinationSupersessionTestSession()
			core, wire := session.selectedCore, session.restorationWire()
			pending := wire.pendingDestinationScene
			index, committed := int32(128), true
			if name == "same_scene" {
				index = 120
			}
			if name == "preload" {
				committed = false
			}
			if name == "legacy" {
				wire.setPendingScene([]byte{0xaa})
			}
			if name == "purge_already_received" {
				wire.purgeReceived = true
			}
			wire.current = &bubbleReference{Index: index, Ordinal: index, Hash: 2}
			core.PhaseScenes.observeCurrent(*wire.current)
			rows := session.destinationSceneRowsLocked(session.serviceToken, index, committed, []byte{0xbb})
			if len(rows) != 1 || !bytes.Equal(rows[0].Body, []byte{0xbb}) {
				t.Fatal("new scene burst republished the obsolete source", rows)
			}
			if wire.pendingScene == nil {
				t.Fatal("preparation erased pending scene")
			}
			switch name {
			case "changed_current":
				wire.current.Index = 136
			case "changed_hash":
				wire.current.Hash++
			case "changed_occurrence":
				core.PhaseScenes.occurrence++
			case "replaced_demand":
				wire.pendingDestinationScene = &pendingDestinationScene{index: pending.index}
			case "replaced_core":
				session.selectedCore = &selectedAccountCore{}
			case "replaced_generation":
				session.resourceJoinGeneration++
			}
			receipt := rows[0].missionPublication
			session.commitMissionPublication(receipt)
			wantRetired := name == "committed" || name == "purge_already_received"
			if (wire.pendingScene == nil) != wantRetired {
				t.Fatal("publication crossed scene/demand/admission lifetime", name)
			}
		})
	}
}
