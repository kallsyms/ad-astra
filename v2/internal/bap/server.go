package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

const (
	defaultServiceSelectLocator      = "Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431"
	venusMissionServiceSelectLocator = "Tue_07282026_114211_261596@x64@tiger.service@N15C04VM0431"
)

const (
	defaultGeneratedSequenceStart uint32 = 0x370
	defaultGeneratedSequenceStep  uint32 = 0x10
	defaultResourceSequenceStart  uint32 = 0x37
	directorPeerHandleSeed        uint64 = 0x02757235
	directorPeerHandleStep        uint64 = 0x43
)

type Server struct {
	Addr             string
	Role             string
	ActivityEndpoint string
	WorldEndpoint    string
	ServiceLocator   string
	// VenusActivityPrepResourcesReady is false until this server can create
	// the connection state asserted by the retail Venus activity-prep deltas.
	// Sending those deltas without that state makes the client report
	// NO CONNECTION immediately. Keep the switch explicit so packet-ordering
	// tests and future peer-handoff work can opt in without inferring readiness
	// from unrelated setup fields such as the console MAC address.
	VenusActivityPrepResourcesReady bool
	// VenusPeerReservationSequenceReady is false until the reconstructed
	// late-sensor/peer-reservation sequence can preserve the retail branch that
	// opens the mission-host activity socket. Enabling the current partial
	// sequence makes RPCS3 send state-sync 0x20 on both existing activity
	// sockets and then peer_leave before it creates the host socket.
	VenusPeerReservationSequenceReady bool
	Store                             *db.Store
	Registry                          *Registry
	Tracer                            *FrameTracer
	MaxFrameBody                      int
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

type venusMissionPeerPrepBurst struct {
	mu               sync.Mutex
	primary          *Session
	world            *Session
	primaryReq       SelectedAccountRequest
	primaryPayload   []byte
	primaryResponses []SelectedAccountResponse
	worldReq         SelectedAccountRequest
	worldPayload     []byte
	worldResponses   []SelectedAccountResponse
	worldToken       [8]byte
	livePeerRecord   bool
	triggerOrdinal   int
	triggerContext   uint32
	primaryHeadSent  bool
	primaryBatchSent bool
	worldBatchSent   bool
}

func (p *venusMissionPeerPrepBurst) claimNativeSequence() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.primaryBatchSent || p.worldBatchSent {
		return false
	}
	p.primaryHeadSent = true
	p.primaryBatchSent = true
	p.worldBatchSent = true
	return true
}

type Session struct {
	id         string
	role       string
	remote     string
	local      string
	server     *Server
	conn       net.Conn
	outbound   chan outboundBatch
	outboundMu sync.RWMutex
	connIndex  int
	closed     atomic.Bool

	mu                              sync.Mutex
	crypto                          sessionCrypto
	cryptoReady                     bool
	serviceToken                    [8]byte
	nextGeneratedSeq                uint32
	nextResourceSequence            uint32
	nextAppSequence                 uint32
	generatedTokenCounts            map[uint16]int
	selectedKindCounts              map[SelectedAccountKind]int
	selectedAccountCapturedSetup    []byte
	selectedAccountLiveSetup        []byte
	selectedAccountClientPeerRecord []byte
	selectedAccountHostAuthority10  []byte
	selectedAccountHostAuthority13  []byte
	selectedAccountLatePollStatus   bool
	selectedAccountPendingAuth9     bool
	selectedAccountAuth9Sent        bool
	selectedAccountShortStateSent   bool
	selectedAccountPostAuthHB4Sent  bool
	selectedAccountTerminalSent     bool
	bootstrapResourcePushed         bool
	ackGateResourcePending          bool
	ackGateSeen                     int
	ackGateResourcesSent            bool
	directorResourcePushed          bool
	postDirector02BEMapResources    bool
	activityPrepResourcesPushed     bool
	directorPeerSetupSeen           bool
	directorPeerName                string
	directorPeerHandle              uint64
	worldMissionSelected            bool
	worldMissionSecondaryActivity   bool
	worldMissionHostActivity        bool
	venusMissionPeerPrep            *venusMissionPeerPrepBurst
	venusPostPeerAuthPending        bool
	pendingDirectorStatus20         bool
	pendingDirectorStatus20Context  uint32
	pendingDirector0068             bool
	pendingDirector0068Context      uint32
	pendingDirector0068Ordinal      int
	createFlowActive                bool
	pendingCreateRoster             bool
	createdCharacterID              string
	createAckGateResourcePending    bool
	createAckGateSeen               int
	clientIDs                       []uint16
	serverIDs                       []uint16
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
	mu                           sync.RWMutex
	nextID                       uint64
	sessions                     map[string]*Session
	startedAt                    time.Time
	characterSelectedAt          time.Time
	worldMissionHandoff          bool
	worldMissionClientPeerRecord []byte
	worldMissionLatePreludeSent  bool
	worldMissionPeerPrepReleased bool
	directorPeerHandleCounter    uint64
}

type DebugEvent struct {
	ID        int64
	Type      string
	SessionID string
	Payload   json.RawMessage
}

func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}

func (r *Registry) noteCharacterSelected(at time.Time) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.startedAt.IsZero() {
		r.startedAt = at
	}
	r.characterSelectedAt = at
}

func (r *Registry) venusActivityPrepClocks(at time.Time) venusActivityPrepClocks {
	clocks := venusActivityPrepClocks{
		Unix:         uint32(at.Unix()),
		RewriteTicks: true,
	}
	if r == nil {
		return clocks
	}
	r.mu.RLock()
	startedAt := r.startedAt
	selectedAt := r.characterSelectedAt
	r.mu.RUnlock()
	if !startedAt.IsZero() && at.After(startedAt) {
		clocks.GlobalTicks = uint32(at.Sub(startedAt) / (time.Second / 8))
	}
	if !selectedAt.IsZero() && at.After(selectedAt) {
		clocks.SelectedTicks = uint32(at.Sub(selectedAt) / (time.Second / 4))
	}
	return clocks
}

func (r *Registry) allocateDirectorPeerHandle() uint64 {
	if r == nil {
		return directorPeerHandleSeed
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.directorPeerHandleCounter == 0 {
		r.directorPeerHandleCounter = directorPeerHandleSeed
	}
	handle := r.directorPeerHandleCounter
	r.directorPeerHandleCounter += directorPeerHandleStep
	return handle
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

func (r *Registry) hasWorldMissionSelection() bool {
	for _, session := range r.sessionsForRole("main") {
		session.mu.Lock()
		selected := session.worldMissionSelected
		session.mu.Unlock()
		if selected {
			return true
		}
	}
	return false
}

func (r *Registry) noteWorldMissionHandoff() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.worldMissionHandoff = true
	r.mu.Unlock()
}

func (r *Registry) hasWorldMissionHandoff() bool {
	if r == nil {
		return false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.worldMissionHandoff
}

func (r *Registry) noteWorldMissionClientPeerRecord(record []byte) {
	if r == nil || len(record) != selectedAccountPeerRecordLen {
		return
	}
	r.mu.Lock()
	r.worldMissionClientPeerRecord = append([]byte(nil), record...)
	r.mu.Unlock()
}

func (r *Registry) worldMissionClientPeerRecordSnapshot() []byte {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]byte(nil), r.worldMissionClientPeerRecord...)
}

func (r *Registry) consumeWorldMissionLatePrelude() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.worldMissionLatePreludeSent {
		return false
	}
	r.worldMissionLatePreludeSent = true
	return true
}

func (r *Registry) consumeWorldMissionPeerPrepArm() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.worldMissionPeerPrepReleased {
		return false
	}
	r.worldMissionPeerPrepReleased = true
	return true
}

func (r *Registry) hasOtherActiveSession(role, id string) bool {
	role = normalizedRole(role)
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, session := range r.sessions {
		if session.id != id && session.role == role && !session.closed.Load() {
			return true
		}
	}
	return false
}

func (r *Registry) otherActivityServiceToken(id string) ([8]byte, bool) {
	if r == nil {
		return [8]byte{}, false
	}
	r.mu.RLock()
	var sessions []*Session
	for _, session := range r.sessions {
		if session.id != id && session.role == "activity" && !session.closed.Load() {
			sessions = append(sessions, session)
		}
	}
	r.mu.RUnlock()
	for _, session := range sessions {
		token := session.currentServiceToken()
		if !allZeroBytes(token[:]) {
			return token, true
		}
	}
	return [8]byte{}, false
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
		session.outboundMu.Lock()
		close(session.outbound)
		session.outboundMu.Unlock()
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
			batchErr := s.writeMessages(batch.messages)
			if batchErr != nil {
				slog.Warn("v2 bap write failed", "session_id", s.id, "message_count", len(batch.messages), "err", batchErr)
				if batch.done != nil {
					batch.done <- batchErr
				}
				return
			}
			if batch.done != nil {
				batch.done <- batchErr
			}
		}
	}
}

func (s *Session) writeMessage(msg outboundMessage) error {
	return s.writeMessages([]outboundMessage{msg})
}

