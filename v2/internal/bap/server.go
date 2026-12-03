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
	maxPendingAuthentications            = 64
	outboundWriteTimeout                 = 15 * time.Second
	defaultGeneratedSequenceStart uint32 = 0x370
	defaultGeneratedSequenceStep  uint32 = 0x10
	defaultResourceSequenceStart  uint32 = 0x37
	directorPeerHandleSeed        uint64 = 0x02757235
	directorPeerHandleStep        uint64 = 0x43
)

type Server struct {
	clientBuild bapwire.ClientBuild
	// WorldPopulationBudget bounds local ambient demand; zero uses16 actors per scene.
	WorldPopulationBudget    int
	Changelog                *changelog.History
	Sandbox                  bool // Environment label in login notices, from -sandbox.
	Metrics                  *observability.Metrics
	RequireAuthentication    bool
	PurchasedOffersAuthority PurchasedOffersAuthority
	SharedTower              bool
	Addr                     string
	Role                     string
	ActivityEndpoint         string
	WorldHost                *worldhost.Identity
	WorldHosts               *worldhost.Directory
	WorldEndpoint            string
	ServiceLocator           string
	Store                    *db.Store
	LocalAccountBindings     map[string]string // explicit local harness IP -> DB account; not authentication
	Registry                 *Registry
	Tracer                   *FrameTracer
	MaxFrameBody             int
}

