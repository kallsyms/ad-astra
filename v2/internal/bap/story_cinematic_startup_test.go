package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The native fixture contains whole schema bodies, without the authentication
// envelope. Only the two C12 character keys are rebound to the fresh test lease;
// the cinematic reference, serial, event and all unknown payload bits stay exact.
func capturedMoonStartup(t *testing.T, token [8]byte, character uint64) map[int]SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261010-story-cinematic-startup/native-moon-startup.json")
	if err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != "363299432e775d9859ad6d5057344633a7f731a58e95506d44eaac4932f20420" {
		t.Fatal("independent native Moon startup fixture changed")
	}
	var fixture struct {
		Packets []struct {
			Frame         int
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
		sum := sha256.Sum256(body)
		if len(body) != packet.Size || hex.EncodeToString(sum[:]) != packet.Hash {
			t.Fatal("complete captured startup schema body changed", packet.Frame)
		}
		if packet.Kind == SAIncident {
			incident, err := DecodeStoryIncident(body)
			if err != nil {
				t.Fatal(err)
			}
			original, err := DecodeCinematicIncident(incident)
			if err != nil || !original.ownedBy(original.Player.CharacterKey) {
				t.Fatal("captured movie does not carry its owned participant", err)
			}
			for _, start := range []int{35, 99} { // 8080056f subject and80800d28 character.
				for bit := range 64 {
					mask := byte(1 << (7 - (start+bit)%8))
					incident.Payload[(start+bit)/8] &^= mask
					if character&(uint64(1)<<uint(63-bit)) != 0 {
						incident.Payload[(start+bit)/8] |= mask
					}
				}
			}
			bound, err := DecodeCinematicIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			original.Header.Subject.Key, original.Player.CharacterKey = character, character
			if !reflect.DeepEqual(original, bound) {
				t.Fatal("rebinding changed more than the two participant keys")
			}
			body, err = incident.Marshal()
			if err != nil {
				t.Fatal(err)
			}
		}
		request, err := ParseSelectedAccountEnvelope(NewSelectedAccountRequest(token, packet.Kind, body, packet.UnknownHeader).Marshal())
		if err != nil {
			t.Fatal(err)
		}
		requests[packet.Frame] = request
	}
	if len(requests) != 28 {
		t.Fatal("missing cinematic/current/player/load fixture body")
	}
	return requests
}

func runCinematicStoryRequest(t *testing.T, session *Session, request SelectedAccountRequest, fail bool) ([]outboundBatch, error) {
	t.Helper()
	return runCinematicStoryOperation(t, session, func(ctx context.Context) error {
		return session.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()})
	}, fail)
}

func runCinematicStoryOperation(t *testing.T, session *Session, operation func(context.Context) error, fail bool) ([]outboundBatch, error) {
	t.Helper()
	wait, cancel := context.WithTimeout(session.lifetime, 10*time.Second)
	defer cancel()
	session.conn, session.cryptoReady, session.crypto = &storyPartialWriteConn{fail: fail}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	// Publication schedules further drains under the request context. Keep the
	// session lifetime here; canceling a per-request context after return would
	// cancel otherwise legitimate pending load demand in this test harness.
	go func() { done <- operation(session.lifetime) }()
	var written []outboundBatch
	for {
		select {
		case batch := <-session.outbound:
			written = append(written, batch)
			err := session.writeMessages(batch.messages)
			if batch.done != nil {
				batch.done <- err
			}
		case err := <-done:
			return written, err
		case <-wait.Done():
			t.Fatal(wait.Err())
		}
	}
}

// Test-only policy proves attachment by Kind rather than Catalog and records
// the actual activity.ready transition. Transport and all scene authority are
// the installed Moon's ordinary construction, not hand-seeded Ready or globals.
func cinematicStoryTrial(t *testing.T, configure ...func(*activityAdapter)) (*Session, SelectedAccountRequest, map[int]SelectedAccountRequest) {
	t.Helper()
	selection := moonDarkBeyondActivity
	previous := activityDefinitions[selection]
	definition := previous
	definition.Kind, definition.StoryProtocol = "cinematic-story-order-test", true
	definition.Adapter = &activityAdapter{
		Startup: previous.Adapter.Startup,
		Definition: func() game.Definition {
			return game.Definition{Activity: definition.Kind, Source: `(function(ctx) {
				ctx.on("activity.created", function() { ctx.state.starts = 0; });
				ctx.on("activity.ready", function() { ctx.state.starts++; });
			})`}
		},
		Project: func(_ context.Context, _ *activityInstance, command game.Command, _ map[string]any) error {
			if command.Type != "activity.player-ready" && command.Type != "activity.opening-objective" {
				t.Fatalf("unexpected test policy projection %q", command.Type)
			}
			return nil
		},
	}
	for _, apply := range configure {
		apply(definition.Adapter)
	}
	activityDefinitions[selection] = definition
	t.Cleanup(func() { activityDefinitions[selection] = previous })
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
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(ctx, true, 4321, selection); err != nil {
		t.Fatal(err)
	}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	session := &Session{id: "fresh-cinematic-primary", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, lifetime: ctx, outbound: make(chan outboundBatch, 8)}
	main.server.Registry.register(session)
	if err := session.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := session.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{9, 8, 7, 6, 5, 4, 3, 2}, ConnectionIdentity: 981234,
	}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := session.observeResourceJoin(ctx, request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if session.selectedCore != nil {
		t.Fatal("cold C03 was pre-admitted")
	}
	t.Cleanup(func() {
		cancel()
		session.mu.Lock()
		session.stopSensorIdle()
		if session.selectedCore != nil {
			session.selectedCore.Publication.stop()
		}
		session.mu.Unlock()
	})
	if _, err := runCinematicStoryRequest(t, session, request, false); err != nil {
		t.Fatal("normal leased C03", err)
	}
	if session.activity != main.missionInstance() || session.activity.kind != definition.Kind {
		t.Fatal("initial movie attached the catalog's survey instead of the exact script")
	}
	requests := capturedMoonStartup(t, token, characterKey)
	return session, request, requests
}

