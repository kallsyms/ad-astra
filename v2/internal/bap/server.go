package bap

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

const defaultServiceSelectLocator = "Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431"

const (
	defaultGeneratedSequenceStart uint32 = 0x370
	defaultGeneratedSequenceStep  uint32 = 0x10
	defaultResourceSequenceStart  uint32 = 0x37
)

type Server struct {
	Addr               string
	Role               string
	ActivityEndpoint   string
	WorldEndpoint      string
	ServiceLocator     string
	DestinationProfile string
	DestinationUnlocks string
	Store              *db.Store
	Registry           *Registry
	Tracer             *FrameTracer
	MaxFrameBody       int
}

type outboundMessage struct {
	frameKind byte
	msgID     uint16
	context   uint32
	payload   []byte
}

type outboundBatch struct {
	messages []outboundMessage
	done     chan error
}

type Session struct {
	id        string
	role      string
	remote    string
	local     string
	server    *Server
	conn      net.Conn
	outbound  chan outboundBatch
	connIndex int
	closed    atomic.Bool

	mu                             sync.Mutex
	crypto                         sessionCrypto
	cryptoReady                    bool
	serviceToken                   [8]byte
	nextGeneratedSeq               uint32
	nextResourceSequence           uint32
	nextAppSequence                uint32
	generatedTokenCounts           map[uint16]int
	selectedKindCounts             map[SelectedAccountKind]int
	selectedAccountCapturedSetup   []byte
	selectedAccountLiveSetup       []byte
	selectedAccountLatePollStatus  bool
	selectedAccountPendingAuth9    bool
	selectedAccountAuth9Sent       bool
	selectedAccountShortStateSent  bool
	selectedAccountPostAuthHB4Sent bool
	selectedAccountTerminalSent    bool
	bootstrapResourcePushed        bool
	ackGateResourcePending         bool
	ackGateSeen                    int
	ackGateResourcesSent           bool
	directorResourcePushed         bool
	postDirector02BEMapResources   bool
	postDirector02BECount          int
	activityPrepResourcesPushed    bool
	destinationProfile             string
	pendingDirectorStatus20        bool
	pendingDirectorStatus20Context uint32
	pendingDirector0068            bool
	pendingDirector0068Context     uint32
	pendingDirector0068Ordinal     int
	destinationUnlocksSent         bool
	createFlowActive               bool
	pendingCreateRoster            bool
	createdCharacterID             string
	createAckGateResourcePending   bool
	createAckGateSeen              int
	clientIDs                      []uint16
	serverIDs                      []uint16
}

type SessionInfo struct {
	ID                   string   `json:"id"`
	Role                 string   `json:"role"`
	Remote               string   `json:"remote"`
	Local                string   `json:"local"`
	CryptoReady          bool     `json:"crypto_ready"`
	ServiceTokenHex      string   `json:"service_token_hex"`
	NextGeneratedSeq     uint32   `json:"next_generated_sequence"`
	NextResourceSequence uint32   `json:"next_resource_sequence"`
	NextAppSequence      uint32   `json:"next_app_sequence"`
	LatePollStatus       bool     `json:"selected_account_late_poll_status"`
	ClientIDs            []uint16 `json:"client_ids"`
	ServerIDs            []uint16 `json:"server_ids"`
	Closed               bool     `json:"closed"`
}

type Registry struct {
	mu       sync.RWMutex
	nextID   uint64
	sessions map[string]*Session
}

type DebugEvent struct {
	ID        int64
	Type      string
	SessionID string
	Payload   json.RawMessage
}

func NewRegistry() *Registry {
	return &Registry{sessions: make(map[string]*Session)}
}

func (r *Registry) register(session *Session) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sessions == nil {
		r.sessions = make(map[string]*Session)
	}
	r.sessions[session.id] = session
}

func (r *Registry) unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, id)
}

func (r *Registry) Sessions() []SessionInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]SessionInfo, 0, len(r.sessions))
	for _, session := range r.sessions {
		out = append(out, session.Snapshot())
	}
	return out
}

func (r *Registry) sessionsForRole(role string) []*Session {
	role = normalizedRole(role)
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []*Session
	for _, session := range r.sessions {
		if session.role == role && !session.closed.Load() {
			out = append(out, session)
		}
	}
	return out
}

func (r *Registry) DispatchDebugEvent(ctx context.Context, event DebugEvent) (map[string]any, error) {
	r.mu.RLock()
	var targets []*Session
	for _, session := range r.sessions {
		if event.SessionID == "" || event.SessionID == session.id {
			targets = append(targets, session)
		}
	}
	r.mu.RUnlock()
	result := map[string]any{"sessions": len(targets)}
	for _, session := range targets {
		if err := session.dispatchDebugEvent(ctx, event); err != nil {
			return result, err
		}
	}
	return result, nil
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	if strings.TrimSpace(s.Addr) == "" {
		return nil
	}
	registry := s.Registry
	if registry == nil {
		registry = NewRegistry()
		s.Registry = registry
	}
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	role := s.Role
	if role == "" {
		role = "main"
	}
	slog.Info("v2 bap listening", "role", role, "addr", s.Addr)
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go s.handleConn(ctx, conn)
	}
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn) {
	registry := s.Registry
	if registry == nil {
		registry = NewRegistry()
		s.Registry = registry
	}
	id := fmt.Sprintf("%s-%d", normalizedRole(s.Role), registry.next())
	session := &Session{
		id:                   id,
		role:                 normalizedRole(s.Role),
		remote:               conn.RemoteAddr().String(),
		local:                conn.LocalAddr().String(),
		server:               s,
		conn:                 conn,
		outbound:             make(chan outboundBatch, 64),
		connIndex:            -1,
		nextGeneratedSeq:     defaultGeneratedSequenceStart,
		nextResourceSequence: defaultResourceSequenceStart,
		nextAppSequence:      1,
		generatedTokenCounts: make(map[uint16]int),
		selectedKindCounts:   make(map[SelectedAccountKind]int),
		destinationProfile:   normalizeDestinationProfile(s.DestinationProfile),
	}
	if s.Tracer != nil {
		session.connIndex = s.Tracer.RecordConnection(session.remote, session.local)
	}
	if s.Store != nil {
		account, character, err := s.selectedAccount(ctx)
		if err != nil {
			if ensured, ensureErr := s.Store.EnsureDefaultAccount(ctx); ensureErr == nil {
				account = ensured
				character = db.Character{}
				err = nil
			} else {
				slog.Warn("v2 bap default account ensure failed", "session_id", session.id, "err", ensureErr)
			}
		}
		if err == nil {
			token, err := hex.DecodeString(account.ServiceTokenHex)
			if err == nil {
				copy(session.serviceToken[:], token)
			}
			if _, err := s.Store.UpsertActivitySession(ctx, db.ActivitySessionInput{
				ID:                      session.id,
				AccountID:               account.ID,
				CharacterID:             character.ID,
				Kind:                    session.role,
				SelectedAccountTokenHex: hex.EncodeToString(session.serviceToken[:]),
				TowerPhase:              "boot",
				ActivityEndpoint:        s.ActivityEndpoint,
				NextAppSequence:         session.nextAppSequence,
			}); err != nil {
				slog.Warn("v2 bap activity session persist failed", "session_id", session.id, "err", err)
			}
		}
	} else if account, _, err := s.selectedAccount(ctx); err == nil {
		token, err := hex.DecodeString(account.ServiceTokenHex)
		if err == nil {
			copy(session.serviceToken[:], token)
		}
	}
	registry.register(session)
	defer func() {
		session.closed.Store(true)
		registry.unregister(session.id)
		close(session.outbound)
		_ = conn.Close()
		slog.Info("v2 bap session closed",
			"session_id", session.id,
			"role", session.role,
			"remote", session.remote,
			"summary", session.Snapshot(),
		)
	}()

	slog.Info("v2 bap client connected", "session_id", session.id, "role", session.role, "remote", session.remote)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		session.writer(ctx)
	}()

	for {
		frame, err := ReadFrame(conn, s.MaxFrameBody)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
				return
			}
			if ctx.Err() != nil {
				return
			}
			slog.Warn("v2 bap frame read failed", "session_id", session.id, "err", err)
			return
		}
		if err := session.handleFrame(ctx, frame); err != nil {
			slog.Warn("v2 bap frame handling failed", "session_id", session.id, "err", err)
			return
		}
	}
}

func (r *Registry) next() uint64 {
	return atomic.AddUint64(&r.nextID, 1)
}

func normalizedRole(role string) string {
	role = strings.TrimSpace(role)
	if role == "" {
		return "main"
	}
	return role
}

func (s *Server) selectedAccount(ctx context.Context) (db.Account, db.Character, error) {
	if s.Store == nil {
		return db.Account{}, db.Character{}, sql.ErrConnDone
	}
	return s.Store.SelectedAccount(ctx)
}

func (s *Session) Snapshot() SessionInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return SessionInfo{
		ID:                   s.id,
		Role:                 s.role,
		Remote:               s.remote,
		Local:                s.local,
		CryptoReady:          s.cryptoReady,
		ServiceTokenHex:      hex.EncodeToString(s.serviceToken[:]),
		NextGeneratedSeq:     s.nextGeneratedSeq,
		NextResourceSequence: s.nextResourceSequence,
		NextAppSequence:      s.nextAppSequence,
		LatePollStatus:       s.selectedAccountLatePollStatus,
		ClientIDs:            append([]uint16(nil), s.clientIDs...),
		ServerIDs:            append([]uint16(nil), s.serverIDs...),
		Closed:               s.closed.Load(),
	}
}

