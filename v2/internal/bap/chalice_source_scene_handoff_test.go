package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func chaliceSourceCapturedRequests(t *testing.T, session *Session) map[int]SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261010-chalice-source-scene-handoff/native-source-handoff.json")
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != "9695ce3b679948db68634f0928c13525ae1cdf218928d65ebe3062db927f0f78" {
		t.Fatal("independent Chalice source handoff fixture changed")
	}
	var fixture struct {
		Packets []struct {
			Frame         int
			Side          string
			Kind          SelectedAccountKind
			UnknownHeader uint32 `json:"unknown_header"`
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
			t.Fatal("complete captured schema body changed", packet.Frame)
		}
		if packet.Side != "client" {
			continue
		}
		request, err := ParseSelectedAccountEnvelope(NewSelectedAccountRequest(session.serviceToken, packet.Kind, body, packet.UnknownHeader).Marshal())
		if err != nil {
			t.Fatal(err)
		}
		requests[packet.Frame] = request
	}
	if len(requests) != 5 {
		t.Fatal("missing native C20/C11/State4/Current40/Ready request")
	}
	return requests
}

func runChaliceSourceRequest(t *testing.T, session *Session, request SelectedAccountRequest) {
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

// The normal installed335 admission and actual transport establish the source
// lifetime. Earlier gates use explicit test-only script events; the untouched
// captured crossing bytes then drive the ordinary handler and successful writer.
// No earned-restoration flags, native readiness seeds or physical gate claims.
func chaliceSourceHandoffTrial(t *testing.T) (*Session, map[int]SelectedAccountRequest) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	ctx, cancel := context.WithCancel(t.Context())
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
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
	selection := installedStrikeActivities[335].Selection
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 4321, selection); err != nil {
		t.Fatal(err)
	}
	session, join := admitGeneratedMissionForTest(t, main, "chalice-source-primary", selection)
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
	runChaliceSourceRequest(t, session, join)
	runChaliceSourceRequest(t, session, NewSelectedAccountRequest(session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	initial := phaseSceneReferenceForTest(t, session.selectedCore.Catalog, 112)
	runChaliceSourceRequest(t, session, postResetPreloadRequest(session, worldAuthority{Current: &worldReference{bubbleReference: initial}, State: resourcePointer(int8(5))}))
	runChaliceSourceRequest(t, session, startupPlayerSensorRequest(t, join, session.selectedCore.primaryPlayerSensorKey(), 14, 1, true, true))
	activity := main.missionInstance()
	trial := &earnedCheckpointTrial{t: t, runtime: activity.game, activity: *activity.policy, spec: blightedChaliceSpec(), serial: 100}
	trial.clear("opening-taken-left", "opening-taken-right")
	for lock := 1; lock <= 3; lock++ {
		groups := []string{fmt.Sprintf("hive-thrall-%d", lock), fmt.Sprintf("hive-floor-%d", lock)}
		if lock > 1 {
			groups = append(groups, fmt.Sprintf("hive-upper-%d", lock))
		}
		trial.clear(groups...)
		trial.send("strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", lock), "generation": 4, "authorityGeneration": 4,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	runChaliceSourceRequest(t, session, NewSelectedAccountRequest(session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	state := activity.game.Snapshot().State
	if state["gateComplete"] != true || state["scene"] != "pits" || state["phase"] != "hunt" || state["locksOpened"] != float64(3) {
		t.Fatal("explicit earlier script setup did not earn the source gate", state)
	}
	requests := chaliceSourceCapturedRequests(t, session)
	for _, frame := range []int{4082, 4086, 4088} {
		runChaliceSourceRequest(t, session, requests[frame])
	}
	wire := session.restorationWire()
	if wire.pendingScene == nil || wire.purgeReceived {
		t.Fatal("captured State4 did not retain the source scene demand")
	}
	return session, requests
}

func TestChaliceCapturedSourceHandoffRetiresDeliveredPits(t *testing.T) {
	session, requests := chaliceSourceHandoffTrial(t)
	runChaliceSourceRequest(t, session, requests[4092])
	if session.restorationWire().pendingScene != nil || session.restorationWire().current.Index != 40 {
		t.Fatal("delivered Current40 snapshot retained obsolete Pits demand")
	}
	runChaliceSourceRequest(t, session, requests[4099])
	state := session.activity.game.Snapshot().State
	if state["scene"] != "wormway" || state["phase"] != "hunt" || state["locksOpened"] != float64(3) || state["gateComplete"] != true {
		t.Fatal("actual Ready15 did not preserve earned gates and admit Wormway", state)
	}
}

func TestChaliceCapturedSourceHandoffFailedWriteRetainsFrozenDemand(t *testing.T) {
	session, requests := chaliceSourceHandoffTrial(t)
	before := append([]byte(nil), session.restorationWire().pendingScene...)
	ctx, cancel := context.WithTimeout(session.lifetime, 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- session.handleGeneratedStory(ctx, requests[4092]) }()
	batch := nextStoryBatch(t, ctx, session)
	frozen := feedbackBatchRows(t, batch)
	if !bytes.Equal(session.restorationWire().pendingScene, before) {
		t.Fatal("preparation retired source before delivery")
	}
	session.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(session, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("missing actual partial writer failure", err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if !bytes.Equal(session.restorationWire().pendingScene, before) {
		t.Fatal("failed destination write retired the source demand")
	}
	if err := session.activity.policy.Mission.Input(ctx, session.activity, session, requests[4099]); err != nil {
		t.Fatal(err)
	}
	if session.activity.game.Snapshot().State["scene"] != "pits" {
		t.Fatal("undelivered destination permitted new-scene readiness")
	}
	session.conn = &storyPartialWriteConn{}
	if err := session.writeMessages(batch.messages); err != nil {
		t.Fatal(err)
	}
	if session.restorationWire().pendingScene != nil {
		t.Fatal("byte-identical frozen retry retained obsolete source demand")
	}
	retry := feedbackBatchRows(t, batch)
	if len(retry) != len(frozen) {
		t.Fatal("frozen retry changed row count")
	}
	for index := range retry {
		if !bytes.Equal(retry[index].Marshal(), frozen[index].Marshal()) {
			t.Fatal("frozen retry changed destination bytes")
		}
	}
	runChaliceSourceRequest(t, session, requests[4099])
	if session.activity.game.Snapshot().State["scene"] != "wormway" {
		t.Fatal("successful frozen destination retry did not allow actual Ready15")
	}
}
