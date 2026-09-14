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

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/observability"
)

const (
	defaultServiceSelectLocator          = "Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431"
	moonDarkBeyondServiceSelectLocator   = "Tue_06162026_123249_718304@x64@tiger.service@N15C04VM0431"
	marsExclusionServiceSelectLocator    = "Thu_07302026_230319_319244@x64@tiger.service@N15C03VM0332"
	cosmodromePatrolServiceSelectLocator = "Thu_07302026_215939_270004@x64@tiger.service@N15C04VM0431"
	venusMissionServiceSelectLocator     = "Tue_07282026_114211_261596@x64@tiger.service@N15C04VM0431"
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

func IsKnownActivityAuthorityOverride(value string) bool {
	switch value {
	case "",
		ActivityAuthorityOverrideDreadnaughtTouchdown,
		ActivityAuthorityOverrideDreadnaughtPatrol,
		ActivityAuthorityOverridePatrolPlainsOasis,
		ActivityAuthorityOverridePatrolPlainsOasisStaged,
		ActivityAuthorityOverridePatrolPlainsOasisMarsPrep,
		ActivityAuthorityOverridePatrolPlainsOasisMarsActivation,
		ActivityAuthorityOverridePatrolPlainsOasisForced,
		ActivityAuthorityOverridePatrolPlainsOasisCosmoAccess,
		ActivityAuthorityOverridePatrolPlainsOasisSplitIndex,
		ActivityAuthorityOverrideVenusIshtarPortable:
		return true
	default:
		return false
	}
}

const (
	defaultGeneratedSequenceStart uint32 = 0x370
	defaultGeneratedSequenceStep  uint32 = 0x10
	defaultResourceSequenceStart  uint32 = 0x37
	directorPeerHandleSeed        uint64 = 0x02757235
	directorPeerHandleStep        uint64 = 0x43
)

type Server struct {
	Metrics               *observability.Metrics
	RequireAuthentication bool
	SharedTower           bool
	TowerSensorProbeFile  string
	Addr                  string
	Role                  string
	ActivityEndpoint      string
	WorldEndpoint         string
	ServiceLocator        string
	// VenusActivityPrepResourcesReady is enabled only with the reconstructed
	// Venus peer-reservation sequence. The resource bodies are rewritten with
	// the live activity identity and must follow the accepted c63-c71 spine.
	VenusActivityPrepResourcesReady bool
	// VenusPeerReservationSequenceReady is false until the reconstructed
	// late-sensor/peer-reservation sequence can preserve the retail branch that
	// opens the mission-host activity socket. Enabling the current partial
	// sequence makes RPCS3 send state-sync 0x20 on both existing activity
	// sockets and then peer_leave before it creates the host socket.
	VenusPeerReservationSequenceReady bool
	// RemoteHostJoinSequenceReady allows the Director to assign the captured
	// remote host on the first reservation poll. Unlike the local-host replay,
	// this must not wait for the client to publish its own peer-setup record.
	RemoteHostJoinSequenceReady bool
	// ActivityKeyOverride projects the captured Ishtar activity key in every
	// selected-account membership row emitted during a world-mission launch.
	// Zero keeps the capture-backed Ishtar identity unchanged.
	ActivityKeyOverride uint32
	// ActivityLaunchOverride experimentally treats an exact Tower subtype-4
	// selector as a different captured activity. It changes only server-side
	// launch routing; the client request is left untouched so the experiment can
	// prove whether the requested identity is a hard transition constraint.
	ActivityLaunchOverride string
	// ActivityAuthorityOverride projects a portable internal activity identity
	// and its active Activity-node short ID into captured selected-account
	// authority state. The receiving client still resolves and validates that ID
	// against its own installed catalog and local access state.
	ActivityAuthorityOverride string
	// RosterLevelOverride is the legacy-named diagnostic for the captured
	// selected-character state snapshot. The character selector always uses
	// database levels. Narrow shape guards constrain snapshot rewrites.
	RosterLevelOverride uint32
	// CharacterInventoryFixtureOverride selects a capture-backed full
	// selected-character inventory/progression snapshot independently from the
	// destination profile. Empty keeps destination-derived selection.
	CharacterInventoryFixtureOverride string
	// ActivityPrepDelay overrides the capture-derived delay to the main-session
	// activity-prep resource batch. Moon normally anchors it to the Director
	// selection. Mars Plains and Cosmodrome patrol anchor it to the main
	// activity handoff, which is stable relative to the external activity login.
	ActivityPrepDelay time.Duration
	// ActivityPrepGateFile is an optional semantic timing marker for the
	// split-process Plains replay. The main authority prepares its activity rows
	// after the post-Director batch, then publishes them only after the activity
	// replayer observes the client's first pre-0x30 selected-account poll.
	ActivityPrepGateFile string
	// PatrolSensorProbeFile is an opt-in local diagnostic; never enabled by default.
	PatrolSensorProbeFile string
	// ActivityPrepGateDelay preserves the client-processing interval between
	// the external activity boundary and publication of the prebuilt main-BAP
	// resources. It is distinct from the launch-anchor ActivityPrepDelay.
	ActivityPrepGateDelay time.Duration
	// ActivityPrepGateRowDelay optionally paces the prebuilt resource rows after
	// the timer or a semantic gate. Retail Mars publishes this family over a
	// short interval; a zero value preserves the existing single-write batch.
	ActivityPrepGateRowDelay time.Duration
	// ActivityPostDirectorGateFile is an optional local synchronization marker
	// for split-process activity replay. The Plains post-Director resource pair
	// waits for this path before it is published, allowing the activity replayer
	// to signal that the client has reached its selected-account join boundary.
	ActivityPostDirectorGateFile string
	// VenusPeerDial notifies the advertised world UDP listener when the
	// Director has accepted the live client's peer-setup record and reaches
	// the first Venus reservation poll. Retail's successful Venus path is
	// inbound: another peer probes and opens bdDTLS toward this record.
	VenusPeerDial        func(record []byte, peerName string)
	Store                *db.Store
	LocalAccountBindings map[string]string // explicit local harness IP -> DB account; not authentication
	Registry             *Registry
	Tracer               *FrameTracer
	MaxFrameBody         int
}

type outboundMessage struct {
	publicPeerResource bool // already projected for another account; never rewrite as self
	// Set only after a validated, committed bounty claim; applied after replay projection.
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

type venusMissionPeerPrepBurst struct {
	mu                      sync.Mutex
	primary                 *Session
	world                   *Session
	primaryReq              SelectedAccountRequest
	primaryPayload          []byte
	primaryResponses        []SelectedAccountResponse
	worldReq                SelectedAccountRequest
	worldPayload            []byte
	worldResponses          []SelectedAccountResponse
	worldToken              [8]byte
	livePeerRecord          bool
	triggerOrdinal          int
	triggerContext          uint32
	primaryHeadSent         bool
	primaryHeadCommitted    bool
	primaryBatchSent        bool
	primaryTailSent         bool
	worldCommitArmed        bool
	worldCommitReady        chan struct{}
	pairedCommitDone        chan struct{}
	pairedCommitErr         error
	pairedCommitClosed      bool
	primaryAuthoritySeen    bool
	worldAuthoritySeen      bool
	worldStateSeen          bool
	directorReservationSeen bool
	directorReservationAt   time.Time
	worldBatchSent          bool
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

func (p *venusMissionPeerPrepBurst) claimNativeRole(session *Session) ([]SelectedAccountResponse, bool) {
	if p == nil || session == nil {
		return nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	switch session {
	case p.primary:
		if p.primaryBatchSent {
			return nil, false
		}
		p.primaryHeadSent = true
		p.primaryBatchSent = true
		return append([]SelectedAccountResponse(nil), p.primaryResponses...), true
	case p.world:
		if p.worldBatchSent {
			return nil, false
		}
		p.worldBatchSent = true
		return append([]SelectedAccountResponse(nil), p.worldResponses...), true
	default:
		return nil, false
	}
}

func (p *venusMissionPeerPrepBurst) noteNativeWorldAuthority(session *Session) bool {
	if p == nil || session == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.world || p.worldAuthoritySeen || p.worldBatchSent {
		return false
	}
	p.worldAuthoritySeen = true
	return true
}

func (p *venusMissionPeerPrepBurst) noteNativePrimaryAuthority(session *Session) bool {
	if p == nil || session == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.primary || p.primaryAuthoritySeen || p.primaryBatchSent {
		return false
	}
	p.primaryAuthoritySeen = true
	return true
}

func (p *venusMissionPeerPrepBurst) primaryAuthorityWasSeen() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.primaryAuthoritySeen
}

func (p *venusMissionPeerPrepBurst) waitForWorldAuthority(ctx context.Context, timeout time.Duration) (bool, error) {
	if p == nil {
		return false, nil
	}
	seen := func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.worldAuthoritySeen
	}
	if seen() {
		return true, nil
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-timer.C:
			return seen(), nil
		case <-ticker.C:
			if seen() {
				return true, nil
			}
		}
	}
}

func (p *venusMissionPeerPrepBurst) claimNativePrimaryFromWorldAuthority(session *Session) ([]SelectedAccountResponse, bool) {
	if p == nil || session == nil {
		return nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.world || !p.worldAuthoritySeen || p.primaryAuthoritySeen || p.primaryBatchSent || len(p.primaryResponses) != 3 {
		return nil, false
	}
	p.primaryHeadSent = true
	p.primaryBatchSent = true
	return append([]SelectedAccountResponse(nil), p.primaryResponses...), true
}

func (p *venusMissionPeerPrepBurst) markPrimaryHeadCommitted(session *Session) bool {
	if p == nil || session == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.primary || !p.primaryHeadSent || p.primaryHeadCommitted {
		return false
	}
	p.primaryHeadCommitted = true
	return true
}

func (p *venusMissionPeerPrepBurst) primaryHeadWasCommitted() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.primaryHeadCommitted
}

func (p *venusMissionPeerPrepBurst) noteDirectorReservation(session *Session) bool {
	if p == nil || session == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.primary {
		return false
	}
	if !p.directorReservationSeen {
		p.directorReservationSeen = true
		p.directorReservationAt = time.Now()
	}
	return true
}

func (p *venusMissionPeerPrepBurst) completionReady() (bool, time.Time) {
	if p == nil {
		return false, time.Time{}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	ready := p.primaryHeadCommitted && p.worldStateSeen && p.directorReservationSeen &&
		!p.primaryTailSent && !p.worldBatchSent
	return ready, p.directorReservationAt
}

func (p *venusMissionPeerPrepBurst) noteNativeWorldState(session *Session) bool {
	if p == nil || session == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.world || !p.worldAuthoritySeen || p.worldStateSeen || p.worldBatchSent {
		return false
	}
	p.worldStateSeen = true
	return true
}

func (p *venusMissionPeerPrepBurst) claimNativeWorldState(session *Session) ([]SelectedAccountResponse, bool) {
	if p == nil || session == nil {
		return nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.world || !p.worldAuthoritySeen || p.worldBatchSent {
		return nil, false
	}
	p.worldBatchSent = true
	return append([]SelectedAccountResponse(nil), p.worldResponses...), true
}

func (p *venusMissionPeerPrepBurst) markNativePrimaryTail(session *Session) bool {
	if p == nil || session == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.primary || p.primaryTailSent {
		return false
	}
	p.primaryTailSent = true
	return true
}

func (p *venusMissionPeerPrepBurst) armNativeWorldCommit(session *Session) bool {
	if p == nil || session == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if session != p.world || p.worldCommitArmed {
		return false
	}
	if p.worldCommitReady == nil {
		p.worldCommitReady = make(chan struct{})
	}
	if p.pairedCommitDone == nil {
		p.pairedCommitDone = make(chan struct{})
	}
	p.worldCommitArmed = true
	close(p.worldCommitReady)
	return true
}

func (p *venusMissionPeerPrepBurst) waitForNativeWorldCommit(ctx context.Context) error {
	if p == nil {
		return errors.New("missing Venus peer-prep state")
	}
	p.mu.Lock()
	if p.worldCommitArmed {
		p.mu.Unlock()
		return nil
	}
	if p.worldCommitReady == nil {
		p.worldCommitReady = make(chan struct{})
	}
	ready := p.worldCommitReady
	p.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ready:
		return nil
	}
}

func (p *venusMissionPeerPrepBurst) finishNativePairedCommit(err error) bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pairedCommitClosed {
		return false
	}
	if p.pairedCommitDone == nil {
		p.pairedCommitDone = make(chan struct{})
	}
	p.pairedCommitErr = err
	p.pairedCommitClosed = true
	close(p.pairedCommitDone)
	return true
}

func (p *venusMissionPeerPrepBurst) waitForNativePairedCommit(ctx context.Context) error {
	if p == nil {
		return errors.New("missing Venus peer-prep state")
	}
	p.mu.Lock()
	if p.pairedCommitDone == nil {
		p.pairedCommitDone = make(chan struct{})
	}
	done := p.pairedCommitDone
	p.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		p.mu.Lock()
		err := p.pairedCommitErr
		p.mu.Unlock()
		return err
	}
}

func isVenusMissionNativeWorldStateRequest(req SelectedAccountRequest) bool {
	// Retail emitted a 126-byte body here. RPCS3 has emitted 43-, 64-, 85-, and
	// 126-byte siblings depending on the live peer set. The authority latch on
	// venusMissionPeerPrepBurst, rather than body length, identifies this phase.
	return req.Kind == SAKind06
}