func (s *Session) writer(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case batch, ok := <-s.outbound:
			if !ok {
				return
			}
			var batchErr error
			for _, msg := range batch.messages {
				if err := s.writeMessage(msg); err != nil {
					slog.Warn("v2 bap write failed", "session_id", s.id, "id", fmt.Sprintf("0x%04x", msg.msgID), "err", err)
					batchErr = err
					if batch.done != nil {
						batch.done <- batchErr
					}
					return
				}
			}
			if batch.done != nil {
				batch.done <- batchErr
			}
		}
	}
}

func (s *Session) writeMessage(msg outboundMessage) error {
	var wire []byte
	switch msg.frameKind {
	case FrameKindClear:
		wire = BuildClearBAPMessage(msg.msgID, msg.context, msg.payload)
	case FrameKindEncrypted:
		s.mu.Lock()
		if !s.cryptoReady {
			s.mu.Unlock()
			return fmt.Errorf("session crypto is not ready")
		}
		var err error
		wire, err = encryptedBAPMessage(&s.crypto, msg.msgID, msg.context, msg.payload)
		s.mu.Unlock()
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown outbound frame kind %d", msg.frameKind)
	}
	if _, err := s.conn.Write(wire); err != nil {
		return err
	}
	s.recordServerMessage(msg.msgID)
	if s.server != nil && s.server.Tracer != nil && s.connIndex >= 0 {
		s.server.Tracer.RecordFrame(s.connIndex, "server_to_client", int(msg.frameKind), msg.msgID, msg.context, msg.payload)
	}
	slog.Info("v2 bap message sent",
		"session_id", s.id,
		"id", fmt.Sprintf("0x%04x", msg.msgID),
		"context", msg.context,
		"payload_len", len(msg.payload),
		"frame_kind", msg.frameKind,
	)
	return nil
}

func (s *Session) enqueue(ctx context.Context, msg outboundMessage) error {
	return s.enqueueBatch(ctx, []outboundMessage{msg})
}

func (s *Session) enqueueBatch(ctx context.Context, batch []outboundMessage) error {
	return s.enqueueBatchInternal(ctx, batch, nil)
}