// writeMessages preserves an outbound batch as one transport write. Captured
// selected-account setup bursts carry several independently framed BAP
// messages in one TCP payload, and the client can reject the transition if it
// observes only the first row before the remainder of that logical burst.
func (s *Session) writeMessages(messages []outboundMessage) error {
	if len(messages) == 0 {
		return nil
	}
	wires := make([][]byte, 0, len(messages))
	totalLen := 0
	for _, msg := range messages {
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
		wires = append(wires, wire)
		totalLen += len(wire)
	}
	transportPayload := make([]byte, 0, totalLen)
	for _, wire := range wires {
		transportPayload = append(transportPayload, wire...)
	}
	if _, err := io.Copy(s.conn, bytes.NewReader(transportPayload)); err != nil {
		return err
	}
	for _, msg := range messages {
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
	}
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
		if msg.frameKind == FrameKindEncrypted {
			s.reserveAppContextAfter(msg.context)
		}
		if msg.msgID == MsgResourceList {
			s.observeOutboundResourcePayload(ctx, msg.payload)
		}
		msg.payload = append([]byte(nil), msg.payload...)
		copied[i] = msg
	}
	s.outboundMu.RLock()
	defer s.outboundMu.RUnlock()
	if s.closed.Load() {
		return net.ErrClosed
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
	s.reserveAppContextAfter(plain.Context)
	s.traceClient(FrameKindEncrypted, plain)
	slog.Info("v2 bap encrypted message",
		"session_id", s.id,
		"id", fmt.Sprintf("0x%04x", plain.ID),
		"context", plain.Context,
		"payload_len", len(plain.Payload),
	)
	switch plain.ID {
	case MsgServiceSelectRequest:
		s.noteWorldMissionActivityPhase()
		s.ensureDistinctWorldServiceToken()
		locator := s.serviceSelectLocator()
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

func (s *Session) serviceSelectLocator() string {
	if s.server != nil && strings.TrimSpace(s.server.ServiceLocator) != "" {
		return strings.TrimSpace(s.server.ServiceLocator)
	}
	if s.server != nil && s.server.Registry != nil && s.server.Registry.hasWorldMissionSelection() {
		// The activity connection is a separate Session, so carry the main
		// connection's launch selection across the shared registry. A service
		// locator is capture-instance state; do not mix the Tower locator into
		// the Venus activity exchange.
		return venusMissionServiceSelectLocator
	}
	return defaultServiceSelectLocator
}

func (s *Session) worldMissionSelectionActive() bool {
	s.mu.Lock()
	selected := s.worldMissionSelected
	s.mu.Unlock()
	if selected {
		return true
	}
	return s.server != nil &&
		s.server.Registry != nil &&
		s.server.Registry.hasWorldMissionSelection()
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
	fixture, ok, err := LoadNamedResourceFixture(BootstrapResourceFixtureName)
	if err != nil {
		slog.Warn("v2 bootstrap resource fixture load failed",
			"session_id", s.id,
			"fixture", BootstrapResourceFixtureName,
			"err", err,
		)
		return nil
	}
	if !ok {
		slog.Warn("v2 bootstrap resource fixture unavailable",
			"session_id", s.id,
			"fixture", BootstrapResourceFixtureName,
		)
		return nil
	}
	return s.sendEncrypted(ctx, MsgResourceList, fixture.Context, fixture.Payload)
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
	if token == GeneratedTokenSelectCharacter {
		if _, ok := ParseSelectCharacterRequest(plain.Payload); ok && s.server != nil && s.server.Registry != nil {
			s.server.Registry.noteCharacterSelected(time.Now())
		}
	}
	if s.server != nil && s.server.Store != nil {
		switch token {
		case GeneratedTokenUseRewardPackage:
			if req, ok := ParseUseRewardPackageRequest(plain.Payload); ok {
				slog.Info("v2 generated package-use request",
					"session_id", s.id,
					"context", plain.Context,
					"package_key", fmt.Sprintf("0x%016x", req.PackageKey),
					"tail", fmt.Sprintf("0x%x", req.Tail))
			}
		case GeneratedTokenQuestProgression:
			if req, ok := ParseQuestProgressionRequest(plain.Payload); ok && req.Marker != "" {
				slog.Info("v2 generated quest progression request",
					"session_id", s.id,
					"context", plain.Context,
					"marker", req.Marker)
			}
		case GeneratedTokenRahoolDecryption:
			if req, ok := ParseRahoolDecryptionRequest(plain.Payload); ok && req.Marker != "" {
				slog.Info("v2 generated Rahool decryption request",
					"session_id", s.id,
					"context", plain.Context,
					"marker", req.Marker)
			}
		case GeneratedTokenSelectCharacter:
			if req, ok := ParseSelectCharacterRequest(plain.Payload); ok {
				if err := s.selectCharacterByRuntimeKey(ctx, req.CharacterKey); err != nil {
					return err
				}
				if err := s.pushCharacterInventory(ctx); err != nil {
					return err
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
				if !IsCapturedContainerClaim0195(req) {
					if err := s.moveItemByRuntimeKey(ctx, req.ItemKey, "vault"); err != nil {
						return err
					}
					if err := s.pushCharacterInventory(ctx); err != nil {
						return err
					}
				}
			}
		}
	}
	ordinal := s.noteGeneratedToken(token)
	if handled, err := s.handleCreateFlowGenerated(ctx, token, ordinal, plain.Context); handled || err != nil {
		return err
	}

	switch token {
	case 0x02be:
		if sendResources, repeatStatus := s.consumePostDirector02BEState(); sendResources {
			return s.sendPostDirector02BE(ctx, plain.Context)
		} else if repeatStatus {
			return s.sendGeneratedCompletion(ctx, token, 3, plain.Context)
		}
		switch ordinal {
		case 1:
			if err := s.sendResourceFixtures(ctx, ResourceFixtureTowerSolo02BEFirst); err != nil {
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
	case GeneratedTokenUseRewardPackage:
		return s.sendItemReceivedForGeneratedPackageUse(ctx, plain)
	case GeneratedTokenVaultTransfer:
		if req, ok := ParseVaultTransferRequest(plain.Payload); ok && IsCapturedContainerClaim0195(req) {
			return s.sendContainerClaimForGeneratedRequest(ctx, plain, req)
		}
	case GeneratedTokenQuestProgression:
		if req, ok := ParseQuestProgressionRequest(plain.Payload); ok && req.Marker != "" {
			return s.sendQuestProgressionForGeneratedRequest(ctx, plain, req.Marker)
		}
	case GeneratedTokenRahoolDecryption:
		if req, ok := ParseRahoolDecryptionRequest(plain.Payload); ok && req.Marker != "" {
			return s.sendRahoolDecryptionForGeneratedRequest(ctx, plain, req.Marker)
		}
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

func (s *Session) sendPostDirector02BE(ctx context.Context, context uint32) error {
	var messages []outboundMessage
	if !s.worldMissionSelectionActive() {
		var err error
		messages, err = s.resourceFixtureMessages(ctx,
			ResourceFixtureTowerSoloPostDirectorOne,
			ResourceFixtureTowerSoloPostDirectorTwo,
		)
		if err != nil {
			return err
		}
	}
	// The retail Venus frames 13798-13800 include two resource deltas that
	// assert live activity/world-connection state. In the local no-peer path
	// they immediately make the client validate a connection that cannot
	// exist, producing 0x00ab "NO CONNECTION" and porpoise. This is the same
	// launch-tail class already proven unsafe for local Tower replay. Keep the
	// generated completion—which advances the request—but omit those retail
	// world-state deltas for a world mission until a real local peer/session
	// transition is implemented.
	completion, err := s.generatedCompletionMessage(0x02be, 3, context)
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
	payload := s.projectGeneratedFixturePayload(0x00ce, fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, payload))
}

func (s *Session) sendCreateEmptyRosterCompletion(ctx context.Context, context uint32) error {
	fixture, ok, err := LoadCreateEmptyRosterGeneratedResponseFixture()
	if err != nil {
		return err
	}
	if !ok {
		return s.sendGeneratedCompletion(ctx, 0x00ce, 1, context)
	}
	payload := s.projectGeneratedFixturePayload(0x00ce, fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, payload))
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
	payload := s.projectGeneratedFixturePayload(0x00ce, fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, payload))
}

func (s *Session) sendCreateSummaryCompletion(ctx context.Context, context uint32) error {
	fixture, ok, err := LoadCreateSummaryGeneratedResponseFixture()
	if err != nil {
		return err
	}
	if !ok {
		return s.sendGeneratedCompletion(ctx, 0x00cd, 1, context)
	}
	payload := s.projectGeneratedFixturePayload(0x00cd, fixture.Payload)
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, context, payload))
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

func (s *Session) generatedCompletionMessage(token uint16, ordinal int, responseContext uint32) (outboundMessage, error) {
	var fixture GeneratedResponseFixture
	var ok bool
	var err error
	if token == 0x00ce &&
		ordinal == 1 &&
		s.destinationProjectionMode(context.Background()) == DestinationProjectionModeVenusMission {
		fixture, ok, err = LoadVenusMissionRosterGeneratedResponseFixture()
	} else {
		fixture, ok, err = LoadGeneratedResponseFixtureForOrdinal(token, ordinal)
	}
	if err != nil {
		slog.Warn("v2 generated fixture load failed",
			"session_id", s.id,
			"token", fmt.Sprintf("0x%04x", token),
			"ordinal", ordinal,
			"err", err,
		)
	} else if ok {
		payload := s.projectGeneratedFixturePayload(token, fixture.Payload)
		return outboundEncryptedMessage(MsgGeneratedResponse, responseContext, payload), nil
	}
	sequence := s.nextGeneratedSequence()
	return outboundEncryptedMessage(MsgGeneratedResponse, responseContext, NewGeneratedStatus(token, sequence).Marshal()), nil
}

func (s *Session) projectGeneratedFixturePayload(token uint16, payload []byte) []byte {
	if _, ok := generatedStatusSequence(payload); ok {
		return NewGeneratedStatus(token, s.nextGeneratedSequence()).Marshal()
	}
	s.advanceGeneratedSequenceFromFixture(payload)
	return payload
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
	return nil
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
	// The Venus initialization fixture can complete its ack-gated resource
	// burst before this status arrives. Do not let that scheduling difference
	// manufacture a Director resource push before the client has selected an
	// activity. The successful orbit ordering sends the status alone; the
	// real subtype-4 selector later arms the capture-matched launch resources.
	if s.destinationProjectionMode(ctx) == DestinationProjectionModeVenusMission &&
		!s.worldMissionSelectionActive() {
		return s.sendEncrypted(ctx, 0x21, plain.Context, []byte{0x00, 0xc8, 0x20, 0x00})
	}
	if s.deferDirectorStatus20(plain.Context) {
		return nil
	}
	if err := s.sendEncrypted(ctx, 0x21, plain.Context, []byte{0x00, 0xc8, 0x20, 0x00}); err != nil {
		return err
	}
	if !s.consumeDirectorResourcePush() {
		return nil
	}
	return s.sendResourceFixtures(ctx, ResourceFixtureTowerSolo0068Director)
}

func (s *Session) handleStatus12(ctx context.Context, plain Plaintext) error {
	if context20, ok := s.consumePendingDirectorStatus20(); ok {
		resourceMessages, err := s.resourceFixtureMessages(ctx, ResourceFixtureTowerSolo0068Director)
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

func (s *Session) consumePostDirector02BEState() (bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.directorResourcePushed {
		return false, false
	}
	if !s.postDirector02BEMapResources {
		s.postDirector02BEMapResources = true
		return true, false
	}
	return false, true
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
	messages, err := s.resourceFixtureMessages(ctx, names...)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) sendResourceFixturesAndWait(ctx context.Context, names ...string) error {
	messages, err := s.resourceFixtureMessages(ctx, names...)
	if err != nil {
		return err
	}
	return s.enqueueBatchAndWait(ctx, messages)
}

func (s *Session) resourceFixtureMessages(ctx context.Context, names ...string) ([]outboundMessage, error) {
	messages := make([]outboundMessage, 0, len(names))
	projectionMode := s.destinationProjectionMode(ctx)
	for _, name := range names {
		projectedNames := s.resourceFixtureNamesForProfile(projectionMode, name)
		for _, projectedName := range projectedNames {
			fixture, ok, err := LoadNamedResourceFixture(projectedName)
			if err != nil {
				slog.Warn("v2 generated resource fixture load failed",
					"session_id", s.id,
					"fixture", projectedName,
					"requested_fixture", name,
					"destination_projection_mode", projectionMode,
					"err", err,
				)
				return nil, err
			}
			if !ok {
				slog.Warn("v2 generated resource fixture unavailable",
					"session_id", s.id,
					"fixture", projectedName,
					"requested_fixture", name,
					"destination_projection_mode", projectionMode,
				)
				continue
			}
			payload, err := s.projectResourceFixtureSequences(ctx, fixture)
			if err != nil {
				return nil, err
			}
			messages = append(messages, outboundEncryptedMessage(MsgResourceList, fixture.Context, payload))
		}
	}
	return messages, nil
}

func (s *Session) projectResourceFixtureSequences(ctx context.Context, fixture ResourceFixture) ([]byte, error) {
	list := fixture.List.Clone()
	for i := range list.Parents {
		parent := &list.Parents[i]
		if parent.Type == 4 && parent.Key == defaultAccountParentKey {
			parent.Sequence = s.nextResourceSeq(ctx)
			continue
		}
		parent.Sequence = s.nextResourceSeqForParent(ctx, parent.Type, parent.Key, parent.Sequence)
	}
	payload, err := list.MarshalPayload()
	if err != nil {
		return nil, fmt.Errorf("project resource fixture %q sequences: %w", fixture.Name, err)
	}
	return payload, nil
}

func (s *Session) resourceFixtureNamesForProfile(projectionMode string, name string) []string {
	s.mu.Lock()
	worldMissionSelected := s.worldMissionSelected
	s.mu.Unlock()
	if worldMissionSelected {
		switch name {
		case ResourceFixtureTowerSoloPostDirectorOne:
			return []string{ResourceFixtureVenusMissionPostDirectorOne}
		case ResourceFixtureTowerSoloPostDirectorTwo:
			return []string{ResourceFixtureVenusMissionPostDirectorTwo}
		case ResourceFixtureTowerSoloActivityPrepOne:
			return []string{ResourceFixtureVenusMissionActivityPrepOne}
		case ResourceFixtureTowerSoloActivityPrepTwo:
			return []string{ResourceFixtureVenusMissionActivityPrepTwo}
		case ResourceFixtureTowerSoloActivityPrepThree:
			return []string{ResourceFixtureVenusMissionActivityPrepThree}
		case ResourceFixtureTowerSoloActivityPrepFour:
			return []string{ResourceFixtureVenusMissionActivityPrepFour}
		}
	}
	return DestinationProjectionResourceFixtureNames(projectionMode, name)
}

func (s *Session) markDirectorSelection(worldMission bool, launchSelection bool) {
	s.mu.Lock()
	s.worldMissionSelected = worldMission
	// A subtype-4 request with an actual activity selector starts a fresh
	// launch transition. Empty subtype-4 requests also occur while entering
	// orbit; arming post-selection resources for those sends the launch
	// resources too early and the client rejects the transition.
	if launchSelection {
		s.directorResourcePushed = true
	}
	s.postDirector02BEMapResources = false
	s.activityPrepResourcesPushed = false
	s.mu.Unlock()
}

func (s *Session) destinationProjectionMode(ctx context.Context) string {
	if s == nil || s.server == nil || s.server.Store == nil {
		return ""
	}
	_, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return ""
	}
	return CharacterDestinationProjectionMode(ctx, s.server.Store, character.ID)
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
	if req.Kind == SAJoinRequest && ordinal == 1 {
		s.noteWorldMissionActivityPhase()
	}
	if s.isWorldMissionSecondaryActivity() && req.Kind == SAClientAuthoritativeDataUpdate {
		s.noteSelectedAccountClientPeerRecord(plain.Payload)
	}
	if s.isWorldMissionHostActivity() && req.Kind == SAClientAuthoritativeDataUpdate {
		s.noteSelectedAccountMissionHostAuthority(req)
	}
	if s.server != nil && s.server.VenusPeerReservationSequenceReady && s.shouldReleaseVenusMissionLatePrelude(req) {
		handled, err := s.sendVenusMissionLatePrelude(ctx, req, ordinal, plain.Context)
		if err != nil {
			return err
		}
		if handled {
			return nil
		}
	}
	if s.server != nil && s.server.VenusPeerReservationSequenceReady && s.shouldArmVenusMissionPeerPrep(req) {
		handled, err := s.sendVenusMissionPeerPrepArm(req, ordinal, plain.Context)
		if err != nil {
			return err
		}
		if handled {
			return nil
		}
	}
	if s.server != nil && s.server.VenusPeerReservationSequenceReady {
		handled, err := s.sendVenusMissionPeerPrepHead(ctx, req, plain.Payload, ordinal, plain.Context)
		if err != nil {
			return err
		}
		if handled {
			return nil
		}
	}
	fixtureNames := selectedAccountFixtureNamesForRequest(req, ordinal, plain.Payload)
	venusExplicitSilence := false
	if s.worldMissionSelectionActive() {
		var names []string
		var overridden bool
		if postPeerNames, ok := s.consumeVenusPostPeerAuth(req); ok {
			names, overridden = postPeerNames, true
		} else if s.isWorldMissionHostActivity() {
			names, overridden = selectedAccountVenusMissionHostFixtureNamesOverride(req, ordinal)
		} else if s.isWorldMissionSecondaryActivity() {
			names, overridden = selectedAccountVenusWorldFixtureNamesOverride(req, ordinal, plain.Payload)
		} else {
			names, overridden = selectedAccountVenusFixtureNamesOverride(req, ordinal)
		}
		if overridden {
			fixtureNames = names
			venusExplicitSilence = len(names) == 0
		}
	}
	if venusExplicitSilence {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "silent", nil, nil)
		slog.Info("v2 selected-account request is explicitly silent for Venus mission",
			"session_id", s.id,
			"kind", fmt.Sprintf("0x%02x", req.Kind),
			"ordinal", ordinal,
		)
		return nil
	}
	decision := "fixture_burst"
	if len(fixtureNames) == 0 {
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
	if len(fixtureNames) > 0 {
		fixtureName = fixtureNames[0]
		var responses []SelectedAccountResponse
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
			responseRequestPayload := plain.Payload
			if req.Kind == SAJoinRequest && s.isWorldMissionSecondaryActivity() {
				if projected, projectedOK := projectVenusWorldRoutedJoin(fixture.CapturedRequestPayload, plain.Payload); projectedOK {
					responseRequestPayload = projected
				}
			}
			if req.Kind == SAJoinRequest {
				s.noteSelectedAccountSetup(fixture.CapturedRequestPayload, responseRequestPayload)
			}
			fixtureResponses := fixture.ResponsesForLiveRequest(responseRequestPayload)
			if name == SAFixtureVenusEyePrimaryAuthority23 || name == SAFixtureVenusEyeWorldAuthority23 {
				fixtureResponses, _ = rewriteVenusEyeAuthority23ActivityKey(fixtureResponses)
			}
			if name == SAFixtureVenusEyeWorldAuthority23 {
				// The Eye 23-byte world burst has the right live request shape and
				// pacing, but its 39-byte membership row carries mission-specific
				// active-state bits after the activity key. Compose it with the
				// native Ishtar post-peer membership row instead of projecting the
				// key alone.
				if ishtarFixture, loaded, loadErr := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldPostPeerAuth); loadErr == nil && loaded {
					ishtarResponses := ishtarFixture.ResponsesForLiveRequest(responseRequestPayload)
					fixtureResponses, _ = rewriteVenusEyeWorldAuthority23MembershipForIshtar(fixtureResponses, ishtarResponses)
				}
			}
			responses = append(responses, fixtureResponses...)
		}
		if len(responses) > 0 {
			responses = s.rewriteSelectedAccountResponsesWithSetup(responses)
			if s.isWorldMissionSecondaryActivity() || s.isWorldMissionHostActivity() {
				responses = s.rewriteSelectedAccountResponsesWithClientPeerRecord(responses)
			}
			if len(fixtureNames) == 1 && fixtureNames[0] == SAFixtureVenusEyePrimaryAuthority23 &&
				s.server != nil && s.server.Registry != nil {
				liveRecord := s.server.Registry.worldMissionClientPeerRecordSnapshot()
				if len(liveRecord) == selectedAccountPeerRecordLen {
					for i := range responses {
						responses[i], _ = rewriteSelectedAccountResponsePeerRecords(responses[i], liveRecord)
					}
				}
			}
			if s.isWorldMissionHostActivity() {
				responses = s.rewriteSelectedAccountMissionHostRequestMirrors(fixtureNames, responses)
			}
			if s.isWorldMissionSecondaryActivity() {
				linkedToken := req.ServiceToken
				if s.server != nil && s.server.Registry != nil {
					if primaryToken, ok := s.server.Registry.otherActivityServiceToken(s.id); ok {
						linkedToken = primaryToken
					}
				}
				responses = rewriteVenusWorldLinkedActivityToken(responses, linkedToken)
			}
			s.noteSelectedAccountFixtureBurst(req, plain.Payload, fixtureNames, responses)
			s.traceSelectedAccountResolution(req, ordinal, plain.Context, decision, fixtureNames, responses)
			if req.Kind == SASendClientHeartbeat && ordinal == 2 && s.worldMissionSelectionActive() {
				interleaved, err := s.sendVenusMissionHeartbeatTwoInterleaved(ctx, responses)
				if err != nil {
					return err
				}
				if interleaved {
					return nil
				}
			}
			if s.worldMissionSelectionActive() {
				paced, err := s.sendVenusWorldResponsesPaced(ctx, fixtureNames, responses)
				if err != nil {
					return err
				}
				if paced {
					return nil
				}
			}
			if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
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
	if selectedAccountShouldSuppressResponseForResolvedFixture(req, ordinal, fixtureName) {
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

func selectedAccountResponseMessages(responses []SelectedAccountResponse) []outboundMessage {
	batch := make([]outboundMessage, 0, len(responses))
	for _, response := range responses {
		batch = append(batch, outboundEncryptedMessage(MsgSelectedAccountResp, response.Context, response.Marshal()))
	}
	return batch
}

func (s *Session) sendSelectedAccountResponsesAndWait(ctx context.Context, responses []SelectedAccountResponse) error {
	return s.enqueueBatchAndWait(ctx, selectedAccountResponseMessages(responses))
}

type selectedAccountResponseBatchPlan struct {
	start       int
	end         int
	delayBefore time.Duration
}

func venusWorldResponseBatchPlan(fixtureNames []string, responses []SelectedAccountResponse) ([]selectedAccountResponseBatchPlan, bool) {
	if len(fixtureNames) != 1 {
		return nil, false
	}
	responseKindsMatch := func(want ...SelectedAccountKind) bool {
		if len(responses) != len(want) {
			return false
		}
		for i := range want {
			if responses[i].RowKind != want[i] {
				return false
			}
		}
		return true
	}

	switch fixtureNames[0] {
	case SAFixtureVenusMissionWorldHandoff:
		if !responseKindsMatch(0x0b, 0x01, 0x02, 0x05, 0x0b) {
			return nil, false
		}
		// Hardware frames 13965 and 14001/14006 form two waves on the
		// original activity socket, separated by 96.6 ms. The second wave
		// lands while the world socket processes its initial membership.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 3},
			{start: 3, end: 5, delayBefore: 97 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHandoffMember7:
		if !responseKindsMatch(0x01, 0x02) {
			return nil, false
		}
		// Hardware frame 14018 follows the membership acknowledgement by
		// 77.9 ms, while the world socket is sending its first sensor state.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 2, delayBefore: 78 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHandoffKind06:
		if !responseKindsMatch(0x05) {
			return nil, false
		}
		// Hardware frame 14024 follows this first-socket sensor message by
		// 501.8 ms; the world incident is emitted during that interval.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 1, delayBefore: 502 * time.Millisecond},
		}, true
	case SAFixtureVenusWorldSetup:
		if !responseKindsMatch(0x04, 0x05, 0x00, 0x0b, 0x01, 0x02, 0x05) {
			return nil, false
		}
		// Hardware frames 13941/13943 and 13955 form two distinct waves,
		// separated by 300.9 ms. Flattening them makes the client run the
		// setup transition twice before the first state wave is committed.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 4},
			{start: 4, end: 7, delayBefore: 301 * time.Millisecond},
		}, true
	case SAFixtureVenusWorldInit:
		if !responseKindsMatch(0x05, 0x0b, 0x01, 0x02, 0x05) {
			return nil, false
		}
		// Hardware frames 13962 and 13966 separate the large final sensor
		// authorization row from the preceding state rows by 94.4 ms.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 4},
			{start: 4, end: 5, delayBefore: 94 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionPeerPrep:
		if !responseKindsMatch(0x0b, 0x01, 0x02) {
			return nil, false
		}
		// Hardware frame 14098 publishes the large peer authorization row
		// 137.0 ms after peer prep; frame 14105 follows with account rows
		// another 296.7 ms later.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 1, delayBefore: 137 * time.Millisecond},
			{start: 1, end: 3, delayBefore: 297 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionPostPeerAuth, SAFixtureVenusWorldPostPeerAuth:
		if !responseKindsMatch(0x0b, 0x01, 0x02) {
			return nil, false
		}
		// Retail waits for a membership acknowledgement after this authority
		// update. RPCS3 can issue its disconnect decision before that request
		// when the peer-prep row was armed early, so release the same captured
		// membership wave from the authority boundary while preserving a
		// short commit delay.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 3, delayBefore: 250 * time.Millisecond},
		}, true
	case SAFixtureVenusEyePrimaryAuthority23:
		if !responseKindsMatch(0x05, 0x0b, 0x01, 0x02) {
			return nil, false
		}
		// The later Eye of a Gate Lord Venus capture contains the exact
		// 23-byte authority shape emitted by local RPCS3. Its primary socket
		// receives a compact status at +109 ms, the large membership row at
		// +203 ms, and the account rows another 296 ms later.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 1, delayBefore: 109 * time.Millisecond},
			{start: 1, end: 2, delayBefore: 94 * time.Millisecond},
			{start: 2, end: 4, delayBefore: 296 * time.Millisecond},
		}, true
	case SAFixtureVenusEyeWorldAuthority23:
		if !responseKindsMatch(0x05, 0x0b, 0x01, 0x02) {
			return nil, false
		}
		// The simultaneous non-primary request in the same Eye of a Gate Lord
		// capture receives its compact status/membership/account wave as one
		// batch 405 ms after the request.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 4, delayBefore: 405 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHostSetup:
		if !responseKindsMatch(0x04, 0x05, 0x00, 0x0b, 0x01, 0x02, 0x05) {
			return nil, false
		}
		// Hardware frames 14193/14195 establish the mission host, then frame
		// 14208 publishes the first account/state wave 296 ms later.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 4},
			{start: 4, end: 7, delayBefore: 296 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHostState:
		if !responseKindsMatch(0x05) {
			return nil, false
		}
		// Hardware frame 14213 publishes this state row 184.7 ms after the
		// initial mission-host authoritative request batch.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 1, delayBefore: 185 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHostAuthorize:
		if !responseKindsMatch(0x0b, 0x01, 0x02) {
			return nil, false
		}
		// Hardware frame 14216 follows the membership/authorization update
		// in frame 14215 by 94.3 ms.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 3, delayBefore: 94 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHostMember3:
		if !responseKindsMatch(0x0b, 0x01, 0x02) {
			return nil, false
		}
		// Hardware frame 14227 follows membership trailer 3 by 82.7 ms.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 3, delayBefore: 83 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHostMember4:
		if !responseKindsMatch(0x0b) {
			return nil, false
		}
		// Hardware frame 14237 follows membership trailer 4 by 486.8 ms.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 1, delayBefore: 487 * time.Millisecond},
		}, true
	case SAFixtureVenusMissionHostStateSync:
		if !responseKindsMatch(0x05) {
			return nil, false
		}
		// Hardware frame 14268 follows the first host 0x20 state sync by
		// 28.4 ms.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 1, delayBefore: 28 * time.Millisecond},
		}, true
	case SAFixtureTowerMissionHostLocalState:
		if !responseKindsMatch(0x05, 0x01, 0x02) {
			return nil, false
		}
		return []selectedAccountResponseBatchPlan{{start: 0, end: 3}}, true
	case SAFixtureTowerMissionHostLocalAuth:
		if !responseKindsMatch(0x0b, 0x01, 0x02, 0x00) {
			return nil, false
		}
		// Hardware frames 15620 and 15621 publish the membership/account
		// rows first and the allocation mask about 100 ms later.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 3},
			{start: 3, end: 4, delayBefore: 100 * time.Millisecond},
		}, true
	case SAFixtureTowerMissionHostLocalHB:
		if !responseKindsMatch(0x0b, 0x01, 0x02) {
			return nil, false
		}
		// Hardware frame 15640 follows the large membership row at frame
		// 15638 by about 166 ms.
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 1},
			{start: 1, end: 3, delayBefore: 166 * time.Millisecond},
		}, true
	default:
		return nil, false
	}
}

func (s *Session) sendVenusWorldResponsesPaced(ctx context.Context, fixtureNames []string, responses []SelectedAccountResponse) (bool, error) {
	plan, ok := venusWorldResponseBatchPlan(fixtureNames, responses)
	if !ok {
		return false, nil
	}
	for _, batch := range plan {
		if batch.delayBefore > 0 {
			timer := time.NewTimer(batch.delayBefore)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					<-timer.C
				}
				return true, ctx.Err()
			case <-timer.C:
			}
		}
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[batch.start:batch.end]); err != nil {
			return true, err
		}
	}
	return true, nil
}

