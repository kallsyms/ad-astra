package bap

import (
	"bytes"
	"context"
	"crypto/rand"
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
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/changelog"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

const (
	ActivityLaunchOverrideMarsExclusion                      = "mars-exclusion"
	ActivityLaunchOverrideCosmodromePatrol                   = "cosmodrome-patrol"
	ActivityLaunchOverrideCosmodromePatrolVenusCarrier       = "cosmodrome-patrol-venus-carrier"
	ActivityAuthorityOverrideDreadnaughtTouchdown            = "dreadnaught-touchdown"
	ActivityAuthorityOverrideDreadnaughtPatrol               = "dreadnaught-patrol"
	ActivityAuthorityOverridePatrolPlainsOasis               = "patrol-plains-oasis"
	ActivityAuthorityOverridePatrolPlainsOasisStaged         = "patrol-plains-oasis-staged"
	ActivityAuthorityOverridePatrolPlainsOasisMarsPrep       = "patrol-plains-oasis-mars-prep"
	ActivityAuthorityOverridePatrolPlainsOasisMarsActivation = "patrol-plains-oasis-mars-activation"
	ActivityAuthorityOverridePatrolPlainsOasisForced         = "patrol-plains-oasis-forced-destination"
	ActivityAuthorityOverridePatrolPlainsOasisCosmoAccess    = "patrol-plains-oasis-cosmo-access"
	ActivityAuthorityOverridePatrolPlainsOasisSplitIndex     = "patrol-plains-oasis-split-index"
	ActivityAuthorityOverrideVenusIshtarPortable             = "venus-ishtar-portable"
)

func IsKnownActivityAuthorityOverride(value string) bool { return value == "" }

const (
	defaultGeneratedSequenceStart uint32 = 0x370
	defaultGeneratedSequenceStep  uint32 = 0x10
	defaultResourceSequenceStart  uint32 = 0x37
	directorPeerHandleSeed        uint64 = 0x02757235
	directorPeerHandleStep        uint64 = 0x43
)

type Server struct {
	// WorldPopulationBudget bounds local ambient demand; zero uses16 actors per scene.
	WorldPopulationBudget          int
	Changelog                      *changelog.History
	Sandbox                        bool // Environment label in login notices, from -sandbox.
	Metrics                        *observability.Metrics
	RequireAuthentication          bool
	SharedTower                    bool
	ExperimentalStrikePeers        bool   // initial two-player Devils Lair admission; see notes/strike-admission.md for limits
	WarmindLocalInitialization     string // opt-in first-entry package-default experiment
	RestorationLocalInitialization string // opt-in first-entry package-default experiment
	Addr                           string
	Role                           string
	ActivityEndpoint               string
	WorldHost                      *worldhost.Identity
	WorldHosts                     *worldhost.Directory
	WorldEndpoint                  string
	ServiceLocator                 string
	// These transport policies use current generated service resources and
	// reservation credentials; the Venus names remain for CLI compatibility.
	VenusActivityPrepResourcesReady   bool
	VenusPeerReservationSequenceReady bool
	// RemoteHostJoinSequenceReady selects client-originated transport admission.
	RemoteHostJoinSequenceReady bool
	// ActivityKeyOverride and ActivityAuthorityOverride are retired capture-era
	// diagnostics. App configuration rejects nonzero/nonempty values.
	ActivityKeyOverride uint32
	// ActivityLaunchOverride selects a supported authored generated destination.
	ActivityLaunchOverride    string
	ActivityAuthorityOverride string

	// ActivityPrepGateFile admits an external activity service after its live
	// C03 has been written to <path>.setup and readiness signalled at <path>.
	ActivityPrepGateFile string
	// VenusPeerDial notifies the advertised world UDP listener when the
	// Director has accepted the live client's peer-setup record and reaches
	// the first Venus reservation poll. Retail's successful Venus path is
	// inbound: another peer probes and opens bdDTLS toward this record.
	VenusPeerDial        func(worldhost.PeerAdmission) bool
	Store                *db.Store
	LocalAccountBindings map[string]string // explicit local harness IP -> DB account; not authentication
	Registry             *Registry
	Tracer               *FrameTracer
	MaxFrameBody         int
}

type outboundMessage struct {
	invalidateSelectedResources bool // native cache teardown; never rehydrate tombstones
	publicPeerResource          bool // already projected for another account; never rewrite as self
	// Set only after a validated, committed bounty/quest claim; applied after resource generation.
	bountyClaimKey uint64
	frameKind      byte
	msgID          uint16
	context        uint32
	payload        []byte
}

type outboundBatch struct {
	messages []outboundMessage
	done     chan error
}

type Session struct {
	resourcePublishMu       sync.Mutex
	selectedCore            *selectedAccountCore
	selectedCoreOwned       bool // Latched until this activity connection closes.
	resourceJoin            *SelectedAccountJoin
	resourceJoinGeneration  uint64
	resourceJoinRole        SelectedAccountStreamRole
	resourceServiceOwned    bool
	activityServiceLeases   map[string]activityServiceLease
	publicWorlds            map[publicWorldScope]*publicWorldState
	publicPeers             publicPeerSelection // investment resourcePublishMu owns this state
	announcement            announcementState
	metricsAccountID        string // immutable; no identity labels are exported
	metricsActivity         string // protected by mu; bounded activity name
	metricsDestination      string // protected by mu; set after successful activity admission
	authenticatedAccountID  string // immutable after credential verification
	sharedTower             *towerInstance
	sharedTowerMain         *Session // activity binding is immutable; main may leave/rejoin under Registry.towerMu
	sharedTowerDeparted     bool     // prevents late activity cleanup from removing a new admission; protected by Registry.towerMu
	sharedTowerLeaving      bool     // native leave handshake in progress; protected by Registry.towerMu
	sharedTowerSelected     bool
	sharedTowerPeer         []byte
	sharedTowerName         string
	localOnlineName         string     // protected by mu; authenticated or explicitly bound account name
	fireteamEvents          sync.Mutex // target changes and subscription snapshots
	fireteamSendMu          sync.Mutex // resource7 revision and publication order
	fireteamTarget          fireteamTarget
	publicJoinState         []byte // live 808018db participation; protected by mu
	resourceActivity        activityResourceState
	participationRoster     bapwire.ParticipationRoster // current client report; protected by mu
	fireteamSubscriptions   map[uint64]bool
	publicResources         map[publicResourceKey]ResourceParent // public pages 0/2 only, protected by mu
	publicPeerSendMu        sync.Mutex                           // compact subscription snapshots, live deltas, and unsubscription
	publicPeerSubscriptions map[publicResourceKey]bool           // protected by mu
	id                      string
	role                    string
	remote                  string
	local                   string
	server                  *Server
	conn                    net.Conn
	outbound                chan outboundBatch
	outboundMu              sync.RWMutex
	projectionMu            sync.Mutex
	questSyncMu             sync.Mutex
	connIndex               int
	closed                  atomic.Bool

	mu                     sync.Mutex
	bubbleMu               sync.Mutex
	crypto                 sessionCrypto
	cryptoReady            bool
	serviceToken           [8]byte
	nextGeneratedSeq       uint32
	nextResourceSequence   uint32
	resourceSequences      map[publicResourceKey]uint32          // next revision after actual outbound pages; protected by mu
	characterResourceKeys  map[publicResourceKey]map[uint64]bool // installed character rows on this connection; protected by mu
	publishedMissionLevels map[missionWorldLevelKey]int          // successfully written p0 integer levels; protected by mu
	nextAppSequence        uint32
	generatedTokenCounts   map[uint16]int
	selectedKindCounts     map[SelectedAccountKind]int

	selectedAccountLatePollStatus bool

	towerBubble                       towerBubbleState
	bootstrapResourcePushed           bool
	ackGateResourcePending            bool
	ackGateSeen                       int
	ackGateResourcesSent              bool
	directorResourcePushed            bool
	directorPeerSetupSeen             bool
	directorPeerName                  string
	directorPeerHandle                uint64
	activity                          *activityInstance
	activityLaunchContext             uint32
	towerSelected                     bool
	restorationSelected               bool
	restorationProfileBound           bool
	restorationSocket                 int
	restorationSent                   map[string]bool
	strikeGuest                       bool
	strikeSceneReady, strikeSceneSent bool // activity mutex
	guardianSceneStarted              time.Time
	guardianLightsStarted             time.Time
	guardianDockStarted               time.Time
	guardianShipContentOrdinal        *int32
	guardianDropships                 map[int]*guardianDropshipState
	guardianShipGoalReady             bool
	lastSenseStatus                   time.Time
	worldMissionSelected              bool
	moonMissionSelected               bool
	marsMissionSelected               bool
	cosmodromePatrolSelected          bool
	activityHandoffAt                 time.Time
	pendingDirectorStatus20           bool
	pendingDirectorStatus20Context    uint32
	pendingDirector0068               bool
	pendingDirector0068Context        uint32
	createFlowActive                  bool
	pendingCreateRoster               bool
	createdCharacterID                string
	clientIDs                         []uint16
	serverIDs                         []uint16
}

type SessionInfo struct {
	ActivityInstanceID   string   `json:"activity_instance_id,omitempty"`
	ActivityRole         int      `json:"activity_role,omitempty"`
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
	matchmaker                strikeMatchmaker
	towerMu                   sync.Mutex
	towers                    []*towerInstance // creation order; first available room wins
	mu                        sync.RWMutex
	sessions                  map[string]*Session
	startedAt                 time.Time
	accountClocks             map[string]*accountClockState
	peerPublications          map[string]*peerPublication
	directorPeerHandleCounter uint64
}

// Session clocks are scoped to the authenticated account and reset on character selection.
type accountClockState struct {
	characterSelectedAt time.Time
}

// Caller holds Registry.mu. The empty key supports isolated protocol tests.
func (r *Registry) accountClockLocked(account []string) *accountClockState {
	key := ""
	if len(account) > 0 {
		key = account[0]
	}
	if r.accountClocks == nil {
		r.accountClocks = map[string]*accountClockState{}
	}
	if r.accountClocks[key] == nil {
		r.accountClocks[key] = &accountClockState{}
	}
	return r.accountClocks[key]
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

func (r *Registry) noteCharacterSelected(at time.Time, account ...string) {
	if r == nil {
		return
	}
	accountID := ""
	if len(account) > 0 {
		accountID = account[0]
	}
	r.retirePeerPublication(accountID)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.startedAt.IsZero() {
		r.startedAt = at
	}
	*r.accountClockLocked(account) = accountClockState{characterSelectedAt: at}
}

func (r *Registry) sessionResourceClocks(at time.Time, account ...string) sessionResourceClocks {
	clocks := sessionResourceClocks{
		Unix: uint32(at.Unix()),
	}
	if r == nil {
		return clocks
	}
	r.mu.Lock()
	startedAt := r.startedAt
	selectedAt := r.accountClockLocked(account).characterSelectedAt
	r.mu.Unlock()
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

func (r *Registry) hasWorldMissionSelection(account ...string) bool {
	for _, session := range r.sessionsForRole("main") {
		if len(account) > 0 && session.registryAccountID() != account[0] {
			continue
		}
		session.mu.Lock()
		selected := session.worldMissionSelected
		session.mu.Unlock()
		if selected {
			return true
		}
	}
	return false
}

func (r *Registry) hasMoonMissionSelection(account ...string) bool {
	for _, session := range r.sessionsForRole("main") {
		if len(account) > 0 && session.registryAccountID() != account[0] {
			continue
		}
		session.mu.Lock()
		selected := session.moonMissionSelected
		session.mu.Unlock()
		if selected {
			return true
		}
	}
	return false
}

func (r *Registry) hasMarsMissionSelection(account ...string) bool {
	for _, session := range r.sessionsForRole("main") {
		if len(account) > 0 && session.registryAccountID() != account[0] {
			continue
		}
		session.mu.Lock()
		selected := session.marsMissionSelected
		session.mu.Unlock()
		if selected {
			return true
		}
	}
	return false
}

func (r *Registry) hasCosmodromePatrolSelection(account ...string) bool {
	for _, session := range r.sessionsForRole("main") {
		if len(account) > 0 && session.registryAccountID() != account[0] {
			continue
		}
		session.mu.Lock()
		selected := session.cosmodromePatrolSelected
		session.mu.Unlock()
		if selected {
			return true
		}
	}
	return false
}

func (r *Registry) hasOtherActiveSession(role, id string, account ...string) bool {
	role = normalizedRole(role)
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, session := range r.sessions {
		if len(account) > 0 && session.registryAccountID() != account[0] {
			continue
		}
		if session.id != id && session.role == role && !session.closed.Load() {
			return true
		}
	}
	return false
}

func (r *Registry) otherActivityServiceToken(id string, account ...string) ([8]byte, bool) {
	if r == nil {
		return [8]byte{}, false
	}
	r.mu.RLock()
	var sessions []*Session
	for _, session := range r.sessions {
		if len(account) > 0 && session.registryAccountID() != account[0] {
			continue
		}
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
	transport := "bap_" + normalizedRole(s.Role)
	done := s.Metrics.Connection(transport)
	reason := "closed"
	defer func() {
		if ctx.Err() != nil {
			reason = "shutdown"
		}
		done(reason)
	}()
	conn = s.Metrics.Conn(conn, transport)
	stopClose := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopClose()
	var authenticatedLogin *Frame
	var authenticatedAccountID string
	if s.RequireAuthentication {
		if len(s.LocalAccountBindings) != 0 {
			_ = conn.Close()
			return
		}
		frame, account, err := s.authenticateConnection(ctx, conn)
		if err != nil {
			_ = conn.Close()
			reason = "authentication"
			s.Metrics.Auth("bap", "rejected")
			slog.Warn("BAP authentication rejected")
			return
		}
		view, err := s.Store.WithAccount(ctx, account)
		if err != nil {
			_ = conn.Close()
			return
		}
		bound := *s
		bound.Store = view
		s = &bound
		authenticatedLogin = &frame
		authenticatedAccountID = account
		s.Metrics.Auth("bap", "success")
	}

	if !s.RequireAuthentication {
		s.Metrics.Auth("bap", "bypassed")
	}
	if len(s.LocalAccountBindings) != 0 {
		accountID, ok := s.LocalAccountBindings[connectionHost(conn.RemoteAddr().String())]
		if !ok || s.Store == nil {
			_ = conn.Close()
			return
		}
		store, err := s.Store.WithAccount(ctx, accountID)
		if err != nil {
			slog.Warn("local account binding unavailable", "account", accountID, "err", err)
			_ = conn.Close()
			return
		}
		bound := *s
		bound.Store = store
		s = &bound
	}
	registry := s.Registry
	if registry == nil {
		registry = NewRegistry()
		s.Registry = registry
	}
	id := fmt.Sprintf("%s-%s", normalizedRole(s.Role), uuid.NewString())
	session := &Session{
		authenticatedAccountID: authenticatedAccountID,
		id:                     id,
		role:                   normalizedRole(s.Role),
		remote:                 conn.RemoteAddr().String(),
		local:                  conn.LocalAddr().String(),
		server:                 s,
		conn:                   conn,
		outbound:               make(chan outboundBatch, 64),
		connIndex:              -1,
		nextGeneratedSeq:       defaultGeneratedSequenceStart,
		nextResourceSequence:   defaultResourceSequenceStart,
		nextAppSequence:        1,
		generatedTokenCounts:   make(map[uint16]int),
		selectedKindCounts:     make(map[SelectedAccountKind]int),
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
			session.metricsAccountID = account.ID
			if s.RequireAuthentication || len(s.LocalAccountBindings) != 0 {
				session.localOnlineName = account.DisplayName
			}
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
		session.cancelDevilsCheckpoint()
		session.closeFireteamTarget()
		registry.matchmaker.remove(session)
		session.closeTowerGeneration()
		if session.role == "main" {
			session.retireOwnedPeerPublication()
		}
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

	if authenticatedLogin != nil {
		if err := session.handleFrame(ctx, *authenticatedLogin); err != nil {
			return
		}
	}
	for {
		frame, err := ReadFrame(conn, s.MaxFrameBody)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
				reason = "peer_closed"
				return
			}
			if ctx.Err() != nil {
				return
			}
			reason = "read_error"
			s.Metrics.Error(transport, "read")
			slog.Warn("v2 bap frame read failed", "session_id", session.id, "err", err)
			return
		}
		if err := session.handleFrame(ctx, frame); err != nil {
			reason = "protocol_error"
			s.Metrics.Error(transport, "handle")
			slog.Warn("v2 bap frame handling failed", "session_id", session.id, "err", err)
			return
		}
	}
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
	instanceID := ""
	if s.activity != nil {
		instanceID = s.activity.id
	}
	return SessionInfo{
		ActivityInstanceID:   instanceID,
		ActivityRole:         s.restorationSocket,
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
				s.server.Metrics.Error("bap_"+s.role, "write")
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
		if msg.msgID == MsgResourceList {
			s.observePublishedMissionLevels(msg.payload)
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
	// Silent capture phases have no writer acknowledgement to wait for.
	if len(batch) == 0 {
		return nil
	}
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
	// Keep DB projection and queue insertion in the same order across senders.
	s.projectionMu.Lock()
	defer s.projectionMu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	copied := make([]outboundMessage, len(batch))
	for i, msg := range batch {
		if msg.frameKind == FrameKindEncrypted {
			s.reserveAppContextAfter(msg.context)
		}
		if msg.msgID == MsgResourceList && !msg.invalidateSelectedResources {
			if msg.bountyClaimKey != 0 {
				var err error
				msg.payload, err = appendBountyClaimTombstone(msg.payload, msg.bountyClaimKey)
				if err != nil {
					return err
				}
			}
			s.observeOutboundResourcePayload(ctx, msg.payload)
			s.observePublicResources(msg.payload)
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
	if !s.server.RequireAuthentication || plain.ID != MsgSessionLoginReq {
		s.traceClient(FrameKindClear, plain)
	}
	slog.Info("v2 bap clear message",
		"session_id", s.id,
		"id", fmt.Sprintf("0x%04x", plain.ID),
		"context", plain.Context,
		"payload_len", len(plain.Payload),
	)
	switch plain.ID {
	case MsgRetailPrefaceReq:
		payload, err := generateRetailPrefaceResponse(plain.Payload)
		if err != nil {
			return err
		}
		return s.enqueue(ctx, outboundMessage{
			frameKind: FrameKindClear,
			msgID:     MsgRetailPrefaceResp,
			context:   plain.Context,
			payload:   payload,
		})
	case MsgSessionLoginReq:
		plaintext := sessionPlaintext()
		if s.server.RequireAuthentication {
			if s.cryptoReady {
				return fmt.Errorf("duplicate session login")
			}
			for i := 28; i < len(plaintext); i++ {
				plaintext[i] = 4
			}
			if _, err := rand.Read(plaintext[:28]); err != nil {
				return err
			}
		}
		response := loginResponsePayload()
		if s.server.RequireAuthentication {
			response = append([]byte{0, 200}, bapwire.MustSealLocalSessionRecord(plaintext, retailBAPTokenKey, retailBAPTokenMACKey)...)
		}
		s.mu.Lock()
		s.crypto = newSessionCryptoFromPlaintext(plaintext)
		s.cryptoReady = true
		s.mu.Unlock()
		return s.enqueue(ctx, outboundMessage{
			frameKind: FrameKindClear,
			msgID:     MsgSessionLoginResp,
			context:   plain.Context,
			payload:   response,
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
		if s.role == "activity" && destinationCatalog(s.ownedActivitySelection()) != "" {
			if err := s.issueActivityServiceLease(); err != nil {
				return err
			}
			status := NewServiceSelectStatus(s.currentServiceToken(), s.serviceSelectLocator())
			return s.sendEncrypted(ctx, MsgServiceSelectStatus, plain.Context, status.Marshal())
		}
		s.bindTowerStream()

		locator := s.serviceSelectLocator()
		status := NewServiceSelectStatus(s.currentServiceToken(), locator)
		return s.sendEncrypted(ctx, MsgServiceSelectStatus, plain.Context, status.Marshal())
	case MsgIdentityLookupReq:
		if handled, err := s.handleLocalIdentityLookup(ctx, plain); handled || err != nil {
			return err
		}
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
		if s.server != nil && s.server.Registry != nil {
			s.server.Registry.matchmaker.launching(s)
		}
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
		s.unsubscribeFireteamTarget(plain.Payload)
		s.unsubscribePublicPeer(plain.Payload)
		return s.sendEncryptedStatus(ctx, 0x0f, plain.Context, StatusOK)
	case 0x12:
		return s.handleStatus12(ctx, plain)
	case MsgIdentityCapabilityReq:
		return s.sendEncryptedStatus(ctx, MsgIdentityCapability, plain.Context, StatusOK)
	case MsgAnnouncementRequest:
		return s.handleStatus20(ctx, plain)
	case 0x79:
		return s.sendEncryptedStatus(ctx, 0x7a, plain.Context, StatusOK)
	default:
		return nil
	}
}

// The locator is the identity of this service connection, not a destination
// definition. Captured dates and Bungie VM names describe a different server.
func (s *Session) serviceSelectLocator() string {
	if s.server != nil && strings.TrimSpace(s.server.ServiceLocator) != "" {
		return strings.TrimSpace(s.server.ServiceLocator)
	}
	return "ad-astra@" + s.id + "@tiger.service"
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
		s.server.Registry.hasWorldMissionSelection(s.registryAccountID())
}

func isPatrolPlainsOasisAuthorityOverride(value string) bool {
	switch value {
	case ActivityAuthorityOverridePatrolPlainsOasis,
		ActivityAuthorityOverridePatrolPlainsOasisStaged,
		ActivityAuthorityOverridePatrolPlainsOasisForced,
		ActivityAuthorityOverridePatrolPlainsOasisCosmoAccess,
		ActivityAuthorityOverridePatrolPlainsOasisSplitIndex:
		return true
	default:
		return false
	}
}

func isPatrolPlainsOasisMarsPrepOverride(value string) bool {
	return value == ActivityAuthorityOverridePatrolPlainsOasisMarsPrep ||
		value == ActivityAuthorityOverridePatrolPlainsOasisMarsActivation
}

func (s *Session) cosmodromePatrolSelectionActive() bool {
	s.mu.Lock()
	selected := s.cosmodromePatrolSelected
	s.mu.Unlock()
	if selected {
		return true
	}
	return s.server != nil &&
		s.server.Registry != nil &&
		s.server.Registry.hasCosmodromePatrolSelection(s.registryAccountID())
}

func (s *Session) marsMissionSelectionActive() bool {
	s.mu.Lock()
	selected := s.marsMissionSelected
	s.mu.Unlock()
	if selected {
		return true
	}
	return s.server != nil &&
		s.server.Registry != nil &&
		s.server.Registry.hasMarsMissionSelection(s.registryAccountID())
}

func (s *Session) usesMarsActivityHandoffPrep() bool {
	return s != nil &&
		s.role == "main" &&
		s.server != nil &&
		isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) &&
		s.marsMissionSelectionActive()
}

var bootstrapResourceGatePayload = []byte{0x04, 0x40, 0x00, 0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}

func (s *Session) handleBootstrapResourceGate(ctx context.Context, plain Plaintext) error {
	if err := s.sendEncryptedStatus(ctx, 0x0d, plain.Context, StatusOK); err != nil {
		return err
	}
	if handled, err := s.subscribeFireteamTarget(ctx, plain.Payload); handled || err != nil {
		return err
	}
	if handled, err := s.sendPublicPeerResources(ctx, plain); handled || err != nil {
		return err
	}
	if err := s.noteGeneratedAckGate(ctx); err != nil {
		return err
	}
	gate := append([]byte(nil), bootstrapResourceGatePayload...)
	if s.server != nil && s.server.Store != nil {
		account, _, err := s.accountProjectionState(ctx)
		if err != nil {
			return err
		}
		key, err := parseHexUint64(account.ParentKeyHex)
		if err != nil {
			return err
		}
		binary.BigEndian.PutUint64(gate[1:], key)
	}
	if s.role != "main" || !bytes.Equal(plain.Payload, gate) || !s.consumeBootstrapResourcePush() {
		return nil
	}
	account, _, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	payload, err := BuildAccountInvestmentResources(ctx, s.server.Store, account, 0, s.nextResourceSeq(ctx))
	if err != nil {
		return err
	}
	return s.sendEncrypted(ctx, MsgResourceList, s.nextAppSeq(ctx), payload)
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
	if token == GeneratedTokenEquipItem || token == GeneratedTokenVaultTransfer {
		return s.handleInventoryAction(ctx, plain, token)
	}
	if token == GeneratedTokenSettingsWrite {
		return s.handleSettingsWrite(ctx, plain)
	}
	if token == GeneratedTokenChangeCharacter {
		return s.handleChangeCharacter(ctx, plain)
	}
	if token == GeneratedTokenCreateCharacter {
		return s.handleCreateCharacter(ctx, plain)
	}
	if token == GeneratedTokenSelectCharacter {
		if _, ok := ParseSelectCharacterRequest(plain.Payload); ok && s.server != nil && s.server.Registry != nil {
			s.server.Registry.noteCharacterSelected(time.Now(), s.registryAccountID())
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

		}
	}
	if token == GeneratedTokenActivityParticipation {
		if err := s.observeFireteamTarget(ctx, plain.Payload[2:]); err != nil {
			return err
		}
		return s.handleParticipationResources(ctx, plain.Context)
	}
	ordinal := s.noteGeneratedToken(token)
	if token == GeneratedTokenCharacterRoster {
		s.consumePendingCreateRoster()
		message, err := s.characterRosterMessage(ctx, plain.Context)
		if err != nil {
			return err
		}
		return s.enqueue(ctx, message)
	}
	if token == 0x0068 {
		if err := s.deliverMissionRewardsOnReturn(ctx); err != nil {
			return err
		}
	}
	if handled, err := s.handleGuardianGenerated(ctx, token, plain.Context); handled || err != nil {
		return err
	}
	if handled, err := s.handleCreateFlowGenerated(ctx, token, ordinal, plain.Context); handled || err != nil {
		return err
	}

	switch token {
	case 0x0068:
		if s.deferDirector0068(plain.Context) {
			return nil
		}
		return s.sendGeneratedCompletion(ctx, token, plain.Context)
	case GeneratedTokenUseRewardPackage:
		return s.handleRewardPackageUse(ctx, plain)
	case GeneratedTokenQuestProgression:
		return s.handleQuestVendorReward(ctx, plain)
	case GeneratedTokenRahoolDecryption:
		// The former exact-capture handlers granted fixed item keys and replayed
		// another character's progression. Until source actions and reward rules are
		// decoded, fail without changing inventory or claiming successful advancement.
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, NewGeneratedStatus(token, 1).Marshal())
	}
	return s.sendGeneratedCompletion(ctx, token, plain.Context)
}

func (s *Session) handleCreateCharacter(ctx context.Context, plain Plaintext) error {
	req, ok := ParseCreateCharacterRequest(plain.Payload)
	if !ok {
		return fmt.Errorf("malformed generated create-character request")
	}
	s.noteGeneratedToken(GeneratedTokenCreateCharacter)
	if s.server == nil || s.server.Store == nil {
		return s.sendGeneratedCompletion(ctx, GeneratedTokenCreateCharacter, plain.Context)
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

func (s *Session) handleCreateFlowGenerated(ctx context.Context, token uint16, _ int, responseContext uint32) (bool, error) {
	if !s.isCreateFlowActive() {
		return false, nil
	}
	switch token {
	case GeneratedTokenSummary:
		return true, s.sendCreateSummaryCompletion(ctx, responseContext)
	case 0x0069, 0x0068:
		if err := s.sendResourceClock(ctx); err != nil {
			return true, err
		}
		return true, s.sendGeneratedCompletion(ctx, token, responseContext)
	}
	return false, nil
}

func waitForActivityPostDirectorGate(ctx context.Context, path string, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("timed out waiting for %s", path)
		case <-ticker.C:
		}
	}
}

func (s *Session) sendGeneratedCompletion(ctx context.Context, token uint16, context uint32) error {
	msg, err := s.generatedCompletionMessage(token, context)
	if err != nil {
		return err
	}
	return s.enqueue(ctx, msg)
}

func (s *Session) sendCreateSummaryCompletion(ctx context.Context, context uint32) error {
	return s.sendGeneratedCompletion(ctx, GeneratedTokenSummary, context)
}

func (s *Session) markAckGateResourcesPending() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ackGateResourcePending = true
	s.ackGateSeen = 0
}

func (s *Session) noteGeneratedAckGate(ctx context.Context) error {
	s.mu.Lock()
	if s.ackGateResourcePending {
		s.ackGateSeen++
	}
	ready := s.ackGateResourcePending && s.ackGateSeen >= 2
	if !ready {
		s.mu.Unlock()
		return nil
	}
	if ready {
		s.ackGateResourcePending = false
		s.ackGateResourcesSent = true
	}
	s.mu.Unlock()

	_, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return err
	}
	messages, err := s.sessionResourceMessages(ctx, character.ID)
	if err != nil {
		return err
	}
	if err = s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	return nil
}

func (s *Session) handleStatus20(ctx context.Context, plain Plaintext) error {
	// Intro preparation is emitted by its generated-request adapter. A 20
	// arriving after the initial resource acknowledgements must not inject
	// the ordinary orbit/Director snapshot into this cinematic launch.
	if s.guardianIntro(ctx) {
		return s.sendEncrypted(ctx, MsgAnnouncementResponse, plain.Context, s.announcementPayload(ctx))
	}
	if s.deferDirectorStatus20(plain.Context) {
		return nil
	}
	if err := s.sendEncrypted(ctx, MsgAnnouncementResponse, plain.Context, s.announcementPayload(ctx)); err != nil {
		return err
	}
	if !s.consumeDirectorResourcePush() {
		return nil
	}
	return s.sendResourceClock(ctx)
}

func (s *Session) handleStatus12(ctx context.Context, plain Plaintext) error {
	if context20, ok := s.consumePendingDirectorStatus20(); ok {
		resourceMessages, err := s.selectedSessionResourceMessages(ctx, s.resourceClockDelta(time.Now()), false)
		if err != nil {
			return err
		}
		batch := []outboundMessage{outboundEncryptedMessage(MsgAnnouncementResponse, context20, s.announcementPayload(ctx))}
		batch = append(batch, resourceMessages...)
		if context0068, ok := s.consumePendingDirector0068(); ok {
			msg, err := s.generatedCompletionMessage(0x0068, context0068)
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

func (s *Session) deferDirector0068(context uint32) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pendingDirectorStatus20 || s.directorResourcePushed {
		return false
	}
	s.pendingDirector0068 = true
	s.pendingDirector0068Context = context
	return true
}

func (s *Session) consumePendingDirector0068() (uint32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pendingDirector0068 {
		return 0, false
	}
	context := s.pendingDirector0068Context
	s.pendingDirector0068 = false
	s.pendingDirector0068Context = 0
	return context, true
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
	s.mu.Unlock()

}

func (s *Session) markMoonMissionSelection(selected bool) {
	s.mu.Lock()
	s.moonMissionSelected = selected
	s.mu.Unlock()
}

func (s *Session) markMarsMissionSelection(selected bool) {
	s.mu.Lock()
	s.marsMissionSelected = selected
	s.mu.Unlock()
}

func (s *Session) markCosmodromePatrolSelection(selected bool) {
	s.mu.Lock()
	s.cosmodromePatrolSelected = selected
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

func (s *Session) handleSelectedAccount(ctx context.Context, plain Plaintext) (handleErr error) {
	req, err := ParseSelectedAccountRequest(plain.Payload)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if !s.resourceServiceOwned {
		s.serviceToken = req.ServiceToken
	}
	s.mu.Unlock()
	if s.server != nil && s.server.Store != nil {
		_ = s.server.Store.UpdateActivitySessionRuntime(ctx, s.id, hex.EncodeToString(req.ServiceToken[:]), "selected-account", "")
	}
	if s.server != nil && s.server.Metrics != nil && s.role == "activity" && req.Kind == SAJoinRequest {
		defer func() {
			if handleErr == nil {
				s.noteMetricsAdmission(ctx)
			}
		}()
	}
	if req.Kind == SAJoinRequest {
		if err := s.observeResourceJoin(ctx, plain.Payload); err != nil {
			return err
		}
	}
	ordinal := s.noteSelectedAccountKind(req.Kind)
	if req.Kind == SAJoinRequest {
		if err := s.bindTowerFireteamGuest(ctx, req); err != nil {
			return err
		}
		if err := s.bindStrikeGuest(req); err != nil {
			return err
		}
	}
	if handled, err := s.handleSharedTower(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	if s.cityArrival() {
		return s.handleCityArrival(ctx, plain, req, ordinal)
	}
	if s.guardianIntro(ctx) {
		return s.handleGuardianSelectedAccount(ctx, plain, req, ordinal)
	}
	if s.generatedStoryActive() {
		return s.handleGeneratedStory(ctx, req)
	}
	if handled, err := s.handleSelectedAccountCore(ctx, req); handled || err != nil {
		return err
	}
	if handled, err := s.handleTowerBubble(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	return fmt.Errorf("selected-account stream has no admitted activity owner")
}

func (s *Session) selectedAccountResponseMessages(responses []SelectedAccountResponse) []outboundMessage {
	batch := make([]outboundMessage, 0, len(responses))
	for _, response := range responses {

		s.mu.Lock()
		s.restorationWire().observe(response)
		if s.selectedCore != nil && response.RowKind == SAReplicateMembership {
			if membership, ok := decodeTowerMembership(response.Body); ok {
				mergeTowerMembership(&s.selectedCore.Membership, membership)
			}
		}
		s.mu.Unlock()
		s.observeSharedTower(response)
		batch = append(batch, outboundEncryptedMessage(MsgSelectedAccountResp, response.Context, response.Marshal()))
	}
	return batch
}

func (s *Session) sendSelectedAccountResponsesAndWait(ctx context.Context, responses []SelectedAccountResponse) error {
	return s.enqueueBatchAndWait(ctx, s.selectedAccountResponseMessages(responses))
}

func newSelectedAccountMinimalStatusResponse(req SelectedAccountRequest) SelectedAccountResponse {
	return SelectedAccountResponse{
		Variant:      req.Variant,
		ServiceToken: req.ServiceToken,
		RowKind:      0x05,
		Body:         (SensorStreamStatus{}).Marshal(),
	}
}

func (s *Session) traceSelectedAccountResolution(req SelectedAccountRequest, ordinal int, requestContext uint32, decision string, responses []SelectedAccountResponse) {
	if s.server == nil || s.server.Tracer == nil {
		return
	}
	attrs := map[string]any{
		"role":            s.role,
		"request_context": requestContext,
		"request_kind":    fmt.Sprintf("0x%02x", req.Kind),
		"ordinal":         ordinal,
		"body_len":        len(req.Body),
		"unknown_header":  req.UnknownHeader,
		"decision":        decision,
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

// External activity services can publish their current C03 and readiness through
// the explicit diagnostic gate. No capture, historical delay or row schedule is
// involved. The generation guard rejects a gate arriving after reselection.
func (s *Session) scheduleExternalActivityPreparation(ctx context.Context) {
	if s.server == nil || s.server.ActivityPrepGateFile == "" {
		return
	}
	gate := s.server.ActivityPrepGateFile
	_, generation := s.currentResourceActivity()
	go func() {
		if err := waitForActivityPostDirectorGate(ctx, gate, 30*time.Second); err != nil {
			if ctx.Err() == nil {
				slog.Warn("activity preparation gate failed", "err", err)
			}
			return
		}
		payload, err := os.ReadFile(gate + ".setup")
		if err != nil {
			slog.Warn("activity preparation requires live setup", "err", err)
			return
		}
		_, join, err := ParseSelectedAccountJoinRequest(payload)
		if err != nil {
			slog.Warn("invalid activity setup", "err", err)
			return
		}
		err = s.publishResourcePreparation(ctx, join, generation, true)
		if err != nil && ctx.Err() == nil {
			slog.Warn("activity preparation failed", "err", err)
		}
	}()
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
	if req.Subtype == DirectorActivitySubtypeDirectorSelection {
		if len(req.SelectionRaw) != 0 {
			if _, err := ParseDirectorSelection(req.SelectionRaw); err != nil {
				return err
			}
		}
		if hash, kind, ok := directorActivityHash(req.SelectionRaw); ok && kind == directorActivityTypeStrike && !directorSelectionMatches(req.SelectionRaw, devilsLairActivity) {
			// Matchmaking is reusable, but a strike also needs its own world
			// admission profile. Never silently launch the Tower fallback here.
			return fmt.Errorf("unsupported strike activity %d: world admission profile unavailable", hash)
		}
	}
	var payload []byte
	sharedPayload := s.towerDirector(req)
	if match := s.matchmakingDirector(req); len(match) != 0 {
		sharedPayload = match
	}
	peerDialCandidate := false
	switch req.Subtype {
	case DirectorActivitySubtypePeerReservation:
		if len(sharedPayload) != 0 {
			payload = sharedPayload
			break
		}
		if s.canReturnVenusPeerReservation() {
			if peerPayload, ok := s.venusPeerReservationStatus(req); ok {
				payload = peerPayload
				peerDialCandidate = true
			}
		}
		if len(payload) == 0 {
			payload = BuildNoPeerDirectorStatus(req)
		}
	case DirectorActivitySubtypePeerSetup:
		handle := s.directorPeerSetupStatusHandle(req)
		s.noteDirectorPeerSetup(req, handle)
		payload = BuildHandleDirectorStatus(req, handle)
	case DirectorActivitySubtypeLaunchGate:
		// The client decides when its negotiated fireteam is ready. The search
		// deadline is a fallback for incomplete teams, never a launch barrier.
		payload = BuildLaunchGateDirectorStatus(req)
	case DirectorActivitySubtypeDirectorSelection:
		launchSelection := len(req.SelectionRaw) > 0
		moonMission := launchSelection && directorSelectionMatches(req.SelectionRaw, moonDarkBeyondActivity)
		marsCarrierOverride := launchSelection &&
			s.server != nil &&
			s.server.ActivityLaunchOverride == ActivityLaunchOverrideMarsExclusion &&
			directorSelectionMatches(req.SelectionRaw, towerActivity)
		cosmodromePatrolVenusCarrierOverride := launchSelection && s.server != nil &&
			s.server.ActivityLaunchOverride == ActivityLaunchOverrideCosmodromePatrolVenusCarrier &&
			directorSelectionMatches(req.SelectionRaw, venusIshtarActivity)
		cosmodromePatrolCarrierOverride := launchSelection && s.server != nil &&
			((s.server.ActivityLaunchOverride == ActivityLaunchOverrideCosmodromePatrol && directorSelectionMatches(req.SelectionRaw, towerActivity)) ||
				cosmodromePatrolVenusCarrierOverride)
		marsMission := launchSelection && (directorSelectionMatches(req.SelectionRaw, marsExclusionZoneActivity) || marsCarrierOverride)
		cosmodromePatrol := launchSelection && (directorSelectionMatches(req.SelectionRaw, cosmodromePatrolActivity) || cosmodromePatrolCarrierOverride)
		darkWithin := directorSelectionMatches(req.SelectionRaw, darkWithinActivity)
		warmind := directorSelectionMatches(req.SelectionRaw, warmindActivity)
		strike := directorSelectionMatches(req.SelectionRaw, devilsLairActivity)
		restoration := directorSelectionMatches(req.SelectionRaw, restorationActivity) || darkWithin || warmind || strike
		// Ordinary launches must never implicitly opt into the Venus research
		// carrier. Explicit carrier overrides above remain available.
		worldMission := launchSelection && directorSelectionMatches(req.SelectionRaw, venusIshtarActivity)
		s.mu.Lock()
		s.restorationSelected = restoration
		s.mu.Unlock()
		activityKind := "restoration"
		if warmind {
			activityKind = "warmind"
		}
		if strike {
			activityKind = "devils-lair"
		}
		if darkWithin {
			activityKind = "dark-within"
		}
		if cosmodromePatrol {
			activityKind = "cosmodrome-patrol"
		}
		city := directorSelectionMatches(req.SelectionRaw, cityArrivalActivity)
		if city {
			activityKind = "city-arrival"
		}
		guardian := directorSelectionMatches(req.SelectionRaw, guardianActivity) && s.guardianIntro(ctx)
		if guardian {
			activityKind = "guardian-intro"
		}
		if err := s.selectStoryInstance(ctx, city || guardian || restoration || (cosmodromePatrol && !cosmodromePatrolCarrierOverride), plain.Context, activityKind); err != nil {
			return err
		}
		if marsCarrierOverride {
			slog.Info("v2 applying server-selected activity launch override",
				"session_id", s.id,
				"carrier", "tower",
				"target", ActivityLaunchOverrideMarsExclusion,
				"selection", hex.EncodeToString(req.SelectionRaw),
			)
		}
		if cosmodromePatrolCarrierOverride {
			carrier := "tower"
			if directorSelectionMatches(req.SelectionRaw, venusIshtarActivity) {
				carrier = "venus-ishtar"
			}
			slog.Info("v2 applying server-selected activity launch override",
				"session_id", s.id,
				"carrier", carrier,
				"target", ActivityLaunchOverrideCosmodromePatrol,
				"selection", hex.EncodeToString(req.SelectionRaw),
			)
		}
		s.mu.Lock()
		s.towerSelected = directorSelectionMatches(req.SelectionRaw, towerActivity) && !marsCarrierOverride && !cosmodromePatrolCarrierOverride
		s.mu.Unlock()
		s.markDirectorSelection(worldMission, launchSelection)
		s.markMoonMissionSelection(moonMission)
		s.markMarsMissionSelection(marsMission)
		s.markCosmodromePatrolSelection(cosmodromePatrol)
		selection, _ := ParseDirectorSelection(req.SelectionRaw)
		if marsCarrierOverride {
			selection = marsExclusionZoneActivity
		}
		if cosmodromePatrolCarrierOverride {
			selection = cosmodromePatrolActivity
		}
		if err := s.publishResourceSelection(ctx, selection); err != nil {
			return err
		}
		if launchSelection {
			s.scheduleExternalActivityPreparation(ctx)
		}
		payload = BuildDirectorSelectionStatus(req, selection)

	default:
	}
	if len(payload) == 0 {
		payload = BuildHandleDirectorStatus(req, 1)
	}

	if err := s.sendEncrypted(ctx, MsgDirectorActivityResp, plain.Context, payload); err != nil {
		return err
	}
	if peerDialCandidate {
		s.notifyVenusPeerDial()
	}

	return nil
}

func (s *Session) canReturnVenusPeerReservation() bool {
	return s.server != nil &&
		s.server.VenusPeerReservationSequenceReady &&
		s.worldMissionSelectionActive() &&
		(s.hasDirectorPeerSetup() || s.server.RemoteHostJoinSequenceReady)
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
	if len(req.PeerRecord) == selectedAccountPeerRecordLen && s.server != nil && s.server.Registry != nil {
		if err := s.publishClientPeer(context.Background(), req.PeerRecord, s.directorPeerNameSnapshot()); err != nil {
			slog.Debug("Director peer publication rejected", "err", err)
		}
		if s.server.RemoteHostJoinSequenceReady {
			s.notifyVenusPeerDial()
		}
	}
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

// venusPeerReservationStatus advertises the local world listener's current
// identity. Peer-to-peer Tower and strike reservations use their actual hosts.
func (s *Session) venusPeerReservationStatus(req DirectorActivityRequest) ([]byte, bool) {
	host, err := s.ownedPeerWorld(context.Background())
	if err != nil {
		return nil, false
	}
	return buildDirectorReservationStatus(req, bapwire.DirectorReservation{
		Peers:         []bapwire.DirectorPeer{{Record: host.Record, Name: host.Name, UnknownField3: 1, UnknownField5: 1}},
		UnknownField2: 400,
	}), true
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
	s.mu.Lock()
	s.activityHandoffAt = time.Now()
	s.mu.Unlock()
	messages := []outboundMessage{
		outboundEncryptedMessage(MsgActivityHandoffStatus, plain.Context, status.Marshal()),
	}

	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	if s.role == "main" && s.cosmodromePatrolSelectionActive() && s.missionInstance() == nil {
		// The Director-selection-relative timer varied by more than a second in
		// otherwise identical RPCS3 runs, sometimes publishing prep before the
		// external activity socket had even logged in. The handoff request is a
		// stable semantic anchor immediately before that socket opens.
		s.scheduleExternalActivityPreparation(ctx)
	}
	return nil
}

func (s *Session) handleActivityStateReport(ctx context.Context, plain Plaintext) error {
	report, err := ParseActivityStateReport40(plain.Payload)
	if err != nil {
		return err
	}
	if report.PeerKeyLength != 0x24 {
		return fmt.Errorf("activity-state report marker = %#x, want 0x24", report.PeerKeyLength)
	}
	endpoint := s.activityWorldEndpoint(report)
	state := localActivityState(report)
	state.RewriteWorldEndpoint(endpoint)
	if s.server != nil && s.server.Store != nil {
		_ = s.server.Store.UpdateActivitySessionRuntime(ctx, s.id, "", "activity-state", "")
	}
	return s.sendEncrypted(ctx, MsgActivityState, plain.Context, state.Marshal())
}

func (s *Session) activityWorldEndpoint(report ActivityStateReport40) DemonwareSockAddr {
	endpoint := report.Address.Private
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

func localActivityState(report ActivityStateReport40) ActivityStateIPv4 {
	state := ActivityStateIPv4{
		ActivityStateCommon: bapwire.ActivityStateCommon{Report: report},
	}
	copy(state.WorldIP[:], report.Address.Private.IP[:])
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
	if s.server != nil {
		s.server.Metrics.Message("bap_"+s.role, "in")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clientIDs = append(s.clientIDs, msgID)
}

func (s *Session) recordServerMessage(msgID uint16) {
	if s.server != nil {
		s.server.Metrics.Message("bap_"+s.role, "out")
	}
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
	parentKey := uint64(defaultAccountParentKey)
	if s.server != nil && s.server.Store != nil {
		if account, _, err := s.accountProjectionState(ctx); err == nil {
			if key, err := parseHexUint64(account.ParentKeyHex); err == nil {
				parentKey = key
			}
		}
	}
	seq := s.nextResourceSeqForParent(ctx, ResourceParentInvestment, parentKey, s.peekResourceSequence())
	s.reserveResourceSequenceAfter(seq)
	return seq
}

func (s *Session) observeOutboundResourcePayload(ctx context.Context, payload []byte) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		slog.Warn("v2 bap outbound resource sequence observation failed", "session_id", s.id, "err", err)
		return
	}
	accountKey := uint64(defaultAccountParentKey)
	if s.server != nil && s.server.Store != nil {
		account, _, err := s.accountProjectionState(ctx)
		if err == nil {
			if key, err := parseHexUint64(account.ParentKeyHex); err == nil {
				accountKey = key
			}
		}
	}
	for _, parent := range list.Parents {
		s.mu.Lock()
		s.observeCharacterResourcesLocked(parent)
		if s.resourceSequences == nil {
			s.resourceSequences = map[publicResourceKey]uint32{}
		}
		key := publicResourceKey{parent.Type, parent.Key}
		if parent.Sequence < math.MaxUint32 && s.resourceSequences[key] <= parent.Sequence {
			s.resourceSequences[key] = parent.Sequence + 1
		}
		s.mu.Unlock()
		if parent.Type != ResourceParentInvestment || parent.Key != accountKey {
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
	// Allocate above every page actually sent to this client.
	s.mu.Lock()
	if s.resourceSequences == nil {
		s.resourceSequences = map[publicResourceKey]uint32{}
	}
	key := publicResourceKey{parentType, parentKey}
	if next, initialized := s.resourceSequences[key]; initialized {
		// Once initialized, advance the current parent revision.
		seed = next
	}
	if parentType == ResourceParentInvestment {
		seed = max(seed, s.nextResourceSequence)
	}
	seed = max(seed, 1)
	s.resourceSequences[key] = seed + 1
	s.mu.Unlock()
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
	sequence := s.nextResourceSeq(ctx)
	payload, err := ProjectCharacterInventory(ctx, s.server.Store, characterID, sequence)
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
	payload, err := ProjectCharacterInventory(ctx, s.server.Store, characterID, sequence)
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

func (s *Session) dispatchDebugEvent(ctx context.Context, event DebugEvent) error {
	switch event.Type {
	case "api_inventory_sync":
		return s.pushAPIInventory(ctx, event)
	case "equipment_sync":
		if s.role != "main" {
			return nil
		}
		cid, err := s.selectedCharacterID(ctx)
		if err != nil {
			return err
		}
		payload, err := BuildEquippedWeaponUpdate(ctx, s.server.Store, cid, s.nextResourceSeq(ctx))
		if err != nil {
			return err
		}
		items, err := s.server.Store.ItemsForCharacter(ctx, cid)
		if err != nil {
			return err
		}
		character, err := s.server.Store.Character(ctx, cid)
		if err != nil {
			return err
		}
		body, err := buildGameplayEquipmentBody(items, character.Class)
		if err != nil {
			return err
		}
		parentKey, characterKey, err := ownedInvestmentKeys(ctx, s.server.Store, cid)
		if err != nil {
			return err
		}
		world := ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: parentKey, Sequence: s.nextResourceSeqForParent(ctx, 0, parentKey, 1), Children: []ResourceChild{{Token: BAP7BTokenCharacterState, Key: characterKey, Body: body}}}}}
		worldPayload, err := world.MarshalPayload()
		if err != nil {
			return err
		}
		return s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), worldPayload), outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)})
	case "quest_progress_sync":
		return s.pushPersistedQuestProgress(ctx, event.Payload)
	case "quest_objective_probe":
		return s.pushQuestObjectiveProbe(ctx, event.Payload)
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
	case "item_received_bundle", "quest_update_bundle", "rahool_decryption_bundle":
		var mutation InventoryMutation
		if err := json.Unmarshal(event.Payload, &mutation); err != nil {
			return err
		}
		var token uint16
		if event.Type == "item_received_bundle" {
			token = GeneratedTokenUseRewardPackage
		}
		return s.pushInventoryMutation(ctx, mutation, token)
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
	case "grant_item", "equip_item", "move_item":
		// Inventory resource lists belong to the investment connection.
		// Publishing one on an activity stream makes the client tear it down.
		if s.role == "activity" {
			return nil
		}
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
	_, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return err
	}
	_, list, err := BuildQuestProgressionResources(ctx, s.server.Store, character.ID, 0, !req.SkipCompanionState)
	if err != nil {
		return err
	}
	messages, err := s.ownedResourceMessages(ctx, list)
	if err != nil {
		return err
	}
	for _, message := range messages {
		sent, err := ParseResourceListPayload(message.payload)
		if err != nil {
			return err
		}
		for _, parent := range sent.Parents {
			if parent.Type == ResourceParentInvestment {
				req.Sequence = parent.Sequence
			}
		}
	}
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

// DispatchAccountEvent never broadcasts an API user's changes to another
// account, including parallel main/activity connections on the same IP.
func (r *Registry) DispatchAccountEvent(ctx context.Context, account string, event DebugEvent) (map[string]any, error) {
	r.mu.RLock()
	var targets []*Session
	for _, s := range r.sessions {
		if event.Type == "quest_objective_probe" && s.role != "main" {
			continue
		}
		if s.authenticatedAccountID == account && !s.closed.Load() && (event.SessionID == "" || event.SessionID == s.id) {
			targets = append(targets, s)
		}
	}
	r.mu.RUnlock()
	result := map[string]any{"sessions": len(targets)}
	for _, s := range targets {
		if e := s.dispatchDebugEvent(ctx, event); e != nil {
			return result, e
		}
	}
	return result, nil
}