func (s *Session) enqueueBatchAndWait(ctx context.Context, batch []outboundMessage) error {
	done := make(chan error, 1)
	if err := s.enqueueBatchInternal(ctx, batch, done); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (s *Session) enqueueBatchInternal(ctx context.Context, batch []outboundMessage, done chan error) error {
	if len(batch) == 0 {
		return nil
	}
	copied := make([]outboundMessage, len(batch))
	for i, msg := range batch {
		msg.payload = append([]byte(nil), msg.payload...)
		copied[i] = msg
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.outbound <- outboundBatch{messages: copied, done: done}:
		return nil
	}
}

func (s *Session) handleFrame(ctx context.Context, frame Frame) error {
	switch frame.Kind {
	case FrameKindClear:
		plain, err := ParsePlaintext(frame.Body)
		if err != nil {
			return err
		}
		return s.handleClear(ctx, plain)
	case FrameKindEncrypted:
		plain, err := s.decryptFrame(frame.Body)
		if err != nil {
			return err
		}
		return s.handleEncrypted(ctx, plain)
	default:
		return fmt.Errorf("unknown BAP frame kind %d", frame.Kind)
	}
}

func (s *Session) decryptFrame(body []byte) (Plaintext, error) {
	if len(body) < bapGCMTagSize {
		return Plaintext{}, fmt.Errorf("encrypted frame length %d shorter than tag", len(body))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.cryptoReady {
		return Plaintext{}, fmt.Errorf("encrypted frame before session crypto")
	}
	plaintext, err := s.crypto.openClientFrame(body[:bapGCMTagSize], body[bapGCMTagSize:])
	if err != nil {
		return Plaintext{}, err
	}
	return ParsePlaintext(plaintext)
}

func (s *Session) handleClear(ctx context.Context, plain Plaintext) error {
	s.recordClientMessage(plain.ID)
	s.traceClient(FrameKindClear, plain)
	slog.Info("v2 bap clear message",
		"session_id", s.id,
		"id", fmt.Sprintf("0x%04x", plain.ID),
		"context", plain.Context,
		"payload_len", len(plain.Payload),
	)
	switch plain.ID {
	case MsgRetailPrefaceReq:
		payload := NewRetailPrefaceResponse(nil).Marshal()
		if fixture, ok, err := LoadRetailPrefaceFixture(""); err != nil {
			slog.Warn("v2 retail preface fixture load failed",
				"session_id", s.id,
				"err", err,
			)
		} else if ok {
			payload = fixture.Payload
		}
		return s.enqueue(ctx, outboundMessage{
			frameKind: FrameKindClear,
			msgID:     MsgRetailPrefaceResp,
			context:   plain.Context,
			payload:   payload,
		})
	case MsgSessionLoginReq:
		s.mu.Lock()
		s.crypto = newSessionCrypto()
		s.cryptoReady = true
		s.mu.Unlock()
		return s.enqueue(ctx, outboundMessage{
			frameKind: FrameKindClear,
			msgID:     MsgSessionLoginResp,
			context:   plain.Context,
			payload:   loginResponsePayload(),
		})
	default:
		return nil
	}
}

func (s *Session) handleEncrypted(ctx context.Context, plain Plaintext) error {
	s.recordClientMessage(plain.ID)
	s.traceClient(FrameKindEncrypted, plain)
	slog.Info("v2 bap encrypted message",
		"session_id", s.id,
		"id", fmt.Sprintf("0x%04x", plain.ID),
		"context", plain.Context,
		"payload_len", len(plain.Payload),
	)
	switch plain.ID {
	case MsgServiceSelectRequest:
		locator := defaultServiceSelectLocator
		if s.server != nil && strings.TrimSpace(s.server.ServiceLocator) != "" {
			locator = strings.TrimSpace(s.server.ServiceLocator)
		}
		status := NewServiceSelectStatus(s.currentServiceToken(), locator)
		return s.sendEncrypted(ctx, MsgServiceSelectStatus, plain.Context, status.Marshal())
	case MsgIdentityLookupReq:
		if !IsKnownIdentityLookupRequestLen(len(plain.Payload)) {
			return fmt.Errorf("unsupported identity lookup payload length %d", len(plain.Payload))
		}
		var parentKey uint64 = defaultAccountParentKey
		if account, _, err := s.server.selectedAccount(ctx); err == nil {
			if parsed, err := parseHexUint64(account.ParentKeyHex); err == nil {
				parentKey = parsed
			}
		}
		payload := NewIdentityLookupStatus(plain.Payload, parentKey).Marshal()
		return s.sendEncrypted(ctx, MsgIdentityLookupStatus, plain.Context, payload)
	case MsgGeneratedRequest:
		return s.handleGenerated(ctx, plain)
	case MsgSelectedAccountReq:
		return s.handleSelectedAccount(ctx, plain)
	case MsgDirectorActivityReq:
		return s.handleDirector(ctx, plain)
	case MsgActivityHandoffReq:
		return s.handleActivityHandoff(ctx, plain)
	case MsgActivityStateReport:
		return s.handleActivityStateReport(ctx, plain)
	case MsgKeepaliveReq:
		return s.sendEncryptedStatus(ctx, MsgKeepaliveStatus, plain.Context, StatusOK)
	case MsgNATReport:
		return s.sendEncryptedStatus(ctx, MsgNATReportStatus, plain.Context, StatusOK)
	case 0x0c:
		return s.handleBootstrapResourceGate(ctx, plain)
	case 0x0e:
		return s.sendEncryptedStatus(ctx, 0x0f, plain.Context, StatusOK)
	case 0x12:
		return s.handleStatus12(ctx, plain)
	case MsgIdentityCapabilityReq:
		return s.sendEncryptedStatus(ctx, MsgIdentityCapability, plain.Context, StatusOK)
	case 0x20:
		return s.handleStatus20(ctx, plain)
	case 0x79:
		return s.sendEncryptedStatus(ctx, 0x7a, plain.Context, StatusOK)
	default:
		return nil
	}
}

var bootstrapResourceGatePayload = []byte{0x04, 0x40, 0x00, 0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}

func (s *Session) handleBootstrapResourceGate(ctx context.Context, plain Plaintext) error {
	if err := s.sendEncryptedStatus(ctx, 0x0d, plain.Context, StatusOK); err != nil {
		return err
	}
	if err := s.noteGeneratedAckGate(ctx); err != nil {
		return err
	}
	if s.role != "main" || !bytes.Equal(plain.Payload, bootstrapResourceGatePayload) || !s.consumeBootstrapResourcePush() {
		return nil
	}
	messages, err := s.resourceFixtureMessages(bootstrapResourceFixtureForProfile(s.currentDestinationProfile()))
	if err != nil {
		return nil
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) consumeBootstrapResourcePush() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bootstrapResourcePushed {
		return false
	}
	s.bootstrapResourcePushed = true
	return true
}

func (s *Session) handleGenerated(ctx context.Context, plain Plaintext) error {
	token, ok := GeneratedRequestToken(plain.Payload)
	if !ok {
		return fmt.Errorf("generated request without token")
	}
	if token == GeneratedTokenCreateCharacter {
		return s.handleCreateCharacter(ctx, plain)
	}
	if s.server != nil && s.server.Store != nil {
		switch token {
		case GeneratedTokenSelectCharacter:
			if req, ok := ParseSelectCharacterRequest(plain.Payload); ok {
				if err := s.selectCharacterByRuntimeKey(ctx, req.CharacterKey); err != nil {
					return err
				}
				if s.currentDestinationProfile() != destinationProfileCosmodrome {
					if err := s.pushCharacterInventory(ctx); err != nil {
						return err
					}
					if err := s.pushConfiguredDestinationUnlockResources(ctx); err != nil {
						return err
					}
					if err := s.sendConfiguredInitResourceFixtures(ctx, "after-select"); err != nil {
						return err
					}
				}
			}
		case GeneratedTokenEquipItem:
			if req, ok := ParseEquipItemRequest(plain.Payload); ok {
				if err := s.equipItemByRuntimeKey(ctx, req.ItemKey); err != nil {
					return err
				}
				if err := s.pushCharacterInventory(ctx); err != nil {
					return err
				}
			}
		case GeneratedTokenVaultTransfer:
			if req, ok := ParseVaultTransferRequest(plain.Payload); ok {
				if err := s.moveItemByRuntimeKey(ctx, req.ItemKey, "vault"); err != nil {
					return err
				}
				if err := s.pushCharacterInventory(ctx); err != nil {
					return err
				}
			}
		}
	}
	ordinal := s.noteGeneratedToken(token)
	if handled, err := s.handleCreateFlowGenerated(ctx, token, ordinal, plain.Context); handled || err != nil {
		return err
	}
	if handled, err := s.handleDestinationProfileGenerated(ctx, token, ordinal, plain.Context); handled || err != nil {
		return err
	}

	switch token {
	case 0x02be:
		if batch := s.nextPostDirector02BEBatch(); batch > 0 {
			return s.sendPostDirector02BE(ctx, plain.Context, batch)
		}
		switch ordinal {
		case 1:
			if err := s.sendResourceFixtures(ctx, ResourceFixtureTowerSolo02BEFirst); err != nil {
				return err
			}
			if err := s.sendConfiguredInitResourceFixtures(ctx, "after-02be-first"); err != nil {
				return err
			}
		case 2:
			s.markAckGateResourcesPending()
		case 3:
			return s.sendGeneratedCompletion(ctx, token, 2, plain.Context)
		}
	case 0x0068:
		if s.deferDirector0068(plain.Context, ordinal) {
			return nil
		}
		return s.sendGeneratedCompletion(ctx, token, ordinal, plain.Context)
	}
	return s.sendGeneratedCompletion(ctx, token, ordinal, plain.Context)
}

func (s *Session) handleCreateCharacter(ctx context.Context, plain Plaintext) error {
	req, ok := ParseCreateCharacterRequest(plain.Payload)
	if !ok {
		return fmt.Errorf("malformed generated create-character request")
	}
	ordinal := s.noteGeneratedToken(GeneratedTokenCreateCharacter)
	if s.server == nil || s.server.Store == nil {
		return s.sendGeneratedCompletion(ctx, GeneratedTokenCreateCharacter, ordinal, plain.Context)
	}
	created, err := s.server.Store.CreateCharacter(ctx, db.CreateCharacterInput{
		Class:          req.Class,
		Race:           req.Race,
		Gender:         req.Gender,
		AppearanceJSON: db.AppearanceJSONFromRawCreatePayload(req.Class, req.Race, req.Gender, req.RawBody),
	})
	if err != nil {
		return err
	}
	s.markCreateFlow(created.Character.ID)
	payload, err := ProjectCreatedCharacterInitialResources(ctx, s.server.Store, created.Character.ID, s.nextResourceSeq(ctx))
	if err != nil {
		return err
	}
	characterKey, err := parseHexUint64(created.Character.RuntimeKeyHex)
	if err != nil {
		return err
	}
	messages := []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, 2, payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewCreateCharacterStatus(GeneratedTokenCreateCharacter, s.nextGeneratedSequence(), characterKey)),
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) handleCreateFlowGenerated(ctx context.Context, token uint16, ordinal int, context uint32) (bool, error) {
	switch token {
	case 0x00ce:
		if ordinal == 1 && s.hasNoStoredCharacters(ctx) {
			return true, s.sendCreateEmptyRosterCompletion(ctx, context)
		}
		if ordinal == 1 && s.selectedCharacterCreatedByBAP(ctx) {
			return true, s.sendPersistedCreateRosterCompletion(ctx, context)
		}
		if s.consumePendingCreateRoster() {
			return true, s.sendCreateRosterCompletion(ctx, context)
		}
		if ordinal == 1 && s.selectedCharacterClass(ctx) == "warlock" {
			return true, s.sendWarlockRosterCompletion(ctx, context)
		}
	case 0x00cd:
		if s.isCreateFlowActive() {
			return true, s.sendCreateSummaryCompletion(ctx, context)
		}
	case 0x02be:
		if s.isCreateFlowActive() {
			switch ordinal {
			case 1:
				return true, s.sendCreateResourceAndCompletion(ctx, ResourceFixtureCreate02BEFirst, token, context)
			case 2:
				s.markCreateAckGateResourcesPending()
				return true, s.sendCreateResourceAndCompletion(ctx, ResourceFixtureCreate02BESecond, token, context)
			}
		}
	case 0x0069:
		if s.isCreateFlowActive() {
			return true, s.sendCreateResourceAndCompletion(ctx, ResourceFixtureCreate0069, token, context)
		}
	case 0x0068:
		if s.isCreateFlowActive() {
			return true, s.sendCreateResourceAndCompletion(ctx, ResourceFixtureCreate0068, token, context)
		}
	}
	return false, nil
}

func (s *Session) handleDestinationProfileGenerated(ctx context.Context, token uint16, ordinal int, context uint32) (bool, error) {
	if s.currentDestinationProfile() != destinationProfileCosmodrome || ordinal != 1 {
		return false, nil
	}
	switch token {
	case 0x01f8:
		return true, s.sendProfileResourceAndCompletion(ctx, ResourceFixtureCosmodromeSelectCharacter, token, context)
	case 0x02be:
		return true, s.sendProfileResourceAndCompletion(ctx, ResourceFixtureCosmodromePreDirector02BE, token, context)
	case 0x0069:
		return true, s.sendProfileResourceAndCompletion(ctx, ResourceFixtureCosmodrome0069, token, context)
	case 0x0068:
		return true, s.sendProfileResourceAndCompletion(ctx, ResourceFixtureCosmodrome0068, token, context)
	default:
		return false, nil
	}
}

func (s *Session) hasNoStoredCharacters(ctx context.Context) bool {
	if s.server == nil || s.server.Store == nil {
		return false
	}
	characters, err := s.server.Store.ListCharacters(ctx)
	if err != nil {
		slog.Warn("v2 character roster query failed", "session_id", s.id, "err", err)
		return false
	}
	return len(characters) == 0
}

func (s *Session) sendPostDirector02BE(ctx context.Context, context uint32, batchIndex int) error {
	profile := s.currentDestinationProfile()
	if profile == destinationProfileCosmodrome && batchIndex == 1 {
		immediate, err := s.resourceFixtureMessages(ResourceFixtureCosmodromePostDirectorImmediate)
		if err != nil {
			return err
		}
		completion, err := s.generatedCompletionForResourceFixture(0x02be, context, ResourceFixtureCosmodromePostDirectorImmediate)
		if err != nil {
			return err
		}
		ackGate, err := s.resourceFixtureMessages(
			ResourceFixtureCosmodromePostDirectorAckGateOne,
			ResourceFixtureCosmodromePostDirectorAckGateTwo,
		)
		if err != nil {
			return err
		}
		messages := append(immediate, completion)
		messages = append(messages, ackGate...)
		return s.enqueueBatch(ctx, messages)
	}
	batches := postDirectorResourceBatchesForProfile(profile)
	if batchIndex < 1 || batchIndex > len(batches) {
		if profile == destinationProfileTower {
			return s.sendGeneratedCompletion(ctx, 0x02be, 3, context)
		}
		return s.sendEncrypted(ctx, MsgGeneratedResponse, context, NewGeneratedStatus(0x02be, s.nextGeneratedSequence()).Marshal())
	}
	fixtureNames := batches[batchIndex-1]
	messages, err := s.resourceFixtureMessages(fixtureNames...)
	if err != nil {
		return err
	}
	initResourceMessages, err := s.configuredInitResourceFixtureMessages(ctx, "post-director-02be")
	if err != nil {
		return err
	}
	messages = append(messages, initResourceMessages...)
	completion, err := s.generatedCompletionForResourceFixture(0x02be, context, fixtureNames[len(fixtureNames)-1])
	if err != nil {
		return err
	}
	messages = append(messages, completion)
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) sendGeneratedCompletion(ctx context.Context, token uint16, ordinal int, context uint32) error {
	msg, err := s.generatedCompletionMessage(token, ordinal, context)
	if err != nil {
		return err
	}
	return s.enqueue(ctx, msg)
}

func (s *Session) sendCreateRosterCompletion(ctx context.Context, context uint32) error {
	fixture, ok, err := LoadCreateRosterGeneratedResponseFixture()
	if err != nil {
		return err
	}
	if !ok {
		return s.sendGeneratedCompletion(ctx, 0x00ce, 1, context)
	}
	s.advanceGeneratedSequenceFromFixture(fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, fixture.Payload))
}

func (s *Session) sendCreateEmptyRosterCompletion(ctx context.Context, context uint32) error {
	fixture, ok, err := LoadCreateEmptyRosterGeneratedResponseFixture()
	if err != nil {
		return err
	}
	if !ok {
		return s.sendGeneratedCompletion(ctx, 0x00ce, 1, context)
	}
	s.advanceGeneratedSequenceFromFixture(fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, fixture.Payload))
}