func isVenusMissionHeartbeatTwoBurst(responses []SelectedAccountResponse) bool {
	wantKinds := [...]SelectedAccountKind{0x05, 0x01, 0x02, 0x0b, 0x01, 0x02, 0x12}
	if len(responses) != len(wantKinds) {
		return false
	}
	for i, want := range wantKinds {
		if responses[i].RowKind != want {
			return false
		}
	}
	return true
}

// sendVenusMissionHeartbeatTwoInterleaved preserves ordering across the
// activity and main TCP sessions. In the hardware capture, the second Venus
// heartbeat is not one seven-row activity burst followed by four main-session
// resources. Instead, those messages are interleaved as:
//
//	activity rows 0..2; main resources 1..3; activity rows 3..5;
//	main resource 4; activity row 6.
//
// The client chooses a different next request when it sees the flattened
// ordering, so each cross-session boundary waits for the preceding write. A
// local no-peer join cannot accept the four connection-state resources: it
// reports 0x00ab "NO CONNECTION" immediately. In that branch, retain the
// three activity-session batch boundaries but omit the unsafe resources.
func (s *Session) sendVenusMissionHeartbeatTwoInterleaved(ctx context.Context, responses []SelectedAccountResponse) (bool, error) {
	if !isVenusMissionHeartbeatTwoBurst(responses) {
		return false, nil
	}
	if s.server == nil || !s.server.VenusActivityPrepResourcesReady {
		for _, span := range [][2]int{{0, 3}, {3, 6}, {6, 7}} {
			if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[span[0]:span[1]]); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	if s.server == nil || s.server.Registry == nil {
		return false, nil
	}
	mainSessions := make([]*Session, 0, 1)
	for _, session := range s.server.Registry.sessionsForRole("main") {
		if session.consumeActivityPrepResourcesPush() {
			mainSessions = append(mainSessions, session)
		}
	}
	if len(mainSessions) == 0 {
		return false, nil
	}

	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[:3]); err != nil {
		return true, err
	}
	for _, session := range mainSessions {
		if err := s.sendVenusActivityPrepResourceFixturesAndWait(ctx, session,
			ResourceFixtureTowerSoloActivityPrepOne,
			ResourceFixtureTowerSoloActivityPrepTwo,
		); err != nil {
			return true, err
		}
		if err := s.sendVenusActivityPrepResourceFixturesAndWait(ctx, session, ResourceFixtureTowerSoloActivityPrepThree); err != nil {
			return true, err
		}
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[3:6]); err != nil {
		return true, err
	}
	for _, session := range mainSessions {
		if err := s.sendVenusActivityPrepResourceFixturesAndWait(ctx, session, ResourceFixtureTowerSoloActivityPrepFour); err != nil {
			return true, err
		}
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[6:]); err != nil {
		return true, err
	}
	return true, nil
}