func advanceCapturedMoon(t *testing.T, session *Session, requests map[int]SelectedAccountRequest, frames ...int) {
	t.Helper()
	for _, frame := range frames {
		if _, err := runCinematicStoryRequest(t, session, requests[frame], false); err != nil {
			t.Fatal("captured startup request", frame, err)
		}
		_, err := runCinematicStoryOperation(t, session, func(ctx context.Context) error {
			return session.flushSelectedAccountPublication(ctx, session.selectedCore)
		}, false)
		if err != nil {
			t.Fatal("captured startup load publication", frame, err)
		}
	}
}

func TestScriptedDestinationCapturedCinematicToPlayable(t *testing.T) {
	session, join, requests := cinematicStoryTrial(t)
	advanceCapturedMoon(t, session, requests, 131) // C11 before any heartbeat.
	core := session.selectedCore
	if core.Published || core.ClientSceneInitialized || core.Story.Ready || core.Story.Started {
		t.Fatal("cold refresh invented a published scene or scripted readiness")
	}
	if _, err := runCinematicStoryRequest(t, session, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0), false); err != nil {
		t.Fatal(err)
	}
	advanceCapturedMoon(t, session, requests, 140, 142, 165, 169, 172, 186, 188, 190, 192, 198, 202, 208, 210, 217, 229, 234)
	if core.Startup.Cinematic.Revision != cinematicStartRevision || core.Story.Ready || core.Story.Started || session.activity.game.Snapshot().State["starts"] != float64(0) {
		t.Fatalf("movie startup mismatch: movie=%v, life=%v, initialLoaded=%v, load=%v, ready=%v started=%v, game=%v", core.Startup.Cinematic.Revision, core.Startup.Lifetime.Phase, core.Startup.InitialLoadComplete, core.Load, core.Story.Ready, core.Story.Started, session.activity.game.Snapshot().State)
	}
	advanceCapturedMoon(t, session, requests, 276)
	if !core.Startup.PlayableRequested || core.Load.Goal.Index != 8 || core.Load.GoalPhase != 2 || core.Story.Started {
		t.Fatal("actual owned movie retirement did not request the playable scene")
	}
	advanceCapturedMoon(t, session, requests, 281, 285, 287, 289, 293, 304, 310, 312)
	if session.towerBubble.current.Index != 8 || core.Story.Ready || core.Story.Started {
		t.Fatal("playable Current reused the cinematic player's old readiness")
	}
	if _, exists := core.Senses[core.primaryPlayerSensorKey()]; exists {
		t.Fatal("old sequence2 survived the playable manager's reset")
	}
	advanceCapturedMoon(t, session, requests, 318)
	if core.Startup.Complete || core.Story.Started || core.Senses[core.primaryPlayerSensorKey()].Sequence != 1 {
		t.Fatal("playable sequence1 skipped the still-pending native load completion")
	}
	advanceCapturedMoon(t, session, requests, 323)
	if !core.Story.Ready || !core.Story.Started || core.Senses[core.primaryPlayerSensorKey()].Sequence != 1 || session.activity.game.Snapshot().State["starts"] != float64(1) {
		t.Fatalf("actual playable Ready/Started sequence1 did not start the script once: startupComplete=%v published=%v current=%+v story=%+v load=%+v pending=%v player=%+v game=%v", core.Startup.Complete, core.Published, session.towerBubble.current, core.Story, core.Load, core.Publication.loadPending(), core.Senses[core.primaryPlayerSensorKey()].PlayerState, session.activity.game.Snapshot().State)
	}
	advanceCapturedMoon(t, session, requests, 318, 312)
	if session.activity.game.Snapshot().State["starts"] != float64(1) {
		t.Fatal("duplicate playable traffic restarted policy")
	}
}

func TestScriptedDestinationCapturedRetirementRetriesWholeWrite(t *testing.T) {
	session, join, requests := cinematicStoryTrial(t)
	if _, err := runCinematicStoryRequest(t, session, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0), false); err != nil {
		t.Fatal(err)
	}
	advanceCapturedMoon(t, session, requests, 140, 142, 165, 169, 172, 186, 188, 190, 192, 198, 202, 208, 210, 217, 229, 234)
	failed, err := runCinematicStoryRequest(t, session, requests[276], true)
	if !errors.Is(err, io.ErrClosedPipe) || len(failed) == 0 {
		t.Fatal("partial movie retirement did not fail at its actual writer", err)
	}
	core := session.selectedCore
	if core.Startup.PlayableRequested || core.Load.Goal.Index != 9 || core.Story.Started {
		t.Fatal("partial movie publication committed playable loading or script progress")
	}
	retried, err := runCinematicStoryRequest(t, session, requests[276], false)
	if err != nil || len(retried) == 0 {
		t.Fatal("owned duplicate did not drain retained movie retirement", err)
	}
	if len(failed[0].messages) != len(retried[0].messages) {
		t.Fatal("whole-write retry changed frozen row count")
	}
	for i, message := range failed[0].messages {
		if !bytes.Equal(message.payload, retried[0].messages[i].payload) || message.context != retried[0].messages[i].context {
			t.Fatal("whole-write retry changed frozen bytes/context")
		}
	}
	if !core.Startup.PlayableRequested || core.Load.Goal.Index != 8 || core.Story.Started {
		t.Fatal("successful retry lost retirement or skipped playable readiness")
	}
}