func (s *Session) sendPersistedCreateRosterCompletion(ctx context.Context, context uint32) error {
	if s.selectedCharacterClass(ctx) == "warlock" {
		return s.sendWarlockRosterCompletion(ctx, context)
	}
	// This create-flow fixture is the narrowest known boundary that exposes a
	// single Titan/create-slot roster without the Tower fixture's extra captured
	// Warlock row. Keep Hunter/Titan here until 0x00ce roster rows are decoded.
	return s.sendCreateEmptyRosterCompletion(ctx, context)
}

func (s *Session) sendWarlockRosterCompletion(ctx context.Context, context uint32) error {
	fixture, ok, err := LoadWarlockRosterGeneratedResponseFixture()
	if err != nil {
		return err
	}
	if !ok {
		return s.sendGeneratedCompletion(ctx, 0x00ce, 1, context)
	}
	s.advanceGeneratedSequenceFromFixture(fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, fixture.Payload))
}

func (s *Session) sendCreateSummaryCompletion(ctx context.Context, context uint32) error {
	fixture, ok, err := LoadCreateSummaryGeneratedResponseFixture()
	if err != nil {
		return err
	}
	if !ok {
		return s.sendGeneratedCompletion(ctx, 0x00cd, 1, context)
	}
	s.advanceGeneratedSequenceFromFixture(fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, fixture.Payload))
}

func (s *Session) sendCreateResourceAndCompletion(ctx context.Context, fixtureName string, token uint16, context uint32) error {
	characterID := s.createFlowCharacterID(ctx)
	if characterID == "" {
		return s.sendGeneratedCompletion(ctx, token, 1, context)
	}
	payload, err := ProjectCharacterResourceFixture(ctx, s.server.Store, characterID, s.nextResourceSeq(ctx), fixtureName)
	if err != nil {
		return err
	}
	messages := []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, fixtureContextForCreateResource(fixtureName), payload),
		outboundEncryptedMessage(MsgGeneratedResponse, context, NewGeneratedStatus(token, s.nextGeneratedSequence()).Marshal()),
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) sendProfileResourceAndCompletion(ctx context.Context, fixtureName string, token uint16, context uint32) error {
	messages, err := s.resourceFixtureMessages(fixtureName)
	if err != nil {
		return err
	}
	completion, err := s.generatedCompletionMessage(token, 1, context)
	if err != nil {
		return err
	}
	messages = append(messages, completion)
	return s.enqueueBatch(ctx, messages)
}

func fixtureContextForCreateResource(name string) uint32 {
	switch name {
	case ResourceFixtureCreate02BEFirst:
		return 3
	case ResourceFixtureCreate0069:
		return 4
	case ResourceFixtureCreate0068:
		return 5
	case ResourceFixtureCreate02BESecond:
		return 6
	default:
		return 2
	}
}

func (s *Session) generatedCompletionMessage(token uint16, ordinal int, context uint32) (outboundMessage, error) {
	if fixture, ok, err := LoadGeneratedResponseFixtureForProfile(s.currentDestinationProfile(), token, ordinal); err != nil {
		slog.Warn("v2 generated fixture load failed",
			"session_id", s.id,
			"token", fmt.Sprintf("0x%04x", token),
			"ordinal", ordinal,
			"err", err,
		)
	} else if ok {
		payload := append([]byte(nil), fixture.Payload...)
		if err := applyConfiguredGeneratedResponseMutations(token, ordinal, &payload); err != nil {
			return outboundMessage{}, err
		}
		s.advanceGeneratedSequenceFromFixture(payload)
		return outboundEncryptedMessage(MsgGeneratedResponse, context, payload), nil
	}
	sequence := s.nextGeneratedSequence()
	payload := NewGeneratedStatus(token, sequence).Marshal()
	if err := applyConfiguredGeneratedResponseMutations(token, ordinal, &payload); err != nil {
		return outboundMessage{}, err
	}
	s.advanceGeneratedSequenceFromFixture(payload)
	return outboundEncryptedMessage(MsgGeneratedResponse, context, payload), nil
}

func (s *Session) generatedCompletionForResourceFixture(token uint16, context uint32, resourceFixtureName string) (outboundMessage, error) {
	fixture, ok, err := LoadNamedResourceFixture(resourceFixtureName)
	if err != nil {
		return outboundMessage{}, err
	}
	if !ok || len(fixture.List.Parents) == 0 {
		return s.generatedCompletionMessage(token, 1, context)
	}
	sequence := fixture.List.Parents[len(fixture.List.Parents)-1].Sequence
	payload := generatedCompletionPayloadForResourceSequence(token, sequence)
	s.advanceGeneratedSequenceFromFixture(payload)
	return outboundEncryptedMessage(MsgGeneratedResponse, context, payload), nil
}

func (s *Session) advanceGeneratedSequenceFromFixture(payload []byte) {
	sequence, ok := generatedStatusSequence(payload)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sequence >= s.nextGeneratedSeq {
		s.nextGeneratedSeq = sequence + defaultGeneratedSequenceStep
	}
}

func generatedStatusSequence(payload []byte) (uint32, bool) {
	if len(payload) != 9 || binary.BigEndian.Uint16(payload[:2]) != StatusOK || payload[4] != 0x18 {
		return 0, false
	}
	return binary.BigEndian.Uint32(payload[5:9]), true
}

func (s *Session) markAckGateResourcesPending() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ackGateResourcePending = true
	s.ackGateSeen = 0
}

func (s *Session) noteGeneratedAckGate(ctx context.Context) error {
	s.mu.Lock()
	if s.createAckGateResourcePending {
		s.createAckGateSeen++
	}
	createReady := s.createAckGateResourcePending && s.createAckGateSeen >= 2
	if createReady {
		s.createAckGateResourcePending = false
	}
	if s.ackGateResourcePending {
		s.ackGateSeen++
	}
	ready := s.ackGateResourcePending && s.ackGateSeen >= 2
	if !ready && !createReady {
		s.mu.Unlock()
		return nil
	}
	if ready {
		s.ackGateResourcePending = false
		s.ackGateResourcesSent = true
	}
	s.mu.Unlock()

	if createReady {
		return s.sendCreateAckGateResources(ctx)
	}
	if err := s.sendResourceFixtures(ctx,
		ResourceFixtureTowerSoloAckGateOne,
		ResourceFixtureTowerSoloAckGateTwo,
		ResourceFixtureTowerSolo02BEDeferredOne,
		ResourceFixtureTowerSolo02BEDeferredTwo,
	); err != nil {
		return err
	}
	return s.sendConfiguredInitResourceFixtures(ctx, "after-ack-gate")
}

func (s *Session) markCreateAckGateResourcesPending() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.createAckGateResourcePending = true
	s.createAckGateSeen = 0
}

func (s *Session) sendCreateAckGateResources(ctx context.Context) error {
	characterID := s.createFlowCharacterID(ctx)
	if characterID == "" {
		return nil
	}
	names := []string{ResourceFixtureCreateAckGateOne, ResourceFixtureCreateAckGateTwo}
	messages := make([]outboundMessage, 0, len(names))
	for _, name := range names {
		fixture, ok, err := LoadNamedResourceFixture(name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		payload, err := ProjectCharacterResourceFixture(ctx, s.server.Store, characterID, s.nextResourceSeq(ctx), name)
		if err != nil {
			return err
		}
		messages = append(messages, outboundEncryptedMessage(MsgResourceList, fixture.Context, payload))
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) handleStatus20(ctx context.Context, plain Plaintext) error {
	if s.deferDirectorStatus20(plain.Context) {
		return nil
	}
	if err := s.sendEncrypted(ctx, 0x21, plain.Context, []byte{0x00, 0xc8, 0x20, 0x00}); err != nil {
		return err
	}
	if !s.consumeDirectorResourcePush() {
		return nil
	}
	return s.sendDirector0068ResourceFixtures(ctx)
}

func (s *Session) handleStatus12(ctx context.Context, plain Plaintext) error {
	if context20, ok := s.consumePendingDirectorStatus20(); ok {
		resourceMessages, err := s.director0068ResourceFixtureMessages(ctx)
		if err != nil {
			return err
		}
		batch := []outboundMessage{outboundEncryptedMessage(0x21, context20, []byte{0x00, 0xc8, 0x20, 0x00})}
		batch = append(batch, resourceMessages...)
		if context0068, ordinal0068, ok := s.consumePendingDirector0068(); ok {
			msg, err := s.generatedCompletionMessage(0x0068, ordinal0068, context0068)
			if err != nil {
				return err
			}
			batch = append(batch, msg)
		}
		batch = append(batch, outboundEncryptedMessage(0x13, plain.Context, BuildTokenStatus13(plain.Payload)))
		return s.enqueueBatch(ctx, batch)
	}
	return s.sendEncrypted(ctx, 0x13, plain.Context, BuildTokenStatus13(plain.Payload))
}

func (s *Session) sendDirector0068ResourceFixtures(ctx context.Context) error {
	messages, err := s.director0068ResourceFixtureMessages(ctx)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) director0068ResourceFixtureMessages(ctx context.Context) ([]outboundMessage, error) {
	beforeMessages, err := s.configuredInitResourceFixtureMessages(ctx, "before-director")
	if err != nil {
		return nil, err
	}
	resourceMessages, err := s.resourceFixtureMessages(ResourceFixtureTowerSolo0068Director)
	if err != nil {
		return nil, err
	}
	afterMessages, err := s.configuredInitResourceFixtureMessages(ctx, "director")
	if err != nil {
		return nil, err
	}
	messages := make([]outboundMessage, 0, len(beforeMessages)+len(resourceMessages)+len(afterMessages))
	messages = append(messages, beforeMessages...)
	messages = append(messages, resourceMessages...)
	messages = append(messages, afterMessages...)
	return messages, nil
}

func (s *Session) deferDirectorStatus20(context uint32) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ackGateResourcesSent || s.directorResourcePushed || s.pendingDirectorStatus20 {
		return false
	}
	s.pendingDirectorStatus20 = true
	s.pendingDirectorStatus20Context = context
	return true
}

func (s *Session) consumePendingDirectorStatus20() (uint32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pendingDirectorStatus20 {
		return 0, false
	}
	context := s.pendingDirectorStatus20Context
	s.pendingDirectorStatus20 = false
	s.pendingDirectorStatus20Context = 0
	s.directorResourcePushed = true
	return context, true
}

func (s *Session) deferDirector0068(context uint32, ordinal int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pendingDirectorStatus20 || s.directorResourcePushed {
		return false
	}
	s.pendingDirector0068 = true
	s.pendingDirector0068Context = context
	s.pendingDirector0068Ordinal = ordinal
	return true
}

func (s *Session) consumePendingDirector0068() (uint32, int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pendingDirector0068 {
		return 0, 0, false
	}
	context := s.pendingDirector0068Context
	ordinal := s.pendingDirector0068Ordinal
	s.pendingDirector0068 = false
	s.pendingDirector0068Context = 0
	s.pendingDirector0068Ordinal = 0
	return context, ordinal, true
}

func (s *Session) nextPostDirector02BEBatch() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destinationProfile == destinationProfileCosmodrome {
		if !s.postDirector02BEMapResources {
			return 0
		}
		s.postDirector02BECount++
		return s.postDirector02BECount
	}
	if !s.directorResourcePushed {
		return 0
	}
	s.postDirector02BEMapResources = true
	s.postDirector02BECount++
	return s.postDirector02BECount
}

