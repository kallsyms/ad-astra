package bap

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type writeCountingConn struct {
	net.Conn
	writes int
}

func (c *writeCountingConn) Write(p []byte) (int, error) {
	c.writes++
	return c.Conn.Write(p)
}

func TestOutboundBatchUsesOneTransportWrite(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()
	counted := &writeCountingConn{Conn: serverConn}
	session := &Session{conn: counted, connIndex: -1}
	messages := []outboundMessage{
		{frameKind: FrameKindClear, msgID: MsgRetailPrefaceResp, context: 0, payload: []byte{0x11}},
		{frameKind: FrameKindClear, msgID: MsgSessionLoginResp, context: 1, payload: []byte{0x22, 0x33}},
		{frameKind: FrameKindClear, msgID: MsgRetailPrefaceResp, context: 2, payload: []byte{0x44, 0x55, 0x66}},
	}
	want := make([]byte, 0)
	for _, message := range messages {
		want = append(want, BuildClearBAPMessage(message.msgID, message.context, message.payload)...)
	}
	done := make(chan error, 1)
	go func() {
		done <- session.writeMessages(messages)
	}()
	got := make([]byte, len(want))
	if _, err := io.ReadFull(clientConn, got); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("coalesced transport payload does not contain the complete ordered batch")
	}
	if counted.writes != 1 {
		t.Fatalf("transport writes = %d, want 1", counted.writes)
	}
}

func TestExternalCosmodromeActivityPrepProjectsLiveSetupIdentity(t *testing.T) {
	ctx := context.Background()
	capturedSetup, ok, err := LoadSelectedAccountBurstFixture(SAFixtureCosmodromePatrolSetup)
	if err != nil || !ok {
		t.Fatalf("load captured Cosmodrome setup: ok=%v err=%v", ok, err)
	}
	liveRequest, liveBody, err := ParseSelectedAccountSetup03Request(capturedSetup.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	capturedD1 := liveBody.UnkBodyD1
	liveBody.UnkBodyD1 = [9]byte{0x5f, 0x50, 0xb4, 0x91, 0xd5, 0xbf, 0x7a, 0x61, 0x30}
	liveRequest.Body = liveBody.Marshal()
	liveSetup := liveRequest.Marshal()

	gateFile := filepath.Join(t.TempDir(), "activity-prep.ready")
	if err := os.WriteFile(gateFile+".setup", liveSetup, 0o600); err != nil {
		t.Fatal(err)
	}
	session := &Session{
		id: "external-cosmodrome-main",
		server: &Server{
			Registry:               NewRegistry(),
			ActivityLaunchOverride: ActivityLaunchOverrideCosmodromePatrolVenusCarrier,
			ActivityPrepGateFile:   gateFile,
		},
		worldMissionSelected:     true,
		cosmodromePatrolSelected: true,
	}
	messages, err := session.resourceFixtureMessages(ctx,
		ResourceFixtureTowerSoloActivityPrepOne,
		ResourceFixtureTowerSoloActivityPrepTwo,
		ResourceFixtureTowerSoloActivityPrepThree,
		ResourceFixtureTowerSoloActivityPrepFour,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 4 {
		t.Fatalf("activity-prep message count = %d, want 4", len(messages))
	}
	foundBroad := false
	for _, message := range messages {
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		child, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
		if !ok || len(child.Body) != cosmodromePatrolPrepBroadBodyLen {
			continue
		}
		foundBroad = true
		if !bitRangeEqual(child.Body, cosmodromePatrolPrepBroadIndexBit, encodeBiasedI16(patrolDeltasActivityIndex), 16) {
			t.Fatal("exact Cosmodrome control unexpectedly rewrote the activity node")
		}
		gotRootOrdinal := readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32)
		wantRootOrdinal := biasedActivityRootOrdinalZero + uint64(cosmodromePatrolActivityRootOrdinal)
		if gotRootOrdinal != wantRootOrdinal {
			t.Fatalf("exact Cosmodrome root ordinal = %#x, want %#x", gotRootOrdinal, wantRootOrdinal)
		}
	}
	if !foundBroad {
		t.Fatal("exact Cosmodrome broad activity-prep row was not generated")
	}
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureCosmodromePatrolActivityPrepThree)
	if err != nil || !ok {
		t.Fatalf("load identity-bearing prep fixture: ok=%v err=%v", ok, err)
	}
	found := false
	for _, message := range messages {
		if message.context != fixture.Context {
			continue
		}
		found = true
		if bytes.Contains(message.payload, capturedD1[:]) {
			t.Fatal("external activity-prep payload retains captured setup identity")
		}
		if !bytes.Contains(message.payload, liveBody.UnkBodyD1[:]) {
			t.Fatal("external activity-prep payload does not carry live setup identity")
		}
	}
	if !found {
		t.Fatalf("identity-bearing prep context %d was not generated", fixture.Context)
	}
}

func TestVenusActivitySecondHandoffQueuesAuthenticatedChallengeOnce(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		id:                   "venus-main",
		server:               &Server{VenusPeerReservationSequenceReady: true},
		outbound:             make(chan outboundBatch, 3),
		nextAppSequence:      127,
		worldMissionSelected: true,
	}
	plain := Plaintext{
		ID:      MsgActivityHandoffReq,
		Context: 126,
		Payload: make([]byte, 8),
	}
	if err := session.handleActivityHandoff(ctx, plain); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("first Venus handoff batch len = %d, want 1", len(batch.messages))
	}
	if got := batch.messages[0]; got.msgID != MsgActivityHandoffStatus || got.context != plain.Context {
		t.Fatalf("handoff status = id %#x ctx %d", got.msgID, got.context)
	}

	if err := session.handleActivityHandoff(ctx, plain); err != nil {
		t.Fatal(err)
	}
	batch = <-session.outbound
	if len(batch.messages) != 2 {
		t.Fatalf("second Venus handoff batch len = %d, want 2", len(batch.messages))
	}
	challenge := batch.messages[1]
	if challenge.msgID != MsgApplicationChallenge || challenge.context != 127 {
		t.Fatalf("application challenge = id %#x ctx %d, want 0x1c ctx 127", challenge.msgID, challenge.context)
	}
	parsed, err := ParseApplicationChallenge(challenge.payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Body) != 80 {
		t.Fatalf("application challenge body len = %d, want 80", len(parsed.Body))
	}

	if err := session.handleActivityHandoff(ctx, plain); err != nil {
		t.Fatal(err)
	}
	retry := <-session.outbound
	if len(retry.messages) != 1 || retry.messages[0].msgID != MsgActivityHandoffStatus {
		t.Fatalf("retry handoff batch = %+v, want status only", retry.messages)
	}
}