func venusMissionPeerPrepNativeResponsePlan(session, primary, world *Session, responseCount int) ([]selectedAccountResponseBatchPlan, bool) {
	switch session {
	case primary:
		if responseCount != 3 {
			return nil, false
		}
		return []selectedAccountResponseBatchPlan{
			// Preserve hardware's authority-to-head interval. The zero-delay
			// resume175 control did not change the terminal Director subtype.
			{start: 0, end: 1, delayBefore: 137 * time.Millisecond},
			// Hardware's second gap is 297 ms, but fresh local runs closed the paired
			// world request at +415 and +448 ms before that tail could be written.
			// The earlier Director-driven completion path already established a
			// 148 ms head-to-tail interval that the client accepts. Use that local
			// interval while retaining the required tail-before-world ordering.
			{start: 1, end: 3, delayBefore: 148 * time.Millisecond},
		}, true
	case world:
		if responseCount != 4 {
			return nil, false
		}
		return []selectedAccountResponseBatchPlan{
			{start: 0, end: 4},
		}, true
	default:
		return nil, false
	}
}

type venusMissionPeerPrepFallbackBatchPlan struct {
	target      *Session
	responses   []SelectedAccountResponse
	delayBefore time.Duration
}

func venusMissionPeerPrepFallbackResponsePlan(
	primary, world *Session,
	primaryResponses, worldResponses []SelectedAccountResponse,
) ([]venusMissionPeerPrepFallbackBatchPlan, bool) {
	if primary == nil || world == nil || len(primaryResponses) != 3 || len(worldResponses) != 4 {
		return nil, false
	}
	return []venusMissionPeerPrepFallbackBatchPlan{
		{
			target:      primary,
			responses:   primaryResponses[:1],
			delayBefore: 137 * time.Millisecond,
		},
		{
			target:      primary,
			responses:   primaryResponses[1:],
			delayBefore: 297 * time.Millisecond,
		},
		{
			target:      world,
			responses:   worldResponses,
			delayBefore: 11 * time.Millisecond,
		},
	}, true
}