func (s *Session) armPostDirector02BEBatches() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.postDirector02BEMapResources = true
	s.postDirector02BECount = 0
}

func (s *Session) consumeDirectorResourcePush() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ackGateResourcesSent || s.directorResourcePushed {
		return false
	}
	s.directorResourcePushed = true
	return true
}

func (s *Session) markCreateFlow(characterID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.createFlowActive = true
	s.pendingCreateRoster = true
	s.createdCharacterID = characterID
}

func (s *Session) consumePendingCreateRoster() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pendingCreateRoster {
		return false
	}
	s.pendingCreateRoster = false
	return true
}

func (s *Session) isCreateFlowActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.createFlowActive
}

func (s *Session) createFlowCharacterID(ctx context.Context) string {
	s.mu.Lock()
	characterID := s.createdCharacterID
	s.mu.Unlock()
	if characterID != "" {
		return characterID
	}
	if s.server == nil || s.server.Store == nil {
		return ""
	}
	_, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return ""
	}
	return character.ID
}

func (s *Session) selectedCharacterClass(ctx context.Context) string {
	if s.server == nil || s.server.Store == nil {
		return ""
	}
	_, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return ""
	}
	return character.Class
}

func (s *Session) selectedCharacterCreatedByBAP(ctx context.Context) bool {
	if s.server == nil || s.server.Store == nil {
		return false
	}
	_, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return false
	}
	return strings.Contains(character.ProgressionJSON, `"created_by":"bap-0x01f5"`)
}

func (s *Session) sendResourceFixtures(ctx context.Context, names ...string) error {
	messages, err := s.resourceFixtureMessages(names...)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) resourceFixtureMessages(names ...string) ([]outboundMessage, error) {
	messages := make([]outboundMessage, 0, len(names))
	for _, name := range names {
		fixture, ok, err := LoadNamedResourceFixture(name)
		if err != nil {
			slog.Warn("v2 generated resource fixture load failed",
				"session_id", s.id,
				"fixture", name,
				"err", err,
			)
			return nil, err
		}
		if !ok {
			slog.Warn("v2 generated resource fixture unavailable",
				"session_id", s.id,
				"fixture", name,
			)
			continue
		}
		list := fixture.List.Clone()
		if err := applyConfiguredResourceMutations(fixture.Name, &list); err != nil {
			return nil, err
		}
		payload, err := list.MarshalPayload()
		if err != nil {
			return nil, err
		}
		messages = append(messages, outboundEncryptedMessage(MsgResourceList, fixture.Context, payload))
	}
	return messages, nil
}

func (s *Session) handleSelectedAccount(ctx context.Context, plain Plaintext) error {
	req, err := ParseSelectedAccountRequest(plain.Payload)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.serviceToken = req.ServiceToken
	s.mu.Unlock()
	if s.server != nil && s.server.Store != nil {
		_ = s.server.Store.UpdateActivitySessionRuntime(ctx, s.id, hex.EncodeToString(req.ServiceToken[:]), "selected-account", "")
	}
	ordinal := s.noteSelectedAccountKind(req.Kind)
	profile := s.currentDestinationProfile()
	fixtureNames := selectedAccountFixtureNamesForProfile(profile, req, ordinal, plain.Payload)
	configuredFixtures, err := configuredSelectedAccountFixturesForRequest(req, ordinal, plain.Payload)
	if err != nil {
		return err
	}
	decision := "fixture_burst"
	if configuredFixtures.silent {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "configured_silent", nil, nil)
		return nil
	}
	if len(configuredFixtures.replace) > 0 {
		fixtureNames = nil
		decision = "configured_fixture_replace"
	} else if len(configuredFixtures.prepend) > 0 {
		decision = "configured_fixture_prepend"
	} else if len(configuredFixtures.append) > 0 {
		decision = "configured_fixture_append"
	}
	if len(fixtureNames) == 0 && profile != destinationProfileCosmodrome {
		switch {
		case s.shouldAnswerSelectedAccountLateShortWorldState(req, plain.Payload):
			fixtureNames = []string{SAFixtureTowerSoloKind06_42}
			decision = "late_short_world_state_burst"
		case s.shouldReleaseSelectedAccountDelayedAuth9(req, plain.Payload):
			fixtureNames = []string{SAFixtureTowerSoloAuthUpdate9}
			decision = "delayed_auth9_burst"
		case s.shouldReleaseSelectedAccountLateAuth9(req, plain.Payload):
			fixtureNames = []string{SAFixtureTowerSoloAuthUpdate9}
			decision = "late_auth9_burst"
		case s.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(req, plain.Payload):
			fixtureNames = []string{SAFixtureTowerSoloHeartbeatFour}
			decision = "post_short_world_state_heartbeat_burst"
		case s.shouldReleaseSelectedAccountPostAuthHeartbeat(req, plain.Payload):
			fixtureNames = []string{SAFixtureTowerSoloHeartbeatFour}
			decision = "post_auth_heartbeat_burst"
		case s.shouldReleaseSelectedAccountTerminalBurst(req, plain.Payload):
			fixtureNames = []string{SAFixtureTowerSoloPeerLeave1}
			decision = "late_terminal_burst"
		}
	}
	fixtureName := ""
	if len(fixtureNames) > 0 || configuredFixtures.any() {
		if len(fixtureNames) > 0 {
			fixtureName = fixtureNames[0]
		}
		var responses []SelectedAccountResponse
		var resolvedFixtureNames []string
		for _, fixture := range configuredFixtures.prepend {
			resolvedFixtureNames = append(resolvedFixtureNames, fixture.Name)
			responses = append(responses, fixture.ResponsesForLiveRequest(plain.Payload)...)
		}
		for _, name := range fixtureNames {
			fixture, ok, err := LoadSelectedAccountBurstFixture(name)
			if err != nil {
				slog.Warn("v2 selected-account fixture load failed",
					"session_id", s.id,
					"fixture", name,
					"kind", fmt.Sprintf("0x%02x", req.Kind),
					"ordinal", ordinal,
					"err", err,
				)
				continue
			}
			if !ok || len(fixture.Responses) == 0 {
				continue
			}
			if req.Kind == SAJoinRequest {
				s.noteSelectedAccountSetup(fixture.CapturedRequestPayload, plain.Payload)
			}
			resolvedFixtureNames = append(resolvedFixtureNames, name)
			responses = append(responses, fixture.ResponsesForLiveRequest(plain.Payload)...)
		}
		for _, fixture := range configuredFixtures.replace {
			resolvedFixtureNames = append(resolvedFixtureNames, fixture.Name)
			responses = append(responses, fixture.ResponsesForLiveRequest(plain.Payload)...)
		}
		for _, fixture := range configuredFixtures.append {
			resolvedFixtureNames = append(resolvedFixtureNames, fixture.Name)
			responses = append(responses, fixture.ResponsesForLiveRequest(plain.Payload)...)
		}
		if len(responses) > 0 {
			responses = s.rewriteSelectedAccountResponsesWithSetup(responses)
			s.noteSelectedAccountFixtureBurst(req, plain.Payload, resolvedFixtureNames, responses)
			s.traceSelectedAccountResolution(req, ordinal, plain.Context, decision, resolvedFixtureNames, responses)
			batch := make([]outboundMessage, 0, len(responses))
			for _, response := range responses {
				batch = append(batch, outboundEncryptedMessage(MsgSelectedAccountResp, response.Context, response.Marshal()))
			}
			if err := s.enqueueBatchAndWait(ctx, batch); err != nil {
				return err
			}
			if req.Kind == SASendClientHeartbeat && ordinal == 2 {
				if err := s.pushMainActivityPrepResources(ctx); err != nil {
					return err
				}
			}
			return nil
		}
	}
	if selectedAccountShouldSuppressResponseForProfile(profile, req, ordinal, fixtureName) {
		if s.shouldAnswerSelectedAccountLatePoll(req, ordinal) {
			resp := newSelectedAccountMinimalStatusResponse(req)
			s.traceSelectedAccountResolution(req, ordinal, plain.Context, "late_poll_minimal_status", fixtureNames, []SelectedAccountResponse{resp})
			return s.sendSelectedAccountResponse(ctx, plain.Context, resp)
		}
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "silent", fixtureNames, nil)
		slog.Info("v2 selected-account request has no captured response",
			"session_id", s.id,
			"kind", fmt.Sprintf("0x%02x", req.Kind),
			"ordinal", ordinal,
		)
		return nil
	}
	resp := newSelectedAccountMinimalStatusResponse(req)
	s.traceSelectedAccountResolution(req, ordinal, plain.Context, "minimal_status", fixtureNames, []SelectedAccountResponse{resp})
	return s.sendSelectedAccountResponse(ctx, plain.Context, resp)
}