func (s *Session) sendVenusActivityPrepResourceFixturesAndWait(ctx context.Context, target *Session, names ...string) error {
	messages, err := target.resourceFixtureMessages(ctx, names...)
	if err != nil {
		return err
	}
	_, liveSetup, ok := s.selectedAccountSetupPayloads()
	if ok {
		venusSetup, fixtureOK, fixtureErr := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
		if fixtureErr != nil {
			return fixtureErr
		}
		if !fixtureOK {
			return fmt.Errorf("Venus activity setup fixture unavailable")
		}
		clocks := venusActivityPrepClocks{Unix: uint32(time.Now().Unix())}
		if s.server != nil && s.server.Registry != nil {
			clocks = s.server.Registry.venusActivityPrepClocks(time.Now())
		}
		for i := range messages {
			if payload, rewritten := rewriteVenusActivityPrepResourcePayload(messages[i].payload, venusSetup.CapturedRequestPayload, liveSetup, clocks); rewritten {
				messages[i].payload = payload
			}
		}
	}
	return target.enqueueBatchAndWait(ctx, messages)
}

// shouldReleaseVenusMissionLatePrelude matches the local world socket's late
// 43-byte sensor request. Retail answers the paired primary/world sensor state,
// then publishes three small main-session resources before peer prep. The
// local client emits the same phase boundary but omits the intervening retail
// requests when those state changes are absent.
func (s *Session) shouldReleaseVenusMissionLatePrelude(req SelectedAccountRequest) bool {
	if !s.isWorldMissionSecondaryActivity() || req.Kind != SAKind06 || len(req.Body) != 43 ||
		!bytes.HasPrefix(req.Body, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x3d, 0x55, 0xe2, 0xdc, 0x43, 0x60}) ||
		binary.BigEndian.Uint32(req.Trailer[:]) != 0x00000020 ||
		s.server == nil || s.server.Registry == nil {
		return false
	}
	return s.server.Registry.consumeWorldMissionLatePrelude()
}

// shouldArmVenusMissionPeerPrep matches the earlier local world sensor that
// must receive the primary 0x0b row before the late main resources. Across
// local runs the a007e02561 selector family is stable while its live tail makes
// the body either 19 or 20 bytes. A later a003 sensor can also be 20 bytes, but
// it arrives after the primary socket has begun teardown and is not this phase.
// The registry's one-shot gate makes the matching sensor idempotent.
func (s *Session) shouldArmVenusMissionPeerPrep(req SelectedAccountRequest) bool {
	if !s.isWorldMissionSecondaryActivity() || req.Kind != SAKind06 || (len(req.Body) != 19 && len(req.Body) != 20) ||
		!bytes.HasPrefix(req.Body, []byte{
			0x00, 0x00, 0x00, 0x00, 0x00, 0x37, 0x3a, 0xa0, 0x63, 0x00,
			0xa0, 0x07, 0xe0, 0x25, 0x61,
		}) ||
		s.server == nil || s.server.Registry == nil {
		return false
	}
	return s.server.Registry.consumeWorldMissionPeerPrepArm()
}

func (s *Session) sendVenusMissionLatePrelude(
	ctx context.Context,
	req SelectedAccountRequest,
	ordinal int,
	requestContext uint32,
) (bool, error) {
	primaryFixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionLateSensors)
	if err != nil || !ok || len(primaryFixture.Responses) != 2 {
		return false, err
	}
	worldFixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldKind06_33)
	if err != nil || !ok || len(worldFixture.Responses) != 1 {
		return false, err
	}
	if s.server == nil || s.server.Registry == nil {
		return false, nil
	}
	var primary *Session
	for _, target := range s.server.Registry.sessionsForRole("activity") {
		if target == s || target.isWorldMissionSecondaryActivity() || target.isWorldMissionHostActivity() {
			continue
		}
		if primary != nil {
			return false, nil
		}
		primary = target
	}
	if primary == nil {
		return false, nil
	}
	prepareBurst := func(target *Session, fixture SelectedAccountBurstFixture) (SelectedAccountRequest, []byte, []SelectedAccountResponse, error) {
		liveReq, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
		if err != nil {
			return SelectedAccountRequest{}, nil, nil, err
		}
		liveReq.ServiceToken = target.currentServiceToken()
		livePayload := liveReq.Marshal()
		responses := fixture.ResponsesForLiveRequest(livePayload)
		responses = target.rewriteSelectedAccountResponsesWithSetup(responses)
		return liveReq, livePayload, responses, nil
	}
	primaryReq, primaryPayload, primaryResponses, err := prepareBurst(primary, primaryFixture)
	if err != nil || len(primaryResponses) != 2 {
		return false, err
	}
	worldReq, worldPayload, worldResponses, err := prepareBurst(s, worldFixture)
	if err != nil || len(worldResponses) != 1 {
		return false, err
	}
	primary.noteSelectedAccountFixtureBurst(primaryReq, primaryPayload, []string{SAFixtureVenusMissionLateSensors}, primaryResponses)
	s.noteSelectedAccountFixtureBurst(worldReq, worldPayload, []string{SAFixtureVenusWorldKind06_33}, worldResponses)

	// Retail: paired sensor requests, +351 ms primary rows, +124 ms world row,
	// +157 ms first resource, then +92 ms for the remaining resource pair.
	if err := waitContext(ctx, 351*time.Millisecond); err != nil {
		return true, err
	}
	primary.traceSelectedAccountResolution(primaryReq, ordinal, requestContext, "cross_activity_late_primary_sensors", []string{SAFixtureVenusMissionLateSensors}, primaryResponses)
	if err := primary.sendSelectedAccountResponsesAndWait(ctx, primaryResponses); err != nil {
		return true, err
	}
	if err := waitContext(ctx, 124*time.Millisecond); err != nil {
		return true, err
	}
	s.traceSelectedAccountResolution(worldReq, ordinal, requestContext, "cross_activity_late_world_sensor", []string{SAFixtureVenusWorldKind06_33}, worldResponses)
	if err := s.sendSelectedAccountResponsesAndWait(ctx, worldResponses); err != nil {
		return true, err
	}
	if err := waitContext(ctx, 157*time.Millisecond); err != nil {
		return true, err
	}
	for _, main := range s.server.Registry.sessionsForRole("main") {
		if err := main.sendResourceFixturesAndWait(ctx, ResourceFixtureVenusMissionLatePeerStateOne); err != nil {
			return true, err
		}
	}
	if err := waitContext(ctx, 92*time.Millisecond); err != nil {
		return true, err
	}
	for _, main := range s.server.Registry.sessionsForRole("main") {
		if err := main.sendResourceFixturesAndWait(ctx,
			ResourceFixtureVenusMissionLatePeerStateTwo,
			ResourceFixtureVenusMissionLatePeerStateThree,
		); err != nil {
			return true, err
		}
	}
	slog.Info("v2 released Venus late sensor/resource prelude",
		"session_id", s.id,
		"primary_session_id", primary.id,
	)
	return true, nil
}