func TestStreamingSessionFakeClientFlow(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	server := &Server{
		Role:             "main",
		ActivityEndpoint: "127.0.0.1:30001",
		WorldEndpoint:    "127.0.0.1:3074",
		Store:            store,
		Registry:         NewRegistry(),
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		server.handleConn(ctx, serverConn)
	}()

	writeClear(t, clientConn, MsgRetailPrefaceReq, 0, bytes.Repeat([]byte{0x11}, 128))
	clear := readClear(t, clientConn)
	if clear.ID != MsgRetailPrefaceResp || len(clear.Payload) != 130 {
		t.Fatalf("preface response = id %#x len %d", clear.ID, len(clear.Payload))
	}
	prefaceFixture, ok, err := LoadRetailPrefaceFixture("")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("retail preface fixture not loaded")
	}
	if !bytes.Equal(clear.Payload, prefaceFixture.Payload) {
		t.Fatalf("preface response did not use capture fixture")
	}

	writeClear(t, clientConn, MsgSessionLoginReq, 0, nil)
	login := readClear(t, clientConn)
	if login.ID != MsgSessionLoginResp {
		t.Fatalf("login response id = %#x", login.ID)
	}
	clientCrypto := newTestClientCrypto()

	writeEncrypted(t, clientConn, &clientCrypto, MsgServiceSelectRequest, 1, nil)
	service := readEncrypted(t, clientConn, &clientCrypto)
	if service.ID != MsgServiceSelectStatus || len(service.Payload) != 139 {
		t.Fatalf("service response = id %#x len %d", service.ID, len(service.Payload))
	}
	if got := hex.EncodeToString(service.Payload[3:11]); got != "0000f1376a2dc728" {
		t.Fatalf("service token = %s", got)
	}
	if got := string(bytes.TrimRight(service.Payload[11:], "\x00")); !strings.HasPrefix(got, "ad-astra@main-") || !strings.HasSuffix(got, "@tiger.service") {
		t.Fatalf("service locator = %q", got)
	}

	writeEncrypted(t, clientConn, &clientCrypto, 0x0c, 6, bootstrapResourceGatePayload)
	gateStatus := readEncrypted(t, clientConn, &clientCrypto)
	if gateStatus.ID != 0x0d || !bytes.Equal(gateStatus.Payload, []byte{0x00, 0xc8}) {
		t.Fatalf("bootstrap gate status = id %#x payload %x", gateStatus.ID, gateStatus.Payload)
	}
	bootstrap := readEncrypted(t, clientConn, &clientCrypto)
	if bootstrap.ID != MsgResourceList || bootstrap.Context != 1 {
		t.Fatalf("bootstrap resource = id %#x ctx %d", bootstrap.ID, bootstrap.Context)
	}
	assertAccountSnapshotRoster(t, bootstrap.Payload, []uint64{0x200000000ef35ec8})

	identityReq, err := hex.DecodeString("000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	writeEncrypted(t, clientConn, &clientCrypto, MsgIdentityLookupReq, 2, identityReq)
	identity := readEncrypted(t, clientConn, &clientCrypto)
	if identity.ID != MsgIdentityLookupStatus || !bytes.HasSuffix(identity.Payload, []byte{0x40, 0, 0, 0, 0x07, 0xba, 0xd1, 0x3f}) {
		t.Fatalf("identity response = id %#x payload %x", identity.ID, identity.Payload)
	}

	writeEncrypted(t, clientConn, &clientCrypto, MsgIdentityCapabilityReq, 8, bytes.Repeat([]byte{0x22}, 842))
	capability := readEncrypted(t, clientConn, &clientCrypto)
	if capability.ID != MsgIdentityCapability || !bytes.Equal(capability.Payload, []byte{0x00, 0xc8}) {
		t.Fatalf("identity capability response = id %#x payload %x", capability.ID, capability.Payload)
	}

	selectCharacter := []byte{0x01, 0xf8, 0x20, 0x00, 0x00, 0x00, 0x0e, 0xf3, 0x5e, 0xc8, 0x00}
	writeEncrypted(t, clientConn, &clientCrypto, MsgGeneratedRequest, 3, selectCharacter)
	resource := readEncrypted(t, clientConn, &clientCrypto)
	if resource.ID != MsgResourceList {
		t.Fatalf("first generated response id = %#x, want resource list", resource.ID)
	}
	list, err := ParseResourceListPayload(resource.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ChildCount() < 22 {
		t.Fatalf("resource child count = %d, want at least 22", list.ChildCount())
	}
	generated := readEncrypted(t, clientConn, &clientCrypto)
	if generated.ID != MsgGeneratedResponse || hex.EncodeToString(generated.Payload) != "00c801f81800000370" {
		t.Fatalf("generated response = id %#x payload %x", generated.ID, generated.Payload)
	}

	writeEncrypted(t, clientConn, &clientCrypto, MsgGeneratedRequest, 15, []byte{0x02, 0xbe, 0x00})
	first02BEResource := readEncrypted(t, clientConn, &clientCrypto)
	if first02BEResource.ID != MsgResourceList || first02BEResource.Context != 3 {
		t.Fatalf("first 0x02be resource = id %#x ctx %d", first02BEResource.ID, first02BEResource.Context)
	}
	first02BE := readEncrypted(t, clientConn, &clientCrypto)
	if first02BE.ID != MsgGeneratedResponse || hex.EncodeToString(first02BE.Payload) != "00c802be1800000380" {
		t.Fatalf("first 0x02be response = id %#x payload %x", first02BE.ID, first02BE.Payload)
	}

	writeEncrypted(t, clientConn, &clientCrypto, MsgGeneratedRequest, 19, []byte{0x02, 0xbe, 0x00})
	second02BE := readEncrypted(t, clientConn, &clientCrypto)
	if second02BE.ID != MsgGeneratedResponse || hex.EncodeToString(second02BE.Payload) != "00c802be1800000390" {
		t.Fatalf("second 0x02be response = id %#x payload %x", second02BE.ID, second02BE.Payload)
	}
	writeEncrypted(t, clientConn, &clientCrypto, 0x0c, 20, []byte{0x01})
	writeEncrypted(t, clientConn, &clientCrypto, 0x0c, 21, []byte{0x01})
	for _, want := range []struct {
		id      uint16
		context uint32
	}{
		{0x0d, 20},
		{0x0d, 21},
		{MsgResourceList, 4},
		{MsgResourceList, 5},
		{MsgResourceList, 6},
		{MsgResourceList, 7},
	} {
		got := readEncrypted(t, clientConn, &clientCrypto)
		if got.ID != want.id || got.Context != want.context {
			t.Fatalf("ACK-gated message = id %#x ctx %d, want id %#x ctx %d", got.ID, got.Context, want.id, want.context)
		}
	}

	writeEncrypted(t, clientConn, &clientCrypto, MsgGeneratedRequest, 22, []byte{0x02, 0xbe, 0x00})
	preDirectorRepeat := readEncrypted(t, clientConn, &clientCrypto)
	if preDirectorRepeat.ID != MsgGeneratedResponse || hex.EncodeToString(preDirectorRepeat.Payload) != "00c802be18000003a0" {
		t.Fatalf("pre-Director repeated 0x02be = id %#x payload %x", preDirectorRepeat.ID, preDirectorRepeat.Payload)
	}
	writeEncrypted(t, clientConn, &clientCrypto, 0x20, 23, nil)
	writeEncrypted(t, clientConn, &clientCrypto, MsgGeneratedRequest, 24, []byte{0x00, 0x68, 0x00})
	status12Payload := []byte{0x00, 0x4c, 0x54, 0x86, 0xfb, 0x7e, 0x3c, 0x00}
	writeEncrypted(t, clientConn, &clientCrypto, 0x12, 25, status12Payload)
	for _, want := range []struct {
		id      uint16
		context uint32
		payload string
	}{
		{0x21, 23, "00c82000"},
		{MsgResourceList, 8, ""},
		{MsgGeneratedResponse, 24, "00c8006818000003b0"},
		{0x13, 25, "00c80880f8f8dbef9095261000"},
	} {
		got := readEncrypted(t, clientConn, &clientCrypto)
		if got.ID != want.id || got.Context != want.context {
			t.Fatalf("Director batch message = id %#x ctx %d, want id %#x ctx %d", got.ID, got.Context, want.id, want.context)
		}
		if want.payload != "" && hex.EncodeToString(got.Payload) != want.payload {
			t.Fatalf("Director batch payload = %x, want %s", got.Payload, want.payload)
		}
	}

	writeEncrypted(t, clientConn, &clientCrypto, MsgGeneratedRequest, 35, []byte{0x02, 0xbe, 0x00})
	preSelection := readEncrypted(t, clientConn, &clientCrypto)
	if preSelection.ID != MsgGeneratedResponse || preSelection.Context != 35 || hex.EncodeToString(preSelection.Payload) != "00c802be18000003c0" {
		t.Fatalf("pre-selection 0x02be = id %#x ctx %d payload %x", preSelection.ID, preSelection.Context, preSelection.Payload)
	}

	directorReq := wire.NewEncoder()
	directorReq.Varint(1, 2)
	directorReq.Varint(2, uint64(DirectorActivitySubtypePeerReservation))
	directorReq.Varint(3, 0x1234)
	writeEncrypted(t, clientConn, &clientCrypto, MsgDirectorActivityReq, 4, directorReq.BytesValue())
	director := readEncrypted(t, clientConn, &clientCrypto)
	if director.ID != MsgDirectorActivityResp || !bytes.HasPrefix(director.Payload, []byte{0x00, 0xc8}) {
		t.Fatalf("director response = id %#x payload %x", director.ID, director.Payload)
	}

	directorSelectionReq := wire.NewEncoder()
	directorSelectionReq.Varint(1, 2)
	directorSelectionReq.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	directorSelectionReq.Varint(3, 0x1234)
	writeEncrypted(t, clientConn, &clientCrypto, MsgDirectorActivityReq, 44, directorSelectionReq.BytesValue())
	directorSelection := readEncrypted(t, clientConn, &clientCrypto)
	if directorSelection.ID != MsgDirectorActivityResp || directorSelection.Context != 44 {
		t.Fatalf("director selection response = id %#x ctx %d", directorSelection.ID, directorSelection.Context)
	}
	if got := hex.EncodeToString(directorSelection.Payload[:8]); got != "00c8080410b42422" {
		t.Fatalf("director selection response head = %s", got)
	}
	if len(directorSelection.Payload) != 181 {
		t.Fatalf("director selection response len = %d, want 181", len(directorSelection.Payload))
	}

	var handoffReq [8]byte
	binary.BigEndian.PutUint64(handoffReq[:], 0xac61387500007531)
	writeEncrypted(t, clientConn, &clientCrypto, MsgActivityHandoffReq, 5, handoffReq[:])
	handoff := readEncrypted(t, clientConn, &clientCrypto)
	if handoff.ID != MsgActivityHandoffStatus || len(handoff.Payload) != 18 {
		t.Fatalf("handoff response = id %#x len %d", handoff.ID, len(handoff.Payload))
	}

	reportPayload, err := hex.DecodeString("0024c0a80066020c00ff00ff000000ff00ff0000aa505f07020c280dfcf836cd0200000000000002")
	if err != nil {
		t.Fatal(err)
	}
	writeEncrypted(t, clientConn, &clientCrypto, MsgActivityStateReport, 6, reportPayload)
	activityState := readEncrypted(t, clientConn, &clientCrypto)
	if activityState.ID != MsgActivityState || len(activityState.Payload) != 0x74 {
		t.Fatalf("activity-state response = id %#x len %d", activityState.ID, len(activityState.Payload))
	}
	if got := hex.EncodeToString(activityState.Payload[0x1a:0x20]); got != "7f000001020c" {
		t.Fatalf("activity-state private endpoint = %s", got)
	}
	if got := hex.EncodeToString(activityState.Payload[0x2c:0x32]); got != "7f000001020c" {
		t.Fatalf("activity-state public endpoint = %s", got)
	}
	if got := binary.BigEndian.Uint32(activityState.Payload[0x68:0x6c]); got != ActivityStateModeDirect {
		t.Fatalf("activity-state tail marker = %#x", got)
	}
	for _, block := range [][]byte{activityState.Payload[:0x18], activityState.Payload[0x40:0x68], activityState.Payload[0x70:]} {
		if !bytes.Equal(block, make([]byte, len(block))) {
			t.Fatal("foreign activity security state survived")
		}
	}
	if got := hex.EncodeToString(activityState.Payload[0x6c:0x70]); got != "7f000001" {
		t.Fatalf("activity-state world IP = %s", got)
	}

	selectedReq := selectedAccountRequestPayload(0x03, []byte{0, 0, 0, 1})
	writeEncrypted(t, clientConn, &clientCrypto, MsgSelectedAccountReq, 7, selectedReq)
	wantSelectedContexts := []uint32{0, 1, 2, 3}
	for i, wantKind := range []SelectedAccountKind{0x04, 0x05, 0x00, 0x0b} {
		selected := readEncrypted(t, clientConn, &clientCrypto)
		if selected.ID != MsgSelectedAccountResp {
			t.Fatalf("selected-account response %d id = %#x", i, selected.ID)
		}
		if selected.Context != wantSelectedContexts[i] {
			t.Fatalf("selected-account response %d context = %d, want %d", i, selected.Context, wantSelectedContexts[i])
		}
		parsed, err := ParseSelectedAccountResponse(selected.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.RowKind != wantKind {
			t.Fatalf("selected-account response %d kind = %#x, want %#x", i, parsed.RowKind, wantKind)
		}
		if got := hex.EncodeToString(parsed.ServiceToken[:]); got != "0102030405060708" {
			t.Fatalf("selected-account response %d token = %s", i, got)
		}
	}

	session, err := store.ActivitySession(ctx, server.Registry.Sessions()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if session.SelectedAccountTokenHex != "0102030405060708" || session.TowerPhase != "selected-account" {
		t.Fatalf("persisted session = %+v", session)
	}

	payload := json.RawMessage(`{"id":"0x12d","payload_hex":"aa"}`)
	if _, err := server.Registry.DispatchDebugEvent(ctx, DebugEvent{Type: "raw_bap", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	debugPush := readEncrypted(t, clientConn, &clientCrypto)
	if debugPush.ID != MsgActivityState || debugPush.Context == 0 || hex.EncodeToString(debugPush.Payload) != "aa" {
		t.Fatalf("debug push = id %#x context %d payload %x", debugPush.ID, debugPush.Context, debugPush.Payload)
	}

	templatePayload := json.RawMessage(`{"name":"activity_state_mode4"}`)
	if _, err := server.Registry.DispatchDebugEvent(ctx, DebugEvent{Type: "template_event", Payload: templatePayload}); err != nil {
		t.Fatal(err)
	}
	templatePush := readEncrypted(t, clientConn, &clientCrypto)
	if templatePush.ID != MsgActivityState || len(templatePush.Payload) != 0x74 {
		t.Fatalf("template push = id %#x len %d", templatePush.ID, len(templatePush.Payload))
	}

	cancel()
	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("server session did not exit")
	}
}

func TestSelectCharacterRejectsStaleRuntimeKey(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{
		ID:              "test-session",
		AccountID:       "local-account",
		CharacterID:     "titan-light8",
		Kind:            "main",
		NextAppSequence: 1,
	}); err != nil {
		t.Fatal(err)
	}

	session := &Session{
		id:     "test-session",
		server: &Server{Store: store},
	}
	if err := session.selectCharacterByRuntimeKey(ctx, 0x200000000ef38648); err == nil {
		t.Fatal("unknown character key accepted")
	}
	_, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if character.ID != "titan-light8" || character.RuntimeKeyHex != "200000000ef35ec8" {
		t.Fatalf("selected character = %+v", character)
	}
}

func TestGeneratedCreateCharacterPersistsAndRespondsWithNewKey(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	session := &Session{
		id:                   "test-session",
		server:               &Server{Store: store},
		outbound:             make(chan outboundBatch, 1),
		nextGeneratedSeq:     0x232,
		nextResourceSequence: 0x23,
		generatedTokenCounts: make(map[uint16]int),
	}
	payload, err := hex.DecodeString("01f5c0603050491010101125b127f111712d912db12dcfffeffff12a3122502393b8af9f877f7f5fcd6f7f1fa77f87af9da58400")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 30, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 2 {
		t.Fatalf("create response batch len = %d, want 2", len(batch.messages))
	}
	if batch.messages[0].msgID != MsgResourceList || batch.messages[0].context != 2 {
		t.Fatalf("first create response = id %#x ctx %d", batch.messages[0].msgID, batch.messages[0].context)
	}
	if batch.messages[1].msgID != MsgGeneratedResponse {
		t.Fatalf("second create response id = %#x, want generated response", batch.messages[1].msgID)
	}
	_, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if character.Class != "warlock" || character.RuntimeKeyHex != "200000000ef38648" {
		t.Fatalf("created selected character = %+v", character)
	}
	wantCompletion := NewCreateCharacterStatus(GeneratedTokenCreateCharacter, 0x232, 0x200000000ef38648)
	if !bytes.Equal(batch.messages[1].payload, wantCompletion) {
		t.Fatalf("create completion = %x, want %x", batch.messages[1].payload, wantCompletion)
	}
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 12 {
		t.Fatalf("created item count = %d, want 12", len(items))
	}
}

func TestDebugItemReceivedBundleCanIncludeGeneratedCompletion(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		id:                   "test-session",
		outbound:             make(chan outboundBatch, 1),
		nextAppSequence:      83,
		nextResourceSequence: 0x18b,
	}
	payload := json.RawMessage(`{
		"parent_key_hex":"4000000007bad13f",
		"runtime_key_hex":"60000019d5b18807",
		"raw_bap_kind":38219,
		"marker":"sterling_0x0192_954b",
		"sequence":395,
		"generated_completion":true,
		"generated_context":1161
	}`)
	if err := session.dispatchDebugEvent(ctx, DebugEvent{Type: "item_received_bundle", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 2 {
		t.Fatalf("debug item-received batch len = %d, want 2", len(batch.messages))
	}
	resource := batch.messages[0]
	if resource.msgID != MsgResourceList || resource.context != 83 {
		t.Fatalf("debug item-received resource = id %#x ctx %d, want 0x7b ctx 83", resource.msgID, resource.context)
	}
	list, err := ParseResourceListPayload(resource.payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 2 || list.Parents[0].Sequence != 0x18b {
		t.Fatalf("debug item-received resource list = parents %d children %d seq %#x",
			list.ParentCount(), list.ChildCount(), list.Parents[0].Sequence)
	}
	completion := batch.messages[1]
	wantCompletion := NewGeneratedStatus(GeneratedTokenUseRewardPackage, 0).Marshal()
	if completion.msgID != MsgGeneratedResponse || completion.context != 1161 || !bytes.Equal(completion.payload, wantCompletion) {
		t.Fatalf("debug item-received completion = id %#x ctx %d payload %x, want id %#x ctx 1161 payload %x",
			completion.msgID, completion.context, completion.payload, MsgGeneratedResponse, wantCompletion)
	}
}

func TestDebugQuestProgressionBundleCanIncludeGeneratedCompletion(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		id:                   "test-session",
		outbound:             make(chan outboundBatch, 1),
		nextAppSequence:      20,
		nextResourceSequence: 0x107,
	}
	payload := json.RawMessage(`{
		"marker":"initial_975b_to_98b4",
		"sequence":263,
		"generated_completion":true,
		"generated_context":85
	}`)
	if err := session.dispatchDebugEvent(ctx, DebugEvent{Type: "quest_progression_bundle", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 3 {
		t.Fatalf("debug quest-progression batch len = %d, want 3", len(batch.messages))
	}
	p0 := batch.messages[0]
	if p0.msgID != MsgResourceList || p0.context != 20 {
		t.Fatalf("debug quest p0 = id %#x ctx %d, want 0x7b ctx 20", p0.msgID, p0.context)
	}
	p4 := batch.messages[1]
	if p4.msgID != MsgResourceList || p4.context != 21 {
		t.Fatalf("debug quest p4 = id %#x ctx %d, want 0x7b ctx 21", p4.msgID, p4.context)
	}
	list, err := ParseResourceListPayload(p4.payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.Parents[0].Sequence != 0x107 {
		t.Fatalf("debug quest p4 list = %+v", list)
	}
	completion := batch.messages[2]
	wantCompletion := NewGeneratedStatus(GeneratedTokenQuestProgression, 0x1070).Marshal()
	if completion.msgID != MsgGeneratedResponse || completion.context != 85 || !bytes.Equal(completion.payload, wantCompletion) {
		t.Fatalf("debug quest completion = id %#x ctx %d payload %x, want id %#x ctx 85 payload %x",
			completion.msgID, completion.context, completion.payload, MsgGeneratedResponse, wantCompletion)
	}
}

func TestDebugQuestProgressionBundleCanUseP4OnlyLiveSequence(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		id:                   "test-session",
		outbound:             make(chan outboundBatch, 1),
		nextAppSequence:      60,
		nextResourceSequence: 0x39,
	}
	payload := json.RawMessage(`{
		"marker":"initial_975b_to_98b4",
		"skip_companion_state":true
	}`)
	if err := session.dispatchDebugEvent(ctx, DebugEvent{Type: "quest_progression_bundle", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("debug p4-only quest-progression batch len = %d, want 1", len(batch.messages))
	}
	p4 := batch.messages[0]
	if p4.msgID != MsgResourceList || p4.context != 60 {
		t.Fatalf("debug p4-only quest = id %#x ctx %d, want 0x7b ctx 60", p4.msgID, p4.context)
	}
	list, err := ParseResourceListPayload(p4.payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 7 || list.Parents[0].Type != 4 || list.Parents[0].Sequence != 0x39 {
		t.Fatalf("debug p4-only quest list = %+v", list)
	}
}

func TestDebugQuestProgressionBundleAllocatesAfterObservedFixtureSequence(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{
		ID:              "test-session",
		AccountID:       "local-account",
		CharacterID:     "titan-light8",
		Kind:            "main",
		NextAppSequence: 60,
	}); err != nil {
		t.Fatal(err)
	}

	session := &Session{
		id:                   "test-session",
		server:               &Server{Store: store},
		outbound:             make(chan outboundBatch, 2),
		nextAppSequence:      60,
		nextResourceSequence: 0x38,
	}
	messages, err := session.resourceFixtureMessages(ctx, ResourceFixtureTowerSoloPostDirectorTwo)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.enqueueBatch(ctx, messages); err != nil {
		t.Fatal(err)
	}
	if got := session.peekResourceSequence(); got != 0x39 {
		t.Fatalf("next resource sequence after projected fixture = %#x, want 0x39", got)
	}

	payload := json.RawMessage(`{
		"marker":"initial_975b_to_98b4",
		"skip_companion_state":true
	}`)
	if err := session.dispatchDebugEvent(ctx, DebugEvent{Type: "quest_progression_bundle", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	<-session.outbound
	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("debug p4-only quest-progression batch len = %d, want 1", len(batch.messages))
	}
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.ParentCount() != 1 || list.Parents[0].Sequence != 0x39 {
		t.Fatalf("debug p4-only quest sequence after fixture = %+v", list)
	}
}

func TestGeneratedCreateCharacterLiveTitanPayloadPersistsTitan(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.EnsureDefaultAccount(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{
		ID:              "main-1",
		AccountID:       "local-account",
		Kind:            "main",
		NextAppSequence: 1,
	}); err != nil {
		t.Fatal(err)
	}

	session := &Session{
		id:                   "main-1",
		server:               &Server{Store: store},
		outbound:             make(chan outboundBatch, 1),
		nextGeneratedSeq:     0x370,
		nextResourceSequence: 0x37,
		generatedTokenCounts: make(map[uint16]int),
	}
	payload, err := hex.DecodeString("01f5c06070104870501051109113d111b11cb11cd11cefffeffff116510e702393b8ae96861e9d9efdbe5e1e5586ae4eaf1eac00")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 354, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 2 || batch.messages[1].msgID != MsgGeneratedResponse {
		t.Fatalf("titan create response batch = %+v", batch.messages)
	}
	_, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if character.Class != "titan" || character.Race != "human" || character.Gender != "feminine" {
		t.Fatalf("live titan created selected character = %+v", character)
	}
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 12 {
		t.Fatalf("live titan created item count = %d, want 12", len(items))
	}
}

func TestGeneratedEmptyRosterUsesDatabaseWithoutPersistingCharacter(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	session := &Session{
		id:                   "test-session",
		server:               &Server{Store: store},
		outbound:             make(chan outboundBatch, 1),
		generatedTokenCounts: make(map[uint16]int),
	}
	payload, err := hex.DecodeString("00ce44000000007bad13f0")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 5, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("empty roster response batch len = %d, want 1", len(batch.messages))
	}
	if batch.messages[0].msgID != MsgGeneratedResponse || batch.messages[0].context != 5 {
		t.Fatalf("empty roster response metadata = id %#x ctx %d", batch.messages[0].msgID, batch.messages[0].context)
	}
	assertRosterKeys(t, batch.messages[0].payload, nil)
	characters, err := store.ListCharacters(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(characters) != 0 {
		t.Fatalf("character count after empty roster = %d, want 0", len(characters))
	}
}

func TestGeneratedRosterForPersistedCreateUsesDatabase(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{
		Class:          "titan",
		Race:           "human",
		Gender:         "masculine",
		AppearanceJSON: `{"source":"test"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Character.Class != "titan" {
		t.Fatalf("created character = %+v", created.Character)
	}

	session := &Session{
		id:                   "test-session",
		server:               &Server{Store: store},
		outbound:             make(chan outboundBatch, 1),
		generatedTokenCounts: make(map[uint16]int),
	}
	payload, err := hex.DecodeString("00ce44000000007bad13f0")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 5, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("persisted create roster response batch len = %d, want 1", len(batch.messages))
	}
	if batch.messages[0].msgID != MsgGeneratedResponse || batch.messages[0].context != 5 {
		t.Fatalf("persisted create roster response metadata = id %#x ctx %d", batch.messages[0].msgID, batch.messages[0].context)
	}
	assertRosterKeys(t, batch.messages[0].payload, []uint64{mustHexKey(t, created.Character.RuntimeKeyHex)})
}

func TestNoSeedBAPSessionPersistsActivitySessionWithoutCharacter(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	server := &Server{
		Role:             "main",
		ActivityEndpoint: "127.0.0.1:30001",
		Store:            store,
		Registry:         NewRegistry(),
	}
	done := make(chan struct{})
	go func() {
		server.handleConn(ctx, serverConn)
		close(done)
	}()

	var session db.ActivitySession
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if sessions := server.Registry.Sessions(); len(sessions) > 0 {
			session, err = store.ActivitySession(ctx, sessions[0].ID)
		} else {
			err = sql.ErrNoRows
		}
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("activity session not persisted: %v", err)
	}
	if session.AccountID != "local-account" || session.CharacterID != "" {
		t.Fatalf("activity session = %+v", session)
	}
	if _, err := store.NextResourceSequence(ctx, session.ID, 4, "4000000007bad13f", 0x37); err != nil {
		t.Fatalf("resource sequence after no-seed session: %v", err)
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("server connection did not close")
	}
}

func TestActivityPrepResourcePushTargetsMainSessionOnce(t *testing.T) {
	ctx := context.Background()
	registry := NewRegistry()
	server := &Server{Registry: registry, VenusActivityPrepResourcesReady: true}
	mainSession := &Session{
		id:       "main-1",
		role:     "main",
		server:   server,
		outbound: make(chan outboundBatch, 1),
	}
	activitySession := &Session{
		id:     "activity-1",
		role:   "activity",
		server: server,
	}
	registry.register(mainSession)
	registry.register(activitySession)

	if err := activitySession.pushMainActivityPrepResources(ctx); err != nil {
		t.Fatal(err)
	}
	batch := <-mainSession.outbound
	if len(batch.messages) != 4 {
		t.Fatalf("activity prep batch len = %d, want 4", len(batch.messages))
	}
	for i, wantContext := range []uint32{11, 12, 13, 14} {
		if batch.messages[i].msgID != MsgResourceList || batch.messages[i].context != wantContext {
			t.Fatalf("activity prep message %d = id %#x ctx %d, want 0x7b ctx %d", i, batch.messages[i].msgID, batch.messages[i].context, wantContext)
		}
	}

	if err := activitySession.pushMainActivityPrepResources(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case extra := <-mainSession.outbound:
		t.Fatalf("unexpected second activity prep batch: %+v", extra)
	default:
	}
}

func TestActivityPrepDelayOverride(t *testing.T) {
	session := &Session{server: &Server{ActivityPrepDelay: 4 * time.Second}}
	if got := session.activityPrepDelay(3100 * time.Millisecond); got != 4*time.Second {
		t.Fatalf("activity prep delay = %s, want 4s", got)
	}
	session.server.ActivityPrepDelay = 0
	if got := session.activityPrepDelay(3100 * time.Millisecond); got != 3100*time.Millisecond {
		t.Fatalf("default activity prep delay = %s, want 3.1s", got)
	}
}

func TestPreloadMarsActivityPrepFixturesUsesDestinationProjection(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination":            "mars",
		"destination_projection_mode": DestinationProjectionModeMarsExclusionZoneFullCompanions,
	}); err != nil {
		t.Fatal(err)
	}
	session := &Session{
		id:     "main-1",
		role:   "main",
		server: &Server{Store: store},
	}
	loaded, err := session.preloadResourceFixtures(ctx,
		ResourceFixtureTowerSoloActivityPrepOne,
		ResourceFixtureTowerSoloActivityPrepTwo,
		ResourceFixtureTowerSoloActivityPrepThree,
		ResourceFixtureTowerSoloActivityPrepFour,
	)
	if err != nil {
		t.Fatal(err)
	}
	if loaded != 5 {
		t.Fatalf("preloaded Mars activity-prep fixtures = %d, want 5", loaded)
	}
}

func TestMarsActivationOverrideProjectsEarlyAndFinalRows(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination":            "mars",
		"destination_projection_mode": DestinationProjectionModeMarsExclusionZoneFullCompanions,
	}); err != nil {
		t.Fatal(err)
	}
	session := &Session{
		id:   "main-1",
		role: "main",
		server: &Server{
			Store:                     store,
			ActivityAuthorityOverride: ActivityAuthorityOverridePatrolPlainsOasisMarsActivation,
		},
	}
	early, err := session.resourceFixtureMessages(ctx, ResourceFixtureTowerSolo0068Director)
	if err != nil {
		t.Fatal(err)
	}
	var targetContexts []uint32
	for _, message := range early {
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != BAP7BTokenSelectedActivity ||
					child.Key != selectedCharacterResourceKey ||
					len(child.Body)*8 < cosmodromePatrolPrepBroadRootOrdinalBit+32 {
					continue
				}
				if bitRangeEqual(child.Body, cosmodromePatrolPrepBroadIndexBit, encodeBiasedI16(marsExclusionActivationActivityIndex), 16) &&
					readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32) == biasedActivityRootOrdinalZero+uint64(marsExclusionActivationRootOrdinal) {
					t.Fatalf("context %d retained the exact 192/13 activation row", message.context)
				}
				if bitRangeEqual(child.Body, cosmodromePatrolPrepBroadIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16) &&
					readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32) == biasedActivityRootOrdinalZero+uint64(patrolPlainsActivityRootOrdinal) {
					targetContexts = append(targetContexts, message.context)
				}
			}
		}
	}
	if want := []uint32{492, 498}; !slices.Equal(targetContexts, want) {
		t.Fatalf("early target contexts = %v, want %v", targetContexts, want)
	}

	final, err := session.resourceFixtureMessages(ctx,
		ResourceFixtureTowerSoloActivityPrepOne,
		ResourceFixtureTowerSoloActivityPrepTwo,
		ResourceFixtureTowerSoloActivityPrepThree,
		ResourceFixtureTowerSoloActivityPrepFour,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(final) != 5 {
		t.Fatalf("final Mars preparation messages = %d, want 5", len(final))
	}
	finalRewritten := 0
	for _, message := range final {
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Key != selectedCharacterResourceKey {
					continue
				}
				switch child.Token {
				case BAP7BTokenCompactActivity:
					if bitRangeEqual(child.Body, cosmodromePatrolPrepCompactIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16) {
						finalRewritten++
					}
				case BAP7BTokenSelectedActivity:
					if len(child.Body)*8 >= cosmodromePatrolPrepBroadRootOrdinalBit+32 &&
						bitRangeEqual(child.Body, cosmodromePatrolPrepBroadIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16) &&
						readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32) == biasedActivityRootOrdinalZero+uint64(patrolPlainsActivityRootOrdinal) {
						finalRewritten++
					}
				}
			}
		}
	}
	if finalRewritten != 2 {
		t.Fatalf("final preparation rewrites = %d, want compact+broad 2", finalRewritten)
	}
}

func TestPatrolPlainsMarsActivityPrepUsesHandoff(t *testing.T) {
	session := &Session{
		role:                "main",
		marsMissionSelected: true,
		server:              &Server{ActivityAuthorityOverride: ActivityAuthorityOverridePatrolPlainsOasis},
	}
	if !session.usesMarsActivityHandoffPrep() {
		t.Fatal("Mars/Oasis authority override did not select handoff-anchored prep")
	}
	session.server.ActivityAuthorityOverride = ""
	if session.usesMarsActivityHandoffPrep() {
		t.Fatal("ordinary Mars mission unexpectedly selected handoff-anchored prep")
	}
}

func TestPatrolPlainsPostDirectorDelay(t *testing.T) {
	handoffAt := time.Unix(100, 0)
	session := &Session{
		role:                     "main",
		server:                   &Server{ActivityAuthorityOverride: ActivityAuthorityOverridePatrolPlainsOasis},
		cosmodromePatrolSelected: true,
		activityHandoffAt:        handoffAt,
	}
	if got := session.patrolPlainsPostDirectorDelay(handoffAt.Add(800 * time.Millisecond)); got != 450*time.Millisecond {
		t.Fatalf("early post-Director delay = %s, want 450ms", got)
	}
	if got := session.patrolPlainsPostDirectorDelay(handoffAt.Add(1250 * time.Millisecond)); got != 0 {
		t.Fatalf("on-time post-Director delay = %s, want 0", got)
	}
	session.server.ActivityAuthorityOverride = ""
	if got := session.patrolPlainsPostDirectorDelay(handoffAt); got != 0 {
		t.Fatalf("ordinary patrol post-Director delay = %s, want 0", got)
	}
}

func TestWaitForActivityPostDirectorGate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "activity-join.ready")
	done := make(chan error, 1)
	go func() {
		time.Sleep(20 * time.Millisecond)
		done <- os.WriteFile(path, nil, 0o600)
	}()
	if err := waitForActivityPostDirectorGate(context.Background(), path, time.Second); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestVenusMissionHeartbeatTwoOmitsConnectionResourcesUntilPeerHandoffReady(t *testing.T) {
	ctx := context.Background()
	setupBody := make([]byte, SelectedAccountSetup03BodyLen)
	setup := NewSelectedAccountRequest([8]byte{}, SAJoinRequest, setupBody, [4]byte{}).Marshal()
	activitySession := &Session{
		outbound:                     make(chan outboundBatch, 3),
		selectedAccountCapturedSetup: append([]byte(nil), setup...),
		selectedAccountLiveSetup:     append([]byte(nil), setup...),
	}
	kinds := []SelectedAccountKind{0x05, 0x01, 0x02, 0x0b, 0x01, 0x02, 0x12}
	responses := make([]SelectedAccountResponse, len(kinds))
	for i, kind := range kinds {
		responses[i] = SelectedAccountResponse{RowKind: kind, Context: uint32(i + 1)}
	}

	done := make(chan error, 1)
	go func() {
		for range 3 {
			batch := <-activitySession.outbound
			if batch.done == nil {
				done <- fmt.Errorf("activity batch has no completion channel")
				return
			}
			batch.done <- nil
		}
		done <- nil
	}()
	interleaved, err := activitySession.sendVenusMissionHeartbeatTwoInterleaved(ctx, responses)
	if err != nil {
		t.Fatal(err)
	}
	if !interleaved {
		t.Fatal("Venus heartbeat-2 burst was not recognized")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestVenusMissionHeartbeatTwoInterleavesActivityAndMainBatches(t *testing.T) {
	ctx := context.Background()
	registry := NewRegistry()
	server := &Server{Registry: registry, VenusActivityPrepResourcesReady: true}
	mainSession := &Session{
		id:       "main-1",
		role:     "main",
		server:   server,
		outbound: make(chan outboundBatch, 3),
	}
	activitySession := &Session{
		id:       "activity-1",
		role:     "activity",
		server:   server,
		outbound: make(chan outboundBatch, 3),
	}
	registry.register(mainSession)
	registry.register(activitySession)

	var mu sync.Mutex
	var order []string
	record := func(label string, batches <-chan outboundBatch, count int, done chan<- struct{}) {
		for range count {
			batch := <-batches
			mu.Lock()
			order = append(order, fmt.Sprintf("%s:%d", label, len(batch.messages)))
			mu.Unlock()
			if batch.done != nil {
				batch.done <- nil
			}
		}
		done <- struct{}{}
	}
	done := make(chan struct{}, 2)
	go record("activity", activitySession.outbound, 3, done)
	go record("main", mainSession.outbound, 3, done)

	kinds := []SelectedAccountKind{0x05, 0x01, 0x02, 0x0b, 0x01, 0x02, 0x12}
	responses := make([]SelectedAccountResponse, len(kinds))
	for i, kind := range kinds {
		responses[i] = SelectedAccountResponse{RowKind: kind, Context: uint32(i + 1)}
	}
	interleaved, err := activitySession.sendVenusMissionHeartbeatTwoInterleaved(ctx, responses)
	if err != nil {
		t.Fatal(err)
	}
	if !interleaved {
		t.Fatal("Venus heartbeat-2 burst was not recognized")
	}
	<-done
	<-done

	want := []string{"activity:3", "main:2", "main:1", "activity:3", "main:1", "activity:1"}
	if fmt.Sprint(order) != fmt.Sprint(want) {
		t.Fatalf("cross-session batch order = %v, want %v", order, want)
	}
	if !mainSession.consumeVenusPreLateResourcePending() {
		t.Fatal("Venus activity-prep interleave did not arm the pre-late resource")
	}
}

func TestWorldMissionSecondaryActivityDetection(t *testing.T) {
	registry := NewRegistry()
	server := &Server{Registry: registry}
	mainSession := &Session{id: "main-1", role: "main", server: server, worldMissionSelected: true}
	firstActivity := &Session{id: "activity-2", role: "activity", server: server}
	secondActivity := &Session{id: "activity-3", role: "activity", server: server}
	registry.register(mainSession)
	registry.register(firstActivity)
	firstActivity.noteWorldMissionActivityPhase()
	if firstActivity.isWorldMissionSecondaryActivity() {
		t.Fatal("first Venus activity session classified as secondary")
	}
	registry.register(secondActivity)
	secondActivity.noteWorldMissionActivityPhase()
	if !secondActivity.isWorldMissionSecondaryActivity() {
		t.Fatal("second simultaneous Venus activity session not classified as world phase")
	}
	firstActivity.serviceToken = [8]byte{0, 0, 0xf1, 0x37, 0x6a, 0x2d, 0xc7, 0x28}
	secondActivity.serviceToken = firstActivity.serviceToken
	secondActivity.ensureDistinctWorldServiceToken()
	if secondActivity.serviceToken == firstActivity.serviceToken {
		t.Fatal("secondary Venus activity session retained the primary service token")
	}
	if got, ok := registry.otherActivityServiceToken(secondActivity.id); !ok || got != firstActivity.serviceToken {
		t.Fatalf("linked primary activity token = %x, ok=%v, want %x", got, ok, firstActivity.serviceToken)
	}
	registry.noteWorldMissionHandoff()
	missionHost := &Session{id: "activity-4", role: "activity", server: server, serviceToken: firstActivity.serviceToken}
	registry.register(missionHost)
	missionHost.noteWorldMissionActivityPhase()
	if !missionHost.isWorldMissionHostActivity() || missionHost.isWorldMissionSecondaryActivity() {
		t.Fatal("post-handoff Venus activity session not classified as mission host")
	}
	missionHost.ensureDistinctWorldServiceToken()
	if missionHost.serviceToken == firstActivity.serviceToken {
		t.Fatal("Venus mission-host session retained the primary service token")
	}
}

func TestResourceFixtureMessagesUseDestinationProjectionMode(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination":            "moon",
		"orbit_background":            "moon",
		"destination_projection_mode": DestinationProjectionModeMoonP0P2P4,
	}); err != nil {
		t.Fatal(err)
	}

	session := &Session{
		id:     "main-1",
		role:   "main",
		server: &Server{Store: store},
	}
	messages, err := session.resourceFixtureMessages(ctx, ResourceFixtureTowerSoloAckGateTwo, ResourceFixtureTowerSolo0068Director)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages len = %d, want 2", len(messages))
	}
	wantP0, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonUnlockedAckGateTwo)
	if err != nil || !ok {
		t.Fatalf("load moon p0 fixture ok=%v err=%v", ok, err)
	}
	wantDirector, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonUnlocked0068Director)
	if err != nil || !ok {
		t.Fatalf("load moon director fixture ok=%v err=%v", ok, err)
	}
	if messages[0].context != wantP0.Context || !bytes.Equal(messages[0].payload, wantP0.Payload) {
		t.Fatalf("first message ctx=%d len=%d, want ctx=%d len=%d", messages[0].context, len(messages[0].payload), wantP0.Context, len(wantP0.Payload))
	}
	gotDirector, err := ParseResourceListPayload(messages[1].payload)
	if err != nil {
		t.Fatal(err)
	}
	wantDirectorList := wantDirector.List.Clone()
	for i := range wantDirectorList.Parents {
		wantDirectorList.Parents[i].Sequence = gotDirector.Parents[i].Sequence
	}
	wantDirectorPayload, err := wantDirectorList.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	if messages[1].context != wantDirector.Context || !bytes.Equal(messages[1].payload, wantDirectorPayload) {
		t.Fatalf("second message ctx=%d len=%d, want ctx=%d len=%d after live sequence projection", messages[1].context, len(messages[1].payload), wantDirector.Context, len(wantDirectorPayload))
	}
}

func TestGeneratedCompletionRosterIgnoresDestinationCapture(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination": "venus",
		"orbit_background": "venus",
	}); err != nil {
		t.Fatal(err)
	}
	session := &Session{
		id:     "main-1",
		role:   "main",
		server: &Server{Store: store},
	}
	message, err := session.generatedCompletionMessage(0x00ce, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	assertRosterKeys(t, message.payload, []uint64{0x200000000ef35ec8})
}

func TestGeneratedCompletionProjectsSimpleFixtureStatusToLiveSequence(t *testing.T) {
	session := &Session{nextGeneratedSeq: 0x620}
	message, err := session.generatedCompletionMessage(GeneratedTokenActivityParticipation, 3, 218)
	if err != nil {
		t.Fatal(err)
	}
	if message.msgID != MsgGeneratedResponse || message.context != 218 {
		t.Fatalf("generated completion envelope = id %#x context %d", message.msgID, message.context)
	}
	if got := hex.EncodeToString(message.payload); got != "00c802be1800000620" {
		t.Fatalf("generated completion payload = %s, want live sequence 0x620", got)
	}
	if session.nextGeneratedSeq != 0x630 {
		t.Fatalf("next generated sequence = %#x, want 0x630", session.nextGeneratedSeq)
	}
}

func writeClear(t *testing.T, conn net.Conn, msgID uint16, context uint32, payload []byte) {
	t.Helper()
	if _, err := conn.Write(BuildClearBAPMessage(msgID, context, payload)); err != nil {
		t.Fatal(err)
	}
}

func readClear(t *testing.T, conn net.Conn) Plaintext {
	t.Helper()
	frame, err := ReadFrame(conn, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if frame.Kind != FrameKindClear {
		t.Fatalf("frame kind = %d, want clear", frame.Kind)
	}
	plain, err := ParsePlaintext(frame.Body)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

func writeEncrypted(t *testing.T, conn net.Conn, crypto *sessionCrypto, msgID uint16, context uint32, payload []byte) {
	t.Helper()
	frame, err := encryptedBAPMessage(crypto, msgID, context, payload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(frame); err != nil {
		t.Fatal(err)
	}
}

func readEncrypted(t *testing.T, conn net.Conn, crypto *sessionCrypto) Plaintext {
	t.Helper()
	frame, err := ReadFrame(conn, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if frame.Kind != FrameKindEncrypted {
		t.Fatalf("frame kind = %d, want encrypted", frame.Kind)
	}
	if len(frame.Body) < bapGCMTagSize {
		t.Fatalf("encrypted body too short: %d", len(frame.Body))
	}
	plaintext, err := crypto.openClientFrame(frame.Body[:bapGCMTagSize], frame.Body[bapGCMTagSize:])
	if err != nil {
		t.Fatal(err)
	}
	plain, err := ParsePlaintext(plaintext)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

func TestWorldMissionSelectorResetsPostDirectorResourceProfile(t *testing.T) {
	session := &Session{
		directorResourcePushed:       true,
		postDirector02BEMapResources: true,
		activityPrepResourcesPushed:  true,
	}

	session.markDirectorSelection(true, true)
	if !session.directorResourcePushed {
		t.Fatal("world mission selector did not arm the post-selection resource push")
	}
	if sendResources, repeatStatus := session.consumePostDirector02BEState(); !sendResources || repeatStatus {
		t.Fatalf("world mission post-director state = send %v repeat %v, want true/false", sendResources, repeatStatus)
	}
	if !session.consumeActivityPrepResourcesPush() {
		t.Fatal("world mission selector did not reset the activity-prep resource gate")
	}
	got := session.resourceFixtureNamesForProfile("", ResourceFixtureTowerSoloPostDirectorOne)
	if !sameStrings(got, []string{ResourceFixtureVenusMissionPostDirectorOne}) {
		t.Fatalf("world mission post-director fixtures = %#v", got)
	}

	session.markDirectorSelection(false, true)
	got = session.resourceFixtureNamesForProfile("", ResourceFixtureTowerSoloPostDirectorOne)
	if !sameStrings(got, []string{ResourceFixtureTowerSoloPostDirectorOne}) {
		t.Fatalf("Tower post-director fixtures = %#v", got)
	}
}

func TestEmptyDirectorSelectorDoesNotArmPostDirectorResources(t *testing.T) {
	session := &Session{}
	session.markDirectorSelection(false, false)
	if session.directorResourcePushed {
		t.Fatal("empty director selector armed post-selection resources")
	}
	if sendResources, repeatStatus := session.consumePostDirector02BEState(); sendResources || repeatStatus {
		t.Fatalf("empty selector post-director state = send %v repeat %v, want false/false", sendResources, repeatStatus)
	}
}

func TestInitializationDirectorResourceDoesNotArmPostDirectorResources(t *testing.T) {
	session := &Session{directorResourcePushed: true}
	if sendResources, repeatStatus := session.consumePostDirector02BEState(); sendResources || repeatStatus {
		t.Fatalf("initialization Director resource post-director state = send %v repeat %v, want false/false", sendResources, repeatStatus)
	}
	session.markDirectorSelection(true, true)
	if sendResources, repeatStatus := session.consumePostDirector02BEState(); !sendResources || repeatStatus {
		t.Fatalf("launch selection post-director state = send %v repeat %v, want true/false", sendResources, repeatStatus)
	}
}

func TestWorldMissionSelectionProjectsActivityServiceLocator(t *testing.T) {
	registry := NewRegistry()
	mainSession := &Session{
		id:                   "main-1",
		role:                 "main",
		worldMissionSelected: true,
	}
	registry.register(mainSession)

	if !registry.hasWorldMissionSelection() {
		t.Fatal("registry did not expose the main session's world-mission selection")
	}

	activitySession := &Session{
		id:     "activity-2",
		role:   "activity",
		server: &Server{Registry: registry},
	}
	if got := activitySession.serviceSelectLocator(); got != "ad-astra@activity-2@tiger.service" {
		t.Fatalf("Venus service locator = %q", got)
	}
}

func TestMoonMissionSelectionProjectsSingleActivityServiceLocator(t *testing.T) {
	registry := NewRegistry()
	mainSession := &Session{
		id:                  "main-1",
		role:                "main",
		moonMissionSelected: true,
	}
	registry.register(mainSession)

	if !registry.hasMoonMissionSelection() {
		t.Fatal("registry did not expose the main session's Moon mission selection")
	}
	if registry.hasWorldMissionSelection() {
		t.Fatal("Moon mission incorrectly activated the Venus world-mission branch")
	}

	activitySession := &Session{
		id:     "activity-2",
		role:   "activity",
		server: &Server{Registry: registry},
	}
	if got := activitySession.serviceSelectLocator(); got != "ad-astra@activity-2@tiger.service" {
		t.Fatalf("Moon service locator = %q", got)
	}
}

func TestMarsMissionSelectionProjectsSingleActivityServiceLocator(t *testing.T) {
	registry := NewRegistry()
	mainSession := &Session{
		id:                  "main-1",
		role:                "main",
		marsMissionSelected: true,
	}
	registry.register(mainSession)

	if !registry.hasMarsMissionSelection() {
		t.Fatal("registry did not expose the main session's Mars mission selection")
	}
	if registry.hasWorldMissionSelection() {
		t.Fatal("Mars mission incorrectly activated the Venus world-mission branch")
	}

	activitySession := &Session{
		id:     "activity-2",
		role:   "activity",
		server: &Server{Registry: registry},
	}
	if got := activitySession.serviceSelectLocator(); got != "ad-astra@activity-2@tiger.service" {
		t.Fatalf("Mars service locator = %q", got)
	}
}

func TestCosmodromePatrolSelectionProjectsLocalServiceLocator(t *testing.T) {
	registry := NewRegistry()
	mainSession := &Session{
		id:                       "main-1",
		role:                     "main",
		cosmodromePatrolSelected: true,
	}
	registry.register(mainSession)

	if !registry.hasCosmodromePatrolSelection() {
		t.Fatal("registry did not expose the main session's Cosmodrome patrol selection")
	}
	activitySession := &Session{
		id:     "activity-2",
		role:   "activity",
		server: &Server{Registry: registry},
	}
	if got := activitySession.serviceSelectLocator(); got != "ad-astra@activity-2@tiger.service" {
		t.Fatalf("Cosmodrome patrol service locator = %q", got)
	}
}

func TestMoonDirectorSelectionUsesMoonFixtureWithoutVenusTopology(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		id:       "main-1",
		role:     "main",
		server:   &Server{Registry: NewRegistry()},
		outbound: make(chan outboundBatch, 1),
	}
	request := wire.NewEncoder()
	request.Varint(1, 2)
	request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	request.Varint(3, 0x1234)
	request.Bytes(11, moonDarkBeyondDirectorSelectionRaw)
	if err := session.handleDirector(ctx, Plaintext{
		ID:      MsgDirectorActivityReq,
		Context: 44,
		Payload: request.BytesValue(),
	}); err != nil {
		t.Fatal(err)
	}

	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("Moon Director response batch len = %d, want 1", len(batch.messages))
	}
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureMoonDarkBeyondSubtype4)
	if err != nil || !ok {
		t.Fatalf("load Moon Director fixture: ok=%v err=%v", ok, err)
	}
	expected, ok := RewriteDirectorActivityStatusToken(fixture.Payload, encodeProtoVarint(0x1234))
	if !ok {
		t.Fatal("rewrite expected Moon Director token")
	}
	got := batch.messages[0]
	if got.msgID != MsgDirectorActivityResp || got.context != 44 || !bytes.Equal(got.payload, expected) {
		t.Fatalf("Moon Director response = id %#x ctx %d len %d", got.msgID, got.context, len(got.payload))
	}
	if !session.moonMissionSelected || session.worldMissionSelected {
		t.Fatalf("Moon selection flags = moon:%v world:%v", session.moonMissionSelected, session.worldMissionSelected)
	}
}

func TestMarsDirectorSelectionUsesMarsFixtureWithoutVenusTopology(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		id:       "main-1",
		role:     "main",
		server:   &Server{Registry: NewRegistry()},
		outbound: make(chan outboundBatch, 1),
	}
	request := wire.NewEncoder()
	request.Varint(1, 2)
	request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	request.Varint(3, 0x1234)
	request.Bytes(11, marsExclusionZoneDirectorSelectionRaw)
	if err := session.handleDirector(ctx, Plaintext{
		ID:      MsgDirectorActivityReq,
		Context: 44,
		Payload: request.BytesValue(),
	}); err != nil {
		t.Fatal(err)
	}

	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("Mars Director response batch len = %d, want 1", len(batch.messages))
	}
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureMarsExclusionZoneSubtype4)
	if err != nil || !ok {
		t.Fatalf("load Mars Director fixture: ok=%v err=%v", ok, err)
	}
	expected, ok := RewriteDirectorActivityStatusToken(fixture.Payload, encodeProtoVarint(0x1234))
	if !ok {
		t.Fatal("rewrite expected Mars Director token")
	}
	got := batch.messages[0]
	if got.msgID != MsgDirectorActivityResp || got.context != 44 || !bytes.Equal(got.payload, expected) {
		t.Fatalf("Mars Director response = id %#x ctx %d len %d", got.msgID, got.context, len(got.payload))
	}
	if !session.marsMissionSelected || session.moonMissionSelected || session.worldMissionSelected {
		t.Fatalf("Mars selection flags = mars:%v moon:%v world:%v", session.marsMissionSelected, session.moonMissionSelected, session.worldMissionSelected)
	}
}

func TestTowerDirectorSelectionCanRouteThroughMarsCarrierOverride(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		id:       "main-1",
		role:     "main",
		server:   &Server{Registry: NewRegistry(), ActivityLaunchOverride: ActivityLaunchOverrideMarsExclusion},
		outbound: make(chan outboundBatch, 1),
	}
	request := wire.NewEncoder()
	request.Varint(1, 2)
	request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	request.Varint(3, 0x1234)
	request.Bytes(11, towerDirectorSelectionRaw)
	if err := session.handleDirector(ctx, Plaintext{
		ID:      MsgDirectorActivityReq,
		Context: 44,
		Payload: request.BytesValue(),
	}); err != nil {
		t.Fatal(err)
	}

	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("Mars carrier Director response batch len = %d, want 1", len(batch.messages))
	}
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureMarsExclusionZoneSubtype4)
	if err != nil || !ok {
		t.Fatalf("load Mars Director fixture: ok=%v err=%v", ok, err)
	}
	expected, ok := RewriteDirectorActivityStatusToken(fixture.Payload, encodeProtoVarint(0x1234))
	if !ok {
		t.Fatal("rewrite expected Mars Director token")
	}
	got := batch.messages[0]
	if got.msgID != MsgDirectorActivityResp || got.context != 44 || !bytes.Equal(got.payload, expected) {
		t.Fatalf("Mars carrier Director response = id %#x ctx %d len %d", got.msgID, got.context, len(got.payload))
	}
	if !session.marsMissionSelected || session.moonMissionSelected || session.worldMissionSelected {
		t.Fatalf("Mars carrier selection flags = mars:%v moon:%v world:%v", session.marsMissionSelected, session.moonMissionSelected, session.worldMissionSelected)
	}
}

func TestTowerDirectorSelectionCanRouteThroughCosmodromePatrolCarrierOverride(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	session := &Session{
		id:       "main-1",
		role:     "main",
		server:   &Server{Registry: NewRegistry(), ActivityLaunchOverride: ActivityLaunchOverrideCosmodromePatrol},
		outbound: make(chan outboundBatch, 1),
	}
	request := wire.NewEncoder()
	request.Varint(1, 2)
	request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	request.Varint(3, 0x1234)
	request.Bytes(11, towerDirectorSelectionRaw)
	if err := session.handleDirector(ctx, Plaintext{
		ID:      MsgDirectorActivityReq,
		Context: 44,
		Payload: request.BytesValue(),
	}); err != nil {
		t.Fatal(err)
	}

	batch := <-session.outbound
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureCosmodromePatrolSubtype4)
	if err != nil || !ok {
		t.Fatalf("load Cosmodrome patrol Director fixture: ok=%v err=%v", ok, err)
	}
	expected, ok := RewriteDirectorActivityStatusToken(fixture.Payload, encodeProtoVarint(0x1234))
	if !ok {
		t.Fatal("rewrite expected Cosmodrome patrol Director token")
	}
	if len(batch.messages) != 1 || !bytes.Equal(batch.messages[0].payload, expected) {
		t.Fatalf("Cosmodrome patrol Director response batch len = %d", len(batch.messages))
	}
	if !session.cosmodromePatrolSelected || session.marsMissionSelected || session.worldMissionSelected {
		t.Fatalf("Cosmodrome patrol selection flags = patrol:%v mars:%v world:%v",
			session.cosmodromePatrolSelected, session.marsMissionSelected, session.worldMissionSelected)
	}
}

func TestVenusDirectorSelectionCanRouteThroughCosmodromePatrolCarrierOverride(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	session := &Session{
		id:       "main-1",
		role:     "main",
		server:   &Server{Registry: NewRegistry(), ActivityLaunchOverride: ActivityLaunchOverrideCosmodromePatrolVenusCarrier},
		outbound: make(chan outboundBatch, 1),
	}
	request := wire.NewEncoder()
	request.Varint(1, 2)
	request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	request.Varint(3, 0x1234)
	request.Bytes(11, venusIshtarDirectorSelectionRaw)
	if err := session.handleDirector(ctx, Plaintext{
		ID:      MsgDirectorActivityReq,
		Context: 44,
		Payload: request.BytesValue(),
	}); err != nil {
		t.Fatal(err)
	}

	batch := <-session.outbound
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureCosmodromePatrolSubtype4)
	if err != nil || !ok {
		t.Fatalf("load Cosmodrome patrol Director fixture: ok=%v err=%v", ok, err)
	}
	expected, ok := RewriteDirectorActivityStatusToken(fixture.Payload, encodeProtoVarint(0x1234))
	if !ok {
		t.Fatal("rewrite expected Cosmodrome patrol Director token")
	}
	if len(batch.messages) != 1 || !bytes.Equal(batch.messages[0].payload, expected) {
		t.Fatalf("Cosmodrome patrol Director response batch len = %d", len(batch.messages))
	}
	if !session.cosmodromePatrolSelected || session.marsMissionSelected || !session.worldMissionSelected {
		t.Fatalf("staged Cosmodrome patrol Venus-carrier flags = patrol:%v mars:%v world:%v",
			session.cosmodromePatrolSelected, session.marsMissionSelected, session.worldMissionSelected)
	}
	postDirector := session.resourceFixtureNamesForProfile("", ResourceFixtureTowerSoloPostDirectorOne)
	if !sameStrings(postDirector, []string{ResourceFixtureVenusMissionPostDirectorOne}) {
		t.Fatalf("staged Venus post-Director fixtures = %#v", postDirector)
	}
	activityPrep := session.resourceFixtureNamesForProfile("", ResourceFixtureTowerSoloActivityPrepOne)
	if !sameStrings(activityPrep, []string{ResourceFixtureCosmodromePatrolActivityPrepOne}) {
		t.Fatalf("staged Cosmodrome activity-prep fixtures = %#v", activityPrep)
	}
}

func TestVenusInitializationCompletesCapturedDirectorResource(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination": "venus",
		"orbit_background": "venus",
	}); err != nil {
		t.Fatal(err)
	}

	session := &Session{
		id:                   "main-1",
		role:                 "main",
		server:               &Server{Store: store},
		outbound:             make(chan outboundBatch, 1),
		ackGateResourcesSent: true,
		nextGeneratedSeq:     defaultGeneratedSequenceStart,
		nextResourceSequence: 7,
	}
	if err := session.handleStatus20(ctx, Plaintext{ID: 0x20, Context: 44}); err != nil {
		t.Fatal(err)
	}
	if !session.pendingDirectorStatus20 || session.directorResourcePushed {
		t.Fatalf("Venus initialization status state = %+v", session.Snapshot())
	}
	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 45, Payload: []byte{0x00, 0x68, 0x00}}); err != nil {
		t.Fatal(err)
	}
	if !session.pendingDirector0068 {
		t.Fatal("Venus initialization did not defer generated 0x0068")
	}
	if err := session.handleStatus12(ctx, Plaintext{ID: 0x12, Context: 46, Payload: []byte{0x00, 0x4c, 0x54, 0x86, 0xfb, 0x7e, 0x3c, 0x00}}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 4 {
		t.Fatalf("Venus initialization completion batch len = %d, want 4", len(batch.messages))
	}
	if got := batch.messages[0]; got.msgID != 0x21 || got.context != 44 || hex.EncodeToString(got.payload) != "00c82000" {
		t.Fatalf("Venus initialization status = %+v", got)
	}
	if got := batch.messages[1]; got.msgID != MsgResourceList || got.context != 9 {
		t.Fatalf("Venus Director resource = %+v", got)
	} else if list, err := ParseResourceListPayload(got.payload); err != nil {
		t.Fatal(err)
	} else if len(list.Parents) != 1 || list.Parents[0].Sequence != 7 {
		t.Fatalf("Venus Director resource parents = %+v", list.Parents)
	}
	if got := batch.messages[2]; got.msgID != MsgGeneratedResponse || got.context != 45 {
		t.Fatalf("Venus generated completion = %+v", got)
	}
	if got := batch.messages[3]; got.msgID != 0x13 || got.context != 46 {
		t.Fatalf("Venus token status = %+v", got)
	}
}

func TestVenusPostDirectorCompletionOmitsRetailWorldState(t *testing.T) {
	ctx := context.Background()
	registry := NewRegistry()
	session := &Session{
		id:                   "main-1",
		role:                 "main",
		server:               &Server{Registry: registry},
		outbound:             make(chan outboundBatch, 1),
		worldMissionSelected: true,
		nextGeneratedSeq:     defaultGeneratedSequenceStart,
		nextResourceSequence: defaultResourceSequenceStart,
	}
	if err := session.sendPostDirector02BE(ctx, 99); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 1 {
		t.Fatalf("post-Director batch len = %d, want completion only", len(batch.messages))
	}
	if got := batch.messages[0]; got.msgID != MsgGeneratedResponse || got.context != 99 {
		t.Fatalf("post-Director completion = id %#x ctx %d", got.msgID, got.context)
	}
}

func TestVenusPeerSequenceProjectsSelectionResourcesOntoLiveVersions(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination": "venus",
		"orbit_background": "venus",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{
		ID:          "main-1",
		AccountID:   "local-account",
		CharacterID: "titan-light8",
		Kind:        "main",
	}); err != nil {
		t.Fatal(err)
	}
	accountKey := fmt.Sprintf("%016x", defaultAccountParentKey)
	if sequence, err := store.NextResourceSequence(ctx, "main-1", 4, accountKey, 6); err != nil || sequence != 6 {
		t.Fatalf("seed account resource sequence: sequence=%#x err=%v", sequence, err)
	}
	if sequence, err := store.NextResourceSequence(ctx, "main-1", 2, accountKey, 4); err != nil || sequence != 4 {
		t.Fatalf("seed type-2 resource sequence: sequence=%#x err=%v", sequence, err)
	}
	session := &Session{
		id:                   "main-1",
		role:                 "main",
		server:               &Server{Store: store, VenusPeerReservationSequenceReady: true},
		outbound:             make(chan outboundBatch, 2),
		nextGeneratedSeq:     defaultGeneratedSequenceStart,
		generatedTokenCounts: map[uint16]int{GeneratedTokenActivityParticipation: 2},
		nextResourceSequence: 7,
	}

	assertBatch := func(batch outboundBatch, contexts []uint32, parentTypes []uint32, sequences []uint32, completionContext uint32) {
		t.Helper()
		if len(batch.messages) != len(contexts)+1 {
			t.Fatalf("selection batch len = %d, want %d", len(batch.messages), len(contexts)+1)
		}
		for i := range contexts {
			message := batch.messages[i]
			if message.msgID != MsgResourceList || message.context != contexts[i] {
				t.Fatalf("selection resource %d = %+v", i, message)
			}
			list, err := ParseResourceListPayload(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			if len(list.Parents) != 1 || list.Parents[0].Type != parentTypes[i] || list.Parents[0].Sequence != sequences[i] {
				t.Fatalf("selection resource context %d parents = %+v", contexts[i], list.Parents)
			}
		}
		completion := batch.messages[len(contexts)]
		if completion.msgID != MsgGeneratedResponse || completion.context != completionContext {
			t.Fatalf("selection completion = %+v", completion)
		}
	}

	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 90, Payload: []byte{0x02, 0xbe, 0x00}}); err != nil {
		t.Fatal(err)
	}
	assertBatch(<-session.outbound,
		[]uint32{63, 64, 65},
		[]uint32{4, 2, 4},
		[]uint32{7, 5, 8},
		90,
	)

	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 91, Payload: []byte{0x02, 0xbe, 0x00}}); err != nil {
		t.Fatal(err)
	}
	assertBatch(<-session.outbound,
		[]uint32{66, 67, 68, 69},
		[]uint32{2, 4, 2, 4},
		[]uint32{6, 9, 7, 10},
		91,
	)
}

func TestVenusLiveSequenceResourceFixturesApplyMissionProjection(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		server:               &Server{},
		worldMissionSelected: true,
		nextResourceSequence: defaultResourceSequenceStart,
	}
	messages, err := session.liveSequenceResourceFixtureMessages(ctx,
		ResourceFixtureTowerSoloActivityPrepOne,
		ResourceFixtureTowerSoloActivityPrepTwo,
		ResourceFixtureTowerSoloActivityPrepThree,
		ResourceFixtureTowerSoloActivityPrepFour,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 4 {
		t.Fatalf("live activity-prep resources len = %d, want 4", len(messages))
	}
	for i, wantContext := range []uint32{72, 73, 74, 75} {
		message := messages[i]
		if message.msgID != MsgResourceList || message.context != wantContext {
			t.Fatalf("live activity-prep resource %d = id %#x context %d, want id %#x context %d", i, message.msgID, message.context, MsgResourceList, wantContext)
		}
	}
}

func TestVenusGeneratedBoundaryReleasesLateResourcePair(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"last_destination": "venus",
		"orbit_background": "venus",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{
		ID:          "main-1",
		AccountID:   "local-account",
		CharacterID: "titan-light8",
		Kind:        "main",
	}); err != nil {
		t.Fatal(err)
	}
	accountKey := fmt.Sprintf("%016x", defaultAccountParentKey)
	if sequence, err := store.NextResourceSequence(ctx, "main-1", 2, accountKey, 0x0a); err != nil || sequence != 0x0a {
		t.Fatalf("seed late type-2 sequence: sequence=%#x err=%v", sequence, err)
	}
	if sequence, err := store.NextResourceSequence(ctx, "main-1", 4, accountKey, 0x11); err != nil || sequence != 0x11 {
		t.Fatalf("seed late account sequence: sequence=%#x err=%v", sequence, err)
	}
	session := &Session{
		id:                           "main-1",
		role:                         "main",
		server:                       &Server{Store: store, VenusPeerReservationSequenceReady: true},
		outbound:                     make(chan outboundBatch, 1),
		worldMissionSelected:         true,
		nextGeneratedSeq:             defaultGeneratedSequenceStart,
		nextResourceSequence:         0x12,
		generatedTokenCounts:         map[uint16]int{GeneratedTokenActivityParticipation: 7},
		venusLateResourcePairPending: true,
	}
	if err := session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 199, Payload: []byte{0x02, 0xbe, 0x00}}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 3 {
		t.Fatalf("late generated-boundary batch len = %d, want resource pair and completion", len(batch.messages))
	}
	for i, want := range []struct {
		context  uint32
		parent   uint32
		sequence uint32
	}{{79, 2, 0x0b}, {80, 4, 0x12}} {
		message := batch.messages[i]
		if message.msgID != MsgResourceList || message.context != want.context {
			t.Fatalf("late resource %d = %+v", i, message)
		}
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Parents) != 1 || list.Parents[0].Type != want.parent || list.Parents[0].Sequence != want.sequence {
			t.Fatalf("late resource context %d parents = %+v, want type %d sequence %#x", want.context, list.Parents, want.parent, want.sequence)
		}
	}
	completion := batch.messages[2]
	if completion.msgID != MsgGeneratedResponse || completion.context != 199 {
		t.Fatalf("late generated completion = %+v", completion)
	}
	if session.consumeVenusLateResourcePairPending() {
		t.Fatal("late resource-pair boundary remained armed after release")
	}
}

func TestVenusLateResourceKeepsLiveAccountVersionContiguous(t *testing.T) {
	ctx := context.Background()
	session := &Session{
		server:               &Server{},
		worldMissionSelected: true,
		nextResourceSequence: 0x10,
	}

	preLate, err := session.liveSequenceResourceFixtureMessages(ctx, ResourceFixtureVenusMissionPreLatePeerState)
	if err != nil {
		t.Fatal(err)
	}
	late, err := session.liveSequenceResourceFixtureMessages(ctx, ResourceFixtureVenusMissionLatePeerStateOne)
	if err != nil {
		t.Fatal(err)
	}
	if len(preLate) != 1 || len(late) != 1 {
		t.Fatalf("Venus late resource counts = %d, %d, want 1, 1", len(preLate), len(late))
	}

	for _, want := range []struct {
		message  outboundMessage
		context  uint32
		sequence uint32
	}{{preLate[0], 76, 0x10}, {late[0], 78, 0x11}} {
		list, err := ParseResourceListPayload(want.message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if want.message.context != want.context || len(list.Parents) != 1 || list.Parents[0].Type != 4 || list.Parents[0].Sequence != want.sequence {
			t.Fatalf("Venus resource context %d parents = %+v, want account sequence %#x", want.message.context, list.Parents, want.sequence)
		}
	}
}

func TestVenusPostDirectorPeerSequenceUsesLiveResourceVersions(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{
		ID:          "main-1",
		AccountID:   "local-account",
		CharacterID: "titan-light8",
		Kind:        "main",
	}); err != nil {
		t.Fatal(err)
	}
	accountKey := fmt.Sprintf("%016x", defaultAccountParentKey)
	if sequence, err := store.NextResourceSequence(ctx, "main-1", 4, accountKey, 10); err != nil || sequence != 10 {
		t.Fatalf("seed account resource sequence: sequence=%#x err=%v", sequence, err)
	}
	if sequence, err := store.NextResourceSequence(ctx, "main-1", 2, accountKey, 7); err != nil || sequence != 7 {
		t.Fatalf("seed type-2 resource sequence: sequence=%#x err=%v", sequence, err)
	}
	session := &Session{
		id:                   "main-1",
		role:                 "main",
		server:               &Server{Store: store, VenusPeerReservationSequenceReady: true},
		outbound:             make(chan outboundBatch, 1),
		worldMissionSelected: true,
		nextGeneratedSeq:     defaultGeneratedSequenceStart,
		nextResourceSequence: 11,
	}
	if err := session.sendPostDirector02BE(ctx, 99); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 3 {
		t.Fatalf("post-Director peer-sequence batch len = %d, want resource pair and completion", len(batch.messages))
	}
	for i, want := range []struct {
		context  uint32
		parent   uint32
		sequence uint32
	}{{70, 2, 8}, {71, 4, 11}} {
		resource := batch.messages[i]
		if resource.msgID != MsgResourceList || resource.context != want.context {
			t.Fatalf("post-Director resource %d = %+v", i, resource)
		}
		list, err := ParseResourceListPayload(resource.payload)
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Parents) != 1 || list.Parents[0].Type != want.parent || list.Parents[0].Sequence != want.sequence {
			t.Fatalf("post-Director resource %d parents = %+v", i, list.Parents)
		}
	}
	if got := batch.messages[2]; got.msgID != MsgGeneratedResponse || got.context != 99 {
		t.Fatalf("post-Director completion = id %#x ctx %d", got.msgID, got.context)
	}
}

func newTestClientCrypto() sessionCrypto {
	serverCrypto := newSessionCrypto()
	return sessionCrypto{
		key:     append([]byte(nil), serverCrypto.key...),
		rxNonce: append([]byte(nil), serverCrypto.txNonce...),
		txNonce: append([]byte(nil), serverCrypto.rxNonce...),
	}
}

func selectedAccountRequestPayload(kind uint32, body []byte) []byte {
	out := make([]byte, 17+len(body)+4)
	copy(out[:8], []byte{1, 2, 3, 4, 5, 6, 7, 8})
	out[8] = 1
	binary.BigEndian.PutUint32(out[9:13], kind)
	binary.BigEndian.PutUint32(out[13:17], uint32(len(body)))
	copy(out[17:], body)
	copy(out[17+len(body):], []byte{0xca, 0xfe, 0xba, 0xbe})
	return out
}

func TestEmptyOutboundBatchDoesNotWaitForWriter(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// A canceled context makes the old implementation return an error instead
	// of leaving this regression test hung indefinitely. No writer is needed.
	if err := (&Session{}).enqueueBatchAndWait(ctx, nil); err != nil {
		t.Fatalf("empty batch waited for an acknowledgement: %v", err)
	}
}

func TestCapturedInventoryActionsDoNotGrantReplayItems(t *testing.T) {
	for _, hexPayload := range []string{
		"019200000000000000004af14000000080",
		"01959495000000000000000096158000000100",
		"038896800180008000004400",
		"0385918071800000003518f33e80",
	} {
		t.Run(hexPayload[:4], func(t *testing.T) {
			ctx := context.Background()
			store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			before, err := store.ListItems(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, character, err := store.SelectedAccount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			session := &Session{id: "reject-test", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			payload, _ := hex.DecodeString(hexPayload)
			if err = session.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 42, Payload: payload}); err != nil {
				t.Fatal(err)
			}
			select {
			case batch := <-session.outbound:
				token, _ := GeneratedRequestToken(payload)
				if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse || !bytes.Equal(batch.messages[0].payload, NewGeneratedStatus(token, 1).Marshal()) {
					t.Fatal("expected explicit rejection without replay records")
				}
			default:
				t.Fatal("missing rejection")
			}
			after, err := store.ListItems(ctx)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(before)
			a, _ := json.Marshal(after)
			if !bytes.Equal(a, b) {
				t.Fatal("rejected request changed inventory")
			}
			updated, err := store.Character(ctx, character.ID)
			if err != nil || updated.ProgressionJSON != character.ProgressionJSON {
				t.Fatal("rejected request advanced quest")
			}
		})
	}
}

func TestServiceLocatorUsesLiveConnectionIdentityAndExplicitOverride(t *testing.T) {
	a := &Session{id: "activity-a", server: &Server{}}
	b := &Session{id: "activity-b", server: a.server}
	if a.serviceSelectLocator() != "ad-astra@activity-a@tiger.service" || a.serviceSelectLocator() == b.serviceSelectLocator() {
		t.Fatal("service locator did not identify its live connection")
	}
	a.server.ServiceLocator = " local-test-service "
	if a.serviceSelectLocator() != "local-test-service" {
		t.Fatal("explicit locator override ignored")
	}
}

func TestActivityPrepRespectsAccountAndAmbiguousMainConnections(t *testing.T) {
	for _, ambiguous := range []bool{false, true} {
		t.Run(fmt.Sprint(ambiguous), func(t *testing.T) {
			registry := NewRegistry()
			server := &Server{Registry: registry, RequireAuthentication: true}
			own := &Session{id: "main-a", role: "main", authenticatedAccountID: "a", server: server, outbound: make(chan outboundBatch, 1)}
			other := &Session{id: "main-b", role: "main", authenticatedAccountID: "b", server: server, outbound: make(chan outboundBatch, 1)}
			activity := &Session{id: "activity-a", role: "activity", authenticatedAccountID: "a", server: server}
			registry.register(own)
			registry.register(other)
			if ambiguous {
				registry.register(&Session{id: "main-a-2", role: "main", authenticatedAccountID: "a", server: server, outbound: make(chan outboundBatch, 1)})
			}
			if err := activity.pushMainActivityPrepResources(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(other.outbound) != 0 || other.activityPrepResourcesPushed {
				t.Fatal("unrelated account received activity preparation")
			}
			want := 1
			if ambiguous {
				want = 0
			}
			if len(own.outbound) != want || own.activityPrepResourcesPushed != !ambiguous {
				t.Fatal("preparation did not respect unique stream ownership")
			}
		})
	}
}