func (s *Session) sendSelectedAccountMinimalStatus(ctx context.Context, responseContext uint32, req SelectedAccountRequest) error {
	resp := newSelectedAccountMinimalStatusResponse(req)
	return s.sendSelectedAccountResponse(ctx, responseContext, resp)
}

func (s *Session) sendSelectedAccountResponse(ctx context.Context, responseContext uint32, resp SelectedAccountResponse) error {
	return s.sendEncrypted(ctx, MsgSelectedAccountResp, responseContext, resp.Marshal())
}

func newSelectedAccountMinimalStatusResponse(req SelectedAccountRequest) SelectedAccountResponse {
	return SelectedAccountResponse{
		Variant:      req.Variant,
		ServiceToken: req.ServiceToken,
		RowKind:      0x05,
		Body:         []byte{0x00, 0x00, 0x00, 0x00, 0x15, 0x80},
	}
}

func (s *Session) traceSelectedAccountResolution(req SelectedAccountRequest, ordinal int, requestContext uint32, decision string, fixtureNames []string, responses []SelectedAccountResponse) {
	if s.server == nil || s.server.Tracer == nil {
		return
	}
	attrs := map[string]any{
		"role":            s.role,
		"request_context": requestContext,
		"request_kind":    fmt.Sprintf("0x%02x", req.Kind),
		"ordinal":         ordinal,
		"body_len":        len(req.Body),
		"trailer":         hex.EncodeToString(req.Trailer[:]),
		"decision":        decision,
	}
	if len(fixtureNames) > 0 {
		attrs["fixtures"] = append([]string(nil), fixtureNames...)
	}
	if len(responses) > 0 {
		responseKinds := make([]string, 0, len(responses))
		responseBodyLens := make([]int, 0, len(responses))
		responseContexts := make([]uint32, 0, len(responses))
		for _, response := range responses {
			responseKinds = append(responseKinds, fmt.Sprintf("0x%02x", response.RowKind))
			responseBodyLens = append(responseBodyLens, len(response.Body))
			responseContexts = append(responseContexts, response.Context)
		}
		attrs["response_kinds"] = responseKinds
		attrs["response_body_lens"] = responseBodyLens
		attrs["response_contexts"] = responseContexts
	}
	s.server.Tracer.RecordEvent("state_event", "selected_account_resolution", s.id, s.connIndex, attrs)
}

func (s *Session) pushMainActivityPrepResources(ctx context.Context) error {
	if s.server == nil || s.server.Registry == nil {
		return nil
	}
	for _, session := range s.server.Registry.sessionsForRole("main") {
		if err := session.sendActivityPrepResources(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) sendActivityPrepResources(ctx context.Context) error {
	if !s.consumeActivityPrepResourcesPush() {
		return nil
	}
	return s.sendResourceFixtures(ctx, activityPrepResourceFixturesForProfile(s.currentDestinationProfile())...)
}

func (s *Session) consumeActivityPrepResourcesPush() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activityPrepResourcesPushed {
		return false
	}
	s.activityPrepResourcesPushed = true
	return true
}

func (s *Session) noteSelectedAccountSetup(capturedPayload, livePayload []byte) {
	if selectedAccountRequestKind(capturedPayload) != SAJoinRequest ||
		selectedAccountRequestKind(livePayload) != SAJoinRequest ||
		len(capturedPayload) != len(livePayload) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.selectedAccountCapturedSetup) == 0 {
		s.selectedAccountCapturedSetup = append([]byte(nil), capturedPayload...)
	}
	if len(s.selectedAccountLiveSetup) == 0 {
		s.selectedAccountLiveSetup = append([]byte(nil), livePayload...)
	}
}

func (s *Session) selectedAccountSetupPayloads() ([]byte, []byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.selectedAccountCapturedSetup) == 0 || len(s.selectedAccountCapturedSetup) != len(s.selectedAccountLiveSetup) {
		return nil, nil, false
	}
	return append([]byte(nil), s.selectedAccountCapturedSetup...), append([]byte(nil), s.selectedAccountLiveSetup...), true
}

func (s *Session) rewriteSelectedAccountResponsesWithSetup(responses []SelectedAccountResponse) []SelectedAccountResponse {
	capturedSetup, liveSetup, ok := s.selectedAccountSetupPayloads()
	if !ok || len(responses) == 0 {
		return responses
	}
	out := make([]SelectedAccountResponse, 0, len(responses))
	for _, response := range responses {
		out = append(out, rewriteSelectedAccountResponseWithSetup(response, capturedSetup, liveSetup))
	}
	return out
}

func (s *Session) noteSelectedAccountResponseBurst(responses []SelectedAccountResponse) {
	if !selectedAccountResponsesContainTowerWorldState(responses) {
		return
	}
	s.mu.Lock()
	s.selectedAccountLatePollStatus = true
	s.mu.Unlock()
}

func (s *Session) noteSelectedAccountFixtureBurst(req SelectedAccountRequest, payload []byte, fixtureNames []string, responses []SelectedAccountResponse) {
	s.noteSelectedAccountResponseBurst(responses)
	sentAuth9 := false
	for _, name := range fixtureNames {
		if name == SAFixtureTowerSoloAuthUpdate9 {
			sentAuth9 = true
			break
		}
	}
	sentShortWorldState := selectedAccountResponsesContainShortWorldState(responses)
	pendingAuth9 := req.Kind == SAKind06 &&
		selectedAccountC0A006610E4AAuth9TriggerPayload(payload) &&
		sentShortWorldState
	if !sentAuth9 && !pendingAuth9 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sentAuth9 {
		s.selectedAccountAuth9Sent = true
		s.selectedAccountPendingAuth9 = false
		if sentShortWorldState {
			s.selectedAccountShortStateSent = true
		}
		return
	}
	s.selectedAccountShortStateSent = true
	if !s.selectedAccountAuth9Sent {
		s.selectedAccountPendingAuth9 = true
	}
}

func selectedAccountResponsesContainTowerWorldState(responses []SelectedAccountResponse) bool {
	for _, response := range responses {
		if response.RowKind == 0x0b && len(response.Body) == 1691 {
			return true
		}
	}
	return false
}

func selectedAccountResponsesContainShortWorldState(responses []SelectedAccountResponse) bool {
	for _, response := range responses {
		if response.RowKind == 0x0b && len(response.Body) == 18 {
			return true
		}
	}
	return false
}

func (s *Session) shouldAnswerSelectedAccountLatePoll(req SelectedAccountRequest, ordinal int) bool {
	if req.Kind != SAKind06 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.selectedAccountAuth9Sent &&
		s.selectedAccountPostAuthHB4Sent &&
		!s.selectedAccountPendingAuth9 &&
		!s.selectedAccountTerminalSent
}

func (s *Session) shouldAnswerSelectedAccountLateShortWorldState(req SelectedAccountRequest, payload []byte) bool {
	if req.Kind != SAKind06 || !selectedAccountC0A006610E4ALateShortWorldStatePayload(payload) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.selectedAccountLatePollStatus &&
		!s.selectedAccountPendingAuth9 &&
		!s.selectedAccountShortStateSent
}

func (s *Session) shouldReleaseSelectedAccountDelayedAuth9(req SelectedAccountRequest, payload []byte) bool {
	if req.Kind != SAKind06 || !selectedAccountC0E009A240DelayedAuth9ReleasePayload(payload) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.selectedAccountPendingAuth9 || s.selectedAccountAuth9Sent {
		return false
	}
	s.selectedAccountPendingAuth9 = false
	s.selectedAccountAuth9Sent = true
	return true
}

func (s *Session) shouldReleaseSelectedAccountLateAuth9(req SelectedAccountRequest, payload []byte) bool {
	if req.Kind != SAKind06 || !selectedAccountC0E009A240LateAuth9ReleasePayload(payload) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.selectedAccountLatePollStatus || s.selectedAccountPendingAuth9 || s.selectedAccountAuth9Sent {
		return false
	}
	s.selectedAccountAuth9Sent = true
	return true
}

func (s *Session) shouldReleaseSelectedAccountPostAuthHeartbeat(req SelectedAccountRequest, payload []byte) bool {
	if req.Kind != SAKind06 || !selectedAccountC0E009A240PostAuthHeartbeatPayload(payload) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.selectedAccountAuth9Sent || s.selectedAccountPendingAuth9 ||
		s.selectedAccountPostAuthHB4Sent || s.selectedAccountTerminalSent {
		return false
	}
	s.selectedAccountPostAuthHB4Sent = true
	return true
}