func (s *Session) sendVenusMissionPeerPrepArm(req SelectedAccountRequest, ordinal int, requestContext uint32) (bool, error) {
	peerPrep, err := s.prepareVenusMissionPeerPrepAndWorldState()
	if err != nil || peerPrep == nil {
		s.traceSelectedAccountResolution(req, ordinal, requestContext, "cross_activity_peer_prep_arm_unavailable", nil, nil)
		return false, err
	}
	peerPrep.triggerOrdinal = ordinal
	peerPrep.triggerContext = requestContext
	primary := peerPrep.primary
	world := peerPrep.world
	primary.storeVenusMissionPeerPrep(peerPrep)
	world.storeVenusMissionPeerPrep(peerPrep)
	primary.noteSelectedAccountFixtureBurst(peerPrep.primaryReq, peerPrep.primaryPayload, []string{SAFixtureVenusMissionPeerPrep}, peerPrep.primaryResponses)
	world.noteSelectedAccountFixtureBurst(peerPrep.worldReq, peerPrep.worldPayload, []string{SAFixtureVenusWorldKind06_34}, peerPrep.worldResponses)
	s.traceSelectedAccountResolution(req, ordinal, requestContext, "cross_activity_peer_prep_armed", []string{SAFixtureVenusMissionPeerPrep, SAFixtureVenusWorldKind06_34}, nil)
	slog.Info("v2 armed Venus peer reservation",
		"session_id", world.id,
		"primary_session_id", primary.id,
	)
	return true, nil
}

func (s *Session) prepareVenusMissionPeerPrepAndWorldState() (*venusMissionPeerPrepBurst, error) {
	primaryFixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionPeerPrep)
	if err != nil || !ok || len(primaryFixture.Responses) != 3 {
		return nil, err
	}
	worldFixture, worldOK, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldKind06_34)
	if err != nil || !worldOK || len(worldFixture.Responses) != 4 {
		return nil, err
	}
	// Warm the two post-reservation fixtures while the client is still several
	// seconds away from subtype 1. Loading a fixture scans the capture on first
	// use; doing that in the authority handler would consume the client's short
	// disconnect window and turn a 250 ms paced response into a >1 s response.
	postPeerFixtures := map[string]int{
		SAFixtureVenusMissionPostPeerAuth:   3,
		SAFixtureVenusWorldPostPeerAuth:     3,
		SAFixtureVenusEyePrimaryAuthority23: 4,
		SAFixtureVenusEyeWorldAuthority23:   4,
	}
	for name, wantResponses := range postPeerFixtures {
		fixture, loaded, loadErr := LoadSelectedAccountBurstFixture(name)
		if loadErr != nil {
			return nil, loadErr
		}
		if !loaded || len(fixture.Responses) != wantResponses {
			return nil, fmt.Errorf("Venus post-peer fixture %q has %d responses", name, len(fixture.Responses))
		}
	}
	if s.server == nil || s.server.Registry == nil {
		return nil, nil
	}

	var primary *Session
	var world *Session
	for _, target := range s.server.Registry.sessionsForRole("activity") {
		if target.isWorldMissionHostActivity() {
			continue
		}
		if target.isWorldMissionSecondaryActivity() {
			if world != nil {
				return nil, nil
			}
			world = target
			continue
		}
		if primary != nil {
			return nil, nil
		}
		primary = target
	}
	if primary == nil || world == nil {
		return nil, nil
	}

	worldToken := world.currentServiceToken()
	livePeerRecord := s.server.Registry.worldMissionClientPeerRecordSnapshot()
	prepareBurst := func(target *Session, fixture SelectedAccountBurstFixture) (SelectedAccountRequest, []byte, []SelectedAccountResponse, error) {
		liveReq, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
		if err != nil {
			return SelectedAccountRequest{}, nil, nil, err
		}
		liveReq.ServiceToken = target.currentServiceToken()
		livePayload := liveReq.Marshal()
		responses := fixture.ResponsesForLiveRequest(livePayload)
		responses = target.rewriteSelectedAccountResponsesWithSetup(responses)
		for i := range responses {
			if len(livePeerRecord) == selectedAccountPeerRecordLen {
				responses[i], _ = rewriteSelectedAccountResponsePeerRecordEndpoints(responses[i], livePeerRecord)
			}
		}
		return liveReq, livePayload, responses, nil
	}
	primaryReq, primaryPayload, primaryResponses, err := prepareBurst(primary, primaryFixture)
	if err != nil || len(primaryResponses) != 3 {
		return nil, err
	}
	for i := range primaryResponses {
		// The large primary peer row names the captured world service token,
		// which is distinct from the primary fixture's outer token.
		primaryResponses[i].Body = rewriteSelectedAccountTokenBytes(
			primaryResponses[i].Body,
			worldFixture.CapturedToken[:],
			worldToken[:],
		)
	}
	worldReq, worldPayload, worldResponses, err := prepareBurst(world, worldFixture)
	if err != nil || len(worldResponses) != 4 {
		return nil, err
	}
	return &venusMissionPeerPrepBurst{
		primary:          primary,
		world:            world,
		primaryReq:       primaryReq,
		primaryPayload:   primaryPayload,
		primaryResponses: primaryResponses,
		worldReq:         worldReq,
		worldPayload:     worldPayload,
		worldResponses:   worldResponses,
		worldToken:       worldToken,
		livePeerRecord:   len(livePeerRecord) == selectedAccountPeerRecordLen,
	}, nil
}

func (s *Session) storeVenusMissionPeerPrep(peerPrep *venusMissionPeerPrepBurst) {
	s.mu.Lock()
	s.venusMissionPeerPrep = peerPrep
	s.mu.Unlock()
}

func (s *Session) venusMissionPeerPrepSnapshot() *venusMissionPeerPrepBurst {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.venusMissionPeerPrep
}

func (s *Session) waitForVenusMissionPeerPrep(ctx context.Context, timeout time.Duration) (*venusMissionPeerPrepBurst, error) {
	if peerPrep := s.venusMissionPeerPrepSnapshot(); peerPrep != nil {
		return peerPrep, nil
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			return s.venusMissionPeerPrepSnapshot(), nil
		case <-ticker.C:
			if peerPrep := s.venusMissionPeerPrepSnapshot(); peerPrep != nil {
				return peerPrep, nil
			}
		}
	}
}

func (s *Session) sendVenusMissionPeerPrepHead(
	ctx context.Context,
	req SelectedAccountRequest,
	payload []byte,
	ordinal int,
	requestContext uint32,
) (bool, error) {
	nativeAuthority := req.Kind == SAClientAuthoritativeDataUpdate && len(req.Body) == 13 &&
		bytes.Equal(req.Body, []byte{
			0x00, 0x00, 0x00, 0x00, 0xa9, 0xc2, 0x07, 0x0b, 0x7b, 0x65, 0x00, 0x00, 0x01,
		}) && req.Trailer == [4]byte{0xc1, 0x24, 0x09, 0x60}
	lateHeartbeatFallback := req.Kind == SASendClientHeartbeat && len(req.Body) == 1311
	if s.isWorldMissionHostActivity() || (!nativeAuthority && !lateHeartbeatFallback) {
		return false, nil
	}

	peerPrep := s.venusMissionPeerPrepSnapshot()
	if peerPrep == nil && lateHeartbeatFallback {
		// The world sensor and this primary heartbeat are handled by different
		// TCP goroutines. Give the sensor handler a bounded interval to publish
		// its prepared burst instead of silently losing the only heartbeat that
		// can advance the local client to peer reservation.
		var err error
		peerPrep, err = s.waitForVenusMissionPeerPrep(ctx, 2*time.Second)
		if err != nil {
			return true, err
		}
	}
	if peerPrep == nil {
		if lateHeartbeatFallback {
			s.traceSelectedAccountResolution(req, ordinal, requestContext, "cross_activity_heartbeat_peer_prep_unavailable", nil, nil)
		}
		return false, nil
	}

	primary := peerPrep.primary
	world := peerPrep.world
	if s != primary && s != world {
		return false, nil
	}
	if !peerPrep.claimNativeSequence() {
		return false, nil
	}
	responses := make([]SelectedAccountResponse, 0, len(peerPrep.primaryResponses)+len(peerPrep.worldResponses))
	responses = append(responses, peerPrep.primaryResponses...)
	responses = append(responses, peerPrep.worldResponses...)
	fixtureNames := []string{SAFixtureVenusMissionPeerPrep, SAFixtureVenusWorldKind06_34}
	decision := "cross_activity_native_peer_prep_sequence"
	if lateHeartbeatFallback {
		decision = "cross_activity_heartbeat_peer_prep_fallback"
	}

	// Retail emits the 13-byte authority request on the primary socket and a
	// paired kind-0x06 state request on the world socket. Local RPCS3 instead
	// emits the exact 13-byte request twice on the world TCP connection. The
	// selected-account rows carry their own service tokens, so publish both
	// logical response batches on the connection which produced the native
	// trigger. Sending only the world-token batch here leaves the primary peer
	// authorization absent; waiting for the duplicate request leaves both client
	// state machines enough time to enter teardown.
	primary.markVenusPostPeerAuthPending()
	world.markVenusPostPeerAuthPending()
	s.noteSelectedAccountFixtureBurst(req, payload, fixtureNames, responses)
	s.traceSelectedAccountResolution(req, ordinal, requestContext, decision, fixtureNames, responses)
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
		return true, err
	}
	slog.Info("v2 answered native Venus peer-prep request with complete logical sequence",
		"session_id", s.id,
		"primary_session_id", primary.id,
		"world_session_id", world.id,
		"decision", decision,
		"response_count", len(responses),
	)
	return true, nil
}

func (s *Session) takeVenusMissionPeerPrepAfterHead() *venusMissionPeerPrepBurst {
	s.mu.Lock()
	defer s.mu.Unlock()
	peerPrep := s.venusMissionPeerPrep
	if peerPrep == nil {
		return nil
	}
	peerPrep.mu.Lock()
	defer peerPrep.mu.Unlock()
	if peerPrep.primaryBatchSent || peerPrep.worldBatchSent {
		// Native per-socket dispatch owns completion once either direct batch has
		// started. A later Director response must not duplicate the remaining rows.
		return nil
	}
	if !peerPrep.primaryHeadSent {
		return nil
	}
	s.venusMissionPeerPrep = nil
	return peerPrep
}

func (s *Session) sendVenusMissionPeerPrepCompletion(ctx context.Context) (bool, error) {
	peerPrep := s.takeVenusMissionPeerPrepAfterHead()
	if peerPrep == nil || peerPrep.primary != s || peerPrep.world == nil {
		return false, nil
	}
	primary := peerPrep.primary
	world := peerPrep.world
	primaryReq := peerPrep.primaryReq
	primaryResponses := peerPrep.primaryResponses
	worldReq := peerPrep.worldReq
	worldResponses := peerPrep.worldResponses
	// The first primary membership row is sent in direct response to the
	// client's native 13-byte peer-prep request. This completion publishes only
	// the captured tail and asymmetric world state. Hardware follows the head
	// with a subtype-1 reservation, while local RPCS3 can have a subtype-2 peer
	// setup in flight concurrently with the request. takeVenusMissionPeerPrepAfterHead
	// keeps an earlier subtype-2 response from consuming the prepared burst.
	// Retail sends the remaining primary rows 148 ms after its subtype-1
	// response, followed by the asymmetric world rows about 11 ms later.
	if err := waitContext(ctx, 148*time.Millisecond); err != nil {
		return true, err
	}
	primary.traceSelectedAccountResolution(primaryReq, peerPrep.triggerOrdinal, peerPrep.triggerContext, "cross_activity_primary_peer_prep_completion", []string{SAFixtureVenusMissionPeerPrep}, primaryResponses[1:])
	if err := primary.sendSelectedAccountResponsesAndWait(ctx, primaryResponses[1:]); err != nil {
		return true, err
	}
	if err := waitContext(ctx, 11*time.Millisecond); err != nil {
		return true, err
	}
	world.traceSelectedAccountResolution(worldReq, peerPrep.triggerOrdinal, peerPrep.triggerContext, "cross_activity_world_state", []string{SAFixtureVenusWorldKind06_34}, worldResponses)
	if err := world.sendSelectedAccountResponsesAndWait(ctx, worldResponses); err != nil {
		return true, err
	}
	slog.Info("v2 released asymmetric Venus primary peer-prep and world state",
		"session_id", world.id,
		"primary_session_id", primary.id,
		"world_token", hex.EncodeToString(peerPrep.worldToken[:]),
		"live_peer_record", peerPrep.livePeerRecord,
	)
	return true, nil
}

