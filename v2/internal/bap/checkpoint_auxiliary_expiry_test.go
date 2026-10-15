package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"reflect"
	"testing"
	"time"
)

func checkpointExpiryCapturedRequest(t *testing.T, frame int, token [8]byte) SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-checkpoint-release/will-auxiliary-retained-recipient.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Packets []struct {
			Frame     int                 `json:"frame"`
			Direction string              `json:"direction"`
			Kind      SelectedAccountKind `json:"kind"`
			Body      string              `json:"schema_body_hex"`
		} `json:"packets"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, packet := range fixture.Packets {
		if packet.Frame != frame || packet.Direction != "client_to_server" {
			continue
		}
		body, err := hex.DecodeString(packet.Body)
		if err != nil {
			t.Fatal(err)
		}
		request, err := ParseSelectedAccountEnvelope(NewSelectedAccountRequest(token, packet.Kind, body, 0).Marshal())
		if err != nil {
			t.Fatal(err)
		}
		return request
	}
	t.Fatal("missing captured checkpoint frame", frame)
	return SelectedAccountRequest{}
}

// Requests on one native transport share its lifetime. A short-lived per-call
// context would cancel the publication coordinator initialized by real C03.
func runCheckpointExpiryRequest(t *testing.T, session *Session, request SelectedAccountRequest) []SelectedAccountResponse {
	t.Helper()
	wait, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ctx := session.lifetime
	if ctx == nil {
		ctx = t.Context()
	}
	session.conn = &storyPartialWriteConn{}
	session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- session.handleGeneratedStory(ctx, request) }()
	var rows []SelectedAccountResponse
	for {
		select {
		case batch := <-session.outbound:
			rows = append(rows, feedbackBatchRows(t, batch)...)
			if err := finishStoryBatch(session, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return rows
		case <-wait.Done():
			t.Fatal(wait.Err())
		}
	}
}

func checkpointExpiryTrial(t *testing.T) (*activityInstance, *Session, *Session, *Session) {
	t.Helper()
	a, main, primary, auxiliary := checkpointAuxiliaryTrial(t)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a.owner = account.ID + "/" + character.ID
	currentRequest := checkpointExpiryCapturedRequest(t, 955, primary.serviceToken)
	authority, ok := decodeWorldAuthority(currentRequest.Body)
	if !ok || authority.Current == nil || authority.Current.Index != 72 {
		t.Fatal("independent primary continuation lacks Current72")
	}
	current := authority.Current.bubbleReference
	a.checkpoint.state.current = *authority.Current
	auxiliary.selectedCore.AuxiliaryScene = cloneWorldReference(authority.Current)
	auxiliary.towerBubble.current = &current
	auxiliary.selectedCore.Allocated[entityMaskBytes-1] = 0xa0
	auxiliary.towerBubble.sensorSequence = 98765
	for _, frame := range []int{921, 925, 943} {
		runCheckpointExpiryRequest(t, auxiliary, checkpointExpiryCapturedRequest(t, frame, auxiliary.serviceToken))
	}
	if auxiliary.selectedCore.MissionAuthority == nil {
		auxiliary.selectedCore.MissionAuthority = make(map[StorySensorKey]missionSensorState)
	}
	auxiliary.selectedCore.MissionAuthority[StorySensorKey{0xfeedabcd, 4, 0}] = ObjectInitialState{Enabled: true}
	return a, main, primary, auxiliary
}

// Reproduce the production close ordering: capture before cancellation, retire
// this manager, then remove only its service lease. The primary stays admitted.
func closeCheckpointExpiryForTest(t *testing.T, auxiliary *Session, expiry *checkpointAuxiliaryExpiry) {
	t.Helper()
	auxiliary.closed.Store(true)
	if !auxiliary.retireSelectedAccountCoreIfOwned(nil, 0) {
		t.Fatal("expired manager was not retired")
	}
	auxiliary.closeMissionCheckpoint(expiry)
	auxiliary.server.Registry.unregister(auxiliary.id)
}

func newCheckpointReplacementForTest(t *testing.T, main *Session, a *activityInstance) *Session {
	t.Helper()
	fresh, join := admitGeneratedMissionForTest(t, main, "fresh-checkpoint-world", a.selection, 4321)
	fresh.outbound = make(chan outboundBatch, 8)
	fresh.lifetime = t.Context()
	t.Cleanup(func() {
		fresh.mu.Lock()
		fresh.stopSensorIdle()
		if fresh.selectedCore != nil {
			fresh.selectedCore.Publication.stop()
		}
		fresh.mu.Unlock()
	})
	runCheckpointExpiryRequest(t, fresh, join)
	return fresh
}

func checkpointReplacementCurrent(t *testing.T, session *Session) SelectedAccountRequest {
	t.Helper()
	_, _, reload := checkpointAuxiliaryPackets(t)
	authority, ok := decodeWorldAuthority(reload.Body)
	if !ok || authority.Requested == nil {
		t.Fatal("missing captured requested reference")
	}
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: authority.Requested,
		Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}},
		State:     resourcePointer(int8(5))})
	return NewSelectedAccountRequest(session.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
}

func TestCheckpointAuxiliaryExpiryRequiresOrderlyDeliveredWithdrawal(t *testing.T) {
	for _, test := range []struct {
		name   string
		err    error
		mutate func(*activityInstance, *Session, context.CancelFunc)
	}{
		{name: "boundary EOF", err: io.EOF},
		{name: "declared body truncated", err: io.ErrUnexpectedEOF},
		{name: "writer closed socket", err: net.ErrClosed},
		{name: "protocol failure", err: errors.New("invalid request")},
		{name: "canceled writer", err: io.EOF, mutate: func(_ *activityInstance, _ *Session, cancel context.CancelFunc) { cancel() }},
		{name: "unwritten withdrawal", err: io.EOF, mutate: func(a *activityInstance, s *Session, _ context.CancelFunc) {
			a.checkpoint.auxiliaryReloads[s].withdrawal.written = false
		}},
		{name: "new operation", err: io.EOF, mutate: func(a *activityInstance, _ *Session, _ context.CancelFunc) { a.checkpoint.serial++ }},
		{name: "peer already resumed", err: io.EOF, mutate: func(_ *activityInstance, s *Session, _ context.CancelFunc) { s.selectedCore.PeerWithdrawn = false }},
	} {
		t.Run(test.name, func(t *testing.T) {
			a, main, _, auxiliary := checkpointExpiryTrial(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if test.mutate != nil {
				test.mutate(a, auxiliary, cancel)
			}
			state, serial := a.checkpoint.state, a.checkpoint.serial
			expiry := auxiliary.captureCheckpointAuxiliaryExpiry(ctx, test.err)
			if test.name == "boundary EOF" {
				if expiry == nil {
					t.Fatal("owned orderly expiry canceled the primary operation")
				}
				closeCheckpointExpiryForTest(t, auxiliary, expiry)
				if a.checkpoint.state != state || a.checkpoint.serial != serial || auxiliary.selectedCore != nil || auxiliary.resourceJoin != nil {
					t.Fatal("expiry retained the old manager or discarded primary progress")
				}
				if _, exists := main.activityServiceLeases[auxiliary.id]; exists {
					t.Fatal("expired service lease survived unregister")
				}
			} else {
				if expiry != nil || len(a.checkpoint.expiredAuxiliaries) != 0 {
					t.Fatal("unexpected close acquired an expiry receipt")
				}
				auxiliary.cancelMissionCheckpoint()
				if a.checkpoint.state != nil {
					t.Fatal("unexpected owned close did not cancel checkpoint")
				}
			}
		})
	}
}

func TestCheckpointAuxiliaryExpiryFreshAdmissionAndCommittedCurrent(t *testing.T) {
	a, main, primary, auxiliary := checkpointExpiryTrial(t)
	expiry := auxiliary.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
	if expiry == nil {
		t.Fatal("missing owned expiry")
	}
	closeCheckpointExpiryForTest(t, auxiliary, expiry)
	fresh := newCheckpointReplacementForTest(t, main, a)
	core := fresh.selectedCore
	_, oldAuthority := core.MissionAuthority[StorySensorKey{0xfeedabcd, 4, 0}]
	if core.Allocated[entityMaskBytes-1] != 0 || fresh.towerBubble.sensorSequence == 98765 || oldAuthority {
		t.Fatal("new manager inherited expired reservations, clock or authority")
	}
	_, _, reload := checkpointAuxiliaryPackets(t)
	reload = NewSelectedAccountRequest(fresh.serviceToken, reload.Kind, reload.Body, 0)
	// A fresh C03 authenticates the manager; it cannot bypass primary acquisition.
	if rows := runCheckpointExpiryRequest(t, fresh, reload); len(rows) != 0 || fresh.activity != nil || core.Published || core.ClientSceneInitialized {
		t.Fatal("replacement Request admitted peer before primary acquisition")
	}
	checkpointPrimaryAcquired(a, primary)
	runCheckpointExpiryRequest(t, fresh, reload)
	if a.sockets[1] != fresh || !core.PeerWithdrawn || core.ClientSceneInitialized || a.checkpoint.expiredAuxiliaries[2] != expiry {
		t.Fatal("Requested-only consumed expiry or enabled gameplay")
	}
	request := checkpointReplacementCurrent(t, fresh)
	rows := runCheckpointExpiryRequest(t, fresh, request)
	if len(rows) == 0 || core.PeerWithdrawn || !core.ClientSceneInitialized || !fresh.towerBubble.sensorOwners[9].enabled || len(a.checkpoint.expiredAuxiliaries) != 0 {
		t.Fatal("committed new Current/source did not consume the expiry receipt")
	}
	// Old cleanup and source callbacks cannot touch the new lease or reservations.
	lease := main.activityServiceLeases[fresh.id]
	wire := fresh.towerBubble
	auxiliary.cancelMissionCheckpoint()
	auxiliary.server.Registry.unregister(auxiliary.id)
	if err := auxiliary.handleGeneratedStory(t.Context(), checkpointExpiryCapturedRequest(t, 925, auxiliary.serviceToken)); err == nil {
		t.Fatal("old closed manager accepted a release")
	}
	if a.sockets[1] != fresh || a.checkpoint.state == nil || main.activityServiceLeases[fresh.id] != lease || !reflect.DeepEqual(wire, fresh.towerBubble) {
		t.Fatal("late expired cleanup changed the replacement")
	}
	var allocation [4]byte
	binary.BigEndian.PutUint32(allocation[:], uint32(1)^0x80000000)
	grants := runCheckpointExpiryRequest(t, fresh, NewSelectedAccountRequest(fresh.serviceToken, 0x13, allocation[:], 0))
	if len(grants) != 1 || grants[0].RowKind != 0 || grants[0].Body[initialPlayerEntityGrant/8] != byte(0x80>>(initialPlayerEntityGrant%8)) {
		t.Fatal("fresh manager did not start an independent reservation ledger")
	}
}

func TestCheckpointAuxiliaryExpiryReplacementOwnership(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*activityInstance, *Session, *Session)
	}{
		{"serial", func(a *activityInstance, _, _ *Session) { a.checkpoint.serial++ }},
		{"canceled operation", func(a *activityInstance, _, _ *Session) { a.checkpoint.cancel() }},
		{"catalog", func(_ *activityInstance, _ *Session, s *Session) { s.selectedCore.Catalog = "venus" }},
		{"player", func(_ *activityInstance, _ *Session, s *Session) { s.selectedCore.PlayerCharacterKey++ }},
		{"role", func(_ *activityInstance, main, s *Session) {
			lease := main.activityServiceLeases[s.id]
			lease.Role = SelectedAccountPrimaryStream
			main.activityServiceLeases[s.id] = lease
		}},
		{"lease session", func(_ *activityInstance, main, s *Session) {
			lease := main.activityServiceLeases[s.id]
			lease.Session = main
			main.activityServiceLeases[s.id] = lease
		}},
		{"generation", func(_ *activityInstance, _ *Session, s *Session) { s.resourceJoinGeneration++ }},
		{"token", func(_ *activityInstance, main, s *Session) {
			lease := main.activityServiceLeases[s.id]
			lease.Token[0] ^= 1
			main.activityServiceLeases[s.id] = lease
		}},
		{"primary lost", func(a *activityInstance, _, _ *Session) { a.sockets[0].closed.Store(true) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			a, main, primary, auxiliary := checkpointExpiryTrial(t)
			expiry := auxiliary.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
			if expiry == nil {
				t.Fatal("missing owned expiry")
			}
			closeCheckpointExpiryForTest(t, auxiliary, expiry)
			checkpointPrimaryAcquired(a, primary)
			fresh := newCheckpointReplacementForTest(t, main, a)
			test.mutate(a, main, fresh)
			_, _, reload := checkpointAuxiliaryPackets(t)
			authority, _ := decodeWorldAuthority(reload.Body)
			if err := fresh.bindStoryWorld(authority); err == nil && test.name != "canceled operation" {
				t.Fatal("foreign or retired admission replaced the expired role")
			}
			if a.sockets[1] != auxiliary || fresh.activity != nil {
				t.Fatal("rejected replacement changed mission ownership")
			}
		})
	}
}

func TestCheckpointAuxiliaryExpiryFailedCurrentDoesNotResumeGameplay(t *testing.T) {
	a, main, primary, auxiliary := checkpointExpiryTrial(t)
	expiry := auxiliary.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
	if expiry == nil {
		t.Fatal("missing owned expiry")
	}
	closeCheckpointExpiryForTest(t, auxiliary, expiry)
	checkpointPrimaryAcquired(a, primary)
	fresh := newCheckpointReplacementForTest(t, main, a)
	_, _, reload := checkpointAuxiliaryPackets(t)
	runCheckpointExpiryRequest(t, fresh, NewSelectedAccountRequest(fresh.serviceToken, reload.Kind, reload.Body, 0))
	fresh.conn = &storyPartialWriteConn{fail: true}
	done := make(chan error, 1)
	go func() { done <- fresh.handleGeneratedStory(t.Context(), checkpointReplacementCurrent(t, fresh)) }()
	batch := nextStoryBatch(t, t.Context(), fresh)
	if err := finishStoryBatch(fresh, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, t.Context(), done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if !fresh.selectedCore.PeerWithdrawn || a.checkpoint.expiredAuxiliaries[2] != expiry || fresh.sensorIdle != nil {
		t.Fatal("failed Current consumed receipt or admitted peer gameplay")
	}
	request := checkpointReplacementCurrent(t, fresh)
	request.Kind = SAKind06
	if err := fresh.handleGeneratedStory(t.Context(), request); err == nil {
		t.Fatal("failed source publication admitted sensors")
	}
	fresh.closed.Store(true)
	fresh.cancelMissionCheckpoint()
	if a.checkpoint.state != nil {
		t.Fatal("unexpected replacement loss retained checkpoint")
	}
}

func TestCheckpointAuxiliaryExpiryRetainsExactReferenceAfterBinding(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*bubbleReference)
	}{
		{"hash", func(ref *bubbleReference) { ref.Hash ^= 1 }},
		{"ordinal", func(ref *bubbleReference) { ref.Ordinal++ }},
		{"kind", func(ref *bubbleReference) { ref.Kind++ }},
		{"mode", func(ref *bubbleReference) { ref.Mode++ }},
	} {
		t.Run(test.name, func(t *testing.T) {
			a, main, primary, auxiliary := checkpointExpiryTrial(t)
			expiry := auxiliary.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
			if expiry == nil {
				t.Fatal("missing owned expiry")
			}
			closeCheckpointExpiryForTest(t, auxiliary, expiry)
			checkpointPrimaryAcquired(a, primary)
			fresh := newCheckpointReplacementForTest(t, main, a)
			_, _, reload := checkpointAuxiliaryPackets(t)
			runCheckpointExpiryRequest(t, fresh, NewSelectedAccountRequest(fresh.serviceToken, reload.Kind, reload.Body, 0))
			request := checkpointReplacementCurrent(t, fresh)
			authority, ok := decodeWorldAuthority(request.Body)
			if !ok || authority.Current == nil {
				t.Fatal("missing Current")
			}
			test.mutate(&authority.Current.bubbleReference)
			var body SchemaBitWriter
			body.WriteBit(true)
			writeWorldDelta(&body, authority)
			request = NewSelectedAccountRequest(fresh.serviceToken, request.Kind, body.Bytes(), 0)
			if err := fresh.handleGeneratedStory(t.Context(), request); err == nil {
				t.Fatal("same-index foreign reference resumed the replacement")
			}
			if !fresh.selectedCore.PeerWithdrawn || a.checkpoint.expiredAuxiliaries[2] != expiry {
				t.Fatal("rejected Current consumed expiry")
			}
			fresh.mu.Lock()
			fresh.selectedCore.ClientSceneInitialized = true
			fresh.towerBubble.current = &authority.Current.bubbleReference
			fresh.towerBubble.sensorOwners[9] = bubbleSensorOwner{enabled: true, owner: 23}
			fresh.mu.Unlock()
			// An asynchronous publication can still be pending. Both that
			// state and an explicit reference rejection must block gameplay;
			// a nil error alone does not mean the replacement was admitted.
			if withdrawn, err := fresh.finishCheckpointAuxiliaryReload(t.Context()); !withdrawn {
				t.Fatal("commit gate admitted changed reference", err)
			}
			if !fresh.selectedCore.PeerWithdrawn || a.checkpoint.expiredAuxiliaries[2] != expiry {
				t.Fatal("commit gate consumed expiry for changed reference")
			}
		})
	}
}

func TestCheckpointAuxiliaryExpiryKeepsPrimaryContinuationPlanner(t *testing.T) {
	a, _, primary, auxiliary := checkpointExpiryTrial(t)
	expiry := auxiliary.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
	if expiry == nil {
		t.Fatal("missing owned expiry")
	}
	closeCheckpointExpiryForTest(t, auxiliary, expiry)
	checkpointPrimaryAcquired(a, primary)
	request := checkpointExpiryCapturedRequest(t, 951, primary.serviceToken)
	authority, _ := decodeWorldAuthority(request.Body)
	c := &a.checkpoint
	definition, err := a.checkpointDefinition("terrestrial", "indoor")
	if err != nil {
		t.Fatal(err)
	}
	c.definition = definition
	c.generate = func(scene string, _ byte) ([]byte, error) { return a.checkpointPolicy().Generate(scene) }
	c.state.deathID = "captured-expiry/death"
	c.state.haveGoal = true
	goal, err := decodeCheckpointTransition(authority.SliceTransitionState, c.state.current)
	if err != nil || goal.Phase != 0 {
		t.Fatal("captured continuation is not the Goal0 current path", err)
	}
	c.state.sliceReferenceUnknown00 = goal.Reference.Unknown00
	c.state.sliceTransitionStartTickWire = uint32(goal.StartTick) ^ 0x80000000
	if len(authority.ResetState) != 0 {
		_, unknown, tick, err := decodeCheckpointExtraFields(authority.ResetState)
		if err != nil {
			t.Fatal(err)
		}
		c.state.haveExtra, c.state.resetUnknown01, c.state.resetStartTickWire = true, unknown, tick
	}
	primary.outbound = make(chan outboundBatch, 8)
	primary.towerBubble.current = resourcePointer(c.state.current.bubbleReference)
	primary.towerBubble.sensorSequence = 5000
	primary.towerBubble.sensorClockAt = time.Now()
	primary.towerBubble.members = make([]bubbleMember, 40)
	for index := range primary.towerBubble.members {
		primary.towerBubble.members[index] = bubbleMember{Index: -1, Group: -1}
	}
	primary.towerBubble.members[0] = bubbleMember{Index: 72, Group: 0}
	rows := runCheckpointExpiryRequest(t, primary, request)
	rows = append(rows, runCheckpointExpiryRequest(t, primary, checkpointExpiryCapturedRequest(t, 955, primary.serviceToken))...)
	if c.state == nil || c.state.step != 4 || len(rows) == 0 || c.expiredAuxiliaries[2] != expiry {
		t.Fatal("clean expiry lost the captured primary scene/readiness continuation")
	}
}