func (s *Session) shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(req SelectedAccountRequest, payload []byte) bool {
	if req.Kind != SAKind06 || !selectedAccountC0E009A240PostShortWorldStateHeartbeatPayload(payload) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.selectedAccountAuth9Sent || !s.selectedAccountShortStateSent ||
		s.selectedAccountPendingAuth9 || s.selectedAccountPostAuthHB4Sent ||
		s.selectedAccountTerminalSent {
		return false
	}
	s.selectedAccountPostAuthHB4Sent = true
	return true
}

func (s *Session) shouldReleaseSelectedAccountTerminalBurst(req SelectedAccountRequest, payload []byte) bool {
	if req.Kind != SAKind06 || !selectedAccountC0E009A240LateTerminalPayload(payload) {
		return false
	}
	// The gold terminal burst belongs to the later 0x0e peer-leave request.
	// Emitting it on this 0x06 poll sends the live client into 0x2f high-water
	// retry/baboon instead of following the captured Tower tail.
	return false
}

func (s *Session) noteSelectedAccountKind(kind SelectedAccountKind) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedKindCounts == nil {
		s.selectedKindCounts = make(map[SelectedAccountKind]int)
	}
	s.selectedKindCounts[kind]++
	return s.selectedKindCounts[kind]
}

func (s *Session) noteGeneratedToken(token uint16) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.generatedTokenCounts == nil {
		s.generatedTokenCounts = make(map[uint16]int)
	}
	s.generatedTokenCounts[token]++
	return s.generatedTokenCounts[token]
}

func (s *Session) handleDirector(ctx context.Context, plain Plaintext) error {
	req, err := ParseDirectorActivityRequest(plain.Payload)
	if err != nil {
		return err
	}
	var payload []byte
	switch req.Subtype {
	case DirectorActivitySubtypePeerReservation:
		payload = BuildNoPeerDirectorStatus(req)
	case DirectorActivitySubtypePeerSetup:
		payload = BuildHandleDirectorStatus(req, directorPeerSetupHandleForProfile(s.currentDestinationProfile()))
	case DirectorActivitySubtypeLaunchGate:
		payload = BuildLaunchGateDirectorStatus(req)
	case DirectorActivitySubtypeDirectorSelection:
		profile := s.chooseDestinationProfile(req)
		fixtureName := directorSelectionFixtureForProfile(profile)
		if profile == destinationProfileCosmodrome {
			s.armPostDirector02BEBatches()
		}
		if fixture, ok, err := LoadDirectorActivityStatusFixture(fixtureName); err != nil {
			slog.Warn("v2 director/activity fixture load failed",
				"session_id", s.id,
				"fixture", fixtureName,
				"err", err,
			)
		} else if ok {
			if rewritten, rewrittenOK := RewriteDirectorActivityStatusToken(fixture.Payload, req.TokenRaw); rewrittenOK {
				mutated, err := applyConfiguredDirectorStatusMutation(fixture.Name, rewritten)
				if err != nil {
					return err
				}
				payload = mutated
			} else {
				slog.Warn("v2 director/activity fixture token rewrite failed",
					"session_id", s.id,
					"fixture", fixtureName,
					"token_len", len(req.TokenRaw),
				)
			}
		}
	default:
	}
	if len(payload) == 0 {
		payload = BuildHandleDirectorStatus(req, 1)
	}
	return s.sendEncrypted(ctx, MsgDirectorActivityResp, plain.Context, payload)
}

func (s *Session) handleActivityHandoff(ctx context.Context, plain Plaintext) error {
	req, err := ParseActivityHandoffRequest(plain.Payload)
	if err != nil {
		return err
	}
	endpoint := "127.0.0.1:30001"
	if s.server != nil && strings.TrimSpace(s.server.ActivityEndpoint) != "" {
		endpoint = strings.TrimSpace(s.server.ActivityEndpoint)
	}
	status, err := NewActivityHandoffStatus(req, endpoint)
	if err != nil {
		return err
	}
	if s.server != nil && s.server.Store != nil {
		_ = s.server.Store.UpdateActivitySessionRuntime(ctx, s.id, "", "activity-handoff", endpoint)
	}
	return s.sendEncrypted(ctx, MsgActivityHandoffStatus, plain.Context, status.Marshal())
}

func (s *Session) handleActivityStateReport(ctx context.Context, plain Plaintext) error {
	report, err := ParseActivityStateReport40(plain.Payload)
	if err != nil {
		return err
	}
	if report.Marker != 0x24 {
		return fmt.Errorf("activity-state report marker = %#x, want 0x24", report.Marker)
	}
	endpoint := s.activityWorldEndpoint(report)
	var state CapturedActivityState116
	if fixture, ok, err := LoadActivityStateFixture(""); err != nil {
		slog.Warn("v2 activity-state fixture load failed",
			"session_id", s.id,
			"err", err,
		)
		state = capturedActivityStateFallback(report)
	} else if ok {
		state = fixture.State
	} else {
		state = capturedActivityStateFallback(report)
	}
	state.RewriteWorldEndpoint(endpoint)
	if s.server != nil && s.server.Store != nil {
		_ = s.server.Store.UpdateActivitySessionRuntime(ctx, s.id, "", "activity-state", "")
	}
	return s.sendEncrypted(ctx, MsgActivityState, plain.Context, state.Marshal())
}

func (s *Session) activityWorldEndpoint(report ActivityStateReport40) DemonwareSockAddr {
	endpoint := report.PrivateEndpoint
	if s.server == nil || strings.TrimSpace(s.server.WorldEndpoint) == "" {
		return endpoint
	}
	override, err := SockAddrForEndpoint(strings.TrimSpace(s.server.WorldEndpoint))
	if err != nil {
		slog.Warn("v2 activity-state world endpoint parse failed",
			"session_id", s.id,
			"endpoint", s.server.WorldEndpoint,
			"err", err,
		)
		return endpoint
	}
	return override
}

func capturedActivityStateFallback(report ActivityStateReport40) CapturedActivityState116 {
	state := CapturedActivityState116{
		Report:     report,
		TailMarker: 0x0c020004,
		WorldToken: 1,
	}
	copy(state.WorldIP[:], report.PrivateEndpoint.IP[:])
	return state
}

func (s *Session) sendEncryptedStatus(ctx context.Context, msgID uint16, context uint32, status uint16) error {
	payload := make([]byte, 2)
	binary.BigEndian.PutUint16(payload, status)
	return s.sendEncrypted(ctx, msgID, context, payload)
}

func (s *Session) sendEncrypted(ctx context.Context, msgID uint16, context uint32, payload []byte) error {
	return s.enqueue(ctx, outboundEncryptedMessage(msgID, context, payload))
}

func outboundEncryptedMessage(msgID uint16, context uint32, payload []byte) outboundMessage {
	return outboundMessage{
		frameKind: FrameKindEncrypted,
		msgID:     msgID,
		context:   context,
		payload:   append([]byte(nil), payload...),
	}
}

func (s *Session) traceClient(frameKind byte, plain Plaintext) {
	if s.server == nil || s.server.Tracer == nil || s.connIndex < 0 {
		return
	}
	s.server.Tracer.RecordFrame(s.connIndex, "client_to_server", int(frameKind), plain.ID, plain.Context, plain.Payload)
}

func (s *Session) recordClientMessage(msgID uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clientIDs = append(s.clientIDs, msgID)
}

func (s *Session) recordServerMessage(msgID uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.serverIDs = append(s.serverIDs, msgID)
}

func (s *Session) currentServiceToken() [8]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.serviceToken
}

func (s *Session) currentDestinationProfile() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destinationProfile == "" {
		return destinationProfileTower
	}
	return s.destinationProfile
}

func (s *Session) chooseDestinationProfile(req DirectorActivityRequest) string {
	if s.server != nil && strings.TrimSpace(s.server.DestinationProfile) != "" {
		profile := normalizeDestinationProfile(s.server.DestinationProfile)
		s.mu.Lock()
		s.destinationProfile = profile
		s.mu.Unlock()
		return profile
	}
	profile := s.currentDestinationProfile()
	if detected := destinationProfileForDirectorRequest(req); detected != "" {
		profile = detected
	}
	s.mu.Lock()
	s.destinationProfile = profile
	s.mu.Unlock()
	return profile
}

func (s *Session) nextGeneratedSequence() uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	seq := s.nextGeneratedSeq
	if seq == 0 {
		seq = defaultGeneratedSequenceStart
	}
	s.nextGeneratedSeq = seq + defaultGeneratedSequenceStep
	return seq
}

func (s *Session) nextResourceSeq(ctx context.Context) uint32 {
	return s.nextResourceSeqForParent(ctx, 4, defaultAccountParentKey, s.peekResourceSequence())
}

func (s *Session) nextResourceSeqForParent(ctx context.Context, parentType uint32, parentKey uint64, seed uint32) uint32 {
	if s.server != nil && s.server.Store != nil {
		seq, err := s.server.Store.NextResourceSequence(ctx, s.id, parentType, fmt.Sprintf("%016x", parentKey), seed)
		if err == nil {
			s.mu.Lock()
			if seq >= s.nextResourceSequence {
				s.nextResourceSequence = seq + 1
			}
			s.mu.Unlock()
			return seq
		}
		slog.Warn("v2 bap resource sequence persistence failed",
			"session_id", s.id,
			"parent_type", parentType,
			"parent_key", fmt.Sprintf("0x%016x", parentKey),
			"err", err,
		)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	seq := s.nextResourceSequence
	s.nextResourceSequence++
	return seq
}

func (s *Session) peekResourceSequence() uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.nextResourceSequence
}