func (s *Session) markVenusPostPeerAuthPending() {
	s.mu.Lock()
	s.venusPostPeerAuthPending = true
	s.mu.Unlock()
}

func (s *Session) consumeVenusPostPeerAuth(req SelectedAccountRequest) ([]string, bool) {
	if req.Kind != SAClientAuthoritativeDataUpdate || s.isWorldMissionHostActivity() {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.venusPostPeerAuthPending {
		return nil, false
	}
	// The 2026-07-28 Venus capture emits a 22-byte authority update here.
	// Local RPCS3 emits a one-byte-longer sibling while peer state is live.
	// A later hardware Venus mission capture shows that both simultaneous
	// 23-byte forms receive distinct state waves: a large primary wave and a
	// compact world wave. Keep the latch armed after either 23-byte form so a
	// following 22-byte commit can still receive the original per-role Venus
	// response.
	if len(req.Body) == 23 {
		if s.worldMissionSecondaryActivity {
			return []string{SAFixtureVenusEyeWorldAuthority23}, true
		}
		return []string{SAFixtureVenusEyePrimaryAuthority23}, true
	}
	if len(req.Body) != 22 {
		return nil, false
	}
	s.venusPostPeerAuthPending = false
	if s.worldMissionSecondaryActivity {
		return []string{SAFixtureVenusWorldPostPeerAuth}, true
	}
	return []string{SAFixtureVenusMissionPostPeerAuth}, true
}

func waitContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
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
	return s.sendResourceFixtures(ctx,
		ResourceFixtureTowerSoloActivityPrepOne,
		ResourceFixtureTowerSoloActivityPrepTwo,
		ResourceFixtureTowerSoloActivityPrepThree,
		ResourceFixtureTowerSoloActivityPrepFour,
	)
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

func (s *Session) noteWorldMissionActivityPhase() {
	if s.role != "activity" || !s.worldMissionSelectionActive() || s.server == nil || s.server.Registry == nil {
		return
	}
	host := s.server.Registry.hasWorldMissionHandoff()
	secondary := !host && s.server.Registry.hasOtherActiveSession("activity", s.id)
	s.mu.Lock()
	s.worldMissionSecondaryActivity = secondary
	s.worldMissionHostActivity = host
	s.mu.Unlock()
}

func (s *Session) ensureDistinctWorldServiceToken() {
	if s == nil || (!s.isWorldMissionSecondaryActivity() && !s.isWorldMissionHostActivity()) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Retail gives each activity TCP session a distinct service token. The
	// old server copied the account fixture token into every session, which
	// collapsed the first activity session and the later world session onto
	// one client-side identity. Preserve the token family and allocate a
	// deterministic distinct suffix for the secondary socket.
	delta := uint32(1)
	if split := strings.LastIndexByte(s.id, '-'); split >= 0 && split+1 < len(s.id) {
		if ordinal, err := strconv.ParseUint(s.id[split+1:], 10, 32); err == nil && ordinal != 0 {
			delta = uint32(ordinal)
		}
	}
	suffix := binary.BigEndian.Uint32(s.serviceToken[4:8])
	binary.BigEndian.PutUint32(s.serviceToken[4:8], suffix+delta)
}

func (s *Session) isWorldMissionSecondaryActivity() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.worldMissionSecondaryActivity
}

func (s *Session) isWorldMissionHostActivity() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.worldMissionHostActivity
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

func (s *Session) noteSelectedAccountClientPeerRecord(payload []byte) {
	record, ok := selectedAccountPeerRecord(payload)
	if !ok {
		return
	}
	s.mu.Lock()
	s.selectedAccountClientPeerRecord = record
	s.mu.Unlock()
	if s.isWorldMissionSecondaryActivity() && s.server != nil && s.server.Registry != nil {
		s.server.Registry.noteWorldMissionClientPeerRecord(record)
	}
}

func (s *Session) selectedAccountClientPeerRecordSnapshot() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]byte(nil), s.selectedAccountClientPeerRecord...)
}

func (s *Session) rewriteSelectedAccountResponsesWithClientPeerRecord(responses []SelectedAccountResponse) []SelectedAccountResponse {
	liveRecord := s.selectedAccountClientPeerRecordSnapshot()
	if len(liveRecord) != selectedAccountPeerRecordLen && s.isWorldMissionHostActivity() && s.server != nil && s.server.Registry != nil {
		// The mission-host socket opens after the world socket has advertised
		// the live client's transport identity. Retail repeats that same peer
		// record in host setup and membership rows; do not leave the captured
		// hardware console's endpoints and security material in those rows.
		liveRecord = s.server.Registry.worldMissionClientPeerRecordSnapshot()
	}
	if len(liveRecord) != selectedAccountPeerRecordLen || len(responses) == 0 {
		return responses
	}
	out := make([]SelectedAccountResponse, 0, len(responses))
	for _, response := range responses {
		rewritten, _ := rewriteSelectedAccountResponsePeerRecords(response, liveRecord)
		out = append(out, rewritten)
	}
	return out
}

func (s *Session) noteSelectedAccountMissionHostAuthority(req SelectedAccountRequest) {
	payload := req.Marshal()
	s.mu.Lock()
	defer s.mu.Unlock()
	switch len(req.Body) {
	case 10:
		s.selectedAccountHostAuthority10 = payload
	case 13:
		s.selectedAccountHostAuthority13 = payload
	}
}

func (s *Session) selectedAccountMissionHostAuthoritySnapshot(bodyLen int) (SelectedAccountRequest, bool) {
	s.mu.Lock()
	var payload []byte
	switch bodyLen {
	case 10:
		payload = append([]byte(nil), s.selectedAccountHostAuthority10...)
	case 13:
		payload = append([]byte(nil), s.selectedAccountHostAuthority13...)
	}
	s.mu.Unlock()
	if len(payload) == 0 {
		return SelectedAccountRequest{}, false
	}
	req, err := ParseSelectedAccountRequest(payload)
	return req, err == nil
}

func (s *Session) rewriteSelectedAccountMissionHostRequestMirrors(fixtureNames []string, responses []SelectedAccountResponse) []SelectedAccountResponse {
	if len(fixtureNames) != 1 {
		return responses
	}
	switch fixtureNames[0] {
	case SAFixtureTowerMissionHostLocalState:
		if req, ok := s.selectedAccountMissionHostAuthoritySnapshot(10); ok {
			responses, _ = rewriteSelectedAccountMissionHostStateAuthority10Mirror(responses, req)
		}
	case SAFixtureTowerMissionHostLocalAuth:
		if req, ok := s.selectedAccountMissionHostAuthoritySnapshot(10); ok {
			responses, _ = rewriteSelectedAccountMissionHostAuthority10Mirror(responses, req)
		}
	case SAFixtureTowerMissionHostLocalHB:
		if req, ok := s.selectedAccountMissionHostAuthoritySnapshot(13); ok {
			responses, _ = rewriteSelectedAccountMissionHostAuthority13Mirror(responses, req)
		}
	}
	return responses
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
		if name == SAFixtureVenusMissionWorldHandoff && s.server != nil && s.server.Registry != nil {
			s.server.Registry.noteWorldMissionHandoff()
		}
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
	peerPrepCompletionCandidate := false
	switch req.Subtype {
	case DirectorActivitySubtypePeerReservation:
		if s.server != nil && s.server.VenusPeerReservationSequenceReady && s.worldMissionSelectionActive() && s.hasDirectorPeerSetup() {
			if peerPayload, ok := s.venusPeerReservationStatus(req); ok {
				payload = peerPayload
				peerPrepCompletionCandidate = true
			}
		}
		if len(payload) == 0 {
			payload = BuildNoPeerDirectorStatus(req)
		}
	case DirectorActivitySubtypePeerSetup:
		handle := s.directorPeerSetupStatusHandle(req)
		s.noteDirectorPeerSetup(req, handle)
		payload = BuildHandleDirectorStatus(req, handle)
		// The local client can issue its final peer-setup request in the same
		// scheduler tick as the native 13-byte selected-account peer-prep
		// request. Hardware instead sends a subtype-1 reservation immediately
		// after accepting the first membership row. Treat a post-head subtype-2
		// response as the equivalent local completion barrier; the activity-side
		// latch below makes earlier setup requests harmless.
		if s.server != nil && s.server.VenusPeerReservationSequenceReady && s.worldMissionSelectionActive() {
			peerPrepCompletionCandidate = true
		}
	case DirectorActivitySubtypeLaunchGate:
		payload = BuildLaunchGateDirectorStatus(req)
	case DirectorActivitySubtypeDirectorSelection:
		fixtureName := DirectorFixtureTowerSoloSubtype4
		launchSelection := len(req.SelectionRaw) > 0
		worldMission := launchSelection && !bytes.Equal(req.SelectionRaw, towerDirectorSelectionRaw)
		s.markDirectorSelection(worldMission, launchSelection)
		if worldMission {
			fixtureName = DirectorFixtureWorldMissionSubtype4
		}
		if fixture, ok, err := LoadDirectorActivityStatusFixture(fixtureName); err != nil {
			slog.Warn("v2 director/activity fixture load failed",
				"session_id", s.id,
				"fixture", fixtureName,
				"selection", hex.EncodeToString(req.SelectionRaw),
				"err", err,
			)
		} else if ok {
			if rewritten, rewrittenOK := RewriteDirectorActivityStatusToken(fixture.Payload, req.TokenRaw); rewrittenOK {
				payload = rewritten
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
	if err := s.sendEncrypted(ctx, MsgDirectorActivityResp, plain.Context, payload); err != nil {
		return err
	}
	if peerPrepCompletionCandidate {
		for _, activity := range s.server.Registry.sessionsForRole("activity") {
			if activity.isWorldMissionSecondaryActivity() || activity.isWorldMissionHostActivity() {
				continue
			}
			handled, err := activity.sendVenusMissionPeerPrepCompletion(ctx)
			if err != nil {
				return err
			}
			if handled {
				break
			}
		}
	}
	return nil
}

func (s *Session) directorPeerSetupStatusHandle(req DirectorActivityRequest) uint64 {
	if req.PeerSetupHandlePresent {
		return req.PeerSetupHandle
	}
	if s.server != nil && s.server.Registry != nil {
		return s.server.Registry.allocateDirectorPeerHandle()
	}
	return directorPeerHandleSeed
}

func (s *Session) noteDirectorPeerSetup(req DirectorActivityRequest, handle uint64) {
	s.mu.Lock()
	s.directorPeerSetupSeen = true
	s.directorPeerHandle = handle
	if req.PeerName != "" {
		s.directorPeerName = req.PeerName
	}
	s.mu.Unlock()
}

func (s *Session) hasDirectorPeerSetup() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.directorPeerSetupSeen
}

func (s *Session) directorPeerNameSnapshot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.directorPeerName
}

// venusPeerReservationStatus answers a real client subtype-1 reservation
// request with the retail Venus peer record, projected onto the local world
// UDP listener. It is deliberately never emitted as a server push or as a
// substitute for subtype 2: both experiments caused invalid session behavior.
func (s *Session) venusPeerReservationStatus(req DirectorActivityRequest) ([]byte, bool) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureVenusPeerReservationStatus)
	if err != nil {
		slog.Warn("v2 Venus director peer-reservation fixture load failed",
			"session_id", s.id,
			"fixture", DirectorFixtureVenusPeerReservationStatus,
			"err", err,
		)
		return nil, false
	}
	if !ok {
		return nil, false
	}
	payload, ok := RewriteDirectorActivityStatusToken(fixture.Payload, req.TokenRaw)
	if !ok {
		return nil, false
	}
	endpointText := "127.0.0.1:3074"
	if s.server != nil && strings.TrimSpace(s.server.WorldEndpoint) != "" {
		endpointText = strings.TrimSpace(s.server.WorldEndpoint)
	}
	endpoint, err := SockAddrForEndpoint(endpointText)
	if err != nil {
		slog.Warn("v2 Venus director peer-reservation endpoint parse failed",
			"session_id", s.id,
			"endpoint", endpointText,
			"err", err,
		)
		return nil, false
	}
	// The reservation status describes the remote activity host, not this
	// client's own transport from the subtype-2 request. Preserve the captured
	// host session/key/name and rewrite only its routable endpoints.
	payload, records := RewriteDirectorActivityStatusPeerEndpoints(payload, endpoint)
	if records != 1 {
		slog.Warn("v2 Venus director peer-reservation record rewrite failed",
			"session_id", s.id,
			"records", records,
		)
		return nil, false
	}
	slog.Info("v2 projected Venus Director peer reservation",
		"session_id", s.id,
		"endpoint", endpointText,
	)
	return payload, true
}