type Session struct {
	metricsAccountID       string // immutable; no identity labels are exported
	metricsActivity        string // protected by mu; bounded activity name
	metricsDestination     string // protected by mu; set after successful activity admission
	authenticatedAccountID string // immutable after credential verification
	sharedTower            *towerInstance
	sharedTowerMain        *Session // immutable binding, protected by Registry.towerMu
	sharedTowerSelected    bool
	sharedTowerPeer        []byte
	sharedTowerName        string
	localOnlineName        string                    // protected by mu; first self lookup in local-account harness
	publicResources        map[uint32]ResourceParent // public pages 0/2 only, protected by mu
	id                     string
	role                   string
	remote                 string
	local                  string
	server                 *Server
	conn                   net.Conn
	outbound               chan outboundBatch
	outboundMu             sync.RWMutex
	projectionMu           sync.Mutex
	questSyncMu            sync.Mutex
	connIndex              int
	closed                 atomic.Bool

	mu                              sync.Mutex
	bubbleMu                        sync.Mutex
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
	towerBubble                     towerBubbleState
	bootstrapResourcePushed         bool
	ackGateResourcePending          bool
	ackGateSeen                     int
	ackGateResourcesSent            bool
	directorResourcePushed          bool
	postDirector02BEArmed           bool
	postDirector02BEMapResources    bool
	activityPrepResourcesPushed     bool
	venusPreLateResourcePending     bool
	venusLateResourcePairPending    bool
	directorPeerSetupSeen           bool
	directorPeerName                string
	directorPeerHandle              uint64
	venusLatePreludeDeadlineArmed   bool
	venusMissionLateKind12At        time.Time
	activity                        *activityInstance
	activityLaunchContext           uint32
	restorationSelected             bool
	restorationProfileBound         bool
	restorationSocket               int
	restorationSent                 map[string]bool
	mothyardsHandoff                mothyardsHandoff
	lunarTransition                 lunarTransition
	mothyardsRequested              bool
	mothyardsRevisions              map[uint32]uint32
	mothyardsWorldAcked             bool
	mothyardsWorldPeerReady         bool
	shorePreparation                shorePreparationState
	shoreHandoff                    shoreHandoffState
	guardianLoadGoal                *guardianLoadGoal
	guardianSceneStarted            time.Time
	guardianLightsStarted           time.Time
	guardianLastStatus              time.Time
	worldMissionSelected            bool
	moonMissionSelected             bool
	marsMissionSelected             bool
	cosmodromePatrolSelected        bool
	activityHandoffAt               time.Time
	worldMissionSecondaryActivity   bool
	worldMissionHostActivity        bool
	venusActivityHandoffCount       int
	venusApplicationChallengeSent   bool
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
	towerMu                      sync.Mutex
	tower                        *towerInstance
	mu                           sync.RWMutex
	nextID                       uint64
	sessions                     map[string]*Session
	startedAt                    time.Time
	characterSelectedAt          time.Time
	worldMissionHandoff          bool
	worldMissionClientPeerRecord []byte
	worldMissionLatePreludeSent  bool
	worldMissionPeerPrepReleased bool
	worldMissionPeerDialNotified bool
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

func (r *Registry) hasMoonMissionSelection() bool {
	for _, session := range r.sessionsForRole("main") {
		session.mu.Lock()
		selected := session.moonMissionSelected
		session.mu.Unlock()
		if selected {
			return true
		}
	}
	return false
}

func (r *Registry) hasMarsMissionSelection() bool {
	for _, session := range r.sessionsForRole("main") {
		session.mu.Lock()
		selected := session.marsMissionSelected
		session.mu.Unlock()
		if selected {
			return true
		}
	}
	return false
}

func (r *Registry) hasCosmodromePatrolSelection() bool {
	for _, session := range r.sessionsForRole("main") {
		session.mu.Lock()
		selected := session.cosmodromePatrolSelected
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

func (r *Registry) claimWorldMissionPeerDial() ([]byte, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.worldMissionPeerDialNotified || len(r.worldMissionClientPeerRecord) != selectedAccountPeerRecordLen {
		return nil, false
	}
	r.worldMissionPeerDialNotified = true
	return append([]byte(nil), r.worldMissionClientPeerRecord...), true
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

func (r *Registry) worldMissionLatePreludeWasSent() bool {
	if r == nil {
		return false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.worldMissionLatePreludeSent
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
			if s.RequireAuthentication {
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
		session.closeTowerGeneration()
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
		if msg.msgID == MsgGeneratedResponse && len(msg.payload) >= 4 && binary.BigEndian.Uint16(msg.payload[2:4]) == 0x01f7 && s.server != nil && (len(s.server.LocalAccountBindings) != 0 || s.server.RequireAuthentication) {
			account, _, err := s.accountProjectionState(ctx)
			if err != nil {
				return err
			}
			key, err := parseHexUint64(account.ParentKeyHex)
			if err != nil {
				return err
			}
			var before, after [8]byte
			binary.BigEndian.PutUint64(before[:], defaultAccountParentKey)
			binary.BigEndian.PutUint64(after[:], key)
			msg.payload = append([]byte(nil), msg.payload...)
			replaceAllEqualLengthBits(msg.payload, before[:], after[:])
		}
		if msg.msgID == MsgResourceList && !msg.publicPeerResource {
			if s.server != nil && s.server.Store != nil {
				if s.role == "main" {
					_, character, err := s.accountProjectionState(ctx)
					if err != nil {
						return err
					}
					characterID := character.ID
					if characterID != "" {
						msg.payload, err = projectCreatedLoadout(ctx, s.server.Store, character, msg.payload)
						if err != nil {
							return fmt.Errorf("project created loadout: %w", err)
						}
						msg.payload, err = ProjectPersistedQuestProgress(ctx, s.server.Store, characterID, msg.payload)
						if err != nil {
							return fmt.Errorf("project quest progress: %w", err)
						}
						msg.payload, err = ProjectPersistedEquipment(ctx, s.server.Store, characterID, msg.payload)
						if err != nil {
							return fmt.Errorf("project equipment: %w", err)
						}
					}
				}
			}
			if s.server != nil && s.server.RosterLevelOverride != 0 {
				projected, rewritten, err := rewriteResourceListCharacterLevel(msg.payload, s.server.RosterLevelOverride)
				if err != nil {
					slog.Warn("v2 character-state level projection failed",
						"session_id", s.id,
						"context", msg.context,
						"level", s.server.RosterLevelOverride,
						"err", err,
					)
				} else if rewritten != 0 {
					msg.payload = projected
					slog.Info("v2 projected capture-backed character-state level",
						"session_id", s.id,
						"context", msg.context,
						"level", s.server.RosterLevelOverride,
						"rows", rewritten,
					)
				}
			}
			if msg.bountyClaimKey != 0 {
				var err error
				msg.payload, err = appendBountyClaimTombstone(msg.payload, msg.bountyClaimKey)
				if err != nil {
					return err
				}
			}
			if s.server != nil && s.server.Store != nil {
				var err error
				msg.payload, err = s.projectAccountRosterMembership(ctx, msg.payload)
				if err != nil {
					return fmt.Errorf("project account roster: %w", err)
				}
				msg.payload, err = s.projectLocalAccountResourceKeys(ctx, msg.payload)
				if err != nil {
					return fmt.Errorf("project account identity: %w", err)
				}
				msg.payload, err = s.projectPersistedAppearance(ctx, msg.payload)
				if err != nil {
					return fmt.Errorf("project character appearance: %w", err)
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
			response = append([]byte{0, 200}, sessionRecordWithPlaintextAndKeys(plaintext, retailBAPTokenKey, retailBAPTokenMACKey)...)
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
		s.bindTowerStream()
		patrol, err := s.bindPatrolProfile()
		if err != nil {
			return err
		}
		if !patrol {
			if err := s.bindRestorationProfile(); err != nil {
				return err
			}
		}
		s.noteWorldMissionActivityPhase()
		s.ensureDistinctWorldServiceToken()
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
	if s.patrolProfileActive() {
		if s.restorationSocket == 3 {
			return mothyardsServiceLocator
		}
		if s.restorationSocket == 2 {
			return patrolSteppesLocator
		}
		return cosmodromePatrolServiceSelectLocator
	}
	if s.guardianIntro(context.Background()) {
		return "Thu_05282026_230734_404644@x64@tiger.service@N15C03VM0332"
	}
	if s.server != nil && strings.TrimSpace(s.server.ServiceLocator) != "" {
		return strings.TrimSpace(s.server.ServiceLocator)
	}
	if s.restorationSelectionActive() {
		if s.restorationSocket == 4 {
			return shoreServiceLocator
		}
		if s.restorationSocket == 3 {
			return mothyardsServiceLocator
		}
		if s.restorationSocket == 2 {
			return restorationSecondaryLocator
		}
		if s.darkWithinActive() {
			return darkWithinServiceLocator
		}
		return restorationServiceSelectLocator
	}
	if s.server != nil && s.server.Registry != nil && s.server.Registry.hasWorldMissionSelection() {
		// The activity connection is a separate Session, so carry the main
		// connection's launch selection across the shared registry. A service
		// locator is capture-instance state; do not mix the Tower locator into
		// the Venus activity exchange.
		return venusMissionServiceSelectLocator
	}
	if s.server != nil && s.server.Registry != nil && s.server.Registry.hasMoonMissionSelection() {
		// The clean Dark Beyond capture is a single, local-authority activity
		// session. Preserve its capture-instance locator without activating the
		// multi-socket Venus peer/world branch.
		return moonDarkBeyondServiceSelectLocator
	}
	if s.server != nil && s.server.Registry != nil && s.server.Registry.hasMarsMissionSelection() {
		// The captured Exclusion Zone launch is also a single local-authority
		// activity session. Keep its instance locator separate from both the
		// Tower default and Venus's peer/world topology.
		return marsExclusionServiceSelectLocator
	}
	if s.server != nil && s.server.Registry != nil && s.server.Registry.hasCosmodromePatrolSelection() {
		return cosmodromePatrolServiceSelectLocator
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

func isPatrolPlainsOasisMarsActivationOverride(value string) bool {
	return value == ActivityAuthorityOverridePatrolPlainsOasisMarsActivation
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
		s.server.Registry.hasCosmodromePatrolSelection()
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
		s.server.Registry.hasMarsMissionSelection()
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
	if handled, err := s.sendPublicPeerResources(ctx, plain); handled || err != nil {
		return err
	}
	if err := s.noteGeneratedAckGate(ctx); err != nil {
		return err
	}
	gate := append([]byte(nil), bootstrapResourceGatePayload...)
	if s.server != nil && (len(s.server.LocalAccountBindings) != 0 || s.server.RequireAuthentication) {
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
	fixtureName := BootstrapResourceFixtureName
	if s.guardianIntro(ctx) {
		fixtureName = "guardian-bootstrap"
	}
	venusMissionBootstrap := s.destinationProjectionMode(ctx) == DestinationProjectionModeVenusMission
	if venusMissionBootstrap {
		fixtureName = ResourceFixtureVenusMissionBootstrap
	}
	fixture, ok, err := LoadNamedResourceFixture(fixtureName)
	if err != nil {
		slog.Warn("v2 bootstrap resource fixture load failed",
			"session_id", s.id,
			"fixture", fixtureName,
			"err", err,
		)
		return nil
	}
	if !ok {
		slog.Warn("v2 bootstrap resource fixture unavailable",
			"session_id", s.id,
			"fixture", fixtureName,
		)
		return nil
	}
	if venusMissionBootstrap {
		// The Tower bootstrap begins this parent at 0x36, but the captured
		// Venus session begins at 0x02 and reaches 0x36 only at the late peer
		// reservation boundary. Starting Venus at the Tower high-water mark
		// forced every subsequent mission fixture four versions ahead of the
		// state its rows describe.
		s.resetAccountResourceSequenceAfter(fixture.List)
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
	if token == 0x00ce {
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
	if handled, err := s.handleGuardianGenerated(ctx, token, ordinal, plain.Context); handled || err != nil {
		return err
	}
	if handled, err := s.handleCreateFlowGenerated(ctx, token, ordinal, plain.Context); handled || err != nil {
		return err
	}

	switch token {
	case 0x02be:
		if s.venusMissionPeerSequenceActive(ctx) && s.consumeVenusPreLateResourcePending() {
			return s.sendLiveVenusResourcesAndCompletion(ctx, plain.Context, ordinal,
				ResourceFixtureVenusMissionPreLatePeerState,
			)
		}
		if s.venusMissionPeerSequenceActive(ctx) && s.consumeVenusLateResourcePairPending() {
			return s.sendVenusLateResourcePairAndCompletion(ctx, plain.Context, ordinal)
		}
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
			if s.destinationProjectionMode(ctx) == DestinationProjectionModeVenusMission {
				return s.sendVenusMissionInitialSecond02BE(ctx, plain.Context)
			}
		case 3:
			if s.venusMissionPeerSequenceActive(ctx) {
				return s.sendLiveVenusResourcesAndCompletion(ctx, plain.Context, 3,
					ResourceFixtureVenusMissionSelectionPrelude,
					ResourceFixtureVenusMissionSelectionOne,
					ResourceFixtureVenusMissionSelectionTwo,
				)
			}
			return s.sendGeneratedCompletion(ctx, token, 2, plain.Context)
		case 4:
			if s.venusMissionPeerSequenceActive(ctx) {
				return s.sendLiveVenusResourcesAndCompletion(ctx, plain.Context, 4,
					ResourceFixtureVenusMissionSelectionThree,
					ResourceFixtureVenusMissionSelectionFour,
					ResourceFixtureVenusMissionSelectionFive,
					ResourceFixtureVenusMissionSelectionSix,
				)
			}
		}
	case 0x0068:
		if s.deferDirector0068(plain.Context, ordinal) {
			return nil
		}
		return s.sendGeneratedCompletion(ctx, token, ordinal, plain.Context)
	case GeneratedTokenUseRewardPackage:
		return s.handleRewardPackageUse(ctx, plain)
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

func (s *Session) sendVenusMissionInitialSecond02BE(ctx context.Context, context uint32) error {
	messages, err := s.resourceFixtureMessages(ctx, ResourceFixtureVenusMission02BESecond)
	if err != nil {
		return err
	}
	completion, err := s.generatedCompletionMessage(0x02be, 2, context)
	if err != nil {
		return err
	}
	messages = append(messages, completion)
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) venusMissionPeerSequenceActive(ctx context.Context) bool {
	return s.server != nil && s.server.VenusPeerReservationSequenceReady &&
		s.destinationProjectionMode(ctx) == DestinationProjectionModeVenusMission
}

func (s *Session) sendLiveVenusResourcesAndCompletion(
	ctx context.Context,
	context uint32,
	ordinal int,
	names ...string,
) error {
	messages, err := s.liveSequenceResourceFixtureMessages(ctx, names...)
	if err != nil {
		return err
	}
	completion, err := s.generatedCompletionMessage(0x02be, ordinal, context)
	if err != nil {
		return err
	}
	messages = append(messages, completion)
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) sendVenusLateResourcePairAndCompletion(ctx context.Context, context uint32, ordinal int) error {
	messages, err := s.liveSequenceResourceFixtureMessages(ctx,
		ResourceFixtureVenusMissionLatePeerStateTwo,
		ResourceFixtureVenusMissionLatePeerStateThree,
	)
	if err != nil {
		return err
	}
	completion, err := s.generatedCompletionMessage(0x02be, ordinal, context)
	if err != nil {
		return err
	}
	messages = append(messages, completion)
	return s.enqueueBatch(ctx, messages)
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

func (s *Session) sendPostDirector02BE(ctx context.Context, context uint32) error {
	gateFile := ""
	publishGate := false
	if s.server != nil {
		gateFile = strings.TrimSpace(s.server.ActivityPostDirectorGateFile)
	}
	if gateFile != "" && s.role == "main" &&
		isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) &&
		s.cosmodromePatrolSelectionActive() {
		if err := waitForActivityPostDirectorGate(ctx, gateFile, 5*time.Second); err != nil {
			slog.Warn("v2 Plains post-Director activity gate wait failed",
				"session_id", s.id,
				"path", gateFile,
				"err", err,
			)
		}
		publishGate = true
	} else if delay := s.patrolPlainsPostDirectorDelay(time.Now()); delay > 0 {
		// The external patrol activity socket races this main-BAP resource pair.
		// Retail publishes it after activity service selection and shortly before
		// the selected-account join.  Fast local boots can ask for the generated
		// completion while the activity socket is still selecting its service;
		// replying immediately makes that socket close before authority state is
		// requested. Preserve the observed causal order for the Plains diagnostic.
		if err := waitContext(ctx, delay); err != nil {
			return err
		}
	}
	var messages []outboundMessage
	worldMission := s.worldMissionSelectionActive()
	if s.restorationSelectionActive() || s.cosmodromePatrolSelectionActive() {
		var err error
		messages, err = s.liveSequenceResourceFixtureMessages(ctx, ResourceFixtureTowerSoloPostDirectorOne, ResourceFixtureTowerSoloPostDirectorTwo)
		if err != nil {
			return err
		}
	} else if !worldMission {
		var err error
		messages, err = s.resourceFixtureMessages(ctx,
			ResourceFixtureTowerSoloPostDirectorOne,
			ResourceFixtureTowerSoloPostDirectorTwo,
		)
		if err != nil {
			return err
		}
	} else if s.server != nil && s.server.VenusPeerReservationSequenceReady {
		// The local peer-reservation path now reaches the first post-selection
		// generated 0x02be boundary, matching retail frames 13795-13800. Project
		// the captured deltas onto the live type-2/account sequence history; the
		// local initialization intentionally omits many retail resource pushes,
		// so preserving capture versions creates illegal sequence gaps.
		var err error
		messages, err = s.liveSequenceResourceFixtureMessages(ctx,
			ResourceFixtureVenusMissionPostDirectorOne,
			ResourceFixtureVenusMissionPostDirectorTwo,
		)
		if err != nil {
			return err
		}
	}
	// The earlier retail Venus frames 13798-13800 include two resource deltas that
	// assert live activity/world-connection state. In the local no-peer path
	// they immediately make the client validate a connection that cannot
	// exist, producing 0x00ab "NO CONNECTION" and porpoise. This is the same
	// launch-tail class already proven unsafe for local Tower replay. Keep the
	// generated completion—which advances the request—but continue omitting
	// those deltas outside the peer-sequence experiment. When the explicit
	// sequence is active, the matching post-selection request is present and the
	// matching resource pair is emitted above with live parent sequences.
	completion, err := s.generatedCompletionMessage(0x02be, 3, context)
	if err != nil {
		return err
	}
	messages = append(messages, completion)
	if publishGate {
		if err := s.enqueueBatchAndWait(ctx, messages); err != nil {
			return err
		}
		publishedFile := gateFile + ".published"
		if err := os.WriteFile(publishedFile, nil, 0o600); err != nil {
			return fmt.Errorf("publish Plains post-Director gate %s: %w", publishedFile, err)
		}
		slog.Info("v2 Plains post-Director resource pair published",
			"session_id", s.id,
			"path", publishedFile,
		)
		return nil
	}
	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	if s.usesMarsActivityHandoffPrep() {
		s.mu.Lock()
		handoffAt := s.activityHandoffAt
		s.mu.Unlock()
		s.scheduleMarsActivityPrepResourcesAt(ctx, handoffAt.Add(s.activityPrepDelay(4820*time.Millisecond)))
	}
	return nil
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

const patrolPlainsPostDirectorMinHandoffAge = 1250 * time.Millisecond

func (s *Session) patrolPlainsPostDirectorDelay(now time.Time) time.Duration {
	if s == nil || s.server == nil || s.role != "main" ||
		!isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) ||
		!s.cosmodromePatrolSelectionActive() {
		return 0
	}
	s.mu.Lock()
	handoffAt := s.activityHandoffAt
	s.mu.Unlock()
	if handoffAt.IsZero() {
		return 0
	}
	age := now.Sub(handoffAt)
	if age >= patrolPlainsPostDirectorMinHandoffAge {
		return 0
	}
	return patrolPlainsPostDirectorMinHandoffAge - age
}

func (s *Session) sendGeneratedCompletion(ctx context.Context, token uint16, ordinal int, context uint32) error {
	msg, err := s.generatedCompletionMessage(token, ordinal, context)
	if err != nil {
		return err
	}
	return s.enqueue(ctx, msg)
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
	if token == 0x00ce {
		return s.characterRosterMessage(context.Background(), responseContext)
	}
	fixture, ok, err := LoadGeneratedResponseFixtureForOrdinal(token, ordinal)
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

	if s.guardianIntro(ctx) {
		return s.sendResourceFixtures(ctx, "guardian-ack-1", "guardian-ack-2")
	}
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
	if !s.postDirector02BEArmed {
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
	var capturedActivitySetup, liveActivitySetup []byte
	var activityPrepClocks venusActivityPrepClocks
	activitySetupLoaded := false
	for _, name := range names {
		projectedNames := s.resourceFixtureNamesForProfile(projectionMode, name)
		for _, projectedName := range projectedNames {
			if projectedName == ResourceFixtureMarsExclusionProgressionCatchup {
				fixtures, err := LoadMarsExclusionProgressionResourceFixtures()
				if err != nil {
					return nil, err
				}
				for _, fixture := range fixtures {
					payload, err := s.projectResourceFixtureSequences(ctx, fixture)
					if err != nil {
						return nil, err
					}
					if s.server != nil &&
						isPatrolPlainsOasisMarsActivationOverride(s.server.ActivityAuthorityOverride) {
						var rewritten int
						payload, rewritten, err = rewriteMarsExclusionActivationForPlains(payload)
						if err != nil {
							return nil, err
						}
						if rewritten > 0 {
							slog.Info("v2 projected Mars prelaunch activation identity",
								"session_id", s.id,
								"fixture", fixture.Name,
								"captured_frame_order", fixture.FrameOrder,
								"context", fixture.Context,
								"source_index", marsExclusionActivationActivityIndex,
								"target_index", patrolPlainsActivityIndex,
								"source_root_ordinal", marsExclusionActivationRootOrdinal,
								"target_root_ordinal", patrolPlainsActivityRootOrdinal,
								"rows", rewritten,
							)
						}
					}
					messages = append(messages, outboundEncryptedMessage(MsgResourceList, fixture.Context, payload))
				}
				continue
			}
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
			if s.server != nil &&
				isPatrolPlainsOasisMarsPrepOverride(s.server.ActivityAuthorityOverride) &&
				isMarsExclusionActivityPrepFixture(projectedName) {
				var rewritten int
				payload, rewritten, err = rewriteMarsExclusionActivityPrepForPlains(payload)
				if err != nil {
					return nil, err
				}
				if rewritten > 0 {
					slog.Info("v2 projected Mars activity-prep identity",
						"session_id", s.id,
						"source_index", marsExclusionActivityIndex,
						"target_index", patrolPlainsActivityIndex,
						"source_root_ordinal", marsExclusionActivityRootOrdinal,
						"target_root_ordinal", patrolPlainsActivityRootOrdinal,
						"rows", rewritten,
					)
				}
			}
			if s.server != nil &&
				s.server.ActivityLaunchOverride == ActivityLaunchOverrideCosmodromePatrolVenusCarrier &&
				isCosmodromePatrolActivityPrepFixture(projectedName) {
				if !activitySetupLoaded {
					var loadErr error
					capturedActivitySetup, liveActivitySetup, activityPrepClocks, loadErr = s.loadExternalCosmodromePatrolActivitySetup()
					if loadErr != nil {
						return nil, loadErr
					}
					activitySetupLoaded = true
				}
				if projected, identityRewritten := rewriteVenusActivityPrepResourcePayload(payload, capturedActivitySetup, liveActivitySetup, activityPrepClocks); identityRewritten {
					payload = projected
					slog.Info("v2 projected external patrol activity-prep live identity and clocks",
						"session_id", s.id,
						"fixture", projectedName,
					)
				}
				if isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) {
					var rewritten int
					payload, rewritten, err = rewriteCosmodromePatrolActivityPrepForPlains(payload)
					if err != nil {
						return nil, err
					}
					if rewritten > 0 {
						slog.Info("v2 projected patrol activity-prep identity",
							"session_id", s.id,
							"source_index", patrolDeltasActivityIndex,
							"target_index", patrolPlainsActivityIndex,
							"source_root_ordinal", cosmodromePatrolActivityRootOrdinal,
							"target_root_ordinal", patrolPlainsActivityRootOrdinal,
							"rows", rewritten,
						)
					}
				}
			}
			messages = append(messages, outboundEncryptedMessage(MsgResourceList, fixture.Context, payload))
		}
	}
	return messages, nil
}

func isMarsExclusionActivityPrepFixture(name string) bool {
	switch name {
	case ResourceFixtureMarsExclusionActivityPrepZero,
		ResourceFixtureMarsExclusionActivityPrepOne,
		ResourceFixtureMarsExclusionActivityPrepTwo,
		ResourceFixtureMarsExclusionActivityPrepThree,
		ResourceFixtureMarsExclusionActivityPrepFour:
		return true
	default:
		return false
	}
}

func (s *Session) loadExternalCosmodromePatrolActivitySetup() ([]byte, []byte, venusActivityPrepClocks, error) {
	if s == nil || s.server == nil {
		return nil, nil, venusActivityPrepClocks{}, fmt.Errorf("external patrol activity setup requires a server")
	}
	gateFile := strings.TrimSpace(s.server.ActivityPrepGateFile)
	if gateFile == "" {
		return nil, nil, venusActivityPrepClocks{}, fmt.Errorf("external patrol activity setup requires an activity-prep gate file")
	}
	liveSetup, err := os.ReadFile(gateFile + ".setup")
	if err != nil {
		return nil, nil, venusActivityPrepClocks{}, fmt.Errorf("read external patrol activity setup sidecar: %w", err)
	}
	if _, _, err := ParseSelectedAccountSetup03Request(liveSetup); err != nil {
		return nil, nil, venusActivityPrepClocks{}, fmt.Errorf("parse external patrol activity setup sidecar: %w", err)
	}
	captured, ok, err := LoadSelectedAccountBurstFixture(SAFixtureCosmodromePatrolSetup)
	if err != nil {
		return nil, nil, venusActivityPrepClocks{}, err
	}
	if !ok {
		return nil, nil, venusActivityPrepClocks{}, fmt.Errorf("Cosmodrome patrol activity setup fixture unavailable")
	}
	clocks := venusActivityPrepClocks{Unix: uint32(time.Now().Unix())}
	if s.server.Registry != nil {
		clocks = s.server.Registry.venusActivityPrepClocks(time.Now())
	}
	return captured.CapturedRequestPayload, liveSetup, clocks, nil
}

func isCosmodromePatrolActivityPrepFixture(name string) bool {
	switch name {
	case ResourceFixtureCosmodromePatrolActivityPrepOne,
		ResourceFixtureCosmodromePatrolActivityPrepTwo,
		ResourceFixtureCosmodromePatrolActivityPrepThree,
		ResourceFixtureCosmodromePatrolActivityPrepFour:
		return true
	default:
		return false
	}
}

func capturedResourceFixtureMessages(names ...string) ([]outboundMessage, error) {
	messages := make([]outboundMessage, 0, len(names))
	for _, name := range names {
		fixture, ok, err := LoadNamedResourceFixture(name)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		messages = append(messages, outboundEncryptedMessage(MsgResourceList, fixture.Context, fixture.Payload))
	}
	return messages, nil
}

// liveSequenceResourceFixtureMessages preserves captured resource bodies and
// contexts while allocating every parent version from the active session.
// This is narrower than the general fixture projector: launch captures can be
// separated from the sparse local history by dozens of omitted resource
// versions, and the client rejects those capture-version gaps as NO CONNECTION.
func (s *Session) liveSequenceResourceFixtureMessages(ctx context.Context, names ...string) ([]outboundMessage, error) {
	messages := make([]outboundMessage, 0, len(names))
	projectionMode := s.destinationProjectionMode(ctx)
	for _, name := range names {
		projectedNames := s.resourceFixtureNamesForProfile(projectionMode, name)
		for _, projectedName := range projectedNames {
			fixture, ok, err := LoadNamedResourceFixture(projectedName)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			list := fixture.List.Clone()
			for i := range list.Parents {
				parent := &list.Parents[i]
				if parent.Type == 4 && parent.Key == defaultAccountParentKey {
					parent.Sequence = s.nextResourceSeq(ctx)
					continue
				}
				// Seed one means "use the live next version" once the parent has
				// appeared. The normal projector uses the captured version as a
				// floor, which is precisely the gap this launch path must avoid.
				parent.Sequence = s.nextResourceSeqForParent(ctx, parent.Type, parent.Key, 1)
			}
			payload, err := list.MarshalPayload()
			if err != nil {
				return nil, fmt.Errorf("project Venus resource fixture %q live sequences: %w", fixture.Name, err)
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
	if s.restorationSelectionActive() {
		if replacement, ok := restorationResourceNames[name]; ok {
			return []string{s.storyFixtureName(replacement)}
		}
	}
	s.mu.Lock()
	worldMissionSelected := s.worldMissionSelected
	cosmodromePatrolSelected := s.cosmodromePatrolSelected
	s.mu.Unlock()
	stagedCosmodromePatrol := worldMissionSelected && cosmodromePatrolSelected &&
		s.server != nil && s.server.ActivityLaunchOverride == ActivityLaunchOverrideCosmodromePatrolVenusCarrier
	if stagedCosmodromePatrol {
		switch name {
		case ResourceFixtureTowerSoloActivityPrepOne:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepOne}
		case ResourceFixtureTowerSoloActivityPrepTwo:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepTwo}
		case ResourceFixtureTowerSoloActivityPrepThree:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepThree}
		case ResourceFixtureTowerSoloActivityPrepFour:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepFour}
		}
	}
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
	if cosmodromePatrolSelected {
		switch name {
		case ResourceFixtureTowerSoloPostDirectorOne:
			return []string{ResourceFixtureCosmodromePatrolPostDirectorOne}
		case ResourceFixtureTowerSoloPostDirectorTwo:
			return []string{ResourceFixtureCosmodromePatrolPostDirectorTwo}
		case ResourceFixtureTowerSoloActivityPrepOne:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepOne}
		case ResourceFixtureTowerSoloActivityPrepTwo:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepTwo}
		case ResourceFixtureTowerSoloActivityPrepThree:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepThree}
		case ResourceFixtureTowerSoloActivityPrepFour:
			return []string{ResourceFixtureCosmodromePatrolActivityPrepFour}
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
	s.postDirector02BEArmed = launchSelection
	s.postDirector02BEMapResources = false
	s.activityPrepResourcesPushed = false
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
	s.serviceToken = req.ServiceToken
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
	ordinal := s.noteSelectedAccountKind(req.Kind)
	if handled, err := s.handleSharedTower(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	if s.guardianIntro(ctx) {
		return s.handleGuardianSelectedAccount(ctx, plain, req, ordinal)
	}
	if s.patrolProfileActive() {
		return s.handlePatrolSelectedAccount(ctx, plain, req, ordinal)
	}
	if s.restorationSelectionActive() {
		return s.handleRestorationSelectedAccount(ctx, plain, req, ordinal)
	}
	if handled, err := s.handleTowerBubble(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	s.noteVenusMissionLateKind12(req.Kind, ordinal)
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
	if s.server != nil && s.server.VenusPeerReservationSequenceReady &&
		s.matchesVenusMissionLatePreludeSensor(req) &&
		s.server.Registry.worldMissionLatePreludeWasSent() {
		// The Director-anchored deadline can publish this server-push family
		// before a low-FPS RPCS3 client reaches the corresponding sensor write.
		// Consume the delayed sensor without replaying the same rows twice.
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "director_anchored_late_prelude_already_sent", nil, nil)
		return nil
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
		if req.Kind == SAActivityClientKeepaliveRequest && s.role == "activity" && s.towerRoom() != nil {
			s.mu.Lock()
			if s.towerBubble.tower {
				resp := s.towerBubble.sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)
				s.mu.Unlock()
				return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{resp})
			}
			s.mu.Unlock()
		}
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

func (s *Session) projectSelectedAccountActivityKey(responses []SelectedAccountResponse) []SelectedAccountResponse {
	if s.server == nil || s.server.ActivityKeyOverride == 0 ||
		(!s.worldMissionSelectionActive() && !s.isWorldMissionSecondaryActivity() && !s.isWorldMissionHostActivity()) {
		return responses
	}
	from := venusIshtarActivityKey
	out, rewritten := rewriteSelectedAccountActivityKey(responses, from, s.server.ActivityKeyOverride)
	if rewritten > 0 {
		slog.Info("v2 projected selected-account activity key",
			"session_id", s.id,
			"from", fmt.Sprintf("0x%08x", from),
			"to", fmt.Sprintf("0x%08x", s.server.ActivityKeyOverride),
			"count", rewritten,
		)
	}
	return out
}

func (s *Session) projectSelectedAccountActivityAuthority(responses []SelectedAccountResponse) []SelectedAccountResponse {
	if s.server == nil {
		return responses
	}
	cosmodromeCarrier := isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) &&
		s.cosmodromePatrolSelectionActive()
	if !cosmodromeCarrier &&
		!s.worldMissionSelectionActive() && !s.isWorldMissionSecondaryActivity() && !s.isWorldMissionHostActivity() {
		return responses
	}
	var (
		out            []SelectedAccountResponse
		rewritten      int
		identifier     string
		hash           uint32
		activityIndex  int16
		authorityPhase string
	)
	switch s.server.ActivityAuthorityOverride {
	case ActivityAuthorityOverrideVenusIshtarPortable:
		identifier = venusIshtarActivityIdentifier
		hash = venusIshtarActivityIdentifierHash
		out, rewritten = rewriteVenusGlobalActivityStatePortable(responses, identifier, hash, venusIshtarActivityIndex)
	case ActivityAuthorityOverridePatrolPlainsOasis, ActivityAuthorityOverridePatrolPlainsOasisStaged, ActivityAuthorityOverridePatrolPlainsOasisForced, ActivityAuthorityOverridePatrolPlainsOasisCosmoAccess, ActivityAuthorityOverridePatrolPlainsOasisSplitIndex:
		identifier = patrolPlainsActivityIdentifier
		hash = patrolPlainsActivityIdentifierHash
		activityIndex = patrolPlainsActivityIndex
		if s.server.ActivityAuthorityOverride == ActivityAuthorityOverridePatrolPlainsOasisForced {
			activityIndex = -1
		}
		if s.server.ActivityAuthorityOverride == ActivityAuthorityOverridePatrolPlainsOasisCosmoAccess ||
			s.server.ActivityAuthorityOverride == ActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
			activityIndex = patrolPlainsCosmodromeAccessActivityIndex
		}
		carrier, ok, err := LoadMarsPatrolGlobalActivityStateBody()
		if err != nil || !ok {
			slog.Error("v2 could not load patrol global-state carrier",
				"session_id", s.id,
				"error", err,
			)
			return responses
		}
		if s.server.ActivityAuthorityOverride == ActivityAuthorityOverridePatrolPlainsOasisStaged &&
			!s.isWorldMissionSecondaryActivity() && !s.isWorldMissionHostActivity() {
			// The first Venus activity socket is still establishing admission and
			// choosing installed content. Keep its capture-native state shape and
			// project only the portable root/index identity, as in the validated
			// Dreadnaught carrier. Publish the full Oasis variable map and spatial
			// state only after the client opens a secondary/world or host socket.
			out, rewritten = rewriteVenusGlobalActivityStatePortable(responses, identifier, hash, activityIndex)
			authorityPhase = "portable_identity"
		} else if cosmodromeCarrier {
			out, rewritten = rewriteAnyGlobalActivityStateForPatrolPlainsOasis(responses, carrier, activityIndex)
		} else {
			out, rewritten = rewriteVenusGlobalActivityStateForPatrolPlainsOasis(responses, carrier, activityIndex)
			if s.server.ActivityAuthorityOverride == ActivityAuthorityOverridePatrolPlainsOasisStaged {
				authorityPhase = "full_world_state"
			}
		}
		if s.server.ActivityAuthorityOverride == ActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
			for i := range out {
				if out[i].RowKind == SAGlobalActivityState && len(out[i].Body) == patrolPlainsGlobalActivityStateBodyLen {
					writeBits(out[i].Body, patrolPlainsDescriptorResolvedIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16)
				}
			}
		}
		if s.server.ActivityAuthorityOverride == ActivityAuthorityOverridePatrolPlainsOasisForced {
			identifierBytes := encodeBiasedU8String(patrolPlainsActivityIdentifier, 40)
			var identifierHash [4]byte
			binary.BigEndian.PutUint32(identifierHash[:], patrolPlainsActivityIdentifierHash)
			for i := range out {
				if out[i].RowKind == SAGlobalActivityState && len(out[i].Body) == patrolPlainsGlobalActivityStateBodyLen {
					writeBits(out[i].Body, patrolPlainsDescriptorIdentifierBit, identifierBytes, 40*8)
					writeBits(out[i].Body, patrolPlainsDescriptorIdentifierHashBit, identifierHash[:], 32)
				}
			}
		}
	default:
		target, ok := dreadnaughtActivityAuthorityTargets[s.server.ActivityAuthorityOverride]
		if !ok {
			return responses
		}
		identifier = target.identifier
		hash = target.identifierHash
		activityIndex = target.activityIndex
		out, rewritten = rewriteVenusGlobalActivityStatePortable(responses, identifier, hash, target.activityIndex)
	}
	if rewritten > 0 {
		slog.Info("v2 projected selected-account activity authority",
			"session_id", s.id,
			"target", s.server.ActivityAuthorityOverride,
			"activity_identifier", identifier,
			"activity_identifier_hash", fmt.Sprintf("0x%08x", hash),
			"activity_index", activityIndex,
			"authority_phase", authorityPhase,
			"count", rewritten,
		)
	}
	return out
}

func (s *Session) selectedAccountResponseMessages(responses []SelectedAccountResponse) []outboundMessage {
	responses = s.projectSelectedAccountActivityKey(responses)
	responses = s.projectSelectedAccountActivityAuthority(responses)
	batch := make([]outboundMessage, 0, len(responses))
	for _, response := range responses {
		response = s.projectSoloTowerIdentity(response)
		s.mu.Lock()
		s.restorationWire().observe(response)
		s.mu.Unlock()
		s.observeSharedTower(response)
		batch = append(batch, outboundEncryptedMessage(MsgSelectedAccountResp, response.Context, response.Marshal()))
	}
	return batch
}

func (s *Session) sendSelectedAccountResponsesAndWait(ctx context.Context, responses []SelectedAccountResponse) error {
	return s.enqueueBatchAndWait(ctx, s.selectedAccountResponseMessages(responses))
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
		session.markVenusPreLateResourcePending()
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[6:]); err != nil {
		return true, err
	}
	return true, nil
}

func (s *Session) sendVenusActivityPrepResourceFixturesAndWait(ctx context.Context, target *Session, names ...string) error {
	messages, err := target.liveSequenceResourceFixtureMessages(ctx, names...)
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
			if s.server != nil &&
				s.server.ActivityLaunchOverride == ActivityLaunchOverrideCosmodromePatrolVenusCarrier &&
				isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) {
				payload, rewritten, rewriteErr := rewriteCosmodromePatrolActivityPrepForPlains(messages[i].payload)
				if rewriteErr != nil {
					return rewriteErr
				}
				if rewritten > 0 {
					messages[i].payload = payload
					slog.Info("v2 projected patrol activity-prep identity",
						"session_id", target.id,
						"source_index", patrolDeltasActivityIndex,
						"target_index", patrolPlainsActivityIndex,
						"source_root_ordinal", cosmodromePatrolActivityRootOrdinal,
						"target_root_ordinal", patrolPlainsActivityRootOrdinal,
						"rows", rewritten,
					)
				}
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
func (s *Session) matchesVenusMissionLatePreludeSensor(req SelectedAccountRequest) bool {
	localSensorShape := (len(req.Body) == 43 && req.Trailer == [4]byte{0x00, 0x00, 0x00, 0x20}) ||
		(len(req.Body) == 56 && req.Trailer == [4]byte{0x00, 0x00, 0x00, 0x90}) ||
		(len(req.Body) == 57 && req.Trailer == [4]byte{0x00, 0x00, 0x02, 0x00})
	if !s.isWorldMissionSecondaryActivity() || req.Kind != SAKind06 || !localSensorShape ||
		!bytes.HasPrefix(req.Body, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x3d, 0x55, 0xe2, 0xdc, 0x43, 0x60}) ||
		s.server == nil || s.server.Registry == nil {
		return false
	}
	return true
}

func (s *Session) shouldReleaseVenusMissionLatePrelude(req SelectedAccountRequest) bool {
	if !s.matchesVenusMissionLatePreludeSensor(req) {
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

	// Retail paces these commits at +351 ms primary, +124 ms world, +157 ms
	// first resource, and +92 ms for the resource pair. Preserve that captured
	// cross-session order. The Director-anchored caller adds the separately
	// measured RPCS3 settling interval before entering this captured cadence.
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

	// Build the first late resource while the client processes the world sensor.
	// Hardware does not publish the remaining pair on a timer: c78 causes a
	// generated 0x02be request, then c79/c80 and its completion answer that
	// request. Sending the pair after a fixed 92 ms reversed this boundary in
	// RPCS3 and made its next Director request an all-zero subtype-2 setup.
	type lateResourceBatches struct {
		target *Session
		first  []outboundMessage
	}
	resourceBatches := make([]lateResourceBatches, 0, 1)
	for _, main := range s.server.Registry.sessionsForRole("main") {
		// Preserve the captured body/context but keep the parent contiguous with
		// the sparse local resource history. Hardware reaches account version
		// 0x36 here; the local path reaches a much lower live version because it
		// intentionally omits dozens of unrelated retail pushes. Forcing 0x36
		// makes RPCS3 silently ignore c78 and skip its generated request.
		first, err := main.liveSequenceResourceFixtureMessages(ctx, ResourceFixtureVenusMissionLatePeerStateOne)
		if err != nil {
			return true, err
		}
		resourceBatches = append(resourceBatches, lateResourceBatches{target: main, first: first})
	}

	if ordinal == 0 {
		// The Director-anchored path runs outside the world socket's read loop, so
		// it can use the retail causal boundary instead of assuming a 20 ms client
		// turnaround. Hardware emits world kind 0x12 and receives the first late
		// resource 156 ms later. RPCS3 has taken as long as 693 ms to produce that
		// same request at low frame rates; sending before it reverses the branch.
		kind12At, seen, err := s.waitForVenusMissionLateKind12(ctx, 1500*time.Millisecond)
		if err != nil {
			return true, err
		}
		if seen {
			if remaining := time.Until(kind12At.Add(156 * time.Millisecond)); remaining > 0 {
				if err := waitContext(ctx, remaining); err != nil {
					return true, err
				}
			}
			slog.Info("v2 crossed Venus late kind-0x12 resource barrier",
				"session_id", s.id,
				"primary_session_id", primary.id,
			)
		} else {
			slog.Warn("v2 Venus late kind-0x12 resource barrier timed out",
				"session_id", s.id,
				"primary_session_id", primary.id,
			)
		}
	} else if err := waitContext(ctx, 157*time.Millisecond); err != nil {
		return true, err
	}
	for _, batch := range resourceBatches {
		clocks := s.server.Registry.venusActivityPrepClocks(time.Now())
		for i := range batch.first {
			if payload, rewritten := rewriteVenusLateClockResourcePayload(batch.first[i].payload, clocks); rewritten {
				batch.first[i].payload = payload
			}
		}
		// Arm before the write: the main read loop can observe the generated
		// request as soon as c78 reaches the socket.
		batch.target.markVenusLateResourcePairPending()
		if err := batch.target.enqueueBatchAndWait(ctx, batch.first); err != nil {
			return true, err
		}
	}
	slog.Info("v2 released Venus late sensor/first-resource prelude and armed generated boundary",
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
			// Hardware's peer-prep row repeats all 60 bytes previously published
			// by this client, including its live account/role flags.
			responses[i], _ = rewriteSelectedAccountResponsePeerRecordExact(responses[i], livePeerRecord)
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

func (s *Session) publishVenusMissionPeerPrep(peerPrep *venusMissionPeerPrepBurst, ordinal int, requestContext uint32) {
	if peerPrep == nil || peerPrep.primary == nil || peerPrep.world == nil {
		return
	}
	peerPrep.triggerOrdinal = ordinal
	peerPrep.triggerContext = requestContext
	peerPrep.primary.storeVenusMissionPeerPrep(peerPrep)
	peerPrep.world.storeVenusMissionPeerPrep(peerPrep)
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

func (s *Session) ensureVenusMissionPeerPrepForNativeAuthority(
	ctx context.Context,
	ordinal int,
	requestContext uint32,
) (*venusMissionPeerPrepBurst, error) {
	if peerPrep := s.venusMissionPeerPrepSnapshot(); peerPrep != nil {
		return peerPrep, nil
	}
	if s.server == nil || s.server.Registry == nil {
		return nil, nil
	}

	// The world request has arrived first in every fresh local paired-authority
	// trace. Let that socket prepare and publish the one shared burst while the
	// near-simultaneous primary request waits for it. This is also a fallback for
	// runs where the earlier live sensor does not match the heuristic arm shape.
	if s.isWorldMissionSecondaryActivity() && s.server.Registry.consumeWorldMissionPeerPrepArm() {
		peerPrep, err := s.prepareVenusMissionPeerPrepAndWorldState()
		if err != nil {
			return nil, err
		}
		if peerPrep != nil {
			s.publishVenusMissionPeerPrep(peerPrep, ordinal, requestContext)
			slog.Info("v2 prepared Venus peer reservation from native authority",
				"session_id", peerPrep.world.id,
				"primary_session_id", peerPrep.primary.id,
			)
			return peerPrep, nil
		}
	}
	return s.waitForVenusMissionPeerPrep(ctx, 500*time.Millisecond)
}

func (s *Session) sendVenusMissionPrimaryHeadFromWorldAuthority(
	ctx context.Context,
	peerPrep *venusMissionPeerPrepBurst,
	ordinal int,
	requestContext uint32,
) error {
	if peerPrep == nil || peerPrep.primary == nil || peerPrep.world != s {
		return nil
	}
	plans, planned := venusMissionPeerPrepNativeResponsePlan(
		peerPrep.primary,
		peerPrep.primary,
		peerPrep.world,
		len(peerPrep.primaryResponses),
	)
	if !planned || len(plans) != 2 {
		return nil
	}
	// The two retail authority writes are simultaneous and both precede the
	// primary membership head. A low-FPS local run can put the world authority
	// hundreds of milliseconds ahead of the primary socket. Give the real
	// primary handler ownership as soon as it appears; only use the world-side
	// recovery after a bounded omitted-authority interval.
	timer := time.NewTimer(1500 * time.Millisecond)
	defer timer.Stop()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for !peerPrep.primaryAuthorityWasSeen() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			goto omittedPrimaryAuthority
		case <-ticker.C:
		}
	}
	return nil

omittedPrimaryAuthority:
	if err := waitContext(ctx, plans[0].delayBefore); err != nil {
		return err
	}
	responses, claimed := peerPrep.claimNativePrimaryFromWorldAuthority(s)
	if !claimed {
		return nil
	}
	head := responses[plans[0].start:plans[0].end]
	primary := peerPrep.primary
	primary.noteSelectedAccountFixtureBurst(
		peerPrep.primaryReq,
		peerPrep.primaryPayload,
		[]string{SAFixtureVenusMissionPeerPrep},
		responses,
	)
	primary.traceSelectedAccountResolution(
		peerPrep.primaryReq,
		ordinal,
		requestContext,
		"cross_activity_native_world_authority_primary_peer_prep",
		[]string{SAFixtureVenusMissionPeerPrep},
		head,
	)
	if err := primary.sendSelectedAccountResponsesAndWait(ctx, head); err != nil {
		return err
	}
	peerPrep.markPrimaryHeadCommitted(primary)
	slog.Info("v2 sent Venus primary peer-prep head from paired world authority",
		"session_id", primary.id,
		"world_session_id", s.id,
	)
	return nil
}

func (s *Session) sendVenusMissionNativeWorldState(
	ctx context.Context,
	peerPrep *venusMissionPeerPrepBurst,
	req SelectedAccountRequest,
	payload []byte,
	ordinal int,
	requestContext uint32,
	decision string,
) (bool, error) {
	if !peerPrep.noteNativeWorldState(s) {
		return false, nil
	}
	fixtureNames := []string{SAFixtureVenusWorldKind06_34}
	responses := append([]SelectedAccountResponse(nil), peerPrep.worldResponses...)
	s.noteSelectedAccountFixtureBurst(req, payload, fixtureNames, responses)
	decision += "_pending_director_reservation"
	s.traceSelectedAccountResolution(req, ordinal, requestContext, decision, fixtureNames, nil)
	slog.Info("v2 held Venus native world-state response for Director reservation",
		"session_id", s.id,
		"primary_session_id", peerPrep.primary.id,
		"decision", decision,
		"response_count", len(responses),
	)
	return true, nil
}

func sendVenusMissionNativePairedCommit(
	ctx context.Context,
	primary, world *Session,
	primaryTail, worldResponses []SelectedAccountResponse,
) error {
	if primary == nil || world == nil || len(primaryTail) != 2 || len(worldResponses) != 4 {
		return errors.New("invalid Venus native paired commit")
	}
	primaryDone := make(chan error, 1)
	worldDone := make(chan error, 1)
	if err := primary.enqueueBatchInternal(ctx, primary.selectedAccountResponseMessages(primaryTail), primaryDone); err != nil {
		return err
	}
	if err := world.enqueueBatchInternal(ctx, world.selectedAccountResponseMessages(worldResponses), worldDone); err != nil {
		return err
	}
	for primaryDone != nil || worldDone != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-primaryDone:
			primaryDone = nil
			if err != nil {
				return err
			}
		case err := <-worldDone:
			worldDone = nil
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Session) hasWorldMissionSecondaryActivity() bool {
	if s == nil || s.server == nil || s.server.Registry == nil {
		return false
	}
	for _, target := range s.server.Registry.sessionsForRole("activity") {
		if target.isWorldMissionSecondaryActivity() {
			return true
		}
	}
	return false
}

func (s *Session) shouldUseVenusMissionHeartbeatPeerPrepFallback(req SelectedAccountRequest) bool {
	if req.Kind != SASendClientHeartbeat || len(req.Body) != 1311 {
		return false
	}
	// The heartbeat mapping predates the recovered native peer-prep path. Once
	// a real phase-1 Director setup has released the late prelude, let the
	// resulting 13-byte authorities claim their role-specific responses. Racing
	// the heartbeat against that prelude can otherwise consume the prepared
	// burst at the same instant as the late sensor and suppress native authority.
	return s.server == nil || s.server.Registry == nil || !s.server.Registry.worldMissionLatePreludeWasSent()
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
	nativeWorldState := s.isWorldMissionSecondaryActivity() && isVenusMissionNativeWorldStateRequest(req)
	lateHeartbeatFallback := s.shouldUseVenusMissionHeartbeatPeerPrepFallback(req)
	if s.isWorldMissionHostActivity() || (!nativeAuthority && !nativeWorldState && !lateHeartbeatFallback) {
		return false, nil
	}

	peerPrep := s.venusMissionPeerPrepSnapshot()
	if peerPrep == nil && nativeAuthority {
		var err error
		peerPrep, err = s.ensureVenusMissionPeerPrepForNativeAuthority(ctx, ordinal, requestContext)
		if err != nil {
			return true, err
		}
	}
	if peerPrep == nil && lateHeartbeatFallback {
		// The initial primary selected-account setup has three heartbeats before
		// the world-secondary connection exists. Waiting for peer prep on those
		// heartbeats delays the captured setup fixtures by two seconds apiece and
		// changes the later world sensor branch. The fallback is only meaningful
		// after the world socket that can publish the prepared burst is registered.
		if !s.hasWorldMissionSecondaryActivity() {
			return false, nil
		}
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
	omittedWorldAuthority := false
	if nativeWorldState {
		peerPrep.mu.Lock()
		worldStatePending := s == peerPrep.world && peerPrep.worldAuthoritySeen && !peerPrep.worldBatchSent
		canStandInForOmittedAuthority := s == peerPrep.world && !peerPrep.worldAuthoritySeen &&
			!peerPrep.worldBatchSent && len(req.Body) == 126
		peerPrep.mu.Unlock()
		if !worldStatePending && canStandInForOmittedAuthority {
			if peerPrep.noteNativeWorldAuthority(s) {
				// Run 193 emitted the exact captured 126-byte world-state request but
				// omitted only its immediately preceding 13-byte authority. Treat that
				// retail-shaped request as the paired authority boundary; the response
				// remains held until the native Director subtype-1 reservation.
				omittedWorldAuthority = true
				worldStatePending = true
			} else {
				peerPrep.mu.Lock()
				worldStatePending = peerPrep.worldAuthoritySeen && !peerPrep.worldBatchSent
				peerPrep.mu.Unlock()
			}
		}
		if !worldStatePending {
			return false, nil
		}
	}
	primary.markVenusPostPeerAuthPending()
	world.markVenusPostPeerAuthPending()
	if nativeAuthority && s == primary {
		peerPrep.noteNativePrimaryAuthority(s)
		// Run 203 inverted the earlier low-FPS ordering: the primary authority
		// arrived 1.25 seconds before the world authority. Treat the pair as the
		// causal gate in either direction so neither socket can publish the head
		// from only half of the captured simultaneous authority boundary.
		seen, err := peerPrep.waitForWorldAuthority(ctx, 1500*time.Millisecond)
		if err != nil {
			return true, err
		}
		if !seen {
			slog.Warn("v2 Venus world authority pair gate timed out",
				"session_id", primary.id,
				"world_session_id", world.id,
			)
		}
	}
	if omittedWorldAuthority {
		slog.Info("v2 recovered omitted Venus world authority from exact world-state request",
			"session_id", world.id,
			"primary_session_id", primary.id,
			"body_len", len(req.Body),
		)
		go func() {
			if err := s.sendVenusMissionPrimaryHeadFromWorldAuthority(ctx, peerPrep, ordinal, requestContext); err != nil && !errors.Is(err, context.Canceled) {
				slog.Warn("v2 Venus exact-world-state primary head failed", "session_id", s.id, "err", err)
			}
		}()
		return s.sendVenusMissionNativeWorldState(
			ctx,
			peerPrep,
			req,
			payload,
			ordinal,
			requestContext,
			"cross_activity_exact_world_state_omitted_authority",
		)
	}
	if nativeAuthority && s == world {
		if !peerPrep.noteNativeWorldAuthority(s) {
			return false, nil
		}
		// Hardware sends the paired 126-byte world-state request before the
		// response family. Return to the read loop now so the queued request is
		// observed instead of sleeping in this handler and reversing the order.
		s.traceSelectedAccountResolution(req, ordinal, requestContext, "cross_activity_native_world_authority_pending", nil, nil)
		slog.Info("v2 deferred Venus world state until native request",
			"session_id", world.id,
			"primary_session_id", primary.id,
		)
		go func() {
			if err := s.sendVenusMissionPrimaryHeadFromWorldAuthority(ctx, peerPrep, ordinal, requestContext); err != nil && !errors.Is(err, context.Canceled) {
				slog.Warn("v2 Venus world-authority primary head failed", "session_id", s.id, "err", err)
			}
		}()
		go func() {
			// Keep the TCP read loop free for the paired state request. Hardware's
			// authority sockets were simultaneous, but local scheduling has put
			// world authority as much as 1.08 seconds ahead of primary authority.
			// A hardware-relative +445 ms fallback can therefore publish the state
			// before the local request exists. Leave a longer safety window; the
			// actual 43- or 126-byte request claims this response immediately.
			if err := waitContext(ctx, 1200*time.Millisecond); err != nil {
				return
			}
			_, err := s.sendVenusMissionNativeWorldState(
				ctx,
				peerPrep,
				peerPrep.worldReq,
				peerPrep.worldPayload,
				ordinal,
				requestContext,
				"cross_activity_native_world_state_deadline",
			)
			if err != nil && !errors.Is(err, context.Canceled) {
				slog.Warn("v2 Venus native world-state deadline failed", "session_id", s.id, "err", err)
			}
		}()
		return true, nil
	}
	if nativeWorldState {
		decision := "cross_activity_native_world_state"
		if len(req.Body) != 126 {
			decision = "cross_activity_native_world_state_local"
		}
		return s.sendVenusMissionNativeWorldState(
			ctx,
			peerPrep,
			req,
			payload,
			ordinal,
			requestContext,
			decision,
		)
	}
	var responses []SelectedAccountResponse
	var fixtureNames []string
	decision := "cross_activity_native_peer_prep_sequence"
	if lateHeartbeatFallback {
		if !peerPrep.claimNativeSequence() {
			return false, nil
		}
		responses = make([]SelectedAccountResponse, 0, len(peerPrep.primaryResponses)+len(peerPrep.worldResponses))
		responses = append(responses, peerPrep.primaryResponses...)
		responses = append(responses, peerPrep.worldResponses...)
		fixtureNames = []string{SAFixtureVenusMissionPeerPrep, SAFixtureVenusWorldKind06_34}
		decision = "cross_activity_heartbeat_peer_prep_fallback"
	} else {
		var claimed bool
		responses, claimed = peerPrep.claimNativeRole(s)
		if !claimed {
			return false, nil
		}
		if s == primary {
			fixtureNames = []string{SAFixtureVenusMissionPeerPrep}
			decision = "cross_activity_native_primary_peer_prep"
		} else {
			fixtureNames = []string{SAFixtureVenusWorldKind06_34}
			decision = "cross_activity_native_world_state"
		}
	}

	// Hardware emits the paired request family on both role sockets at nearly
	// the same time. Fresh local traces show the same exact 13-byte authority on
	// the world socket first and the primary socket about 418 ms later. Keep both
	// native and fallback replies on their matching TCP connections. The fallback
	// has only one local trigger, but its prepared rows still describe two roles
	// and are not interchangeable between the primary and world sessions.
	s.noteSelectedAccountFixtureBurst(req, payload, fixtureNames, responses)
	s.traceSelectedAccountResolution(req, ordinal, requestContext, decision, fixtureNames, responses)
	if nativeAuthority {
		plans, planned := venusMissionPeerPrepNativeResponsePlan(s, primary, world, len(responses))
		if !planned || s != primary || len(plans) != 2 {
			return false, nil
		}
		// The head remains an independent write. Once the local completion interval
		// expires, wait until the world request has claimed its matching rows, then
		// enqueue both socket commits before waiting for either write. This keeps
		// one role from observing a committed half-state and immediately leaving.
		headPlan := plans[0]
		if err := waitContext(ctx, headPlan.delayBefore); err != nil {
			return true, err
		}
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[headPlan.start:headPlan.end]); err != nil {
			return true, err
		}
		peerPrep.markPrimaryHeadCommitted(s)
		// Hardware does not publish the account tail or world rows on a timer.
		// The head first causes a Director subtype-1 reservation exchange; only
		// that response commits the remaining selected-account state. Holding this
		// causal boundary also prevents a slow local frame from observing a
		// completed peer state before its routable host reservation exists.
		slog.Info("v2 sent Venus peer-prep head and is awaiting Director reservation",
			"session_id", s.id,
			"world_session_id", world.id,
		)
		return true, nil
	} else {
		plans, planned := venusMissionPeerPrepFallbackResponsePlan(primary, world, peerPrep.primaryResponses, peerPrep.worldResponses)
		if !planned {
			return false, nil
		}
		// Preserve the capture's global timing in one handler: primary head at
		// +137 ms, primary tail at +434 ms, then world state at +445 ms.
		for _, plan := range plans {
			if err := waitContext(ctx, plan.delayBefore); err != nil {
				return true, err
			}
			if err := plan.target.sendSelectedAccountResponsesAndWait(ctx, plan.responses); err != nil {
				return true, err
			}
		}
	}
	slog.Info("v2 answered Venus peer-prep request",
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
	if peerPrep.primaryTailSent || peerPrep.worldBatchSent {
		return nil
	}
	if !peerPrep.primaryHeadCommitted || !peerPrep.worldStateSeen || !peerPrep.directorReservationSeen {
		return nil
	}
	peerPrep.primaryTailSent = true
	peerPrep.worldBatchSent = true
	s.venusMissionPeerPrep = nil
	return peerPrep
}

func (s *Session) sendVenusMissionPeerPrepCompletion(ctx context.Context) (bool, error) {
	peerPrep := s.venusMissionPeerPrepSnapshot()
	if peerPrep == nil || peerPrep.primary != s || peerPrep.world == nil || !peerPrep.noteDirectorReservation(s) {
		return false, nil
	}
	timer := time.NewTimer(1200 * time.Millisecond)
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var reservationAt time.Time
	for {
		ready, seenAt := peerPrep.completionReady()
		if ready {
			reservationAt = seenAt
			break
		}
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case <-timer.C:
			return false, nil
		case <-ticker.C:
		}
	}
	peerPrep = s.takeVenusMissionPeerPrepAfterHead()
	if peerPrep == nil {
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
	if remaining := time.Until(reservationAt.Add(148 * time.Millisecond)); remaining > 0 {
		if err := waitContext(ctx, remaining); err != nil {
			return true, err
		}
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
		if s.server.SharedTower && s.towerMain() != session {
			continue
		}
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
	messages, err := s.resourceFixtureMessages(ctx,
		ResourceFixtureTowerSoloActivityPrepOne,
		ResourceFixtureTowerSoloActivityPrepTwo,
		ResourceFixtureTowerSoloActivityPrepThree,
		ResourceFixtureTowerSoloActivityPrepFour,
	)
	if err != nil {
		return err
	}
	rowDelay := time.Duration(0)
	if s.server != nil {
		rowDelay = s.server.ActivityPrepGateRowDelay
	}
	if rowDelay <= 0 {
		return s.enqueueBatch(ctx, messages)
	}
	for i, message := range messages {
		if err := s.enqueueBatchAndWait(ctx, []outboundMessage{message}); err != nil {
			return err
		}
		if i+1 < len(messages) {
			if err := waitContext(ctx, rowDelay); err != nil {
				return err
			}
		}
	}
	return nil
}

// scheduleMoonActivityPrepResources preserves the cross-session resource
// publication seen in the solo-authority Moon capture when the activity BAP
// listener is an external capture replayer. On retail, Moon's four main-BAP
// activity-prep rows land 3.14..3.33 seconds after the subtype-4 selection.
// The in-process activity server normally triggers the same batch from the
// second selected-account heartbeat, but an external listener cannot reach
// the v2 session registry.
func (s *Session) scheduleMoonActivityPrepResources(ctx context.Context) {
	if s == nil || s.server == nil || s.server.Registry == nil || s.server.Store == nil {
		return
	}
	delay := s.activityPrepDelay(3100 * time.Millisecond)
	go func() {
		if err := waitContext(ctx, delay); err != nil {
			return
		}
		if err := s.sendActivityPrepResources(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("v2 Moon activity-prep resource push failed",
				"session_id", s.id,
				"err", err,
			)
		}
	}()
}

// scheduleMarsActivityPrepResources covers the same external-replayer gap as
// the Moon scheduler. The Exclusion Zone capture publishes its five main-BAP
// activity-prep rows 3.04..3.24 seconds after the subtype-4 selection.
func (s *Session) scheduleMarsActivityPrepResources(ctx context.Context, fallback time.Duration) {
	if s == nil || s.server == nil || s.server.Registry == nil || s.server.Store == nil {
		return
	}
	delay := s.activityPrepDelay(fallback)
	target := time.Now().Add(delay)
	go func() {
		// Loading the five cold Mars capture rows takes roughly 2.5 seconds on
		// the local RPCS3 workload. Retail publishes them about three seconds
		// after selection; loading only after the timer made a first launch land
		// at roughly +5.5 seconds while a cache-warm second launch landed at the
		// captured boundary. Warm only the immutable raw fixtures during the
		// timer. Sequence projection still happens immediately before publication.
		if _, err := s.preloadResourceFixtures(ctx,
			ResourceFixtureTowerSoloActivityPrepOne,
			ResourceFixtureTowerSoloActivityPrepTwo,
			ResourceFixtureTowerSoloActivityPrepThree,
			ResourceFixtureTowerSoloActivityPrepFour,
		); err != nil {
			if ctx.Err() == nil {
				slog.Warn("v2 Mars activity-prep resource preload failed",
					"session_id", s.id,
					"err", err,
				)
			}
			return
		}
		gateFile := strings.TrimSpace(s.server.ActivityPrepGateFile)
		if gateFile != "" {
			// Headless/debugger runs can spend substantially longer than retail on
			// the Director card. The activity replayer publishes this marker on
			// the first compact pre-0x30 readiness request, which is the semantic
			// boundary the preparation rows must precede.
			if err := waitForActivityPostDirectorGate(ctx, gateFile, 30*time.Second); err != nil {
				if ctx.Err() == nil {
					slog.Warn("v2 Mars Director activity-prep semantic gate wait failed",
						"session_id", s.id,
						"path", gateFile,
						"err", err,
					)
				}
				return
			}
			slog.Info("v2 Mars Director activity-prep semantic gate observed",
				"session_id", s.id,
				"path", gateFile,
			)
			if gateDelay := s.server.ActivityPrepGateDelay; gateDelay > 0 {
				if err := waitContext(ctx, gateDelay); err != nil {
					return
				}
			}
		} else if remaining := time.Until(target); remaining > 0 {
			if err := waitContext(ctx, remaining); err != nil {
				return
			}
		}
		if ctx.Err() != nil {
			return
		}
		if err := s.sendActivityPrepResources(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("v2 Mars activity-prep resource push failed",
				"session_id", s.id,
				"err", err,
			)
		}
	}()
}

// preloadResourceFixtures warms immutable capture rows without claiming live
// resource sequences. The latter must remain tied to the actual publication
// order on the main session.
func (s *Session) preloadResourceFixtures(ctx context.Context, names ...string) (int, error) {
	projectionMode := s.destinationProjectionMode(ctx)
	loaded := 0
	for _, name := range names {
		for _, projectedName := range s.resourceFixtureNamesForProfile(projectionMode, name) {
			if projectedName == ResourceFixtureMarsExclusionProgressionCatchup {
				fixtures, err := LoadMarsExclusionProgressionResourceFixtures()
				if err != nil {
					return loaded, err
				}
				loaded += len(fixtures)
				continue
			}
			_, ok, err := LoadNamedResourceFixture(projectedName)
			if err != nil {
				return loaded, err
			}
			if ok {
				loaded++
			}
		}
	}
	return loaded, nil
}

func (s *Session) scheduleMarsActivityPrepResourcesAt(ctx context.Context, target time.Time) {
	if s == nil || s.server == nil || s.server.Registry == nil || s.server.Store == nil || target.IsZero() {
		return
	}
	if !s.consumeActivityPrepResourcesPush() {
		return
	}
	go func() {
		// Materialize and sequence-project the rows immediately after the
		// post-Director batch has claimed its versions. Loading these fixtures on
		// this RPCS3 workload takes a few seconds; doing that work only after a
		// timer fires made the actual publication drift well past the target.
		messages, err := s.resourceFixtureMessages(ctx,
			ResourceFixtureTowerSoloActivityPrepOne,
			ResourceFixtureTowerSoloActivityPrepTwo,
			ResourceFixtureTowerSoloActivityPrepThree,
			ResourceFixtureTowerSoloActivityPrepFour,
		)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("v2 Mars activity-prep resource preparation failed",
					"session_id", s.id,
					"err", err,
				)
			}
			return
		}
		gateFile := strings.TrimSpace(s.server.ActivityPrepGateFile)
		if gateFile != "" {
			if err := waitForActivityPostDirectorGate(ctx, gateFile, 10*time.Second); err != nil {
				if ctx.Err() == nil {
					slog.Warn("v2 Mars activity-prep semantic gate wait failed",
						"session_id", s.id,
						"path", gateFile,
						"err", err,
					)
				}
				return
			}
			slog.Info("v2 Mars activity-prep semantic gate observed",
				"session_id", s.id,
				"path", gateFile,
			)
			if gateDelay := s.server.ActivityPrepGateDelay; gateDelay > 0 {
				if err := waitContext(ctx, gateDelay); err != nil {
					return
				}
			}
		} else if remaining := time.Until(target); remaining > 0 {
			if err := waitContext(ctx, remaining); err != nil {
				return
			}
		}
		var sendErr error
		if gateFile != "" && s.server.ActivityPrepGateRowDelay > 0 {
			for i, message := range messages {
				if sendErr = s.enqueueBatchAndWait(ctx, []outboundMessage{message}); sendErr != nil {
					break
				}
				if i+1 < len(messages) {
					if sendErr = waitContext(ctx, s.server.ActivityPrepGateRowDelay); sendErr != nil {
						break
					}
				}
			}
		} else {
			sendErr = s.enqueueBatch(ctx, messages)
		}
		if sendErr != nil && ctx.Err() == nil {
			slog.Warn("v2 Mars activity-prep resource push failed",
				"session_id", s.id,
				"err", sendErr,
			)
		}
	}()
}

// scheduleCosmodromePatrolActivityPrepResources preserves the primary patrol
// capture's main/activity interleave when the activity service is an external
// replay listener. The caller selects the semantic timing anchor; the ordinary
// capture uses Director selection, while the Plains diagnostic uses handoff.
func (s *Session) scheduleCosmodromePatrolActivityPrepResources(ctx context.Context, fallback time.Duration) {
	if s == nil || s.server == nil || s.server.Registry == nil || s.server.Store == nil {
		return
	}
	delay := s.activityPrepDelay(fallback)
	go func() {
		if err := waitContext(ctx, delay); err != nil {
			return
		}
		if !s.consumeActivityPrepResourcesPush() {
			return
		}
		// Preserve the capture's sequence-claim point by materializing after the
		// launch delay, but do not publish until the external activity listener
		// observes its compact pre-0x30 0x15 readiness boundary.
		messages, err := s.resourceFixtureMessages(ctx,
			ResourceFixtureTowerSoloActivityPrepOne,
			ResourceFixtureTowerSoloActivityPrepTwo,
			ResourceFixtureTowerSoloActivityPrepThree,
			ResourceFixtureTowerSoloActivityPrepFour,
		)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("v2 Cosmodrome patrol activity-prep resource preparation failed",
					"session_id", s.id,
					"err", err,
				)
			}
			return
		}
		gateFile := strings.TrimSpace(s.server.ActivityPrepGateFile)
		if gateFile != "" {
			if err := waitForActivityPostDirectorGate(ctx, gateFile, 10*time.Second); err != nil {
				if ctx.Err() == nil {
					slog.Warn("v2 Cosmodrome patrol activity-prep semantic gate wait failed",
						"session_id", s.id,
						"path", gateFile,
						"err", err,
					)
				}
				return
			}
			slog.Info("v2 Cosmodrome patrol activity-prep semantic gate observed",
				"session_id", s.id,
				"path", gateFile,
			)
			if gateDelay := s.server.ActivityPrepGateDelay; gateDelay > 0 {
				if err := waitContext(ctx, gateDelay); err != nil {
					return
				}
			}
		}
		if err := s.sendCosmodromePatrolActivityPrepMessages(ctx, messages); err != nil && ctx.Err() == nil {
			slog.Warn("v2 Cosmodrome patrol activity-prep resource push failed",
				"session_id", s.id,
				"err", err,
			)
		}
	}()
}

func (s *Session) sendCosmodromePatrolActivityPrepMessages(ctx context.Context, messages []outboundMessage) error {
	rowDelay := time.Duration(0)
	if s != nil && s.server != nil {
		rowDelay = s.server.ActivityPrepGateRowDelay
	}
	if rowDelay <= 0 || len(messages) < 4 {
		return s.enqueueBatch(ctx, messages)
	}
	// Retail publishes the first compact/broad pair in one transport epoch,
	// then the identity row and closing account row roughly 100 ms apart.
	if err := s.enqueueBatchAndWait(ctx, messages[:2]); err != nil {
		return err
	}
	if err := waitContext(ctx, rowDelay); err != nil {
		return err
	}
	if err := s.enqueueBatchAndWait(ctx, messages[2:3]); err != nil {
		return err
	}
	if err := waitContext(ctx, rowDelay); err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages[3:])
}

func (s *Session) activityPrepDelay(fallback time.Duration) time.Duration {
	if s != nil && s.server != nil && s.server.ActivityPrepDelay > 0 {
		return s.server.ActivityPrepDelay
	}
	return fallback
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

func (s *Session) markVenusPreLateResourcePending() {
	s.mu.Lock()
	s.venusPreLateResourcePending = true
	s.mu.Unlock()
}

func (s *Session) consumeVenusPreLateResourcePending() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.venusPreLateResourcePending {
		return false
	}
	s.venusPreLateResourcePending = false
	return true
}

func (s *Session) markVenusLateResourcePairPending() {
	s.mu.Lock()
	s.venusLateResourcePairPending = true
	s.mu.Unlock()
}

func (s *Session) consumeVenusLateResourcePairPending() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.venusLateResourcePairPending {
		return false
	}
	s.venusLateResourcePairPending = false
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

func (s *Session) noteVenusMissionLateKind12(kind SelectedAccountKind, ordinal int) {
	if !s.isWorldMissionSecondaryActivity() || kind != SAIncident || ordinal != 2 {
		return
	}
	s.mu.Lock()
	if s.venusMissionLateKind12At.IsZero() {
		s.venusMissionLateKind12At = time.Now()
	}
	s.mu.Unlock()
}

func (s *Session) waitForVenusMissionLateKind12(ctx context.Context, timeout time.Duration) (time.Time, bool, error) {
	seenAt := func() time.Time {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.venusMissionLateKind12At
	}
	if at := seenAt(); !at.IsZero() {
		return at, true, nil
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return time.Time{}, false, ctx.Err()
		case <-timer.C:
			at := seenAt()
			return at, !at.IsZero(), nil
		case <-ticker.C:
			if at := seenAt(); !at.IsZero() {
				return at, true, nil
			}
		}
	}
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
	sharedPayload := s.towerDirector(req)
	peerPrepCompletionCandidate := false
	peerDialCandidate := false
	latePreludeDeadlineCandidate := false
	switch req.Subtype {
	case DirectorActivitySubtypePeerReservation:
		if len(sharedPayload) != 0 {
			payload = sharedPayload
			break
		}
		if s.canReturnVenusPeerReservation() {
			if peerPayload, ok := s.venusPeerReservationStatus(req); ok {
				payload = peerPayload
				peerPrepCompletionCandidate = true
				peerDialCandidate = true
			}
		}
		if len(payload) == 0 {
			payload = BuildNoPeerDirectorStatus(req)
		}
	case DirectorActivitySubtypePeerSetup:
		handle := s.directorPeerSetupStatusHandle(req)
		s.noteDirectorPeerSetup(req, handle)
		latePreludeDeadlineCandidate = s.claimVenusLatePreludeDeadline(req)
		payload = BuildHandleDirectorStatus(req, handle)
	case DirectorActivitySubtypeLaunchGate:
		payload = BuildLaunchGateDirectorStatus(req)
	case DirectorActivitySubtypeDirectorSelection:
		fixtureName := DirectorFixtureTowerSoloSubtype4
		launchSelection := len(req.SelectionRaw) > 0
		moonMission := launchSelection && bytes.Equal(req.SelectionRaw, moonDarkBeyondDirectorSelectionRaw)
		marsCarrierOverride := launchSelection &&
			s.server != nil &&
			s.server.ActivityLaunchOverride == ActivityLaunchOverrideMarsExclusion &&
			bytes.Equal(req.SelectionRaw, towerDirectorSelectionRaw)
		cosmodromePatrolVenusCarrierOverride := launchSelection && s.server != nil &&
			s.server.ActivityLaunchOverride == ActivityLaunchOverrideCosmodromePatrolVenusCarrier &&
			bytes.Equal(req.SelectionRaw, venusIshtarDirectorSelectionRaw)
		cosmodromePatrolCarrierOverride := launchSelection && s.server != nil &&
			((s.server.ActivityLaunchOverride == ActivityLaunchOverrideCosmodromePatrol && bytes.Equal(req.SelectionRaw, towerDirectorSelectionRaw)) ||
				cosmodromePatrolVenusCarrierOverride)
		marsMission := launchSelection && (bytes.Equal(req.SelectionRaw, marsExclusionZoneDirectorSelectionRaw) || marsCarrierOverride)
		cosmodromePatrol := launchSelection && (bytes.Equal(req.SelectionRaw, cosmodromePatrolDirectorSelectionRaw) || cosmodromePatrolCarrierOverride)
		darkWithin := bytes.Equal(req.SelectionRaw, darkWithinDirectorSelectionRaw)
		restoration := bytes.Equal(req.SelectionRaw, restorationDirectorSelectionRaw) || darkWithin
		// Ordinary launches must never implicitly opt into the Venus research
		// carrier. Explicit carrier overrides above remain available.
		worldMission := launchSelection && bytes.Equal(req.SelectionRaw, venusIshtarDirectorSelectionRaw)
		s.mu.Lock()
		s.restorationSelected = restoration
		s.mu.Unlock()
		activityKind := "restoration"
		if darkWithin {
			activityKind = "dark-within"
		}
		if cosmodromePatrol {
			activityKind = "cosmodrome-patrol"
		}
		if err := s.selectStoryInstance(ctx, restoration || (cosmodromePatrol && !cosmodromePatrolCarrierOverride), plain.Context, activityKind); err != nil {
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
			if bytes.Equal(req.SelectionRaw, venusIshtarDirectorSelectionRaw) {
				carrier = "venus-ishtar"
			}
			slog.Info("v2 applying server-selected activity launch override",
				"session_id", s.id,
				"carrier", carrier,
				"target", ActivityLaunchOverrideCosmodromePatrol,
				"selection", hex.EncodeToString(req.SelectionRaw),
			)
		}
		s.markDirectorSelection(worldMission, launchSelection)
		s.markMoonMissionSelection(moonMission)
		s.markMarsMissionSelection(marsMission)
		s.markCosmodromePatrolSelection(cosmodromePatrol)
		if bytes.Equal(req.SelectionRaw, guardianDirectorSelectionRaw) && s.guardianIntro(ctx) {
			fixtureName = "guardian-director"
		} else if restoration {
			fixtureName = directorFixtureRestoration
			if darkWithin {
				fixtureName = "dark-within-director"
			}
		} else if moonMission {
			fixtureName = DirectorFixtureMoonDarkBeyondSubtype4
			s.scheduleMoonActivityPrepResources(ctx)
		} else if marsMission {
			fixtureName = DirectorFixtureMarsExclusionZoneSubtype4
			if !isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) {
				s.scheduleMarsActivityPrepResources(ctx, 3*time.Second)
			}
		} else if cosmodromePatrol {
			fixtureName = DirectorFixtureCosmodromePatrolSubtype4
		} else if worldMission {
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
	if s.shouldHoldVenusMissionZeroPeerSetupResponse(req) {
		holdStarted := time.Now()
		headCommitted, err := s.waitForVenusMissionPrimaryHeadCommit(ctx, 2*time.Second)
		if err != nil {
			return err
		}
		if headCommitted {
			// Hardware's final subtype-1 reservation follows the primary head by
			// 129 ms. Leave that processing window before acknowledging the local
			// all-zero subtype-2 request that hardware did not emit here.
			if err := waitContext(ctx, 175*time.Millisecond); err != nil {
				return err
			}
		}
		slog.Info("v2 released held all-zero Venus peer-setup response",
			"session_id", s.id,
			"context", plain.Context,
			"head_committed", headCommitted,
			"held_ms", time.Since(holdStarted).Milliseconds(),
		)
	}
	if err := s.sendEncrypted(ctx, MsgDirectorActivityResp, plain.Context, payload); err != nil {
		return err
	}
	if peerDialCandidate {
		s.notifyVenusPeerDial()
	}
	if latePreludeDeadlineCandidate && s.server.Registry.consumeWorldMissionLatePrelude() {
		go s.sendVenusMissionLatePreludeFromDirector(ctx, plain.Context)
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

func (s *Session) canReturnVenusPeerReservation() bool {
	return s.server != nil &&
		s.server.VenusPeerReservationSequenceReady &&
		s.worldMissionSelectionActive() &&
		(s.hasDirectorPeerSetup() || s.server.RemoteHostJoinSequenceReady)
}

func (s *Session) shouldHoldVenusMissionZeroPeerSetupResponse(req DirectorActivityRequest) bool {
	if s.server == nil || s.server.Registry == nil || !s.server.VenusPeerReservationSequenceReady ||
		!s.worldMissionSelectionActive() || !s.server.Registry.worldMissionLatePreludeWasSent() ||
		req.Subtype != DirectorActivitySubtypePeerSetup || !req.PeerSetupPhasePresent ||
		req.PeerSetupPhase != 1 || len(req.PeerSetupIdentityState) != 20 {
		return false
	}
	for _, value := range req.PeerSetupIdentityState {
		if value != 0 {
			return false
		}
	}
	// On RPCS3 the zero-identity peer-setup and the world authority can reach
	// their independent TCP handlers in the same transition. Hardware sends the
	// primary membership head after the paired authorities and does not
	// acknowledge an intervening zero-identity setup. Hold only that local race
	// until the head write is committed or the bounded safety timeout expires.
	return true
}

func (s *Session) waitForVenusMissionPrimaryHeadCommit(ctx context.Context, timeout time.Duration) (bool, error) {
	if s == nil || s.server == nil || s.server.Registry == nil {
		return false, nil
	}
	committed := func() bool {
		for _, activity := range s.server.Registry.sessionsForRole("activity") {
			if activity.isWorldMissionSecondaryActivity() || activity.isWorldMissionHostActivity() {
				continue
			}
			if peerPrep := activity.venusMissionPeerPrepSnapshot(); peerPrep != nil && peerPrep.primaryHeadWasCommitted() {
				return true
			}
		}
		return false
	}
	if committed() {
		return true, nil
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-timer.C:
			return committed(), nil
		case <-ticker.C:
			if committed() {
				return true, nil
			}
		}
	}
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
		s.server.Registry.noteWorldMissionClientPeerRecord(req.PeerRecord)
		if s.server.RemoteHostJoinSequenceReady {
			s.notifyVenusPeerDial()
		}
	}
}

func (s *Session) notifyVenusPeerDial() {
	if s == nil || s.server == nil || s.server.Registry == nil || s.server.VenusPeerDial == nil {
		return
	}
	record, ok := s.server.Registry.claimWorldMissionPeerDial()
	if !ok {
		return
	}
	peerName := s.directorPeerNameSnapshot()
	s.server.VenusPeerDial(record, peerName)
	slog.Info("v2 notified Venus inbound peer dial",
		"session_id", s.id,
		"security_id", hex.EncodeToString(record[:8]),
		"peer_name", peerName,
	)
}

func (s *Session) claimVenusLatePreludeDeadline(req DirectorActivityRequest) bool {
	if s.server == nil || !s.server.VenusPeerReservationSequenceReady || !s.worldMissionSelectionActive() ||
		!req.PeerSetupPhasePresent || req.PeerSetupPhase != 1 || len(req.PeerSetupIdentityState) != 20 {
		return false
	}
	liveIdentity := false
	for _, value := range req.PeerSetupIdentityState {
		if value != 0 {
			liveIdentity = true
			break
		}
	}
	if !liveIdentity {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.venusLatePreludeDeadlineArmed {
		return false
	}
	s.venusLatePreludeDeadlineArmed = true
	return true
}

func (s *Session) sendVenusMissionLatePreludeFromDirector(ctx context.Context, requestContext uint32) {
	// sendVenusMissionLatePrelude owns the captured 351/124/157/92 ms cadence.
	// Preserve the additional local settling interval recovered in run 186. The
	// immediate controls in runs 189 and 191 skipped an intervening world request
	// and zeroed the peer identity before either socket emitted native authority.
	if err := waitContext(ctx, 579*time.Millisecond); err != nil {
		return
	}
	if s.server == nil || s.server.Registry == nil {
		return
	}
	var world *Session
	for _, candidate := range s.server.Registry.sessionsForRole("activity") {
		if !candidate.isWorldMissionSecondaryActivity() {
			continue
		}
		if world != nil {
			slog.Warn("v2 Director-anchored Venus late prelude found multiple world sessions", "session_id", s.id)
			return
		}
		world = candidate
	}
	if world == nil {
		slog.Warn("v2 Director-anchored Venus late prelude found no world session", "session_id", s.id)
		return
	}
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldKind06_33)
	if err != nil || !ok {
		slog.Warn("v2 Director-anchored Venus late prelude fixture unavailable", "session_id", s.id, "err", err)
		return
	}
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		slog.Warn("v2 Director-anchored Venus late prelude request parse failed", "session_id", s.id, "err", err)
		return
	}
	handled, err := world.sendVenusMissionLatePrelude(ctx, req, 0, requestContext)
	if err != nil {
		slog.Warn("v2 Director-anchored Venus late prelude failed", "session_id", s.id, "err", err)
		return
	}
	if handled {
		slog.Info("v2 released Venus late prelude from second Director peer setup", "session_id", s.id)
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

var moonDarkBeyondDirectorSelectionRaw = []byte{
	0x08, 0xa4, 0xe2, 0xde, 0xe9, 0x0d,
	0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06,
}

var marsExclusionZoneDirectorSelectionRaw = []byte{
	0x08, 0x84, 0x89, 0xb6, 0x9d, 0x05,
	0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06,
}

var venusIshtarDirectorSelectionRaw = []byte{
	0x08, 0xcb, 0xfc, 0x95, 0xd5, 0x0c,
	0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06,
}

var cosmodromePatrolDirectorSelectionRaw = []byte{
	0x08, 0xf4, 0xba, 0xea, 0x4f,
	0x10, 0xd7, 0xe5, 0xee, 0x83, 0x0d,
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
	if s.claimVenusApplicationChallenge() {
		payload, err := venusMissionApplicationChallengePayload()
		if err != nil {
			return err
		}
		challengeContext := s.nextAppSeq(ctx)
		messages = append(messages, outboundEncryptedMessage(MsgApplicationChallenge, challengeContext, payload))
		slog.Info("v2 sent locally authenticated Venus application challenge",
			"session_id", s.id,
			"context", challengeContext,
		)
	}
	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	if s.role == "main" && s.cosmodromePatrolSelectionActive() && s.missionInstance() == nil {
		// The Director-selection-relative timer varied by more than a second in
		// otherwise identical RPCS3 runs, sometimes publishing prep before the
		// external activity socket had even logged in. The handoff request is a
		// stable semantic anchor immediately before that socket opens.
		s.scheduleCosmodromePatrolActivityPrepResources(ctx, 1500*time.Millisecond)
	}
	return nil
}

func (s *Session) claimVenusApplicationChallenge() bool {
	if s.server == nil || !s.server.VenusPeerReservationSequenceReady || !s.worldMissionSelectionActive() {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.venusActivityHandoffCount++
	// The captured Venus launch has an ordinary handoff immediately after the
	// subtype-4 selection response. Its authenticated application challenge is
	// paired with the second handoff, after the subtype 1,1,2 Director sequence.
	if s.venusActivityHandoffCount != 2 || s.venusApplicationChallengeSent {
		return false
	}
	s.venusApplicationChallengeSent = true
	return true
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
		if parent.Type != 4 || parent.Key != accountKey && parent.Key != defaultAccountParentKey {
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

func (s *Session) resetAccountResourceSequenceAfter(list ResourceList) {
	for _, parent := range list.Parents {
		if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence == math.MaxUint32 {
			continue
		}
		s.mu.Lock()
		s.nextResourceSequence = parent.Sequence + 1
		s.mu.Unlock()
		return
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
	sequence := s.nextResourceSeq(ctx)
	var payload []byte
	if s.server.CharacterInventoryFixtureOverride == "" {
		payload, err = ProjectCharacterInventory(ctx, s.server.Store, characterID, sequence)
	} else {
		payload, err = ProjectCharacterInventoryWithOptions(ctx, s.server.Store, characterID, sequence, ProjectionOptions{
			UseFixture:  true,
			FixtureName: s.server.CharacterInventoryFixtureOverride,
		})
	}
	if err != nil {
		return err
	}
	if s.server.CharacterInventoryFixtureOverride != "" {
		slog.Info("v2 projected override character inventory fixture",
			"session_id", s.id,
			"character_id", characterID,
			"fixture", s.server.CharacterInventoryFixtureOverride,
			"resource_sequence", sequence,
		)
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
		if account, _, err := s.accountProjectionState(ctx); err == nil && strings.TrimSpace(account.ParentKeyHex) != "" {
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
	if marker == QuestProgressionZavalaRestoration {
		progression := characterProgressionMap(ctx, s.server.Store, character.ID)
		state, _ := progression["quest_progression_debug"].(map[string]any)
		previous, _ := state["marker"].(string)
		if character.RuntimeKeyHex != "200000000ef35ec8" || previous != QuestProgressionInitial975BTo98B4 {
			return s.sendGeneratedCompletion(ctx, GeneratedTokenQuestProgression, 1, plain.Context)
		}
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
	updated, err := s.server.Store.UpdateCharacterProgression(ctx, character.ID, questProgressionPatch(marker, p4Sequence))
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
		body, err := buildGameplayEquipmentBody(items)
		if err != nil {
			return err
		}
		world := ResourceList{Parents: []ResourceParent{{Type: 0, Key: defaultAccountParentKey, Sequence: s.nextResourceSeqForParent(ctx, 0, defaultAccountParentKey, 1), Children: []ResourceChild{{Token: BAP7BTokenCharacterState, Key: selectedCharacterResourceKey, Body: body}}}}}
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