type outboundMessage struct {
	orbisPlayerAssignments      map[uint64]int32
	missionMembershipForwarded  bool
	missionMembershipOrigin     missionMembershipOrigin
	activityCompletion          *activityCompletionReceipt
	sensorWrite                 *sensorWriteReceipt
	missionPublication          *missionPublicationReceipt
	selectedPublication         *selectedAccountPublicationReceipt
	invalidateSelectedResources bool // native cache teardown; never rehydrate tombstones
	publicPeerResource          bool // already projected for another account; never rewrite as self
	peerDetailsPublication      *peerDetailsPublication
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

// guardianSessionState holds per-connection state used only by the Guardian
// intro mission, allocated lazily via Session.guardianState under Session.mu.
type guardianSessionState struct {
	sceneStarted       time.Time
	lightsStarted      time.Time
	dockStarted        time.Time
	shipContentOrdinal *int32
	dropships          map[int]*guardianDropshipState
	shipGoalReady      bool
}

// Session owns one client TCP connection's wire state, activity bindings, and
// per-connection caches.
//
// Lock-ordering hierarchy across tiers (acquire strictly increasing ranks):
//   - Tier 1: fireteamEvents (110)
//   - Tier 2: bubbleMu (210), resourcePublishMu (220), questSyncMu (240),
//     peerSendMu (250), projectionMu (260)
//   - Tier 3: mu (300) — mutable per-session state
//   - Tier 4: outboundMu (430) — leaf outbound channel send/close lock
type Session struct {
	// --- Identity & lifecycle ---
	id                     string
	role                   string
	remote                 string
	local                  string
	server                 *Server
	lifetime               context.Context // connection lifetime, independent of operation cancellation
	closed                 atomic.Bool
	authenticatedAccountID string                     // immutable after credential verification
	metricsAccountID       string                     // immutable; no identity labels are exported
	metricsActivity        string                     // protected by mu; bounded activity name
	metricsDestination     string                     // protected by mu; set after successful activity admission
	indexedAccountKey      uint64                     // protected by Registry.mu; current key in Registry.accountKeyMains
	identityCache          cachedSessionIdentity      // protected by mu; cached parsed account/character runtime keys
	announcement           announcementState          // protected by mu
	mu                     tieredMutex[rankSessionMu] // Tier 3 (rank 300): mutable per-session state (crypto, core, bubble, caches)

	// --- Transport & wire framing ---
	conn                          net.Conn
	connIndex                     int
	outbound                      chan outboundBatch
	outboundMu                    tieredRWMutex[rankSessionOutboundMu] // Tier 4 (rank 430): outbound channel send/close leaf lock
	crypto                        sessionCrypto                        // protected by mu
	cryptoReady                   bool                                 // protected by mu
	serviceToken                  [8]byte                              // protected by mu
	clientIDs                     []uint16                             // protected by mu
	serverIDs                     []uint16                             // protected by mu
	nextGeneratedSeq              uint32                               // protected by mu
	nextResourceSequence          uint32                               // protected by mu
	nextAppSequence               uint32                               // protected by mu
	generatedTokenCounts          map[uint16]int                       // protected by mu
	selectedKindCounts            map[SelectedAccountKind]int          // protected by mu
	selectedAccountLatePollStatus bool                                 // protected by mu
	bootstrapResourcePushed       bool                                 // protected by mu
	ackGateResourcePending        bool                                 // protected by mu
	ackGateSeen                   int                                  // protected by mu
	ackGateResourcesSent          bool                                 // protected by mu
	lastSenseStatus               time.Time                            // protected by mu

	// --- Director & launch flow (protected by mu) ---
	activity                       *activityInstance
	activityLaunchContext          uint32
	directorResourcePushed         bool
	directorPeerName               string
	pendingDirectorStatus20        bool
	pendingDirectorStatus20Context uint32
	pendingDirector0068            bool
	pendingDirector0068Context     uint32
	createFlowActive               bool
	pendingCreateRoster            bool
	createdCharacterID             string

	// --- Destination & shared-space state ---
	// Shared destination admission state (Tower rooms; synchronized under Registry.towerMu).
	sharedTower         *towerInstance
	sharedTowerMain     *Session                               // activity binding is immutable; main may leave/rejoin under Registry.towerMu
	sharedTowerDeparted bool                                   // prevents late activity cleanup from removing a new admission; protected by Registry.towerMu
	sharedTowerLeaving  bool                                   // native leave handshake in progress; protected by Registry.towerMu
	sharedTowerSelected bool                                   // protected by Registry.towerMu
	sharedTowerPeer     []byte                                 // protected by Registry.towerMu
	sharedTowerName     string                                 // protected by Registry.towerMu
	towerBubble         towerBubbleState                       // protected by mu (activity stream)
	towerSelected       bool                                   // protected by mu
	publicWorlds        map[publicWorldScope]*publicWorldState // protected by mu

	// --- Replication & activity streams ---
	bubbleMu               tieredMutex[rankSessionBubbleMu]          // Tier 2 (rank 210): activity-stream bubble and entity authority transitions
	resourcePublishMu      tieredMutex[rankSessionResourcePublishMu] // Tier 2 (rank 220): selected-account investment/activity resource publication and lease validation
	questSyncMu            tieredMutex[rankSessionQuestSyncMu]       // Tier 2 (rank 240): quest and inventory DB reconciliation
	projectionMu           tieredMutex[rankSessionProjectionMu]      // Tier 2 (rank 260): DB projection and outbound queue insertion order
	questConflictWarnings  sync.Map                                  // lock-free deduplication of reported character/parent conflicts
	activityServiceEntropy io.Reader                                 // optional owner entropy source; nil uses crypto/rand
	selectedCore           *selectedAccountCore                      // protected by mu
	selectedDeparture      *selectedAccountDeparture                 // protected by mu; successful leave permits only its final membership acknowledgement
	selectedCoreOwned      bool                                      // protected by mu; latched until this activity connection closes
	resourceJoin           *SelectedAccountJoin                      // protected by mu
	resourceJoinGeneration uint64                                    // protected by mu
	resourceJoinRole       SelectedAccountStreamRole                 // protected by mu
	resourceServiceOwned   bool                                      // protected by mu
	activityServiceLeases  map[string]activityServiceLease           // protected by mu
	resourceActivity       activityResourceState                     // protected by mu
	orbisOwnedPageReleases [3]string                                 // protected by resourcePublishMu; own P0/P2 pending renewal by character ID
	sensorIdle             *sensorIdlePublication                    // protected by mu; exact admitted stream ownership
	resourceSequences      map[publicResourceKey]uint32              // protected by mu; next revision after actual outbound pages
	characterResourceKeys  map[publicResourceKey]map[uint64]bool     // protected by mu; installed character rows on this connection
	publishedMissionLevels map[missionWorldLevelKey]int              // protected by mu; successfully written p0 integer levels
	missionRewardDelivery  map[string]bool                           // protected by questSyncMu; committed native transfers awaiting current inventory publication

	// --- Social & peers ---
	fireteamEvents          tieredMutex[rankSessionFireteamEvents] // Tier 1 (rank 110): subject target changes and subscription snapshots
	peerSendMu              tieredMutex[rankSessionPeerSendMu]     // Tier 2 (rank 250): outbound peer pages (resource1/2/6/7) revision and send order
	localOnlineName         string                                 // protected by mu; authenticated or explicitly bound account name
	fireteamTarget          fireteamTarget                         // protected by fireteamEvents / mu
	fireteamSubscriptions   map[uint64]bool                        // protected by mu
	publicPeers             publicPeerSelection                    // protected by resourcePublishMu
	publicJoinState         []byte                                 // protected by mu; live 808018db participation
	participationRoster     bapwire.ParticipationRoster            // protected by mu; current client report
	privateMultiplayer      privateMultiplayerState                // protected by mu; current subject/title feature lease
	publicResources         map[publicResourceKey]ResourceParent   // protected by mu; public pages 0/2 only
	publicPeerSubscriptions compactSubscriptions                   // protected by mu
	peerDetails             map[uint64]*peerDetailsSubscription    // protected by mu; bounded, including inactive sequence owners
	peerProfiles            map[uint64]*peerDetailsSubscription    // protected by mu; resource1, separate sequence owners
	peerDetailsVersion      atomic.Uint64                          // incremented on subject character/roster/equipment changes
	peerDetailsGuardHook    func()                                 // test-only hook invoked mid-guard in validPeerDetailsPublication

	// --- Legacy story/patrol compatibility (protected by mu) ---
	restorationSelected      bool
	restorationSocket        int
	restorationSent          map[string]bool
	cosmodromePatrolSelected bool
	guardian                 *guardianSessionState // allocated lazily via guardianState() for Guardian intro only
}

// Caller holds s.mu.
func (s *Session) guardianState() *guardianSessionState {
	if s.guardian == nil {
		s.guardian = &guardianSessionState{}
	}
	return s.guardian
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

type cachedSessionIdentity struct {
	populated    bool
	accountID    string
	accountKey   uint64
	characterID  string
	characterKey uint64
}

type Registry struct {
	missionMu                 tieredMutex[rankRegistryMissionMu] // Tier 1 (rank 100): Authenticated pending fireteam reservations and cold facade adoption.
	matchmaker                strikeMatchmaker
	towerMu                   tieredMutex[rankRegistryTowerMu] // Tier 2 (rank 270): Shared Tower room list and session Tower bindings.
	towers                    []*towerInstance                 // creation order; first available room wins
	mu                        tieredRWMutex[rankRegistryMu]    // Tier 4 (rank 420): Leaf lock for session registration, account clocks, peer publications.
	sessions                  map[string]*Session
	mainSessions              map[string]map[string]*Session
	accountKeyMains           map[uint64]map[string]*Session // account runtime key -> sessionID -> main *Session
	unindexedMains            map[string]*Session            // main sessions whose accountKey has not yet been populated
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
	session.mu.Lock()
	cachedKey := session.identityCache.accountKey
	session.mu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sessions == nil {
		r.sessions = make(map[string]*Session)
	}
	r.sessions[session.id] = session
	if session.role == "main" {
		if r.mainSessions == nil {
			r.mainSessions = make(map[string]map[string]*Session)
		}
		key := session.mainBindingKey()
		if r.mainSessions[key] == nil {
			r.mainSessions[key] = make(map[string]*Session)
		}
		r.mainSessions[key][session.id] = session
		r.setMainAccountKeyLocked(session, cachedKey)
	}
}

func (r *Registry) setMainAccountKeyLocked(session *Session, accountKey uint64) {
	if old := session.indexedAccountKey; old != 0 {
		if bucket := r.accountKeyMains[old]; bucket != nil {
			delete(bucket, session.id)
			if len(bucket) == 0 {
				delete(r.accountKeyMains, old)
			}
		}
	}
	delete(r.unindexedMains, session.id)
	session.indexedAccountKey = accountKey
	if accountKey == 0 {
		if r.unindexedMains == nil {
			r.unindexedMains = make(map[string]*Session)
		}
		r.unindexedMains[session.id] = session
		return
	}
	if r.accountKeyMains == nil {
		r.accountKeyMains = make(map[uint64]map[string]*Session)
	}
	if r.accountKeyMains[accountKey] == nil {
		r.accountKeyMains[accountKey] = make(map[string]*Session)
	}
	r.accountKeyMains[accountKey][session.id] = session
}

func (r *Registry) indexMainAccountKey(session *Session, accountKey uint64) {
	if r == nil || session == nil || session.role != "main" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sessions[session.id] != session {
		return
	}
	if session.indexedAccountKey == accountKey && (accountKey != 0 || r.unindexedMains[session.id] == session) {
		return
	}
	r.setMainAccountKeyLocked(session, accountKey)
}

// candidateMainsForAccountKey returns live main sessions indexed under
// accountKey plus any main sessions whose identity cache has not yet been
// populated (e.g., white-box unit test fixtures). Callers still verify
// authoritative DB state on the returned candidate(s) rather than scanning
// every unrelated logged-in session.
func (r *Registry) candidateMainsForAccountKey(accountKey uint64) []*Session {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	indexed := r.accountKeyMains[accountKey]
	out := make([]*Session, 0, len(indexed)+len(r.unindexedMains))
	for _, session := range indexed {
		if !session.closed.Load() {
			out = append(out, session)
		}
	}
	for _, session := range r.unindexedMains {
		if !session.closed.Load() {
			out = append(out, session)
		}
	}
	return out
}

func (r *Registry) unregister(id string) {
	r.mu.Lock()
	session := r.sessions[id]
	delete(r.sessions, id)
	var mains []*Session
	if session != nil {
		key := session.mainBindingKey()
		if session.role == "main" {
			delete(r.mainSessions[key], id)
			if len(r.mainSessions[key]) == 0 {
				delete(r.mainSessions, key)
			}
			delete(r.unindexedMains, id)
			if old := session.indexedAccountKey; old != 0 {
				if bucket := r.accountKeyMains[old]; bucket != nil {
					delete(bucket, id)
					if len(bucket) == 0 {
						delete(r.accountKeyMains, old)
					}
				}
				session.indexedAccountKey = 0
			}
		} else {
			for _, main := range r.mainSessions[key] {
				mains = append(mains, main)
			}
		}
	}
	r.mu.Unlock()
	if session != nil {
		session.departMissionTransport()
	}
	for _, main := range mains {
		main.mu.Lock()
		delete(main.activityServiceLeases, id)
		main.mu.Unlock()
	}
	if session != nil && session.role == "main" {
		session.mu.Lock()
		session.activityServiceLeases = nil
		session.mu.Unlock()
	}
}

func (r *Registry) Sessions() []SessionInfo {
	r.mu.RLock()
	sessions := make([]*Session, 0, len(r.sessions))
	for _, session := range r.sessions {
		sessions = append(sessions, session)
	}
	r.mu.RUnlock()
	out := make([]SessionInfo, 0, len(sessions))
	for _, session := range sessions {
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

	pending := make(chan struct{}, maxPendingAuthentications)
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		if !s.RequireAuthentication {
			go s.handleConn(ctx, conn)
			continue
		}
		select {
		case pending <- struct{}{}:
			go s.handleAdmittedConn(ctx, conn, func() { <-pending })
		default:
			_ = conn.Close()
		}
	}
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn) {
	s.handleAdmittedConn(ctx, conn, func() {})
}

func (s *Server) handleAdmittedConn(ctx context.Context, conn net.Conn, releaseAdmission func()) {
	release := sync.OnceFunc(releaseAdmission)
	defer release()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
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
		view, err := s.Store.WithAccount(ctx, account.AccountID)
		if err != nil {
			_ = conn.Close()
			return
		}
		view, err = view.WithClientBuild(account.Build)
		if err != nil {
			_ = conn.Close()
			return
		}
		bound := *s
		bound.Store = view
		bound.clientBuild = account.Build
		s = &bound
		authenticatedLogin = &frame
		authenticatedAccountID = account.AccountID
		s.Metrics.Auth("bap", "success")
	}

	release()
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
		lifetime: ctx, authenticatedAccountID: authenticatedAccountID,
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
		defer s.Tracer.RetireConnection(session.connIndex)
	}
	if s.Store != nil {
		account, character, err := s.selectedAccount(ctx)
		if errors.Is(err, sql.ErrNoRows) && account.ID != "" {
			err = nil
		}
		if errors.Is(err, sql.ErrNoRows) && account.ID == "" {
			account, err = s.Store.EnsureDefaultAccount(ctx)
		}
		if err != nil {
			slog.Warn("BAP account selection failed", "session_id", session.id, "err", err)
			_ = conn.Close()
			return
		}
		view, err := s.Store.WithAccount(ctx, account.ID)
		if err != nil {
			_ = conn.Close()
			return
		}
		bound := *s
		bound.Store = view
		s = &bound
		session.server = s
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
	var checkpointExpiry *checkpointAuxiliaryExpiry
	defer func() {
		session.closed.Store(true)
		// Release blocked writers and foreign publishers before taking retirement locks.
		cancel()
		_ = conn.Close()
		session.mu.Lock()
		session.stopSensorIdle()
		if session.selectedCore != nil {
			session.selectedCore.Publication.stopScheduling()
			session.releasePublicSceneClaims(session.selectedCore)
		}
		session.mu.Unlock()
		if checkpointExpiry != nil {
			// Expiry preserves only the primary operation. This closed manager's
			// core, reservations, sensors and publication receipts are retired.
			session.retireSelectedAccountCoreIfOwned(nil, 0)
		}
		session.closeMissionCheckpoint(checkpointExpiry)
		session.closeFireteamTarget()
		revokeCtx, revokeCancel := context.WithTimeout(context.Background(), 3*time.Second)
		session.revokeOwnedPeerDetails(revokeCtx)
		revokeCancel()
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
	go func() {
		session.writer(ctx)
		cancel()
		// A failed writer cannot leave admission timers queueing to an
		// abandoned consumer while the read loop waits for another packet.
		_ = conn.Close()
	}()

	if authenticatedLogin != nil {
		if err := session.handleFrame(ctx, *authenticatedLogin); err != nil {
			return
		}
	}
	for {
		frame, err := ReadFrame(conn, s.MaxFrameBody)
		if err != nil {
			checkpointExpiry = session.captureCheckpointAuxiliaryExpiry(ctx, err)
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
		instanceID = s.activity.instanceID()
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

// writeMessages preserves batch ordering and commits receipts only after every
// byte was written. TCP does not make a batch atomic at the receiver.
func (s *Session) writeMessages(messages []outboundMessage) (writeErr error) {
	var missionJoin *missionJoinWireState
	// Once every byte is written the receipts are committed. A later observer
	// failure is still reported, but must not roll back delivered state.
	committed := false
	defer func() {
		if writeErr != nil && !committed {
			s.failMissionJoinWireRows(missionJoin)
			for _, message := range messages {
				s.failSelectedAccountPublication(message.selectedPublication)
				s.finishSensorWrite(message.sensorWrite, false)
			}
		}
	}()
	if len(messages) == 0 {
		return nil
	}
	var groupRows []SelectedAccountResponse
	var groupRowIndices []int
	for index := range messages {
		message := &messages[index]
		if message.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			return err
		}
		row.missionMembershipForwarded = message.missionMembershipForwarded
		row.orbisPlayerAssignments = message.orbisPlayerAssignments
		row.missionMembershipOrigin = message.missionMembershipOrigin
		row.selectedPublication = message.selectedPublication
		row.missionPublication = message.missionPublication
		groupRows = append(groupRows, row)
		groupRowIndices = append(groupRowIndices, index)
	}
	if err := s.prepareMissionGroupSensorRows(groupRows); err != nil {
		return err
	}
	missionJoin, err := s.prepareMissionJoinWireRows(groupRows)
	if err != nil {
		return err
	}
	groupCore, err := s.prepareMissionMembershipWireRows(groupRows)
	if err != nil {
		return err
	}
	for index, row := range groupRows {
		if s.server != nil && s.server.clientBuild == bapwire.ClientBuildOrbis56578 {
			switch row.RowKind {
			case SASensorAuthUpdate:
				row.Body, err = orbisSensorAuthorityWithPlayerWords(row.Body, row.orbisPlayerAssignments)
			case SAIncident:
				row.Body, err = toOrbisIncident.translate(row.Body)
			}
			if err != nil {
				return err
			}
		}
		messages[groupRowIndices[index]].payload = row.Marshal()
	}
	wires := make([][]byte, 0, len(messages))
	totalLen := 0
	for _, msg := range messages {
		if !s.validPeerDetailsPublication(context.Background(), msg.peerDetailsPublication) {
			// An obsolete standalone observation is not a transport failure. No
			// encryption or write occurred, and its receipt remains unwritten.
			if len(messages) == 1 && msg.msgID == MsgResourceList && msg.publicPeerResource && msg.peerDetailsPublication != nil {
				return nil
			}
			return fmt.Errorf("public peer page lost its owner in a compound batch")
		}
		if err := s.validateSelectedAccountPublication(msg.selectedPublication); err != nil {
			return err
		}
		if err := s.validateActivityCompletion(msg.activityCompletion); err != nil {
			return err
		}
		if err := s.validateMissionPublication(msg.missionPublication); err != nil {
			// A queued peer snapshot becomes obsolete when its exact recipient
			// leaves or rejoins. Drop only this standalone cached observation;
			// other output and receipts must retain their normal failure path.
			if errors.Is(err, errStoryStreamPending) && len(messages) == 1 && len(groupRows) == 1 &&
				groupRows[0].RowKind == SAReplicateMembership && msg.missionMembershipForwarded &&
				msg.missionMembershipOrigin == missionMembershipPeerSnapshot && msg.missionPublication != nil &&
				(missionJoin == nil || !missionJoin.newBaseline) &&
				msg.selectedPublication == nil && msg.activityCompletion == nil && msg.sensorWrite == nil {
				return nil
			}
			return err
		}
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
	if err := s.conn.SetWriteDeadline(time.Now().Add(outboundWriteTimeout)); err != nil {
		return err
	}
	defer s.conn.SetWriteDeadline(time.Time{})
	if _, err := io.Copy(s.conn, bytes.NewReader(transportPayload)); err != nil {
		return err
	}
	committed = true
	s.commitMissionMembershipWireRows(groupCore, groupRows)
	s.commitMissionJoinWireRows(missionJoin, groupRows)
	for _, msg := range messages {
		if msg.peerDetailsPublication != nil {
			msg.peerDetailsPublication.written.Store(true)
		}
		s.commitActivityCompletion(msg.activityCompletion)
		s.finishSensorWrite(msg.sensorWrite, true)
		s.commitMissionPublication(msg.missionPublication)
		s.commitSelectedAccountPublication(msg.selectedPublication)
		if msg.msgID == MsgResourceList {
			s.observePublishedMissionLevels(msg.payload)
		}
		s.recordServerMessage(msg.msgID)
		if s.server != nil && s.server.Tracer != nil && s.connIndex >= 0 {
			s.server.Tracer.RecordFrame(s.connIndex, "server_to_client", int(msg.frameKind), msg.msgID, msg.context, msg.payload)
		}
		slog.Debug("v2 bap message sent",
			"session_id", s.id,
			"id", fmt.Sprintf("0x%04x", msg.msgID),
			"context", msg.context,
			"payload_len", len(msg.payload),
			"frame_kind", msg.frameKind,
		)
	}
	if len(groupRows) != 0 {
		s.observeMissionGroupWorldResponses(groupRows)
		if err := s.observeMissionGroupResponses(context.Background(), groupRows); err != nil {
			return err
		}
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
	case <-s.connectionDone():
		return net.ErrClosed
	case err := <-done:
		return err
	}
}

func (s *Session) enqueueBatchInternal(ctx context.Context, batch []outboundMessage, done chan error) error {
	// Keep DB projection and queue insertion in the same order across senders.
	s.projectionMu.Lock()
	defer s.projectionMu.Unlock()
	return s.enqueueBatchLocked(ctx, batch, done)
}

// Caller holds projectionMu; no session lock may be held while queueing.
func (s *Session) enqueueBatchLocked(ctx context.Context, batch []outboundMessage, done chan error) (enqueueErr error) {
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
			if !msg.publicPeerResource {
				s.observeOutboundResourcePayload(ctx, msg.payload)
				if err := s.observePublicResources(msg.payload); err != nil {
					return err
				}
			}
		}

		msg.payload = append([]byte(nil), msg.payload...)
		copied[i] = msg
	}
	receipt := s.captureSensorWrite(copied)
	defer func() {
		if enqueueErr != nil {
			s.rejectSensorWrite(receipt)
		}
	}()
	s.outboundMu.RLock()
	defer s.outboundMu.RUnlock()
	if s.closed.Load() {
		return net.ErrClosed
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.connectionDone():
		return net.ErrClosed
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
	slog.Debug("v2 bap clear message",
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
		if s.cryptoReady {
			return fmt.Errorf("duplicate session login")
		}
		var keys bapwire.TokenKeys
		token, err := loginCredential(plain.Payload)
		if err != nil {
			return err
		}
		if s.server.RequireAuthentication || len(token) == 32 {
			if s.server.Store == nil {
				return fmt.Errorf("login database unavailable")
			}
			keys, err = s.server.Store.LoginTokenKeys(ctx, token)
			if err != nil {
				return err
			}
		} else {
			// Only the explicitly insecure/offline protocol harness can omit
			// a SignOn credential. Live authenticated connections never use it.
			copy(keys.Key[:], retailBAPTokenKey)
			copy(keys.MACKey[:], retailBAPTokenMACKey)
		}
		plaintext, record, err := bapwire.NewSessionRecord(keys)
		if err != nil {
			return err
		}
		response := statusProtobuf(StatusOK, record)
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
	slog.Debug("v2 bap encrypted message",
		"session_id", s.id,
		"id", fmt.Sprintf("0x%04x", plain.ID),
		"context", plain.Context,
		"payload_len", len(plain.Payload),
	)
	switch plain.ID {
	case MsgServiceSelectRequest:
		selection := s.ownedActivitySelection()
		if s.role == "activity" && usesSelectedAccountCore(selection) {
			request, err := parseServiceSelectRequestForBuild(plain.Payload, s.server.clientBuild)
			if err != nil {
				return err
			}
			if err := s.issueActivityServiceLease(&request); err != nil {
				return err
			}
			if isSharedSocialDestination(selection) {
				s.bindTowerStream()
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
		names, err := ParseIdentityLookupNames(plain.Payload)
		if err != nil {
			return err
		}
		account, _, err := s.accountProjectionState(ctx)
		if err != nil {
			return err
		}
		parentKey, err := parseHexUint64(account.ParentKeyHex)
		if err != nil {
			return err
		}
		// Without the shared Tower this server knows only the caller. Answer
		// every entry; a named peer other than the caller has no identity here.
		s.mu.Lock()
		self := s.localOnlineName
		s.mu.Unlock()
		keys := make([]uint64, len(names))
		for i, name := range names {
			if self == "" || name == self {
				keys[i] = parentKey
			}
		}
		payload := NewIdentityLookupStatus(plain.Payload, keys...).Marshal()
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
		released, err := s.releaseOrbisOwnedPage(ctx, plain.Payload)
		if err != nil {
			return err
		}
		if !released {
			s.unsubscribePublicPeer(plain.Payload)
		}
		if err := s.unsubscribePeerDetails(ctx, plain.Payload); err != nil {
			return err
		}
		return s.sendEncryptedStatus(ctx, 0x0f, plain.Context, StatusOK)
	case 0x12:
		return s.handleClientConfig12(ctx, plain)
	case MsgPurchasedOffersRequest:
		return s.handlePurchasedOffers(ctx, plain)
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

func (s *Session) handleBootstrapResourceGate(ctx context.Context, plain Plaintext) error {
	if err := s.sendEncryptedStatus(ctx, 0x0d, plain.Context, StatusOK); err != nil {
		return err
	}
	if handled, err := s.subscribeFireteamTarget(ctx, plain.Payload); handled || err != nil {
		return err
	}
	if handled, err := s.subscribePeerDetails(ctx, plain.Payload); handled || err != nil {
		return err
	}
	if handled, err := s.subscribePeerPage(ctx, plain.Payload, ResourceParentProfile); handled || err != nil {
		return err
	}
	if handled, err := s.sendPublicPeerResources(ctx, plain); handled || err != nil {
		return err
	}
	if handled, err := s.renewOrbisOwnedPage(ctx, plain.Payload); handled || err != nil {
		return err
	}
	if err := s.noteGeneratedAckGate(ctx); err != nil {
		return err
	}
	request, err := ParseResourceSubscriptionRequest(plain.Payload)
	if err != nil || s.role != "main" || s.server == nil || s.server.Store == nil {
		return nil
	}
	account, _, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	want := ResourceSubscriptionRequest{ParentKind: uint8(ResourceParentInvestment), ParentKey: key}
	if request != want || !s.consumeBootstrapResourcePush() {
		return nil
	}
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	payload, err := accountInvestmentForBuild(ctx, s.server.Store, account, 0, resourceSequence, s.server.clientBuild, s.privateMultiplayerValue(time.Now()))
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
	if token == GeneratedTokenItemStateFlags {
		return s.handleItemStateFlags(ctx, plain)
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
		case GeneratedTokenUseItem:
			if req, ok := ParseUseItemRequest(plain.Payload); ok {
				slog.Debug("v2 generated item-use request",
					"session_id", s.id,
					"context", plain.Context,
					"item_key", fmt.Sprintf("0x%016x", req.ItemKey),
					"tail", fmt.Sprintf("0x%x", req.Tail))
			}
		case GeneratedTokenSelectCharacter:
			if req, ok := ParseSelectCharacterRequest(plain.Payload); ok {
				if err := s.selectCharacterByRuntimeKey(ctx, req.CharacterKey); err != nil {
					return err
				}
				if err := s.pushInitialCharacterInventory(ctx); err != nil {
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
	case GeneratedTokenUseItem:
		return s.handleItemUse(ctx, plain)
	case GeneratedTokenQuestProgression:
		return s.handleQuestVendorReward(ctx, plain)
	case GeneratedTokenVendorPurchase:
		return s.handleVendorPurchase(ctx, plain)
	case GeneratedTokenTalentNodeUpgrade, GeneratedTokenTalentNodeSwitch:
		return s.handleTalentNodeUpgrade(ctx, plain)
	case GeneratedTokenLootPickup:
		return s.handleQuestLootPickup(ctx, plain)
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
		Class:               req.Class,
		Race:                req.Race,
		Gender:              req.Gender,
		AppearanceJSON:      db.AppearanceJSONFromRawCreatePayload(req.Class, req.Race, req.Gender, req.RawBody),
		OrbisNativeDefaults: s.activityBuild() == bapwire.ClientBuildOrbis56578,
	})
	if err != nil {
		return err
	}
	s.markCreateFlow(created.Character.ID)
	s.invalidateCachedCharacter()
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	payload, err := s.projectCreatedCharacterResources(ctx, created.Character.ID, resourceSequence)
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

// noteGeneratedAckGate retains the historical two-request publication gate.
// ResourceSubscriptionRequest preserves distinct kind/key pairs; this count
// does not yet track their identity or duplicates. Native readiness semantics
// remain unrecovered (notes/server-workaround-research.md).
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

func (s *Session) handleClientConfig12(ctx context.Context, plain Plaintext) error {
	if context20, ok := s.consumePendingDirectorStatus20(); ok {
		// Preserve the observed publication order. Batching does not guarantee
		// atomic receipt over TCP; the native reason for this deferral remains
		// unresolved and a replacement must also tolerate segmented delivery.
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
		batch = append(batch, outboundEncryptedMessage(0x13, plain.Context, BuildClientConfigResponse13(plain.Payload)))
		return s.enqueueBatch(ctx, batch)
	}
	return s.sendEncrypted(ctx, 0x13, plain.Context, BuildClientConfigResponse13(plain.Payload))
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

func (s *Session) markDirectorSelection(launchSelection bool) {
	s.mu.Lock()
	// A subtype-4 request with an actual activity selector starts a fresh
	// launch transition. Empty subtype-4 requests also occur while entering
	// orbit; arming post-selection resources for those sends the launch
	// resources too early and the client rejects the transition.
	if launchSelection {
		s.directorResourcePushed = true
	}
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
	defer func() {
		if handleErr == nil {
			if err := s.resumePendingMissionPublications(ctx); err != nil && !errors.Is(err, errStoryStreamPending) {
				handleErr = err
			}
			s.mu.Lock()
			if core := s.selectedCore; core != nil && (core.Publication.loadPending() || core.Publication.startup || core.Publication.entry) {
				s.scheduleSelectedAccountPublication(ctx, core)
			}
			s.mu.Unlock()
		}
	}()
	req, err := ParseSelectedAccountRequest(plain.Payload)
	if err != nil {
		return err
	}
	if s.server != nil && s.server.clientBuild == bapwire.ClientBuildOrbis56578 {
		switch req.Kind {
		case SAKind06:
			req, err = normalizeOrbisSenseRequest(req)
		case SAIncident:
			req.Body, err = fromOrbisIncident.translate(req.Body)
		}
		if err != nil {
			slog.Debug("ignoring unsupported Orbis report", "kind", req.Kind, "error", err)
			return nil
		}
	}
	if handled, err := s.handleDepartedSelectedAccountTail(req); handled {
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

func selectedAccountResponseBatch(responses []SelectedAccountResponse) []outboundMessage {
	batch := make([]outboundMessage, 0, len(responses))
	for _, response := range responses {
		message := outboundEncryptedMessage(MsgSelectedAccountResp, response.Context, response.Marshal())
		message.missionPublication = response.missionPublication
		message.orbisPlayerAssignments = response.orbisPlayerAssignments
		message.selectedPublication = response.selectedPublication
		message.missionMembershipForwarded = response.missionMembershipForwarded
		message.missionMembershipOrigin = response.missionMembershipOrigin
		batch = append(batch, message)
	}
	return batch
}

func (s *Session) observeSelectedAccountResponses(responses []SelectedAccountResponse) {
	var batchRevision uint32
	for _, response := range responses {
		if response.RowKind == SAReplicateMembership {
			if membership, ok := decodeTowerMembership(response.Body); ok {
				batchRevision = max(batchRevision, membership.Revision)
			}
		}
	}
	for _, response := range responses {
		s.mu.Lock()
		core := s.selectedCore
		stale := core != nil && batchRevision != 0 && batchRevision < core.Membership.Revision &&
			(response.RowKind == SAReplicateMembership || response.RowKind == SAGlobalActivityState || response.RowKind == 2)
		if !stale {
			if core != nil && response.RowKind == SAReplicateMembership {
				if membership, ok := decodeTowerMembership(response.Body); ok {
					core.mergeMembership(membership)
				}
			}
			if core != nil {
				s.towerBubble.admittedGroup = true
				s.towerBubble.localGroup = -1
				if slot, ok := core.localMembershipGroup(); ok {
					s.towerBubble.localGroup = slot
				}
			}
			s.restorationWire().observe(response)
		}
		s.mu.Unlock()
		s.observeSharedTower(response)
	}
}

func (s *Session) sendSelectedAccountResponsesAndWait(ctx context.Context, responses []SelectedAccountResponse) error {
	return s.enqueueSelectedAccountResponsesAndWait(ctx, responses, true)
}

func (s *Session) enqueueSelectedAccountResponsesAndWait(ctx context.Context, responses []SelectedAccountResponse, observeBeforeWrite bool) error {
	if len(responses) == 0 {
		return nil
	}
	done := make(chan error, 1)
	s.projectionMu.Lock()
	s.reconcileImmediateSelectedAccountResponses(responses)
	if err := s.prepareImmediateActivityEntryReceipts(ctx, responses); err != nil {
		s.projectionMu.Unlock()
		return err
	}
	if observeBeforeWrite {
		s.observeSelectedAccountResponses(responses)
	}
	err := s.enqueueBatchLocked(ctx, selectedAccountResponseBatch(responses), done)
	s.projectionMu.Unlock()
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.connectionDone():
		return net.ErrClosed
	case err := <-done:
		return err
	}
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
	req, err := ParseDirectorActivityRequestForBuild(plain.Payload, s.activityBuild())
	if err != nil {
		return err
	}
	if req.Subtype == DirectorActivitySubtypeDirectorSelection {
		if len(req.SelectionRaw) != 0 {
			if _, err := ParseDirectorSelection(req.SelectionRaw); err != nil {
				return err
			}
		}
		if hash, kind, ok := directorActivityHash(req.SelectionRaw); ok && isStrikeActivityType(kind) {
			// Matchmaking is reusable, but a strike also needs its own world
			// admission profile. Never silently launch the Tower fallback here.
			selection, _ := ParseDirectorSelection(req.SelectionRaw)
			definition, definitionErr := activityDefinitionForBuild(selection, s.activityBuild())
			if definitionErr != nil || definition.Catalog == "" || definition.Adapter == nil {
				return fmt.Errorf("unsupported strike activity %d: world admission profile unavailable", hash)
			}
		}
	}
	var payload []byte
	sharedPayload := s.towerDirector(req)
	if match := s.matchmakingDirector(req); len(match) != 0 {
		sharedPayload = match
	}
	switch req.Subtype {
	case DirectorActivitySubtypePeerReservation:
		if len(sharedPayload) != 0 {
			payload = sharedPayload
			break
		}

		if len(payload) == 0 {
			payload = BuildNoPeerDirectorStatus(req)
		}
	case DirectorActivitySubtypePeerSetup:
		handle := s.directorPeerSetupStatusHandle(req)
		s.noteDirectorPeerSetup(req)
		payload = BuildHandleDirectorStatus(req, handle)
	case DirectorActivitySubtypePeerSetupRelease:
		// Subtype3 releases the existing peer-setup handle. Its status uses
		// an empty field5; the matching native reply clears that handle.
		payload = BuildPeerSetupReleaseDirectorStatus(req)
	case DirectorActivitySubtypeDirectorSelection:
		launchSelection := len(req.SelectionRaw) > 0
		selection, _ := ParseDirectorSelection(req.SelectionRaw)
		definition := activityDefinitions[selection]
		kind := definition.Kind
		s.mu.Lock()
		s.restorationSelected = definition.StoryProtocol && (selection.ActivityType == directorActivityTypeStory || isStrikeActivityType(selection.ActivityType))
		s.towerSelected = definition.isSharedSocialDestination()
		s.mu.Unlock()
		selected := definition.Catalog != ""
		if kind == "guardian-intro" {
			selected = selected && s.guardianIntro(ctx)
		}
		if err := s.selectMissionInstance(ctx, selected, plain.Context, selection); err != nil {
			return err
		}
		s.markDirectorSelection(launchSelection)
		s.markCosmodromePatrolSelection(kind == "cosmodrome-patrol")

		if err := s.publishResourceSelection(ctx, selection); err != nil {
			return err
		}

		payload = BuildDirectorSelectionStatusForBuild(req, selection, s.activityBuild())

	default:
	}
	if len(payload) == 0 {
		payload = BuildHandleDirectorStatus(req, 1)
	}

	if err := s.sendEncrypted(ctx, MsgDirectorActivityResp, plain.Context, payload); err != nil {
		return err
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

func (s *Session) noteDirectorPeerSetup(req DirectorActivityRequest) {
	s.mu.Lock()
	if req.PeerName != "" {
		s.directorPeerName = req.PeerName
	}
	s.mu.Unlock()
	if len(req.PeerRecord) == selectedAccountPeerRecordLen && s.server != nil && s.server.Registry != nil {
		if err := s.publishClientPeer(context.Background(), req.PeerRecord, s.directorPeerNameSnapshot()); err != nil {
			slog.Debug("Director peer publication rejected", "err", err)
		}
	}
}

func (s *Session) directorPeerNameSnapshot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.directorPeerName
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
	messages := []outboundMessage{
		outboundEncryptedMessage(MsgActivityHandoffStatus, plain.Context, status.Marshal()),
	}

	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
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
	payload := plain.Payload
	if s.server.clientBuild == bapwire.ClientBuildOrbis56578 && plain.ID == MsgPurchasedOffersRequest {
		payload = purchasedOffersTracePayload(payload)
	}
	s.server.Tracer.RecordFrame(s.connIndex, "client_to_server", int(frameKind), plain.ID, plain.Context, payload)
}

// Snapshots expose recent traffic; lifetime totals belong to the metrics counters.
const messageHistoryLimit = 256

func appendMessageHistory(history []uint16, id uint16) []uint16 {
	if len(history) == messageHistoryLimit {
		copy(history, history[1:])
		history = history[:messageHistoryLimit-1]
	}
	return append(history, id)
}

func (s *Session) recordClientMessage(msgID uint16) {
	if s.server != nil {
		s.server.Metrics.Message("bap_"+s.role, "in")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clientIDs = appendMessageHistory(s.clientIDs, msgID)
}

func (s *Session) recordServerMessage(msgID uint16) {
	if s.server != nil {
		s.server.Metrics.Message("bap_"+s.role, "out")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.serverIDs = appendMessageHistory(s.serverIDs, msgID)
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

func (s *Session) nextResourceSeq(ctx context.Context) (uint32, error) {
	account, _, err := s.accountProjectionState(ctx)
	if err != nil {
		return 0, err
	}
	parentKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return 0, err
	}
	seq := s.nextResourceSeqForParent(ctx, ResourceParentInvestment, parentKey, s.peekResourceSequence())
	s.reserveResourceSequenceAfter(seq)
	return seq, nil
}

func (s *Session) observeOutboundResourcePayload(ctx context.Context, payload []byte) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		slog.Warn("v2 bap outbound resource sequence observation failed", "session_id", s.id, "err", err)
		return
	}
	var accountKey uint64
	if s.server != nil && s.server.Store != nil {
		account, err := s.server.Store.CurrentAccount(ctx)
		if err != nil {
			slog.Warn("outbound resource account unavailable", "session_id", s.id, "err", err)
			return
		}
		accountKey, err = parseHexUint64(account.ParentKeyHex)
		if err != nil {
			slog.Warn("outbound resource account key invalid", "session_id", s.id, "err", err)
			return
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
			var oldDetails peerDetailsCharacterLifetime
			if s.role == "main" {
				oldDetails = s.detailsCharacterLifetime(ctx)
			}
			if err := s.server.Store.SelectCharacter(ctx, character.ID); err != nil {
				return err
			}
			s.invalidateCachedCharacter()
			if s.role == "main" {
				// A successful C01f8 ends the old character's cleanup window,
				// including when the client selects that same character again.
				s.resourcePublishMu.Lock()
				s.orbisOwnedPageReleases = [3]string{}
				s.mu.Lock()
				if s.resourceActivity.CharacterDeselected {
					s.resourceActivity = activityResourceState{
						Generation: s.resourceActivity.Generation + 1,
						Activity:   bapwire.ActivitySelection{ActivityIndex: -1, Unknown02: -1},
					}
				}
				s.mu.Unlock()
				s.resourcePublishMu.Unlock()
				newDetails := s.detailsCharacterLifetime(ctx)
				// Reconnect evaluates persisted conditions and repairs complete steps.
				// The following login snapshot remains a read-only projection.
				s.questSyncMu.Lock()
				_, _, err := s.reconcileCurrentQuestState(ctx, character.AccountID, character.ID)
				s.questSyncMu.Unlock()
				if oldDetails != newDetails {
					s.revokeCharacterPeerDetails(ctx, oldDetails)
				}
				return err
			}
			return nil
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
	return s.pushConstructedCharacterInventory(ctx, "")
}

func (s *Session) pushInitialCharacterInventory(ctx context.Context) error {
	return s.pushInvestmentSnapshot(ctx, "", true)
}

func (s *Session) pushConstructedCharacterInventory(ctx context.Context, characterID string) error {
	return s.pushInvestmentSnapshot(ctx, characterID, false)
}

func (s *Session) pushInvestmentSnapshot(ctx context.Context, characterID string, initialize bool) error {
	if strings.TrimSpace(characterID) == "" {
		var err error
		characterID, err = s.selectedCharacterID(ctx)
		if err != nil {
			return err
		}
	}
	if err := s.server.Store.DeliverPendingStackAwards(ctx, characterID); err != nil {
		return err
	}
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	var payload []byte
	if s.server.clientBuild == bapwire.ClientBuildOrbis56578 {
		payload, err = orbisSelectedInvestment(ctx, s.server.Store, characterID, sequence, s.privateMultiplayerValue(time.Now()))
	} else {
		payload, err = BuildCharacterInvestmentResources(ctx, s.server.Store, characterID, sequence, initialize)
	}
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
		slog.Debug("v2 bap sending constructed inventory resource",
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
	case "api_inventory_sync", "equipment_sync":
		return s.pushAPIInventory(ctx, event)
	case "quest_progress_sync":
		return s.pushPersistedQuestProgress(ctx, event.Payload)
	case "inventory_resource_constructed":
		var req struct {
			CharacterID string `json:"character_id"`
		}
		if err := json.Unmarshal(event.Payload, &req); err != nil {
			return err
		}
		return s.pushConstructedCharacterInventory(ctx, req.CharacterID)
	case "item_received_bundle", "quest_update_bundle":
		var mutation InventoryMutation
		if err := json.Unmarshal(event.Payload, &mutation); err != nil {
			return err
		}

		return s.pushInventoryMutation(ctx, mutation)
	case "quest_progression_bundle":
		var req struct {
			Marker             string `json:"marker"`
			Sequence           uint32 `json:"sequence"`
			SkipCompanionState bool   `json:"skip_companion_state"`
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
	Marker             string `json:"marker"`
	Sequence           uint32 `json:"sequence"`
	SkipCompanionState bool   `json:"skip_companion_state"`
}) error {
	_, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return err
	}
	_, list, err := BuildQuestProgressionResourcesForBuild(ctx, s.server.Store, character.ID, 0, !req.SkipCompanionState, s.activityBuild())
	if err != nil {
		return err
	}
	messages, err := s.ownedResourceMessages(ctx, list)
	if err != nil {
		return err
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

// DispatchAccountEvent never broadcasts an API user's changes to another
// account, including parallel main/activity connections on the same IP.
func (r *Registry) DispatchAccountEvent(ctx context.Context, account string, event DebugEvent) (map[string]any, error) {
	r.mu.RLock()
	var targets []*Session
	for _, s := range r.sessions {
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

// A nil lifetime is permitted for detached codec/test sessions. Live sessions
// always carry the recipient connection lifetime, independent of the publisher.
func (s *Session) connectionDone() <-chan struct{} {
	if s.lifetime == nil {
		return nil
	}
	return s.lifetime.Done()
}