var towerDirectorSelectionRaw = []byte{
	0x08, 0xfb, 0xf5, 0xa0, 0xf9, 0x0d,
	0x10, 0xc8, 0xcb, 0x80, 0xf6, 0x05,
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
	if s.server != nil && s.server.Store != nil {
		seq, err := s.server.Store.NextResourceSequence(ctx, s.id, 4, fmt.Sprintf("%016x", defaultAccountParentKey), s.peekResourceSequence())
		if err == nil {
			s.mu.Lock()
			s.nextResourceSequence = seq + 1
			s.mu.Unlock()
			return seq
		}
		slog.Warn("v2 bap resource sequence persistence failed", "session_id", s.id, "err", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	seq := s.nextResourceSequence
	s.nextResourceSequence++
	return seq
}

func (s *Session) observeOutboundResourcePayload(ctx context.Context, payload []byte) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		slog.Warn("v2 bap outbound resource sequence observation failed", "session_id", s.id, "err", err)
		return
	}
	for _, parent := range list.Parents {
		if parent.Type != 4 || parent.Key != defaultAccountParentKey {
			continue
		}
		s.reserveResourceSequenceAfter(parent.Sequence)
	}
}

func (s *Session) reserveResourceSequenceAfter(sequence uint32) {
	if sequence == math.MaxUint32 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nextResourceSequence <= sequence {
		s.nextResourceSequence = sequence + 1
	}
}

func (s *Session) nextResourceSeqForParent(ctx context.Context, parentType uint32, parentKey uint64, seed uint32) uint32 {
	if seed == 0 {
		seed = 1
	}
	if s.server != nil && s.server.Store != nil {
		seq, err := s.server.Store.NextResourceSequence(ctx, s.id, parentType, fmt.Sprintf("%016x", parentKey), seed)
		if err == nil {
			return seq
		}
		slog.Warn("v2 bap typed resource sequence persistence failed",
			"session_id", s.id,
			"parent_type", parentType,
			"parent_key", fmt.Sprintf("0x%016x", parentKey),
			"err", err)
	}
	return seed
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

func (s *Session) reserveAppContextAfter(context uint32) {
	if context == math.MaxUint32 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nextAppSequence <= context {
		s.nextAppSequence = context + 1
	}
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

func (s *Session) pushConstructedCharacterInventory(ctx context.Context, characterID string) error {
	if strings.TrimSpace(characterID) == "" {
		var err error
		characterID, err = s.selectedCharacterID(ctx)
		if err != nil {
			return err
		}
	}
	sequence := s.nextResourceSeq(ctx)
	payload, err := ProjectCharacterInventoryWithOptions(ctx, s.server.Store, characterID, sequence, ProjectionOptions{
		UseFixture: false,
	})
	if err != nil {
		return err
	}
	list, parseErr := ParseResourceListPayload(payload)
	sum := sha256.Sum256(payload)
	sendContext := s.nextAppSeq(ctx)
	if parseErr != nil {
		slog.Warn("v2 bap constructed inventory payload parse failed",
			"session_id", s.id,
			"character_id", characterID,
			"bap_id", "0x7b",
			"context", sendContext,
			"payload_len", len(payload),
			"payload_sha256", hex.EncodeToString(sum[:]),
			"err", parseErr)
	} else {
		slog.Info("v2 bap sending constructed inventory resource",
			"session_id", s.id,
			"character_id", characterID,
			"bap_id", "0x7b",
			"context", sendContext,
			"parent_count", list.ParentCount(),
			"child_count", list.ChildCount(),
			"payload_len", len(payload),
			"payload_sha256", hex.EncodeToString(sum[:]),
			"children", resourceChildLogSummaries(list))
	}
	return s.sendEncrypted(ctx, MsgResourceList, sendContext, payload)
}

func (s *Session) sendContainerClaimForGeneratedRequest(ctx context.Context, plain Plaintext, req VaultTransferRequest) error {
	parentKeyHex := fmt.Sprintf("%016x", defaultAccountParentKey)
	if s.server != nil && s.server.Store != nil {
		if account, _, err := s.server.Store.SelectedAccount(ctx); err == nil && strings.TrimSpace(account.ParentKeyHex) != "" {
			parentKeyHex = account.ParentKeyHex
		}
	}
	sequence := s.nextResourceSeq(ctx)
	payload, list, err := BuildContainerClaimBundle(ContainerClaimBundleInput{
		ParentKeyHex: parentKeyHex,
		Sequence:     sequence,
		Marker:       ContainerClaimSterling0195,
	})
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	resourceContext := s.nextAppSeq(ctx)
	slog.Info("v2 bap sending generated container claim bundle",
		"session_id", s.id,
		"generated_context", plain.Context,
		"operation", fmt.Sprintf("0x%04x", req.Operation),
		"tail", fmt.Sprintf("0x%x", req.Tail),
		"bap_id", "0x7b",
		"context", resourceContext,
		"sequence", sequence,
		"parent_count", list.ParentCount(),
		"child_count", list.ChildCount(),
		"payload_len", len(payload),
		"payload_sha256", hex.EncodeToString(sum[:]),
		"children", resourceChildLogSummaries(list))
	completion := NewGeneratedStatus(GeneratedTokenVaultTransfer, sequence<<4).Marshal()
	return s.enqueueBatch(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, resourceContext, payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, completion),
	})
}

func (s *Session) sendItemReceivedForGeneratedPackageUse(ctx context.Context, plain Plaintext) error {
	if s.server == nil || s.server.Store == nil {
		return s.sendGeneratedCompletion(ctx, GeneratedTokenUseRewardPackage, 1, plain.Context)
	}
	account, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	runtimeKeyHex, err := s.server.Store.NextItemRuntimeKey(ctx)
	if err != nil {
		return err
	}
	const rawKind = 0x954b
	meta0 := itemReceivedSterling954BMeta0
	meta1 := itemReceivedSterling954BMeta1
	item, err := s.server.Store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  runtimeKeyHex,
		RawBAPKind:     rawKind,
		Name:           "debug-generated-sterling-0x954b",
		Bucket:         "materials",
		Container:      "backpack",
		StackCount:     1,
		SelectedRef: &db.SelectedItemReferenceInput{
			CharacterID:   character.ID,
			RuntimeKeyHex: runtimeKeyHex,
			RawBAPKind:    rawKind,
			Slot:          itemReceivedSterling954BSelectedSlot,
			SelectedCount: itemReceivedSterling954BSelectedCount,
			Meta0:         &meta0,
			Meta1:         &meta1,
			Source:        ItemReceivedSterling954B,
		},
	})
	if err != nil {
		return err
	}
	sequence := s.nextResourceSeq(ctx)
	payload, list, err := BuildItemReceivedBundle(ItemReceivedBundleInput{
		ParentKeyHex:  account.ParentKeyHex,
		Sequence:      sequence,
		RuntimeKeyHex: item.RuntimeKeyHex,
		RawBAPKind:    rawKind,
		Marker:        ItemReceivedSterling954B,
	})
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	resourceContext := s.nextAppSeq(ctx)
	slog.Info("v2 bap sending generated package-use item received bundle",
		"session_id", s.id,
		"generated_context", plain.Context,
		"bap_id", "0x7b",
		"context", resourceContext,
		"sequence", sequence,
		"runtime_key", item.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", rawKind),
		"parent_count", list.ParentCount(),
		"child_count", list.ChildCount(),
		"payload_len", len(payload),
		"payload_sha256", hex.EncodeToString(sum[:]),
		"children", resourceChildLogSummaries(list))
	completion := NewGeneratedStatus(GeneratedTokenUseRewardPackage, 0).Marshal()
	return s.enqueueBatch(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, resourceContext, payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, completion),
	})
}

func (s *Session) sendQuestProgressionForGeneratedRequest(ctx context.Context, plain Plaintext, marker string) error {
	if s.server == nil || s.server.Store == nil {
		return s.sendGeneratedCompletion(ctx, GeneratedTokenQuestProgression, 1, plain.Context)
	}
	_, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	p0Sequence := s.nextResourceSeqForParent(ctx, 0, defaultAccountParentKey, 0x3)
	p4Sequence := s.nextResourceSeq(ctx)
	p0Payload, p0List, err := BuildQuestProgressionCharacterStateBundle(marker, p0Sequence)
	if err != nil {
		return err
	}
	p4Payload, p4List, err := BuildQuestProgressionBundle(marker, p4Sequence)
	if err != nil {
		return err
	}
	updated, err := s.server.Store.UpdateCharacterProgression(ctx, character.ID, questProgressionInitial975BTo98B4Patch(p4Sequence))
	if err != nil {
		return err
	}
	p0Context := s.nextAppSeq(ctx)
	p4Context := s.nextAppSeq(ctx)
	p0Sum := sha256.Sum256(p0Payload)
	p4Sum := sha256.Sum256(p4Payload)
	completion := NewGeneratedStatus(GeneratedTokenQuestProgression, p4Sequence<<4).Marshal()
	slog.Info("v2 bap sending generated quest progression bundle",
		"session_id", s.id,
		"character_id", updated.ID,
		"generated_context", plain.Context,
		"marker", normalizeQuestProgressionMarker(marker),
		"p0_context", p0Context,
		"p0_sequence", p0Sequence,
		"p0_child_count", p0List.ChildCount(),
		"p0_payload_len", len(p0Payload),
		"p0_payload_sha256", hex.EncodeToString(p0Sum[:]),
		"p4_context", p4Context,
		"p4_sequence", p4Sequence,
		"p4_child_count", p4List.ChildCount(),
		"p4_payload_len", len(p4Payload),
		"p4_payload_sha256", hex.EncodeToString(p4Sum[:]))
	return s.enqueueBatch(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, p0Context, p0Payload),
		outboundEncryptedMessage(MsgResourceList, p4Context, p4Payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, completion),
	})
}