func (s *Session) nextAppSeq(ctx context.Context) uint32 {
	if s.server != nil && s.server.Store != nil {
		seq, err := s.server.Store.NextAppSequence(ctx, s.id, s.peekAppSequence())
		if err == nil {
			s.mu.Lock()
			s.nextAppSequence = seq + 1
			s.mu.Unlock()
			return seq
		}
		slog.Warn("v2 bap app sequence persistence failed", "session_id", s.id, "err", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	seq := s.nextAppSequence
	s.nextAppSequence++
	return seq
}

func (s *Session) peekAppSequence() uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.nextAppSequence
}

func (s *Session) selectCharacterByRuntimeKey(ctx context.Context, runtimeKey uint64) error {
	characters, err := s.server.Store.ListCharacters(ctx)
	if err != nil {
		return err
	}
	want := fmt.Sprintf("%016x", runtimeKey)
	for _, character := range characters {
		if strings.EqualFold(character.RuntimeKeyHex, want) {
			return s.server.Store.SelectCharacter(ctx, character.ID)
		}
	}
	if _, selected, err := s.server.Store.SelectedAccount(ctx); err == nil && selected.ID != "" {
		slog.Warn("v2 bap selected stale character runtime key; falling back to selected DB character",
			"session_id", s.id,
			"requested_runtime_key", want,
			"selected_character_id", selected.ID,
			"selected_runtime_key", selected.RuntimeKeyHex)
		return s.server.Store.SelectCharacter(ctx, selected.ID)
	}
	if len(characters) == 1 {
		character := characters[0]
		slog.Warn("v2 bap selected stale character runtime key; falling back to only DB character",
			"session_id", s.id,
			"requested_runtime_key", want,
			"selected_character_id", character.ID,
			"selected_runtime_key", character.RuntimeKeyHex)
		return s.server.Store.SelectCharacter(ctx, character.ID)
	}
	return fmt.Errorf("character runtime key %s not found", want)
}

func (s *Session) selectedCharacterID(ctx context.Context) (string, error) {
	if s.server == nil || s.server.Store == nil {
		return "", fmt.Errorf("no DB store")
	}
	_, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return "", err
	}
	return character.ID, nil
}

func (s *Session) pushCharacterInventory(ctx context.Context) error {
	characterID, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	payload, err := ProjectCharacterInventory(ctx, s.server.Store, characterID, s.nextResourceSeq(ctx))
	if err != nil {
		return err
	}
	return s.sendEncrypted(ctx, MsgResourceList, 2, payload)
}

func (s *Session) pushConfiguredDestinationUnlockResources(ctx context.Context) error {
	if s.server == nil {
		return nil
	}
	mode := normalizeDestinationUnlockMode(s.server.DestinationUnlocks)
	if mode == "" {
		return nil
	}
	s.mu.Lock()
	if s.destinationUnlocksSent {
		s.mu.Unlock()
		return nil
	}
	s.destinationUnlocksSent = true
	s.mu.Unlock()

	return s.sendDestinationUnlockResources(ctx, mode)
}

func (s *Session) sendDestinationUnlockResources(ctx context.Context, mode string) error {
	lists := buildDestinationUnlockResourceLists(mode, func(parentKey uint64) uint32 {
		return s.nextResourceSeqForParent(ctx, 4, parentKey, 1)
	})
	messages := make([]outboundMessage, 0, len(lists))
	for _, list := range lists {
		payload, err := list.MarshalPayload()
		if err != nil {
			return err
		}
		context := uint32(0)
		if len(list.Parents) > 0 {
			context = list.Parents[0].Sequence
		}
		messages = append(messages, outboundEncryptedMessage(MsgResourceList, context, payload))
	}
	if normalizeDestinationUnlockMode(mode) != "account-embedded" {
		messages = append(messages, outboundEncryptedMessage(MsgStage20Gate, s.nextAppSeq(ctx), []byte{0x01, 0, 0, 0, 0, 0, 0, 0, 0}))
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) equipItemByRuntimeKey(ctx context.Context, runtimeKey uint64) error {
	key := fmt.Sprintf("%016x", runtimeKey)
	item, err := s.server.Store.ItemByRuntimeKey(ctx, key)
	if err != nil {
		return err
	}
	characterID, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	return s.server.Store.EquipItem(ctx, characterID, key, item.Bucket)
}

func (s *Session) moveItemByRuntimeKey(ctx context.Context, runtimeKey uint64, container string) error {
	return s.server.Store.MoveItem(ctx, fmt.Sprintf("%016x", runtimeKey), container)
}

func (s *Session) dispatchDebugEvent(ctx context.Context, event DebugEvent) error {
	switch event.Type {
	case "raw_bap":
		var req struct {
			ID         any    `json:"id"`
			Context    uint32 `json:"context"`
			PayloadHex string `json:"payload_hex"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		msgID, err := parseDebugMsgID(req.ID)
		if err != nil {
			return err
		}
		payload, err := hex.DecodeString(strings.TrimSpace(req.PayloadHex))
		if err != nil {
			return err
		}
		if req.Context == 0 {
			req.Context = s.nextAppSeq(ctx)
		}
		return s.sendEncrypted(ctx, msgID, req.Context, payload)
	case "selected_account_response":
		var req struct {
			RowKind uint32 `json:"row_kind"`
			BodyHex string `json:"body_hex"`
			Context uint32 `json:"context"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		body, err := hex.DecodeString(strings.TrimSpace(req.BodyHex))
		if err != nil {
			return err
		}
		resp := SelectedAccountResponse{
			Variant:      DefaultSelectedAccountVariant,
			ServiceToken: s.currentServiceToken(),
			RowKind:      SelectedAccountKind(req.RowKind),
			Body:         body,
		}
		if req.Context == 0 {
			req.Context = s.nextAppSeq(ctx)
		}
		return s.sendEncrypted(ctx, MsgSelectedAccountResp, req.Context, resp.Marshal())
	case "app_wrapper":
		var req struct {
			AppID      uint32 `json:"app_id"`
			PayloadHex string `json:"payload_hex"`
			Context    uint32 `json:"context"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		payload, err := hex.DecodeString(strings.TrimSpace(req.PayloadHex))
		if err != nil {
			return err
		}
		seq := s.nextAppSeq(ctx)
		wrapped := ApplicationWrapper{AppID: req.AppID, Sequence: seq, AppPayload: payload}
		if req.Context == 0 {
			req.Context = seq
		}
		return s.sendEncrypted(ctx, MsgActivityHandoffStatus, req.Context, wrapped.Marshal())
	case "set_activity_state":
		var req struct {
			PayloadHex string `json:"payload_hex"`
			Context    uint32 `json:"context"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		payload, err := hex.DecodeString(strings.TrimSpace(req.PayloadHex))
		if err != nil {
			return err
		}
		if req.Context == 0 {
			req.Context = s.nextAppSeq(ctx)
		}
		return s.sendEncrypted(ctx, MsgActivityState, req.Context, payload)
	case "template_event", "template":
		var req struct {
			Name    string `json:"name"`
			Context uint32 `json:"context"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		if req.Context == 0 {
			req.Context = s.nextAppSeq(ctx)
		}
		switch strings.TrimSpace(req.Name) {
		case "activity_state_mode4":
			return s.sendEncrypted(ctx, MsgActivityState, req.Context, BuildActivityStateMode4())
		case "activity_state_mode16":
			return s.sendEncrypted(ctx, MsgActivityState, req.Context, BuildActivityStateMode16())
		case "inventory_resource":
			return s.pushCharacterInventory(ctx)
		case "destination_unlocks", "destination_unlock_routebits":
			return s.sendDestinationUnlockResources(ctx, "all")
		default:
			return fmt.Errorf("unknown template event %q", req.Name)
		}
	case "resource_fixture":
		var req struct {
			Name             string   `json:"name"`
			Names            []string `json:"names"`
			Context          uint32   `json:"context"`
			MutationSpec     string   `json:"mutation_spec"`
			PreserveSequence bool     `json:"preserve_sequence"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		names := append([]string(nil), req.Names...)
		if strings.TrimSpace(req.Name) != "" {
			names = append([]string{req.Name}, names...)
		}
		if len(names) == 0 {
			return fmt.Errorf("resource_fixture debug event requires name or names")
		}
		for _, name := range names {
			fixture, ok, err := LoadNamedResourceFixture(name)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("resource fixture %q unavailable", name)
			}
			list := fixture.List.Clone()
			if err := applyConfiguredResourceMutations(fixture.Name, &list); err != nil {
				return err
			}
			if strings.TrimSpace(req.MutationSpec) != "" {
				if err := applyResourceMutationSpec(fixture.Name, req.MutationSpec, &list); err != nil {
					return err
				}
			}
			if !req.PreserveSequence {
				seq := s.nextResourceSeq(ctx)
				for i := range list.Parents {
					list.Parents[i].Sequence = seq
				}
			}
			payload, err := list.MarshalPayload()
			if err != nil {
				return err
			}
			context := req.Context
			if context == 0 {
				context = fixture.Context
			}
			if err := s.sendEncrypted(ctx, MsgResourceList, context, payload); err != nil {
				return err
			}
		}
		return nil
	case "grant_item", "equip_item", "move_item":
		return s.pushCharacterInventory(ctx)
	default:
		return nil
	}
}

func parseDebugMsgID(value any) (uint16, error) {
	switch v := value.(type) {
	case float64:
		if v < 0 || v > 0xffff {
			return 0, fmt.Errorf("debug BAP id out of range: %v", v)
		}
		return uint16(v), nil
	case string:
		parsed, err := strconv.ParseUint(strings.TrimSpace(v), 0, 16)
		return uint16(parsed), err
	default:
		return 0, fmt.Errorf("debug BAP id has unsupported type %T", value)
	}
}
