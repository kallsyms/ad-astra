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
	"strings"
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

	writeClear(t, clientConn, MsgRetailPrefaceReq, 0, NewRetailPrefaceRequest(nil).Marshal())
	clear := readClear(t, clientConn)
	if clear.ID != MsgRetailPrefaceResp || len(clear.Payload) != 130 {
		t.Fatalf("preface response = id %#x len %d", clear.ID, len(clear.Payload))
	}
	preface, err := ParseRetailPrefaceResponse(clear.Payload)
	if err != nil || preface.RandomPadding == [60]uint16{} {
		t.Fatalf("generated preface = %+v, %v", preface, err)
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
	if bootstrap.ID != MsgResourceList || bootstrap.Context <= gateStatus.Context {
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
	if first02BEResource.ID != MsgResourceList || first02BEResource.Context <= 15 {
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
		{MsgResourceList, 0}, // current session context
		{MsgResourceList, 0},
	} {
		got := readEncrypted(t, clientConn, &clientCrypto)
		if got.ID != want.id || (want.context != 0 && got.Context != want.context) || (want.context == 0 && got.Context <= 21) {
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
		{MsgResourceList, 0, ""},
		{MsgGeneratedResponse, 24, "00c8006818000003b0"},
		{0x13, 25, "00c80880f8f8dbef9095261000"},
	} {
		got := readEncrypted(t, clientConn, &clientCrypto)
		if got.ID != want.id || (want.context != 0 && got.Context != want.context) {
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

func TestDebugQuestProgressionBundleCanIncludeGeneratedCompletion(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "quest.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	session := &Session{
		id:                   "test-session",
		server:               &Server{Store: store},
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
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "quest.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	session := &Session{
		id:                   "test-session",
		server:               &Server{Store: store},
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
	if list.ParentCount() != 1 || list.ChildCount() == 0 || list.Parents[0].Type != 4 || list.Parents[0].Sequence != 0x39 {
		t.Fatalf("debug p4-only quest list = %+v", list)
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

	// Local SignOn creates the explicitly requested empty local account.
	if _, err := store.EnsureDefaultAccount(ctx); err != nil {
		t.Fatal(err)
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
	message, err := session.generatedCompletionMessage(0x00ce, 5)
	if err != nil {
		t.Fatal(err)
	}
	assertRosterKeys(t, message.payload, []uint64{0x200000000ef35ec8})
}

func TestGeneratedCompletionProjectsSimpleFixtureStatusToLiveSequence(t *testing.T) {
	session := &Session{nextGeneratedSeq: 0x620}
	message, err := session.generatedCompletionMessage(GeneratedTokenActivityParticipation, 218)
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

func TestVenusInitializationCompletesDirectorResource(t *testing.T) {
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
	if got := batch.messages[1]; got.msgID != MsgResourceList {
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

func newTestClientCrypto() sessionCrypto {
	serverCrypto := newSessionCrypto()
	return sessionCrypto{
		key:     append([]byte(nil), serverCrypto.key...),
		rxNonce: append([]byte(nil), serverCrypto.txNonce...),
		txNonce: append([]byte(nil), serverCrypto.rxNonce...),
	}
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
			got := activity.associatedMain()
			if ambiguous && got != nil || !ambiguous && got != own {
				t.Fatal("preparation did not resolve a unique owned main stream")
			}
			if err := activity.publishActivityPreparation(context.Background()); err == nil {
				t.Fatal("missing admission published resources")
			}
			if len(other.outbound) != 0 || len(own.outbound) != 0 {
				t.Fatal("missing admission changed owned or unrelated state")
			}
		})
	}
}