func (s *Session) sendRahoolDecryptionForGeneratedRequest(ctx context.Context, plain Plaintext, marker string) error {
	if s.server == nil || s.server.Store == nil {
		return s.sendGeneratedCompletion(ctx, GeneratedTokenRahoolDecryption, 1, plain.Context)
	}
	account, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	sequence := s.nextResourceSeq(ctx)
	removed, err := s.server.Store.DeleteItemByRuntimeKey(ctx, "60000019d5b19ad0")
	if err != nil {
		return err
	}
	item, err := s.server.Store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  "60000019d5b179f9",
		RawBAPKind:     0x8149,
		Name:           "Rahool decrypted item 0x8149",
		Bucket:         "decoded",
		Container:      "backpack",
		StackCount:     1,
	})
	if err != nil {
		return err
	}
	updated, err := s.server.Store.UpdateCharacterProgression(ctx, character.ID, rahoolDecryptionEngramTo8149Patch(sequence))
	if err != nil {
		return err
	}
	payload, list, err := BuildRahoolDecryptionBundle(marker, sequence)
	if err != nil {
		return err
	}
	resourceContext := s.nextAppSeq(ctx)
	sum := sha256.Sum256(payload)
	completion := NewGeneratedStatus(GeneratedTokenRahoolDecryption, sequence<<4).Marshal()
	slog.Info("v2 bap sending generated Rahool decryption bundle",
		"session_id", s.id,
		"character_id", updated.ID,
		"generated_context", plain.Context,
		"marker", normalizeRahoolDecryptionMarker(marker),
		"engram_removed", removed,
		"decoded_runtime_key", item.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", item.RawBAPKind),
		"context", resourceContext,
		"sequence", sequence,
		"child_count", list.ChildCount(),
		"payload_len", len(payload),
		"payload_sha256", hex.EncodeToString(sum[:]))
	return s.enqueueBatch(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, resourceContext, payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, completion),
	})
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
		default:
			return fmt.Errorf("unknown template event %q", req.Name)
		}
	case "inventory_resource_constructed":
		var req struct {
			CharacterID string `json:"character_id"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		return s.pushConstructedCharacterInventory(ctx, req.CharacterID)
	case "item_received_bundle":
		var req struct {
			ParentKeyHex           string `json:"parent_key_hex"`
			RuntimeKeyHex          string `json:"runtime_key_hex"`
			RawBAPKind             uint16 `json:"raw_bap_kind"`
			Marker                 string `json:"marker"`
			Sequence               uint32 `json:"sequence"`
			SelectedReferenceMode  string `json:"selected_reference_mode"`
			SelectedReferenceCount uint32 `json:"selected_reference_count"`
			SelectedSlot           *int   `json:"selected_slot"`
			GeneratedCompletion    bool   `json:"generated_completion"`
			GeneratedContext       uint32 `json:"generated_context"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		return s.pushItemReceivedBundle(ctx, req)
	case "quest_progression_bundle":
		var req struct {
			Marker              string `json:"marker"`
			Sequence            uint32 `json:"sequence"`
			SkipCompanionState  bool   `json:"skip_companion_state"`
			GeneratedCompletion bool   `json:"generated_completion"`
			GeneratedContext    uint32 `json:"generated_context"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		return s.pushQuestProgressionBundle(ctx, req)
	case "quest_update_bundle":
		var req struct {
			ParentKeyHex             string `json:"parent_key_hex"`
			Sequence                 uint32 `json:"sequence"`
			OldRuntimeKeyHex         string `json:"old_runtime_key_hex"`
			RuntimeKeyHex            string `json:"runtime_key_hex"`
			RawBAPKind               uint16 `json:"raw_bap_kind"`
			TailSelector             uint16 `json:"tail_selector"`
			SelectedReferenceCount   uint32 `json:"selected_reference_count"`
			SelectedSlot             int    `json:"selected_slot"`
			Meta0                    *int32 `json:"meta0"`
			Meta1                    *int32 `json:"meta1"`
			Meta2                    *int32 `json:"meta2"`
			IncludeSelectedReference bool   `json:"include_selected_reference"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		return s.pushQuestUpdateBundle(ctx, req)
	case "rahool_decryption_bundle":
		var req struct {
			Marker   string `json:"marker"`
			Sequence uint32 `json:"sequence"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		return s.pushRahoolDecryptionBundle(ctx, req.Marker, req.Sequence)
	case "grant_item", "equip_item", "move_item":
		return s.pushCharacterInventory(ctx)
	default:
		return nil
	}
}

func (s *Session) pushQuestProgressionBundle(ctx context.Context, req struct {
	Marker              string `json:"marker"`
	Sequence            uint32 `json:"sequence"`
	SkipCompanionState  bool   `json:"skip_companion_state"`
	GeneratedCompletion bool   `json:"generated_completion"`
	GeneratedContext    uint32 `json:"generated_context"`
}) error {
	if req.Sequence == 0 {
		req.Sequence = s.nextResourceSeq(ctx)
	}
	payload, list, err := BuildQuestProgressionBundle(req.Marker, req.Sequence)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	messages := []outboundMessage{}
	p0Context := uint32(0)
	p0Sequence := uint32(0)
	p0ChildCount := 0
	p0PayloadLen := 0
	p0PayloadSHA := ""
	if !req.SkipCompanionState {
		p0Sequence = s.nextResourceSeqForParent(ctx, 0, defaultAccountParentKey, 0x3)
		p0Payload, p0List, err := BuildQuestProgressionCharacterStateBundle(req.Marker, p0Sequence)
		if err != nil {
			return err
		}
		p0Sum := sha256.Sum256(p0Payload)
		p0Context = s.nextAppSeq(ctx)
		p0ChildCount = p0List.ChildCount()
		p0PayloadLen = len(p0Payload)
		p0PayloadSHA = hex.EncodeToString(p0Sum[:])
		messages = append(messages, outboundEncryptedMessage(MsgResourceList, p0Context, p0Payload))
	}
	sendContext := s.nextAppSeq(ctx)
	slog.Info("v2 bap sending quest progression bundle sequence",
		"session_id", s.id,
		"marker", normalizeQuestProgressionMarker(req.Marker),
		"skip_companion_state", req.SkipCompanionState,
		"p0_context", p0Context,
		"p0_sequence", p0Sequence,
		"p0_parent_count", func() int {
			if req.SkipCompanionState {
				return 0
			}
			return 1
		}(),
		"p0_child_count", p0ChildCount,
		"p0_payload_len", p0PayloadLen,
		"p0_payload_sha256", p0PayloadSHA,
		"p4_context", sendContext,
		"p4_sequence", req.Sequence,
		"parent_count", list.ParentCount(),
		"child_count", list.ChildCount(),
		"payload_len", len(payload),
		"payload_sha256", hex.EncodeToString(sum[:]),
		"children", resourceChildLogSummaries(list))
	messages = append(messages, outboundEncryptedMessage(MsgResourceList, sendContext, payload))
	if req.GeneratedCompletion {
		generatedContext := req.GeneratedContext
		if generatedContext == 0 {
			generatedContext = s.nextAppSeq(ctx)
		}
		completionSequence := req.Sequence << 4
		completion := NewGeneratedStatus(GeneratedTokenQuestProgression, completionSequence).Marshal()
		completionSum := sha256.Sum256(completion)
		slog.Info("v2 bap sending quest progression generated completion",
			"session_id", s.id,
			"generated_context", generatedContext,
			"bap_id", "0x0b",
			"token", "0x0388",
			"sequence_ref", fmt.Sprintf("0x%x", completionSequence),
			"payload_len", len(completion),
			"payload_sha256", hex.EncodeToString(completionSum[:]))
		messages = append(messages, outboundEncryptedMessage(MsgGeneratedResponse, generatedContext, completion))
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) pushQuestUpdateBundle(ctx context.Context, req struct {
	ParentKeyHex             string `json:"parent_key_hex"`
	Sequence                 uint32 `json:"sequence"`
	OldRuntimeKeyHex         string `json:"old_runtime_key_hex"`
	RuntimeKeyHex            string `json:"runtime_key_hex"`
	RawBAPKind               uint16 `json:"raw_bap_kind"`
	TailSelector             uint16 `json:"tail_selector"`
	SelectedReferenceCount   uint32 `json:"selected_reference_count"`
	SelectedSlot             int    `json:"selected_slot"`
	Meta0                    *int32 `json:"meta0"`
	Meta1                    *int32 `json:"meta1"`
	Meta2                    *int32 `json:"meta2"`
	IncludeSelectedReference bool   `json:"include_selected_reference"`
}) error {
	if req.Sequence == 0 {
		req.Sequence = s.nextResourceSeq(ctx)
	}
	payload, list, err := BuildQuestUpdateBundle(QuestUpdateBundleInput{
		ParentKeyHex:             req.ParentKeyHex,
		Sequence:                 req.Sequence,
		OldRuntimeKeyHex:         req.OldRuntimeKeyHex,
		RuntimeKeyHex:            req.RuntimeKeyHex,
		RawBAPKind:               req.RawBAPKind,
		TailSelector:             req.TailSelector,
		SelectedReferenceCount:   req.SelectedReferenceCount,
		SelectedSlot:             req.SelectedSlot,
		SelectedMeta:             [3]*int32{req.Meta0, req.Meta1, req.Meta2},
		IncludeSelectedReference: req.IncludeSelectedReference,
	})
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	sendContext := s.nextAppSeq(ctx)
	slog.Info("v2 bap sending quest update bundle",
		"session_id", s.id,
		"old_runtime_key", req.OldRuntimeKeyHex,
		"runtime_key", req.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", req.RawBAPKind),
		"tail_selector", fmt.Sprintf("0x%04x", req.TailSelector),
		"selected_slot", req.SelectedSlot,
		"selected_reference_count", req.SelectedReferenceCount,
		"bap_id", "0x7b",
		"context", sendContext,
		"sequence", req.Sequence,
		"parent_count", list.ParentCount(),
		"child_count", list.ChildCount(),
		"payload_len", len(payload),
		"payload_sha256", hex.EncodeToString(sum[:]),
		"children", resourceChildLogSummaries(list))
	return s.enqueueBatch(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, sendContext, payload)})
}

func (s *Session) pushItemReceivedBundle(ctx context.Context, req struct {
	ParentKeyHex           string `json:"parent_key_hex"`
	RuntimeKeyHex          string `json:"runtime_key_hex"`
	RawBAPKind             uint16 `json:"raw_bap_kind"`
	Marker                 string `json:"marker"`
	Sequence               uint32 `json:"sequence"`
	SelectedReferenceMode  string `json:"selected_reference_mode"`
	SelectedReferenceCount uint32 `json:"selected_reference_count"`
	SelectedSlot           *int   `json:"selected_slot"`
	GeneratedCompletion    bool   `json:"generated_completion"`
	GeneratedContext       uint32 `json:"generated_context"`
}) error {
	if req.Sequence == 0 {
		req.Sequence = s.nextResourceSeq(ctx)
	}
	payload, list, err := BuildItemReceivedBundle(ItemReceivedBundleInput{
		ParentKeyHex:           req.ParentKeyHex,
		Sequence:               req.Sequence,
		RuntimeKeyHex:          req.RuntimeKeyHex,
		RawBAPKind:             req.RawBAPKind,
		Marker:                 req.Marker,
		SelectedReferenceMode:  req.SelectedReferenceMode,
		SelectedReferenceCount: req.SelectedReferenceCount,
		SelectedReferenceSlot:  req.SelectedSlot,
	})
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	sendContext := s.nextAppSeq(ctx)
	slog.Info("v2 bap sending item received bundle",
		"session_id", s.id,
		"marker", normalizeItemReceivedMarker(req.Marker),
		"selected_reference_mode", normalizeItemReceivedSelectedReferenceMode(req.SelectedReferenceMode),
		"runtime_key", req.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", req.RawBAPKind),
		"bap_id", "0x7b",
		"context", sendContext,
		"sequence", req.Sequence,
		"parent_count", list.ParentCount(),
		"child_count", list.ChildCount(),
		"payload_len", len(payload),
		"payload_sha256", hex.EncodeToString(sum[:]),
		"children", resourceChildLogSummaries(list))
	messages := []outboundMessage{outboundEncryptedMessage(MsgResourceList, sendContext, payload)}
	if req.GeneratedCompletion {
		generatedContext := req.GeneratedContext
		if generatedContext == 0 {
			generatedContext = s.nextAppSeq(ctx)
		}
		completion := NewGeneratedStatus(GeneratedTokenUseRewardPackage, 0).Marshal()
		completionSum := sha256.Sum256(completion)
		slog.Info("v2 bap sending item received generated completion",
			"session_id", s.id,
			"generated_context", generatedContext,
			"bap_id", "0x0b",
			"token", "0x0192",
			"payload_len", len(completion),
			"payload_sha256", hex.EncodeToString(completionSum[:]))
		messages = append(messages, outboundEncryptedMessage(MsgGeneratedResponse, generatedContext, completion))
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) pushRahoolDecryptionBundle(ctx context.Context, marker string, sequence uint32) error {
	if sequence == 0 {
		sequence = s.nextResourceSeq(ctx)
	}
	payload, list, err := BuildRahoolDecryptionBundle(marker, sequence)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	sendContext := s.nextAppSeq(ctx)
	slog.Info("v2 bap sending Rahool decryption bundle",
		"session_id", s.id,
		"marker", normalizeRahoolDecryptionMarker(marker),
		"bap_id", "0x7b",
		"context", sendContext,
		"sequence", sequence,
		"parent_count", list.ParentCount(),
		"child_count", list.ChildCount(),
		"payload_len", len(payload),
		"payload_sha256", hex.EncodeToString(sum[:]),
		"children", resourceChildLogSummaries(list))
	return s.sendEncrypted(ctx, MsgResourceList, sendContext, payload)
}

func resourceChildLogSummaries(list ResourceList) []string {
	var out []string
	for parentIndex, parent := range list.Parents {
		for childIndex, child := range parent.Children {
			out = append(out, fmt.Sprintf("p%d.c%d token=0x%08x key=0x%016x len=%d", parentIndex, childIndex, child.Token, child.Key, len(child.Body)))
		}
	}
	return out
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
