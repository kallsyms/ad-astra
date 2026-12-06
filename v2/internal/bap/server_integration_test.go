package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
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

func TestNativeStreamingSessionFromFreshSignOn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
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
		server.handleAdmittedConn(ctx, serverConn, func() {})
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

	token, err := store.IssueLogin(ctx, "fixture", t.Name(), "Player", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	identity, err := store.AuthenticatedLogin(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	account, err := store.Account(ctx, identity.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := store.LoginTokenKeys(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	loginRequest := wire.NewEncoder()
	loginRequest.Bytes(1, token)
	writeClear(t, clientConn, MsgSessionLoginReq, 0, loginRequest.BytesValue())
	login := readClear(t, clientConn)
	if login.ID != MsgSessionLoginResp {
		t.Fatalf("login response id = %#x", login.ID)
	}
	plaintext, ok, err := bapwire.DecodeCapturedSessionLogin(login.Payload, keys.Key[:], keys.MACKey[:])
	if err != nil || !ok {
		t.Fatal("local login cannot be decrypted", err)
	}
	serverCrypto := newSessionCryptoFromPlaintext(plaintext)
	clientCrypto := sessionCrypto{key: serverCrypto.key, rxNonce: serverCrypto.txNonce, txNonce: serverCrypto.rxNonce}

	writeEncrypted(t, clientConn, &clientCrypto, MsgServiceSelectRequest, 1, nil)
	service := readEncrypted(t, clientConn, &clientCrypto)
	if service.ID != MsgServiceSelectStatus || len(service.Payload) != 139 {
		t.Fatalf("service response = id %#x len %d", service.ID, len(service.Payload))
	}
	if got := hex.EncodeToString(service.Payload[3:11]); got != account.ServiceTokenHex {
		t.Fatalf("service token = %s", got)
	}
	if got := string(bytes.TrimRight(service.Payload[11:], "\x00")); !strings.HasPrefix(got, "ad-astra@main-") || !strings.HasSuffix(got, "@tiger.service") {
		t.Fatalf("service locator = %q", got)
	}

	gate := ResourceSubscriptionRequest{ParentKind: uint8(ResourceParentInvestment), ParentKey: mustHexKey(t, account.ParentKeyHex)}
	// Malformed and unrelated account subscriptions still acknowledge, but must
	// not publish investment state or consume the one-time owned subscription.
	foreign := gate
	foreign.ParentKey++
	for _, payload := range [][]byte{{gate.ParentKind}, foreign.Marshal()} {
		writeEncrypted(t, clientConn, &clientCrypto, 0x0c, 5, payload)
		status := readEncrypted(t, clientConn, &clientCrypto)
		if status.ID != 0x0d || !bytes.Equal(status.Payload, []byte{0x00, 0xc8}) {
			t.Fatalf("unmatched subscription status = id %#x payload %x", status.ID, status.Payload)
		}
	}
	writeEncrypted(t, clientConn, &clientCrypto, 0x0c, 6, gate.Marshal())
	gateStatus := readEncrypted(t, clientConn, &clientCrypto)
	if gateStatus.ID != 0x0d || !bytes.Equal(gateStatus.Payload, []byte{0x00, 0xc8}) {
		t.Fatalf("bootstrap gate status = id %#x payload %x", gateStatus.ID, gateStatus.Payload)
	}
	bootstrap := readEncrypted(t, clientConn, &clientCrypto)
	if bootstrap.ID != MsgResourceList || bootstrap.Context <= gateStatus.Context {
		t.Fatalf("bootstrap resource = id %#x ctx %d", bootstrap.ID, bootstrap.Context)
	}
	list, err := ParseResourceListPayload(bootstrap.Payload)
	if err != nil || len(list.Parents) != 1 {
		t.Fatalf("native account subscription: %+v, %v", list, err)
	}
	parent := list.Parents[0]
	if parent.Key != gate.ParentKey || len(parent.Children) != 1 || parent.Children[0].Token != orbisAccountChecksum {
		t.Fatal("fresh subscription did not publish the authenticated account's native investment row")
	}
	sessions := server.Registry.Sessions()
	if len(sessions) != 1 {
		t.Fatal("authenticated session missing from registry")
	}
	persisted, err := store.ActivitySession(ctx, sessions[0].ID)
	if err != nil || persisted.AccountID != account.ID || persisted.CharacterID != "" {
		t.Fatalf("fresh account session persisted with wrong owner or character: %+v, %v", persisted, err)
	}
	writeEncrypted(t, clientConn, &clientCrypto, MsgKeepaliveReq, 7, nil)
	if reply := readEncrypted(t, clientConn, &clientCrypto); reply.ID != MsgKeepaliveStatus || reply.Context != 7 {
		t.Fatalf("native keepalive response after subscription: %+v", reply)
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
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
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
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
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

func TestAdminQuestProgressionPublishesOwnedWorldAndInventory(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "quest.sqlite"), "tower-solo-gold")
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
		"sequence":263
	}`)
	if err := session.dispatchDebugEvent(ctx, DebugEvent{Type: "quest_progression_bundle", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 2 {
		t.Fatalf("debug quest-progression batch len = %d, want 2", len(batch.messages))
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
}

func TestDebugQuestProgressionBundleCanUseP4OnlyLiveSequence(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "quest.sqlite"), "tower-solo-gold")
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
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "account")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.CurrentAccount(ctx); err != nil {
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
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "account")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Local SignOn creates the explicitly requested empty local account.
	if _, err := store.CurrentAccount(ctx); err != nil {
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
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "account")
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

func TestGeneratedCompletionRosterIgnoresDestinationCapture(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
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
	activity := session.missionInstance()
	if activity == nil || activity.kind != "dark-beyond" || activity.selection != moonDarkBeyondActivity ||
		activity.policy == nil || !activity.policy.StoryProtocol || activity.policy.Catalog != "moon" {
		t.Fatal("ordinary171 did not bind its scripted Moon policy without legacy destination handlers")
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
	activity := session.missionInstance()
	if activity == nil || activity.kind != "exclusion-zone" || activity.selection != marsExclusionZoneActivity ||
		activity.policy == nil || !activity.policy.StoryProtocol || activity.policy.Catalog != "exclusion-zone" {
		t.Fatal("ordinary193 did not bind its scripted Mars policy without legacy destination handlers")
	}
}

func TestVenusInitializationCompletesDirectorResource(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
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
	if err := session.handleClientConfig12(ctx, Plaintext{ID: 0x12, Context: 46, Payload: []byte{0x00, 0x4c, 0x54, 0x86, 0xfb, 0x7e, 0x3c, 0x00}}); err != nil {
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
		t.Fatalf("Venus client configuration response = %+v", got)
	}
}

func newTestClientCrypto() sessionCrypto {
	serverCrypto := newSessionCryptoFromPlaintext(sessionPlaintext())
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
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			store, _, character := newQuestMutationTestStore(t, ctx)
			before, err := store.ListItems(ctx)
			if err != nil {
				t.Fatal(err)
			}
			session := &Session{id: "reject-test", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			payload, _ := hex.DecodeString(hexPayload)
			batch := runGeneratedMutationRequest(t, ctx, session, 42, payload, nil)
			token, _ := GeneratedRequestToken(payload)
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse {
				t.Fatal("expected explicit rejection without replay records")
			}
			assertGeneratedFailure(t, batch.messages[0].payload, token)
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
			server := &Server{Registry: registry, authenticated: true}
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
