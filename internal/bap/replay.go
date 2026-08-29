package bap

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/d1-server/internal/wire"
)

type captureReplay struct {
	connections []capturedBAPConnection
	tokenPairs  []captureReplayTokenPair
}

const demonwareSockAddrWireLen = 6
const selectedAccountPostLargeStatusPollBurstMaxFrames = 8
const patrolMembershipEvent24SequenceAdvanceFrameOrder = 38034
const patrolPostMembershipSequence8FrameOrder = 38040
const patrolPostMembershipSplitClusterFrameOrder = 38042

const (
	patrolPostMembershipSplitInactive = iota
	patrolPostMembershipSplitWant11
	patrolPostMembershipSplitWantFirst15
	patrolPostMembershipSplitWantSequence9
	patrolPostMembershipSplitWantSecond15
	patrolPostMembershipSplitComplete
)

type capturedBAPConnection struct {
	index                  int
	client                 string
	server                 string
	clientFrames           []capturedBAPFrame
	serverFrames           []capturedBAPFrame
	events                 []capturedBAPFrame
	hasTimeline            bool
	firstEncryptedClientID uint16
	exchangeIndex          map[capturedReplayRequestKey][]capturedReplayIndexedExchange
	timelinePhaseAtEvent   []int
}

type capturedBAPFrame struct {
	direction                      string
	frameKind                      int
	id                             uint16
	context                        uint32
	payload                        []byte
	resource                       *ResourceList
	hasTiming                      bool
	frameTS                        float64
	frameOrder                     int
	frameOffset                    int
	inputOrder                     int
	timingFromSidecar              bool
	selectedAccountCapturedRequest []byte
	selectedAccountLiveRequest     []byte
}

type captureReplayJSONRecord struct {
	Kind        string   `json:"kind"`
	Client      string   `json:"client"`
	Server      string   `json:"server"`
	Direction   string   `json:"direction"`
	FrameKind   int      `json:"frame_kind"`
	ID          uint16   `json:"id"`
	Context     uint32   `json:"context"`
	PayloadHex  string   `json:"payload_hex"`
	FrameTS     *float64 `json:"frame_ts"`
	FrameOrder  int      `json:"frame_order"`
	FrameOffset int      `json:"frame_offset"`
}

type resourceReplayFrame struct {
	ConnectionIndex int
	Context         uint32
	FrameOrder      int
	FrameOffset     int
	List            ResourceList
}

type captureReplaySession struct {
	capture                                            *captureReplay
	conn                                               *capturedBAPConnection
	serverIndex                                        int
	eventIndex                                         int
	pendingForcedResponses                             []forcedCapturedExchange
	contextRewrites                                    map[capturedResponseKey]uint32
	activityEndpointTokens                             map[capturedResponseKey][]byte
	twoAResponseTokens                                 map[capturedResponseKey][]byte
	lastTwoBStatusBySubtype                            map[byte]capturedBAPFrame
	indexedHeads                                       map[capturedReplayRequestKey]int
	last02BEStatus                                     *capturedBAPFrame
	lastSelectedAccountFrame                           *capturedBAPFrame
	nextSelectedAccountContext                         uint32
	selectedAccountTerminalSeen                        bool
	selectedAccountTerminalResponse                    bool
	selectedAccountCapturedServiceToken                []byte
	selectedAccountLiveServiceToken                    []byte
	selectedAccountCapturedSetupRequest                []byte
	selectedAccountLiveSetupRequest                    []byte
	selectedAccountCapturedMerged171Request            []byte
	selectedAccountLiveMerged171Request                []byte
	capturedAccountIdentity                            []byte
	liveAccountIdentity                                []byte
	selectedAccountPromoted25                          bool
	selectedAccountSawNoPeerProbe                      bool
	selectedAccountPromotedPostProbe25                 bool
	selectedAccountPromoted30                          bool
	selectedAccountPromoted2F                          bool
	pendingSelectedAccount2F                           []byte
	selectedAccountPromoted23After30                   bool
	selectedAccountSeen15                              bool
	selectedAccountPre30Short15Seen                    bool
	selectedAccountActivityPrepReadySignaled           bool
	selectedAccountActivitySetupPublished              bool
	selectedAccountResponded15                         bool
	selectedAccountRespondedLarge15                    bool
	selectedAccount25CrossContinuationExchangeLimit    int
	selectedAccountSynthetic2FStatus                   bool
	selectedAccountAllow25To23                         bool
	selectedAccountAllow25Across24To15                 bool
	selectedAccountAllow25Across24To15AfterSeen15      bool
	selectedAccountAllowPost2FPoll                     bool
	selectedAccountAllowPost25Poll                     bool
	selectedAccountPost25PollFullContinuation          bool
	selectedAccountPost25PollBurstContinuation         bool
	selectedAccountPost25PollExactOnly                 bool
	selectedAccountPost25PollStatusOnly                bool
	selectedAccountStatusOnPreservedNonStatus15Polls   bool
	selectedAccountStrict06ResponseBurstMatch          bool
	selectedAccountPreferPost30Polls                   bool
	selectedAccountPost30NoResponse25                  bool
	selectedAccountPromotePostProbe25                  bool
	selectedAccountPromotePostProbe15                  bool
	selectedAccountAllow15As30                         bool
	selectedAccountAllow15As11                         bool
	selectedAccountAllow0FAs30                         bool
	selectedAccountDisablePre30Short15Borrow           bool
	selectedAccountDeferFirstPre30PollForNative30      bool
	selectedAccountDeferredFirstPre30Poll              bool
	selectedAccountNormalizeLate25MarsHeartbeat        bool
	selectedAccountDeferShort15At24                    bool
	selectedAccountPromotePost15Skipped24Response      bool
	selectedAccountDropFirst25Status                   bool
	selectedAccountDroppedFirst25                      bool
	selectedAccountDeferredShort15EventIndex           int
	selectedAccountDeferredShort15PollCount            int
	selectedAccountDeferred24EventIndex                int
	selectedAccountDeferred24PollCount                 int
	selectedAccountReleasedResponding24EventIndex      int
	selectedAccountReleaseResponding24AfterPolls       int
	selectedAccountDeferred25EventIndex                int
	selectedAccountDeferred25PollCount                 int
	selectedAccountReleaseResponding25AfterPolls       int
	selectedAccountDeferredNoResponse24EventIndex      int
	selectedAccountDeferredNoResponse24PollCount       int
	selectedAccountReleaseNoResponse24AfterPolls       int
	selectedAccountDeferred06EventIndex                int
	selectedAccountDeferred06PollCount                 int
	selectedAccountReleaseNonStatus06AfterPolls        int
	selectedAccountReleaseNonStatus15AfterPolls        int
	selectedAccountReleaseNonStatus15ToLiveAfterPolls  int
	selectedAccountDeferredTerminal15EventIndex        int
	selectedAccountDeferredTerminal15PollCount         int
	selectedAccountReleaseTerminal15AfterPolls         int
	selectedAccountProbeMode                           string
	selectedAccount30StatusRewriteMode                 string
	pendingSelectedAccountTerminal                     []capturedBAPFrame
	selectedAccountDeferredTerminalAtPending15         bool
	selectedAccountDeferredUnmatchedTerminal           bool
	activityEndpointEnd                                int
	pastPromotionSent                                  map[capturedReplayFrameKey]bool
	launchPromotionStoppedAtEndpoint                   bool
	syntheticNoPeerEndpointBypass                      bool
	pendingEndpointLaunchTail                          []capturedBAPFrame
	liveLaunchSubtypeSince02BE                         bool
	preserveZeroActivityEndpointToken                  bool
	preferNoPeerApplicationChallenge                   bool
	bypassLaunchSubtypeForEndpoint                     bool
	suppressActivityStatePromotion                     bool
	suppressStatusReportPromotion                      bool
	suppressLaunchSubtypePromotion                     bool
	suppressLaunchSkippedPromotion                     bool
	preservePreActivityLaunchCompletionRecords         bool
	selectedAccountTerminalMode                        string
	patrolActivityStateGlobalSwapPending               bool
	patrolActivityAuthorityGlobalRows                  int
	selectedAccountPreservePatrolActivityStatePhase    bool
	selectedAccountDelayPatrolActivityStatePhaseTo25   bool
	selectedAccountPromotePatrolPrimaryStateAt25       bool
	selectedAccountPreservePatrolPrimaryLocalPost30    bool
	selectedAccountRepublishPatrolPrimaryReadyState    bool
	selectedAccountAllowPatrolMembershipEvent24Advance bool
	selectedAccountAdaptPatrolPostMembershipSplit      bool
	selectedAccountAllowPatrolCombinedLocalMembership  bool
	patrolPostMembershipSplitStage                     int
	patrolPrimarySaw30                                 bool
	patrolPrimaryContinuationSent                      bool
	patrolPrimaryPost30PollStatusIndex                 int
	patrolPrimaryMembershipSent                        bool
	patrolPrimaryPostMembershipSent                    bool
	patrolOasisLocalEventSent                          bool
	patrolPrimaryActivityStateCarrier                  replayPatrolPrimaryActivityStateCarrier
	patrolPrimaryActivityStateCarrierCached            bool
	patrolPrimaryActivityStateCarrierOK                bool
	patrolPrimaryActivityStatePromotedAtBootstrap      bool
	patrolPrimaryReadyRepublishPollCount               int
	patrolPrimaryReadyRepublished                      bool
	pendingPatrolActivityStateCapturedRequest          []byte
	pendingPatrolActivityStateFrames                   []capturedBAPFrame
}

type forcedCapturedExchange struct {
	clientFrame  capturedBAPFrame
	clientFrames []capturedBAPFrame
	serverFrames []capturedBAPFrame
	endIndex     int
}

type capturedReplayRequestKey struct {
	id          uint16
	token       uint16
	payloadLen  int
	fingerprint string
}

type capturedReplayIndexedExchange struct {
	eventIndex int
	endIndex   int
	phase      int
	exchange   forcedCapturedExchange
}

type capturedReplayFrameKey struct {
	id          uint16
	context     uint32
	frameOrder  int
	frameOffset int
	inputOrder  int
}

func (e forcedCapturedExchange) allClientFrames() []capturedBAPFrame {
	if len(e.clientFrames) > 0 {
		return e.clientFrames
	}
	return []capturedBAPFrame{e.clientFrame}
}

type capturedResponseKey struct {
	id      uint16
	context uint32
}

type captureReplaySessionOptions struct {
	PreserveZeroActivityEndpointToken                  bool
	PreferNoPeerApplicationChallenge                   bool
	BypassLaunchSubtypeForEndpoint                     bool
	SuppressActivityStatePromotion                     bool
	SuppressStatusReportPromotion                      bool
	SuppressLaunchSubtypePromotion                     bool
	SuppressLaunchSkippedPromotion                     bool
	PreservePreActivityLaunchCompletionRecords         bool
	SelectedAccountAllow25To23                         bool
	SelectedAccountAllow25Across24To15                 bool
	SelectedAccountAllow25Across24To15AfterSeen15      bool
	SelectedAccount25CrossContinuationExchangeLimit    int
	SelectedAccountSynthetic2FStatus                   bool
	SelectedAccountAllowPost2FPoll                     bool
	SelectedAccountAllowPost25Poll                     bool
	SelectedAccountPost25PollFullContinuation          bool
	SelectedAccountPost25PollBurstContinuation         bool
	SelectedAccountPost25PollExactOnly                 bool
	SelectedAccountPost25PollStatusOnly                bool
	SelectedAccountStatusOnPreservedNonStatus15Polls   bool
	SelectedAccountStrict06ResponseBurstMatch          bool
	SelectedAccountPreferPost30Polls                   bool
	SelectedAccountPost30NoResponse25                  bool
	SelectedAccountPromotePostProbe25                  bool
	SelectedAccountPromotePostProbe15                  bool
	SelectedAccountAllow15As30                         bool
	SelectedAccountAllow15As11                         bool
	SelectedAccountAllow0FAs30                         bool
	SelectedAccountDisablePre30Short15Borrow           bool
	SelectedAccountDeferFirstPre30PollForNative30      bool
	SelectedAccountNormalizeLate25MarsHeartbeat        bool
	SelectedAccountDeferShort15At24                    bool
	SelectedAccountPromotePost15Skipped24Response      bool
	SelectedAccountDropFirst25Status                   bool
	SelectedAccountReleaseResponding24AfterPolls       int
	SelectedAccountReleaseResponding25AfterPolls       int
	SelectedAccountReleaseNoResponse24AfterPolls       int
	SelectedAccountReleaseNonStatus06AfterPolls        int
	SelectedAccountReleaseNonStatus15AfterPolls        int
	SelectedAccountReleaseNonStatus15ToLiveAfterPolls  int
	SelectedAccountReleaseTerminal15AfterPolls         int
	SelectedAccountProbeMode                           string
	SelectedAccount30StatusRewriteMode                 string
	SelectedAccountTerminalMode                        string
	SelectedAccountPreservePatrolActivityStatePhase    bool
	SelectedAccountDelayPatrolActivityStatePhaseTo25   bool
	SelectedAccountPromotePatrolPrimaryStateAt25       bool
	SelectedAccountPreservePatrolPrimaryLocalPost30    bool
	SelectedAccountRepublishPatrolPrimaryReadyState    bool
	SelectedAccountAllowPatrolMembershipEvent24Advance bool
	SelectedAccountAdaptPatrolPostMembershipSplit      bool
	SelectedAccountAllowPatrolCombinedLocalMembership  bool
}

type captureReplayTokenPair struct {
	source string
	key    []byte
	macKey []byte
}

type captureReplayHTTPSFlowRecord struct {
	Host    string `json:"host"`
	Request struct {
		Path string `json:"path"`
	} `json:"request"`
	Response struct {
		BodyB64 string `json:"body_b64"`
	} `json:"response"`
}

var captureReplayAliases = map[string]string{
	"character-select-20260527":       "captures/ps3/traffic/20260527-002932/decrypted-retail-preface-timed/decrypted_bap.jsonl",
	"titan-light8":                    "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl",
	"titan-light8-20260529":           "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl",
	"titan-light8-raw-20260529":       "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl",
	"tower-load-20260528":             "captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl",
	"tower-launch-20260529":           "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap_titan_light8_tower_merge.jsonl",
	"tower-launch-raw-20260529":       "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl",
	"tower-solo-20260601":             "captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl",
	"tower-solo-raw-20260601":         "captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl",
	"tower-solo-whole-20260601":       "captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl",
	"tower-solo-gold":                 "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl",
	"tower-solo-20260608-231100":      "captures/ps3/traffic/20260608-231100/decrypted/decrypted_bap.jsonl",
	"tower-solo-20260608-231354":      "captures/ps3/traffic/20260608-231354/decrypted/decrypted_bap.jsonl",
	"tower-solo-20260608-231701":      "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl",
	"tower-solo-gold-20260604":        "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl",
	"tower-solo-gold-20260604-192149": "captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl",
	"tower-peerful-20260604-192525":   "captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl",
}

const (
	selectedAccountRewriteModeRequestSpans                      = "request-spans"
	selectedAccountRewriteModeRequestSpansZeroIdentity          = "request-spans-zero-identity"
	selectedAccountRewriteModeRequestSpansZeroSetupIdentity     = "request-spans-zero-setup-identity"
	selectedAccountRewriteModeRequestSpansPreserveSetupIdentity = "request-spans-zero-identity-preserve-setup-identity"
	selectedAccountRewriteModeSessionID                         = "session-id"
	selectedAccountRewriteModeJoinResult                        = "join-result-session-id"
	selectedAccountRewriteModeJoinResultLiveEcho                = "join-result-live-request-echo"
	selectedAccountRewriteModeTokenOnly                         = "token-only"
	selectedAccountRewriteModeOff                               = "off"

	selectedAccount30StatusRewriteModeOff                   = "off"
	selectedAccount30StatusRewriteModeCaptured              = "captured"
	selectedAccount30StatusRewriteModeLive                  = "live"
	selectedAccount30StatusRewriteModeLivePlusCapturedDelta = "live-plus-captured-delta"

	selectedAccountTerminalModeCapture                              = "capture"
	selectedAccountTerminalModeDrop0B                               = "drop-0b"
	selectedAccountTerminalModeFirst                                = "first"
	selectedAccountTerminalModeDefer                                = "defer"
	selectedAccountTerminalModeMinimal                              = "minimal"
	selectedAccountTerminalModeStatus                               = "terminal-status"
	selectedAccountTerminalModePrototype                            = "terminal-prototype"
	selectedAccountTerminalModeContinuity                           = "continuity"
	selectedAccountTerminalModeContinuityPost15Status               = "continuity-post15-status"
	selectedAccountTerminalModeContinuityPost1525Status             = "continuity-post15-25-status"
	selectedAccountTerminalModeContinuityPollPost15                 = "continuity-poll-post15-status"
	selectedAccountTerminalModeContinuityPost15State                = "continuity-post15-state"
	selectedAccountTerminalModeMinimalPost15State                   = "minimal-post15-state"
	selectedAccountTerminalModeMinimalPollPost15State               = "minimal-poll-post15-state"
	selectedAccountTerminalModeMinimalPollPost15StateDrain          = "minimal-poll-post15-state-drain-continuation"
	selectedAccountTerminalModeMinimalPollPost15StatePrototype      = "minimal-poll-post15-state-terminal-prototype"
	selectedAccountTerminalModeMinimalPollPost15StatePost25Status   = "minimal-poll-post15-state-post25-status"
	selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A = "minimal-poll-post15-state-post25-status-1a-capture"

	selectedAccountProbeModeMinimal = "minimal"
	selectedAccountProbeModeDefer   = "defer"
)

// KnownSelectedAccountRewriteModes returns payload adaptation policies for
// replayed selected-account responses.
func KnownSelectedAccountRewriteModes() []string {
	return []string{
		selectedAccountRewriteModeRequestSpans,
		selectedAccountRewriteModeRequestSpansZeroIdentity,
		selectedAccountRewriteModeRequestSpansZeroSetupIdentity,
		selectedAccountRewriteModeRequestSpansPreserveSetupIdentity,
		selectedAccountRewriteModeSessionID,
		selectedAccountRewriteModeJoinResult,
		selectedAccountRewriteModeJoinResultLiveEcho,
		selectedAccountRewriteModeTokenOnly,
		selectedAccountRewriteModeOff,
	}
}

// KnownSelectedAccount30StatusRewriteModes returns diagnostic policies for
// adapting the first word in selected-account 0x30 status responses.
func KnownSelectedAccount30StatusRewriteModes() []string {
	return []string{
		selectedAccount30StatusRewriteModeOff,
		selectedAccount30StatusRewriteModeCaptured,
		selectedAccount30StatusRewriteModeLive,
		selectedAccount30StatusRewriteModeLivePlusCapturedDelta,
	}
}

// KnownSelectedAccountTerminalModes returns replay policies for live activity
// selected-account terminal requests whose tail fields do not match capture.
func KnownSelectedAccountTerminalModes() []string {
	return []string{
		selectedAccountTerminalModeCapture,
		selectedAccountTerminalModeDrop0B,
		selectedAccountTerminalModeFirst,
		selectedAccountTerminalModeDefer,
		selectedAccountTerminalModeMinimal,
		selectedAccountTerminalModeStatus,
		selectedAccountTerminalModePrototype,
		selectedAccountTerminalModeContinuity,
		selectedAccountTerminalModeContinuityPost15Status,
		selectedAccountTerminalModeContinuityPost1525Status,
		selectedAccountTerminalModeContinuityPollPost15,
		selectedAccountTerminalModeContinuityPost15State,
		selectedAccountTerminalModeMinimalPost15State,
		selectedAccountTerminalModeMinimalPollPost15State,
		selectedAccountTerminalModeMinimalPollPost15StateDrain,
		selectedAccountTerminalModeMinimalPollPost15StatePrototype,
		selectedAccountTerminalModeMinimalPollPost15StatePost25Status,
		selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A,
	}
}

// KnownSelectedAccountProbeModes returns replay policies for local no-peer
// selected-account 0x0c/0x0d probes that do not exist in the selected capture
// branch.
func KnownSelectedAccountProbeModes() []string {
	return []string{
		selectedAccountProbeModeMinimal,
		selectedAccountProbeModeDefer,
	}
}

// KnownReplayCaptureAliases returns the built-in replay capture names accepted
// by Server.ReplayCapture in addition to explicit file paths.
func KnownReplayCaptureAliases() []string {
	aliases := make([]string, 0, len(captureReplayAliases))
	for alias := range captureReplayAliases {
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	return aliases
}

func loadCaptureReplay(path string) (*captureReplay, error) {
	resolvedPath := resolveCaptureReplayPath(path)
	f, err := os.Open(resolvedPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var replay captureReplay
	var current *capturedBAPConnection
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var rec captureReplayJSONRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("parse replay line %d: %w", lineNo, err)
		}

		switch rec.Kind {
		case "bap_connection":
			replay.connections = append(replay.connections, capturedBAPConnection{
				index:  len(replay.connections),
				client: rec.Client,
				server: rec.Server,
			})
			current = &replay.connections[len(replay.connections)-1]
		case "bap_frame":
			if current == nil {
				replay.connections = append(replay.connections, capturedBAPConnection{})
				current = &replay.connections[len(replay.connections)-1]
			}
			payload, err := decodeCapturePayloadHex(rec.PayloadHex)
			if err != nil {
				return nil, fmt.Errorf("parse replay line %d payload: %w", lineNo, err)
			}
			frame := capturedBAPFrame{
				direction:   rec.Direction,
				frameKind:   rec.FrameKind,
				id:          rec.ID,
				context:     rec.Context,
				payload:     payload,
				hasTiming:   rec.FrameTS != nil,
				frameOrder:  rec.FrameOrder,
				frameOffset: rec.FrameOffset,
				inputOrder:  len(current.events),
			}
			if rec.ID == 0x7b {
				// Older unit tests and ad hoc replay snippets use short marker
				// payloads for 0x7b. Keep those raw, but attach the structured
				// model whenever the payload is a real resource list.
				list, err := ParseResourceListPayload(payload)
				if err == nil {
					frame.resource = &list
				}
			}
			if rec.FrameTS != nil {
				frame.frameTS = *rec.FrameTS
				current.hasTimeline = true
			}
			current.events = append(current.events, frame)
			switch rec.Direction {
			case "client_to_server":
				current.clientFrames = append(current.clientFrames, frame)
				if current.firstEncryptedClientID == 0 && frame.isEncrypted() {
					current.firstEncryptedClientID = frame.id
				}
			case "server_to_client":
				current.serverFrames = append(current.serverFrames, frame)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if err := replay.applyCaptureReplayTimingSidecar(resolvedPath); err != nil {
		return nil, err
	}
	tokenPairs, err := loadCaptureReplaySignOnTokenPairs(resolvedPath)
	if err != nil {
		return nil, err
	}
	replay.tokenPairs = tokenPairs

	for i := range replay.connections {
		replay.connections[i].index = i
		if replay.connections[i].hasTimeline {
			replay.connections[i].sortTimeline()
			replay.connections[i].buildExchangeIndex()
		}
	}
	if len(replay.connections) == 0 {
		return nil, fmt.Errorf("capture replay %q has no BAP connections", resolvedPath)
	}
	return &replay, nil
}

func resolveCaptureReplayPath(path string) string {
	path = strings.TrimSpace(path)
	if mapped, ok := captureReplayAliases[path]; ok {
		return resolveRepoRelativePath(mapped)
	}
	return resolveRepoRelativePath(path)
}

type captureReplayTimingKey struct {
	direction  string
	frameKind  int
	id         uint16
	payloadHex string
}

type captureReplayTiming struct {
	frameTS     float64
	frameOrder  int
	frameOffset int
}

func (r *captureReplay) applyCaptureReplayTimingSidecar(path string) error {
	sidecarPath := captureReplayTimingSidecarPath(path)
	if sidecarPath == "" {
		return nil
	}
	timings, err := loadCaptureReplayTimingSidecar(sidecarPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(timings) == 0 {
		return nil
	}

	heads := make(map[captureReplayTimingKey]int, len(timings))
	for connIndex := range r.connections {
		conn := &r.connections[connIndex]
		eligible := captureReplayTimingSidecarEligibleEvents(conn)
		if len(eligible) == 0 {
			continue
		}
		applied := make(map[capturedReplayFrameKey]captureReplayTiming)
		for i := range conn.events {
			if !eligible[i] {
				continue
			}
			if conn.events[i].hasTiming {
				continue
			}
			timing, ok := nextCaptureReplayTiming(timings, heads, captureReplayTimingKeyForFrame(conn.events[i]))
			if !ok {
				continue
			}
			frameKey := capturedReplayKeyForFrame(conn.events[i])
			setCaptureReplayFrameTiming(&conn.events[i], timing, true)
			applied[frameKey] = timing
		}
		for i := range conn.clientFrames {
			if timing, ok := applied[capturedReplayKeyForFrame(conn.clientFrames[i])]; ok && !conn.clientFrames[i].hasTiming {
				setCaptureReplayFrameTiming(&conn.clientFrames[i], timing, true)
			}
		}
		for i := range conn.serverFrames {
			if timing, ok := applied[capturedReplayKeyForFrame(conn.serverFrames[i])]; ok && !conn.serverFrames[i].hasTiming {
				setCaptureReplayFrameTiming(&conn.serverFrames[i], timing, true)
			}
		}
	}
	return nil
}

func captureReplayTimingSidecarEligibleEvents(conn *capturedBAPConnection) map[int]bool {
	eligible := make(map[int]bool)
	for i := 0; i < len(conn.events); i++ {
		if conn.events[i].direction != "client_to_server" || conn.events[i].id != 0x10 {
			continue
		}
		eligible[i] = true
		for j := i + 1; j < len(conn.events); j++ {
			if conn.events[j].direction == "client_to_server" {
				break
			}
			eligible[j] = true
		}
	}
	return eligible
}

func captureReplayTimingSidecarPath(path string) string {
	base := filepath.Base(path)
	if !strings.HasSuffix(base, "_merge.jsonl") {
		return ""
	}
	return filepath.Join(filepath.Dir(path), "decrypted_bap.jsonl")
}

func captureReplayHTTPSFlowsPath(path string) string {
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "decrypted" {
		dir = filepath.Dir(dir)
	}
	return filepath.Join(dir, "https_flows.jsonl")
}

func loadCaptureReplaySignOnTokenPairs(path string) ([]captureReplayTokenPair, error) {
	flowPath := captureReplayHTTPSFlowsPath(path)
	f, err := os.Open(flowPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var out []captureReplayTokenPair
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var rec captureReplayHTTPSFlowRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("parse replay HTTPS flow line %d: %w", lineNo, err)
		}
		if rec.Response.BodyB64 == "" {
			continue
		}
		body, err := base64.StdEncoding.DecodeString(rec.Response.BodyB64)
		if err != nil {
			return nil, fmt.Errorf("parse replay HTTPS flow line %d body: %w", lineNo, err)
		}
		pairs, err := captureReplaySignOnTokenPairsFromResponse(body)
		if err != nil {
			continue
		}
		source := rec.Host
		if rec.Request.Path != "" {
			source += rec.Request.Path
		}
		for _, pair := range pairs {
			pair.source = source
			out = append(out, pair)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func captureReplaySignOnTokenPairsFromResponse(body []byte) ([]captureReplayTokenPair, error) {
	root, err := wire.Parse(body)
	if err != nil {
		return nil, err
	}
	var out []captureReplayTokenPair
	for _, field := range root {
		if field.Number != 2 || field.Type != wire.TypeBytes {
			continue
		}
		success, err := wire.Parse(field.Bytes)
		if err != nil {
			continue
		}
		var key, macKey []byte
		for _, successField := range success {
			if successField.Type != wire.TypeBytes {
				continue
			}
			switch successField.Number {
			case 2:
				key = successField.Bytes
			case 3:
				macKey = successField.Bytes
			}
		}
		if len(key) >= 16 && len(macKey) >= 16 {
			out = append(out, captureReplayTokenPair{
				key:    append([]byte(nil), key...),
				macKey: append([]byte(nil), macKey...),
			})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("SignOn response contains no BAP token pair")
	}
	return out, nil
}

func loadCaptureReplayTimingSidecar(path string) (map[captureReplayTimingKey][]captureReplayTiming, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := make(map[captureReplayTimingKey][]captureReplayTiming)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var rec captureReplayJSONRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("parse replay timing sidecar line %d: %w", lineNo, err)
		}
		if rec.Kind != "bap_frame" || rec.FrameTS == nil {
			continue
		}
		payloadHex, err := normalizeCaptureReplayPayloadHex(rec.PayloadHex)
		if err != nil {
			return nil, fmt.Errorf("parse replay timing sidecar line %d payload: %w", lineNo, err)
		}
		key := captureReplayTimingKey{
			direction:  rec.Direction,
			frameKind:  rec.FrameKind,
			id:         rec.ID,
			payloadHex: payloadHex,
		}
		out[key] = append(out[key], captureReplayTiming{
			frameTS:     *rec.FrameTS,
			frameOrder:  rec.FrameOrder,
			frameOffset: rec.FrameOffset,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func nextCaptureReplayTiming(timings map[captureReplayTimingKey][]captureReplayTiming, heads map[captureReplayTimingKey]int, key captureReplayTimingKey) (captureReplayTiming, bool) {
	options := timings[key]
	if len(options) == 0 {
		return captureReplayTiming{}, false
	}
	head := heads[key]
	if head >= len(options) {
		return options[len(options)-1], true
	}
	heads[key] = head + 1
	return options[head], true
}

func captureReplayTimingKeyForFrame(frame capturedBAPFrame) captureReplayTimingKey {
	return captureReplayTimingKey{
		direction:  frame.direction,
		frameKind:  frame.frameKind,
		id:         frame.id,
		payloadHex: hex.EncodeToString(frame.payload),
	}
}

func setCaptureReplayFrameTiming(frame *capturedBAPFrame, timing captureReplayTiming, fromSidecar bool) {
	frame.hasTiming = true
	frame.timingFromSidecar = fromSidecar
	frame.frameTS = timing.frameTS
	frame.frameOrder = timing.frameOrder
	frame.frameOffset = timing.frameOffset
}

func resolveRepoRelativePath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	if _, err := os.Stat(path); err == nil {
		return path
	}

	dir, err := os.Getwd()
	if err != nil {
		return path
	}
	for {
		candidate := filepath.Join(dir, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return path
		}
		dir = parent
	}
}

func decodeCapturePayloadHex(text string) ([]byte, error) {
	text, err := normalizeCaptureReplayPayloadHex(text)
	if err != nil {
		return nil, err
	}
	if text == "" {
		return nil, nil
	}
	return hex.DecodeString(text)
}

func normalizeCaptureReplayPayloadHex(text string) (string, error) {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "0x")
	if len(text)%2 != 0 {
		return "", fmt.Errorf("odd-length hex string")
	}
	if _, err := hex.DecodeString(text); err != nil {
		return "", err
	}
	return strings.ToLower(text), nil
}

func (f capturedBAPFrame) isEncrypted() bool {
	if f.frameKind == 1 {
		return true
	}
	if f.frameKind == 2 {
		return false
	}
	switch f.id {
	case 0x1e, 0x1f, 0x19, 0x1a:
		return false
	default:
		return true
	}
}

func (f capturedBAPFrame) wirePayload() ([]byte, error) {
	if f.resource == nil {
		return f.payload, nil
	}
	return f.resource.MarshalPayload()
}

func (c *capturedBAPConnection) sortTimeline() {
	sort.SliceStable(c.events, func(i, j int) bool {
		a := c.events[i]
		b := c.events[j]
		aTimelineTiming := a.hasTimelineSortTiming()
		bTimelineTiming := b.hasTimelineSortTiming()
		if aTimelineTiming != bTimelineTiming {
			return aTimelineTiming
		}
		if aTimelineTiming && bTimelineTiming && a.frameTS != b.frameTS {
			return a.frameTS < b.frameTS
		}
		if aTimelineTiming && bTimelineTiming && a.frameOrder != b.frameOrder {
			return a.frameOrder < b.frameOrder
		}
		if !aTimelineTiming && !bTimelineTiming {
			return a.inputOrder < b.inputOrder
		}
		if a.direction != b.direction {
			return a.direction == "client_to_server"
		}
		return a.frameOffset < b.frameOffset
	})
}

func (f capturedBAPFrame) hasTimelineSortTiming() bool {
	return f.hasTiming && !f.timingFromSidecar
}

func (c *capturedBAPConnection) buildExchangeIndex() {
	c.exchangeIndex = make(map[capturedReplayRequestKey][]capturedReplayIndexedExchange)
	c.timelinePhaseAtEvent = make([]int, len(c.events)+1)

	phase := 0
	phasePos := 0
	for i := 0; i < len(c.events); {
		for i < len(c.events) {
			frame := c.events[i]
			if frame.direction == "client_to_server" && frame.isEncrypted() {
				break
			}
			i++
		}
		if i >= len(c.events) {
			break
		}

		start := i
		var clientFrames []capturedBAPFrame
		var clientIndexes []int
		for i < len(c.events) {
			frame := c.events[i]
			if frame.direction != "client_to_server" {
				break
			}
			if frame.isEncrypted() {
				clientFrames = append(clientFrames, frame)
				clientIndexes = append(clientIndexes, i)
			}
			i++
		}

		var serverFrames []capturedBAPFrame
		for i < len(c.events) {
			frame := c.events[i]
			if frame.direction == "client_to_server" {
				break
			}
			if frame.isEncrypted() {
				serverFrames = append(serverFrames, frame)
			}
			i++
		}
		end := i

		for phasePos < start {
			c.timelinePhaseAtEvent[phasePos] = phase
			phasePos++
		}
		for phasePos < end {
			c.timelinePhaseAtEvent[phasePos] = phase
			phasePos++
		}

		_, responseExchanges := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
		for _, exchange := range responseExchanges {
			eventIndex := capturedClientEventIndex(exchange.clientFrame, clientFrames, clientIndexes)
			if eventIndex < 0 {
				continue
			}
			key := capturedReplayRequestKeyForFrame(exchange.clientFrame)
			c.exchangeIndex[key] = append(c.exchangeIndex[key], capturedReplayIndexedExchange{
				eventIndex: eventIndex,
				endIndex:   end,
				phase:      phase,
				exchange:   exchange,
			})
		}

		if capturedReplayClusterEndsPhase(clientFrames) {
			phase++
		}
	}

	for phasePos <= len(c.events) {
		c.timelinePhaseAtEvent[phasePos] = phase
		phasePos++
	}
}

func capturedClientEventIndex(frame capturedBAPFrame, clientFrames []capturedBAPFrame, clientIndexes []int) int {
	for i, clientFrame := range clientFrames {
		if capturedClientFramesEqual(clientFrame, frame) {
			return clientIndexes[i]
		}
	}
	return -1
}

func capturedReplayClusterEndsPhase(clientFrames []capturedBAPFrame) bool {
	hasDirectorRequest := false
	hasDirectorCompletion := false
	hasDirectorStatus := false
	for _, frame := range clientFrames {
		switch frame.id {
		case 0x79, 0x12e, 0x17:
			return true
		case 0x20:
			hasDirectorRequest = true
		case 0x0a:
			hasDirectorCompletion = capturedZeroAToken(frame.payload) == 0x0068 || hasDirectorCompletion
		case 0x12:
			hasDirectorStatus = true
		}
	}
	return hasDirectorRequest && hasDirectorCompletion && hasDirectorStatus
}

func (c *capturedBAPConnection) phaseAtEventIndex(eventIndex int) int {
	if len(c.timelinePhaseAtEvent) == 0 {
		return 0
	}
	if eventIndex < 0 {
		return c.timelinePhaseAtEvent[0]
	}
	if eventIndex >= len(c.timelinePhaseAtEvent) {
		return c.timelinePhaseAtEvent[len(c.timelinePhaseAtEvent)-1]
	}
	return c.timelinePhaseAtEvent[eventIndex]
}

func (r *captureReplay) resourceFrames() []resourceReplayFrame {
	var out []resourceReplayFrame
	for i := range r.connections {
		conn := &r.connections[i]
		for _, frame := range conn.serverFrames {
			if frame.id != 0x7b || frame.resource == nil {
				continue
			}
			out = append(out, resourceReplayFrame{
				ConnectionIndex: i,
				Context:         frame.context,
				FrameOrder:      frame.frameOrder,
				FrameOffset:     frame.frameOffset,
				List:            frame.resource.Clone(),
			})
		}
	}
	return out
}

func (r *captureReplay) newSession() *captureReplaySession {
	return r.newSessionWithOptions(captureReplaySessionOptions{})
}

func (r *captureReplay) newSessionWithOptions(options captureReplaySessionOptions) *captureReplaySession {
	terminalMode := options.SelectedAccountTerminalMode
	if terminalMode == "" {
		terminalMode = selectedAccountTerminalModeCapture
	}
	probeMode := options.SelectedAccountProbeMode
	if probeMode == "" {
		probeMode = selectedAccountProbeModeMinimal
	}
	return &captureReplaySession{
		capture:                                            r,
		preserveZeroActivityEndpointToken:                  options.PreserveZeroActivityEndpointToken,
		preferNoPeerApplicationChallenge:                   options.PreferNoPeerApplicationChallenge,
		bypassLaunchSubtypeForEndpoint:                     options.BypassLaunchSubtypeForEndpoint,
		suppressActivityStatePromotion:                     options.SuppressActivityStatePromotion,
		suppressStatusReportPromotion:                      options.SuppressStatusReportPromotion,
		suppressLaunchSubtypePromotion:                     options.SuppressLaunchSubtypePromotion,
		suppressLaunchSkippedPromotion:                     options.SuppressLaunchSkippedPromotion,
		preservePreActivityLaunchCompletionRecords:         options.PreservePreActivityLaunchCompletionRecords,
		selectedAccount25CrossContinuationExchangeLimit:    options.SelectedAccount25CrossContinuationExchangeLimit,
		selectedAccountSynthetic2FStatus:                   options.SelectedAccountSynthetic2FStatus,
		selectedAccountAllow25To23:                         options.SelectedAccountAllow25To23,
		selectedAccountAllow25Across24To15:                 options.SelectedAccountAllow25Across24To15,
		selectedAccountAllow25Across24To15AfterSeen15:      options.SelectedAccountAllow25Across24To15AfterSeen15,
		selectedAccountAllowPost2FPoll:                     options.SelectedAccountAllowPost2FPoll,
		selectedAccountAllowPost25Poll:                     options.SelectedAccountAllowPost25Poll,
		selectedAccountPost25PollFullContinuation:          options.SelectedAccountPost25PollFullContinuation,
		selectedAccountPost25PollBurstContinuation:         options.SelectedAccountPost25PollBurstContinuation,
		selectedAccountPost25PollExactOnly:                 options.SelectedAccountPost25PollExactOnly,
		selectedAccountPost25PollStatusOnly:                options.SelectedAccountPost25PollStatusOnly,
		selectedAccountStatusOnPreservedNonStatus15Polls:   options.SelectedAccountStatusOnPreservedNonStatus15Polls,
		selectedAccountStrict06ResponseBurstMatch:          options.SelectedAccountStrict06ResponseBurstMatch,
		selectedAccountPreferPost30Polls:                   options.SelectedAccountPreferPost30Polls,
		selectedAccountPost30NoResponse25:                  options.SelectedAccountPost30NoResponse25,
		selectedAccountPromotePostProbe25:                  options.SelectedAccountPromotePostProbe25,
		selectedAccountPromotePostProbe15:                  options.SelectedAccountPromotePostProbe15,
		selectedAccountAllow15As30:                         options.SelectedAccountAllow15As30,
		selectedAccountAllow15As11:                         options.SelectedAccountAllow15As11,
		selectedAccountAllow0FAs30:                         options.SelectedAccountAllow0FAs30,
		selectedAccountDisablePre30Short15Borrow:           options.SelectedAccountDisablePre30Short15Borrow,
		selectedAccountDeferFirstPre30PollForNative30:      options.SelectedAccountDeferFirstPre30PollForNative30,
		selectedAccountNormalizeLate25MarsHeartbeat:        options.SelectedAccountNormalizeLate25MarsHeartbeat,
		selectedAccountDeferShort15At24:                    options.SelectedAccountDeferShort15At24,
		selectedAccountPromotePost15Skipped24Response:      options.SelectedAccountPromotePost15Skipped24Response,
		selectedAccountDropFirst25Status:                   options.SelectedAccountDropFirst25Status,
		selectedAccountDeferredShort15EventIndex:           -1,
		selectedAccountDeferred24EventIndex:                -1,
		selectedAccountReleasedResponding24EventIndex:      -1,
		selectedAccountReleaseResponding24AfterPolls:       options.SelectedAccountReleaseResponding24AfterPolls,
		selectedAccountDeferred25EventIndex:                -1,
		selectedAccountReleaseResponding25AfterPolls:       options.SelectedAccountReleaseResponding25AfterPolls,
		selectedAccountDeferredNoResponse24EventIndex:      -1,
		selectedAccountReleaseNoResponse24AfterPolls:       options.SelectedAccountReleaseNoResponse24AfterPolls,
		selectedAccountDeferred06EventIndex:                -1,
		selectedAccountReleaseNonStatus06AfterPolls:        options.SelectedAccountReleaseNonStatus06AfterPolls,
		selectedAccountReleaseNonStatus15AfterPolls:        options.SelectedAccountReleaseNonStatus15AfterPolls,
		selectedAccountReleaseNonStatus15ToLiveAfterPolls:  options.SelectedAccountReleaseNonStatus15ToLiveAfterPolls,
		selectedAccountDeferredTerminal15EventIndex:        -1,
		selectedAccountReleaseTerminal15AfterPolls:         options.SelectedAccountReleaseTerminal15AfterPolls,
		selectedAccountProbeMode:                           probeMode,
		selectedAccount30StatusRewriteMode:                 normalizeSelectedAccount30StatusRewriteMode(options.SelectedAccount30StatusRewriteMode),
		selectedAccountTerminalMode:                        terminalMode,
		selectedAccountPreservePatrolActivityStatePhase:    options.SelectedAccountPreservePatrolActivityStatePhase,
		selectedAccountDelayPatrolActivityStatePhaseTo25:   options.SelectedAccountDelayPatrolActivityStatePhaseTo25,
		selectedAccountPromotePatrolPrimaryStateAt25:       options.SelectedAccountPromotePatrolPrimaryStateAt25,
		selectedAccountPreservePatrolPrimaryLocalPost30:    options.SelectedAccountPreservePatrolPrimaryLocalPost30,
		selectedAccountRepublishPatrolPrimaryReadyState:    options.SelectedAccountRepublishPatrolPrimaryReadyState,
		selectedAccountAllowPatrolMembershipEvent24Advance: options.SelectedAccountAllowPatrolMembershipEvent24Advance,
		selectedAccountAdaptPatrolPostMembershipSplit:      options.SelectedAccountAdaptPatrolPostMembershipSplit,
		selectedAccountAllowPatrolCombinedLocalMembership:  options.SelectedAccountAllowPatrolCombinedLocalMembership,
	}
}

func (s *captureReplaySession) clearResponse(clientID uint16) (capturedBAPFrame, bool) {
	replyID := capturedBAPResponseID(clientID)
	if replyID == 0 {
		return capturedBAPFrame{}, false
	}
	if s.conn != nil {
		for _, frame := range s.conn.serverFrames {
			if frame.id == replyID && !frame.isEncrypted() {
				return frame, true
			}
		}
	}
	for i := range s.capture.connections {
		conn := &s.capture.connections[i]
		for _, frame := range conn.serverFrames {
			if frame.id == replyID && !frame.isEncrypted() {
				return frame, true
			}
		}
	}
	return capturedBAPFrame{}, false
}

func (s *captureReplaySession) decryptableLoginResponse(key, macKey []byte) (capturedBAPFrame, []byte, sessionCrypto, bool, error) {
	for i := range s.capture.connections {
		conn := &s.capture.connections[i]
		for _, frame := range conn.serverFrames {
			if frame.id != 0x1a || frame.isEncrypted() {
				continue
			}
			payload, err := frame.wirePayload()
			if err != nil {
				return capturedBAPFrame{}, nil, sessionCrypto{}, false, err
			}
			crypto, ok, err := sessionCryptoFromLoginPayload(payload, key, macKey)
			if err != nil {
				return capturedBAPFrame{}, nil, sessionCrypto{}, false, err
			}
			if ok {
				return frame, payload, crypto, true, nil
			}
		}
	}
	return capturedBAPFrame{}, nil, sessionCrypto{}, false, nil
}

func (s *captureReplaySession) rewrappedLoginResponse(frame capturedBAPFrame, key, macKey []byte) ([]byte, sessionCrypto, string, bool, error) {
	payload, err := frame.wirePayload()
	if err != nil {
		return nil, sessionCrypto{}, "", false, err
	}
	for _, pair := range s.capture.tokenPairs {
		plaintext, ok, err := sessionPlaintextFromLoginPayload(payload, pair.key, pair.macKey)
		if err != nil {
			return nil, sessionCrypto{}, "", false, err
		}
		if !ok {
			continue
		}
		rewrapped := make([]byte, 2, 2+4+0x50)
		binary.BigEndian.PutUint16(rewrapped, 200)
		rewrapped = append(rewrapped, sessionRecordWithPlaintextAndKeys(plaintext, key, macKey)...)
		return rewrapped, newSessionCryptoFromPlaintext(plaintext), pair.source, true, nil
	}
	return nil, sessionCrypto{}, "", false, nil
}

func (s *captureReplaySession) framesForClient(clientID uint16, context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if s == nil || s.capture == nil {
		return nil, false
	}
	if s.conn == nil {
		s.selectConnection(clientID)
	}
	if s.conn == nil {
		return nil, false
	}
	payload = s.normalizeSelectedAccountLate25MarsHeartbeat(payload)
	s.noteLiveSelectedAccountServiceToken(clientID, payload)
	s.noteLiveSelectedAccountSetupRequest(clientID, payload)
	s.noteLiveAccountIdentity(clientID, payload)
	s.noteLiveLaunchSubtype(clientID, payload)
	if clientID == 0x08 && s.selectedAccountDelayPatrolActivityStatePhaseTo25 && capturedSelectedAccountRequestKind(payload) == 0x30 {
		s.patrolPrimarySaw30 = true
	}
	if frames, ok := s.deferSelectedAccountTerminalAtPending15ResponseFrames(clientID, payload); ok {
		return frames, true
	}
	if frames, ok := s.drainSelectedAccountContinuationBeforeTerminalFrames(clientID, payload); ok {
		s.noteSelectedAccountTerminalSeen(clientID, payload)
		s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
		s.rememberReusableResponsesFromFrames(frames)
		return frames, true
	}
	if frames, ok := s.deferUnmatchedSelectedAccountTerminalFrames(clientID, payload); ok {
		return frames, true
	}
	s.noteSelectedAccountTerminalSeen(clientID, payload)
	s.noteSelectedAccount15Seen(clientID, payload)
	if frames, ok := s.syntheticNoPeerPreLaunchActivityEndpointFrames(clientID, context, payload); ok {
		s.rememberReusableResponsesFromFrames(frames)
		return frames, true
	}
	if frames, ok := s.selectedAccount15AfterDeferredTerminalFrames(clientID, payload); ok {
		s.rememberReusableResponsesFromFrames(frames)
		return frames, true
	}
	if frames, ok := s.takePendingForcedResponseFrames(clientID, context, payload); ok {
		if clientID == 0x08 {
			if promoted, promotedOK := s.promotePatrolPrimaryStateAtBootstrap25(payload, frames); promotedOK {
				frames = append(frames, promoted...)
			}
		}
		s.rememberReusableResponsesFromFrames(frames)
		return frames, true
	}
	if clientID == 0x08 {
		if frames, ok := s.replayPatrolPostMembershipSplitUpdateFrames(context, payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
	}
	if clientID == 0x08 {
		if frames, ok := s.replayPatrolPrimaryReadyGlobalStateFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.replayPatrolPrimaryStateAtEarlyHeartbeat(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.takePendingPatrolActivityStatePhaseFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if s.consumePatrolPrimaryPreContinuation15(payload) {
			return nil, true
		}
		if frames, ok := s.replayPatrolPrimaryContinuationFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
	}
	if clientID == 0x08 && selectedAccountTerminalModeUsesEarlyTerminalFallback(s.selectedAccountTerminalMode) {
		if frames, ok := s.terminalSelectedAccountPrototypeFrames(payload); ok {
			s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.terminalSelectedAccountKindPrototypeFrames(payload); ok {
			s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.syntheticSelectedAccountTerminalFallbackFrames(payload); ok {
			s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
	}
	if clientID == 0x08 {
		if frames, ok := s.replayCompactSelectedAccountHostStateFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.replayLateSelectedAccountMerged171Frames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.replayPatrolPrimaryPost30PollStatusFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.replayPatrolPrimaryLocalMembershipFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.replayPatrolPrimaryLocalPostMembershipFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.borrowSelectedAccountPre30Short15Frames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.releaseSelectedAccountResponding24ContinuationToLive15Frames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.releaseSelectedAccountDeferredNonStatus15ToLive15Frames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.deferFirstSelectedAccountPre30PollForNative30Frames(payload); ok {
			return frames, true
		}
		if frames, ok := s.consumeSelectedAccountLiveRequestAsCapturedNoResponse30(context, payload); ok {
			return frames, true
		}
		if frames, ok := s.promoteSelectedAccountReady25ContinuationFrames(payload); ok {
			s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.consumeSelectedAccountLiveRequestAsCapturedNoResponse11(context, payload); ok {
			return frames, true
		}
		if frames, ok := s.futureSelectedAccountPost25Short15ContinuationFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.deferSelectedAccountShort15AtResponding24(payload); ok {
			return frames, true
		}
		if frames, ok := s.syntheticSelectedAccountPostTerminalStatusFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.syntheticSelectedAccountShort15StatusFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.deferSelectedAccountPre30Short15StatusFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.futureSelectedAccountPostTerminal1AFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.deferSelectedAccountNoPeerPollFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.selectedAccountMid06NoPeerBranchFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.releaseSelectedAccountDeferred06ToLive06Frames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.syntheticSelectedAccountLate06StatusFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if capturedSelectedAccountRequestKind(payload) == 0x0f && s.selectedAccountFallbackAllowed(payload) {
			if frames, ok := s.selectedAccountFallbackFrames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.syntheticSelectedAccountPost2FPollStatusFrames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			return nil, true
		}
		if capturedSelectedAccountRequestKind(payload) == 0x25 && s.selectedAccount25CanStepAcrossPending24AtEventIndex() {
			if frames, ok := s.selectedAccountFallbackFrames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
		}
	}
	if s.conn.hasTimeline {
		frames, ok := s.framesForClientTimeline(clientID, context, payload)
		if ok {
			if clientID == 0x08 && capturedSelectedAccountRequestKind(payload) == 0x2f && len(frames) == 0 {
				if replacement, replacementOK := s.futureSelectedAccountKindFrames(payload, 0x2f); replacementOK {
					s.noteSelectedAccountTerminalResponse(clientID, payload, replacement)
					s.rememberReusableResponsesFromFrames(replacement)
					return replacement, true
				}
				if replacement, replacementOK := s.syntheticSelectedAccount2FStatusFrames(payload); replacementOK {
					s.rememberReusableResponsesFromFrames(replacement)
					return replacement, true
				}
				if replacement, replacementOK := s.syntheticSelectedAccountRepeated2FStatusFrames(payload); replacementOK {
					s.rememberReusableResponsesFromFrames(replacement)
					return replacement, true
				}
			}
			s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if clientID == 0x2a {
			if frames, ok := s.repeatedTwoBStatus(context, payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.syntheticTwoBStatus(context, payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
		}
		if frames, ok := s.repeatedGenerated02BEStatus(context, payload); ok {
			return frames, true
		}
		if frames, ok := s.syntheticRepeatedActivityEndpointFrames(clientID, context, payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if clientID == 0x08 {
			if frames, ok := s.collapsedTerminalSelectedAccountFrames(payload); ok {
				s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.futureTerminalSelectedAccountFrames(payload); ok {
				s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.syntheticSelectedAccountNoPeerStatusFrames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.futureSelectedAccountPostProbe25Frames(payload); ok {
				s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.futureSelectedAccount25Frames(context, payload); ok {
				s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.futureSelectedAccountPostProbe15Frames(payload); ok {
				s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if capturedSelectedAccountRequestKind(payload) == 0x2f {
				if frames, ok := s.futureSelectedAccountKindFrames(payload, 0x2f); ok {
					s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
					s.rememberReusableResponsesFromFrames(frames)
					return frames, true
				}
				if frames, ok := s.syntheticSelectedAccount2FStatusFrames(payload); ok {
					s.rememberReusableResponsesFromFrames(frames)
					return frames, true
				}
				if frames, ok := s.syntheticSelectedAccountRepeated2FStatusFrames(payload); ok {
					s.rememberReusableResponsesFromFrames(frames)
					return frames, true
				}
			}
			if !s.selectedAccountFallbackAllowed(payload) {
				if frames, ok := s.syntheticSelectedAccountPost2FBoundaryPollStatusFrames(payload); ok {
					s.rememberReusableResponsesFromFrames(frames)
					return frames, true
				}
				return nil, true
			}
			if frames, ok := s.deferSelectedAccountPost30Premature25Frames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.deferSelectedAccountRepeated25Frames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.selectedAccount25AfterSeen15SkipsNoResponse15Frames(payload); ok {
				s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.deferSelectedAccount25AtPending15NoResponseFrames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.selectedAccountFallbackFrames(payload); ok {
				s.noteSelectedAccountTerminalResponse(clientID, payload, frames)
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.syntheticSelectedAccountUnmatched25StatusFrames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			if frames, ok := s.syntheticSelectedAccountPost2FPollStatusFrames(payload); ok {
				s.rememberReusableResponsesFromFrames(frames)
				return frames, true
			}
			return nil, true
		}
		return nil, false
	}

	replyID := capturedBAPResponseID(clientID)
	if replyID == 0 {
		return nil, false
	}
	if clientID == 0x10 && s.preferNoPeerApplicationChallenge && capturedAllZeroBytes(payload) {
		if frames, ok := s.futureNoPeerApplicationChallengeEndpointFrames(context, payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
	}
	contextMustMatch := capturedResponseUsesClientContext(clientID)
	var out []capturedBAPFrame
	for i := s.serverIndex; i < len(s.conn.serverFrames); i++ {
		frame := s.conn.serverFrames[i]
		if !frame.isEncrypted() {
			continue
		}
		out = append(out, frame)
		if frame.id == replyID && (!contextMustMatch || frame.context == context) {
			s.serverIndex = i + 1
			s.rememberReusableResponsesFromFrames(out)
			return out, true
		}
	}
	if clientID == 0x2a {
		if frames, ok := s.repeatedTwoBStatus(context, payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.syntheticTwoBStatus(context, payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
	}
	return nil, false
}

func (s *captureReplaySession) syntheticSelectedAccountNoPeerStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	switch capturedSelectedAccountRequestKind(payload) {
	case 0x0c, 0x0d:
	default:
		return nil, false
	}
	s.selectedAccountSawNoPeerProbe = true
	if s.selectedAccountProbeMode == selectedAccountProbeModeDefer {
		return nil, true
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountTerminalFallbackFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}
	switch s.selectedAccountTerminalMode {
	case selectedAccountTerminalModeMinimal, selectedAccountTerminalModeMinimalPost15State, selectedAccountTerminalModeMinimalPollPost15State, selectedAccountTerminalModeMinimalPollPost15StateDrain, selectedAccountTerminalModeMinimalPollPost15StatePrototype, selectedAccountTerminalModeMinimalPollPost15StatePost25Status, selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A, selectedAccountTerminalModeStatus, selectedAccountTerminalModeContinuityPost15Status, selectedAccountTerminalModeContinuityPost1525Status, selectedAccountTerminalModeContinuityPollPost15:
	default:
		return nil, false
	}
	frame, ok := s.minimalSelectedAccountTerminalFrame(payload)
	if !ok {
		return nil, false
	}
	frames := append(s.selectedAccountPreTerminalFramesAfterPromoted23(), frame)
	return s.renumberSelectedAccountFrames(s.rewriteCapturedServerFrames(frames)), true
}

func (s *captureReplaySession) drainSelectedAccountContinuationBeforeTerminalFrames(clientID uint16, payload []byte) ([]capturedBAPFrame, bool) {
	if clientID != 0x08 || s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}
	if !selectedAccountTerminalModeDrainsContinuation(s.selectedAccountTerminalMode) {
		return nil, false
	}
	if !s.selectedAccountTerminalSearchWouldCrossActivityContinuation(payload) {
		return nil, false
	}

	var frames []capturedBAPFrame
	continuationRequests := 0
	responseFrames := 0
	terminalEndIndex := -1
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		requestKind := capturedSelectedAccountRequestKind(frame.payload)
		if requestKind == 0x0e {
			_, endIndex := capturedImmediateServerFrames(s.conn, i+1)
			if endIndex <= i+1 {
				endIndex = i + 1
			}
			terminalEndIndex = endIndex
			break
		}
		if requestKind == 0x06 {
			continuationRequests++
		}

		i++
		for i < len(s.conn.events) {
			next := s.conn.events[i]
			if next.direction != "server_to_client" || !next.isEncrypted() || next.id != 0x09 {
				break
			}
			response := annotateSelectedAccountReplayFrame(next, 0x08, frame.payload, frame.payload)
			frames = append(frames, response)
			responseFrames++
			i++
		}
	}
	if terminalEndIndex < 0 || responseFrames == 0 {
		return nil, false
	}

	if terminalFrame, ok := minimalSelectedAccountStatusFrame(payload); ok {
		frames = append(frames, terminalFrame)
	}
	s.eventIndex = terminalEndIndex
	s.syncServerIndexToEventIndex(s.eventIndex)
	rewritten := s.renumberSelectedAccountFrames(s.rewriteCapturedServerFrames(frames))
	slog.Info("bap capture replay selected-account drained continuation before terminal",
		"captured_event_index", terminalEndIndex,
		"continuation_requests", continuationRequests,
		"response_frame_count", responseFrames,
		"sent_frame_count", len(rewritten),
		"live_request_kind", capturedSelectedAccountRequestKind(payload),
	)
	return rewritten, true
}

func (s *captureReplaySession) deferUnmatchedSelectedAccountTerminalFrames(clientID uint16, payload []byte) ([]capturedBAPFrame, bool) {
	if clientID != 0x08 || s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}
	if selectedAccountTerminalModeUsesKindPrototype(s.selectedAccountTerminalMode) {
		return nil, false
	}
	if s.currentTerminalSelectedAccountMatchIndex(payload) >= 0 {
		return nil, false
	}
	if !s.selectedAccountTerminalSearchWouldCrossActivityContinuation(payload) {
		return nil, false
	}
	if selectedAccountTerminalModeMarksDeferredUnmatchedTerminal(s.selectedAccountTerminalMode) {
		s.selectedAccountTerminalSeen = true
		s.selectedAccountDeferredUnmatchedTerminal = true
		s.dropPendingSelectedAccountExchanges()
	}
	return nil, true
}

func (s *captureReplaySession) selectedAccountTerminalSearchWouldCrossActivityContinuation(payload []byte) bool {
	if s.conn == nil {
		return false
	}
	sawActivityContinuation := false
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if kind == 0x06 {
			sawActivityContinuation = true
			continue
		}
		if kind == 0x0e {
			return sawActivityContinuation && !capturedSelectedAccountTerminalPayloadsExactlyMatch(frame.payload, payload)
		}
	}
	return false
}

func (s *captureReplaySession) selectedAccountPreTerminalFramesAfterPromoted23() []capturedBAPFrame {
	if !s.selectedAccountPromoted23After30 || s.conn == nil {
		return nil
	}
	var out []capturedBAPFrame
	i := s.eventIndex
	for i < len(s.conn.events) {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			break
		}
		if frame.id != 0x08 {
			break
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if !selectedAccountPreTerminalAfterPromoted23Kind(kind) {
			break
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			break
		}
		out = append(out, serverFrames...)
		i = endIndex
	}
	if len(out) == 0 {
		return nil
	}
	s.eventIndex = i
	s.syncServerIndexToEventIndex(s.eventIndex)
	return out
}

func selectedAccountPreTerminalAfterPromoted23Kind(kind byte) bool {
	return kind == 0x0f || kind == 0x2c
}

func (s *captureReplaySession) deferSelectedAccountNoPeerPollFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x0f {
		return nil, false
	}
	if s.selectedAccountCurrentTimelinePollMatches(payload) {
		return nil, false
	}
	if s.selectedAccountPromoted23After30 || s.selectedAccountPromoted2F || s.selectedAccountPromoted25 {
		return nil, false
	}
	if selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		frame, ok := minimalSelectedAccountStatusFrame(payload)
		if !ok {
			return nil, false
		}
		return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
	}
	return nil, true
}

func (s *captureReplaySession) selectedAccountCurrentTimelinePollMatches(payload []byte) bool {
	if s.conn == nil || s.eventIndex < 0 || s.eventIndex >= len(s.conn.events) {
		return false
	}
	frame := s.conn.events[s.eventIndex]
	if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x0f {
		return false
	}
	return capturedSelectedAccountPayloadsMatch(frame.payload, payload)
}

func (s *captureReplaySession) syntheticSelectedAccountPost2FPollStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x0f || !s.selectedAccountPollCanDrainCapturedContinuation() {
		return nil, false
	}
	if !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	if s.selectedAccountPost25FullContinuationPollShouldDefer() {
		if frames, ok := s.syntheticSelectedAccountDrainedPost25PollStatusFrames(payload, "post-0x25 poll"); ok {
			return frames, true
		}
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountPost2FBoundaryPollStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x0f || !s.selectedAccountPromoted2F {
		return nil, false
	}
	if !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	if s.selectedAccountPost25FullContinuationPollShouldDefer() {
		if frames, ok := s.syntheticSelectedAccountDrainedPost25PollStatusFrames(payload, "boundary poll"); ok {
			return frames, true
		}
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountDrainedPost25PollStatusFrames(payload []byte, reason string) ([]capturedBAPFrame, bool) {
	if !s.selectedAccountPost25FullContinuationDrained() {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	slog.Info("bap capture replay selected-account poll answered after captured continuation drained",
		"reason", reason,
		"event_index", s.eventIndex,
		"event_count", len(s.conn.events),
	)
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountLate06StatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x06 {
		return nil, false
	}
	if !s.selectedAccountAllowPost25Poll ||
		!s.selectedAccountPromoted25 ||
		!s.selectedAccountPost25PollStatusOnly ||
		s.selectedAccountPost25PollFullContinuation ||
		!s.selectedAccountRespondedLarge15 ||
		s.selectedAccountTerminalSeen ||
		!selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || bodyLen > 80 {
		return nil, false
	}
	if s.futureSelectedAccountCompatiblePayloadMatch(payload) {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	slog.Info("bap capture replay selected-account answered late 0x06 with minimal status",
		"event_index", s.eventIndex,
		"live_request_kind", capturedSelectedAccountRequestKind(payload),
		"live_declared_len", bodyLen,
	)
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountPreservedNonStatus15PollStatusFrames(payload []byte, capturedEventIndex int, responseFrameCount int) ([]capturedBAPFrame, bool) {
	if !s.selectedAccountStatusOnPreservedNonStatus15Polls {
		return nil, false
	}
	if capturedSelectedAccountRequestKind(payload) != 0x0f {
		return nil, false
	}
	if !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	slog.Info("bap capture replay selected-account answered preserved non-status 0x15 poll with minimal status",
		"captured_event_index", capturedEventIndex,
		"event_index", s.eventIndex,
		"live_request_kind", 0x0f,
		"captured_request_kind", 0x15,
		"response_frame_count", responseFrameCount,
	)
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) selectedAccountPost25FullContinuationPollShouldDefer() bool {
	return s.conn != nil &&
		s.selectedAccountAllowPost25Poll &&
		s.selectedAccountPromoted25 &&
		s.selectedAccountPost25PollFullContinuation
}

func (s *captureReplaySession) selectedAccountPost25FullContinuationDrained() bool {
	return s.selectedAccountPost25FullContinuationPollShouldDefer() &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
		!s.selectedAccountPost25FullContinuationHasFutureDrainTarget()
}

func (s *captureReplaySession) selectedAccountPost25FullContinuationHasFutureDrainTarget() bool {
	if s.conn == nil {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if kind == 0x0f {
			return true
		}
		if kind == 0x2f && len(s.pendingSelectedAccount2F) != 0 {
			return true
		}
		if s.selectedAccountPost25PollScanKind(kind) {
			return true
		}
		return s.selectedAccountPost25PollBurstActive(0x0f) && s.selectedAccountPost25PollBurstContinuationKind(kind)
	}
	return false
}

func (s *captureReplaySession) syntheticSelectedAccountUnmatched25StatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x25 {
		return nil, false
	}
	if s.selectedAccountTerminalSeen || !s.selectedAccountPollCanDrainCapturedContinuation() {
		return nil, false
	}
	if !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) deferSelectedAccountRepeated25Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x25 || s.lastSelectedAccountFrame == nil {
		return nil, false
	}
	lastLive := s.lastSelectedAccountFrame.selectedAccountLiveRequest
	if capturedSelectedAccountRequestKind(lastLive) != 0x25 || !bytes.Equal(lastLive, payload) {
		return nil, false
	}
	nextKind, serverFrames, ok := s.nextCapturedSelectedAccountRequestBurst()
	if !ok || nextKind == 0x25 {
		return nil, false
	}
	if nextKind == 0x24 && len(serverFrames) > 0 {
		return nil, false
	}
	if selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
		s.selectedAccountPromoted25 &&
		s.selectedAccountAllow25Across24To15 &&
		(nextKind == 0x15 || nextKind == 0x24) {
		frame, ok := minimalSelectedAccountStatusFrame(payload)
		if ok {
			return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
		}
	}
	return nil, true
}

func (s *captureReplaySession) deferSelectedAccount25AtPending15NoResponseFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x25 {
		return nil, false
	}
	if !s.selectedAccountPromoted25 || !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			return nil, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) != 0 {
			return nil, false
		}
		if !s.futureSelectedAccount25WithResponseFrom(endIndex) {
			return nil, false
		}
		return nil, true
	}
	return nil, false
}

func (s *captureReplaySession) selectedAccount25AfterSeen15SkipsNoResponse15Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x25 {
		return nil, false
	}
	if !s.selectedAccountPromoted25 ||
		!s.selectedAccountSeen15 ||
		!selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}

	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			return nil, false
		}
		bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
		if !ok || bodyLen > 10 {
			return nil, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) != 0 {
			return nil, false
		}
		return s.futureCompatibleSelectedAccount25FramesAfterNoResponse15(endIndex, payload, i)
	}
	return nil, false
}

func (s *captureReplaySession) futureCompatibleSelectedAccount25FramesAfterNoResponse15(start int, payload []byte, skipped15Index int) ([]capturedBAPFrame, bool) {
	for i := start; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if kind != 0x25 {
			if len(serverFrames) != 0 {
				return nil, false
			}
			return nil, false
		}
		if len(serverFrames) == 0 || !capturedSelectedAccountPayloadsMatch(frame.payload, payload) {
			return nil, false
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.noteSelectedAccountFallbackConsumedRequest(0x25, 0x15)
		s.noteSelectedAccountFallbackConsumedRequest(0x25, 0x25)
		slog.Info("bap capture replay selected-account crossed no-response 0x15 to compatible 0x25",
			"skipped_event_index", skipped15Index,
			"captured_event_index", i,
			"event_index", s.eventIndex,
			"response_frame_count", len(serverFrames),
		)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func (s *captureReplaySession) deferSelectedAccountTerminalAtPending15ResponseFrames(clientID uint16, payload []byte) ([]capturedBAPFrame, bool) {
	if clientID != 0x08 || s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}
	if !s.selectedAccountPromoted25 || !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			return nil, false
		}
		serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			return nil, false
		}
		s.selectedAccountDeferredTerminalAtPending15 = true
		return nil, true
	}
	return nil, false
}

func (s *captureReplaySession) selectedAccount15AfterDeferredTerminalFrames(clientID uint16, payload []byte) ([]capturedBAPFrame, bool) {
	if clientID != 0x08 || s.conn == nil || !s.selectedAccountDeferredTerminalAtPending15 {
		return nil, false
	}
	if capturedSelectedAccountRequestKind(payload) != 0x15 {
		s.selectedAccountDeferredTerminalAtPending15 = false
		return nil, false
	}
	s.selectedAccountDeferredTerminalAtPending15 = false
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			return nil, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			return nil, false
		}
		forceSkipped24 := s.selectedAccountDeferredShort15EventIndex == i+1
		if s.selectedAccountPromotePost15Skipped24Response || forceSkipped24 {
			serverFrames, endIndex = s.appendSelectedAccountPost15Skipped24Response(serverFrames, endIndex, forceSkipped24)
			if forceSkipped24 {
				s.selectedAccountDeferredShort15EventIndex = -1
				s.selectedAccountDeferredShort15PollCount = 0
			}
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.noteSelectedAccount15Response(serverFrames)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func (s *captureReplaySession) followingSelectedAccount24ResponseFrames(start int) ([]capturedBAPFrame, int) {
	if s.conn == nil {
		return nil, start
	}
	for i := start; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x24 {
			return nil, start
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			return nil, start
		}
		return serverFrames, endIndex
	}
	return nil, start
}

func (s *captureReplaySession) appendSelectedAccountPost15Skipped24Response(frames []capturedBAPFrame, start int, force ...bool) ([]capturedBAPFrame, int) {
	forcePromotion := len(force) > 0 && force[0]
	if !forcePromotion && !s.selectedAccountPromotePost15Skipped24Response {
		return frames, start
	}
	promoted, promotedEndIndex := s.followingSelectedAccount24ResponseFrames(start)
	if len(promoted) == 0 {
		return frames, start
	}
	s.eventIndex = promotedEndIndex
	s.syncServerIndexToEventIndex(s.eventIndex)
	slog.Info("bap capture replay selected-account promoted skipped post-0x15 0x24 response",
		"captured_event_index", start,
		"promoted_event_index", promotedEndIndex,
		"promoted_frame_count", len(promoted),
	)
	return append(frames, promoted...), promotedEndIndex
}

func (s *captureReplaySession) nextCapturedSelectedAccountRequestKind() (byte, bool) {
	kind, _, ok := s.nextCapturedSelectedAccountRequestBurst()
	return kind, ok
}

func (s *captureReplaySession) nextCapturedSelectedAccountRequestBurst() (byte, []capturedBAPFrame, bool) {
	if s.conn == nil {
		return 0, nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return 0, nil, false
		}
		serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		return capturedSelectedAccountRequestKind(frame.payload), serverFrames, true
	}
	return 0, nil, false
}

func (s *captureReplaySession) futureSelectedAccount25WithResponseFrom(start int) bool {
	if s.conn == nil {
		return false
	}
	if start < 0 {
		start = 0
	}
	for i := start; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return false
		}
		if capturedSelectedAccountRequestKind(frame.payload) != 0x25 {
			continue
		}
		serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		return len(serverFrames) > 0
	}
	return false
}

func (s *captureReplaySession) deferSelectedAccountPost30Premature25Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x25 || !s.selectedAccountPromoted30 {
		return nil, false
	}
	if !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	if s.selectedAccountPost30NoResponse25 {
		if frames, ok := s.selectedAccountPost30Premature25NoResponse(payload); ok {
			return frames, true
		}
	}
	if !s.selectedAccountPreferPost30Polls && s.selectedAccountAllow25Across24To15 {
		if frames, ok := s.selectedAccountPost30Premature25ContinuationFrames(payload); ok {
			return frames, true
		}
	}
	if frames, ok := s.deferSelectedAccountPost30Premature25AtPollBoundary(payload); ok {
		return frames, true
	}
	if s.selectedAccountPreferPost30Polls && s.selectedAccountAllow25Across24To15 {
		if frames, ok := s.selectedAccountPost30Premature25ContinuationFrames(payload); ok {
			return frames, true
		}
	}
	return nil, false
}

func (s *captureReplaySession) selectedAccountPost30Premature25NoResponse(payload []byte) ([]capturedBAPFrame, bool) {
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		switch kind {
		case 0x0f:
			i = endIndex
			continue
		case 0x25:
			if len(serverFrames) != 0 || !selectedAccountPost30NoResponse25PayloadsCompatible(frame.payload, payload) {
				return nil, false
			}
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
			slog.Info("bap capture replay selected-account consumed post-0x30 live 0x25 as captured no-response 0x25",
				"captured_event_index", i,
				"new_event_index", s.eventIndex,
				"captured_context", frame.context,
				"live_request_kind", capturedSelectedAccountRequestKind(payload),
				"captured_payload_len", len(frame.payload),
				"live_payload_len", len(payload),
			)
			return nil, true
		default:
			return nil, false
		}
	}
	return nil, false
}

func (s *captureReplaySession) promoteSelectedAccountReady25ContinuationFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		!s.selectedAccountAllow25Across24To15 ||
		!s.selectedAccountPromoted30 ||
		!selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) ||
		capturedSelectedAccountRequestKind(payload) != 0x25 ||
		s.eventIndex < 0 || s.eventIndex >= len(s.conn.events) {
		return nil, false
	}

	ready25Index := s.eventIndex
	ready25 := s.conn.events[ready25Index]
	if ready25.direction != "client_to_server" || ready25.id != 0x08 ||
		capturedSelectedAccountRequestKind(ready25.payload) != 0x25 ||
		!selectedAccountPost30NoResponse25PayloadsCompatible(ready25.payload, payload) {
		return nil, false
	}
	serverFrames, i := capturedImmediateServerFrames(s.conn, ready25Index+1)
	if len(serverFrames) != 0 {
		return nil, false
	}

	saw24 := false
	saw13 := false
	for i < len(s.conn.events) {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		switch kind {
		case 0x24:
			if saw24 || saw13 || len(serverFrames) != 0 {
				return nil, false
			}
			saw24 = true
			i = endIndex
		case 0x13:
			if !saw24 || saw13 || len(serverFrames) != 0 {
				return nil, false
			}
			saw13 = true
			i = endIndex
		case 0x15:
			if !saw24 || len(serverFrames) == 0 {
				return nil, false
			}
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.selectedAccountPromoted25 = true
			slog.Info("bap capture replay selected-account promoted ready 0x25 to captured membership continuation",
				"captured_25_event_index", ready25Index,
				"captured_15_event_index", i,
				"event_index", s.eventIndex,
				"frame_count", len(serverFrames),
			)
			return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
		default:
			return nil, false
		}
	}
	return nil, false
}

func selectedAccountPost30NoResponse25PayloadsCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if len(capturedPayload) < 17 || len(livePayload) < 17 || len(capturedPayload) != len(livePayload) {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x25 || capturedSelectedAccountRequestKind(livePayload) != 0x25 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != capturedBodyLen || capturedBodyLen < 16 {
		return false
	}
	bodyEnd := 17 + capturedBodyLen
	if bodyEnd > len(capturedPayload) || bodyEnd > len(livePayload) {
		return false
	}
	return selectedAccountTrailingSelectorCompatible(capturedPayload[bodyEnd:], livePayload[bodyEnd:])
}

func (s *captureReplaySession) deferSelectedAccountPost30Premature25AtPollBoundary(payload []byte) ([]capturedBAPFrame, bool) {
	sawPoll := false
	pollRows := 0
	pollResponseFrames := 0
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		switch kind {
		case 0x0f:
			sawPoll = true
			pollRows++
			if len(serverFrames) > 0 {
				pollResponseFrames += len(serverFrames)
			}
			i = endIndex
			continue
		case 0x25:
			if sawPoll && len(serverFrames) == 0 {
				slog.Info("bap capture replay selected-account deferred post-0x30 live 0x25 at captured poll boundary",
					"event_index", s.eventIndex,
					"captured_event_index", i,
					"captured_context", frame.context,
					"live_request_kind", capturedSelectedAccountRequestKind(payload),
					"captured_poll_rows", pollRows,
					"captured_poll_response_frames", pollResponseFrames,
				)
				return nil, true
			}
			return nil, false
		default:
			return nil, false
		}
	}
	return nil, false
}

func (s *captureReplaySession) selectedAccountPost30Premature25ContinuationFrames(payload []byte) ([]capturedBAPFrame, bool) {
	sawPoll := false
	sawBranch25 := false
	saw24 := false
	saw13 := false
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		switch kind {
		case 0x0f:
			if sawBranch25 || saw24 || saw13 {
				return nil, false
			}
			sawPoll = true
			i = endIndex
			continue
		case 0x25:
			if !sawPoll || sawBranch25 || len(serverFrames) != 0 {
				return nil, false
			}
			sawBranch25 = true
			i = endIndex
			continue
		case 0x24:
			if !sawBranch25 || saw24 || len(serverFrames) != 0 {
				return nil, false
			}
			saw24 = true
			i = endIndex
			continue
		case 0x13:
			if !saw24 || saw13 || len(serverFrames) != 0 {
				return nil, false
			}
			saw13 = true
			i = endIndex
			continue
		case 0x15:
			if !saw24 || len(serverFrames) == 0 {
				return nil, false
			}
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.selectedAccountPromoted25 = true
			return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
		default:
			return nil, false
		}
	}
	return nil, false
}

func (s *captureReplaySession) syntheticSelectedAccount2FStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x2f || !s.selectedAccountSynthetic2FStatus {
		return nil, false
	}
	if s.selectedAccountTerminalSeen || !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	s.selectedAccountPromoted2F = true
	s.pendingSelectedAccount2F = nil
	slog.Info("bap capture replay selected-account synthetic 0x2f status",
		"live_request_kind", capturedSelectedAccountRequestKind(payload),
	)
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountRepeated2FStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x2f {
		return nil, false
	}
	if s.selectedAccountTerminalSeen || !s.selectedAccountPromoted2F {
		return nil, false
	}
	if !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountShort15StatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x15 || len(payload) > 24 {
		return nil, false
	}
	if s.futureSelectedAccountCompatiblePayloadMatch(payload) {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) deferSelectedAccountShort15AtResponding24(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		!s.selectedAccountDeferShort15At24 ||
		!s.selectedAccountAllowPost25Poll ||
		!s.selectedAccountPromoted25 ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || liveBodyLen > 3 {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		if kind == 0x24 && len(serverFrames) > 0 {
			slog.Info("bap capture replay selected-account deferred short 0x15 at preserved responding 0x24 branch",
				"captured_event_index", i+1,
				"event_index", s.eventIndex,
				"live_request_kind", capturedSelectedAccountRequestKind(payload),
				"captured_request_kind", kind,
				"live_body_len", liveBodyLen,
				"response_frame_count", len(serverFrames),
			)
			return nil, true
		}
		if kind == 0x0f || kind == 0x11 || kind == 0x13 || kind == 0x30 {
			if len(serverFrames) == 0 {
				continue
			}
		}
		return nil, false
	}
	return nil, false
}

func (s *captureReplaySession) releaseSelectedAccountResponding24ContinuationToLive15Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		s.selectedAccountReleasedResponding24EventIndex < 0 ||
		!s.selectedAccountAllowPost25Poll ||
		!s.selectedAccountPromoted25 ||
		!s.selectedAccountPost25PollStatusOnly ||
		s.selectedAccountPost25PollFullContinuation ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || liveBodyLen > 4 {
		return nil, false
	}
	terminalShort15 := liveBodyLen <= 3 &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode)
	if !terminalShort15 {
		return nil, false
	}
	if s.eventIndex != s.selectedAccountReleasedResponding24EventIndex {
		s.selectedAccountReleasedResponding24EventIndex = -1
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			s.selectedAccountReleasedResponding24EventIndex = -1
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if kind == 0x15 && len(serverFrames) > 0 {
			capturedBodyLen, _ := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
			compatible := selectedAccountPost25Short15ContinuationPayloadsCompatible(frame.payload, payload)
			if !compatible && selectedAccountPost25PollTerminal15Branch(frame.payload, serverFrames) {
				compatible = selectedAccountSmallZeroBodyPayloadsCompatible(frame.payload, capturedBodyLen, payload, liveBodyLen)
			}
			if !compatible {
				if selectedAccountTerminalShort15ReleaseCanSkip(kind) {
					i = endIndex
					continue
				}
				s.selectedAccountReleasedResponding24EventIndex = -1
				return nil, false
			}
			s.selectedAccountReleasedResponding24EventIndex = -1
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.noteSelectedAccount15Response(serverFrames)
			slog.Info("bap capture replay selected-account released post-0x24 continuation to live 0x15",
				"captured_event_index", i,
				"event_index", s.eventIndex,
				"live_request_kind", capturedSelectedAccountRequestKind(payload),
				"captured_request_kind", kind,
				"live_body_len", liveBodyLen,
				"captured_body_len", capturedBodyLen,
				"response_frame_count", len(serverFrames),
			)
			return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
		}
		if len(serverFrames) != 0 {
			if selectedAccountTerminalShort15ReleaseCanSkip(kind) {
				i = endIndex
				continue
			}
			s.selectedAccountReleasedResponding24EventIndex = -1
			return nil, false
		}
		if selectedAccountTerminalShort15ReleaseCanSkip(kind) {
			i = endIndex
			continue
		}
		s.selectedAccountReleasedResponding24EventIndex = -1
		return nil, false
	}
	s.selectedAccountReleasedResponding24EventIndex = -1
	return nil, false
}

func (s *captureReplaySession) releaseSelectedAccountDeferredNonStatus15ToLive15Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		s.selectedAccountReleaseNonStatus15ToLiveAfterPolls <= 0 ||
		!s.selectedAccountAllowPost25Poll ||
		!s.selectedAccountPromoted25 ||
		!s.selectedAccountPost25PollStatusOnly ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || liveBodyLen > 4 {
		return nil, false
	}
	terminalShort15 := liveBodyLen <= 3 &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode)
	releaseReady := s.selectedAccountDeferredShort15EventIndex > 0 &&
		s.selectedAccountDeferredShort15PollCount >= s.selectedAccountReleaseNonStatus15ToLiveAfterPolls

	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverStart := i + 1
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, serverStart)
		if kind == 0x15 && len(serverFrames) > 0 && !selectedAccountPost25PollStatusOnlyCanUse15Burst(serverFrames) {
			capturedBodyLen, _ := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
			compatible := selectedAccountReleaseToLive15PayloadsCompatible(frame.payload, payload)
			if !compatible && terminalShort15 && selectedAccountPost25PollTerminal15Branch(frame.payload, serverFrames) {
				compatible = selectedAccountSmallZeroBodyPayloadsCompatible(frame.payload, capturedBodyLen, payload, liveBodyLen)
			}
			deferredBranchReady := s.selectedAccountDeferredShort15EventIndex == serverStart &&
				s.selectedAccountDeferredShort15PollCount >= s.selectedAccountReleaseNonStatus15ToLiveAfterPolls
			terminalBranchReady := terminalShort15 && releaseReady && compatible
			if !compatible {
				if terminalShort15 && releaseReady {
					i = endIndex
					continue
				}
				return nil, false
			}
			if !deferredBranchReady && !terminalBranchReady {
				return nil, false
			}
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.noteSelectedAccount15Response(serverFrames)
			slog.Info("bap capture replay selected-account released deferred non-status 0x15 branch to live 0x15",
				"captured_event_index", serverStart,
				"event_index", s.eventIndex,
				"live_request_kind", capturedSelectedAccountRequestKind(payload),
				"captured_request_kind", kind,
				"live_body_len", liveBodyLen,
				"captured_body_len", capturedBodyLen,
				"response_frame_count", len(serverFrames),
				"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
			)
			return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
		}
		if len(serverFrames) != 0 {
			if terminalShort15 && releaseReady && selectedAccountTerminalShort15ReleaseCanSkip(kind) {
				i = endIndex
				continue
			}
			return nil, false
		}
		switch kind {
		case 0x0f, 0x11, 0x13, 0x24, 0x30:
			i = endIndex
			continue
		case 0x06, 0x0e, 0x12, 0x15, 0x1a, 0x20, 0x25, 0x2c, 0x2f:
			if terminalShort15 && releaseReady {
				i = endIndex
				continue
			}
			return nil, false
		default:
			return nil, false
		}
	}
	return nil, false
}

func (s *captureReplaySession) futureSelectedAccountPost25Short15ContinuationFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		!s.selectedAccountAllowPost25Poll ||
		!s.selectedAccountPromoted25 ||
		s.selectedAccountPost25PollExactOnly ||
		!selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || liveBodyLen > 4 {
		return nil, false
	}
	terminalShort15 := liveBodyLen <= 3 &&
		s.selectedAccountPost25PollFullContinuation &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode)
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if kind != 0x15 {
			if len(serverFrames) != 0 {
				if terminalShort15 && selectedAccountTerminalShort15ReleaseCanSkip(kind) {
					i = endIndex
					continue
				}
				return nil, false
			}
			if terminalShort15 && selectedAccountTerminalShort15ReleaseCanSkip(kind) {
				i = endIndex
				continue
			}
			switch kind {
			case 0x0f, 0x11, 0x13, 0x24:
				i = endIndex
				continue
			case 0x0e, 0x12, 0x25:
				if terminalShort15 {
					i = endIndex
					continue
				}
				return nil, false
			default:
				return nil, false
			}
		}
		if len(serverFrames) == 0 {
			if terminalShort15 {
				i = endIndex
				continue
			}
			return nil, false
		}
		capturedBodyLen, _ := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
		if terminalShort15 && capturedBodyLen > liveBodyLen {
			if s.selectedAccountTerminalSeen || !selectedAccountSmall05ResponseFrames(serverFrames) {
				i = endIndex
				continue
			}
		}
		compatible := selectedAccountPost25Short15ContinuationPayloadsCompatible(frame.payload, payload)
		if !compatible && terminalShort15 && selectedAccountPost25PollTerminal15Branch(frame.payload, serverFrames) {
			compatible = selectedAccountSmallZeroBodyPayloadsCompatible(frame.payload, capturedBodyLen, payload, liveBodyLen)
		}
		if !compatible {
			if terminalShort15 {
				i = endIndex
				continue
			}
			return nil, false
		}
		forceSkipped24 := s.selectedAccountDeferredShort15EventIndex == i+1 ||
			(s.selectedAccountPost25PollFullContinuation &&
				selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
				s.selectedAccountPost25PollShouldPreserveNonStatus15Branch(endIndex, serverFrames))
		if s.selectedAccountPromotePost15Skipped24Response || forceSkipped24 {
			serverFrames, endIndex = s.appendSelectedAccountPost15Skipped24Response(serverFrames, endIndex, forceSkipped24)
			if forceSkipped24 {
				s.selectedAccountDeferredShort15EventIndex = -1
				s.selectedAccountDeferredShort15PollCount = 0
			}
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.noteSelectedAccount15Response(serverFrames)
		slog.Info("bap capture replay selected-account promoted short 0x15 to post-0x25 continuation",
			"captured_event_index", i,
			"event_index", s.eventIndex,
			"live_request_kind", capturedSelectedAccountRequestKind(payload),
			"captured_request_kind", kind,
			"live_body_len", liveBodyLen,
			"captured_body_len", capturedBodyLen,
			"frame_count", len(serverFrames),
		)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func selectedAccountPost25Short15ContinuationPayloadsCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x15 || capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen > 4 {
		return false
	}
	if capturedBodyLen > liveBodyLen {
		return true
	}
	if capturedBodyLen != liveBodyLen {
		return false
	}
	capturedBodyStart := 17
	capturedBodyEnd := capturedBodyStart + capturedBodyLen
	liveBodyStart := 17
	liveBodyEnd := liveBodyStart + liveBodyLen
	if !bytes.Equal(capturedPayload[capturedBodyStart:capturedBodyEnd], livePayload[liveBodyStart:liveBodyEnd]) {
		return false
	}
	if capturedBodyLen <= 3 {
		return true
	}
	return selectedAccountTrailingSelectorCompatible(capturedPayload[capturedBodyEnd:], livePayload[liveBodyEnd:])
}

func selectedAccountReleaseToLive15PayloadsCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x15 || capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen > 4 {
		return false
	}
	if capturedBodyLen != liveBodyLen {
		return false
	}
	capturedBodyStart := 17
	capturedBodyEnd := capturedBodyStart + capturedBodyLen
	liveBodyStart := 17
	liveBodyEnd := liveBodyStart + liveBodyLen
	if len(capturedPayload) < capturedBodyEnd || len(livePayload) < liveBodyEnd {
		return false
	}
	if !bytes.Equal(capturedPayload[capturedBodyStart:capturedBodyEnd], livePayload[liveBodyStart:liveBodyEnd]) {
		return false
	}
	if capturedBodyLen <= 3 {
		return true
	}
	return selectedAccountTrailingSelectorCompatible(capturedPayload[capturedBodyEnd:], livePayload[liveBodyEnd:])
}

func selectedAccountSmallZeroBodyPayloadsCompatible(capturedPayload []byte, capturedBodyLen int, livePayload []byte, liveBodyLen int) bool {
	if capturedBodyLen <= 0 || capturedBodyLen > 3 || liveBodyLen <= 0 || liveBodyLen > 3 {
		return false
	}
	capturedBodyStart := 17
	capturedBodyEnd := capturedBodyStart + capturedBodyLen
	liveBodyStart := 17
	liveBodyEnd := liveBodyStart + liveBodyLen
	if len(capturedPayload) < capturedBodyEnd || len(livePayload) < liveBodyEnd {
		return false
	}
	for _, b := range capturedPayload[capturedBodyStart:capturedBodyEnd] {
		if b != 0 {
			return false
		}
	}
	for _, b := range livePayload[liveBodyStart:liveBodyEnd] {
		if b != 0 {
			return false
		}
	}
	return true
}

func selectedAccountTerminalShort15ReleaseCanSkip(kind byte) bool {
	switch kind {
	case 0x06, 0x0e, 0x0f, 0x11, 0x12, 0x13, 0x15, 0x1a, 0x20, 0x24, 0x25, 0x2c, 0x2f, 0x30:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) borrowSelectedAccountPre30Short15Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || s.capture == nil || s.selectedAccountDisablePre30Short15Borrow || s.selectedAccountTerminalSeen || !s.selectedAccountPromoted25 || s.selectedAccountPromoted30 {
		return nil, false
	}
	if capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || bodyLen != 10 {
		return nil, false
	}
	if s.futureSelectedAccountCompatiblePayloadMatch(payload) {
		return nil, false
	}
	if !s.nextSelectedAccountNoResponseRequestKind(0x30) {
		return nil, false
	}
	for i := range s.capture.connections {
		conn := &s.capture.connections[i]
		if conn.index == s.conn.index {
			continue
		}
		for eventIndex, frame := range conn.events {
			if frame.direction != "client_to_server" || frame.id != 0x08 {
				continue
			}
			if !selectedAccountPre30Short15PayloadsCompatible(frame.payload, payload) {
				continue
			}
			serverFrames, endIndex := capturedImmediateServerFrames(conn, eventIndex+1)
			if len(serverFrames) == 0 {
				continue
			}
			if nextKind, ok := nextSelectedAccountClientRequestKind(conn, endIndex); !ok || nextKind != 0x30 {
				continue
			}
			s.noteSelectedAccount15Response(serverFrames)
			slog.Info("bap capture replay selected-account borrowed pre-0x30 short 0x15 sibling branch",
				"source_connection", conn.index,
				"captured_event_index", eventIndex,
				"event_index", s.eventIndex,
				"live_request_kind", capturedSelectedAccountRequestKind(payload),
				"captured_request_kind", capturedSelectedAccountRequestKind(frame.payload),
				"live_body_len", bodyLen,
				"response_frame_count", len(serverFrames),
			)
			return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
		}
	}
	return nil, false
}

func (s *captureReplaySession) deferFirstSelectedAccountPre30PollForNative30Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		!s.selectedAccountDeferFirstPre30PollForNative30 ||
		s.selectedAccountDeferredFirstPre30Poll ||
		s.selectedAccountPromoted30 ||
		!s.selectedAccountPromoted25 ||
		capturedSelectedAccountRequestKind(payload) != 0x0f {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x30 {
			return nil, false
		}
		serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) != 0 {
			return nil, false
		}
		s.selectedAccountDeferredFirstPre30Poll = true
		slog.Info("bap capture replay selected-account deferred first pre-0x30 poll for native transition",
			"captured_event_index", i,
			"live_request_kind", capturedSelectedAccountRequestKind(payload),
		)
		return nil, true
	}
	return nil, false
}

func (s *captureReplaySession) normalizeSelectedAccountLate25MarsHeartbeat(payload []byte) []byte {
	if !s.selectedAccountNormalizeLate25MarsHeartbeat ||
		capturedSelectedAccountRequestKind(payload) != 0x25 ||
		len(payload) < 17 {
		return payload
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen != 1311 || len(payload) < 17+bodyLen {
		return payload
	}
	stateOffset := 17 + bodyLen - 8
	if binary.BigEndian.Uint32(payload[stateOffset:stateOffset+4]) != 0x80000000 ||
		binary.BigEndian.Uint32(payload[stateOffset+4:stateOffset+8]) != patrolReplayMarsPublicActivityHash {
		return payload
	}
	out := append([]byte(nil), payload...)
	binary.BigEndian.PutUint32(out[stateOffset:stateOffset+4], patrolReplayMarsReadyHeartbeatStateWord)
	slog.Info("bap capture replay selected-account normalized late Mars heartbeat state",
		"request_kind", capturedSelectedAccountRequestKind(payload),
		"activity_hash", fmt.Sprintf("0x%08x", patrolReplayMarsPublicActivityHash),
		"captured_state", fmt.Sprintf("0x%08x", uint32(0x80000000)),
		"normalized_state", fmt.Sprintf("0x%08x", patrolReplayMarsReadyHeartbeatStateWord),
	)
	return out
}

func (s *captureReplaySession) deferSelectedAccountPre30Short15StatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || s.selectedAccountTerminalSeen || !s.selectedAccountPromoted25 || s.selectedAccountPromoted30 {
		return nil, false
	}
	if capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || bodyLen > 16 {
		return nil, false
	}
	if s.futureSelectedAccountCompatiblePayloadMatch(payload) {
		return nil, false
	}
	if !s.nextSelectedAccountRequestKind(0x30) {
		return nil, false
	}
	slog.Info("bap capture replay selected-account deferred pre-0x30 short 0x15 branch",
		"event_index", s.eventIndex,
		"live_request_kind", capturedSelectedAccountRequestKind(payload),
		"live_body_len", bodyLen,
	)
	return nil, true
}

func (s *captureReplaySession) nextSelectedAccountRequestKind(kind byte) bool {
	if s.conn == nil || s.eventIndex >= len(s.conn.events) {
		return false
	}
	frame := s.conn.events[s.eventIndex]
	return frame.direction == "client_to_server" && frame.id == 0x08 && capturedSelectedAccountRequestKind(frame.payload) == kind
}

func (s *captureReplaySession) nextSelectedAccountNoResponseRequestKind(kind byte) bool {
	if !s.nextSelectedAccountRequestKind(kind) {
		return false
	}
	serverFrames, _ := capturedImmediateServerFrames(s.conn, s.eventIndex+1)
	return len(serverFrames) == 0
}

func selectedAccountPre30Short15PayloadsCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x15 || capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok || capturedBodyLen != 10 {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != capturedBodyLen || len(capturedPayload) != len(livePayload) {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	bodyStart := 17
	bodyEnd := bodyStart + capturedBodyLen
	capturedSelector := binary.BigEndian.Uint32(capturedPayload[bodyStart : bodyStart+4])
	liveSelector := binary.BigEndian.Uint32(livePayload[bodyStart : bodyStart+4])
	if capturedSelector > 1 || liveSelector > 1 {
		return false
	}
	// Locally authoritative patrol launches and the Mars replay use the same
	// fixed six-byte tail shape, but the penultimate byte varies with the live
	// launch session (for example dc1c in the capture and d01c live). Preserve
	// the selector flexibility already used by this branch, require the fixed
	// handle prefix and final byte, and let request-span rewriting project the
	// complete live tail into the borrowed responses.
	return bytes.Equal(capturedPayload[bodyStart+4:bodyEnd-2], livePayload[bodyStart+4:bodyEnd-2]) &&
		capturedPayload[bodyEnd-1] == livePayload[bodyEnd-1]
}

func nextSelectedAccountClientRequestKind(conn *capturedBAPConnection, start int) (byte, bool) {
	if conn == nil {
		return 0, false
	}
	for i := start; i < len(conn.events); i++ {
		frame := conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return 0, false
		}
		return capturedSelectedAccountRequestKind(frame.payload), true
	}
	return 0, false
}

func (s *captureReplaySession) syntheticSelectedAccountPostTerminalStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if !s.selectedAccountTerminalSeen {
		return nil, false
	}
	switch capturedSelectedAccountRequestKind(payload) {
	case 0x0f:
		if selectedAccountTerminalModeUsesPost15State(s.selectedAccountTerminalMode) {
			// The gold activity tail ends after the captured terminal 0x0e
			// response burst. Repeated post-terminal polls are a local pacing
			// artifact in these modes; fabricating minimal statuses keeps the
			// client in an artificial loop.
			return nil, true
		}
	case 0x15:
		if selectedAccountTerminalModeUsesPost15State(s.selectedAccountTerminalMode) {
			if s.selectedAccountTerminalResponse && !s.selectedAccountDeferredUnmatchedTerminal {
				// Once the captured terminal burst has been emitted, the gold
				// solo activity tail has no further selected-account response.
				// Treat short follow-up 0x15 requests as deferred pacing rather
				// than synthesizing state that can push the client into closure.
				return nil, true
			}
			if !s.selectedAccountPostTerminalStateAllowed() {
				return nil, false
			}
			if frames, ok := s.futureSelectedAccountPostTerminal15Frames(payload); ok {
				return frames, true
			}
			if frames, ok := syntheticSelectedAccountPostTerminalStateFrames(payload); ok {
				return s.renumberSelectedAccountFrames(frames), true
			}
			return nil, false
		}
		if selectedAccountTerminalModeUsesPost15Status(s.selectedAccountTerminalMode) {
			break
		}
		// Hardware activity tails can send a 0x15 immediately after terminal
		// 0x0e without an immediate 0x09 response. Do not fabricate a status
		// here; just prevent stale queued selected-account replay from draining.
		return nil, true
	case 0x25:
		if !s.selectedAccountPostTerminalStateAllowed() {
			return nil, false
		}
		if selectedAccountTerminalModeUsesPost25Status(s.selectedAccountTerminalMode) {
			break
		}
		// The hardware activity tail does not show an immediate selected-account
		// response after the comparable post-terminal follow-up. A fabricated
		// minimal status advances the local no-peer client into an immediate
		// activity close, so treat this as an accepted deferred request instead.
		return nil, true
	default:
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) futureSelectedAccountPostTerminal1AFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if !s.selectedAccountTerminalSeen || !selectedAccountTerminalModeUsesPost1ACapture(s.selectedAccountTerminalMode) {
		return nil, false
	}
	if capturedSelectedAccountRequestKind(payload) != 0x1a {
		return nil, false
	}
	if frames, ok := s.futureSelectedAccountKindFrames(payload, 0x1a); ok {
		return frames, true
	}
	return nil, true
}

func (s *captureReplaySession) futureSelectedAccountPostTerminal15Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || !s.selectedAccountDeferredUnmatchedTerminal || capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	sawTerminal := false
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if kind == 0x0e {
			sawTerminal = true
			i++
			continue
		}
		if !sawTerminal {
			i++
			continue
		}
		if kind != 0x15 {
			i++
			continue
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			i = endIndex
			continue
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.selectedAccountDeferredUnmatchedTerminal = false
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func (s *captureReplaySession) selectedAccountPostTerminalStateAllowed() bool {
	return s.selectedAccountPromoted23After30 || s.selectedAccountPromoted25 || s.selectedAccountPromoted2F || s.selectedAccountDeferredUnmatchedTerminal
}

func syntheticSelectedAccountPostTerminalStateFrames(payload []byte) ([]capturedBAPFrame, bool) {
	frame, ok := compactSelectedAccountStateFrame(payload, 0x27, 0)
	if !ok {
		return nil, false
	}
	return []capturedBAPFrame{frame}, true
}

func compactSelectedAccountStateFrame(livePayload []byte, stateSlot uint32, flags uint32) (capturedBAPFrame, bool) {
	token := capturedSelectedAccountServiceTokenFromPayload(livePayload)
	if len(token) != 8 || capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return capturedBAPFrame{}, false
	}
	body, ok := capturedSelectedAccountRequestBody(livePayload)
	if !ok || len(body) <= 4 {
		return capturedBAPFrame{}, false
	}

	stateBody := make([]byte, 0, 16+len(body))
	var header [8]byte
	binary.BigEndian.PutUint32(header[:4], 0x80000000|stateSlot)
	binary.BigEndian.PutUint32(header[4:], flags)
	stateBody = append(stateBody, header[:]...)
	stateBody = append(stateBody, 0x80)
	stateBody = append(stateBody, body[4:]...)
	stateBody = append(stateBody, 0, 0, 0, 0, 0, 0, 0)

	response := make([]byte, 0, 17+len(stateBody))
	response = append(response, 0x01)
	response = append(response, token...)
	response = append(response, 0x00, 0x00, 0x00, 0x0b)
	response = append(response, byte(len(stateBody)>>24), byte(len(stateBody)>>16), byte(len(stateBody)>>8), byte(len(stateBody)))
	response = append(response, stateBody...)
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x09,
		payload:   response,
	}, true
}

func (s *captureReplaySession) noteSelectedAccountTerminalSeen(clientID uint16, payload []byte) {
	if clientID != 0x08 || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return
	}
	s.selectedAccountTerminalSeen = true
	s.dropPendingSelectedAccountExchanges()
}

func (s *captureReplaySession) noteSelectedAccount15Seen(clientID uint16, payload []byte) {
	if clientID != 0x08 || capturedSelectedAccountRequestKind(payload) != 0x15 {
		return
	}
	s.selectedAccountSeen15 = true
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if ok && bodyLen <= 16 && !s.selectedAccountPromoted30 {
		s.selectedAccountPre30Short15Seen = true
	}
}

func (s *captureReplaySession) shouldSignalSelectedAccountActivityPrepReady(clientID uint16, payload []byte) bool {
	if s == nil || clientID != 0x08 || s.selectedAccountPromoted30 || s.selectedAccountActivityPrepReadySignaled {
		return false
	}
	kind := capturedSelectedAccountRequestKind(payload)
	// Native Mars needs its main-session preparation rows before it will emit
	// the compact 0x15 below. Its stable earlier boundary is the following
	// large 0x25 request after the first large 0x15 exchange.
	if kind == 0x25 && s.selectedAccountSeen15 {
		return true
	}
	if kind == 0x15 {
		bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
		return ok && bodyLen <= 16
	}
	// Preserve the older poll boundary as a fallback for clients that do not
	// expose the compact 0x15 to this listener before polling.
	return kind == 0x0f && s.selectedAccountPre30Short15Seen
}

func (s *captureReplaySession) noteSelectedAccount15Response(frames []capturedBAPFrame) {
	s.selectedAccountResponded15 = true
	if selectedAccountLarge05ResponseFrames(frames) {
		s.selectedAccountRespondedLarge15 = true
	}
}

// replayCompactSelectedAccountHostStateFrames maps the compact 163-byte
// local-authority announcement emitted by some RPCS3 runs onto the capture's
// next 171-byte authoritative exchange. The eight omitted bytes are the
// optional local endpoint record; the remaining request reaches this exact
// causal boundary before any later selected-account request. Advance the
// cursor through the captured response so the following live heartbeat still
// consumes the following captured exchange normally.
func (s *captureReplaySession) replayCompactSelectedAccountHostStateFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || s.selectedAccountPromoted30 || s.selectedAccountRespondedLarge15 ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || liveBodyLen != 163 {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			return nil, false
		}
		capturedBodyLen, capturedOK := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
		if !capturedOK || capturedBodyLen != 171 {
			return nil, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if !selectedAccountLarge05ResponseFrames(serverFrames) {
			return nil, false
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		if s.delayPatrolActivityStatePhaseTo25(0x08, 0x15, frame.payload, serverFrames) {
			slog.Info("bap capture replay mapped compact 163 authority to delayed patrol primary state burst",
				"captured_event_index", i,
				"event_index", s.eventIndex,
				"live_body_len", liveBodyLen,
				"response_frame_count", len(serverFrames),
			)
			return nil, true
		}
		s.noteSelectedAccount15Response(serverFrames)
		slog.Info("bap capture replay selected-account mapped compact 163 authority to merged 171 host-state burst",
			"captured_event_index", i,
			"event_index", s.eventIndex,
			"live_request_kind", capturedSelectedAccountRequestKind(payload),
			"live_body_len", liveBodyLen,
			"response_frame_count", len(serverFrames),
		)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

// replayLateSelectedAccountMerged171Frames handles local-authority launch
// orderings where the normal timeline matcher has already stepped past the
// captured 171-byte authoritative update. Hardware sends that update before
// the heartbeat/refresh branch, but this client can send it either after a
// no-response 0x30 or after a repeated 0x25 refresh consumed the captured
// exchange. Recover only its large host-state response burst without moving
// the replay cursor backwards.
func (s *captureReplaySession) replayLateSelectedAccountMerged171Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || (!s.selectedAccountPromoted30 && !s.selectedAccountPromoted25) || s.selectedAccountRespondedLarge15 ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || liveBodyLen != 171 {
		return nil, false
	}
	end := s.eventIndex
	if end > len(s.conn.events) {
		end = len(s.conn.events)
	}
	for i := end - 1; i >= 0; i-- {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 ||
			capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		capturedBodyLen, capturedOK := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
		if !capturedOK || capturedBodyLen != 171 {
			continue
		}
		serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		if !selectedAccountLarge05ResponseFrames(serverFrames) {
			continue
		}
		s.noteSelectedAccount15Response(serverFrames)
		slog.Info("bap capture replay selected-account replayed late merged 171 host-state burst",
			"captured_event_index", i,
			"event_index", s.eventIndex,
			"live_request_kind", capturedSelectedAccountRequestKind(payload),
			"live_body_len", liveBodyLen,
			"response_frame_count", len(serverFrames),
		)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func (s *captureReplaySession) noteSelectedAccountTerminalResponse(clientID uint16, payload []byte, frames []capturedBAPFrame) {
	if clientID != 0x08 || capturedSelectedAccountRequestKind(payload) != 0x0e || len(frames) == 0 {
		return
	}
	s.selectedAccountTerminalSeen = true
	s.selectedAccountTerminalResponse = true
	s.dropPendingSelectedAccountExchanges()
}

func (s *captureReplaySession) futureSelectedAccountExactPayloadMatch(payload []byte) bool {
	if s.conn == nil {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			continue
		}
		if capturedSelectedAccountPayloadsExactlyMatch(frame.payload, payload) {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) futureSelectedAccountCompatiblePayloadMatch(payload []byte) bool {
	if s.conn == nil {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			continue
		}
		if selectedAccountFuturePayloadsCompatible(frame.payload, payload) {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) syntheticNoPeerPreLaunchActivityEndpointFrames(clientID uint16, context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if !s.noPeerPreLaunchActivityEndpointShouldSynthesize(clientID, payload) {
		return nil, false
	}
	frame, ok := syntheticActivityEndpointFrame(context, payload)
	if !ok {
		return nil, false
	}
	s.queueFutureNoPeerEndpointLaunchTailFrames()
	if s.suppressLaunchSkippedPromotion {
		s.dropPendingLaunchSubtypeExchanges()
	}
	if s.activityEndpointEnd == 0 || s.eventIndex > s.activityEndpointEnd {
		s.activityEndpointEnd = s.eventIndex
	}
	s.launchPromotionStoppedAtEndpoint = true
	s.syntheticNoPeerEndpointBypass = true
	return []capturedBAPFrame{frame}, true
}

func (s *captureReplaySession) noPeerPreLaunchActivityEndpointShouldSynthesize(clientID uint16, payload []byte) bool {
	if !s.endpointBypassesLaunchSubtype(clientID, payload) || s.conn == nil {
		return false
	}
	if s.preservePreActivityLaunchCompletionRecords && s.futureCapturedEndpointWithoutApplicationChallenge(payload) {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		switch frame.id {
		case 0x2a:
			if capturedTwoARequestSubtype(frame.payload) == 0x03 {
				return true
			}
		case 0x10:
			return false
		}
	}
	return false
}

func (s *captureReplaySession) futureCapturedEndpointWithoutApplicationChallenge(payload []byte) bool {
	if s.conn == nil {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x10 {
			continue
		}
		if !capturedClientFrameMatches(frame, 0x10, frame.context, payload) {
			continue
		}
		return !capturedEndpointExchangeIncludesApplicationChallenge(s.conn, i)
	}
	return false
}

func syntheticActivityEndpointFrame(context uint32, livePayload []byte) (capturedBAPFrame, bool) {
	if len(livePayload) != 8 {
		return capturedBAPFrame{}, false
	}
	payload := make([]byte, 18)
	binary.BigEndian.PutUint16(payload[:2], 0x00c8)
	copy(payload[2:10], livePayload)
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x11,
		context:   context,
		payload:   payload,
	}, true
}

func (s *captureReplaySession) syntheticRepeatedActivityEndpointFrames(clientID uint16, context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if clientID != 0x10 || len(payload) != 8 || capturedAllZeroBytes(payload) || s.conn == nil {
		return nil, false
	}
	if !s.consumedCapturedActivityEndpointBeforeCursor() {
		return nil, false
	}
	if s.futureCapturedActivityEndpointRequest(payload) {
		return nil, false
	}
	frame, ok := syntheticActivityEndpointFrame(context, payload)
	if !ok {
		return nil, false
	}
	if s.activityEndpointEnd == 0 || s.eventIndex > s.activityEndpointEnd {
		s.activityEndpointEnd = s.eventIndex
	}
	return []capturedBAPFrame{frame}, true
}

func (s *captureReplaySession) consumedCapturedActivityEndpointBeforeCursor() bool {
	if s.conn == nil || s.eventIndex <= 0 {
		return false
	}
	end := s.eventIndex
	if end > len(s.conn.events) {
		end = len(s.conn.events)
	}
	for i := 0; i < end; i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x10 {
			continue
		}
		frames, _ := capturedImmediateServerFrames(s.conn, i+1)
		if capturedFramesIncludeServerID(frames, 0x11) {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) futureCapturedActivityEndpointRequest(payload []byte) bool {
	if s.conn == nil {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x10 {
			continue
		}
		return capturedClientFrameMatches(frame, 0x10, frame.context, payload)
	}
	return false
}

func (s *captureReplaySession) selectedAccountFallbackFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil {
		return nil, false
	}
	requestKind := capturedSelectedAccountRequestKind(payload)
	maxFrames := 0
	if requestKind == 0x0e {
		maxFrames = 16
	}
	if s.selectedAccountPostLargeStatusPollBurstActive(requestKind) {
		maxFrames = selectedAccountPostLargeStatusPollBurstMaxFrames
	}
	var frames []capturedBAPFrame
	lastClientKind := byte(0)
	var lastClientPayload []byte
	var consumedKinds []byte
	skippedResponseBurst := false
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			i++
			continue
		}
		lastClientKind = capturedSelectedAccountRequestKind(frame.payload)
		lastClientPayload = frame.payload
		i++

		start := i
		for i < len(s.conn.events) {
			next := s.conn.events[i]
			if next.direction == "client_to_server" {
				break
			}
			if next.direction == "server_to_client" && next.isEncrypted() && next.id == 0x09 {
				i++
				continue
			}
			break
		}
		s.preservePatrolActivityStatePhaseBurst(requestKind, lastClientKind, lastClientPayload, s.conn.events[start:i])
		if lastClientKind == 0x0e && requestKind != 0x0e &&
			!s.selectedAccountPost2FPollCanUseTerminal(requestKind) &&
			!(requestKind == 0x0f && s.selectedAccountPost25PollCanUseForLivePoll(lastClientKind)) &&
			!s.selectedAccountPollCanCrossNoResponseTerminal(requestKind, start == i) {
			return nil, false
		}
		if requestKind == 0x0f &&
			lastClientKind == 0x2f &&
			start == i &&
			len(s.pendingSelectedAccount2F) != 0 &&
			capturedSelectedAccountPayloadsMatch(lastClientPayload, s.pendingSelectedAccount2F) {
			s.eventIndex = i
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.noteSelectedAccountFallbackConsumedRequest(0x2f, lastClientKind)
			s.selectedAccountPromoted2F = true
			s.pendingSelectedAccount2F = nil
			slog.Info("bap capture replay selected-account consumed pending 0x2f",
				"captured_event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
			)
			if s.selectedAccountAllowPost2FPoll {
				consumedKinds = append(consumedKinds, lastClientKind)
				continue
			}
			return nil, true
		}
		if requestKind == 0x0f &&
			lastClientKind == 0x25 &&
			start == i &&
			s.selectedAccountPost25PollCanConsumeNoResponse25BeforePending24(i) {
			s.eventIndex = i
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
			slog.Info("bap capture replay selected-account consumed post-0x25 no-response 0x25 before pending 0x24",
				"captured_event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
			)
			return nil, true
		}
		if requestKind == 0x0f &&
			lastClientKind == 0x30 &&
			start == i &&
			s.selectedAccountPromoted25 {
			consumedKinds = append(consumedKinds, lastClientKind)
			slog.Info("bap capture replay selected-account crossed no-response 0x30 branch for live poll",
				"captured_event_index", start,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
			)
			continue
		}
		if requestKind == 0x06 &&
			lastClientKind == 0x06 &&
			start == i &&
			s.selectedAccountStrict06ResponseBurstMatch &&
			selectedAccountDeferred06LivePayloadCompatible(lastClientPayload, payload) {
			s.eventIndex = i
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
			slog.Info("bap capture replay selected-account consumed compatible no-response 0x06 branch",
				"captured_event_index", start,
				"event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"captured_payload_len", len(lastClientPayload),
				"live_payload_len", len(payload),
			)
			return nil, true
		}
		if requestKind == 0x0f &&
			lastClientKind == 0x24 &&
			start == i &&
			s.selectedAccountPost25PollShouldPreservePending24ForLive25(i) {
			if s.selectedAccountPost25PollShouldReleaseDeferredNoResponse24(start) {
				s.eventIndex = i
				s.syncServerIndexToEventIndex(s.eventIndex)
				s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
				slog.Info("bap capture replay selected-account released deferred no-response 0x24 branch to poll",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"deferred_poll_count", s.selectedAccountDeferredNoResponse24PollCount,
				)
				return nil, true
			}
			slog.Info("bap capture replay selected-account preserved pending no-response 0x24 for live 0x25",
				"captured_event_index", start,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"deferred_poll_count", s.selectedAccountDeferredNoResponse24PollCount,
			)
			return nil, true
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPromotePost15Skipped24Response &&
			selectedAccountCapturedShort15ResponseRequiresLive15(lastClientPayload, start != i) {
			if s.selectedAccountPost25PollFullContinuation &&
				selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
				s.selectedAccountPost25PollShouldPromoteDeferredShort15(start) {
				slog.Info("bap capture replay selected-account promoted deferred short 0x15 response branch to poll",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
				)
			} else {
				if s.selectedAccountReleaseNonStatus15ToLiveAfterPolls > 0 && s.selectedAccountReleaseNonStatus15AfterPolls <= 0 {
					s.selectedAccountPost25PollRecordDeferredShort15(start)
				}
				slog.Info("bap capture replay selected-account deferred poll at preserved short 0x15 response branch",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
				)
				return nil, true
			}
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollFullContinuation &&
			selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
			lastClientKind == 0x15 &&
			start != i &&
			s.selectedAccountPost25PollTerminal15BranchAt(start-1, lastClientPayload, s.conn.events[start:i]) {
			deferredPollCount := s.selectedAccountPost25PollRecordDeferredTerminal15(start)
			if s.selectedAccountPost25PollShouldReleaseDeferredTerminal15(start) {
				frames := annotateSelectedAccountReplayFrames(s.conn.events[start:i], 0x08, lastClientPayload, payload)
				s.eventIndex = i
				s.syncServerIndexToEventIndex(s.eventIndex)
				s.noteSelectedAccount15Response(frames)
				slog.Info("bap capture replay selected-account released terminal 0x15 branch to poll",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", len(frames),
					"deferred_poll_count", deferredPollCount,
				)
				return s.rewriteCapturedServerFramesForClient(frames, 0x08, lastClientPayload, payload), true
			}
			slog.Info("bap capture replay selected-account preserved terminal 0x15 branch for live 0x15",
				"captured_event_index", start,
				"event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"response_frame_count", i-start,
				"deferred_poll_count", deferredPollCount,
			)
			return nil, true
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollFullContinuation &&
			selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
			lastClientKind == 0x15 &&
			start != i &&
			!selectedAccountPost25PollStatusOnlyCanUse15Burst(s.conn.events[start:i]) &&
			(s.selectedAccountPost25PollShouldPreserveNonStatus15Branch(i, s.conn.events[start:i]) ||
				s.selectedAccountReleaseNonStatus15AfterPolls > 0 ||
				s.selectedAccountReleaseNonStatus15ToLiveAfterPolls > 0) {
			if s.selectedAccountPost25PollTerminal15BranchAt(start-1, lastClientPayload, s.conn.events[start:i]) {
				slog.Info("bap capture replay selected-account preserved terminal 0x15 branch for live 0x15",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
				)
				return nil, true
			}
			if s.selectedAccountPost25PollShouldPromoteDeferredShort15(start) {
				slog.Info("bap capture replay selected-account promoted deferred non-status 0x15 branch to poll",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
				)
			} else {
				if s.selectedAccountDeferredShort15EventIndex != start {
					s.selectedAccountDeferredShort15EventIndex = start
					s.selectedAccountDeferredShort15PollCount = 0
				}
				if s.selectedAccountReleaseNonStatus15ToLiveAfterPolls > 0 && s.selectedAccountReleaseNonStatus15AfterPolls <= 0 {
					s.selectedAccountPost25PollRecordDeferredShort15(start)
				}
				slog.Info("bap capture replay selected-account preserved non-status 0x15 branch for live 0x15",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
				)
				if frames, ok := s.syntheticSelectedAccountPreservedNonStatus15PollStatusFrames(payload, start, i-start); ok {
					return frames, true
				}
				return nil, true
			}
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollFullContinuation &&
			start != i &&
			selectedAccountPost25PollPreservedResponseKind(lastClientKind) {
			if len(frames) > 0 && s.selectedAccountPost25PollBurstActive(requestKind) {
				break
			}
			if lastClientKind == 0x25 && s.selectedAccountPost25PollShouldReleaseDeferred25(start) {
				s.eventIndex = i
				s.syncServerIndexToEventIndex(s.eventIndex)
				s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
				slog.Info("bap capture replay selected-account released deferred responding 0x25 branch to poll",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferred25PollCount,
				)
				return s.rewriteCapturedServerFramesForClient(s.conn.events[start:i], 0x08, lastClientPayload, payload), true
			}
			slog.Info("bap capture replay selected-account preserved post-0x25 poll branch",
				"captured_event_index", start,
				"event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"response_frame_count", i-start,
			)
			return nil, false
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollStatusOnly &&
			!s.selectedAccountPost25PollFullContinuation &&
			lastClientKind == 0x24 &&
			start != i {
			if s.selectedAccountPost25PollShouldReleaseDeferred24(start) {
				s.eventIndex = i
				s.syncServerIndexToEventIndex(s.eventIndex)
				s.selectedAccountReleasedResponding24EventIndex = s.eventIndex
				s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
				slog.Info("bap capture replay selected-account released deferred responding 0x24 branch to poll",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferred24PollCount,
				)
				return s.rewriteCapturedServerFramesForClient(s.conn.events[start:i], 0x08, lastClientPayload, payload), true
			}
			slog.Info("bap capture replay selected-account deferred poll at preserved responding 0x24 branch",
				"captured_event_index", start,
				"event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"response_frame_count", i-start,
				"deferred_poll_count", s.selectedAccountDeferred24PollCount,
			)
			return nil, true
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollStatusOnly &&
			!s.selectedAccountPost25PollFullContinuation &&
			lastClientKind == 0x15 &&
			start != i &&
			!selectedAccountPost25PollStatusOnlyCanUse15Burst(s.conn.events[start:i]) {
			if !s.selectedAccountPost25PollShouldPromoteDeferredShort15(start) {
				if s.selectedAccountReleaseNonStatus15ToLiveAfterPolls > 0 && s.selectedAccountReleaseNonStatus15AfterPolls <= 0 {
					s.selectedAccountPost25PollRecordDeferredShort15(start)
				}
				slog.Info("bap capture replay selected-account deferred poll at preserved non-status 0x15 branch",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
				)
				if frames, ok := s.syntheticSelectedAccountPreservedNonStatus15PollStatusFrames(payload, start, i-start); ok {
					return frames, true
				}
				return nil, true
			}
			slog.Info("bap capture replay selected-account promoted deferred non-status 0x15 branch to poll",
				"captured_event_index", start,
				"event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"response_frame_count", i-start,
				"deferred_poll_count", s.selectedAccountDeferredShort15PollCount,
			)
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollStatusOnly &&
			!s.selectedAccountPost25PollFullContinuation &&
			!s.selectedAccountPost25PollBurstContinuation &&
			lastClientKind == 0x25 &&
			start != i {
			if s.selectedAccountPost25PollShouldReleaseDeferred25(start) {
				s.eventIndex = i
				s.syncServerIndexToEventIndex(s.eventIndex)
				s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
				slog.Info("bap capture replay selected-account released deferred responding 0x25 branch to poll",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferred25PollCount,
				)
				return s.rewriteCapturedServerFramesForClient(s.conn.events[start:i], 0x08, lastClientPayload, payload), true
			}
			slog.Info("bap capture replay selected-account deferred poll at preserved responding 0x25 branch",
				"captured_event_index", start,
				"event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"response_frame_count", i-start,
				"deferred_poll_count", s.selectedAccountDeferred25PollCount,
			)
			return nil, true
		}
		if s.selectedAccount25FallbackBlockedByPending15(requestKind, lastClientKind, start == i) {
			return nil, false
		}
		if requestKind == 0x25 && lastClientKind == 0x24 && start == i {
			if s.selectedAccountAllow25Across24To15 && s.selectedAccount25CanStepAcrossPending24(i) {
				consumedKinds = append(consumedKinds, lastClientKind)
				continue
			}
			s.eventIndex = i
			s.syncServerIndexToEventIndex(s.eventIndex)
			s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
			return nil, true
		}
		if !s.selectedAccountFallbackBurstMatchesRequest(requestKind, lastClientKind, selectedAccountConsumedPending24(consumedKinds)) {
			if s.selectedAccountFallbackScanStops(requestKind, lastClientKind) {
				if len(frames) > 0 && s.selectedAccountPost25PollBurstActive(requestKind) {
					break
				}
				return nil, false
			}
			if start == i {
				consumedKinds = append(consumedKinds, lastClientKind)
			} else {
				skippedResponseBurst = true
			}
			continue
		}
		if !selectedAccountFallbackBurstPayloadsMatch(requestKind, lastClientPayload, payload, start != i, s.selectedAccountStrict06ResponseBurstMatch) {
			if start == i {
				consumedKinds = append(consumedKinds, lastClientKind)
			} else {
				skippedResponseBurst = true
			}
			continue
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollStatusOnly &&
			s.selectedAccountStrict06ResponseBurstMatch &&
			!s.selectedAccountPost25PollBurstContinuation &&
			lastClientKind == 0x06 &&
			start != i {
			if s.selectedAccountPost25PollShouldReleaseDeferred06(start) {
				slog.Info("bap capture replay selected-account armed deferred 0x06 branch for live 0x06",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferred06PollCount,
				)
			} else {
				slog.Info("bap capture replay selected-account preserved 0x06 branch for live 0x06",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferred06PollCount,
				)
			}
			return nil, true
		}
		if requestKind == 0x0f &&
			s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollStatusOnly &&
			!s.selectedAccountPost25PollBurstContinuation &&
			lastClientKind != 0x0f &&
			lastClientKind != 0x15 &&
			start != i &&
			!selectedAccountSmall05ResponseFrames(s.conn.events[start:i]) {
			if lastClientKind == 0x06 && s.selectedAccountPost25PollShouldReleaseDeferred06(start) {
				slog.Info("bap capture replay selected-account armed deferred non-status 0x06 branch for live 0x06",
					"captured_event_index", start,
					"event_index", s.eventIndex,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
					"response_frame_count", i-start,
					"deferred_poll_count", s.selectedAccountDeferred06PollCount,
				)
				return nil, true
			}
			skippedResponseBurst = true
			slog.Info("bap capture replay selected-account skipped non-status branch for poll",
				"captured_event_index", start,
				"event_index", s.eventIndex,
				"live_request_kind", requestKind,
				"captured_request_kind", lastClientKind,
				"response_frame_count", i-start,
			)
			continue
		}
		if start == i && skippedResponseBurst {
			if requestKind == 0x2f && lastClientKind == 0x2f {
				s.pendingSelectedAccount2F = append(s.pendingSelectedAccount2F[:0], payload...)
				s.selectedAccountPromoted2F = true
				slog.Info("bap capture replay selected-account parked early 0x2f",
					"captured_event_index", start,
					"live_request_kind", requestKind,
					"captured_request_kind", lastClientKind,
				)
				return nil, true
			}
			return nil, false
		}
		s.eventIndex = i
		s.syncServerIndexToEventIndex(s.eventIndex)
		crossedPending24 := selectedAccountConsumedPending24(consumedKinds)
		for _, kind := range consumedKinds {
			s.noteSelectedAccountFallbackConsumedRequest(requestKind, kind)
		}
		s.noteSelectedAccountFallbackConsumedRequest(requestKind, lastClientKind)
		if start == i {
			if s.selectedAccountPost25PollBurstCanSkipNoResponse(requestKind, lastClientKind) {
				consumedKinds = append(consumedKinds, lastClientKind)
				continue
			}
			return nil, true
		}
		frames = append(frames, annotateSelectedAccountReplayFrames(s.conn.events[start:i], 0x08, lastClientPayload, payload)...)
		if requestKind == 0x15 && lastClientKind == 0x15 && start != i {
			forceSkipped24 := s.selectedAccountDeferredShort15EventIndex == start
			frames, _ = s.appendSelectedAccountPost15Skipped24Response(frames, s.eventIndex, forceSkipped24)
			if forceSkipped24 {
				s.selectedAccountDeferredShort15EventIndex = -1
				s.selectedAccountDeferredShort15PollCount = 0
			}
		}
		if requestKind == 0x25 && lastClientKind == 0x15 && crossedPending24 {
			frames = append(frames, s.selectedAccount25CrossContinuationFrames(i)...)
		}
		if s.selectedAccountPost25PollBurstShouldContinue(requestKind, lastClientKind, len(frames), maxFrames) {
			continue
		}
		if maxFrames == 0 || len(frames) >= maxFrames {
			break
		}
	}
	if len(frames) == 0 {
		return nil, false
	}
	if requestKind == 0x15 {
		s.noteSelectedAccount15Response(frames)
	}
	if lastClientKind == 0x0e {
		s.noteSelectedAccountTerminalResponse(0x08, lastClientPayload, frames)
	}
	return s.rewriteCapturedServerFramesForClient(frames, 0x08, lastClientPayload, payload), true
}

// preservePatrolActivityStatePhaseBurst bridges one target-specific request
// reordering without changing the captured Mars choreography. The residual
// Plains state causes an early second heartbeat. Replay may scan across the
// captured first authoritative-data response to find Mars's second heartbeat;
// keep that exact full-state burst so the following live 0x15 still receives
// the state transition it semantically requested.
func (s *captureReplaySession) preservePatrolActivityStatePhaseBurst(liveKind, capturedKind byte, capturedRequest []byte, frames []capturedBAPFrame) {
	if !s.selectedAccountPreservePatrolActivityStatePhase ||
		len(s.pendingPatrolActivityStateFrames) != 0 ||
		liveKind != 0x25 || capturedKind != 0x15 ||
		!capturedPatrolActivityStatePhaseBurst(frames) {
		return
	}
	s.pendingPatrolActivityStateCapturedRequest = append([]byte(nil), capturedRequest...)
	s.pendingPatrolActivityStateFrames = append([]capturedBAPFrame(nil), frames...)
	slog.Info("bap capture replay preserved patrol activity-state phase burst",
		"live_request_kind", liveKind,
		"captured_request_kind", capturedKind,
		"response_frame_count", len(frames),
	)
}

func (s *captureReplaySession) takePendingPatrolActivityStatePhaseFrames(payload []byte) ([]capturedBAPFrame, bool) {
	wantKind := byte(0x15)
	if s.selectedAccountDelayPatrolActivityStatePhaseTo25 {
		wantKind = 0x25
	}
	if capturedSelectedAccountRequestKind(payload) != wantKind || len(s.pendingPatrolActivityStateFrames) == 0 {
		return nil, false
	}
	capturedRequest := append([]byte(nil), s.pendingPatrolActivityStateCapturedRequest...)
	frames := append([]capturedBAPFrame(nil), s.pendingPatrolActivityStateFrames...)
	s.pendingPatrolActivityStateCapturedRequest = nil
	s.pendingPatrolActivityStateFrames = nil
	frames = s.rewriteCapturedServerFramesForClient(frames, 0x08, capturedRequest, payload)
	s.noteSelectedAccount15Response(frames)
	slog.Info("bap capture replay released preserved patrol activity-state phase burst",
		"live_request_kind", capturedSelectedAccountRequestKind(payload),
		"response_frame_count", len(frames),
	)
	return frames, true
}

// replayPatrolPrimaryReadyGlobalStateFrames republishes the already-installed
// Plains/Oasis global state on the sixth short status poll after the fifth
// target global row. Run 382 measured ordinal 0x48 as loading through five
// seconds and registered by ten seconds; the sixth two-second poll is the
// first conservative request/response boundary after that ready transition.
// The republish is deliberately a normal selected-account response, not an
// unsolicited push or a client-memory mutation.
func (s *captureReplaySession) replayPatrolPrimaryReadyGlobalStateFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if !s.selectedAccountRepublishPatrolPrimaryReadyState ||
		s.patrolPrimaryReadyRepublished ||
		s.patrolActivityAuthorityGlobalRows < 5 ||
		capturedSelectedAccountRequestKind(payload) != 0x0f {
		return nil, false
	}
	s.patrolPrimaryReadyRepublishPollCount++
	if s.patrolPrimaryReadyRepublishPollCount < 6 {
		return nil, false
	}

	carrier, ok := s.cachedReplayPatrolPrimaryActivityStateCarrier()
	if !ok {
		return nil, false
	}
	body, ok := buildReplayPatrolPlainsOasisGlobalActivityState(carrier.globalBody, patrolReplayPlainsActivityIndex)
	if !ok {
		return nil, false
	}
	projectReplayPatrolPlainsOasisBootstrapSlice(body)
	if capturedIdentity, identityOK := s.accountIdentity(); identityOK &&
		len(carrier.accountIdentity) == len(capturedIdentity) &&
		!bytes.Equal(carrier.accountIdentity, capturedIdentity) {
		replaceAllEqualLengthBits(body, carrier.accountIdentity, capturedIdentity)
	}

	token := capturedSelectedAccountServiceTokenFromPayload(payload)
	if len(token) != 8 {
		return nil, false
	}
	response := make([]byte, 0, 17+len(body))
	response = append(response, 0x01)
	response = append(response, token...)
	var header [8]byte
	binary.BigEndian.PutUint32(header[:4], 0x01)
	binary.BigEndian.PutUint32(header[4:], uint32(len(body)))
	response = append(response, header[:]...)
	response = append(response, body...)
	frame := capturedBAPFrame{
		direction:                      "server_to_client",
		frameKind:                      1,
		id:                             0x09,
		payload:                        response,
		selectedAccountCapturedRequest: append([]byte(nil), payload...),
		selectedAccountLiveRequest:     append([]byte(nil), payload...),
	}
	s.patrolPrimaryReadyRepublished = true
	slog.Info("bap capture replay republished ready patrol primary global state",
		"target_global_rows", s.patrolActivityAuthorityGlobalRows,
		"post_target_poll", s.patrolPrimaryReadyRepublishPollCount,
		"response_kind", "0x01",
		"body_bytes", len(body),
		"bootstrap_slice_ordinal", fmt.Sprintf("0x%02x", patrolReplayPlainsOasisBootstrapSliceOrdinal),
	)
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

// delayPatrolActivityStatePhaseTo25 holds the Mars primary state burst for the
// next heartbeat. Native Deltas emits the same opening request kinds as Mars,
// but its first authoritative-data request is no-response and the following
// heartbeat receives the large state/global pair. Delaying only this exact
// burst preserves the locally hosted Mars timeline while matching Deltas's
// primary response boundary.
func (s *captureReplaySession) delayPatrolActivityStatePhaseTo25(clientID uint16, requestKind byte, capturedRequest []byte, frames []capturedBAPFrame) bool {
	if !s.selectedAccountDelayPatrolActivityStatePhaseTo25 ||
		s.patrolPrimaryContinuationSent ||
		clientID != 0x08 || requestKind != 0x15 ||
		len(s.pendingPatrolActivityStateFrames) != 0 ||
		!capturedPatrolActivityStatePhaseBurst(frames) {
		return false
	}
	if s.patrolPrimaryActivityStatePromotedAtBootstrap {
		slog.Info("bap capture replay consumed original patrol primary activity-state phase after bootstrap promotion",
			"live_request_kind", requestKind,
			"response_frame_count", len(frames),
		)
		return true
	}
	s.pendingPatrolActivityStateCapturedRequest = append([]byte(nil), capturedRequest...)
	s.pendingPatrolActivityStateFrames = append([]capturedBAPFrame(nil), frames...)
	slog.Info("bap capture replay delayed patrol primary activity-state phase burst",
		"live_request_kind", requestKind,
		"release_request_kind", 0x25,
		"response_frame_count", len(frames),
	)
	return true
}

func capturedPatrolActivityStatePhaseBurst(frames []capturedBAPFrame) bool {
	stateIndex := -1
	globalIndex := -1
	for i, frame := range frames {
		if frame.id != 0x09 {
			continue
		}
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05); ok {
			if _, exact := capturedReplayMarsActivityKeyOffsets(body); exact {
				stateIndex = i
			}
		}
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			globalIndex = i
		}
	}
	return stateIndex >= 0 && globalIndex > stateIndex
}

func (s *captureReplaySession) releaseSelectedAccountDeferred06ToLive06Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x06 {
		return nil, false
	}
	if s.selectedAccountReleaseNonStatus06AfterPolls <= 0 ||
		s.selectedAccountDeferred06PollCount < s.selectedAccountReleaseNonStatus06AfterPolls ||
		s.selectedAccountDeferred06EventIndex <= 0 ||
		s.selectedAccountDeferred06EventIndex > len(s.conn.events) {
		return nil, false
	}

	responseStart := s.selectedAccountDeferred06EventIndex
	requestIndex := responseStart - 1
	if requestIndex < 0 || requestIndex >= len(s.conn.events) {
		return nil, false
	}
	capturedRequest := s.conn.events[requestIndex]
	if capturedRequest.direction != "client_to_server" ||
		capturedRequest.id != 0x08 ||
		capturedSelectedAccountRequestKind(capturedRequest.payload) != 0x06 ||
		!selectedAccountDeferred06LivePayloadCompatible(capturedRequest.payload, payload) {
		return nil, false
	}
	serverFrames, endIndex := capturedImmediateServerFrames(s.conn, responseStart)
	if len(serverFrames) == 0 {
		return nil, false
	}

	frames := annotateSelectedAccountReplayFrames(serverFrames, 0x08, capturedRequest.payload, payload)
	s.eventIndex = endIndex
	s.syncServerIndexToEventIndex(s.eventIndex)
	s.noteSelectedAccountFallbackConsumedRequest(0x06, 0x06)
	s.selectedAccountDeferred06EventIndex = 0
	s.selectedAccountDeferred06PollCount = 0
	slog.Info("bap capture replay selected-account released deferred non-status 0x06 branch to live 0x06",
		"captured_event_index", responseStart,
		"event_index", s.eventIndex,
		"live_request_kind", capturedSelectedAccountRequestKind(payload),
		"captured_request_kind", capturedSelectedAccountRequestKind(capturedRequest.payload),
		"response_frame_count", len(frames),
	)
	return s.rewriteCapturedServerFramesForClient(frames, 0x08, capturedRequest.payload, payload), true
}

func selectedAccountDeferred06LivePayloadCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccount06PayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x06 ||
		capturedSelectedAccountRequestKind(livePayload) != 0x06 {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok || capturedBodyLen < 8 || capturedBodyLen > 24 {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen < 8 || liveBodyLen > 24 {
		return false
	}
	capturedBodyEnd := 17 + capturedBodyLen
	liveBodyEnd := 17 + liveBodyLen
	if capturedBodyEnd > len(capturedPayload) || liveBodyEnd > len(livePayload) {
		return false
	}
	// Short sensor_sense_update requests carry a stable account/object prefix,
	// while the tail bytes and trailer behave like counters or phase bits across
	// otherwise successful solo captures and RPCS3 runs.
	return bytes.Equal(capturedPayload[17:25], livePayload[17:25])
}

func (s *captureReplaySession) selectedAccountPost25PollBurstActive(requestKind byte) bool {
	return requestKind == 0x0f &&
		s.selectedAccountAllowPost25Poll &&
		s.selectedAccountPromoted25 &&
		s.selectedAccountPost25PollBurstContinuation &&
		(s.selectedAccountPost25PollFullContinuation ||
			s.selectedAccountPostLargeStatusPollBurstActive(requestKind))
}

func (s *captureReplaySession) selectedAccountPostLargeStatusPollBurstActive(requestKind byte) bool {
	return requestKind == 0x0f &&
		s.selectedAccountAllowPost25Poll &&
		s.selectedAccountPromoted25 &&
		s.selectedAccountPost25PollStatusOnly &&
		!s.selectedAccountPost25PollFullContinuation &&
		s.selectedAccountPost25PollBurstContinuation &&
		s.selectedAccountRespondedLarge15
}

func (s *captureReplaySession) selectedAccountPost25PollBurstCanSkipNoResponse(requestKind, capturedKind byte) bool {
	if !s.selectedAccountPost25PollBurstActive(requestKind) {
		return false
	}
	return s.selectedAccountPost25PollBurstContinuationKind(capturedKind)
}

func (s *captureReplaySession) selectedAccountPost25PollBurstShouldContinue(requestKind, capturedKind byte, frameCount, maxFrames int) bool {
	if !s.selectedAccountPost25PollBurstActive(requestKind) {
		return false
	}
	if maxFrames > 0 && frameCount >= maxFrames {
		return false
	}
	if capturedKind == 0x0e && frameCount > 0 {
		return false
	}
	if capturedKind != 0x0f && frameCount > 0 {
		return false
	}
	return s.selectedAccountPost25PollBurstContinuationKind(capturedKind)
}

func (s *captureReplaySession) selectedAccountMid06NoPeerBranchFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || !s.selectedAccountStrict06ResponseBurstMatch {
		return nil, false
	}
	if capturedSelectedAccountRequestKind(payload) != 0x06 || !selectedAccountMid06NoPeerPayload(payload) {
		return nil, false
	}

	currentIndex := -1
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		currentIndex = i
		break
	}
	if currentIndex < 0 {
		return nil, false
	}

	current := s.conn.events[currentIndex]
	if capturedSelectedAccountRequestKind(current.payload) != 0x06 ||
		!selectedAccountMid06NoPeerPayload(current.payload) ||
		!selectedAccountMid06NoPeerPayloadsCompatible(current.payload, payload) {
		return nil, false
	}

	if serverFrames, _ := capturedImmediateServerFrames(s.conn, currentIndex+1); len(serverFrames) != 0 {
		return nil, false
	}
	_, nextIndex := capturedImmediateServerFrames(s.conn, currentIndex+1)
	if nextIndex <= currentIndex || nextIndex >= len(s.conn.events) {
		return nil, false
	}

	next := s.conn.events[nextIndex]
	if next.direction != "client_to_server" ||
		next.id != 0x08 ||
		capturedSelectedAccountRequestKind(next.payload) != 0x06 ||
		!selectedAccountMid06NoPeerFollowupPayload(next.payload) {
		return nil, false
	}
	responseFrames, endIndex := capturedImmediateServerFrames(s.conn, nextIndex+1)
	if !selectedAccountMid06NoPeerResponseBurst(responseFrames) {
		return nil, false
	}

	frames := annotateSelectedAccountReplayFrames(responseFrames, 0x08, next.payload, payload)
	s.eventIndex = endIndex
	s.syncServerIndexToEventIndex(s.eventIndex)
	slog.Info("bap capture replay selected-account promoted mid-0x06 no-peer sibling branch",
		"captured_event_index", currentIndex,
		"captured_response_event_index", nextIndex,
		"new_event_index", s.eventIndex,
		"live_request_kind", capturedSelectedAccountRequestKind(payload),
		"captured_request_kind", capturedSelectedAccountRequestKind(current.payload),
		"captured_response_request_kind", capturedSelectedAccountRequestKind(next.payload),
		"response_frame_count", len(responseFrames),
	)
	return s.rewriteCapturedServerFramesForClient(frames, 0x08, next.payload, payload), true
}

func selectedAccountMid06NoPeerPayload(payload []byte) bool {
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	return ok && bodyLen >= 180 && bodyLen <= 240
}

func selectedAccountMid06NoPeerFollowupPayload(payload []byte) bool {
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	return ok && bodyLen >= 40 && bodyLen <= 80
}

func selectedAccountMid06NoPeerPayloadsCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x06 || capturedSelectedAccountRequestKind(livePayload) != 0x06 {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok || capturedBodyLen < 180 || capturedBodyLen > 240 {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen < 180 || liveBodyLen > 240 {
		return false
	}
	const prefixLen = 24
	capturedBodyEnd := 17 + capturedBodyLen
	liveBodyEnd := 17 + liveBodyLen
	if capturedBodyEnd > len(capturedPayload) || liveBodyEnd > len(livePayload) ||
		capturedBodyLen < prefixLen || liveBodyLen < prefixLen {
		return false
	}
	return bytes.Equal(capturedPayload[17:17+prefixLen], livePayload[17:17+prefixLen])
}

func selectedAccountMid06NoPeerResponseBurst(frames []capturedBAPFrame) bool {
	if len(frames) != 2 {
		return false
	}
	first, ok := capturedSelectedAccountResponseKind(frames[0].payload)
	if !ok || first != 0x05 {
		return false
	}
	second, ok := capturedSelectedAccountResponseKind(frames[1].payload)
	return ok && second == 0x0b
}

func (s *captureReplaySession) selectedAccountPost25PollBurstContinuationKind(kind byte) bool {
	if s.selectedAccountPost25PollFullContinuation {
		return selectedAccountPost25PollFullContinuationKind(kind)
	}
	if s.selectedAccountRespondedLarge15 && s.selectedAccountPost25PollStatusOnly {
		return selectedAccountPostLargeStatusPollContinuationKind(kind)
	}
	return false
}

func (s *captureReplaySession) selectedAccount25CrossContinuationFrames(start int) []capturedBAPFrame {
	limit := s.selectedAccount25CrossContinuationExchangeLimit
	if limit <= 0 || s.conn == nil {
		return nil
	}
	if start < 0 {
		start = 0
	}
	if start > len(s.conn.events) {
		start = len(s.conn.events)
	}

	i := start
	exchanges := 0
	var frames []capturedBAPFrame
	for i < len(s.conn.events) && exchanges < limit {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			break
		}
		if !selectedAccountPost25CrossContinuationKind(capturedSelectedAccountRequestKind(frame.payload)) {
			break
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) > 0 {
			frames = append(frames, serverFrames...)
			exchanges++
		}
		i = endIndex
	}
	if selectedAccountTerminalModeDrainsContinuation(s.selectedAccountTerminalMode) {
		if continuation, terminalIndex, continuationRequests, responseFrames, ok := s.selectedAccountContinuationResponseFramesUntilTerminal(i); ok {
			frames = append(frames, continuation...)
			i = terminalIndex
			slog.Info("bap capture replay selected-account appended 0x25-cross terminal-continuation",
				"captured_terminal_event_index", terminalIndex,
				"continuation_requests", continuationRequests,
				"response_frame_count", responseFrames,
				"frame_count", len(continuation),
			)
		}
	}
	if len(frames) == 0 {
		return nil
	}
	s.eventIndex = i
	s.syncServerIndexToEventIndex(s.eventIndex)
	slog.Info("bap capture replay selected-account appended 0x25-cross continuation",
		"exchange_limit", limit,
		"exchanges", exchanges,
		"frame_count", len(frames),
		"event_index", s.eventIndex,
	)
	return frames
}

func (s *captureReplaySession) selectedAccountContinuationResponseFramesUntilTerminal(start int) ([]capturedBAPFrame, int, int, int, bool) {
	if s.conn == nil {
		return nil, 0, 0, 0, false
	}
	if start < 0 {
		start = 0
	}
	if start > len(s.conn.events) {
		start = len(s.conn.events)
	}

	var frames []capturedBAPFrame
	continuationRequests := 0
	responseFrames := 0
	for i := start; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, 0, 0, 0, false
		}
		if capturedSelectedAccountRequestKind(frame.payload) == 0x0e {
			return frames, i, continuationRequests, responseFrames, responseFrames > 0
		}
		if capturedSelectedAccountRequestKind(frame.payload) == 0x06 {
			continuationRequests++
		}

		i++
		for i < len(s.conn.events) {
			next := s.conn.events[i]
			if next.direction != "server_to_client" || !next.isEncrypted() || next.id != 0x09 {
				break
			}
			frames = append(frames, next)
			responseFrames++
			i++
		}
	}
	return nil, 0, 0, 0, false
}

func selectedAccountPost25CrossContinuationKind(kind byte) bool {
	switch kind {
	case 0x0f, 0x11, 0x15, 0x24:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) selectedAccount25FallbackBlockedByPending15(requestKind, capturedKind byte, noResponse bool) bool {
	return requestKind == 0x25 &&
		capturedKind == 0x15 &&
		noResponse &&
		s.selectedAccountPromoted25 &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode)
}

func (s *captureReplaySession) noteSelectedAccountFallbackConsumedRequest(requestKind, capturedKind byte) {
	switch capturedKind {
	case 0x30:
		s.selectedAccountPromoted30 = true
	case 0x2f:
		s.selectedAccountPromoted2F = true
	}
	if requestKind == 0x25 {
		s.selectedAccountPromoted25 = true
	}
	if requestKind == 0x25 && capturedKind == 0x23 && s.selectedAccountPromoted30 {
		s.selectedAccountPromoted23After30 = true
	}
}

func (s *captureReplaySession) futureSelectedAccountKindFrames(payload []byte, requestKind byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != requestKind {
		return nil, false
	}
	if frames, ok := s.futureSelectedAccountKindFramesFrom(payload, requestKind, s.eventIndex, len(s.conn.events)); ok {
		return frames, true
	}
	if requestKind == 0x2f && s.selectedAccountPromoted2F {
		return nil, false
	}
	if s.eventIndex > 0 {
		return s.futureSelectedAccountKindFramesFrom(payload, requestKind, 0, s.eventIndex)
	}
	return nil, false
}

func (s *captureReplaySession) futureSelectedAccountKindFramesFrom(payload []byte, requestKind byte, start, end int) ([]capturedBAPFrame, bool) {
	for i := start; i < end; i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != requestKind {
			continue
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			continue
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		if requestKind == 0x2f {
			s.selectedAccountPromoted2F = true
		}
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func (s *captureReplaySession) selectedAccountFallbackScanStops(requestKind, capturedKind byte) bool {
	if requestKind == 0x0f && capturedKind != 0 {
		if capturedKind == 0x0f {
			return false
		}
		if capturedKind == 0x30 {
			return !s.selectedAccountAllow0FAs30 ||
				(s.selectedAccountPromoted25 && s.selectedAccountPost25PollExactOnly)
		}
		if capturedKind == 0x2f && len(s.pendingSelectedAccount2F) != 0 {
			return false
		}
		if s.selectedAccountAllowPost25Poll && s.selectedAccountPromoted25 && s.selectedAccountPost25PollScanKind(capturedKind) {
			return false
		}
		if requestKind == 0x0f && s.selectedAccountPost25PollBurstActive(requestKind) && s.selectedAccountPost25PollBurstContinuationKind(capturedKind) {
			return false
		}
		if s.selectedAccountAllowPost2FPoll && s.selectedAccountPromoted2F && selectedAccountPost2FPollContinuationKind(capturedKind) {
			return false
		}
		return true
	}
	return false
}

func (s *captureReplaySession) selectedAccountFallbackBurstMatchesRequest(requestKind, capturedKind byte, crossedPending24 bool) bool {
	if requestKind == 0 {
		return false
	}
	if requestKind == capturedKind {
		return true
	}
	if s.selectedAccountAllow25To23 && requestKind == 0x25 && capturedKind == 0x23 && (s.selectedAccountPromoted30 || s.selectedAccountPromoted2F) {
		return true
	}
	if requestKind == 0x25 &&
		capturedKind == 0x24 &&
		s.selectedAccountPromoted25 &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
		!s.selectedAccountSeen15 &&
		!s.selectedAccountResponded15 {
		return true
	}
	if requestKind == 0x25 &&
		capturedKind == 0x15 &&
		s.selectedAccountAllow25Across24To15 &&
		s.selectedAccountPromoted25 &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
		crossedPending24 &&
		((!s.selectedAccountSeen15 && !s.selectedAccountResponded15) ||
			s.selectedAccountAllow25Across24To15AfterSeen15) {
		return true
	}
	if s.selectedAccountPost2FPollCanUse(requestKind, capturedKind) {
		return true
	}
	if s.selectedAccountAllowPost25Poll && requestKind == 0x0f && s.selectedAccountPromoted25 && s.selectedAccountPost25PollCanUseForLivePoll(capturedKind) {
		return true
	}
	if requestKind == 0x0f && s.selectedAccountPost25PollBurstActive(requestKind) && s.selectedAccountPost25PollBurstContinuationKind(capturedKind) {
		return true
	}
	return false
}

func selectedAccountConsumedPending24(kinds []byte) bool {
	for _, kind := range kinds {
		if kind == 0x24 {
			return true
		}
	}
	return false
}

func fmtSelectedAccountKinds(kinds []byte) string {
	if len(kinds) == 0 {
		return ""
	}
	parts := make([]string, len(kinds))
	for i, kind := range kinds {
		parts[i] = fmt.Sprintf("0x%02x", kind)
	}
	return strings.Join(parts, ",")
}

func selectedAccountFallbackBurstPayloadsMatch(requestKind byte, capturedPayload, livePayload []byte, hasResponseBurst bool, strict06ResponseBurstMatch bool) bool {
	if requestKind == 0x06 && strict06ResponseBurstMatch && capturedSelectedAccountRequestKind(capturedPayload) == 0x06 {
		return capturedSelectedAccount06ResponseBurstPayloadsMatch(capturedPayload, livePayload)
	}
	if !hasResponseBurst {
		return true
	}
	switch requestKind {
	case 0x15:
		if capturedSelectedAccountRequestKind(capturedPayload) != 0x15 {
			return true
		}
		return capturedSelectedAccount15ResponseBurstPayloadsMatch(capturedPayload, livePayload)
	case 0x25:
		if capturedSelectedAccountRequestKind(capturedPayload) != 0x25 {
			return true
		}
		return capturedSelectedAccountPayloadsMatch(capturedPayload, livePayload)
	default:
		return true
	}
}

func capturedSelectedAccount06ResponseBurstPayloadsMatch(capturedPayload, livePayload []byte) bool {
	return capturedSelectedAccount06PayloadsMatch(capturedPayload, livePayload)
}

func capturedSelectedAccount06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 17 || len(livePayload) < 17 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x06 || capturedSelectedAccountRequestKind(livePayload) != 0x06 {
		return false
	}
	if capturedSelectedAccount06BodyPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	return capturedSelectedAccountLarge06PayloadsMatch(capturedPayload, livePayload)
}

func capturedSelectedAccount06BodyPayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 17 || len(livePayload) < 17 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x06 || capturedSelectedAccountRequestKind(livePayload) != 0x06 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != capturedBodyLen {
		return false
	}
	capturedBodyEnd := 17 + capturedBodyLen
	liveBodyEnd := 17 + liveBodyLen
	if capturedBodyEnd > len(capturedPayload) || liveBodyEnd > len(livePayload) {
		return false
	}
	if len(capturedPayload)-capturedBodyEnd != len(livePayload)-liveBodyEnd {
		return false
	}
	return bytes.Equal(capturedPayload[17:capturedBodyEnd], livePayload[17:liveBodyEnd])
}

func capturedSelectedAccountLarge06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 17 || len(livePayload) < 17 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x06 || capturedSelectedAccountRequestKind(livePayload) != 0x06 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:13], livePayload[8:13]) {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok || capturedBodyLen < 900 || capturedBodyLen > 960 {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen < 900 || liveBodyLen > 960 {
		return false
	}
	capturedBodyEnd := 17 + capturedBodyLen
	liveBodyEnd := 17 + liveBodyLen
	if capturedBodyEnd+4 != len(capturedPayload) || liveBodyEnd+4 != len(livePayload) {
		return false
	}
	if !selectedAccountLarge06TrailerCompatible(capturedPayload[capturedBodyEnd:], livePayload[liveBodyEnd:]) {
		return false
	}
	const prefixLen = 128
	if capturedBodyLen < prefixLen || liveBodyLen < prefixLen {
		return false
	}
	return bytes.Equal(capturedPayload[17:17+prefixLen], livePayload[17:17+prefixLen])
}

func selectedAccountLarge06TrailerCompatible(capturedTrailer, liveTrailer []byte) bool {
	if len(capturedTrailer) != 4 || len(liveTrailer) != 4 {
		return false
	}
	capturedValue := binary.BigEndian.Uint32(capturedTrailer)
	liveValue := binary.BigEndian.Uint32(liveTrailer)
	switch capturedValue {
	case 0x08, 0x10, 0x20:
	default:
		return false
	}
	switch liveValue {
	case 0x08, 0x10, 0x20:
		return true
	default:
		return false
	}
}

func selectedAccountPost2FPollContinuationKind(kind byte) bool {
	switch kind {
	case 0x06, 0x0e, 0x12, 0x15, 0x19, 0x20, 0x25, 0x2d:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) selectedAccountPost2FPollCanUse(requestKind, capturedKind byte) bool {
	return s.selectedAccountAllowPost2FPoll &&
		s.selectedAccountPromoted2F &&
		(requestKind == 0x0f || requestKind == 0x25) &&
		selectedAccountPost2FPollContinuationKind(capturedKind)
}

func (s *captureReplaySession) selectedAccountPost2FPollCanUseTerminal(requestKind byte) bool {
	return s.selectedAccountAllowPost2FPoll &&
		s.selectedAccountPromoted2F &&
		(requestKind == 0x0f || requestKind == 0x25)
}

func selectedAccountPost25PollContinuationKind(kind byte) bool {
	switch kind {
	case 0x06, 0x12, 0x15, 0x24, 0x30:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) selectedAccountPost25PollContinuationKind(kind byte) bool {
	if s.selectedAccountPost25PollFullContinuation {
		return selectedAccountPost25PollFullContinuationKind(kind)
	}
	if s.selectedAccountPost25PollStatusOnly && s.selectedAccountRespondedLarge15 {
		return selectedAccountPostLargeStatusPollContinuationKind(kind)
	}
	if !selectedAccountPost25PollContinuationKind(kind) {
		return false
	}
	if s.selectedAccountPost25PollExactOnly {
		return false
	}
	if s.selectedAccountPost25PollStatusOnly {
		return selectedAccountPost25PollStatusContinuationKind(kind)
	}
	return true
}

func (s *captureReplaySession) selectedAccountPost25PollCanUseForLivePoll(kind byte) bool {
	if !s.selectedAccountPost25PollFullContinuation {
		return s.selectedAccountPost25PollContinuationKind(kind)
	}
	switch kind {
	case 0x0f, 0x11, 0x15, 0x24, 0x30:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) selectedAccountPollCanCrossNoResponseTerminal(requestKind byte, noResponse bool) bool {
	return requestKind == 0x0f &&
		noResponse &&
		s.selectedAccountAllowPost25Poll &&
		s.selectedAccountPromoted25 &&
		s.selectedAccountPost25PollFullContinuation
}

func (s *captureReplaySession) selectedAccountPost25PollScanKind(kind byte) bool {
	if s.selectedAccountPost25PollFullContinuation {
		return kind == 0x0e || s.selectedAccountPost25PollCanUseForLivePoll(kind)
	}
	if s.selectedAccountPost25PollExactOnly {
		return false
	}
	if s.selectedAccountPost25PollContinuationKind(kind) {
		return true
	}
	return kind == 0x11
}

func selectedAccountPost25PollStatusContinuationKind(kind byte) bool {
	switch kind {
	case 0x15, 0x24, 0x30:
		return true
	default:
		return false
	}
}

func selectedAccountPostLargeStatusPollContinuationKind(kind byte) bool {
	switch kind {
	case 0x0e, 0x19, 0x2f:
		return true
	default:
		return selectedAccountPost25PollFullContinuationKind(kind)
	}
}

func selectedAccountPost25PollStatusOnlyCanUse15Burst(frames []capturedBAPFrame) bool {
	if len(frames) == 0 {
		return true
	}
	for _, frame := range frames {
		if frame.direction != "server_to_client" || !frame.isEncrypted() || frame.id != 0x09 {
			return false
		}
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if !ok || len(body) > 256 {
			return false
		}
	}
	return true
}

func selectedAccountSmall05ResponseFrames(frames []capturedBAPFrame) bool {
	if len(frames) == 0 {
		return false
	}
	for _, frame := range frames {
		if frame.direction != "server_to_client" || !frame.isEncrypted() || frame.id != 0x09 {
			return false
		}
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if !ok || len(body) > 256 {
			return false
		}
	}
	return true
}

func selectedAccountLarge05ResponseFrames(frames []capturedBAPFrame) bool {
	for _, frame := range frames {
		if frame.direction != "server_to_client" || !frame.isEncrypted() || frame.id != 0x09 {
			continue
		}
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if ok && len(body) > 256 {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) selectedAccountPost25PollShouldPromoteDeferredShort15(eventIndex int) bool {
	threshold := s.selectedAccountReleaseNonStatus15AfterPolls
	if threshold <= 0 {
		return false
	}
	return s.selectedAccountPost25PollRecordDeferredShort15(eventIndex) >= threshold
}

func (s *captureReplaySession) selectedAccountPost25PollRecordDeferredShort15(eventIndex int) int {
	if s.selectedAccountDeferredShort15EventIndex != eventIndex {
		s.selectedAccountDeferredShort15EventIndex = eventIndex
		s.selectedAccountDeferredShort15PollCount = 0
	}
	s.selectedAccountDeferredShort15PollCount++
	return s.selectedAccountDeferredShort15PollCount
}

func (s *captureReplaySession) selectedAccountPost25PollShouldReleaseDeferredTerminal15(eventIndex int) bool {
	threshold := s.selectedAccountReleaseTerminal15AfterPolls
	if threshold <= 0 {
		return false
	}
	return s.selectedAccountDeferredTerminal15EventIndex == eventIndex &&
		s.selectedAccountDeferredTerminal15PollCount >= threshold
}

func (s *captureReplaySession) selectedAccountPost25PollRecordDeferredTerminal15(eventIndex int) int {
	if s.selectedAccountDeferredTerminal15EventIndex != eventIndex {
		s.selectedAccountDeferredTerminal15EventIndex = eventIndex
		s.selectedAccountDeferredTerminal15PollCount = 0
	}
	s.selectedAccountDeferredTerminal15PollCount++
	return s.selectedAccountDeferredTerminal15PollCount
}

func (s *captureReplaySession) selectedAccountPost25PollShouldReleaseDeferred24(eventIndex int) bool {
	threshold := s.selectedAccountReleaseResponding24AfterPolls
	if threshold <= 0 {
		return false
	}
	if s.selectedAccountDeferred24EventIndex != eventIndex {
		s.selectedAccountDeferred24EventIndex = eventIndex
		s.selectedAccountDeferred24PollCount = 0
	}
	s.selectedAccountDeferred24PollCount++
	return s.selectedAccountDeferred24PollCount >= threshold
}

func (s *captureReplaySession) selectedAccountPost25PollShouldReleaseDeferred25(eventIndex int) bool {
	threshold := s.selectedAccountReleaseResponding25AfterPolls
	if threshold <= 0 {
		return false
	}
	if s.selectedAccountDeferred25EventIndex != eventIndex {
		s.selectedAccountDeferred25EventIndex = eventIndex
		s.selectedAccountDeferred25PollCount = 0
	}
	s.selectedAccountDeferred25PollCount++
	return s.selectedAccountDeferred25PollCount >= threshold
}

func (s *captureReplaySession) selectedAccountPost25PollShouldReleaseDeferredNoResponse24(eventIndex int) bool {
	threshold := s.selectedAccountReleaseNoResponse24AfterPolls
	if threshold <= 0 {
		return false
	}
	if s.selectedAccountDeferredNoResponse24EventIndex != eventIndex {
		s.selectedAccountDeferredNoResponse24EventIndex = eventIndex
		s.selectedAccountDeferredNoResponse24PollCount = 0
	}
	s.selectedAccountDeferredNoResponse24PollCount++
	return s.selectedAccountDeferredNoResponse24PollCount >= threshold
}

func (s *captureReplaySession) selectedAccountPost25PollShouldReleaseDeferred06(eventIndex int) bool {
	threshold := s.selectedAccountReleaseNonStatus06AfterPolls
	if threshold <= 0 {
		return false
	}
	if s.selectedAccountDeferred06EventIndex != eventIndex {
		s.selectedAccountDeferred06EventIndex = eventIndex
		s.selectedAccountDeferred06PollCount = 0
	}
	s.selectedAccountDeferred06PollCount++
	return s.selectedAccountDeferred06PollCount >= threshold
}

func selectedAccountPost25PollFullContinuationKind(kind byte) bool {
	switch kind {
	case 0x06, 0x11, 0x12, 0x13, 0x15, 0x1a, 0x20, 0x24, 0x25, 0x2c, 0x30:
		return true
	default:
		return false
	}
}

func selectedAccountPost25PollPreservedResponseKind(kind byte) bool {
	switch kind {
	case 0x1a, 0x20, 0x25:
		return true
	default:
		return false
	}
}

func selectedAccountCapturedShort15ResponseRequiresLive15(payload []byte, hasResponseBurst bool) bool {
	if !hasResponseBurst || capturedSelectedAccountRequestKind(payload) != 0x15 {
		return false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	return ok && bodyLen <= 2
}

func selectedAccountPost25PollTerminal15Branch(payload []byte, frames []capturedBAPFrame) bool {
	if capturedSelectedAccountRequestKind(payload) != 0x15 {
		return false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || bodyLen > 3 || len(frames) != 3 {
		return false
	}
	wantKinds := []uint32{0x0b, 0x01, 0x02}
	for i, frame := range frames {
		if frame.direction != "server_to_client" || !frame.isEncrypted() || frame.id != 0x09 {
			return false
		}
		kind, ok := capturedSelectedAccountResponseKind(frame.payload)
		if !ok || kind != wantKinds[i] {
			return false
		}
	}
	return true
}

func (s *captureReplaySession) selectedAccountPost25PollTerminal15BranchAt(clientIndex int, payload []byte, frames []capturedBAPFrame) bool {
	if !selectedAccountPost25PollTerminal15Branch(payload, frames) || s.conn == nil || clientIndex <= 0 || clientIndex > len(s.conn.events) {
		return false
	}
	for i := clientIndex - 1; i >= 0; i-- {
		frame := s.conn.events[i]
		if frame.direction == "server_to_client" {
			if frame.isEncrypted() && frame.id == 0x09 {
				return false
			}
			continue
		}
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			return false
		}
		return capturedSelectedAccountRequestKind(frame.payload) == 0x0e
	}
	return false
}

func (s *captureReplaySession) selectedAccountPost25PollShouldPreserveNonStatus15Branch(nextIndex int, frames []capturedBAPFrame) bool {
	if len(frames) > 1 {
		return true
	}
	if s.conn == nil || nextIndex < 0 || nextIndex >= len(s.conn.events) {
		return false
	}
	next := s.conn.events[nextIndex]
	if next.direction != "client_to_server" || next.id != 0x08 || capturedSelectedAccountRequestKind(next.payload) != 0x24 {
		return false
	}
	serverFrames, _ := capturedImmediateServerFrames(s.conn, nextIndex+1)
	return len(serverFrames) > 0
}

func (s *captureReplaySession) futureSelectedAccount25Frames(_ uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x25 {
		return nil, false
	}
	lastClientKind := byte(0)
	sawSkippableBurst := false
	sawUnskippableBurst := false
	var terminalPrefix []capturedBAPFrame
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		switch frame.direction {
		case "client_to_server":
			if frame.id != 0x08 {
				return nil, false
			}
			kind := capturedSelectedAccountRequestKind(frame.payload)
			if kind == 0x0e {
				return nil, false
			}
			lastClientKind = kind
			if !capturedSelectedAccountPayloadsMatch(frame.payload, payload) {
				continue
			}
			if !sawSkippableBurst || sawUnskippableBurst {
				return nil, false
			}
			serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
			if selectedAccountTerminalModeUsesContinuity(s.selectedAccountTerminalMode) {
				serverFrames = append(append([]capturedBAPFrame(nil), terminalPrefix...), serverFrames...)
			} else {
				s.queueSelectedAccountTerminalPrefix(terminalPrefix)
			}
			return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
		case "server_to_client":
			if frame.isEncrypted() && frame.id != 0x09 {
				return nil, false
			}
			if frame.isEncrypted() && frame.id == 0x09 {
				if selectedAccount25SkipsBurstKind(lastClientKind) {
					sawSkippableBurst = true
					terminalPrefix = append(terminalPrefix, frame)
				} else if lastClientKind != 0 {
					sawUnskippableBurst = true
				}
			}
		}
	}
	return nil, false
}

func (s *captureReplaySession) futureSelectedAccountPostProbe25Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		!s.selectedAccountPromotePostProbe25 ||
		!s.selectedAccountSawNoPeerProbe ||
		s.selectedAccountPromotedPostProbe25 ||
		s.selectedAccountTerminalSeen ||
		capturedSelectedAccountRequestKind(payload) != 0x25 {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if kind == 0x0e {
			return nil, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if kind != 0x25 {
			if len(serverFrames) != 0 {
				return nil, false
			}
			i = endIndex
			continue
		}
		if len(serverFrames) == 0 {
			i = endIndex
			continue
		}
		if !capturedSelectedAccount25PostProbePayloadsMatch(frame.payload, payload) {
			return nil, false
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.selectedAccountPromoted25 = true
		s.selectedAccountPromotedPostProbe25 = true
		if continuation := s.selectedAccount25CrossContinuationFrames(endIndex); len(continuation) > 0 {
			serverFrames = append(serverFrames, continuation...)
		}
		slog.Info("bap capture replay selected-account promoted post-probe 0x25 burst",
			"captured_event_index", i,
			"event_index", s.eventIndex,
			"frame_count", len(serverFrames),
		)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func (s *captureReplaySession) futureSelectedAccountPostProbe15Frames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil ||
		!s.selectedAccountPromotePostProbe15 ||
		!s.selectedAccountPromotedPostProbe25 ||
		s.selectedAccountTerminalSeen ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	var skippedKinds []byte
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if kind == 0x0e {
			return nil, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if kind != 0x15 {
			if len(serverFrames) != 0 {
				return nil, false
			}
			switch kind {
			case 0x13, 0x24:
				skippedKinds = append(skippedKinds, kind)
				i = endIndex
				continue
			default:
				return nil, false
			}
		}
		if len(serverFrames) == 0 {
			skippedKinds = append(skippedKinds, kind)
			i = endIndex
			continue
		}
		if !capturedSelectedAccount15PostProbePayloadsMatch(frame.payload, payload) {
			return nil, false
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		forceSkipped24 := s.selectedAccountDeferredShort15EventIndex == i+1 ||
			(s.selectedAccountPost25PollFullContinuation &&
				selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
				s.selectedAccountPost25PollShouldPreserveNonStatus15Branch(endIndex, serverFrames))
		if s.selectedAccountPromotePost15Skipped24Response || forceSkipped24 {
			serverFrames, endIndex = s.appendSelectedAccountPost15Skipped24Response(serverFrames, endIndex, forceSkipped24)
			if forceSkipped24 {
				s.selectedAccountDeferredShort15EventIndex = -1
				s.selectedAccountDeferredShort15PollCount = 0
			}
		}
		s.noteSelectedAccount15Response(serverFrames)
		slog.Info("bap capture replay selected-account promoted post-probe 0x15 burst",
			"captured_event_index", i,
			"event_index", s.eventIndex,
			"skipped_kinds", fmtSelectedAccountKinds(skippedKinds),
			"frame_count", len(serverFrames),
		)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func selectedAccount25SkipsBurstKind(kind byte) bool {
	return kind == 0x12
}

func (s *captureReplaySession) collapsedTerminalSelectedAccountFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}

	sawCollapsedClient := false
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		switch {
		case frame.direction == "client_to_server":
			if frame.id != 0x08 || !capturedSelectedAccountTerminalCollapseKind(capturedSelectedAccountRequestKind(frame.payload)) {
				return nil, false
			}
			sawCollapsedClient = true
			i++
		case frame.direction == "server_to_client" && frame.isEncrypted() && frame.id == 0x09:
			if !sawCollapsedClient {
				return nil, false
			}
			start := i
			for i < len(s.conn.events) {
				next := s.conn.events[i]
				if next.direction != "server_to_client" || !next.isEncrypted() || next.id != 0x09 {
					break
				}
				i++
			}
			if !capturedSelectedAccountTerminalBurst(s.conn.events[start:i]) {
				return nil, false
			}
			s.eventIndex = i
			frames := s.prependPendingSelectedAccountTerminalFrames(s.conn.events[start:i])
			return s.renumberSelectedAccountFrames(s.rewriteCapturedServerFrames(frames)), true
		default:
			return nil, false
		}
	}
	return nil, false
}

func capturedSelectedAccountTerminalBurst(frames []capturedBAPFrame) bool {
	hasStatus := false
	hasCompletion := false
	for _, frame := range frames {
		if frame.id != 0x09 {
			continue
		}
		kind, ok := capturedSelectedAccountResponseKind(frame.payload)
		if !ok {
			continue
		}
		switch kind {
		case 0x05:
			hasStatus = true
		case 0x0b, 0x17:
			hasCompletion = true
		}
	}
	return hasStatus && hasCompletion
}

func (s *captureReplaySession) futureTerminalSelectedAccountFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		if !capturedSelectedAccountTerminalPayloadsMatch(frame.payload, payload) {
			continue
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			return nil, false
		}
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		serverFrames = s.prependPendingSelectedAccountTerminalFrames(serverFrames)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

func (s *captureReplaySession) terminalSelectedAccountPrototypeFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}
	if frames, endIndex, ok := s.terminalSelectedAccountPrototypeFramesFrom(payload, s.eventIndex); ok {
		if endIndex > s.eventIndex {
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
		}
		return frames, true
	}
	if frames, _, ok := s.terminalSelectedAccountPrototypeFramesFrom(payload, 0); ok {
		return frames, true
	}
	return nil, false
}

func (s *captureReplaySession) terminalSelectedAccountPrototypeFramesFrom(payload []byte, start int) ([]capturedBAPFrame, int, bool) {
	if start < 0 {
		start = 0
	}
	if start > len(s.conn.events) {
		start = len(s.conn.events)
	}
	for i := start; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			continue
		}
		if !capturedSelectedAccountTerminalPayloadsMatch(frame.payload, payload) {
			continue
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			continue
		}
		serverFrames = s.prependPendingSelectedAccountTerminalFrames(serverFrames)
		return s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, frame.payload, payload), endIndex, true
	}
	return nil, start, false
}

func (s *captureReplaySession) terminalSelectedAccountKindPrototypeFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if !selectedAccountTerminalModeUsesKindPrototype(s.selectedAccountTerminalMode) || s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return nil, false
	}
	if frames, endIndex, ok := s.terminalSelectedAccountKindPrototypeFramesFrom(payload, s.eventIndex); ok {
		if endIndex > s.eventIndex {
			s.eventIndex = endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
		}
		return frames, true
	}
	if frames, _, ok := s.terminalSelectedAccountKindPrototypeFramesFrom(payload, 0); ok {
		return frames, true
	}
	return nil, false
}

func (s *captureReplaySession) terminalSelectedAccountKindPrototypeFramesFrom(payload []byte, start int) ([]capturedBAPFrame, int, bool) {
	if start < 0 {
		start = 0
	}
	if start > len(s.conn.events) {
		start = len(s.conn.events)
	}
	for i := start; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x0e {
			continue
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			continue
		}
		serverFrames = s.prependPendingSelectedAccountTerminalFrames(serverFrames)
		return s.rewriteCapturedServerFramesForSelectedAccountPrototype(serverFrames, frame.payload, payload), endIndex, true
	}
	return nil, start, false
}

func (s *captureReplaySession) rewriteCapturedServerFramesForSelectedAccountPrototype(frames []capturedBAPFrame, capturedPayload, livePayload []byte) []capturedBAPFrame {
	out := make([]capturedBAPFrame, 0, len(frames))
	for _, frame := range frames {
		if rewritten, ok := s.rewriteCapturedServerFrame(frame); ok {
			rewritten = annotateSelectedAccountReplayFrame(rewritten, 0x08, capturedPayload, livePayload)
			out = append(out, rewritten)
		}
	}
	return s.renumberSelectedAccountFrames(out)
}

func (s *captureReplaySession) queueSelectedAccountTerminalPrefix(frames []capturedBAPFrame) {
	if len(frames) == 0 {
		return
	}
	s.pendingSelectedAccountTerminal = append(s.pendingSelectedAccountTerminal, frames...)
}

func (s *captureReplaySession) prependPendingSelectedAccountTerminalFrames(frames []capturedBAPFrame) []capturedBAPFrame {
	if len(s.pendingSelectedAccountTerminal) == 0 {
		return frames
	}
	out := make([]capturedBAPFrame, 0, len(s.pendingSelectedAccountTerminal)+len(frames))
	out = append(out, s.pendingSelectedAccountTerminal...)
	out = append(out, frames...)
	s.pendingSelectedAccountTerminal = nil
	return out
}

func capturedSelectedAccountTerminalCollapseKind(kind byte) bool {
	switch kind {
	case 0x13, 0x15, 0x24, 0x25:
		return true
	default:
		return false
	}
}

func capturedSelectedAccountFallbackAllowed(payload []byte) bool {
	switch capturedSelectedAccountRequestKind(payload) {
	case 0x06, 0x0c, 0x0d, 0x11, 0x12, 0x15, 0x25, 0x2f, 0x30:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) selectedAccountFallbackAllowed(payload []byte) bool {
	switch capturedSelectedAccountRequestKind(payload) {
	case 0x0f:
		if !s.selectedAccountPollCanDrainCapturedContinuation() {
			break
		}
		if s.selectedAccountPollFallbackAllowedAtEventIndex() {
			return true
		}
		return s.selectedAccountAllowPost2FPoll &&
			s.selectedAccountPromoted2F &&
			selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode)
	case 0x25:
		if s.selectedAccount25FallbackBlockedAtEventIndex() {
			return false
		}
	}
	return capturedSelectedAccountFallbackAllowed(payload)
}

func (s *captureReplaySession) selectedAccountPollCanDrainCapturedContinuation() bool {
	return s.selectedAccountPromoted2F || s.selectedAccountPromoted25
}

func (s *captureReplaySession) selectedAccountPollFallbackAllowedAtEventIndex() bool {
	if s.conn == nil {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if kind == 0x0f {
			return true
		}
		if kind == 0x30 {
			serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
			if len(serverFrames) == 0 {
				return true
			}
			return s.selectedAccountAllow0FAs30 && !s.selectedAccountPost25PollExactOnly
		}
		if kind == 0x2f && len(s.pendingSelectedAccount2F) != 0 {
			return true
		}
		if s.selectedAccountAllowPost25Poll &&
			s.selectedAccountPromoted25 &&
			s.selectedAccountPost25PollScanKind(kind) {
			return true
		}
		if s.selectedAccountPost25PollBurstActive(0x0f) && s.selectedAccountPost25PollBurstContinuationKind(kind) {
			return true
		}
		if kind == 0x25 {
			serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
			return len(serverFrames) == 0 &&
				s.selectedAccountPost25PollCanConsumeNoResponse25BeforePending24(endIndex)
		}
		return s.selectedAccountAllowPost2FPoll &&
			s.selectedAccountPromoted2F &&
			selectedAccountPost2FPollContinuationKind(kind)
	}
	return true
}

func (s *captureReplaySession) selectedAccountPost25PollCanConsumeNoResponse25BeforePending24(endIndex int) bool {
	return s.selectedAccountAllowPost25Poll &&
		s.selectedAccountPromoted25 &&
		s.selectedAccountPost25PollStatusOnly &&
		!s.selectedAccountPost25PollFullContinuation &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
		s.selectedAccount25CanStepAcrossPending24(endIndex)
}

func (s *captureReplaySession) selectedAccountPost25PollShouldPreservePending24ForLive25(endIndex int) bool {
	return s.selectedAccountAllowPost25Poll &&
		s.selectedAccountPromoted25 &&
		s.selectedAccountPost25PollStatusOnly &&
		!s.selectedAccountPost25PollFullContinuation &&
		selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) &&
		s.selectedAccount25CanStepAcrossPending24(endIndex)
}

func (s *captureReplaySession) selectedAccount25FallbackBlockedAtEventIndex() bool {
	if s.conn == nil {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return false
		}
		if capturedSelectedAccountRequestKind(frame.payload) != 0x24 {
			return false
		}
		serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		if s.selectedAccountPromoted25 && selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) && len(serverFrames) == 0 && s.selectedAccount25CanStepAcrossPending24(i+1) {
			return false
		}
		return !s.selectedAccountPromoted25 || len(serverFrames) == 0
	}
	return false
}

func (s *captureReplaySession) selectedAccount25CanStepAcrossPending24AtEventIndex() bool {
	if s.conn == nil || !s.selectedAccountPromoted25 || !selectedAccountTerminalModeUsesPreTerminalPollStatus(s.selectedAccountTerminalMode) {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x24 {
			return false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		return len(serverFrames) == 0 && s.selectedAccount25CanStepAcrossPending24(endIndex)
	}
	return false
}

func (s *captureReplaySession) selectedAccount25CanStepAcrossPending24(start int) bool {
	if s.conn == nil {
		return false
	}
	for i := start; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			i++
			continue
		}
		if frame.id != 0x08 {
			return false
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, i+1)
		if len(serverFrames) == 0 {
			if kind == 0x13 || kind == 0x24 {
				i = endIndex
				continue
			}
			return false
		}
		return kind == 0x15 || kind == 0x24
	}
	return false
}

func (s *captureReplaySession) renumberSelectedAccountFrames(frames []capturedBAPFrame) []capturedBAPFrame {
	if len(frames) == 0 {
		return frames
	}
	out := make([]capturedBAPFrame, len(frames))
	copy(out, frames)
	next := s.nextSelectedAccountContext
	if s.lastSelectedAccountFrame == nil {
		for _, frame := range out {
			if frame.id == 0x09 {
				next = frame.context
				break
			}
		}
	}
	for i := range out {
		if out[i].id != 0x09 {
			continue
		}
		out[i].context = next
		next++
	}
	return out
}

func (s *captureReplaySession) rememberReusableResponsesFromFrames(frames []capturedBAPFrame) {
	s.notePatrolPrimaryContinuationFrames(frames)
	s.rememberGenerated02BEStatusFromFrames(frames)
	s.rememberTwoBStatusFromFrames(frames)
	s.rememberSelectedAccountFrameFromFrames(frames)
}

func (s *captureReplaySession) rememberNonSelectedReusableResponsesFromFrames(frames []capturedBAPFrame) {
	s.rememberGenerated02BEStatusFromFrames(frames)
	s.rememberTwoBStatusFromFrames(frames)
}

func (s *captureReplaySession) rememberSelectedAccountFrameFromFrames(frames []capturedBAPFrame) {
	for i := len(frames) - 1; i >= 0; i-- {
		frame := frames[i]
		if frame.id != 0x09 {
			continue
		}
		frame.payload = append([]byte(nil), frame.payload...)
		frame.resource = nil
		s.lastSelectedAccountFrame = &frame
		if frame.context >= s.nextSelectedAccountContext {
			s.nextSelectedAccountContext = frame.context + 1
		}
		return
	}
}

func (s *captureReplaySession) repeatedSelectedAccountFrame() ([]capturedBAPFrame, bool) {
	if s.lastSelectedAccountFrame == nil {
		return nil, false
	}
	frame := *s.lastSelectedAccountFrame
	frame.context = s.nextSelectedAccountContext
	frame.payload = append([]byte(nil), frame.payload...)
	frame.resource = nil
	s.nextSelectedAccountContext++
	return []capturedBAPFrame{frame}, true
}

func (s *captureReplaySession) rememberGenerated02BEStatusFromFrames(frames []capturedBAPFrame) {
	for i := len(frames) - 1; i >= 0; i-- {
		if capturedGeneratedStatusToken(frames[i]) != 0x02be {
			continue
		}
		frame := frames[i]
		frame.payload = append([]byte(nil), frame.payload...)
		frame.resource = nil
		s.last02BEStatus = &frame
		s.liveLaunchSubtypeSince02BE = false
		return
	}
}

func capturedGeneratedStatusToken(frame capturedBAPFrame) uint16 {
	if frame.id != 0x0b || len(frame.payload) < 4 {
		return 0
	}
	if binary.BigEndian.Uint16(frame.payload[:2]) != 0x00c8 {
		return 0
	}
	return binary.BigEndian.Uint16(frame.payload[2:4])
}

func (s *captureReplaySession) rememberTwoBStatusFromFrames(frames []capturedBAPFrame) {
	for i := len(frames) - 1; i >= 0; i-- {
		frame := frames[i]
		subtype := capturedTwoBStatusSubtype(frame.payload)
		if frame.id != 0x2b || subtype == 0 {
			continue
		}
		frame.payload = append([]byte(nil), frame.payload...)
		frame.resource = nil
		if s.lastTwoBStatusBySubtype == nil {
			s.lastTwoBStatusBySubtype = make(map[byte]capturedBAPFrame)
		}
		s.lastTwoBStatusBySubtype[subtype] = frame
	}
}

func (s *captureReplaySession) repeatedTwoBStatus(context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	subtype := capturedTwoARequestSubtype(payload)
	if subtype == 0 || len(s.lastTwoBStatusBySubtype) == 0 {
		return nil, false
	}
	frame, ok := s.lastTwoBStatusBySubtype[subtype]
	if !ok {
		return nil, false
	}
	frame.context = context
	frame.payload = append([]byte(nil), frame.payload...)
	frame.resource = nil
	if token, ok := protoRawVarintField(payload, 0, 0x18); ok {
		frame = rewriteCapturedTwoBToken(frame, token)
	}
	frames := []capturedBAPFrame{frame}
	if tail := s.takeDeferredEndpointLaunchTailFrames(0x2a, payload); len(tail) > 0 {
		frames = append(frames, tail...)
	} else if tail := s.futureLaunchPromotionFrames(0x2a, payload); len(tail) > 0 {
		frames = append(frames, tail...)
	}
	s.markPromotedServerFrames(frames)
	return frames, true
}

func (s *captureReplaySession) syntheticTwoBStatus(context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	subtype := capturedTwoARequestSubtype(payload)
	if subtype != 0x03 {
		return nil, false
	}
	token, ok := protoRawVarintField(payload, 0, 0x18)
	if !ok || len(token) == 0 {
		return nil, false
	}
	body := make([]byte, 0, 6+len(token))
	body = append(body, 0x00, 0xc8, 0x08, subtype, 0x10)
	body = append(body, token...)
	body = append(body, 0x2a, 0x00)
	frames := []capturedBAPFrame{{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x2b,
		context:   context,
		payload:   body,
	}}
	if tail := s.takeDeferredEndpointLaunchTailFrames(0x2a, payload); len(tail) > 0 {
		frames = append(frames, tail...)
	} else if tail := s.futureLaunchPromotionFrames(0x2a, payload); len(tail) > 0 {
		frames = append(frames, tail...)
	}
	s.markPromotedServerFrames(frames)
	return frames, true
}

func (s *captureReplaySession) repeatedGenerated02BEStatus(context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if capturedZeroAToken(payload) != 0x02be || s.last02BEStatus == nil {
		return nil, false
	}
	if s.generated02BEPollShouldDefer(payload) {
		return nil, false
	}
	frame := generatedZeroAStatusFrame(context, 0x02be, s.last02BEStatus.payload)
	frames := []capturedBAPFrame{frame}
	if tail := s.takeDeferredEndpointLaunchTailFrames(0x0a, payload); len(tail) > 0 {
		frames = append(append([]capturedBAPFrame(nil), tail...), frames...)
	}
	s.markPromotedServerFrames(frames)
	return frames, true
}

func (s *captureReplaySession) noteLiveLaunchSubtype(clientID uint16, payload []byte) {
	if clientID != 0x2a {
		return
	}
	switch capturedTwoARequestSubtype(payload) {
	case 0x01, 0x02, 0x04:
		s.liveLaunchSubtypeSince02BE = true
	}
}

func generatedZeroAStatusFrame(context uint32, token uint16, template []byte) capturedBAPFrame {
	payload := generatedZeroAStatusPayload(token, template)
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x0b,
		context:   context,
		payload:   payload,
	}
}

func generatedZeroAStatusPayload(token uint16, template []byte) []byte {
	if len(template) == 9 && binary.BigEndian.Uint16(template[:2]) == 0x00c8 && template[4] == 0x18 {
		payload := make([]byte, 9)
		binary.BigEndian.PutUint16(payload[:2], 0x00c8)
		binary.BigEndian.PutUint16(payload[2:4], token)
		payload[4] = 0x18
		copy(payload[5:], template[5:])
		return payload
	}
	payload := append([]byte(nil), template...)
	if len(payload) >= 4 && binary.BigEndian.Uint16(payload[:2]) == 0x00c8 {
		binary.BigEndian.PutUint16(payload[2:4], token)
	}
	return payload
}

func (s *captureReplaySession) repeatedGenerated02BEStatusBeforeSkippedAck(context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if s.last02BEStatus == nil || !s.generated02BEPollBeforeCapturedSkippedAck(payload) {
		return nil, false
	}

	return s.repeatedGenerated02BEStatus(context, payload)
}

func (s *captureReplaySession) generated02BEPollShouldDefer(payload []byte) bool {
	if s.postActivityEndpointReached() {
		return false
	}
	if s.generated02BEPollBeforeLiveLaunchSubtype(payload) {
		return false
	}
	return s.generated02BEPollBeforeCapturedSkippedAck(payload) ||
		s.generated02BEPollBeforeCapturedIdentityLookup(payload)
}

func (s *captureReplaySession) generated02BEPollBeforeLiveLaunchSubtype(payload []byte) bool {
	return capturedZeroAToken(payload) == 0x02be &&
		!s.liveLaunchSubtypeSince02BE &&
		s.futureCapturedLaunchCompletion02BEMatchIndex(payload) >= 0
}

func (s *captureReplaySession) postActivityEndpointReached() bool {
	return s.activityEndpointEnd > 0 && s.eventIndex >= s.activityEndpointEnd
}

func (s *captureReplaySession) generated02BEPollBeforeCapturedIdentityLookup(payload []byte) bool {
	if capturedZeroAToken(payload) != 0x02be || s.conn == nil {
		return false
	}

	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		switch frame.id {
		case 0xfa:
			continue
		case 0x17:
			return true
		default:
			return false
		}
	}
	return false
}

func (s *captureReplaySession) generated02BEPollBeforeCapturedSkippedAck(payload []byte) bool {
	if capturedZeroAToken(payload) != 0x02be || s.conn == nil {
		return false
	}

	sawAck := false
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		switch frame.id {
		case 0x0c:
			sawAck = true
			continue
		case 0xfa:
			continue
		case 0x0a:
			return sawAck && capturedZeroAPayloadsMatch(frame.payload, payload)
		default:
			return false
		}
	}
	return false
}

func (s *captureReplaySession) framesForClientTimeline(clientID uint16, context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil {
		return nil, false
	}
	startIndex := s.eventIndex
	matchIndex := s.currentPatrolMembershipEvent24SequenceAdvanceMatchIndex(clientID, payload)
	if matchIndex < 0 {
		var ok bool
		matchIndex, ok = s.indexedTimelineMatchIndex(clientID, context, payload)
		if !ok {
			matchIndex = s.linearTimelineMatchIndex(clientID, context, payload)
		}
	}
	if matchIndex < 0 && clientID == 0xab {
		matchIndex = s.statusReportMatchIndex(context, payload)
	}
	if matchIndex < 0 && clientID == 0x08 {
		matchIndex = s.currentTerminalSelectedAccountMatchIndex(payload)
	}
	if matchIndex < 0 && clientID == 0x0a {
		matchIndex = s.earlyLaunchCompletion02BEMatchIndex(payload)
	}
	if matchIndex >= 0 && clientID == 0x10 && s.preferNoPeerApplicationChallenge {
		if preferredIndex := s.preferredActivityEndpointMatchIndex(matchIndex, payload); preferredIndex >= 0 {
			matchIndex = preferredIndex
		}
	}
	if matchIndex < 0 {
		if s.generated02BEPollShouldDefer(payload) {
			return nil, true
		}
		return nil, false
	}

	skippedClientFrames, skippedOnlyClientFrames := s.skippedTimelineClientFrameCluster(startIndex, matchIndex)
	var skippedServerFrames []capturedBAPFrame
	var skippedResponseExchanges []forcedCapturedExchange
	promoteSkippedServerFrames := s.clientPromotesSkippedServerFrames(clientID, payload) ||
		s.statusReportPromotesSkippedServerFrames(clientID) ||
		capturedTimelinePromotesSkippedAckServerFrames(s.conn, startIndex, matchIndex, clientID, payload)
	if s.suppressLaunchSkippedPromotion && capturedPromotesSkippedServerFrames(clientID, payload) {
		promoteSkippedServerFrames = false
	}
	if !skippedOnlyClientFrames {
		skippedServerFrames, skippedResponseExchanges = s.skippedTimelineResponsePlan(startIndex, matchIndex, promoteSkippedServerFrames)
	}
	if clientID == 0x10 && capturedAllZeroBytes(payload) && capturedEndpointExchangeIncludesApplicationChallenge(s.conn, matchIndex) {
		skippedResponseExchanges = removeStaleActivityEndpointExchanges(skippedResponseExchanges)
	}
	selectedAccountKind := capturedSelectedAccountRequestKind(payload)
	selectedAccountTerminal := clientID == 0x08 && selectedAccountKind == 0x0e
	if clientID == 0x08 && selectedAccountTerminalModeUsesContinuity(s.selectedAccountTerminalMode) && selectedAccountContinuityPromotesSkippedFrames(selectedAccountKind) {
		var selectedAccountContinuityFrames []capturedBAPFrame
		selectedAccountContinuityFrames, skippedResponseExchanges = extractSelectedAccountServerFrames(skippedResponseExchanges)
		if len(selectedAccountContinuityFrames) > 0 {
			skippedServerFrames = append(skippedServerFrames, selectedAccountContinuityFrames...)
		}
	}
	if selectedAccountTerminal {
		skippedResponseExchanges = removeSelectedAccountExchanges(skippedResponseExchanges)
	}
	matchedFrame := s.conn.events[matchIndex]
	s.noteCapturedClientContext(matchedFrame, context, payload)
	s.eventIndex = matchIndex + 1
	var serverFrames []capturedBAPFrame
	for s.eventIndex < len(s.conn.events) {
		frame := s.conn.events[s.eventIndex]
		if frame.direction == "client_to_server" {
			break
		}
		if frame.isEncrypted() {
			serverFrames = append(serverFrames, frame)
		}
		s.eventIndex++
	}
	if skippedOnlyClientFrames && len(skippedClientFrames) > 0 && len(serverFrames) > 0 {
		rewritten := s.framesForReorderedTimelineCluster(skippedClientFrames, matchedFrame, serverFrames, clientID, payload)
		if clientID == 0x08 {
			if promoted, ok := s.promotePatrolPrimaryStateAtBootstrap25(payload, rewritten); ok {
				rewritten = append(rewritten, promoted...)
			}
		}
		return rewritten, true
	}
	if s.endpointBypassesLaunchSubtype(clientID, payload) {
		s.dropPendingLaunchSubtypeExchanges()
	}
	if s.delayEndpointBehindPendingLaunchSubtype(clientID, serverFrames) {
		return nil, true
	}
	if delayIndex, ok := capturedTimelineDelaysEndpointBehindSkippedLaunchSubtype(clientID, skippedResponseExchanges); ok && !s.endpointBypassesLaunchSubtype(clientID, payload) {
		skippedResponseExchanges[delayIndex].serverFrames = append(skippedResponseExchanges[delayIndex].serverFrames, serverFrames...)
		if s.eventIndex > skippedResponseExchanges[delayIndex].endIndex {
			skippedResponseExchanges[delayIndex].endIndex = s.eventIndex
		}
		s.queueForcedResponseExchanges(skippedResponseExchanges)
		return nil, true
	}
	if immediateFrames, delayedExchanges, ok := s.splitEarlyGenerated02BEAroundSkippedAcks(clientID, payload, serverFrames, skippedServerFrames, skippedResponseExchanges); ok {
		serverFrames = immediateFrames
		skippedServerFrames = nil
		skippedResponseExchanges = delayedExchanges
	}
	s.queueForcedResponseExchanges(skippedResponseExchanges)
	if clientID == 0xab && s.syntheticNoPeerEndpointBypass && s.suppressLaunchSkippedPromotion {
		s.dropPendingLaunchSubtypeExchanges()
	}
	if s.endpointBypassesLaunchSubtype(clientID, payload) {
		s.dropPendingLaunchSubtypeExchanges()
	}
	if promoteSkippedServerFrames {
		skippedServerFrames = append(s.pastActivityPromotionFrames(matchIndex, skippedServerFrames), skippedServerFrames...)
		s.markPastActivityPromotionFrames(skippedServerFrames)
	}
	if len(skippedServerFrames) > 0 {
		serverFrames = append(append([]capturedBAPFrame(nil), skippedServerFrames...), serverFrames...)
	}
	serverFrames = s.dropDefaultNoPeerApplicationChallengeFrames(clientID, payload, serverFrames)
	serverFrames = s.deferZeroLiveNoPeerEndpointLaunchRecords(clientID, payload, matchedFrame, serverFrames)
	serverFrames = s.deferEndpointLaunchTailAfterCrossConnectionStart(clientID, payload, matchedFrame, serverFrames)
	serverFrames = s.deferNoPeerEndpointLaunchTailFrames(clientID, payload, serverFrames)
	serverFrames = s.suppressPreActivityLaunchCompletionFrames(clientID, matchIndex, serverFrames)
	if frames := s.takeDeferredEndpointLaunchTailFrames(clientID, payload); len(frames) > 0 {
		if clientID == 0x0a && capturedZeroAToken(payload) == 0x02be {
			serverFrames = append(append([]capturedBAPFrame(nil), frames...), serverFrames...)
		} else {
			serverFrames = append(serverFrames, frames...)
		}
	}
	if frames := s.futureLaunchPromotionFrames(clientID, payload); len(frames) > 0 {
		serverFrames = append(serverFrames, frames...)
	}
	if clientID == 0x10 && capturedAllZeroBytes(payload) && capturedEndpointExchangeIncludesApplicationChallenge(s.conn, matchIndex) {
		serverFrames = rewriteImmediateNoPeerApplicationChallengeContexts(serverFrames, context, matchedFrame)
	}
	if clientID == 0x08 && selectedAccountKind == 0x15 && len(serverFrames) > 0 {
		serverFrames, _ = s.appendSelectedAccountPost15Skipped24Response(serverFrames, s.eventIndex)
	}
	if s.delayPatrolActivityStatePhaseTo25(clientID, selectedAccountKind, matchedFrame.payload, serverFrames) {
		return nil, true
	}
	if selectedAccountTerminal {
		serverFrames = s.prependPendingSelectedAccountTerminalFrames(serverFrames)
	}
	if selectedAccountTerminal {
		s.dropPendingSelectedAccountExchanges()
	}
	if clientID == 0x08 && selectedAccountKind == 0x30 {
		s.selectedAccountPromoted30 = true
	}
	if clientID == 0x08 && selectedAccountKind == 0x25 && len(serverFrames) > 0 {
		s.selectedAccountPromoted25 = true
	}
	if clientID == 0x08 && selectedAccountKind == 0x2f && len(serverFrames) > 0 {
		s.selectedAccountPromoted2F = true
	}
	if clientID == 0x08 && selectedAccountKind == 0x15 && len(serverFrames) > 0 {
		s.noteSelectedAccount15Response(serverFrames)
	}
	if clientID == 0x10 && s.eventIndex > s.activityEndpointEnd {
		s.activityEndpointEnd = s.eventIndex
	}
	if clientID == 0xab || clientID == 0x10 {
		s.launchPromotionStoppedAtEndpoint = false
		s.syntheticNoPeerEndpointBypass = false
	}
	if clientID == 0x2a && capturedTwoARequestSubtype(payload) == 0x03 {
		s.syntheticNoPeerEndpointBypass = false
	}
	s.rememberNonSelectedReusableResponsesFromFrames(serverFrames)
	rewritten := s.rewriteCapturedServerFramesForClient(serverFrames, clientID, matchedFrame.payload, payload)
	if clientID == 0x08 {
		if promoted, ok := s.promotePatrolPrimaryStateAtBootstrap25(payload, rewritten); ok {
			rewritten = append(rewritten, promoted...)
		}
	}
	if selectedAccountTerminal && len(rewritten) > 0 {
		s.selectedAccountTerminalResponse = true
		s.dropPendingSelectedAccountExchanges()
	}
	s.markPromotedServerFrames(serverFrames)
	return rewritten, true
}

func rewriteImmediateNoPeerApplicationChallengeContexts(frames []capturedBAPFrame, liveContext uint32, matchedFrame capturedBAPFrame) []capturedBAPFrame {
	return frames
}

func (s *captureReplaySession) dropDefaultNoPeerApplicationChallengeFrames(clientID uint16, payload []byte, frames []capturedBAPFrame) []capturedBAPFrame {
	if clientID != 0x10 || s.preferNoPeerApplicationChallenge || !capturedAllZeroBytes(payload) || len(frames) == 0 {
		return frames
	}
	var out []capturedBAPFrame
	for _, frame := range frames {
		if frame.id == 0x1c {
			continue
		}
		out = append(out, frame)
	}
	if len(out) == len(frames) {
		return frames
	}
	return out
}

func (s *captureReplaySession) splitEarlyGenerated02BEAroundSkippedAcks(clientID uint16, payload []byte, serverFrames, skippedServerFrames []capturedBAPFrame, skippedResponseExchanges []forcedCapturedExchange) ([]capturedBAPFrame, []forcedCapturedExchange, bool) {
	if clientID != 0x0a || capturedZeroAToken(payload) != 0x02be || len(skippedResponseExchanges) == 0 {
		return nil, nil, false
	}
	lastSkippedAck := -1
	for i := range skippedResponseExchanges {
		if skippedResponseExchanges[i].clientFrame.id == 0x0c {
			lastSkippedAck = i
		}
	}
	if lastSkippedAck < 0 {
		return nil, nil, false
	}

	var immediateFrames []capturedBAPFrame
	delayedFrames := make([]capturedBAPFrame, 0, len(skippedServerFrames)+len(serverFrames))
	delayedFrames = append(delayedFrames, skippedServerFrames...)
	for _, frame := range serverFrames {
		if frame.id == capturedBAPResponseID(clientID) {
			immediateFrames = append(immediateFrames, frame)
			continue
		}
		delayedFrames = append(delayedFrames, frame)
	}
	if len(immediateFrames) == 0 || len(delayedFrames) == 0 {
		return nil, nil, false
	}

	out := append([]forcedCapturedExchange(nil), skippedResponseExchanges...)
	out[lastSkippedAck].serverFrames = append(out[lastSkippedAck].serverFrames, delayedFrames...)
	if s.eventIndex > out[lastSkippedAck].endIndex {
		out[lastSkippedAck].endIndex = s.eventIndex
	}
	return immediateFrames, out, true
}

func (s *captureReplaySession) indexedTimelineMatchIndex(clientID uint16, context uint32, payload []byte) (int, bool) {
	if s.conn == nil || len(s.conn.exchangeIndex) == 0 {
		return -1, false
	}
	key := capturedReplayRequestKeyFor(clientID, payload)
	exchanges := s.conn.exchangeIndex[key]
	if len(exchanges) == 0 {
		return -1, false
	}
	if s.indexedHeads == nil {
		s.indexedHeads = make(map[capturedReplayRequestKey]int)
	}
	phase := s.conn.phaseAtEventIndex(s.eventIndex)
	head := s.indexedHeads[key]
	for head < len(exchanges) {
		indexed := exchanges[head]
		if indexed.eventIndex < s.eventIndex || indexed.phase < phase {
			head++
			continue
		}
		if indexed.phase > phase {
			break
		}
		if !s.timelineSearchCanReach(clientID, payload, indexed.eventIndex) {
			break
		}
		if capturedClientFrameMatches(indexed.exchange.clientFrame, clientID, context, payload) {
			if s.selectedAccount15ResponseBurstMismatch(clientID, indexed.eventIndex, payload) {
				return -1, false
			}
			s.indexedHeads[key] = head + 1
			return indexed.eventIndex, true
		}
		head++
	}
	s.indexedHeads[key] = head
	return -1, false
}

func (s *captureReplaySession) linearTimelineMatchIndex(clientID uint16, context uint32, payload []byte) int {
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if s.timelineSearchStopsAtIndex(clientID, payload, i) {
			break
		}
		if !capturedClientFrameMatches(frame, clientID, context, payload) {
			continue
		}
		if s.selectedAccount15ResponseBurstMismatch(clientID, i, payload) {
			break
		}
		return i
	}
	return -1
}

func (s *captureReplaySession) currentPatrolMembershipEvent24SequenceAdvanceMatchIndex(clientID uint16, payload []byte) int {
	if !s.selectedAccountAllowPatrolMembershipEvent24Advance || s.conn == nil {
		return -1
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" || !frame.isEncrypted() {
			continue
		}
		if !capturedPatrolMembershipEvent24SequenceAdvanceMatches(frame, clientID, payload) {
			return -1
		}
		slog.Info("bap capture replay admitted patrol membership-event 0x24 sequence advance",
			"captured_frame_order", frame.frameOrder,
			"captured_sequence", binary.BigEndian.Uint32(frame.payload[21:25]),
			"live_sequence", binary.BigEndian.Uint32(payload[21:25]),
		)
		if s.selectedAccountAdaptPatrolPostMembershipSplit {
			s.patrolPostMembershipSplitStage = patrolPostMembershipSplitWant11
		}
		return i
	}
	return -1
}

// replayPatrolPostMembershipSplitUpdateFrames adapts one exact connection-20
// transaction observed after the run-430 sequence admission. The capture has
// an otherwise unacknowledged sequence-8 request before kind 0x11 and combines
// two live kind-0x15 updates into one final captured request. Preserve all four
// live stages and release the captured response batch only on the second 0x15.
func (s *captureReplaySession) replayPatrolPostMembershipSplitUpdateFrames(context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if !s.selectedAccountAdaptPatrolPostMembershipSplit || s.conn == nil {
		return nil, false
	}
	switch s.patrolPostMembershipSplitStage {
	case patrolPostMembershipSplitWant11:
		if s.eventIndex < 0 || s.eventIndex+1 >= len(s.conn.events) {
			return nil, false
		}
		sequence8 := s.conn.events[s.eventIndex]
		captured11 := s.conn.events[s.eventIndex+1]
		if !capturedPatrolPostMembershipSequence(sequence8, patrolPostMembershipSequence8FrameOrder, 8) ||
			!capturedPatrolPostMembership11MatchesLive(captured11, payload) {
			return nil, false
		}
		s.noteCapturedClientContext(captured11, context, payload)
		s.eventIndex += 2
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.patrolPostMembershipSplitStage = patrolPostMembershipSplitWantFirst15
		slog.Info("bap capture replay adapted patrol post-membership kind 0x11 after consumed sequence 8",
			"captured_sequence_frame_order", sequence8.frameOrder,
			"captured_kind11_frame_order", captured11.frameOrder,
			"stage", s.patrolPostMembershipSplitStage,
		)
		return nil, true

	case patrolPostMembershipSplitWantFirst15:
		if s.eventIndex < 0 || s.eventIndex+1 >= len(s.conn.events) {
			return nil, false
		}
		sequence9 := s.conn.events[s.eventIndex]
		capturedCombined15 := s.conn.events[s.eventIndex+1]
		if !capturedPatrolPostMembershipSequence(sequence9, patrolPostMembershipSplitClusterFrameOrder, 9) ||
			!capturedPatrolPostMembershipCombined15(capturedCombined15) ||
			!livePatrolPostMembershipFirst15Matches(capturedCombined15.payload, payload) {
			return nil, false
		}
		s.patrolPostMembershipSplitStage = patrolPostMembershipSplitWantSequence9
		slog.Info("bap capture replay staged first patrol post-membership split kind 0x15",
			"live_body_len", 22,
			"stage", s.patrolPostMembershipSplitStage,
		)
		return nil, true

	case patrolPostMembershipSplitWantSequence9:
		if s.eventIndex < 0 || s.eventIndex >= len(s.conn.events) {
			return nil, false
		}
		sequence9 := s.conn.events[s.eventIndex]
		if !capturedPatrolPostMembershipSequence(sequence9, patrolPostMembershipSplitClusterFrameOrder, 9) ||
			!bytes.Equal(sequence9.payload, payload) {
			return nil, false
		}
		s.noteCapturedClientContext(sequence9, context, payload)
		s.eventIndex++
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.patrolPostMembershipSplitStage = patrolPostMembershipSplitWantSecond15
		slog.Info("bap capture replay consumed patrol post-membership sequence 9 between split updates",
			"captured_frame_order", sequence9.frameOrder,
			"stage", s.patrolPostMembershipSplitStage,
		)
		return nil, true

	case patrolPostMembershipSplitWantSecond15:
		if s.eventIndex < 0 || s.eventIndex >= len(s.conn.events) {
			return nil, false
		}
		capturedCombined15 := s.conn.events[s.eventIndex]
		if !capturedPatrolPostMembershipCombined15(capturedCombined15) ||
			!livePatrolPostMembershipSecond15Matches(capturedCombined15.payload, payload) {
			return nil, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(s.conn, s.eventIndex+1)
		if !capturedPatrolPostMembershipResponseBatch(serverFrames) {
			return nil, false
		}
		s.noteCapturedClientContext(capturedCombined15, context, payload)
		s.eventIndex = endIndex
		s.syncServerIndexToEventIndex(s.eventIndex)
		s.patrolPostMembershipSplitStage = patrolPostMembershipSplitComplete
		s.noteSelectedAccount15Response(serverFrames)
		s.rememberNonSelectedReusableResponsesFromFrames(serverFrames)
		rewritten := s.rewriteCapturedServerFramesForClient(serverFrames, 0x08, capturedCombined15.payload, payload)
		s.markPromotedServerFrames(serverFrames)
		slog.Info("bap capture replay released patrol post-membership combined response for split kind 0x15 updates",
			"captured_frame_order", capturedCombined15.frameOrder,
			"captured_body_len", 33,
			"live_body_len", 12,
			"frame_count", len(rewritten),
		)
		return rewritten, true
	}
	return nil, false
}

func capturedPatrolPostMembershipSequence(frame capturedBAPFrame, frameOrder int, sequence uint32) bool {
	if frame.direction != "client_to_server" || !frame.isEncrypted() || frame.id != 0x08 || frame.frameOrder != frameOrder {
		return false
	}
	payload := frame.payload
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	return ok && len(payload) == 25 && capturedSelectedAccountRequestKind(payload) == 0x24 && bodyLen == 4 &&
		bytes.Equal(payload[17:21], []byte{0, 0, 0, 0}) && binary.BigEndian.Uint32(payload[21:25]) == sequence
}

func capturedPatrolPostMembership11MatchesLive(frame capturedBAPFrame, livePayload []byte) bool {
	if frame.direction != "client_to_server" || !frame.isEncrypted() || frame.id != 0x08 ||
		frame.frameOrder != patrolPostMembershipSplitClusterFrameOrder || len(frame.payload) != 29 || len(livePayload) != 29 ||
		!bytes.Equal(frame.payload[:17], livePayload[:17]) || capturedSelectedAccountRequestKind(frame.payload) != 0x11 {
		return false
	}
	return bytes.Equal(frame.payload[17:25], []byte{0, 0, 0, 0, 0, 0, 0, 9}) &&
		binary.BigEndian.Uint32(frame.payload[25:29]) == 0x80000012 &&
		bytes.Equal(livePayload[17:25], []byte{0, 0, 0, 0, 0, 0, 0, 8}) &&
		binary.BigEndian.Uint32(livePayload[25:29]) == 0x80000009
}

func capturedPatrolPostMembershipCombined15(frame capturedBAPFrame) bool {
	if frame.direction != "client_to_server" || !frame.isEncrypted() || frame.id != 0x08 ||
		frame.frameOrder != patrolPostMembershipSplitClusterFrameOrder || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
		return false
	}
	body, trailer, ok := exactSelectedAccountRequestBodyAndTrailer(frame.payload, 33)
	return ok && bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0xb2, 0x4a, 0x04, 0x72, 0x77, 0x16, 0x00,
		0x00, 0x02, 0x45, 0x48, 0x01, 0x02, 0x39, 0x3b, 0x8a, 0xff, 0xff,
		0xff, 0xfe, 0xa1, 0x29, 0x01, 0x24, 0xa0, 0x47, 0x27, 0x71, 0x60,
	}) && trailer == 0
}

func livePatrolPostMembershipFirst15Matches(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 13 || len(livePayload) < 13 || !bytes.Equal(capturedPayload[:13], livePayload[:13]) ||
		capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	body, trailer, ok := exactSelectedAccountRequestBodyAndTrailer(livePayload, 22)
	return ok && bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0xb1, 0x26, 0x04, 0x72, 0x77, 0x16, 0x00,
		0x00, 0x01, 0x21, 0x48, 0x01, 0x02, 0x39, 0x3b, 0x8a, 0xff, 0xff,
	}) && trailer == 0xfffea1c0
}

func livePatrolPostMembershipSecond15Matches(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 13 || len(livePayload) < 13 || !bytes.Equal(capturedPayload[:13], livePayload[:13]) ||
		capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	body, trailer, ok := exactSelectedAccountRequestBodyAndTrailer(livePayload, 12)
	return ok && bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x89, 0x01, 0x12, 0x60, 0x47, 0x27, 0x71, 0x60,
	}) && trailer == 0
}

func exactSelectedAccountRequestBodyAndTrailer(payload []byte, wantBodyLen int) ([]byte, uint32, bool) {
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || bodyLen != wantBodyLen || len(payload) != 17+bodyLen+4 {
		return nil, 0, false
	}
	bodyEnd := 17 + bodyLen
	return payload[17:bodyEnd], binary.BigEndian.Uint32(payload[bodyEnd:]), true
}

func capturedPatrolPostMembershipResponseBatch(frames []capturedBAPFrame) bool {
	wantKinds := []uint32{0x05, 0x0b, 0x01, 0x02, 0x0b}
	wantBodyLens := []int{8704, 1711, 342, 5, 1679}
	if len(frames) != len(wantKinds) {
		return false
	}
	for i, frame := range frames {
		kind, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(frame.payload)
		if !ok || frame.id != 0x09 || kind != wantKinds[i] || bodyEnd-bodyStart != wantBodyLens[i] {
			return false
		}
	}
	return true
}

// capturedPatrolMembershipEvent24SequenceAdvanceMatches is deliberately tied
// to the one connection-20 capture frame that blocks the target-event branch.
// Both requests must be the exact 25-byte, empty-body kind-0x24 shape and must
// differ only by the captured 7 -> live 8 sequence trailer. This is not a
// general selected-account sequence normalizer.
func capturedPatrolMembershipEvent24SequenceAdvanceMatches(frame capturedBAPFrame, clientID uint16, livePayload []byte) bool {
	if clientID != 0x08 || frame.id != clientID || frame.frameOrder != patrolMembershipEvent24SequenceAdvanceFrameOrder {
		return false
	}
	capturedPayload := frame.payload
	if len(capturedPayload) != 25 || len(livePayload) != 25 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x24 || capturedSelectedAccountRequestKind(livePayload) != 0x24 {
		return false
	}
	capturedBodyLen, capturedOK := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	liveBodyLen, liveOK := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !capturedOK || !liveOK || capturedBodyLen != 4 || liveBodyLen != 4 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:21], livePayload[8:21]) {
		return false
	}
	return binary.BigEndian.Uint32(capturedPayload[21:25]) == 7 &&
		binary.BigEndian.Uint32(livePayload[21:25]) == 8
}

func (s *captureReplaySession) earlyLaunchCompletion02BEMatchIndex(payload []byte) int {
	if !s.liveLaunchSubtypeSince02BE {
		return -1
	}
	return s.futureCapturedLaunchCompletion02BEMatchIndex(payload)
}

func (s *captureReplaySession) futureCapturedLaunchCompletion02BEMatchIndex(payload []byte) int {
	if s.conn == nil || capturedZeroAToken(payload) != 0x02be {
		return -1
	}

	sawLaunchSubtype := false
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		switch frame.id {
		case 0xfa, 0x0c:
			continue
		case 0x12:
			sawLaunchSubtype = true
			continue
		case 0x2a:
			subtype := capturedTwoARequestSubtype(frame.payload)
			if subtype != 0x01 && subtype != 0x02 && subtype != 0x04 {
				return -1
			}
			sawLaunchSubtype = true
			continue
		case 0x0a:
			if !sawLaunchSubtype || !capturedZeroAPayloadsMatch(frame.payload, payload) || !s.capturedLaunchCompletionRequestAtIndex(i) {
				return -1
			}
			serverFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
			if !capturedServerFramesIncludeLaunchCompletion(serverFrames) {
				return -1
			}
			return i
		default:
			return -1
		}
	}
	return -1
}

func capturedServerFramesIncludeLaunchCompletion(frames []capturedBAPFrame) bool {
	hasRecordList := false
	hasFinalStatus := false
	for _, frame := range frames {
		switch frame.id {
		case 0x7b:
			hasRecordList = true
		case 0x0b:
			if capturedGeneratedStatusToken(frame) == 0x02be {
				hasFinalStatus = true
			}
		}
	}
	return hasRecordList && hasFinalStatus
}

func (s *captureReplaySession) postActivityStatusReportMatchIndex(context uint32, payload []byte) int {
	if s.conn == nil || s.activityEndpointEnd == 0 || s.eventIndex < s.activityEndpointEnd {
		return -1
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id == 0x10 {
			return -1
		}
		if frame.id != 0xab {
			continue
		}
		if capturedClientFrameMatches(frame, 0xab, context, payload) {
			return i
		}
	}
	return -1
}

func (s *captureReplaySession) statusReportMatchIndex(context uint32, payload []byte) int {
	if matchIndex := s.postActivityStatusReportMatchIndex(context, payload); matchIndex >= 0 {
		return matchIndex
	}
	if matchIndex := s.postLaunchPromotedStatusReportMatchIndex(context, payload); matchIndex >= 0 {
		return matchIndex
	}
	return -1
}

// Some no-peer live runs send the post-launch status report before replaying
// the captured stale endpoint/challenge tail that launch promotion stopped at.
func (s *captureReplaySession) postLaunchPromotedStatusReportMatchIndex(context uint32, payload []byte) int {
	if s.conn == nil || !s.launchPromotionStoppedAtEndpoint || s.activityEndpointEnd == 0 || s.eventIndex < s.activityEndpointEnd {
		return -1
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		switch frame.id {
		case 0xab:
			if capturedClientFrameMatches(frame, 0xab, context, payload) {
				return i
			}
		case 0x10, 0x1d, 0x12c, 0xfa:
			continue
		case 0x0c, 0x17, 0x2a:
			if s.syntheticNoPeerEndpointBypass {
				continue
			}
			return -1
		case 0x0a:
			token := capturedZeroAToken(frame.payload)
			if token != 0x02be && token != 0x00cd {
				return -1
			}
		default:
			return -1
		}
	}
	return -1
}

func (s *captureReplaySession) preferredActivityEndpointMatchIndex(matchIndex int, payload []byte) int {
	if s.conn == nil || !capturedAllZeroBytes(payload) {
		return -1
	}
	if capturedEndpointExchangeIncludesApplicationChallenge(s.conn, matchIndex) {
		return -1
	}
	for i := matchIndex + 1; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x10 {
			continue
		}
		if !capturedClientFrameMatches(frame, 0x10, frame.context, payload) {
			continue
		}
		if !capturedEndpointExchangeIncludesApplicationChallenge(s.conn, i) {
			continue
		}
		return i
	}
	return -1
}

func capturedEndpointExchangeIncludesApplicationChallenge(conn *capturedBAPConnection, index int) bool {
	if conn == nil || index < 0 || index >= len(conn.events) {
		return false
	}
	frame := conn.events[index]
	if frame.direction != "client_to_server" || frame.id != 0x10 {
		return false
	}
	for i := index + 1; i < len(conn.events); i++ {
		next := conn.events[i]
		if next.direction == "client_to_server" {
			break
		}
		if next.direction == "server_to_client" && next.isEncrypted() && next.id == 0x1c {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) futureNoPeerApplicationChallengeEndpointFrames(context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	return s.noPeerApplicationChallengeEndpointFramesFrom(context, payload, s.eventIndex)
}

func (s *captureReplaySession) noPeerApplicationChallengeEndpointFramesFrom(context uint32, payload []byte, startIndex int) ([]capturedBAPFrame, bool) {
	if s.conn == nil {
		return nil, false
	}
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(s.conn.events) {
		startIndex = len(s.conn.events)
	}
	matchIndex := -1
	for i := startIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x10 {
			continue
		}
		if !capturedClientFrameMatches(frame, 0x10, frame.context, payload) {
			continue
		}
		if !capturedEndpointExchangeIncludesApplicationChallenge(s.conn, i) {
			continue
		}
		matchIndex = i
		break
	}
	if matchIndex < 0 {
		return nil, false
	}

	matchedFrame := s.conn.events[matchIndex]
	s.noteCapturedClientContext(matchedFrame, context, payload)
	serverFrames, endIndex := capturedImmediateServerFrames(s.conn, matchIndex+1)
	if len(serverFrames) == 0 || !capturedFramesIncludeServerID(serverFrames, 0x1c) {
		return nil, false
	}

	if exchange, ok := capturedNextClientExchange(s.conn, endIndex, 0x1d); ok {
		s.queueForcedResponseExchanges([]forcedCapturedExchange{exchange})
	}
	s.eventIndex = endIndex
	if s.eventIndex > s.activityEndpointEnd {
		s.activityEndpointEnd = s.eventIndex
	}
	s.syncServerIndexToEventIndex(s.eventIndex)
	s.rememberNonSelectedReusableResponsesFromFrames(serverFrames)
	return s.rewriteNoPeerApplicationChallengeFramesForClient(serverFrames, context, matchedFrame, payload), true
}

func (s *captureReplaySession) rewriteNoPeerApplicationChallengeFramesForClient(frames []capturedBAPFrame, liveContext uint32, matchedFrame capturedBAPFrame, livePayload []byte) []capturedBAPFrame {
	rewritten := s.rewriteCapturedServerFramesForClient(frames, 0x10, matchedFrame.payload, livePayload)
	for i := range rewritten {
		if rewritten[i].id != 0x1c {
			continue
		}
		if capturedAllZeroBytes(livePayload) && !capturedAllZeroBytes(matchedFrame.payload) && !s.preserveZeroActivityEndpointToken {
			if frame, ok := noPeerApplicationChallengeFrame20260528(); ok {
				rewritten[i] = frame
				continue
			}
		}
	}
	return rewritten
}

func noPeerApplicationChallengeFrame20260528() (capturedBAPFrame, bool) {
	payload, err := hex.DecodeString("00000050c51ef01c40a62b4e0054ed6d848f07d74eec3d0f5291369c1be7079c87f3d8c8aba7991b5368e40b4fdf36c5222fc8485499d2a142932449b22f5af354d5482681cab7e3c12fa6107372dbb5467dbea7")
	if err != nil {
		return capturedBAPFrame{}, false
	}
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x1c,
		context:   177,
		payload:   payload,
	}, true
}

func capturedImmediateServerFrames(conn *capturedBAPConnection, start int) ([]capturedBAPFrame, int) {
	if conn == nil {
		return nil, start
	}
	var frames []capturedBAPFrame
	i := start
	for i < len(conn.events) {
		frame := conn.events[i]
		if frame.direction == "client_to_server" {
			break
		}
		if frame.direction == "server_to_client" && frame.isEncrypted() {
			frames = append(frames, frame)
		}
		i++
	}
	return frames, i
}

func capturedNextClientExchange(conn *capturedBAPConnection, start int, clientID uint16) (forcedCapturedExchange, bool) {
	if conn == nil {
		return forcedCapturedExchange{}, false
	}
	for i := start; i < len(conn.events); i++ {
		frame := conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != clientID {
			return forcedCapturedExchange{}, false
		}
		serverFrames, endIndex := capturedImmediateServerFrames(conn, i+1)
		if len(serverFrames) == 0 {
			return forcedCapturedExchange{}, false
		}
		return forcedCapturedExchange{
			clientFrame:  frame,
			clientFrames: []capturedBAPFrame{frame},
			serverFrames: serverFrames,
			endIndex:     endIndex,
		}, true
	}
	return forcedCapturedExchange{}, false
}

func capturedFramesIncludeServerID(frames []capturedBAPFrame, id uint16) bool {
	for _, frame := range frames {
		if frame.id == id {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) currentTerminalSelectedAccountMatchIndex(payload []byte) int {
	if s.conn == nil || capturedSelectedAccountRequestKind(payload) != 0x0e {
		return -1
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 {
			return -1
		}
		if capturedSelectedAccountTerminalPayloadsMatch(frame.payload, payload) {
			return i
		}
		return -1
	}
	return -1
}

func (s *captureReplaySession) timelineSearchCanReach(clientID uint16, payload []byte, targetIndex int) bool {
	if s.conn == nil || targetIndex <= s.eventIndex {
		return true
	}
	for i := s.eventIndex; i < targetIndex && i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if s.timelineSearchStopsAtIndex(clientID, payload, i) {
			return false
		}
	}
	return true
}

func (s *captureReplaySession) timelineSearchStopsAtIndex(clientID uint16, payload []byte, index int) bool {
	if s.conn == nil || index < 0 || index >= len(s.conn.events) {
		return false
	}
	if s.selectedAccount15ResponseBurstMismatch(clientID, index, payload) {
		return true
	}
	return s.timelineSearchStopsAt(clientID, payload, s.conn.events[index])
}

func (s *captureReplaySession) timelineSearchStopsAt(clientID uint16, payload []byte, frame capturedBAPFrame) bool {
	if clientID == 0x0a && capturedZeroAToken(payload) == 0x02be && frame.id == 0x17 && s.last02BEStatus == nil {
		return false
	}
	if capturedClientSearchStopsAt(clientID, payload, frame) {
		return true
	}
	if clientID != 0x08 || frame.id != 0x08 {
		return false
	}
	requestKind := capturedSelectedAccountRequestKind(payload)
	if requestKind != 0x0f || !s.selectedAccountPollCanDrainCapturedContinuation() {
		return false
	}
	return s.selectedAccountFallbackScanStops(requestKind, capturedSelectedAccountRequestKind(frame.payload))
}

func (s *captureReplaySession) consumeSyntheticResponse(clientID uint16, context uint32, payload []byte) bool {
	_, ok := s.framesForClient(clientID, context, payload)
	return ok
}

func (s *captureReplaySession) queueSkippedTimelineResponseExchanges(start, end int) {
	s.queueForcedResponseExchanges(s.skippedTimelineResponseExchanges(start, end))
}

func (s *captureReplaySession) skippedTimelineResponseExchanges(start, end int) []forcedCapturedExchange {
	_, exchanges := s.skippedTimelineResponsePlan(start, end, false)
	return exchanges
}

func (s *captureReplaySession) skippedTimelineResponsePlan(start, end int, promoteServerFrames bool) ([]capturedBAPFrame, []forcedCapturedExchange) {
	if start >= end || s.conn == nil {
		return nil, nil
	}
	var serverInitiated []capturedBAPFrame
	var out []forcedCapturedExchange
	for i := start; i < end; {
		var clientFrames []capturedBAPFrame
		for i < end {
			frame := s.conn.events[i]
			if frame.direction != "client_to_server" {
				break
			}
			if frame.isEncrypted() {
				clientFrames = append(clientFrames, frame)
			}
			i++
		}

		var serverFrames []capturedBAPFrame
		for i < end {
			frame := s.conn.events[i]
			if frame.direction == "client_to_server" {
				break
			}
			if frame.isEncrypted() {
				serverFrames = append(serverFrames, frame)
			}
			i++
		}
		clusterEnd := i

		if len(clientFrames) == 0 {
			if promoteServerFrames {
				serverInitiated = s.appendPromotableSkippedServerFrames(serverInitiated, serverFrames)
			}
			continue
		}
		forcedFrames, responseExchanges := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
		forcedFrames, responseExchanges = attachSkippedGenerated02BEServerFrames(forcedFrames, responseExchanges)
		if promoteServerFrames {
			serverInitiated = s.appendPromotableSkippedServerFrames(serverInitiated, forcedFrames)
		}
		for _, exchange := range responseExchanges {
			exchange.endIndex = clusterEnd
			if promoteServerFrames {
				var promoted []capturedBAPFrame
				exchange, promoted = s.splitPromotableSkippedServerFrames(exchange)
				serverInitiated = append(serverInitiated, promoted...)
			}
			out = append(out, exchange)
		}
	}
	return serverInitiated, out
}

func attachSkippedGenerated02BEServerFrames(serverInitiated []capturedBAPFrame, exchanges []forcedCapturedExchange) ([]capturedBAPFrame, []forcedCapturedExchange) {
	if len(serverInitiated) == 0 {
		return serverInitiated, exchanges
	}
	for i := range exchanges {
		if exchanges[i].clientFrame.id != 0x0a || capturedZeroAToken(exchanges[i].clientFrame.payload) != 0x02be {
			continue
		}
		frames := make([]capturedBAPFrame, 0, len(serverInitiated)+len(exchanges[i].serverFrames))
		frames = append(frames, serverInitiated...)
		frames = append(frames, exchanges[i].serverFrames...)
		exchanges[i].serverFrames = frames
		return nil, exchanges
	}
	return serverInitiated, exchanges
}

func (s *captureReplaySession) appendPromotableSkippedServerFrames(out []capturedBAPFrame, frames []capturedBAPFrame) []capturedBAPFrame {
	for _, frame := range frames {
		if s.capturedServerFrameCanPromoteAcrossSkippedClient(frame) && !s.promotedServerFrameAlreadySent(frame) {
			out = append(out, frame)
		}
	}
	return out
}

func (s *captureReplaySession) splitPromotableSkippedServerFrames(exchange forcedCapturedExchange) (forcedCapturedExchange, []capturedBAPFrame) {
	var kept []capturedBAPFrame
	var promoted []capturedBAPFrame
	for _, frame := range exchange.serverFrames {
		if capturedFrameRespondsToClient(exchange.clientFrame, frame) {
			kept = append(kept, frame)
			continue
		}
		if s.capturedServerFrameCanPromoteAcrossSkippedClient(frame) && !s.promotedServerFrameAlreadySent(frame) {
			promoted = append(promoted, frame)
			continue
		}
		kept = append(kept, frame)
	}
	exchange.serverFrames = kept
	return exchange, promoted
}

func (s *captureReplaySession) capturedServerFrameCanPromoteAcrossSkippedClient(frame capturedBAPFrame) bool {
	if s.suppressActivityStatePromotion && frame.id == 0x12d {
		return false
	}
	return capturedServerFrameCanPromoteAcrossSkippedClient(frame)
}

func capturedServerFrameCanPromoteAcrossSkippedClient(frame capturedBAPFrame) bool {
	if frame.id == 0x1c {
		return false
	}
	return frame.isEncrypted() && !capturedServerResponseUsesClientContext(frame.id)
}

func (s *captureReplaySession) skippedTimelineClientFrameCluster(start, end int) ([]capturedBAPFrame, bool) {
	if start >= end || s.conn == nil {
		return nil, false
	}
	var clientFrames []capturedBAPFrame
	for i := start; i < end; i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			return nil, false
		}
		if frame.isEncrypted() {
			clientFrames = append(clientFrames, frame)
		}
	}
	return clientFrames, len(clientFrames) > 0
}

func (s *captureReplaySession) framesForReorderedTimelineCluster(skippedClientFrames []capturedBAPFrame, matchedFrame capturedBAPFrame, serverFrames []capturedBAPFrame, clientID uint16, livePayload []byte) []capturedBAPFrame {
	s.rememberGenerated02BEStatusFromFrames(serverFrames)

	clientFrames := make([]capturedBAPFrame, 0, len(skippedClientFrames)+1)
	clientFrames = append(clientFrames, skippedClientFrames...)
	clientFrames = append(clientFrames, matchedFrame)

	serverInitiatedFrames, responseExchanges := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
	out := append([]capturedBAPFrame(nil), serverInitiatedFrames...)
	var queued []forcedCapturedExchange
	for _, exchange := range responseExchanges {
		if capturedClientFramesEqual(exchange.clientFrame, matchedFrame) {
			out = append(out, exchange.serverFrames...)
			continue
		}
		queued = append(queued, exchange)
	}
	s.queueForcedResponseExchanges(queued)
	return s.rewriteCapturedServerFramesForClient(out, clientID, matchedFrame.payload, livePayload)
}

func (s *captureReplaySession) forceNextEncryptedExchange() (forcedCapturedExchange, bool) {
	if s.conn == nil {
		return forcedCapturedExchange{}, false
	}

	clientIndex := -1
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction == "client_to_server" && frame.isEncrypted() {
			clientIndex = i
			break
		}
	}
	if clientIndex < 0 {
		return forcedCapturedExchange{}, false
	}

	s.eventIndex = clientIndex
	var clientFrames []capturedBAPFrame
	for s.eventIndex < len(s.conn.events) {
		frame := s.conn.events[s.eventIndex]
		if frame.direction != "client_to_server" {
			break
		}
		if frame.isEncrypted() {
			clientFrames = append(clientFrames, frame)
		}
		s.eventIndex++
	}
	if len(clientFrames) == 0 {
		return forcedCapturedExchange{}, false
	}

	var serverFrames []capturedBAPFrame
	for s.eventIndex < len(s.conn.events) {
		frame := s.conn.events[s.eventIndex]
		if frame.direction == "client_to_server" {
			break
		}
		if frame.isEncrypted() {
			serverFrames = append(serverFrames, frame)
		}
		s.eventIndex++
	}
	if len(serverFrames) == 0 {
		return forcedCapturedExchange{}, false
	}
	return forcedCapturedExchange{
		clientFrame:  clientFrames[0],
		clientFrames: clientFrames,
		serverFrames: serverFrames,
	}, true
}

func (s *captureReplaySession) queueForcedResponseFrames(clientFrame capturedBAPFrame, frames []capturedBAPFrame) {
	if len(frames) == 0 {
		return
	}
	s.pendingForcedResponses = append(s.pendingForcedResponses, forcedCapturedExchange{
		clientFrame:  clientFrame,
		serverFrames: append([]capturedBAPFrame(nil), frames...),
	})
}

func (s *captureReplaySession) queueForcedResponseExchanges(exchanges []forcedCapturedExchange) {
	for _, exchange := range exchanges {
		if len(exchange.serverFrames) == 0 && capturedBAPResponseID(exchange.clientFrame.id) != 0 {
			continue
		}
		if len(exchange.serverFrames) == 0 {
			s.pendingForcedResponses = append(s.pendingForcedResponses, forcedCapturedExchange{
				clientFrame:  exchange.clientFrame,
				clientFrames: append([]capturedBAPFrame(nil), exchange.allClientFrames()...),
				endIndex:     exchange.endIndex,
			})
			continue
		}
		s.pendingForcedResponses = append(s.pendingForcedResponses, forcedCapturedExchange{
			clientFrame:  exchange.clientFrame,
			clientFrames: append([]capturedBAPFrame(nil), exchange.allClientFrames()...),
			serverFrames: append([]capturedBAPFrame(nil), exchange.serverFrames...),
			endIndex:     exchange.endIndex,
		})
	}
}

func (s *captureReplaySession) takePendingForcedResponseFrames(clientID uint16, context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	for i := 0; i < len(s.pendingForcedResponses); {
		exchange := s.pendingForcedResponses[i]
		if clientID == 0x08 && s.selectedAccountTerminalResponse && capturedExchangeIncludesClientID(exchange, 0x08) {
			s.pendingForcedResponses = append(s.pendingForcedResponses[:i], s.pendingForcedResponses[i+1:]...)
			continue
		}
		if !capturedClientFrameMatches(exchange.clientFrame, clientID, context, payload) {
			i++
			continue
		}
		if clientID == 0x10 && s.preferNoPeerApplicationChallenge && capturedAllZeroBytes(payload) && !capturedExchangeIncludesServerID(exchange, 0x1c) {
			if frames, ok := s.noPeerApplicationChallengeEndpointFramesFrom(context, payload, exchange.endIndex); ok {
				s.pendingForcedResponses = append(s.pendingForcedResponses[:i], s.pendingForcedResponses[i+1:]...)
				return frames, true
			}
			if s.pendingActivityEndpointShouldYieldToApplicationChallenge(exchange, payload) {
				s.pendingForcedResponses = append(s.pendingForcedResponses[:i], s.pendingForcedResponses[i+1:]...)
				continue
			}
		}
		if s.pendingForcedExchangeCanYieldToTimeline(exchange, clientID, context, payload) {
			s.pendingForcedResponses = append(s.pendingForcedResponses[:i], s.pendingForcedResponses[i+1:]...)
			continue
		}

		s.noteCapturedClientContext(exchange.clientFrame, context, payload)
		s.rememberNonSelectedReusableResponsesFromFrames(exchange.serverFrames)
		frames := s.rewriteCapturedServerFramesForClient(exchange.serverFrames, clientID, exchange.clientFrame.payload, payload)
		s.markPromotedServerFrames(exchange.serverFrames)
		s.pendingForcedResponses = append(s.pendingForcedResponses[:i], s.pendingForcedResponses[i+1:]...)
		if exchange.endIndex > s.eventIndex {
			s.eventIndex = exchange.endIndex
			s.syncServerIndexToEventIndex(s.eventIndex)
		}
		if clientID == 0x10 || capturedExchangeIncludesServerID(exchange, 0x11) {
			activityEnd := exchange.endIndex
			if activityEnd <= s.eventIndex {
				activityEnd = s.eventIndex
			}
			if activityEnd > s.activityEndpointEnd {
				s.activityEndpointEnd = activityEnd
			}
		}
		return frames, true
	}
	return nil, false
}

func (s *captureReplaySession) syncServerIndexToEventIndex(eventIndex int) {
	if s.conn == nil || eventIndex <= 0 {
		return
	}
	if eventIndex > len(s.conn.events) {
		eventIndex = len(s.conn.events)
	}
	nextServerIndex := 0
	for i := 0; i < eventIndex; i++ {
		if s.conn.events[i].direction == "server_to_client" {
			nextServerIndex++
		}
	}
	if nextServerIndex > s.serverIndex {
		s.serverIndex = nextServerIndex
	}
}

func removeStaleActivityEndpointExchanges(exchanges []forcedCapturedExchange) []forcedCapturedExchange {
	var out []forcedCapturedExchange
	for _, exchange := range exchanges {
		if exchange.clientFrame.id == 0x10 && !capturedExchangeIncludesServerID(exchange, 0x1c) {
			continue
		}
		out = append(out, exchange)
	}
	return out
}

func removeSelectedAccountExchanges(exchanges []forcedCapturedExchange) []forcedCapturedExchange {
	var out []forcedCapturedExchange
	for _, exchange := range exchanges {
		if capturedExchangeIncludesClientID(exchange, 0x08) {
			continue
		}
		out = append(out, exchange)
	}
	return out
}

func extractSelectedAccountServerFrames(exchanges []forcedCapturedExchange) ([]capturedBAPFrame, []forcedCapturedExchange) {
	var frames []capturedBAPFrame
	var kept []forcedCapturedExchange
	for _, exchange := range exchanges {
		if !capturedExchangeIncludesClientID(exchange, 0x08) {
			kept = append(kept, exchange)
			continue
		}
		for _, frame := range exchange.serverFrames {
			if frame.id == 0x09 && frame.isEncrypted() {
				frames = append(frames, frame)
			}
		}
	}
	return frames, kept
}

func selectedAccountContinuityPromotesSkippedFrames(kind byte) bool {
	return kind == 0x25 || kind == 0x0e
}

func selectedAccountTerminalModeUsesContinuity(mode string) bool {
	return mode == selectedAccountTerminalModeContinuity ||
		mode == selectedAccountTerminalModeContinuityPost15Status ||
		mode == selectedAccountTerminalModeContinuityPost1525Status ||
		mode == selectedAccountTerminalModeContinuityPollPost15 ||
		mode == selectedAccountTerminalModeContinuityPost15State
}

func selectedAccountTerminalModeUsesEarlyTerminalFallback(mode string) bool {
	if mode == selectedAccountTerminalModeCapture {
		return false
	}
	return !selectedAccountTerminalModeUsesContinuity(mode) ||
		selectedAccountTerminalModeUsesPost15Status(mode) ||
		selectedAccountTerminalModeUsesPost15State(mode)
}

func selectedAccountTerminalModeUsesPost15Status(mode string) bool {
	return mode == selectedAccountTerminalModeContinuityPost15Status ||
		mode == selectedAccountTerminalModeContinuityPost1525Status ||
		mode == selectedAccountTerminalModeContinuityPollPost15
}

func selectedAccountTerminalModeUsesPost15State(mode string) bool {
	return mode == selectedAccountTerminalModeContinuityPost15State ||
		mode == selectedAccountTerminalModeMinimalPost15State ||
		mode == selectedAccountTerminalModeMinimalPollPost15State ||
		mode == selectedAccountTerminalModeMinimalPollPost15StateDrain ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePrototype ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePost25Status ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A
}

func selectedAccountTerminalModeUsesPost25Status(mode string) bool {
	return mode == selectedAccountTerminalModeContinuityPost1525Status ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePost25Status ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A
}

func selectedAccountTerminalModeUsesPost1ACapture(mode string) bool {
	return mode == selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A
}

func selectedAccountTerminalModeMarksDeferredUnmatchedTerminal(mode string) bool {
	return mode == selectedAccountTerminalModeMinimalPost15State
}

func selectedAccountTerminalModeUsesPreTerminalPollStatus(mode string) bool {
	return mode == selectedAccountTerminalModeContinuityPollPost15 ||
		mode == selectedAccountTerminalModeMinimalPollPost15State ||
		mode == selectedAccountTerminalModeMinimalPollPost15StateDrain ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePrototype ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePost25Status ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A
}

func selectedAccountTerminalModeDrainsContinuation(mode string) bool {
	return mode == selectedAccountTerminalModeMinimalPollPost15StateDrain
}

func selectedAccountTerminalModeUsesKindPrototype(mode string) bool {
	return mode == selectedAccountTerminalModePrototype ||
		mode == selectedAccountTerminalModeMinimalPollPost15StatePrototype
}

func capturedExchangeIncludesClientID(exchange forcedCapturedExchange, id uint16) bool {
	for _, frame := range exchange.allClientFrames() {
		if frame.id == id {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) pendingActivityEndpointShouldYieldToApplicationChallenge(exchange forcedCapturedExchange, payload []byte) bool {
	if s.conn == nil || !capturedAllZeroBytes(payload) || capturedExchangeIncludesServerID(exchange, 0x1c) {
		return false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x10 {
			continue
		}
		if !capturedClientFrameMatches(frame, 0x10, frame.context, payload) {
			continue
		}
		if capturedEndpointExchangeIncludesApplicationChallenge(s.conn, i) {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) delayEndpointBehindPendingLaunchSubtype(clientID uint16, serverFrames []capturedBAPFrame) bool {
	if clientID != 0x10 || len(serverFrames) == 0 {
		return false
	}
	for i := len(s.pendingForcedResponses) - 1; i >= 0; i-- {
		exchange := &s.pendingForcedResponses[i]
		if exchange.clientFrame.id != 0x2a || capturedTwoARequestSubtype(exchange.clientFrame.payload) != 0x03 {
			continue
		}
		exchange.serverFrames = append(exchange.serverFrames, serverFrames...)
		if s.eventIndex > exchange.endIndex {
			exchange.endIndex = s.eventIndex
		}
		return true
	}
	return false
}

func (s *captureReplaySession) endpointBypassesLaunchSubtype(clientID uint16, payload []byte) bool {
	return s.bypassLaunchSubtypeForEndpoint && clientID == 0x10 && capturedAllZeroBytes(payload)
}

func (s *captureReplaySession) dropPendingLaunchSubtypeExchanges() {
	if len(s.pendingForcedResponses) == 0 {
		return
	}
	out := s.pendingForcedResponses[:0]
	for _, exchange := range s.pendingForcedResponses {
		if exchange.clientFrame.id == 0x2a && capturedTwoARequestSubtype(exchange.clientFrame.payload) == 0x03 {
			s.rememberNonSelectedReusableResponsesFromFrames(exchange.serverFrames)
			continue
		}
		out = append(out, exchange)
	}
	s.pendingForcedResponses = out
}

func (s *captureReplaySession) dropPendingSelectedAccountExchanges() {
	if len(s.pendingForcedResponses) == 0 {
		return
	}
	out := s.pendingForcedResponses[:0]
	for _, exchange := range s.pendingForcedResponses {
		if capturedExchangeIncludesClientID(exchange, 0x08) {
			continue
		}
		out = append(out, exchange)
	}
	s.pendingForcedResponses = out
}

func (s *captureReplaySession) pendingForcedExchangeCanYieldToTimeline(exchange forcedCapturedExchange, clientID uint16, context uint32, payload []byte) bool {
	if exchange.endIndex <= 0 {
		if clientID == 0xab && capturedPendingResponsePrefersCurrentTimeline(clientID, payload) {
			return s.statusReportMatchIndex(context, payload) >= 0
		}
		return false
	}
	if !capturedPendingResponsePrefersCurrentTimeline(clientID, payload) {
		return false
	}
	if clientID == 0xab {
		matchIndex := s.statusReportMatchIndex(context, payload)
		return matchIndex >= 0 && (exchange.endIndex <= s.eventIndex || matchIndex < exchange.endIndex)
	}
	if exchange.endIndex > s.eventIndex {
		return s.timelineHasFutureClientMatchBefore(clientID, context, payload, exchange.endIndex)
	}
	return s.timelineHasFutureClientMatch(clientID, context, payload)
}

func capturedPendingResponsePrefersCurrentTimeline(clientID uint16, payload []byte) bool {
	if clientID == 0x2a && capturedTwoARequestSubtype(payload) == 0x03 {
		return true
	}
	return (clientID == 0x0a && capturedZeroAToken(payload) == 0x02be) || clientID == 0xab
}

func (s *captureReplaySession) timelineHasFutureClientMatch(clientID uint16, context uint32, payload []byte) bool {
	return s.timelineHasFutureClientMatchBefore(clientID, context, payload, len(s.conn.events))
}

func (s *captureReplaySession) timelineHasFutureClientMatchBefore(clientID uint16, context uint32, payload []byte, before int) bool {
	if s.conn == nil {
		return false
	}
	if before > len(s.conn.events) {
		before = len(s.conn.events)
	}
	for i := s.eventIndex; i < before; i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if s.timelineSearchStopsAtIndex(clientID, payload, i) {
			return false
		}
		if capturedClientFrameMatches(frame, clientID, context, payload) {
			return true
		}
	}
	return false
}

func (s *captureReplaySession) selectedAccount15ResponseBurstMismatch(clientID uint16, index int, livePayload []byte) bool {
	if clientID != 0x08 || s.conn == nil || index < 0 || index >= len(s.conn.events) {
		return false
	}
	if capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	frame := s.conn.events[index]
	if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
		return false
	}
	if capturedSelectedAccount15ResponseBurstPayloadsMatch(frame.payload, livePayload) {
		return false
	}
	serverFrames, _ := capturedImmediateServerFrames(s.conn, index+1)
	return len(serverFrames) > 0
}

func (s *captureReplaySession) consumeSelectedAccountLiveRequestAsCapturedNoResponse30(context uint32, livePayload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || !s.selectedAccountPromoted25 {
		return nil, false
	}
	liveKind := capturedSelectedAccountRequestKind(livePayload)
	switch liveKind {
	case 0x15:
		if !s.selectedAccountAllow15As30 {
			return nil, false
		}
	case 0x0f:
		if !s.selectedAccountAllow0FAs30 {
			return nil, false
		}
	default:
		return nil, false
	}

	matchIndex := -1
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if !frame.isEncrypted() {
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		if capturedSelectedAccountRequestKind(frame.payload) != 0x30 {
			return nil, false
		}
		matchIndex = i
		break
	}
	if matchIndex < 0 {
		return nil, false
	}

	serverFrames, endIndex := capturedImmediateServerFrames(s.conn, matchIndex+1)
	if len(serverFrames) != 0 {
		return nil, false
	}

	matchedFrame := s.conn.events[matchIndex]
	s.noteCapturedClientContext(matchedFrame, context, livePayload)
	s.eventIndex = endIndex
	s.syncServerIndexToEventIndex(s.eventIndex)
	s.selectedAccountPromoted30 = true
	slog.Info("bap capture replay selected-account consumed live request as captured no-response 0x30",
		"captured_event_index", matchIndex,
		"new_event_index", s.eventIndex,
		"captured_context", matchedFrame.context,
		"live_context", context,
		"live_request_kind", liveKind,
		"captured_payload_len", len(matchedFrame.payload),
		"live_payload_len", len(livePayload),
	)
	return nil, true
}

func (s *captureReplaySession) consumeSelectedAccountLiveRequestAsCapturedNoResponse11(context uint32, livePayload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil || !s.selectedAccountPromoted25 || !s.selectedAccountAllow15As11 {
		return nil, false
	}
	if capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return nil, false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen > 4 {
		return nil, false
	}

	matchIndex := -1
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if !frame.isEncrypted() {
			continue
		}
		if frame.id != 0x08 {
			return nil, false
		}
		if capturedSelectedAccountRequestKind(frame.payload) != 0x11 {
			return nil, false
		}
		matchIndex = i
		break
	}
	if matchIndex < 0 {
		return nil, false
	}

	serverFrames, endIndex := capturedImmediateServerFrames(s.conn, matchIndex+1)
	if len(serverFrames) != 0 {
		return nil, false
	}

	matchedFrame := s.conn.events[matchIndex]
	s.noteCapturedClientContext(matchedFrame, context, livePayload)
	s.eventIndex = endIndex
	s.syncServerIndexToEventIndex(s.eventIndex)
	slog.Info("bap capture replay selected-account consumed live 0x15 as captured no-response 0x11",
		"captured_event_index", matchIndex,
		"new_event_index", s.eventIndex,
		"captured_context", matchedFrame.context,
		"live_context", context,
		"live_body_len", liveBodyLen,
		"captured_payload_len", len(matchedFrame.payload),
		"live_payload_len", len(livePayload),
	)
	return nil, true
}

func (s *captureReplaySession) pastActivityPromotionFrames(matchIndex int, already []capturedBAPFrame) []capturedBAPFrame {
	if s.conn == nil || s.activityEndpointEnd <= 0 || matchIndex <= s.activityEndpointEnd {
		return nil
	}
	alreadyByKey := make(map[capturedReplayFrameKey]bool, len(already))
	for _, frame := range already {
		alreadyByKey[capturedReplayKeyForFrame(frame)] = true
	}
	var out []capturedBAPFrame
	for i := s.activityEndpointEnd; i < matchIndex && i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "server_to_client" || !s.capturedServerFramePromotesFromPastActivityWindow(frame) {
			continue
		}
		key := capturedReplayKeyForFrame(frame)
		if alreadyByKey[key] {
			continue
		}
		if s.promotedServerFrameAlreadySent(frame) {
			continue
		}
		out = append(out, frame)
	}
	return out
}

func (s *captureReplaySession) markPastActivityPromotionFrames(frames []capturedBAPFrame) {
	s.markPromotedServerFrames(frames)
}

func (s *captureReplaySession) markPromotedServerFrames(frames []capturedBAPFrame) {
	for _, frame := range frames {
		if !s.capturedServerFrameCanPromoteAcrossSkippedClient(frame) {
			continue
		}
		if s.pastPromotionSent == nil {
			s.pastPromotionSent = make(map[capturedReplayFrameKey]bool)
		}
		s.pastPromotionSent[capturedReplayKeyForFrame(frame)] = true
	}
}

func (s *captureReplaySession) promotedServerFrameAlreadySent(frame capturedBAPFrame) bool {
	if s.pastPromotionSent == nil {
		return false
	}
	return s.pastPromotionSent[capturedReplayKeyForFrame(frame)]
}

func (s *captureReplaySession) suppressPreActivityLaunchCompletionFrames(clientID uint16, matchIndex int, frames []capturedBAPFrame) []capturedBAPFrame {
	if s.preservePreActivityLaunchCompletionRecords {
		return frames
	}
	if clientID != 0x0a || s.activityEndpointEnd != 0 || !s.capturedLaunchCompletionRequestAtIndex(matchIndex) {
		return frames
	}
	out := make([]capturedBAPFrame, 0, len(frames))
	for _, frame := range frames {
		if frame.id == 0x7b {
			continue
		}
		out = append(out, frame)
	}
	return out
}

func (s *captureReplaySession) deferZeroLiveNoPeerEndpointLaunchRecords(clientID uint16, livePayload []byte, matchedFrame capturedBAPFrame, frames []capturedBAPFrame) []capturedBAPFrame {
	if !s.preservePreActivityLaunchCompletionRecords || !s.endpointBypassesLaunchSubtype(clientID, livePayload) || len(frames) == 0 {
		return frames
	}
	if len(livePayload) == 0 || !capturedAllZeroBytes(livePayload) || len(matchedFrame.payload) == 0 || capturedAllZeroBytes(matchedFrame.payload) {
		return frames
	}
	crossOrder, ok := s.firstOtherConnectionClientOrderAfter(matchedFrame.frameOrder)
	if !ok {
		return frames
	}

	out := make([]capturedBAPFrame, 0, len(frames))
	deferred := make([]capturedBAPFrame, 0, len(frames))
	for _, frame := range frames {
		if noPeerEndpointLaunchTailFrame(frame) && frame.frameOrder > crossOrder {
			deferred = append(deferred, frame)
			continue
		}
		out = append(out, frame)
	}
	if len(deferred) == 0 {
		return frames
	}

	s.pendingEndpointLaunchTail = append(s.pendingEndpointLaunchTail, deferred...)
	slog.Info("bap capture replay deferred zero-live no-peer endpoint launch records",
		"captured_context", matchedFrame.context,
		"captured_payload", hex.EncodeToString(matchedFrame.payload),
		"live_payload", hex.EncodeToString(livePayload),
		"cross_connection_order", crossOrder,
		"immediate_frame_count", len(out),
		"deferred_frame_count", len(deferred),
	)
	return out
}

func (s *captureReplaySession) deferNoPeerEndpointLaunchTailFrames(clientID uint16, payload []byte, frames []capturedBAPFrame) []capturedBAPFrame {
	if !s.suppressLaunchSkippedPromotion || !s.endpointBypassesLaunchSubtype(clientID, payload) || len(frames) == 0 {
		return frames
	}
	if s.preservePreActivityLaunchCompletionRecords {
		return frames
	}
	out := make([]capturedBAPFrame, 0, len(frames))
	var deferred []capturedBAPFrame
	seenEndpoint := false
	for _, frame := range frames {
		if frame.id == 0x11 {
			seenEndpoint = true
			out = append(out, frame)
			continue
		}
		if seenEndpoint && noPeerEndpointLaunchTailFrame(frame) {
			deferred = append(deferred, frame)
			continue
		}
		out = append(out, frame)
	}
	if len(deferred) > 0 {
		s.pendingEndpointLaunchTail = append(s.pendingEndpointLaunchTail, deferred...)
	}
	return out
}

func (s *captureReplaySession) deferEndpointLaunchTailAfterCrossConnectionStart(clientID uint16, payload []byte, matchedFrame capturedBAPFrame, frames []capturedBAPFrame) []capturedBAPFrame {
	if clientID != 0x10 || len(frames) == 0 || s.capture == nil || s.conn == nil || matchedFrame.frameOrder <= 0 {
		return frames
	}
	crossOrder, ok := s.firstOtherConnectionClientOrderAfter(matchedFrame.frameOrder)
	if !ok {
		return frames
	}

	out := make([]capturedBAPFrame, 0, len(frames))
	var deferred []capturedBAPFrame
	for _, frame := range frames {
		if frame.frameOrder > crossOrder && noPeerEndpointLaunchTailFrame(frame) {
			deferred = append(deferred, frame)
			continue
		}
		out = append(out, frame)
	}
	if len(deferred) == 0 {
		return frames
	}
	s.pendingEndpointLaunchTail = append(s.pendingEndpointLaunchTail, deferred...)
	slog.Info("bap capture replay deferred endpoint launch tail after cross-connection start",
		"connection_index", s.conn.index,
		"matched_order", matchedFrame.frameOrder,
		"cross_connection_order", crossOrder,
		"immediate_frame_count", len(out),
		"deferred_frame_count", len(deferred),
	)
	return out
}

func (s *captureReplaySession) firstOtherConnectionClientOrderAfter(order int) (int, bool) {
	if s.capture == nil || s.conn == nil || order <= 0 {
		return 0, false
	}
	best := 0
	for i := range s.capture.connections {
		conn := &s.capture.connections[i]
		if conn.index == s.conn.index {
			continue
		}
		for _, frame := range conn.events {
			if frame.direction != "client_to_server" || frame.frameOrder <= order {
				continue
			}
			if best == 0 || frame.frameOrder < best {
				best = frame.frameOrder
			}
		}
	}
	if best == 0 {
		return 0, false
	}
	return best, true
}

func (s *captureReplaySession) queueFutureNoPeerEndpointLaunchTailFrames() {
	if !s.suppressLaunchSkippedPromotion || s.conn == nil || len(s.pendingEndpointLaunchTail) > 0 {
		return
	}
	endpointIndex := -1
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id == 0x10 {
			endpointIndex = i
			break
		}
	}
	if endpointIndex < 0 {
		return
	}

	var tail []capturedBAPFrame
	seenEndpointStatus := false
	for i := endpointIndex + 1; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction == "client_to_server" {
			break
		}
		if frame.direction != "server_to_client" || !frame.isEncrypted() {
			continue
		}
		if frame.id == 0x11 {
			seenEndpointStatus = true
			continue
		}
		if !seenEndpointStatus {
			continue
		}
		if !noPeerEndpointLaunchTailFrame(frame) {
			break
		}
		tail = append(tail, frame)
	}
	if len(tail) > 0 {
		s.pendingEndpointLaunchTail = append(s.pendingEndpointLaunchTail, tail...)
	}
}

func (s *captureReplaySession) takeDeferredEndpointLaunchTailFrames(clientID uint16, payload []byte) []capturedBAPFrame {
	if len(s.pendingEndpointLaunchTail) == 0 {
		return nil
	}
	release := false
	if clientID == 0x2a && capturedTwoARequestSubtype(payload) == 0x03 {
		release = true
	}
	if clientID == 0x0a && capturedZeroAToken(payload) == 0x02be {
		release = true
	}
	if !release {
		return nil
	}
	frames := s.pendingEndpointLaunchTail
	s.pendingEndpointLaunchTail = nil
	return frames
}

func (s *captureReplaySession) takeDeferredEndpointLaunchTailFramesForTimer() []capturedBAPFrame {
	if len(s.pendingEndpointLaunchTail) == 0 {
		return nil
	}
	frames := s.pendingEndpointLaunchTail
	s.pendingEndpointLaunchTail = nil
	return frames
}

func noPeerEndpointLaunchTailFrame(frame capturedBAPFrame) bool {
	switch frame.id {
	case 0x7b, 0x12d:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) capturedLaunchCompletionRequestAtIndex(index int) bool {
	if s.conn == nil || index < 0 || index >= len(s.conn.events) {
		return false
	}
	frame := s.conn.events[index]
	if frame.direction != "client_to_server" || frame.id != 0x0a || capturedZeroAToken(frame.payload) != 0x02be {
		return false
	}
	for i := index - 1; i >= 0; i-- {
		prev := s.conn.events[i]
		if prev.direction != "client_to_server" || !prev.isEncrypted() {
			continue
		}
		return prev.id == 0x2a && capturedTwoARequestSubtype(prev.payload) == 0x01
	}
	return false
}

func (s *captureReplaySession) futureLaunchPromotionFrames(clientID uint16, payload []byte) []capturedBAPFrame {
	if s.conn == nil || s.suppressLaunchSubtypePromotion || clientID != 0x2a || capturedTwoARequestSubtype(payload) != 0x03 {
		return nil
	}
	stop := -1
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id == 0x10 {
			stop = i
			break
		}
	}
	if stop <= s.eventIndex {
		return nil
	}
	promoted, _ := s.skippedTimelineResponsePlan(s.eventIndex, stop, true)
	if len(promoted) == 0 {
		return nil
	}
	s.eventIndex = stop
	s.launchPromotionStoppedAtEndpoint = true
	return promoted
}

func (s *captureReplaySession) capturedServerFramePromotesFromPastActivityWindow(frame capturedBAPFrame) bool {
	if s.suppressActivityStatePromotion && frame.id == 0x12d {
		return false
	}
	return frame.id == 0x12d && capturedServerFrameCanPromoteAcrossSkippedClient(frame)
}

func capturedReplayKeyForFrame(frame capturedBAPFrame) capturedReplayFrameKey {
	return capturedReplayFrameKey{
		id:          frame.id,
		context:     frame.context,
		frameOrder:  frame.frameOrder,
		frameOffset: frame.frameOffset,
		inputOrder:  frame.inputOrder,
	}
}

func (s *captureReplaySession) rewriteCapturedServerFrames(frames []capturedBAPFrame) []capturedBAPFrame {
	return s.rewriteCapturedServerFramesForClient(frames, 0, nil, nil)
}

func (s *captureReplaySession) rewriteCapturedServerFramesForClient(frames []capturedBAPFrame, clientID uint16, capturedPayload, livePayload []byte) []capturedBAPFrame {
	frames = s.filterSelectedAccountTerminalMismatchFrames(frames, clientID, capturedPayload, livePayload)
	frames = s.filterSelectedAccountFirst25StatusFrames(frames, clientID, capturedPayload, livePayload)
	out := make([]capturedBAPFrame, 0, len(frames))
	for _, frame := range frames {
		rewritten, ok := s.rewriteCapturedServerFrame(frame)
		if !ok && clientID == 0x08 && frame.id == 0x09 {
			rewritten, ok = frame, true
		}
		if ok {
			rewritten = annotateSelectedAccountReplayFrame(rewritten, clientID, capturedPayload, livePayload)
			out = append(out, rewritten)
		}
	}
	if clientID == 0x08 {
		out = s.renumberSelectedAccountFrames(out)
	}
	return out
}

func (s *captureReplaySession) filterSelectedAccountFirst25StatusFrames(frames []capturedBAPFrame, clientID uint16, capturedPayload, livePayload []byte) []capturedBAPFrame {
	if !s.selectedAccountDropFirst25Status || s.selectedAccountDroppedFirst25 || clientID != 0x08 {
		return frames
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x25 || capturedSelectedAccountRequestKind(livePayload) != 0x25 {
		return frames
	}
	out := make([]capturedBAPFrame, 0, len(frames))
	dropped := false
	for _, frame := range frames {
		if !dropped && frame.id == 0x09 {
			if kind, ok := capturedSelectedAccountResponseKind(frame.payload); ok && kind == 0x05 {
				dropped = true
				continue
			}
		}
		out = append(out, frame)
	}
	if !dropped {
		return frames
	}
	s.selectedAccountDroppedFirst25 = true
	slog.Info("bap capture replay selected-account dropped first 0x25 status row",
		"captured_request_kind", capturedSelectedAccountRequestKind(capturedPayload),
		"live_request_kind", capturedSelectedAccountRequestKind(livePayload),
		"frame_count_before", len(frames),
		"frame_count_after", len(out),
	)
	return out
}

func (s *captureReplaySession) filterSelectedAccountTerminalMismatchFrames(frames []capturedBAPFrame, clientID uint16, capturedPayload, livePayload []byte) []capturedBAPFrame {
	if !capturedSelectedAccountTerminalMismatch(capturedPayload, livePayload) || clientID != 0x08 {
		return frames
	}
	switch s.selectedAccountTerminalMode {
	case selectedAccountTerminalModeDefer:
		return nil
	case selectedAccountTerminalModeMinimal, selectedAccountTerminalModeMinimalPost15State, selectedAccountTerminalModeMinimalPollPost15State, selectedAccountTerminalModeMinimalPollPost15StatePost25Status, selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A:
		if frame, ok := s.minimalSelectedAccountTerminalFrame(livePayload); ok {
			return []capturedBAPFrame{frame}
		}
		return nil
	case selectedAccountTerminalModeStatus:
		if frame, ok := terminalSelectedAccountStatusFrame(frames, livePayload); ok {
			return []capturedBAPFrame{frame}
		}
		if frame, ok := s.minimalSelectedAccountTerminalFrame(livePayload); ok {
			return []capturedBAPFrame{frame}
		}
		return nil
	case selectedAccountTerminalModeFirst:
		for _, frame := range frames {
			if frame.id == 0x09 {
				return []capturedBAPFrame{frame}
			}
		}
		return nil
	case selectedAccountTerminalModeDrop0B:
		out := make([]capturedBAPFrame, 0, len(frames))
		for _, frame := range frames {
			if kind, ok := capturedSelectedAccountResponseKind(frame.payload); ok && kind == 0x0b {
				continue
			}
			out = append(out, frame)
		}
		return out
	default:
		return frames
	}
}

func (s *captureReplaySession) minimalSelectedAccountTerminalFrame(livePayload []byte) (capturedBAPFrame, bool) {
	if s.conn != nil {
		for _, frame := range s.conn.events {
			if frame.direction != "server_to_client" || !frame.isEncrypted() || frame.id != 0x09 {
				continue
			}
			if kind, ok := capturedSelectedAccountResponseKind(frame.payload); !ok || kind != 0x05 {
				continue
			}
			if len(frame.payload) == 23 {
				return frame, true
			}
		}
	}
	return minimalSelectedAccountStatusFrame(livePayload)
}

func terminalSelectedAccountStatusFrame(frames []capturedBAPFrame, livePayload []byte) (capturedBAPFrame, bool) {
	token := capturedSelectedAccountServiceTokenFromPayload(livePayload)
	if len(token) != 8 {
		return capturedBAPFrame{}, false
	}
	for _, frame := range frames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if !ok {
			continue
		}
		if len(body) < 6 {
			continue
		}
		body = body[len(body)-6:]
		payload := make([]byte, 0, 17+len(body))
		payload = append(payload, 0x01)
		payload = append(payload, token...)
		payload = append(payload, 0x00, 0x00, 0x00, 0x05)
		payload = append(payload, 0x00, 0x00, 0x00, byte(len(body)))
		payload = append(payload, body...)
		return capturedBAPFrame{
			direction: "server_to_client",
			frameKind: frame.frameKind,
			id:        0x09,
			payload:   payload,
		}, true
	}
	return capturedBAPFrame{}, false
}

func minimalSelectedAccountStatusFrame(livePayload []byte) (capturedBAPFrame, bool) {
	token := capturedSelectedAccountServiceTokenFromPayload(livePayload)
	if len(token) != 8 {
		return capturedBAPFrame{}, false
	}
	payload := make([]byte, 0, 23)
	payload = append(payload, 0x01)
	payload = append(payload, token...)
	payload = append(payload,
		0x00, 0x00, 0x00, 0x05,
		0x00, 0x00, 0x00, 0x06,
		0x00, 0x00, 0x00, 0x00,
		0x15, 0x80,
	)
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x09,
		payload:   payload,
	}, true
}

func annotateSelectedAccountReplayFrame(frame capturedBAPFrame, clientID uint16, capturedPayload, livePayload []byte) capturedBAPFrame {
	if clientID != 0x08 || frame.id != 0x09 || len(capturedPayload) == 0 {
		return frame
	}
	if len(frame.selectedAccountCapturedRequest) != 0 {
		return frame
	}
	frame.selectedAccountCapturedRequest = append([]byte(nil), capturedPayload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), livePayload...)
	return frame
}

func annotateSelectedAccountReplayFrames(frames []capturedBAPFrame, clientID uint16, capturedPayload, livePayload []byte) []capturedBAPFrame {
	out := make([]capturedBAPFrame, 0, len(frames))
	for _, frame := range frames {
		out = append(out, annotateSelectedAccountReplayFrame(frame, clientID, capturedPayload, livePayload))
	}
	return out
}

func capturedClientFramesEqual(a, b capturedBAPFrame) bool {
	return a.id == b.id &&
		a.context == b.context &&
		a.frameKind == b.frameKind &&
		a.frameOrder == b.frameOrder &&
		a.frameOffset == b.frameOffset &&
		bytes.Equal(a.payload, b.payload)
}

func capturedTimelinePromotesSkippedAckServerFrames(conn *capturedBAPConnection, start, end int, clientID uint16, payload []byte) bool {
	if conn == nil || start >= end || clientID != 0x0a || capturedZeroAToken(payload) != 0x02be {
		return false
	}
	if start < 0 {
		start = 0
	}
	if end > len(conn.events) {
		end = len(conn.events)
	}
	for i := start; i < end; i++ {
		frame := conn.events[i]
		if frame.direction == "client_to_server" && frame.id == 0x0c {
			return true
		}
	}
	return false
}

func capturedTimelineDelaysEndpointBehindSkippedLaunchSubtype(clientID uint16, skippedResponseExchanges []forcedCapturedExchange) (int, bool) {
	if len(skippedResponseExchanges) == 0 || clientID != 0x10 {
		return -1, false
	}
	for i := len(skippedResponseExchanges) - 1; i >= 0; i-- {
		frame := skippedResponseExchanges[i].clientFrame
		if frame.id == 0x2a && capturedTwoARequestSubtype(frame.payload) == 0x03 {
			return i, true
		}
	}
	return -1, false
}

func capturedExchangeIncludesServerID(exchange forcedCapturedExchange, id uint16) bool {
	for _, frame := range exchange.serverFrames {
		if frame.id == id {
			return true
		}
	}
	return false
}

func capturedPromotesSkippedServerFrames(clientID uint16, payload []byte) bool {
	return clientID == 0x2a && capturedTwoARequestSubtype(payload) == 0x03
}

func (s *captureReplaySession) clientPromotesSkippedServerFrames(clientID uint16, payload []byte) bool {
	return !s.suppressLaunchSubtypePromotion && capturedPromotesSkippedServerFrames(clientID, payload)
}

func (s *captureReplaySession) statusReportPromotesSkippedServerFrames(clientID uint16) bool {
	return clientID == 0xab && !s.suppressStatusReportPromotion && s.postActivityStatusReportPromotesSkippedServerFrames()
}

func (s *captureReplaySession) postActivityStatusReportPromotesSkippedServerFrames() bool {
	return s.activityEndpointEnd > 0 && s.eventIndex >= s.activityEndpointEnd
}

func capturedClientSearchStopsAt(clientID uint16, payload []byte, frame capturedBAPFrame) bool {
	switch clientID {
	case 0x0a:
		if capturedZeroAToken(payload) == 0x02be {
			if frame.id == clientID {
				if capturedZeroAPayloadsMatch(frame.payload, payload) {
					return false
				}
				return !capturedZeroARequestCanReorderBefore02BE(frame.payload)
			}
			switch frame.id {
			case 0x0c, 0xab, 0xfa:
				return false
			default:
				return true
			}
		}
	case 0xfa:
		if frame.id == clientID {
			return false
		}
		return frame.id != 0xfa
	case 0xab:
		// 0xab is an opportunistic protobuf-like status report in the
		// captured Tower flow. Do not let it jump over pending launch
		// bootstrap requests such as 0x17, 0x2a, 0x0c, or 0x10; doing so
		// consumes the later captured 0xab and skips the activity-endpoint
		// handoff.
		if frame.id == clientID {
			return false
		}
		return frame.id != 0xfa
	case 0x08:
		if !capturedSelectedAccountFallbackAllowed(payload) || frame.id != clientID {
			return false
		}
		return !capturedSelectedAccountPayloadsMatch(frame.payload, payload)
	case 0x2a:
		if capturedTwoARequestSubtype(payload) == 0x01 {
			return capturedSubtypeOneSearchStopsAtLaunchBootstrap(frame)
		}
	}
	return false
}

func capturedZeroARequestCanReorderBefore02BE(payload []byte) bool {
	switch capturedZeroAToken(payload) {
	case 0x00cd:
		return true
	default:
		return false
	}
}

func capturedSubtypeOneSearchStopsAtLaunchBootstrap(frame capturedBAPFrame) bool {
	switch frame.id {
	case 0x17, 0x0c, 0x10:
		return true
	case 0x2a:
		return capturedTwoARequestSubtype(frame.payload) == 0x03
	default:
		return false
	}
}

func capturedClientFrameMatches(frame capturedBAPFrame, clientID uint16, context uint32, payload []byte) bool {
	if frame.id != clientID {
		return false
	}
	if !capturedClientPayloadsMatch(clientID, frame.payload, payload) {
		return false
	}
	if frame.context == context {
		return true
	}
	if capturedBAPResponseID(clientID) == 0 {
		return true
	}
	if !capturedResponseUsesClientContext(clientID) {
		return true
	}
	if clientID == 0x0a && (len(frame.payload) > 0 || len(payload) > 0) {
		return capturedZeroAPayloadsMatch(frame.payload, payload)
	}
	if capturedClientAllowsPayloadContextShift(clientID, frame.payload, payload) {
		return true
	}
	if len(frame.payload) > 0 || len(payload) > 0 {
		return bytes.Equal(frame.payload, payload)
	}
	return capturedClientAllowsEmptyPayloadContextShift(clientID)
}

func capturedClientPayloadsMatch(clientID uint16, capturedPayload, livePayload []byte) bool {
	switch clientID {
	case 0x0a:
		return capturedZeroAPayloadsMatch(capturedPayload, livePayload)
	case 0x08:
		return capturedSelectedAccountPayloadsMatch(capturedPayload, livePayload)
	default:
		return true
	}
}

func capturedSelectedAccountPayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 16 {
		return bytes.Equal(capturedPayload, livePayload)
	}
	if len(livePayload) < 16 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != capturedSelectedAccountRequestKind(livePayload) {
		return false
	}
	if capturedSelectedAccountContentKeyedPayload(capturedPayload) || capturedSelectedAccountContentKeyedPayload(livePayload) {
		if capturedSelectedAccountRequestKind(capturedPayload) == 0x06 {
			return capturedSelectedAccount06PayloadsMatch(capturedPayload, livePayload)
		}
		if capturedSelectedAccountRequestKind(capturedPayload) == 0x25 {
			return capturedSelectedAccount25PayloadsMatch(capturedPayload, livePayload)
		}
		return capturedSelectedAccountNormalizedPayloadsMatch(capturedPayload, livePayload)
	}
	if capturedSelectedAccountRequestKind(capturedPayload) == 0x03 {
		return capturedSelectedAccountSetupPayloadsMatch(capturedPayload, livePayload)
	}
	if capturedSelectedAccountRequestKind(capturedPayload) == 0x0e || capturedSelectedAccountRequestKind(livePayload) == 0x0e {
		if len(capturedPayload) != len(livePayload) {
			return false
		}
		return bytes.Equal(capturedPayload[8:], livePayload[8:])
	}
	if capturedSelectedAccountRequestKind(capturedPayload) == 0x25 || capturedSelectedAccountRequestKind(livePayload) == 0x25 {
		return capturedSelectedAccount25PayloadsMatch(capturedPayload, livePayload)
	}
	return bytes.Equal(capturedPayload[8:16], livePayload[8:16])
}

func capturedSelectedAccountContentKeyedPayload(payload []byte) bool {
	switch capturedSelectedAccountRequestKind(payload) {
	case 0x06, 0x0e, 0x11, 0x13, 0x24, 0x25, 0x30:
		return true
	default:
		return false
	}
}

func capturedSelectedAccountNormalizedPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedNormalized, ok := capturedSelectedAccountNormalizedRequestPayload(capturedPayload)
	if !ok {
		return false
	}
	liveNormalized, ok := capturedSelectedAccountNormalizedRequestPayload(livePayload)
	if !ok {
		return false
	}
	return bytes.Equal(capturedNormalized, liveNormalized)
}

func capturedSelectedAccountNormalizedRequestPayload(payload []byte) ([]byte, bool) {
	if len(payload) < 17 {
		return nil, false
	}
	kind := capturedSelectedAccountRequestKind(payload)
	if !capturedSelectedAccountContentKeyedPayload(payload) {
		return nil, false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok {
		return nil, false
	}
	out := append([]byte(nil), payload...)
	clear(out[:8])
	if kind == 0x25 && bodyLen < 16 {
		return append([]byte(nil), payload[8:17]...), true
	}
	if kind == 0x25 {
		bodyStart := 17
		clear(out[bodyStart+8 : bodyStart+16])
	}
	return out, true
}

func capturedSelectedAccountSetupPayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) != len(livePayload) || len(capturedPayload) < 17 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != capturedBodyLen {
		return false
	}
	return len(capturedPayload) == 17+capturedBodyLen+4 &&
		len(livePayload) == 17+liveBodyLen+4 &&
		bytes.Equal(capturedPayload[17+capturedBodyLen:], livePayload[17+liveBodyLen:])
}

func capturedSelectedAccount25PayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 17 || len(livePayload) < 17 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x25 || capturedSelectedAccountRequestKind(livePayload) != 0x25 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return bytes.Equal(capturedPayload[8:16], livePayload[8:16])
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != capturedBodyLen {
		return bytes.Equal(capturedPayload[8:16], livePayload[8:16])
	}
	capturedBodyEnd := 17 + capturedBodyLen
	liveBodyEnd := 17 + liveBodyLen
	if capturedBodyLen < 16 {
		return true
	}
	capturedBody := capturedSelectedAccount25NormalizedBody(capturedPayload[17:capturedBodyEnd])
	liveBody := capturedSelectedAccount25NormalizedBody(livePayload[17:liveBodyEnd])
	return bytes.Equal(capturedBody, liveBody) &&
		bytes.Equal(capturedPayload[capturedBodyEnd:], livePayload[liveBodyEnd:])
}

func capturedSelectedAccount25NormalizedBody(body []byte) []byte {
	out := append([]byte(nil), body...)
	for _, span := range [][2]int{
		{8, 16},
		{526, 535},
		{562, 576},
		{981, 990},
		{1279, 1292},
		{1303, 1307},
		{1307, 1311},
	} {
		start, end := span[0], span[1]
		if start >= len(out) {
			continue
		}
		if end > len(out) {
			end = len(out)
		}
		clear(out[start:end])
	}
	return out
}

func capturedSelectedAccount25PostProbePayloadsMatch(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccount25PayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if len(capturedPayload) < 17 || len(livePayload) < 17 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x25 || capturedSelectedAccountRequestKind(livePayload) != 0x25 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != capturedBodyLen || capturedBodyLen < 16 {
		return false
	}
	capturedBodyEnd := 17 + capturedBodyLen
	liveBodyEnd := 17 + liveBodyLen
	if !bytes.Equal(capturedPayload[21:25], livePayload[21:25]) {
		return false
	}
	return bytes.Equal(capturedPayload[33:capturedBodyEnd], livePayload[33:liveBodyEnd]) &&
		bytes.Equal(capturedPayload[capturedBodyEnd:], livePayload[liveBodyEnd:])
}

func capturedSelectedAccountPayloadsExactlyMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 8 || len(livePayload) < 8 || len(capturedPayload) != len(livePayload) {
		return false
	}
	return bytes.Equal(capturedPayload[8:], livePayload[8:])
}

func selectedAccountFuturePayloadsCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountPayloadsExactlyMatch(capturedPayload, livePayload) {
		return true
	}
	if len(capturedPayload) < 17 || len(livePayload) < 17 || len(capturedPayload) != len(livePayload) {
		return false
	}
	capturedKind := capturedSelectedAccountRequestKind(capturedPayload)
	if capturedKind != capturedSelectedAccountRequestKind(livePayload) {
		return false
	}
	switch capturedKind {
	case 0x15:
		return selectedAccount15FuturePayloadsCompatible(capturedPayload, livePayload)
	case 0x25:
		return capturedSelectedAccount25PostProbePayloadsMatch(capturedPayload, livePayload)
	default:
		return capturedSelectedAccountPayloadsMatch(capturedPayload, livePayload)
	}
}

func selectedAccount15FuturePayloadsCompatible(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x15 || capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	if len(capturedPayload) < 17 || len(livePayload) < 17 || len(capturedPayload) != len(livePayload) {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != bodyLen {
		return false
	}
	bodyStart := 17
	bodyEnd := bodyStart + bodyLen
	if bodyLen >= 4 {
		if !bytes.Equal(capturedPayload[bodyStart+4:bodyEnd], livePayload[bodyStart+4:bodyEnd]) {
			return false
		}
	} else if !bytes.Equal(capturedPayload[bodyStart:bodyEnd], livePayload[bodyStart:bodyEnd]) {
		return false
	}
	return selectedAccountTrailingSelectorCompatible(capturedPayload[bodyEnd:], livePayload[bodyEnd:])
}

func selectedAccountTrailingSelectorCompatible(capturedTrailer, liveTrailer []byte) bool {
	if bytes.Equal(capturedTrailer, liveTrailer) {
		return true
	}
	if len(capturedTrailer) != 4 || len(liveTrailer) != 4 {
		return false
	}
	return capturedTrailer[0] == 0 && liveTrailer[0] == 0 && bytes.Equal(capturedTrailer[2:], liveTrailer[2:])
}

func capturedSelectedAccount15ResponseBurstPayloadsMatch(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccountPayloadsExactlyMatch(capturedPayload, livePayload) {
		return true
	}
	if len(capturedPayload) < 21 || len(livePayload) < 21 || len(capturedPayload) != len(livePayload) {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x15 || capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	bodyLen := int(binary.BigEndian.Uint32(capturedPayload[13:17]))
	bodyStart := 17
	bodyEnd := bodyStart + bodyLen
	trailerEnd := bodyEnd + 4
	if bodyLen < 4 || trailerEnd != len(capturedPayload) {
		return false
	}
	capturedSelector := binary.BigEndian.Uint32(capturedPayload[bodyStart : bodyStart+4])
	liveSelector := binary.BigEndian.Uint32(livePayload[bodyStart : bodyStart+4])
	if capturedSelector > 1 || liveSelector > 1 {
		return false
	}
	capturedBody := capturedSelectedAccount15ResponseBurstNormalizedBody(capturedPayload[bodyStart:bodyEnd])
	liveBody := capturedSelectedAccount15ResponseBurstNormalizedBody(livePayload[bodyStart:bodyEnd])
	if !bytes.Equal(capturedBody[4:], liveBody[4:]) {
		return false
	}
	capturedTrailer := capturedPayload[bodyEnd:trailerEnd]
	liveTrailer := livePayload[bodyEnd:trailerEnd]
	return bytes.Equal(capturedTrailer, liveTrailer) ||
		(len(capturedTrailer) == 4 && len(liveTrailer) == 4 && bytes.Equal(capturedTrailer[1:], liveTrailer[1:]))
}

func capturedSelectedAccount15ResponseBurstNormalizedBody(body []byte) []byte {
	out := append([]byte(nil), body...)
	// The 171-byte activity-host request changes only in these bitstream spans
	// between clean launches of the same character. They contain runtime/session
	// identity values; the bytes between them remain stable and continue to
	// distinguish this response-bearing branch from unrelated kind-0x15 rows.
	for _, span := range [][2]int{
		{5, 8},
		{10, 13},
		{18, 24},
		{40, 55},
		{133, 142},
		{149, 158},
		{165, 171},
	} {
		start, end := span[0], span[1]
		if start >= len(out) {
			continue
		}
		if end > len(out) {
			end = len(out)
		}
		clear(out[start:end])
	}
	return out
}

func capturedSelectedAccount15PostProbePayloadsMatch(capturedPayload, livePayload []byte) bool {
	if capturedSelectedAccount15ResponseBurstPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if len(capturedPayload) < 21 || len(livePayload) < 21 || len(capturedPayload) != len(livePayload) {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x15 || capturedSelectedAccountRequestKind(livePayload) != 0x15 {
		return false
	}
	if !bytes.Equal(capturedPayload[8:17], livePayload[8:17]) {
		return false
	}
	capturedBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(capturedPayload)
	if !ok {
		return false
	}
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok || liveBodyLen != capturedBodyLen || capturedBodyLen < 4 {
		return false
	}
	capturedBodyEnd := 17 + capturedBodyLen
	liveBodyEnd := 17 + liveBodyLen
	if capturedBodyEnd+4 != len(capturedPayload) || liveBodyEnd+4 != len(livePayload) {
		return false
	}
	return bytes.Equal(capturedPayload[21:capturedBodyEnd], livePayload[21:liveBodyEnd]) &&
		bytes.Equal(capturedPayload[capturedBodyEnd:], livePayload[liveBodyEnd:])
}

func capturedSelectedAccountTerminalPayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) != len(livePayload) || len(capturedPayload) < 24 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x0e || capturedSelectedAccountRequestKind(livePayload) != 0x0e {
		return false
	}
	return bytes.Equal(capturedPayload[8:24], livePayload[8:24])
}

func capturedSelectedAccountTerminalPayloadsExactlyMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) != len(livePayload) || len(capturedPayload) < 24 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x0e || capturedSelectedAccountRequestKind(livePayload) != 0x0e {
		return false
	}
	return bytes.Equal(capturedPayload[8:], livePayload[8:])
}

func capturedSelectedAccountTerminalMismatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) != len(livePayload) || len(capturedPayload) == 0 {
		return false
	}
	if capturedSelectedAccountRequestKind(capturedPayload) != 0x0e || capturedSelectedAccountRequestKind(livePayload) != 0x0e {
		return false
	}
	return !capturedSelectedAccountPayloadsMatch(capturedPayload, livePayload)
}

func capturedSelectedAccountRequestBody(payload []byte) ([]byte, bool) {
	if len(payload) < 17 {
		return nil, false
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	bodyStart := 17
	bodyEnd := bodyStart + 4 + bodyLen
	if bodyEnd > len(payload) {
		return nil, false
	}
	return payload[bodyStart:bodyEnd], true
}

func capturedSelectedAccountRequestDeclaredBodyLen(payload []byte) (int, bool) {
	if len(payload) < 17 {
		return 0, false
	}
	bodyLen64 := uint64(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen64 > uint64(len(payload)-17) {
		return 0, false
	}
	return int(bodyLen64), true
}

func capturedSelectedAccountResponseKind(payload []byte) (uint32, bool) {
	if len(payload) < 13 || payload[0] != 0x01 {
		return 0, false
	}
	return binary.BigEndian.Uint32(payload[9:13]), true
}

func capturedSelectedAccountResponseBody(payload []byte, wantKind uint32) ([]byte, bool) {
	if len(payload) < 17 || payload[0] != 0x01 {
		return nil, false
	}
	kind := binary.BigEndian.Uint32(payload[9:13])
	if kind != wantKind {
		return nil, false
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 || 17+bodyLen > len(payload) {
		return nil, false
	}
	return payload[17 : 17+bodyLen], true
}

func capturedSelectedAccountResponseBodyRange(payload []byte) (uint32, int, int, bool) {
	if len(payload) < 17 || payload[0] != 0x01 {
		return 0, 0, 0, false
	}
	kind := binary.BigEndian.Uint32(payload[9:13])
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	bodyStart := 17
	bodyEnd := bodyStart + bodyLen
	if bodyLen < 0 || bodyEnd > len(payload) {
		return 0, 0, 0, false
	}
	return kind, bodyStart, bodyEnd, true
}

func capturedReplayRequestKeyForFrame(frame capturedBAPFrame) capturedReplayRequestKey {
	return capturedReplayRequestKeyFor(frame.id, frame.payload)
}

func capturedReplayRequestKeyFor(clientID uint16, payload []byte) capturedReplayRequestKey {
	key := capturedReplayRequestKey{id: clientID, payloadLen: -1}
	if clientID == 0x08 {
		key.payloadLen = len(payload)
		key.token = capturedSelectedAccountRequestSelector(payload)
		key.fingerprint = capturedSelectedAccountRequestFingerprint(payload)
		return key
	}
	if clientID != 0x0a {
		return key
	}
	token := capturedZeroAToken(payload)
	key.token = token
	switch token {
	case 0x02bd, 0x02be:
		key.payloadLen = len(payload)
	}
	return key
}

func (s *captureReplaySession) replayMissLogAttrs(clientID uint16, context uint32, payload []byte) []any {
	if s == nil || s.conn == nil {
		return nil
	}
	key := capturedReplayRequestKeyFor(clientID, payload)
	head := 0
	if s.indexedHeads != nil {
		head = s.indexedHeads[key]
	}
	exchanges := s.conn.exchangeIndex[key]
	return []any{
		"payload_len", len(payload),
		"payload_sha256_8", payloadDigestPrefixHex(payload),
		"payload_head", payloadHeadHex(payload, 16),
		"replay_connection_index", s.conn.index,
		"replay_event_index", s.eventIndex,
		"replay_phase", s.conn.phaseAtEventIndex(s.eventIndex),
		"replay_key", key.String(),
		"replay_indexed_head", head,
		"replay_indexed_count", len(exchanges),
		"replay_next_clients", s.describeNextReplayClientFrames(8),
		"replay_candidate_clients", s.describeReplayCandidateFrames(key, head, clientID, context, payload, 8),
	}
}

func (k capturedReplayRequestKey) String() string {
	if k.fingerprint == "" {
		return fmt.Sprintf("id=0x%02x/token=0x%04x/len=%d", k.id, k.token, k.payloadLen)
	}
	return fmt.Sprintf("id=0x%02x/token=0x%04x/len=%d/fp=%s", k.id, k.token, k.payloadLen, k.fingerprint)
}

func (s *captureReplaySession) describeNextReplayClientFrames(limit int) string {
	if s == nil || s.conn == nil || limit <= 0 {
		return ""
	}
	var parts []string
	for i := s.eventIndex; i < len(s.conn.events) && len(parts) < limit; i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		parts = append(parts, describeReplayClientFrameAt(i, frame))
	}
	return strings.Join(parts, " -> ")
}

func (s *captureReplaySession) describeReplayCandidateFrames(key capturedReplayRequestKey, head int, clientID uint16, context uint32, payload []byte, limit int) string {
	if s == nil || s.conn == nil || limit <= 0 {
		return ""
	}
	exchanges := s.conn.exchangeIndex[key]
	if head < 0 {
		head = 0
	}
	var parts []string
	phase := s.conn.phaseAtEventIndex(s.eventIndex)
	for i := head; i < len(exchanges) && len(parts) < limit; i++ {
		indexed := exchanges[i]
		frame := indexed.exchange.clientFrame
		reach := s.timelineSearchCanReach(clientID, payload, indexed.eventIndex)
		match := capturedClientFrameMatches(frame, clientID, context, payload)
		parts = append(parts, fmt.Sprintf(
			"#%d{%s phase=%d current_phase=%d reach=%t match=%t}",
			i,
			describeReplayClientFrameAt(indexed.eventIndex, frame),
			indexed.phase,
			phase,
			reach,
			match,
		))
	}
	return strings.Join(parts, " ")
}

func describeReplayClientFrameAt(index int, frame capturedBAPFrame) string {
	token := uint16(0)
	fingerprint := ""
	switch frame.id {
	case 0x0a:
		token = capturedZeroAToken(frame.payload)
	case 0x08:
		token = capturedSelectedAccountRequestSelector(frame.payload)
		fingerprint = capturedSelectedAccountRequestFingerprint(frame.payload)
	}
	if fingerprint != "" {
		return fmt.Sprintf(
			"idx=%d/id=0x%02x/ctx=%d/token=0x%04x/len=%d/fp=%s/order=%d",
			index,
			frame.id,
			frame.context,
			token,
			len(frame.payload),
			fingerprint,
			frame.frameOrder,
		)
	}
	return fmt.Sprintf(
		"idx=%d/id=0x%02x/ctx=%d/token=0x%04x/len=%d/order=%d",
		index,
		frame.id,
		frame.context,
		token,
		len(frame.payload),
		frame.frameOrder,
	)
}

func capturedSelectedAccountRequestSelector(payload []byte) uint16 {
	if len(payload) < 14 {
		return 0
	}
	return binary.BigEndian.Uint16(payload[12:14])
}

func capturedSelectedAccountRequestFingerprint(payload []byte) string {
	normalized, ok := capturedSelectedAccountNormalizedRequestPayload(payload)
	if !ok {
		return ""
	}
	return payloadDigestPrefixHex(normalized)
}

func capturedSelectedAccountServiceTokenFromPayload(payload []byte) []byte {
	if len(payload) < 8 {
		return nil
	}
	return append([]byte(nil), payload[:8]...)
}

func selectedAccountRequestLogAttrs(id uint16, payload []byte) []any {
	if id != 0x08 || len(payload) < 17 {
		return nil
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 {
		return nil
	}
	bodyStart := 17
	bodyEnd := bodyStart + bodyLen
	if bodyEnd > len(payload) {
		bodyEnd = len(payload)
	}
	trailer := payload[bodyEnd:]
	return []any{
		"selected_account_token", hex.EncodeToString(payload[:8]),
		"selected_account_variant", payload[8],
		"selected_account_request_kind", binary.BigEndian.Uint32(payload[9:13]),
		"selected_account_declared_len", bodyLen,
		"selected_account_body_head", payloadHeadHex(payload[bodyStart:bodyEnd], 16),
		"selected_account_body_tail", payloadTailHex(payload[bodyStart:bodyEnd], 16),
		"selected_account_trailer", hex.EncodeToString(trailer),
	}
}

func selectedAccountResponseLogAttrs(id uint16, payload []byte) []any {
	if id != 0x09 || len(payload) < 17 || payload[0] != 0x01 {
		return nil
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 {
		return nil
	}
	bodyStart := 17
	bodyEnd := bodyStart + bodyLen
	if bodyEnd > len(payload) {
		bodyEnd = len(payload)
	}
	return []any{
		"selected_account_token", hex.EncodeToString(payload[1:9]),
		"selected_account_variant", payload[0],
		"selected_account_response_kind", binary.BigEndian.Uint32(payload[9:13]),
		"selected_account_body_len", bodyLen,
		"selected_account_body_head", payloadHeadHex(payload[bodyStart:bodyEnd], 16),
		"selected_account_body_tail", payloadTailHex(payload[bodyStart:bodyEnd], 16),
	}
}

func selectedAccountReplayRequestLogAttrs(frame capturedBAPFrame) []any {
	if frame.id != 0x09 || len(frame.selectedAccountCapturedRequest) == 0 {
		return nil
	}
	attrs := []any{
		"selected_account_replay_request_len_equal", len(frame.selectedAccountCapturedRequest) == len(frame.selectedAccountLiveRequest),
		"selected_account_replay_request_kind_equal", capturedSelectedAccountRequestKind(frame.selectedAccountCapturedRequest) == capturedSelectedAccountRequestKind(frame.selectedAccountLiveRequest),
	}
	attrs = appendSelectedAccountReplayRequestLogAttrs(attrs, "selected_account_replay_captured_request", frame.selectedAccountCapturedRequest)
	attrs = appendSelectedAccountReplayRequestLogAttrs(attrs, "selected_account_replay_live_request", frame.selectedAccountLiveRequest)
	return attrs
}

func appendSelectedAccountReplayRequestLogAttrs(attrs []any, prefix string, payload []byte) []any {
	attrs = append(attrs,
		prefix+"_len", len(payload),
		prefix+"_head", payloadHeadHex(payload, 16),
		prefix+"_tail", payloadTailHex(payload, 16),
	)
	if len(payload) < 17 {
		return attrs
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	bodyStart := 17
	bodyEnd := bodyStart + bodyLen
	if bodyEnd > len(payload) {
		bodyEnd = len(payload)
	}
	if bodyEnd < bodyStart {
		bodyEnd = bodyStart
	}
	return append(attrs,
		prefix+"_token", hex.EncodeToString(payload[:8]),
		prefix+"_variant", payload[8],
		prefix+"_kind", binary.BigEndian.Uint32(payload[9:13]),
		prefix+"_declared_len", bodyLen,
		prefix+"_body_len", bodyEnd-bodyStart,
		prefix+"_body_head", payloadHeadHex(payload[bodyStart:bodyEnd], 16),
		prefix+"_body_tail", payloadTailHex(payload[bodyStart:bodyEnd], 16),
	)
}

func capturedSelectedAccountRequestKind(payload []byte) byte {
	if len(payload) < 13 {
		return 0
	}
	return payload[12]
}

func capturedZeroAToken(payload []byte) uint16 {
	if len(payload) < 2 {
		return 0
	}
	return binary.BigEndian.Uint16(payload[:2])
}

func capturedZeroAPayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 2 || len(livePayload) < 2 {
		return bytes.Equal(capturedPayload, livePayload)
	}
	capturedToken := capturedZeroAToken(capturedPayload)
	liveToken := capturedZeroAToken(livePayload)
	if capturedToken != liveToken {
		return false
	}
	switch capturedToken {
	case 0x02bd, 0x02be:
		return len(capturedPayload) == len(livePayload)
	default:
		return true
	}
}

func capturedClientAllowsEmptyPayloadContextShift(clientID uint16) bool {
	switch clientID {
	case 0x20, 0xfa:
		return true
	default:
		return false
	}
}

func capturedClientAllowsPayloadContextShift(clientID uint16, capturedPayload, livePayload []byte) bool {
	switch clientID {
	case 0x0c:
		return accountRootKeyPayloadsMatch(capturedPayload, livePayload)
	case 0x17:
		return len(capturedPayload) == identityLookupRequestLen &&
			len(livePayload) == identityLookupRequestLen &&
			bytes.Equal(capturedPayload[:4], livePayload[:4])
	case 0x10:
		return len(capturedPayload) == 8 && len(livePayload) == 8
	case 0x2a:
		return capturedTwoARequestSubtype(capturedPayload) != 0 &&
			capturedTwoARequestSubtype(capturedPayload) == capturedTwoARequestSubtype(livePayload)
	default:
		return false
	}
}

func accountRootKeyPayloadsMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) != len(livePayload) {
		return false
	}
	if bytes.Equal(capturedPayload, livePayload) {
		return true
	}
	return bytes.Equal(normalizedAccountRootKeyPayload(capturedPayload), normalizedAccountRootKeyPayload(livePayload))
}

func normalizedAccountRootKeyPayload(payload []byte) []byte {
	out := append([]byte(nil), payload...)
	for offset := 0; offset+8 <= len(out); offset++ {
		if out[offset] != 0x40 || out[offset+1] != 0x00 {
			continue
		}
		clear(out[offset+2 : offset+8])
		offset += 7
	}
	return out
}

func capturedTwoARequestSubtype(payload []byte) byte {
	if len(payload) < 4 || payload[0] != 0x08 || payload[2] != 0x10 {
		return 0
	}
	return payload[3]
}

func capturedTwoBStatusSubtype(payload []byte) byte {
	if len(payload) < 4 || binary.BigEndian.Uint16(payload[:2]) != 0x00c8 || payload[2] != 0x08 {
		return 0
	}
	value, _, ok := protoReadVarint(payload, 3)
	if !ok || value == 0 || value > 0xff {
		return 0
	}
	return byte(value)
}

func (s *captureReplaySession) selectedAccountServiceToken() ([]byte, bool) {
	if token, ok := capturedSelectedAccountServiceToken(s.conn); ok {
		return token, true
	}
	if s.capture == nil {
		return nil, false
	}
	for i := range s.capture.connections {
		token, ok := capturedSelectedAccountServiceToken(&s.capture.connections[i])
		if ok {
			return token, true
		}
	}
	return nil, false
}

func (s *captureReplaySession) noteCapturedSelectedAccountServiceToken() {
	token, ok := capturedSelectedAccountServiceToken(s.conn)
	if !ok {
		return
	}
	s.selectedAccountCapturedServiceToken = token
}

func (s *captureReplaySession) noteLiveSelectedAccountServiceToken(clientID uint16, payload []byte) {
	if clientID != 0x08 || len(payload) < 8 {
		return
	}
	token := capturedSelectedAccountServiceTokenFromPayload(payload)
	if len(token) != 8 || capturedAllZeroBytes(token) {
		return
	}
	s.selectedAccountLiveServiceToken = token
	if len(s.selectedAccountCapturedServiceToken) == 0 {
		if captured, ok := s.selectedAccountServiceToken(); ok {
			s.selectedAccountCapturedServiceToken = captured
		}
	}
}

func (s *captureReplaySession) noteLiveSelectedAccountSetupRequest(clientID uint16, payload []byte) {
	if clientID != 0x08 || capturedSelectedAccountRequestKind(payload) != 0x03 {
		return
	}
	if len(s.selectedAccountLiveSetupRequest) == 0 {
		s.selectedAccountLiveSetupRequest = append([]byte(nil), payload...)
	}
	if len(s.selectedAccountCapturedSetupRequest) == 0 {
		if captured, ok := s.selectedAccountSetupRequest(); ok {
			s.selectedAccountCapturedSetupRequest = captured
		}
	}
}

func (s *captureReplaySession) noteLiveAccountIdentity(clientID uint16, payload []byte) {
	if len(s.liveAccountIdentity) != 0 {
		return
	}
	if identity, ok := liveAccountIdentityFromClientPayload(clientID, payload); ok {
		s.liveAccountIdentity = append([]byte(nil), identity...)
	}
	if len(s.capturedAccountIdentity) == 0 {
		if captured, ok := s.accountIdentity(); ok {
			s.capturedAccountIdentity = captured
		}
	}
}

func (s *captureReplaySession) selectedAccountSetupRequest() ([]byte, bool) {
	if request, ok := capturedSelectedAccountSetupRequest(s.conn); ok {
		return request, true
	}
	if s.capture == nil {
		return nil, false
	}
	for i := range s.capture.connections {
		request, ok := capturedSelectedAccountSetupRequest(&s.capture.connections[i])
		if ok {
			return request, true
		}
	}
	return nil, false
}

func (s *captureReplaySession) accountIdentity() ([]byte, bool) {
	if len(s.capturedAccountIdentity) == 6 && !capturedAllZeroBytes(s.capturedAccountIdentity) {
		return append([]byte(nil), s.capturedAccountIdentity...), true
	}
	if identity, ok := capturedAccountIdentityFromSetupRequest(s.selectedAccountCapturedSetupRequest); ok {
		return identity, true
	}
	if request, ok := s.selectedAccountSetupRequest(); ok {
		if identity, ok := capturedAccountIdentityFromSetupRequest(request); ok {
			return identity, true
		}
	}
	if s.conn != nil {
		if identity, ok := capturedAccountIdentityFromConnection(s.conn); ok {
			return identity, true
		}
	}
	if s.capture == nil {
		return nil, false
	}
	for i := range s.capture.connections {
		if identity, ok := capturedAccountIdentityFromConnection(&s.capture.connections[i]); ok {
			return identity, true
		}
	}
	return nil, false
}

func (s *captureReplaySession) accountIdentityRewritePair() ([]byte, []byte, bool) {
	captured, ok := s.accountIdentity()
	if !ok {
		return nil, nil, false
	}
	live, ok := s.liveAccountIdentityForRewrite()
	if !ok {
		return nil, nil, false
	}
	if len(live) != len(captured) || len(live) != 6 || bytes.Equal(captured, live) || capturedAllZeroBytes(captured) {
		return nil, nil, false
	}
	return captured, live, true
}

func (s *captureReplaySession) liveAccountIdentityForRewrite() ([]byte, bool) {
	live := s.liveAccountIdentity
	if len(live) == 0 {
		if identity, ok := liveAccountIdentityFromSetupRequest(s.selectedAccountLiveSetupRequest); ok {
			live = identity
		}
	}
	if len(live) != 6 {
		return nil, false
	}
	return append([]byte(nil), live...), true
}

func (s *captureReplaySession) accountRootKeyRewritePair(id uint16, payload []byte) ([]byte, []byte, bool) {
	live, ok := s.liveAccountIdentityForRewrite()
	if !ok || !capturedAllZeroBytes(live) {
		return nil, nil, false
	}
	captured, ok := capturedAccountRootIdentityFromPayload(payload, id == 0x0b && generatedCompletionResponseToken(payload) == 0x01f7)
	if !ok || capturedAllZeroBytes(captured) || bytes.Equal(captured, live) {
		return nil, nil, false
	}
	return captured, live, true
}

type captureReplayIdentityRewritePair struct {
	captured []byte
	live     []byte
}

func (s *captureReplaySession) resourceIdentityRewritePairs(id uint16, payload []byte, includeAccountRoot bool) []captureReplayIdentityRewritePair {
	var pairs []captureReplayIdentityRewritePair
	if captured, live, ok := s.accountIdentityRewritePair(); ok {
		pairs = appendUniqueCaptureReplayIdentityRewritePair(pairs, captured, live)
	}
	if includeAccountRoot && (id == 0x7b || id == 0x18) {
		if captured, live, ok := s.accountRootKeyRewritePair(id, payload); ok {
			pairs = appendUniqueCaptureReplayIdentityRewritePair(pairs, captured, live)
		}
	}
	return pairs
}

func appendUniqueCaptureReplayIdentityRewritePair(pairs []captureReplayIdentityRewritePair, captured, live []byte) []captureReplayIdentityRewritePair {
	for _, pair := range pairs {
		if bytes.Equal(pair.captured, captured) && bytes.Equal(pair.live, live) {
			return pairs
		}
	}
	return append(pairs, captureReplayIdentityRewritePair{captured: captured, live: live})
}

func (s *captureReplaySession) selectedAccountTokenRewritePair(frame capturedBAPFrame) ([]byte, []byte, bool) {
	if len(frame.selectedAccountCapturedRequest) >= 8 && len(frame.selectedAccountLiveRequest) >= 8 {
		captured := capturedSelectedAccountServiceTokenFromPayload(frame.selectedAccountCapturedRequest)
		live := capturedSelectedAccountServiceTokenFromPayload(frame.selectedAccountLiveRequest)
		if selectedAccountTokensCanRewrite(captured, live) {
			return captured, live, true
		}
	}
	if selectedAccountTokensCanRewrite(s.selectedAccountCapturedServiceToken, s.selectedAccountLiveServiceToken) {
		return s.selectedAccountCapturedServiceToken, s.selectedAccountLiveServiceToken, true
	}
	return nil, nil, false
}

func selectedAccountTokensCanRewrite(capturedToken, liveToken []byte) bool {
	return len(capturedToken) == 8 &&
		len(liveToken) == 8 &&
		!bytes.Equal(capturedToken, liveToken) &&
		!capturedAllZeroBytes(capturedToken) &&
		!capturedAllZeroBytes(liveToken)
}

func capturedSelectedAccountSetupRequest(conn *capturedBAPConnection) ([]byte, bool) {
	if conn == nil {
		return nil, false
	}
	for _, frame := range conn.clientFrames {
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x03 {
			continue
		}
		return append([]byte(nil), frame.payload...), true
	}
	return nil, false
}

func capturedAccountIdentityFromConnection(conn *capturedBAPConnection) ([]byte, bool) {
	if conn == nil {
		return nil, false
	}
	for _, frame := range conn.clientFrames {
		if identity, ok := liveAccountIdentityFromClientPayload(frame.id, frame.payload); ok && !capturedAllZeroBytes(identity) {
			return append([]byte(nil), identity...), true
		}
	}
	for _, frame := range conn.clientFrames {
		if identity, ok := capturedAccountIdentityFromSetupRequest(frame.payload); ok && !capturedAllZeroBytes(identity) {
			return identity, true
		}
	}
	return nil, false
}

func liveAccountIdentityFromClientPayload(clientID uint16, payload []byte) ([]byte, bool) {
	switch clientID {
	case 0x12e:
		if len(payload) < 32 {
			return nil, false
		}
		return append([]byte(nil), payload[26:32]...), true
	case 0x08:
		return liveAccountIdentityFromSetupRequest(payload)
	default:
		return nil, false
	}
}

func liveAccountIdentityFromSetupRequest(payload []byte) ([]byte, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x03 {
		return nil, false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || len(payload) < 17+bodyLen {
		return nil, false
	}
	body := payload[17 : 17+bodyLen]
	if len(body) < 0x16 {
		return nil, false
	}
	return append([]byte(nil), body[0x10:0x16]...), true
}

func capturedAccountIdentityFromSetupRequest(payload []byte) ([]byte, bool) {
	identity, ok := liveAccountIdentityFromSetupRequest(payload)
	if !ok || capturedAllZeroBytes(identity) {
		return nil, false
	}
	return identity, true
}

func capturedAccountRootIdentityFromPayload(payload []byte, allowBitPacked bool) ([]byte, bool) {
	if list, err := ParseResourceListPayload(payload); err == nil {
		if identity, ok := capturedAccountRootIdentityFromResourceList(list); ok {
			return identity, true
		}
	}
	for offset := 0; offset+8 <= len(payload); offset++ {
		key := binary.BigEndian.Uint64(payload[offset : offset+8])
		if identity, ok := capturedAccountRootIdentityFromKey(key); ok {
			return identity, true
		}
	}
	if allowBitPacked {
		return capturedAccountRootIdentityFromBitPackedPayload(payload)
	}
	return nil, false
}

func capturedAccountRootIdentityFromBitPackedPayload(payload []byte) ([]byte, bool) {
	totalBits := len(payload) * 8
	for bitOffset := 0; bitOffset+64 <= totalBits; bitOffset++ {
		var key uint64
		for i := 0; i < 64; i++ {
			key <<= 1
			if bitAt(payload, bitOffset+i) != 0 {
				key |= 1
			}
		}
		if identity, ok := capturedAccountRootIdentityFromKey(key); ok {
			return identity, true
		}
	}
	return nil, false
}

func generatedCompletionResponseToken(payload []byte) uint16 {
	if len(payload) < 4 || binary.BigEndian.Uint16(payload[:2]) != 0x00c8 {
		return 0
	}
	return binary.BigEndian.Uint16(payload[2:4])
}

func capturedAccountRootIdentityFromResourceList(list ResourceList) ([]byte, bool) {
	for _, parent := range list.Parents {
		if identity, ok := capturedAccountRootIdentityFromKey(parent.Key); ok {
			return identity, true
		}
		for _, child := range parent.Children {
			if identity, ok := capturedAccountRootIdentityFromKey(child.Key); ok {
				return identity, true
			}
		}
	}
	return nil, false
}

func capturedAccountRootIdentityFromKey(key uint64) ([]byte, bool) {
	if key>>48 != 0x4000 {
		return nil, false
	}
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], key)
	identity := encoded[2:]
	if capturedAllZeroBytes(identity) {
		return nil, false
	}
	return append([]byte(nil), identity...), true
}

func capturedSelectedAccountServiceToken(conn *capturedBAPConnection) ([]byte, bool) {
	if conn == nil {
		return nil, false
	}
	for _, frame := range conn.clientFrames {
		if frame.id != 0x08 || len(frame.payload) < 8 {
			continue
		}
		return append([]byte(nil), frame.payload[:8]...), true
	}
	return nil, false
}

func (s *captureReplaySession) noteCapturedClientContext(frame capturedBAPFrame, liveContext uint32, livePayload []byte) {
	if !capturedResponseUsesClientContext(frame.id) {
		return
	}
	replyID := capturedBAPResponseID(frame.id)
	if replyID == 0 {
		return
	}
	if s.contextRewrites == nil {
		s.contextRewrites = make(map[capturedResponseKey]uint32)
	}
	key := capturedResponseKey{id: replyID, context: frame.context}
	s.contextRewrites[key] = liveContext
	if frame.id == 0x10 && len(livePayload) == 8 && (!capturedAllZeroBytes(livePayload) || !s.preserveZeroActivityEndpointToken) {
		if s.activityEndpointTokens == nil {
			s.activityEndpointTokens = make(map[capturedResponseKey][]byte)
		}
		s.activityEndpointTokens[key] = append([]byte(nil), livePayload...)
	}
	if frame.id == 0x2a {
		if token, ok := protoRawVarintField(livePayload, 0, 0x18); ok {
			if s.twoAResponseTokens == nil {
				s.twoAResponseTokens = make(map[capturedResponseKey][]byte)
			}
			s.twoAResponseTokens[key] = token
		}
	}
}

func (s *captureReplaySession) rewriteCapturedServerFrame(frame capturedBAPFrame) (capturedBAPFrame, bool) {
	if len(s.contextRewrites) == 0 && len(s.activityEndpointTokens) == 0 && len(s.twoAResponseTokens) == 0 {
		return frame, !capturedServerResponseUsesClientContext(frame.id)
	}
	key := capturedResponseKey{id: frame.id, context: frame.context}
	if token, ok := s.activityEndpointTokens[key]; ok {
		frame = rewriteCapturedActivityEndpointToken(frame, token)
		delete(s.activityEndpointTokens, key)
	}
	if token, ok := s.twoAResponseTokens[key]; ok {
		frame = rewriteCapturedTwoBToken(frame, token)
		delete(s.twoAResponseTokens, key)
	}
	context, ok := s.contextRewrites[key]
	if !ok {
		return frame, !capturedServerResponseUsesClientContext(frame.id)
	}
	frame.context = context
	delete(s.contextRewrites, key)
	return frame, true
}

func rewriteCapturedActivityEndpointToken(frame capturedBAPFrame, token []byte) capturedBAPFrame {
	if frame.id != 0x11 || len(frame.payload) != 18 || len(token) != 8 || binary.BigEndian.Uint16(frame.payload[:2]) != 200 {
		return frame
	}
	frame.payload = append([]byte(nil), frame.payload...)
	frame.resource = nil
	copy(frame.payload[2:10], token)
	return frame
}

func capturedAllZeroBytes(payload []byte) bool {
	for _, b := range payload {
		if b != 0 {
			return false
		}
	}
	return true
}

func rewriteCapturedTwoBToken(frame capturedBAPFrame, token []byte) capturedBAPFrame {
	if frame.id != 0x2b || len(token) == 0 {
		return frame
	}
	payload, ok := replaceProtoRawVarintField(frame.payload, 2, 0x10, token)
	if !ok {
		return frame
	}
	frame.payload = payload
	frame.resource = nil
	return frame
}

func protoRawVarintField(payload []byte, offset int, wantTag byte) ([]byte, bool) {
	start, end, ok := protoRawVarintFieldBounds(payload, offset, wantTag)
	if !ok {
		return nil, false
	}
	return append([]byte(nil), payload[start:end]...), true
}

func replaceProtoRawVarintField(payload []byte, offset int, wantTag byte, raw []byte) ([]byte, bool) {
	start, end, ok := protoRawVarintFieldBounds(payload, offset, wantTag)
	if !ok {
		return nil, false
	}
	out := make([]byte, 0, len(payload)-(end-start)+len(raw))
	out = append(out, payload[:start]...)
	out = append(out, raw...)
	out = append(out, payload[end:]...)
	return out, true
}

func protoRawVarintFieldBounds(payload []byte, offset int, wantTag byte) (int, int, bool) {
	for i := offset; i < len(payload); {
		tag := payload[i]
		i++
		wireType := tag & 0x07
		valueStart := i
		switch wireType {
		case 0:
			for i < len(payload) {
				b := payload[i]
				i++
				if b&0x80 == 0 {
					if tag == wantTag {
						return valueStart, i, true
					}
					break
				}
			}
			if i > len(payload) {
				return 0, 0, false
			}
		case 1:
			i += 8
		case 2:
			length, next, ok := protoReadVarint(payload, i)
			if !ok {
				return 0, 0, false
			}
			i = next + int(length)
		case 5:
			i += 4
		default:
			return 0, 0, false
		}
		if i > len(payload) {
			return 0, 0, false
		}
	}
	return 0, 0, false
}

func protoReadVarint(payload []byte, offset int) (uint64, int, bool) {
	var value uint64
	for shift, i := uint(0), offset; i < len(payload) && shift < 64; shift, i = shift+7, i+1 {
		b := payload[i]
		value |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return value, i + 1, true
		}
	}
	return 0, offset, false
}

func capturedServerResponseUsesClientContext(serverID uint16) bool {
	switch serverID {
	case 0x07, 0x0b, 0x0d, 0x0f, 0x11, 0x13, 0x16, 0x18, 0x1a, 0x1f, 0x21, 0x2b, 0x7a, 0xfb, 0x12f:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) selectConnection(firstClientID uint16) {
	for i := range s.capture.connections {
		conn := &s.capture.connections[i]
		if conn.firstEncryptedClientID == firstClientID {
			s.conn = conn
			s.serverIndex = conn.firstEncryptedServerIndex()
			s.eventIndex = 0
			s.noteCapturedSelectedAccountServiceToken()
			return
		}
	}
	if len(s.capture.connections) > 0 {
		s.conn = &s.capture.connections[0]
		s.serverIndex = s.conn.firstEncryptedServerIndex()
		s.eventIndex = 0
		s.noteCapturedSelectedAccountServiceToken()
	}
}

func (s *captureReplaySession) selectConnectionForServerPort(port string) bool {
	return s.selectConnectionForServerPortOccurrence(port, 0)
}

func (s *captureReplaySession) selectConnectionForServerPortOccurrence(port string, occurrence int) bool {
	selected, ok := capturedConnectionIndexForServerPortOccurrence(s.capture.connections, port, occurrence)
	if !ok {
		return false
	}
	s.selectConnectionByIndex(selected)
	return true
}

func capturedConnectionIndexForServerPortOccurrence(connections []capturedBAPConnection, port string, occurrence int) (int, bool) {
	port = strings.TrimSpace(port)
	if port == "" {
		return -1, false
	}
	selected := -1
	seen := 0
	for i := range connections {
		conn := &connections[i]
		_, capturedPort, err := net.SplitHostPort(conn.server)
		if err != nil || capturedPort != port {
			continue
		}
		if occurrence < 0 {
			selected = i
			continue
		}
		if seen == occurrence {
			selected = i
			break
		}
		seen++
	}
	if selected < 0 {
		return -1, false
	}
	return selected, true
}

func (s *captureReplaySession) selectConnectionByIndex(index int) bool {
	if index < 0 || index >= len(s.capture.connections) {
		return false
	}
	s.conn = &s.capture.connections[index]
	s.serverIndex = s.conn.firstEncryptedServerIndex()
	s.eventIndex = 0
	s.noteCapturedSelectedAccountServiceToken()
	return true
}

func (s *captureReplaySession) selectedConnectionIndex() int {
	if s.conn == nil {
		return -1
	}
	return s.conn.index
}

func (c *capturedBAPConnection) firstEncryptedServerIndex() int {
	for i, frame := range c.serverFrames {
		if frame.isEncrypted() {
			return i
		}
	}
	return len(c.serverFrames)
}

func capturedBAPResponseID(clientID uint16) uint16 {
	switch clientID {
	case 0x06:
		return 0x07
	case 0x08:
		return 0x09
	case 0x0a:
		return 0x0b
	case 0x0c:
		return 0x0d
	case 0x0e:
		return 0x0f
	case 0x10:
		return 0x11
	case 0x12:
		return 0x13
	case 0x15:
		return 0x16
	case 0x17:
		return 0x18
	case 0x19:
		return 0x1a
	case 0x1e:
		return 0x1f
	case 0x20:
		return 0x21
	case 0x2a:
		return 0x2b
	case 0x79:
		return 0x7a
	case 0xfa:
		return 0xfb
	case 0x12e:
		return 0x12f
	default:
		return 0
	}
}

func capturedResponseUsesClientContext(clientID uint16) bool {
	switch clientID {
	case 0x08:
		return false
	default:
		return true
	}
}

func (s *Server) sendCaptureReplayClearResponse(conn net.Conn, remote string, state *bapConnState, clientID uint16) bool {
	frame, ok := state.replay.clearResponse(clientID)
	if !ok {
		slog.Info("bap capture replay clear miss", "remote", remote, "id", clientID, "name", bapMessageName(clientID))
		return false
	}
	payload, err := frame.wirePayload()
	if err != nil {
		slog.Warn("bap capture replay clear payload build failed", "remote", remote, "id", frame.id, "err", err)
		return false
	}
	reply := clearBAPMessage(frame.id, frame.context, payload)
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap capture replay clear write failed", "remote", remote, "id", frame.id, "err", err)
		return false
	}
	s.traceFrame(state, "server_to_client", 2, frame.id, frame.context, payload)
	state.recordServerMessage(frame.id)
	slog.Info("bap capture replay clear sent",
		"remote", remote,
		"id", frame.id,
		"name", bapMessageName(frame.id),
		"context", frame.context,
		"payload_len", len(payload),
		"payload_sha256_8", payloadDigestPrefixHex(payload),
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	return true
}

func (s *Server) sendCaptureReplayLoginResponse(conn net.Conn, remote string, state *bapConnState, context uint32) bool {
	frame, ok := state.replay.clearResponse(0x19)
	if !ok {
		slog.Info("bap capture replay clear miss", "remote", remote, "id", 0x19, "name", bapMessageName(0x19))
		return false
	}
	payload, err := frame.wirePayload()
	if err != nil {
		slog.Warn("bap capture replay login payload build failed", "remote", remote, "err", err)
		return false
	}
	crypto, cryptoOK, err := sessionCryptoFromLoginPayload(payload, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		slog.Warn("bap capture replay login crypto failed", "remote", remote, "err", err)
		return false
	}
	substituted := false
	rewrapped := false
	if !cryptoOK {
		rewrappedPayload, rewrappedCrypto, source, rewrapOK, err := state.replay.rewrappedLoginResponse(frame, retailBAPTokenKey, retailBAPTokenMACKey)
		if err != nil {
			slog.Warn("bap capture replay login rewrap failed", "remote", remote, "err", err)
			return false
		}
		if rewrapOK {
			slog.Info("bap capture replay login rewrapped captured record",
				"remote", remote,
				"selected_context", frame.context,
				"selected_payload_len", len(payload),
				"source", source,
			)
			payload = rewrappedPayload
			crypto = rewrappedCrypto
			rewrapped = true
		} else {
			fallbackFrame, fallbackPayload, fallbackCrypto, fallbackOK, err := state.replay.decryptableLoginResponse(retailBAPTokenKey, retailBAPTokenMACKey)
			if err != nil {
				slog.Warn("bap capture replay login fallback crypto failed", "remote", remote, "err", err)
				return false
			}
			if !fallbackOK {
				slog.Warn("bap capture replay login crypto unavailable", "remote", remote, "payload_len", len(payload))
				return false
			}
			slog.Info("bap capture replay login substituted decryptable record",
				"remote", remote,
				"selected_context", frame.context,
				"selected_payload_len", len(payload),
				"fallback_context", fallbackFrame.context,
				"fallback_payload_len", len(fallbackPayload),
			)
			frame = fallbackFrame
			payload = fallbackPayload
			crypto = fallbackCrypto
			substituted = true
		}
	}

	reply := clearBAPMessage(frame.id, context, payload)
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap capture replay clear write failed", "remote", remote, "id", frame.id, "err", err)
		return false
	}
	s.traceFrame(state, "server_to_client", 2, frame.id, context, payload)
	state.crypto = crypto
	state.cryptoReady = true
	state.recordServerMessage(frame.id)
	slog.Info("bap capture replay login sent",
		"remote", remote,
		"id", frame.id,
		"name", bapMessageName(frame.id),
		"context", context,
		"payload_len", len(payload),
		"payload_sha256_8", payloadDigestPrefixHex(payload),
		"substituted", substituted,
		"rewrapped", rewrapped,
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	return true
}

func clearBAPMessage(msgID uint16, context uint32, payload []byte) []byte {
	bodyLen := 6 + len(payload)
	out := make([]byte, 6+bodyLen)
	out[0] = 0x01
	out[1] = 0x02
	binary.BigEndian.PutUint32(out[2:6], uint32(bodyLen))
	binary.BigEndian.PutUint16(out[6:8], msgID)
	binary.BigEndian.PutUint32(out[8:12], context)
	copy(out[12:], payload)
	return out
}

func (s *Server) sendCaptureReplayEncryptedResponses(conn net.Conn, remote string, state *bapConnState, clientID uint16, context uint32, payload []byte) bool {
	if s.maybeHandleDemoVaultCapturedWeaponTransfer(conn, remote, state, clientID, context, payload) {
		return true
	}
	s.maybeSignalCaptureReplayActivityPrepReady(remote, state, clientID, context, payload)
	frames, ok := state.replay.framesForClient(clientID, context, payload)
	if !ok {
		logArgs := []any{
			"remote", remote,
			"id", clientID,
			"name", bapMessageName(clientID),
			"context", context,
		}
		logArgs = append(logArgs, state.replay.replayMissLogAttrs(clientID, context, payload)...)
		slog.Info("bap capture replay encrypted miss", logArgs...)
		return false
	}
	if len(frames) == 0 {
		slog.Info("bap capture replay encrypted deferred",
			"remote", remote,
			"id", clientID,
			"name", bapMessageName(clientID),
			"context", context,
		)
		s.maybeSendDemoVaultCapturedWeaponMarker(conn, remote, state, clientID, payload)
		return true
	}

	if delay := s.captureReplayLaunchSubtypeDelay(clientID, payload); delay > 0 {
		slog.Info("bap capture replay launch subtype delay",
			"remote", remote,
			"id", clientID,
			"name", bapMessageName(clientID),
			"context", context,
			"delay", delay.String(),
		)
		time.Sleep(delay)
	}

	paceActivityEndpoint := s.shouldPaceCaptureReplayActivityEndpoint(frames)
	frames = s.mergeCoordinatedEndpointLaunchTailForMainPoll(remote, state, clientID, payload, frames)
	if !s.sendCaptureReplayEncryptedFrameBatch(conn, remote, state, frames, paceActivityEndpoint, "client-response") {
		return false
	}
	s.maybeHandleDeferredEndpointLaunchTail(conn, remote, state, clientID, payload)
	s.maybeSendDemoVaultCapturedWeaponMarker(conn, remote, state, clientID, payload)
	return true
}

func (s *Server) maybeSignalCaptureReplayActivityPrepReady(remote string, state *bapConnState, clientID uint16, context uint32, payload []byte) {
	path := strings.TrimSpace(s.ReplaySelectedAccountActivityPrepReadyFile)
	if path == "" || state == nil || state.replay == nil {
		return
	}
	s.maybePublishCaptureReplayActivitySetup(remote, state, clientID, context, payload, path+".setup")
	if !state.replay.shouldSignalSelectedAccountActivityPrepReady(clientID, payload) {
		return
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		slog.Warn("bap capture replay activity-prep ready marker write failed",
			"remote", remote,
			"context", context,
			"path", path,
			"err", err,
		)
		return
	}
	state.replay.selectedAccountActivityPrepReadySignaled = true
	slog.Info("bap capture replay activity-prep ready marker published",
		"remote", remote,
		"context", context,
		"path", path,
		"request_kind", capturedSelectedAccountRequestKind(payload),
	)
}

// maybePublishCaptureReplayActivitySetup exposes the live selected-account
// setup to a separately running main BAP server. Captured activity-prep
// resources repeat identity from this request; replaying the captured handle
// makes the client reject the main-session update with 0x00ab NO CONNECTION.
// The sibling sidecar leaves the zero-byte semantic-ready marker unchanged.
func (s *Server) maybePublishCaptureReplayActivitySetup(remote string, state *bapConnState, clientID uint16, context uint32, payload []byte, path string) {
	if state == nil || state.replay == nil || state.replay.selectedAccountActivitySetupPublished ||
		clientID != 0x08 || capturedSelectedAccountRequestKind(payload) != 0x03 || len(payload) < 17 {
		return
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen != 238 || len(payload) < 17+bodyLen {
		return
	}
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		slog.Warn("bap capture replay activity setup sidecar write failed",
			"remote", remote,
			"context", context,
			"path", path,
			"err", err,
		)
		return
	}
	state.replay.selectedAccountActivitySetupPublished = true
	slog.Info("bap capture replay activity setup sidecar published",
		"remote", remote,
		"context", context,
		"path", path,
		"payload_len", len(payload),
	)
}

func (s *Server) sendCaptureReplayEncryptedFrameBatch(conn net.Conn, remote string, state *bapConnState, frames []capturedBAPFrame, pace bool, reason string) bool {
	var previousFrame *capturedBAPFrame
	delayPostTailSelectedAccount12 := false
	state.writeMu.Lock()
	defer state.writeMu.Unlock()
	for _, frame := range frames {
		if pace && previousFrame != nil {
			delay := s.captureReplayPacingDelay(*previousFrame, frame)
			if delay > 0 {
				slog.Info("bap capture replay pacing delay",
					"remote", remote,
					"previous_id", previousFrame.id,
					"previous_name", bapMessageName(previousFrame.id),
					"id", frame.id,
					"name", bapMessageName(frame.id),
					"delay", delay.String(),
				)
				time.Sleep(delay)
			}
		}
		payload, err := frame.wirePayload()
		if err != nil {
			slog.Warn("bap capture replay encrypted payload build failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
		if gateFile := s.captureReplaySelectedAccountJoinResponseGateFile(frame.id, payload); gateFile != "" {
			slog.Info("bap capture replay selected-account join response gate wait",
				"remote", remote,
				"id", frame.id,
				"name", bapMessageName(frame.id),
				"context", frame.context,
				"path", gateFile,
			)
			if err := waitForReplayFile(gateFile, 5*time.Second); err != nil {
				slog.Warn("bap capture replay selected-account join response gate wait failed",
					"remote", remote,
					"path", gateFile,
					"err", err,
				)
			}
		}
		if delay := s.captureReplaySelectedAccountJoinResponseDelay(frame.id, payload); delay > 0 {
			slog.Info("bap capture replay selected-account join response delay",
				"remote", remote,
				"id", frame.id,
				"name", bapMessageName(frame.id),
				"context", frame.context,
				"delay", delay.String(),
			)
			time.Sleep(delay)
		}
		if delay := s.captureReplaySelectedAccountFinalStatusDelay(frame.id, payload); delay > 0 {
			slog.Info("bap capture replay selected-account final status delay",
				"remote", remote,
				"id", frame.id,
				"name", bapMessageName(frame.id),
				"context", frame.context,
				"delay", delay.String(),
			)
			time.Sleep(delay)
		}
		if delayPostTailSelectedAccount12 {
			delayPostTailSelectedAccount12 = false
			if s.ReplaySelectedAccountPostTail12Delay > 0 {
				if kind, ok := capturedSelectedAccountResponseKind(payload); ok && kind == 0x12 {
					slog.Info("bap capture replay selected-account post-tail 0x12 delay",
						"remote", remote,
						"id", frame.id,
						"name", bapMessageName(frame.id),
						"context", frame.context,
						"delay", s.ReplaySelectedAccountPostTail12Delay.String(),
					)
					time.Sleep(s.ReplaySelectedAccountPostTail12Delay)
				}
			}
		}
		if s.suppressCaptureReplayPeerUDPFrame(frame.id, payload) {
			slog.Info("bap capture replay encrypted suppressed",
				"remote", remote,
				"id", frame.id,
				"name", bapMessageName(frame.id),
				"context", frame.context,
				"payload_len", len(payload),
				"payload_sha256_8", payloadDigestPrefixHex(payload),
				"reason", "demonware-peer-udp-endpoint",
			)
			continue
		}
		payload, rewrittenSelectedAccount := s.rewriteCaptureReplaySelectedAccountPayloads(state, frame, payload)
		payload, rewrittenResourceIdentity := s.rewriteCaptureReplayResourcePayloads(state, frame, payload)
		payload, rewrittenActivityEndpoint := s.rewriteCaptureReplayActivityEndpoint(frame.id, payload)
		payload, rewrittenPeerUDPEndpoint := s.rewriteCaptureReplayPeerUDPEndpoint(frame.id, payload)
		payload, rewrittenDemoVaultItemKind := s.rewriteDemoVaultCapturedWeaponItemKind(frame, payload)
		payload, rewrittenDemoCharacterItemKind := s.rewriteDemoCharacterItemKind(frame, payload)
		reply, err := encryptedBAPMessage(&state.crypto, frame.id, frame.context, payload)
		if err != nil {
			slog.Warn("bap capture replay encrypted build failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
		if _, err := conn.Write(reply); err != nil {
			slog.Warn("bap capture replay encrypted write failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
		s.traceFrame(state, "server_to_client", 1, frame.id, frame.context, payload)
		state.recordServerMessage(frame.id)
		state.noteCapturedServerFrame(frame)
		logArgs := []any{
			"remote", remote,
			"id", frame.id,
			"name", bapMessageName(frame.id),
			"context", frame.context,
			"payload_len", len(payload),
			"payload_sha256_8", payloadDigestPrefixHex(payload),
			"payload_head", payloadHeadHex(payload, 16),
			"payload_tail", payloadTailHex(payload, 16),
			"selected_account_rewritten", rewrittenSelectedAccount,
			"resource_identity_rewritten", rewrittenResourceIdentity,
			"activity_endpoint_rewritten", rewrittenActivityEndpoint,
			"peer_udp_endpoint_rewritten", rewrittenPeerUDPEndpoint,
			"demo_vault_item_kind_rewritten", rewrittenDemoVaultItemKind,
			"demo_vault_item_kind", s.ReplayDemoVaultItemKindOverride,
			"demo_character_item_kind_rewritten", rewrittenDemoCharacterItemKind,
			"demo_character_item_key", fmt.Sprintf("0x%016x", s.ReplayDemoCharacterItemTargetKey),
			"demo_character_item_source_kind", fmt.Sprintf("0x%04x", s.ReplayDemoCharacterItemSourceKind),
			"demo_character_item_kind", fmt.Sprintf("0x%04x", s.ReplayDemoCharacterItemKindOverride),
			"demo_character_item_rewrite_mode", s.ReplayDemoCharacterItemRewriteMode,
			"send_reason", reason,
			"bytes", len(reply),
			"hex", hex.EncodeToString(reply),
		}
		logArgs = append(logArgs, selectedAccountResponseLogAttrs(frame.id, payload)...)
		logArgs = append(logArgs, selectedAccountReplayRequestLogAttrs(frame)...)
		slog.Info("bap capture replay encrypted sent", logArgs...)
		if s.maybeReleaseCoordinatedEndpointLaunchTailAfterActivityFrame(remote, state, frame, payload) {
			delayPostTailSelectedAccount12 = true
		}
		frameCopy := frame
		previousFrame = &frameCopy
	}
	return true
}

func (s *Server) rewriteCaptureReplaySelectedAccountPayloads(state *bapConnState, frame capturedBAPFrame, payload []byte) ([]byte, bool) {
	rewrittenSelectedAccount := false
	if state != nil && state.replay != nil {
		// The Mars launch branch supplies request ordering the current client
		// accepts, while a sibling locally authoritative patrol capture supplies
		// the coherent patrol state body. Substitute that body before the usual
		// token, request-span, and captured-to-live identity projection runs.
		if rewrittenPayload, rewritten := state.replay.rewriteReplayPatrolActivityStateCarrier(payload, s.ReplayActivityAuthorityOverride); rewritten {
			payload = rewrittenPayload
			rewrittenSelectedAccount = true
			responseKind, bodyStart, bodyEnd, _ := capturedSelectedAccountResponseBodyRange(payload)
			slog.Info("bap capture replay substituted patrol activity state carrier",
				"target", s.ReplayActivityAuthorityOverride,
				"response_kind", fmt.Sprintf("0x%02x", responseKind),
				"body_bytes", bodyEnd-bodyStart,
			)
		}
		state.replay.noteSelectedAccountMerged171RequestPair(frame)
		if rewrittenPayload, rewritten := state.replay.rewriteCaptureReplaySelectedAccountTokens(frame, payload); rewritten {
			payload = rewrittenPayload
			rewrittenSelectedAccount = true
		}
	}
	if rewrittenPayload, rewritten := rewriteCaptureReplaySelectedAccountPayload(frame.id, payload, frame.selectedAccountCapturedRequest, frame.selectedAccountLiveRequest, s.ReplaySelectedAccountRewriteMode); rewritten {
		payload = rewrittenPayload
		rewrittenSelectedAccount = true
	}
	if selectedAccountRewriteModeUsesRequestSpans(s.ReplaySelectedAccountRewriteMode) {
		if state != nil && state.replay != nil {
			rewrittenPayload, rewritten := state.replay.rewriteCaptureReplaySelectedAccountMerged171Mirrors(frame.id, payload)
			if rewritten {
				payload = rewrittenPayload
				rewrittenSelectedAccount = true
			}
		}
		rewrittenPayload, rewritten := rewriteCaptureReplaySelectedAccountSetupDerivedPayload(frame.id, payload, frame.selectedAccountCapturedRequest, frame.selectedAccountLiveRequest)
		if rewritten {
			payload = rewrittenPayload
			rewrittenSelectedAccount = true
		}
	}
	rewriteMode := normalizeSelectedAccountRewriteMode(s.ReplaySelectedAccountRewriteMode)
	if selectedAccountRewriteModeUsesSetupIdentityRewrite(rewriteMode) && state != nil && state.replay != nil {
		rewrittenPayload, rewritten := rewriteCaptureReplaySelectedAccountSetupIdentityPayload(
			frame.id,
			payload,
			state.replay.selectedAccountCapturedSetupRequest,
			state.replay.selectedAccountLiveSetupRequest,
			rewriteMode,
		)
		if rewritten {
			payload = rewrittenPayload
			rewrittenSelectedAccount = true
		}
		if rewriteMode == selectedAccountRewriteModeRequestSpansZeroIdentity {
			rewrittenPayload, rewritten = state.replay.rewriteCaptureReplaySelectedAccountIdentityBits(frame.id, payload)
			if rewritten {
				payload = rewrittenPayload
				rewrittenSelectedAccount = true
			}
		}
	}
	if rewrittenPayload, count := rewriteReplayPatrolPlainsMembership(payload, s.ReplayActivityAuthorityOverride); count > 0 {
		payload = rewrittenPayload
		rewrittenSelectedAccount = true
		slog.Info("bap capture replay projected patrol membership secondary key",
			"target", s.ReplayActivityAuthorityOverride,
			"source_key", fmt.Sprintf("0x%08x", patrolReplayMarsSecondaryMembershipKey),
			"projected_key", fmt.Sprintf("0x%08x", patrolReplayPlainsSecondaryMembershipKey),
			"rewrite_count", count,
		)
	}
	if rewrittenPayload, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(payload, s.ReplayActivityAuthorityOverride); count > 0 {
		payload = rewrittenPayload
		rewrittenSelectedAccount = true
		body, _ := capturedSelectedAccountResponseBody(payload, 0x0b)
		projectedOrdinal := readMSBUintBits(body, bitOffset+11, 10) - 1
		projectedKey := readMSBUintBits(body, bitOffset+21, 32)
		if state != nil && state.replay != nil &&
			replayActivityAuthorityGatesPatrolOasisGlobalsOnFinalLoadEvent(s.ReplayActivityAuthorityOverride) &&
			len(body) == 1713 &&
			projectedOrdinal == patrolReplayPlainsOasisInsertionPoint &&
			projectedKey == uint64(patrolReplayPlainsOasisSpawnHash) {
			state.replay.patrolOasisLocalEventSent = true
		}
		slog.Info("bap capture replay projected patrol membership load event",
			"target", s.ReplayActivityAuthorityOverride,
			"source_ordinal", "0x91",
			"projected_ordinal", fmt.Sprintf("0x%x", projectedOrdinal),
			"projected_key", fmt.Sprintf("0x%08x", projectedKey),
			"body_len", len(body),
			"bit_offset", bitOffset,
			"rewrite_count", count,
		)
	}
	if rewrittenPayload, rewritten := rewriteCaptureReplaySelectedAccount30StatusPayload(frame.id, payload, frame.selectedAccountCapturedRequest, frame.selectedAccountLiveRequest, s.ReplaySelectedAccount30StatusRewriteMode); rewritten {
		payload = rewrittenPayload
		rewrittenSelectedAccount = true
	}
	// The explicit override and exact global-state shape guard are sufficient for
	// the standalone activity-listener topology. That listener can be launched
	// without the main replay coordinator and therefore does not always inherit
	// the activityReplay marker even though it owns only the activity endpoint.
	if s.ReplayActivityAuthorityOverride != "" && frame.id == 0x09 {
		projectionTarget := s.ReplayActivityAuthorityOverride
		projectAuthority := true
		if state != nil && state.replay != nil {
			projectionTarget, projectAuthority = state.replay.replayActivityAuthorityProjectionTarget(payload, projectionTarget)
		}
		if rewrittenPayload, rewritten := rewriteReplayActivityAuthorityPayload(payload, projectionTarget); projectAuthority && rewritten {
			payload = rewrittenPayload
			rewrittenSelectedAccount = true
			slog.Info("bap capture replay projected activity authority",
				"target", s.ReplayActivityAuthorityOverride,
				"activity_identifier", "patrol_plains_com01",
				"activity_checksum", fmt.Sprintf("0x%08x", patrolReplayPlainsPrimaryActivityChecksum),
				"requested_slice_set_name_hash", fmt.Sprintf("0x%08x", patrolReplayPlainsOasisSliceSetHash),
			)
		}
	}
	return payload, rewrittenSelectedAccount
}

func (s *Server) rewriteCaptureReplayResourcePayloads(state *bapConnState, frame capturedBAPFrame, payload []byte) ([]byte, bool) {
	if !selectedAccountRewriteModeUsesResourceIdentityRewrite(s.ReplaySelectedAccountRewriteMode) || state == nil || state.replay == nil {
		return payload, false
	}
	includeAccountRoot := state.activityReplay
	if !includeAccountRoot && s.ReplayCoordinator != nil && s.ReplayCoordinator.activityReplayStartedForRootRewrite(state) {
		includeAccountRoot = true
	}
	return state.replay.rewriteCaptureReplayResourceIdentityBits(frame.id, payload, includeAccountRoot)
}

func (s *Server) maybeHandleDeferredEndpointLaunchTail(conn net.Conn, remote string, state *bapConnState, clientID uint16, payload []byte) {
	if state.replay == nil {
		return
	}
	capturedEndpointTail := clientID == 0x10 && len(state.replay.pendingEndpointLaunchTail) > 0
	if !state.replay.endpointBypassesLaunchSubtype(clientID, payload) && !capturedEndpointTail {
		return
	}
	if s.ReplayEndpointLaunchTailDelay > 0 {
		s.maybeScheduleDeferredEndpointLaunchTail(conn, remote, state)
		return
	}
	if s.ReplayCoordinator == nil || state.activityReplay {
		return
	}
	frames := state.replay.takeDeferredEndpointLaunchTailFramesForTimer()
	if len(frames) == 0 {
		return
	}
	frames = s.limitEndpointLaunchTailFrames(remote, frames)
	if len(frames) == 0 {
		return
	}
	s.ReplayCoordinator.registerEndpointLaunchTail(s, conn, remote, state, frames)
}

func (s *Server) maybeScheduleDeferredEndpointLaunchTail(conn net.Conn, remote string, state *bapConnState) {
	if s.ReplayEndpointLaunchTailDelay <= 0 || state.replay == nil {
		return
	}
	frames := state.replay.takeDeferredEndpointLaunchTailFramesForTimer()
	if len(frames) == 0 {
		return
	}
	frames = s.limitEndpointLaunchTailFrames(remote, frames)
	if len(frames) == 0 {
		return
	}
	delay := s.ReplayEndpointLaunchTailDelay
	slog.Info("bap capture replay scheduled deferred endpoint launch tail",
		"remote", remote,
		"delay", delay.String(),
		"frame_count", len(frames),
	)
	go func() {
		time.Sleep(delay)
		if !s.sendCaptureReplayEncryptedFrameBatch(conn, remote, state, frames, false, "endpoint-launch-tail-timer") {
			slog.Warn("bap capture replay scheduled deferred endpoint launch tail failed",
				"remote", remote,
				"frame_count", len(frames),
			)
		}
	}()
}

func (s *Server) limitEndpointLaunchTailFrames(remote string, frames []capturedBAPFrame) []capturedBAPFrame {
	skip := s.ReplayEndpointLaunchTailSkip
	if skip < 0 {
		skip = 0
	}
	if skip > 0 {
		originalCount := len(frames)
		if skip >= len(frames) {
			slog.Info("bap capture replay deferred endpoint launch tail dropped by frame skip",
				"remote", remote,
				"frame_count", originalCount,
				"frame_skip", skip,
			)
			return nil
		}
		frames = frames[skip:]
		slog.Info("bap capture replay deferred endpoint launch tail frame skip applied",
			"remote", remote,
			"original_frame_count", originalCount,
			"frame_count", len(frames),
			"frame_skip", skip,
		)
	}

	limit := s.ReplayEndpointLaunchTailLimit
	if limit < 0 || limit >= len(frames) {
		return frames
	}
	originalCount := len(frames)
	if limit == 0 {
		slog.Info("bap capture replay deferred endpoint launch tail dropped by frame limit",
			"remote", remote,
			"frame_count", originalCount,
			"frame_limit", limit,
		)
		return nil
	}
	slog.Info("bap capture replay deferred endpoint launch tail frame limit applied",
		"remote", remote,
		"original_frame_count", originalCount,
		"frame_count", limit,
		"frame_limit", limit,
	)
	return frames[:limit]
}

func (s *Server) mergeCoordinatedEndpointLaunchTailForMainPoll(remote string, state *bapConnState, clientID uint16, payload []byte, frames []capturedBAPFrame) []capturedBAPFrame {
	if s.ReplayCoordinator == nil || state.activityReplay {
		return frames
	}
	pending := s.ReplayCoordinator.takeEndpointLaunchTailForMainPoll(state, clientID, payload)
	if pending == nil {
		return frames
	}
	slog.Info("bap capture replay coordinated endpoint launch tail released",
		"remote", pending.remote,
		"trigger_remote", remote,
		"reason", "main-poll",
		"frame_count", len(pending.frames),
		"client_id", clientID,
		"client_name", bapMessageName(clientID),
	)
	if clientID == 0x0a && capturedZeroAToken(payload) == 0x02be {
		return append(append([]capturedBAPFrame(nil), pending.frames...), frames...)
	}
	return append(frames, pending.frames...)
}

func (s *Server) maybeReleaseCoordinatedEndpointLaunchTailAfterActivityFrame(remote string, state *bapConnState, frame capturedBAPFrame, payload []byte) bool {
	if s.ReplayCoordinator == nil || !state.activityReplay {
		return false
	}
	pending := s.ReplayCoordinator.takeEndpointLaunchTailForActivityFrame(frame, payload)
	if pending == nil {
		return false
	}
	kind, _ := capturedSelectedAccountResponseKind(payload)
	slog.Info("bap capture replay coordinated endpoint launch tail released",
		"remote", pending.remote,
		"trigger_remote", remote,
		"reason", "activity-selected-account-marker",
		"frame_count", len(pending.frames),
		"selected_account_response_kind", kind,
		"selected_account_context", frame.context,
	)
	if !pending.server.sendCaptureReplayEncryptedFrameBatch(pending.conn, pending.remote, pending.state, pending.frames, false, "activity-selected-account-ordering") {
		slog.Warn("bap capture replay coordinated endpoint launch tail send failed",
			"remote", pending.remote,
			"frame_count", len(pending.frames),
		)
		return false
	}
	return true
}

func (s *Server) captureReplayLaunchSubtypeDelay(clientID uint16, payload []byte) time.Duration {
	if s.ReplayLaunchSubtypeDelay <= 0 || clientID != 0x2a || capturedTwoARequestSubtype(payload) != 0x03 {
		return 0
	}
	return s.ReplayLaunchSubtypeDelay
}

func (s *Server) shouldPaceCaptureReplayActivityEndpoint(frames []capturedBAPFrame) bool {
	if !s.ReplayActivityPacing {
		return false
	}
	for _, frame := range frames {
		if frame.id == 0x11 {
			return true
		}
		if frame.id != 0x09 {
			continue
		}
		payload, err := frame.wirePayload()
		if err != nil {
			continue
		}
		if kind, ok := capturedSelectedAccountResponseKind(payload); ok && kind == 0x12 {
			return true
		}
	}
	return false
}

func (s *Server) captureReplayPacingDelay(previous, current capturedBAPFrame) time.Duration {
	if !previous.hasTiming || !current.hasTiming || current.frameTS <= previous.frameTS {
		return 0
	}
	delay := time.Duration((current.frameTS - previous.frameTS) * float64(time.Second))
	if s.ReplayActivityPacingMax > 0 && delay > s.ReplayActivityPacingMax {
		return s.ReplayActivityPacingMax
	}
	return delay
}

func (s *Server) captureReplaySelectedAccountJoinResponseDelay(id uint16, payload []byte) time.Duration {
	if s.ReplaySelectedAccountJoinResponseDelay <= 0 || id != 0x09 {
		return 0
	}
	if kind, ok := capturedSelectedAccountResponseKind(payload); !ok || kind != 0x04 {
		return 0
	}
	return s.ReplaySelectedAccountJoinResponseDelay
}

func (s *Server) captureReplaySelectedAccountFinalStatusDelay(id uint16, payload []byte) time.Duration {
	if s.ReplaySelectedAccountFinalStatusDelay <= 0 || id != 0x09 {
		return 0
	}
	body, ok := capturedSelectedAccountResponseBody(payload, 0x05)
	if !ok || !bytes.Equal(body, []byte{0x00, 0x00, 0x00, 0x00, 0x15, 0x80}) {
		return 0
	}
	return s.ReplaySelectedAccountFinalStatusDelay
}

func (s *Server) captureReplaySelectedAccountJoinResponseGateFile(id uint16, payload []byte) string {
	gateFile := strings.TrimSpace(s.ReplaySelectedAccountJoinResponseGateFile)
	if gateFile == "" || id != 0x09 {
		return ""
	}
	if kind, ok := capturedSelectedAccountResponseKind(payload); !ok || kind != 0x04 {
		return ""
	}
	return gateFile
}

func waitForReplayFile(path string, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		select {
		case <-deadline.C:
			return fmt.Errorf("timed out waiting for %s", path)
		case <-ticker.C:
		}
	}
}

func (s *captureReplaySession) rewriteCaptureReplaySelectedAccountTokens(frame capturedBAPFrame, payload []byte) ([]byte, bool) {
	if s == nil {
		return payload, false
	}
	capturedToken, liveToken, ok := s.selectedAccountTokenRewritePair(frame)
	if !ok {
		return payload, false
	}
	return rewriteCaptureReplaySelectedAccountTokenPayload(frame.id, payload, capturedToken, liveToken)
}

// noteSelectedAccountMerged171RequestPair keeps the authoritative request
// which produced the first host-state wave available while the client sends
// the intervening kind-0x25 heartbeat. Hardware's later kind-0x0b and
// kind-0x12 rows mirror fields from this request, not from that heartbeat.
func (s *captureReplaySession) noteSelectedAccountMerged171RequestPair(frame capturedBAPFrame) {
	if s == nil || frame.id != 0x09 ||
		capturedSelectedAccountRequestKind(frame.selectedAccountCapturedRequest) != 0x15 ||
		capturedSelectedAccountRequestKind(frame.selectedAccountLiveRequest) != 0x15 {
		return
	}
	capturedLen, capturedOK := capturedSelectedAccountRequestDeclaredBodyLen(frame.selectedAccountCapturedRequest)
	liveLen, liveOK := capturedSelectedAccountRequestDeclaredBodyLen(frame.selectedAccountLiveRequest)
	if !capturedOK || !liveOK || capturedLen != 171 || liveLen != 171 {
		return
	}
	s.selectedAccountCapturedMerged171Request = append(s.selectedAccountCapturedMerged171Request[:0], frame.selectedAccountCapturedRequest...)
	s.selectedAccountLiveMerged171Request = append(s.selectedAccountLiveMerged171Request[:0], frame.selectedAccountLiveRequest...)
}

// rewriteCaptureReplaySelectedAccountMerged171Mirrors projects the run-local
// packed fields from a live 171-byte authoritative request into the later
// host membership/completion rows. Nine hardware samples preserve these exact
// MSB-first mirrors:
//
//	request bits 1129..1194 -> 26-byte kind-0x0b body bits 71..136
//	request bits 1129..1194 -> 62-byte kind-0x12 body bits 61..126
//	request bits 1129..1193 -> 62-byte kind-0x12 body bits 195..259
//	request bits 1196..1259 -> 62-byte kind-0x12 body bits 260..323
//
// Each response range must still contain the captured request bits before it
// is changed, which keeps this replay correction isolated from unrelated rows
// with the same kind and length.
func (s *captureReplaySession) rewriteCaptureReplaySelectedAccountMerged171Mirrors(id uint16, payload []byte) ([]byte, bool) {
	if s == nil || id != 0x09 {
		return payload, false
	}
	capturedBodyWithTrailer, capturedOK := capturedSelectedAccountRequestBody(s.selectedAccountCapturedMerged171Request)
	liveBodyWithTrailer, liveOK := capturedSelectedAccountRequestBody(s.selectedAccountLiveMerged171Request)
	if !capturedOK || !liveOK || len(capturedBodyWithTrailer) < 171 || len(liveBodyWithTrailer) < 171 {
		return payload, false
	}
	capturedBody := capturedBodyWithTrailer[:171]
	liveBody := liveBodyWithTrailer[:171]
	responseKind, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	responseBody := payload[bodyStart:bodyEnd]
	type bitMirror struct {
		requestBit  int
		responseBit int
		bitCount    int
	}
	var mirrors []bitMirror
	switch {
	case responseKind == 0x0b && len(responseBody) == 26:
		mirrors = []bitMirror{{requestBit: 1129, responseBit: 71, bitCount: 66}}
	case responseKind == 0x12 && len(responseBody) == 62:
		mirrors = []bitMirror{
			{requestBit: 1129, responseBit: 61, bitCount: 66},
			{requestBit: 1129, responseBit: 195, bitCount: 65},
			{requestBit: 1196, responseBit: 260, bitCount: 64},
		}
	default:
		return payload, false
	}
	for _, mirror := range mirrors {
		if !bitRangesEqualAt(responseBody, mirror.responseBit, capturedBody, mirror.requestBit, mirror.bitCount) {
			return payload, false
		}
	}
	out := append([]byte(nil), payload...)
	outBody := out[bodyStart:bodyEnd]
	rewritten := false
	for _, mirror := range mirrors {
		if copyBitRange(outBody, mirror.responseBit, liveBody, mirror.requestBit, mirror.bitCount) {
			rewritten = true
		}
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func bitRangesEqualAt(left []byte, leftBit int, right []byte, rightBit, bitCount int) bool {
	if leftBit < 0 || rightBit < 0 || bitCount < 0 ||
		leftBit+bitCount > len(left)*8 || rightBit+bitCount > len(right)*8 {
		return false
	}
	for bit := 0; bit < bitCount; bit++ {
		if bitAt(left, leftBit+bit) != bitAt(right, rightBit+bit) {
			return false
		}
	}
	return true
}

func copyBitRange(dst []byte, dstBit int, src []byte, srcBit, bitCount int) bool {
	if dstBit < 0 || srcBit < 0 || bitCount < 0 ||
		dstBit+bitCount > len(dst)*8 || srcBit+bitCount > len(src)*8 {
		return false
	}
	changed := false
	for bit := 0; bit < bitCount; bit++ {
		value := bitAt(src, srcBit+bit)
		if bitAt(dst, dstBit+bit) != value {
			changed = true
		}
		setBit(dst, dstBit+bit, value)
	}
	return changed
}

func rewriteCaptureReplaySelectedAccountTokenPayload(id uint16, payload, capturedToken, liveToken []byte) ([]byte, bool) {
	if id != 0x09 || len(payload) < 9 || payload[0] != 0x01 || !selectedAccountTokensCanRewrite(capturedToken, liveToken) {
		return payload, false
	}

	out := append([]byte(nil), payload...)
	rewritten := false
	if bytes.Equal(out[1:9], capturedToken) {
		copy(out[1:9], liveToken)
		rewritten = true
	}
	searchStart := selectedAccountResponseTokenSearchStart(payload)
	if searchStart < len(out) {
		rewritten = replaceAllEqualLength(out[searchStart:], capturedToken, liveToken) || rewritten
		if capturedBodyToken, liveBodyToken, ok := selectedAccountBodyTokenVariant(capturedToken, liveToken); ok {
			rewritten = replaceAllEqualLength(out[searchStart:], capturedBodyToken, liveBodyToken) || rewritten
		}
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func selectedAccountResponseTokenSearchStart(payload []byte) int {
	if len(payload) < 17 || payload[0] != 0x01 {
		return len(payload)
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 || 17+bodyLen > len(payload) {
		return len(payload)
	}
	return 17
}

func selectedAccountBodyTokenVariant(capturedToken, liveToken []byte) ([]byte, []byte, bool) {
	if len(capturedToken) != 8 || len(liveToken) != 8 {
		return nil, nil, false
	}
	if !bytes.Equal(capturedToken[:2], []byte{0x00, 0x00}) || !bytes.Equal(liveToken[:2], []byte{0x00, 0x00}) {
		return nil, nil, false
	}
	capturedBodyToken := capturedToken[2:]
	liveBodyToken := liveToken[2:]
	if bytes.Equal(capturedBodyToken, liveBodyToken) || capturedAllZeroBytes(capturedBodyToken) {
		return nil, nil, false
	}
	return capturedBodyToken, liveBodyToken, true
}

func rewriteCaptureReplaySelectedAccountPayload(id uint16, payload, capturedRequest, liveRequest []byte, mode string) ([]byte, bool) {
	if id != 0x09 || len(payload) == 0 || len(capturedRequest) == 0 || len(capturedRequest) != len(liveRequest) {
		return payload, false
	}
	mode = normalizeSelectedAccountRewriteMode(mode)
	if mode == selectedAccountRewriteModeOff {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	if len(capturedRequest) >= 8 && !bytes.Equal(capturedRequest[:8], liveRequest[:8]) && !capturedAllZeroBytes(capturedRequest[:8]) {
		rewritten = replaceAllEqualLength(out, capturedRequest[:8], liveRequest[:8]) || rewritten
	}
	if mode == selectedAccountRewriteModeTokenOnly {
		if !rewritten {
			return payload, false
		}
		return out, true
	}
	if mode == selectedAccountRewriteModeSessionID {
		rewritten = rewriteSelectedAccountRequestSpans(out, capturedRequest, liveRequest, selectedAccountSessionIDRewriteSpans(capturedRequest, liveRequest), payload) || rewritten
		if !rewritten {
			return payload, false
		}
		return out, true
	}
	if mode == selectedAccountRewriteModeJoinResult {
		if kind, ok := capturedSelectedAccountResponseKind(payload); ok && kind == 0x04 {
			rewritten = rewriteSelectedAccountRequestSpans(out, capturedRequest, liveRequest, selectedAccountSessionIDRewriteSpans(capturedRequest, liveRequest), payload) || rewritten
		}
		if !rewritten {
			return payload, false
		}
		return out, true
	}
	if mode == selectedAccountRewriteModeJoinResultLiveEcho {
		if rewriteSelectedAccountJoinResultLiveRequestEcho(out, capturedRequest, liveRequest) {
			rewritten = true
		}
		if !rewritten {
			return payload, false
		}
		return out, true
	}
	if rewriteSelectedAccountRequestSpans(out, capturedRequest, liveRequest, selectedAccountRequestRewriteSpans(capturedRequest, liveRequest, mode), payload) {
		rewritten = true
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func rewriteCaptureReplaySelectedAccount30StatusPayload(id uint16, payload, capturedRequest, liveRequest []byte, mode string) ([]byte, bool) {
	mode = normalizeSelectedAccount30StatusRewriteMode(mode)
	if mode == selectedAccount30StatusRewriteModeOff || id != 0x09 {
		return payload, false
	}
	if capturedSelectedAccountRequestKind(capturedRequest) != 0x30 || capturedSelectedAccountRequestKind(liveRequest) != 0x30 {
		return payload, false
	}
	capturedBody, ok := capturedSelectedAccountRequestBody(capturedRequest)
	if !ok || len(capturedBody) < 4 {
		return payload, false
	}
	liveBody, ok := capturedSelectedAccountRequestBody(liveRequest)
	if !ok || len(liveBody) < 4 {
		return payload, false
	}
	responseBody, ok := capturedSelectedAccountResponseBody(payload, 0x05)
	if !ok || len(responseBody) < 4 {
		return payload, false
	}

	nextWord := make([]byte, 4)
	switch mode {
	case selectedAccount30StatusRewriteModeCaptured:
		copy(nextWord, capturedBody[:4])
	case selectedAccount30StatusRewriteModeLive:
		copy(nextWord, liveBody[:4])
	case selectedAccount30StatusRewriteModeLivePlusCapturedDelta:
		capturedValue := binary.BigEndian.Uint32(capturedBody[:4])
		liveValue := binary.BigEndian.Uint32(liveBody[:4])
		responseValue := binary.BigEndian.Uint32(responseBody[:4])
		binary.BigEndian.PutUint32(nextWord, liveValue+(responseValue-capturedValue))
	default:
		return payload, false
	}
	if bytes.Equal(responseBody[:4], nextWord) {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	copy(out[17:21], nextWord)
	return out, true
}

type selectedAccountSetupDerivedRewrite struct {
	captured []byte
	live     []byte
}

func rewriteCaptureReplaySelectedAccountSetupDerivedPayload(id uint16, payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	if id != 0x09 || len(capturedRequest) == 0 || len(liveRequest) == 0 {
		return payload, false
	}
	responseKind, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	pairs := selectedAccountSetupDerivedRewritePairs(responseKind, capturedRequest, liveRequest)
	if len(pairs) == 0 {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	for _, pair := range pairs {
		if len(pair.captured) == 0 || len(pair.captured) != len(pair.live) || bytes.Equal(pair.captured, pair.live) {
			continue
		}
		if replaceAllEqualLength(out[bodyStart:bodyEnd], pair.captured, pair.live) {
			rewritten = true
		}
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func rewriteCaptureReplaySelectedAccountSetupIdentityPayload(id uint16, payload, capturedRequest, liveRequest []byte, mode string) ([]byte, bool) {
	if id != 0x09 || len(capturedRequest) == 0 || len(liveRequest) == 0 {
		return payload, false
	}
	_, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	spans := selectedAccountSetupIdentityRewriteSpans(capturedRequest, liveRequest, mode)
	if len(spans) == 0 {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !rewriteSelectedAccountRequestSpansInRange(out[bodyStart:bodyEnd], capturedRequest, liveRequest, spans) {
		return payload, false
	}
	return out, true
}

func (s *captureReplaySession) rewriteCaptureReplaySelectedAccountIdentityBits(id uint16, payload []byte) ([]byte, bool) {
	if id != 0x09 || s == nil {
		return payload, false
	}
	_, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	captured, live, ok := s.accountIdentityRewritePair()
	if !ok {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !replaceAllEqualLengthBits(out[bodyStart:bodyEnd], captured, live) {
		return payload, false
	}
	return out, true
}

func (s *captureReplaySession) rewriteCaptureReplayResourceIdentityBits(id uint16, payload []byte, includeAccountRoot bool) ([]byte, bool) {
	if s == nil {
		return payload, false
	}
	pairs := s.resourceIdentityRewritePairs(id, payload, includeAccountRoot)
	if len(pairs) == 0 {
		return payload, false
	}
	if id == 0x0b || id == 0x18 {
		out := append([]byte(nil), payload...)
		rewritten := false
		for _, pair := range pairs {
			if replaceAllEqualLength(out, pair.captured, pair.live) {
				rewritten = true
			}
			if replaceAllEqualLengthBits(out, pair.captured, pair.live) {
				rewritten = true
			}
		}
		if rewritten {
			return out, true
		}
		return payload, false
	}
	if id != 0x7b {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	for _, pair := range pairs {
		if replaceAllEqualLength(out, pair.captured, pair.live) {
			rewritten = true
		}
	}
	list, err := ParseResourceListPayload(out)
	if err != nil {
		if rewritten {
			return out, true
		}
		return payload, false
	}
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for _, pair := range pairs {
			if key, ok := rewriteResourceIdentityKey(parent.Key, pair.captured, pair.live); ok {
				parent.Key = key
				rewritten = true
			}
		}
		for childIndex := range list.Parents[parentIndex].Children {
			child := &parent.Children[childIndex]
			for _, pair := range pairs {
				if key, ok := rewriteResourceIdentityKey(child.Key, pair.captured, pair.live); ok {
					child.Key = key
					rewritten = true
				}
				if replaceAllEqualLengthBits(child.Body, pair.captured, pair.live) {
					rewritten = true
				}
			}
		}
	}
	if !rewritten {
		return payload, false
	}
	out, err = list.MarshalPayload()
	if err != nil {
		return payload, false
	}
	return out, true
}

func rewriteResourceIdentityKey(key uint64, captured, live []byte) (uint64, bool) {
	if len(captured) == 0 || len(captured) != len(live) || len(captured) > 8 || bytes.Equal(captured, live) {
		return key, false
	}
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], key)
	if !replaceAllEqualLength(encoded[:], captured, live) {
		return key, false
	}
	return binary.BigEndian.Uint64(encoded[:]), true
}

func selectedAccountSetupDerivedRewritePairs(responseKind uint32, capturedRequest, liveRequest []byte) []selectedAccountSetupDerivedRewrite {
	captured, ok := parseSelectedAccountSetupDerivedFields(capturedRequest)
	if !ok {
		return nil
	}
	live, ok := parseSelectedAccountSetupDerivedFields(liveRequest)
	if !ok {
		return nil
	}
	switch responseKind {
	case 0x05:
		return []selectedAccountSetupDerivedRewrite{{
			captured: selectedAccountShiftLeftBE(captured.serviceTokenSuffix, 2, 7, 0),
			live:     selectedAccountShiftLeftBE(live.serviceTokenSuffix, 2, 7, 0),
		}}
	case 0x0b:
		return []selectedAccountSetupDerivedRewrite{
			{
				captured: selectedAccountShiftLeftBE(captured.field18, 6, 9, 0x10),
				live:     selectedAccountShiftLeftBE(live.field18, 6, 9, 0x10),
			},
			{
				captured: selectedAccountShiftLeftBE(captured.field30, 6, 9, 0x39),
				live:     selectedAccountShiftLeftBE(live.field30, 6, 9, 0x39),
			},
			{
				captured: selectedAccountShiftRightBE(captured.fieldD1, 4, 9),
				live:     selectedAccountShiftRightBE(live.fieldD1, 4, 9),
			},
		}
	default:
		return nil
	}
}

type selectedAccountSetupDerivedFields struct {
	serviceTokenSuffix []byte
	field18            []byte
	field30            []byte
	fieldD1            []byte
}

func parseSelectedAccountSetupDerivedFields(payload []byte) (selectedAccountSetupDerivedFields, bool) {
	var fields selectedAccountSetupDerivedFields
	if capturedSelectedAccountRequestKind(payload) != 0x03 || len(payload) < 17 || len(payload) < 8 {
		return fields, false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok {
		return fields, false
	}
	body := payload[17 : 17+bodyLen]
	if len(body) < 0xda {
		return fields, false
	}
	if !bytes.Equal(payload[:2], []byte{0x00, 0x00}) {
		return fields, false
	}
	fields.serviceTokenSuffix = append([]byte(nil), payload[2:8]...)
	fields.field18 = append([]byte(nil), body[0x18:0x20]...)
	fields.field30 = append([]byte(nil), body[0x30:0x38]...)
	fields.fieldD1 = append([]byte(nil), body[0xd1:0xda]...)
	return fields, true
}

func selectedAccountShiftLeftBE(value []byte, shift uint, outLen int, orValue uint64) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Lsh(n, shift)
	if orValue != 0 {
		n.Or(n, new(big.Int).SetUint64(orValue))
	}
	return selectedAccountFixedWidthBigInt(n, outLen)
}

func selectedAccountShiftRightBE(value []byte, shift uint, outLen int) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Rsh(n, shift)
	return selectedAccountFixedWidthBigInt(n, outLen)
}

func selectedAccountFixedWidthBigInt(n *big.Int, outLen int) []byte {
	out := make([]byte, outLen)
	encoded := n.Bytes()
	if len(encoded) > outLen {
		encoded = encoded[len(encoded)-outLen:]
	}
	copy(out[outLen-len(encoded):], encoded)
	return out
}

func rewriteSelectedAccountRequestSpans(out, capturedRequest, liveRequest []byte, spans []selectedAccountDiffSpan, payload []byte) bool {
	searchStart := selectedAccountResponseRequestSpanSearchStart(payload)
	return rewriteSelectedAccountRequestSpansInRange(out[searchStart:], capturedRequest, liveRequest, spans)
}

func rewriteSelectedAccountRequestSpansInRange(out, capturedRequest, liveRequest []byte, spans []selectedAccountDiffSpan) bool {
	rewritten := false
	for _, span := range spans {
		oldValue := capturedRequest[span.start:span.end]
		newValue := liveRequest[span.start:span.end]
		if len(oldValue) < 4 || bytes.Equal(oldValue, newValue) || capturedAllZeroBytes(oldValue) {
			continue
		}
		if capturedAllZeroBytes(newValue) && !span.allowZeroLive {
			continue
		}
		for search := 0; search+len(oldValue) <= len(out); {
			index := bytes.Index(out[search:], oldValue)
			if index < 0 {
				break
			}
			index += search
			copy(out[index:index+len(newValue)], newValue)
			search = index + len(newValue)
			rewritten = true
		}
	}
	return rewritten
}

func selectedAccountResponseRequestSpanSearchStart(payload []byte) int {
	if len(payload) < 17 || payload[0] != 0x01 {
		return 0
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 || 17+bodyLen > len(payload) {
		return 0
	}
	return 17
}

func normalizeSelectedAccountRewriteMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case "", selectedAccountRewriteModeRequestSpans:
		return selectedAccountRewriteModeRequestSpans
	case selectedAccountRewriteModeRequestSpansZeroIdentity:
		return selectedAccountRewriteModeRequestSpansZeroIdentity
	case selectedAccountRewriteModeRequestSpansZeroSetupIdentity:
		return selectedAccountRewriteModeRequestSpansZeroSetupIdentity
	case selectedAccountRewriteModeRequestSpansPreserveSetupIdentity:
		return selectedAccountRewriteModeRequestSpansPreserveSetupIdentity
	case selectedAccountRewriteModeSessionID:
		return selectedAccountRewriteModeSessionID
	case selectedAccountRewriteModeJoinResult:
		return selectedAccountRewriteModeJoinResult
	case selectedAccountRewriteModeJoinResultLiveEcho:
		return selectedAccountRewriteModeJoinResultLiveEcho
	case selectedAccountRewriteModeTokenOnly:
		return selectedAccountRewriteModeTokenOnly
	case selectedAccountRewriteModeOff:
		return selectedAccountRewriteModeOff
	default:
		return selectedAccountRewriteModeRequestSpans
	}
}

func rewriteSelectedAccountJoinResultLiveRequestEcho(out, capturedRequest, liveRequest []byte) bool {
	kind, responseBodyStart, responseBodyEnd, ok := capturedSelectedAccountResponseBodyRange(out)
	if !ok || kind != 0x04 || capturedSelectedAccountRequestKind(capturedRequest) != 0x03 || capturedSelectedAccountRequestKind(liveRequest) != 0x03 {
		return false
	}
	capturedBodyLen, capturedOK := capturedSelectedAccountRequestDeclaredBodyLen(capturedRequest)
	liveBodyLen, liveOK := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest)
	if !capturedOK || !liveOK || capturedBodyLen != liveBodyLen || liveBodyLen < 4 {
		return false
	}
	// The kind-0x04 join result begins with the setup request body, excluding
	// the four-byte selected-account request kind and its final four-byte
	// trailer. Mirror that complete prefix for diagnostics instead of replacing
	// only the setup fields whose semantics are already known.
	echoStart := 17 + 4
	echoLen := liveBodyLen - 4
	echoEnd := echoStart + echoLen
	if echoEnd > len(capturedRequest) || echoEnd > len(liveRequest) || responseBodyStart+echoLen > responseBodyEnd {
		return false
	}
	if bytes.Equal(out[responseBodyStart:responseBodyStart+echoLen], liveRequest[echoStart:echoEnd]) {
		return false
	}
	copy(out[responseBodyStart:responseBodyStart+echoLen], liveRequest[echoStart:echoEnd])
	return true
}

func selectedAccountRewriteModeUsesRequestSpans(mode string) bool {
	switch normalizeSelectedAccountRewriteMode(mode) {
	case selectedAccountRewriteModeRequestSpans, selectedAccountRewriteModeRequestSpansZeroIdentity, selectedAccountRewriteModeRequestSpansZeroSetupIdentity, selectedAccountRewriteModeRequestSpansPreserveSetupIdentity:
		return true
	default:
		return false
	}
}

func selectedAccountRewriteModeUsesSetupIdentityRewrite(mode string) bool {
	switch normalizeSelectedAccountRewriteMode(mode) {
	case selectedAccountRewriteModeRequestSpansZeroIdentity, selectedAccountRewriteModeRequestSpansZeroSetupIdentity, selectedAccountRewriteModeRequestSpansPreserveSetupIdentity:
		return true
	default:
		return false
	}
}

func selectedAccountRewriteModeUsesResourceIdentityRewrite(mode string) bool {
	switch normalizeSelectedAccountRewriteMode(mode) {
	case selectedAccountRewriteModeRequestSpansZeroIdentity, selectedAccountRewriteModeRequestSpansZeroSetupIdentity, selectedAccountRewriteModeRequestSpansPreserveSetupIdentity:
		return true
	default:
		return false
	}
}

func normalizeSelectedAccount30StatusRewriteMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case "", selectedAccount30StatusRewriteModeOff:
		return selectedAccount30StatusRewriteModeOff
	case selectedAccount30StatusRewriteModeCaptured:
		return selectedAccount30StatusRewriteModeCaptured
	case selectedAccount30StatusRewriteModeLive:
		return selectedAccount30StatusRewriteModeLive
	case selectedAccount30StatusRewriteModeLivePlusCapturedDelta:
		return selectedAccount30StatusRewriteModeLivePlusCapturedDelta
	default:
		return selectedAccount30StatusRewriteModeOff
	}
}

func selectedAccountSessionIDRewriteSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	if len(capturedRequest) != len(liveRequest) || len(capturedRequest) < 25 {
		return nil
	}
	if capturedSelectedAccountRequestKind(capturedRequest) != 0x03 || capturedSelectedAccountRequestKind(liveRequest) != 0x03 {
		return nil
	}
	if bytes.Equal(capturedRequest[21:25], liveRequest[21:25]) {
		return nil
	}
	return []selectedAccountDiffSpan{{start: 21, end: 25}}
}

func selectedAccountRequestRewriteSpans(capturedRequest, liveRequest []byte, mode string) []selectedAccountDiffSpan {
	if len(capturedRequest) != len(liveRequest) {
		return nil
	}
	// Only the 0x03 selected-account setup request has fields we currently know
	// are safe to mirror from the live session. Later 0x15/0x25/0x30 request
	// diffs include server-issued state handles such as 00000002 and 00000006;
	// rewriting those to the live request's all-zero selector keeps the client
	// polling the wrong state.
	if capturedSelectedAccountRequestKind(capturedRequest) != 0x03 || capturedSelectedAccountRequestKind(liveRequest) != 0x03 {
		return nil
	}
	return selectedAccountSetupLiveMirrorSpans(capturedRequest, liveRequest, mode)
}

func selectedAccountSetupLiveMirrorSpans(capturedRequest, liveRequest []byte, mode string) []selectedAccountDiffSpan {
	// These are the setup request byte ranges that vary across confirmed solo
	// hardware captures. Other setup differences seen from RPCS3 look like
	// local profile/identity fields and should not be mirrored into join_result.
	allowed := []selectedAccountDiffSpan{
		{start: 21, end: 25},   // body +0x04
		{start: 28, end: 33},   // body +0x0b
		{start: 41, end: 49},   // body +0x18
		{start: 65, end: 73},   // body +0x30
		{start: 226, end: 235}, // body +0xd1
	}
	switch normalizeSelectedAccountRewriteMode(mode) {
	case selectedAccountRewriteModeRequestSpansZeroIdentity:
		allowed = append(allowed,
			selectedAccountDiffSpan{start: 33, end: 41, allowZeroLive: true},   // body +0x10
			selectedAccountDiffSpan{start: 241, end: 249, allowZeroLive: true}, // body +0xe0
		)
	case selectedAccountRewriteModeRequestSpansZeroSetupIdentity:
		allowed = append(allowed,
			selectedAccountDiffSpan{start: 33, end: 41, allowZeroLive: true}, // body +0x10
		)
	case selectedAccountRewriteModeRequestSpansPreserveSetupIdentity:
		allowed = append(allowed,
			selectedAccountDiffSpan{start: 241, end: 249, allowZeroLive: true}, // body +0xe0
		)
	}
	var spans []selectedAccountDiffSpan
	for _, allowedSpan := range allowed {
		if allowedSpan.start < 0 || allowedSpan.end > len(capturedRequest) || allowedSpan.end > len(liveRequest) {
			continue
		}
		if bytes.Equal(capturedRequest[allowedSpan.start:allowedSpan.end], liveRequest[allowedSpan.start:allowedSpan.end]) {
			continue
		}
		spans = append(spans, allowedSpan)
	}
	return spans
}

func selectedAccountSetupIdentityRewriteSpans(capturedRequest, liveRequest []byte, mode string) []selectedAccountDiffSpan {
	if len(capturedRequest) != len(liveRequest) {
		return nil
	}
	if capturedSelectedAccountRequestKind(capturedRequest) != 0x03 || capturedSelectedAccountRequestKind(liveRequest) != 0x03 {
		return nil
	}
	var candidates []selectedAccountDiffSpan
	switch normalizeSelectedAccountRewriteMode(mode) {
	case selectedAccountRewriteModeRequestSpansZeroIdentity:
		candidates = []selectedAccountDiffSpan{
			{
				start:         33,
				end:           41,
				allowZeroLive: true,
			},
			{start: 241, end: 249, allowZeroLive: true}, // setup body +0xe0: related identity tail.
			{start: 243, end: 249, allowZeroLive: true}, // setup body +0xe2: packed six-byte identity tail used in status rows.
		}
	case selectedAccountRewriteModeRequestSpansZeroSetupIdentity:
		candidates = []selectedAccountDiffSpan{{
			start:         33,
			end:           41,
			allowZeroLive: true,
		}}
	case selectedAccountRewriteModeRequestSpansPreserveSetupIdentity:
		candidates = []selectedAccountDiffSpan{
			{start: 241, end: 249, allowZeroLive: true}, // setup body +0xe0: related identity tail.
			{start: 243, end: 249, allowZeroLive: true}, // setup body +0xe2: packed six-byte identity tail used in status rows.
		}
	default:
		return nil
	}
	var spans []selectedAccountDiffSpan
	for _, candidate := range candidates {
		if candidate.start < 0 || candidate.end > len(capturedRequest) || candidate.end > len(liveRequest) {
			continue
		}
		if bytes.Equal(capturedRequest[candidate.start:candidate.end], liveRequest[candidate.start:candidate.end]) {
			continue
		}
		spans = append(spans, candidate)
	}
	return spans
}

func replaceAllEqualLength(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	replaced := false
	for search := 0; search+len(oldValue) <= len(buf); {
		index := bytes.Index(buf[search:], oldValue)
		if index < 0 {
			break
		}
		index += search
		copy(buf[index:index+len(newValue)], newValue)
		search = index + len(newValue)
		replaced = true
	}
	return replaced
}

func replaceAllEqualLengthBits(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	patternBits := len(oldValue) * 8
	totalBits := len(buf) * 8
	replaced := false
	for bitOffset := 0; bitOffset+patternBits <= totalBits; {
		if bitRangeEqual(buf, bitOffset, oldValue, patternBits) {
			writeBits(buf, bitOffset, newValue, patternBits)
			bitOffset += patternBits
			replaced = true
			continue
		}
		bitOffset++
	}
	return replaced
}

func bitRangeEqual(buf []byte, bitOffset int, pattern []byte, patternBits int) bool {
	for i := 0; i < patternBits; i++ {
		if bitAt(buf, bitOffset+i) != bitAt(pattern, i) {
			return false
		}
	}
	return true
}

func writeBits(buf []byte, bitOffset int, pattern []byte, patternBits int) {
	for i := 0; i < patternBits; i++ {
		setBit(buf, bitOffset+i, bitAt(pattern, i))
	}
}

func bitAt(buf []byte, bitOffset int) byte {
	return (buf[bitOffset/8] >> (7 - uint(bitOffset%8))) & 1
}

func setBit(buf []byte, bitOffset int, value byte) {
	mask := byte(1 << (7 - uint(bitOffset%8)))
	if value == 0 {
		buf[bitOffset/8] &^= mask
		return
	}
	buf[bitOffset/8] |= mask
}

type selectedAccountDiffSpan struct {
	start         int
	end           int
	allowZeroLive bool
}

func selectedAccountRequestDiffSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	if len(capturedRequest) != len(liveRequest) {
		return nil
	}
	var spans []selectedAccountDiffSpan
	for i := 0; i < len(capturedRequest); {
		if capturedRequest[i] == liveRequest[i] {
			i++
			continue
		}
		start := i
		for i < len(capturedRequest) && capturedRequest[i] != liveRequest[i] {
			i++
		}
		spans = append(spans, selectedAccountDiffSpan{start: start, end: i})
	}
	return spans
}

func (s *Server) rewriteCaptureReplayActivityEndpoint(id uint16, payload []byte) ([]byte, bool) {
	if id != 0x11 || strings.TrimSpace(s.ReplayActivityEndpoint) == "" {
		return payload, false
	}
	if len(payload) != 18 || binary.BigEndian.Uint16(payload[:2]) != 200 {
		return payload, false
	}
	host, portText, err := net.SplitHostPort(strings.TrimSpace(s.ReplayActivityEndpoint))
	if err != nil {
		return payload, false
	}
	ip := net.ParseIP(host).To4()
	if ip == nil {
		return payload, false
	}
	port, err := strconv.ParseUint(portText, 10, 32)
	if err != nil {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	copy(out[10:14], ip)
	binary.BigEndian.PutUint32(out[14:18], uint32(port))
	return out, true
}

func (s *Server) rewriteCaptureReplayPeerUDPEndpoint(id uint16, payload []byte) ([]byte, bool) {
	if id == 0x12d {
		return s.rewriteCaptureReplayActivityStatePeerUDPEndpoint(payload)
	}
	peerEndpoint := strings.TrimSpace(s.ReplayPeerUDPEndpoint)
	if id != 0x2b || peerEndpoint == "" {
		return payload, false
	}
	spans := capturedDemonwarePeerRecordSpans(payload)
	if len(spans) == 0 {
		return payload, false
	}

	var sockAddr []byte
	switch captureReplayPeerUDPEndpointMode(peerEndpoint) {
	case "empty":
		return rewriteCapturedTwoBPeerRecordToNoPeers(payload)
	case "zero":
		sockAddr = make([]byte, demonwareSockAddrWireLen)
	case "drop":
		return payload, false
	default:
		var ok bool
		sockAddr, ok = demonwareSockAddrForEndpoint(peerEndpoint)
		if !ok {
			return payload, false
		}
	}

	out := append([]byte(nil), payload...)
	for _, span := range spans {
		record := out[span.start:span.end]
		copy(record[8:14], sockAddr)
		copy(record[26:32], sockAddr)
	}
	return out, true
}

func (s *Server) rewriteCaptureReplayActivityStatePeerUDPEndpoint(payload []byte) ([]byte, bool) {
	endpoint := s.captureReplayActivityStateUDPEndpoint()
	if endpoint == "" {
		return payload, false
	}
	if !looksLikeCapturedActivityStatePeerPayload(payload) {
		return payload, false
	}

	var sockAddr []byte
	var ip []byte
	switch captureReplayPeerUDPEndpointMode(endpoint) {
	case "empty", "zero":
		sockAddr = make([]byte, demonwareSockAddrWireLen)
		ip = make([]byte, 4)
	case "drop":
		return payload, false
	default:
		var ok bool
		sockAddr, ok = demonwareSockAddrForEndpoint(endpoint)
		if !ok {
			return payload, false
		}
		ip = sockAddr[:4]
	}

	out := append([]byte(nil), payload...)
	copy(out[0x1a:0x20], sockAddr)
	copy(out[0x2c:0x32], sockAddr)
	copy(out[0x6c:0x70], ip)
	if bytes.Equal(out, payload) {
		return payload, false
	}
	return out, true
}

func (s *Server) captureReplayActivityStateUDPEndpoint() string {
	if endpoint := strings.TrimSpace(s.ReplayActivityStateUDPEndpoint); endpoint != "" {
		return endpoint
	}
	return strings.TrimSpace(s.ReplayPeerUDPEndpoint)
}

func looksLikeCapturedActivityStatePeerPayload(payload []byte) bool {
	if len(payload) != 0x74 {
		return false
	}
	if !bytes.Equal(payload[0x18:0x1a], []byte{0x00, 0x24}) {
		return false
	}
	if !bytes.Equal(payload[0x20:0x2c], []byte{0x00, 0xff, 0x00, 0xff, 0x00, 0x00, 0x00, 0xff, 0x00, 0xff, 0x00, 0x00}) {
		return false
	}
	if !bytes.Equal(payload[0x68:0x6c], []byte{0x0c, 0x02, 0x00, 0x04}) {
		return false
	}
	return true
}

func rewriteCapturedTwoBPeerRecordToNoPeers(payload []byte) ([]byte, bool) {
	if len(capturedDemonwarePeerRecordSpans(payload)) == 0 {
		return payload, false
	}
	if len(payload) < 5 || binary.BigEndian.Uint16(payload[:2]) != 0x00c8 || capturedTwoBStatusSubtype(payload) != 0x01 {
		return payload, false
	}
	token, ok := protoRawVarintField(payload, 2, 0x10)
	if !ok {
		return payload, false
	}
	out := make([]byte, 0, 2+2+len(token)+5)
	out = append(out, 0x00, 0xc8, 0x08, 0x01, 0x10)
	out = append(out, token...)
	out = append(out, 0x1a, 0x03, 0x10, 0x90, 0x03)
	return out, true
}

func (s *Server) suppressCaptureReplayPeerUDPFrame(id uint16, payload []byte) bool {
	if id != 0x2b || captureReplayPeerUDPEndpointMode(s.ReplayPeerUDPEndpoint) != "drop" {
		return false
	}
	return len(capturedDemonwarePeerRecordSpans(payload)) != 0
}

type capturedDemonwarePeerRecordSpan struct {
	start int
	end   int
}

func capturedDemonwarePeerRecordSpans(payload []byte) []capturedDemonwarePeerRecordSpan {
	var spans []capturedDemonwarePeerRecordSpan
	for i := 0; i+2+60 <= len(payload); i++ {
		if payload[i] != 0x0a || payload[i+1] != 0x3c {
			continue
		}
		record := payload[i+2 : i+2+60]
		if !looksLikeCapturedDemonwarePeerRecord(record) {
			continue
		}
		spans = append(spans, capturedDemonwarePeerRecordSpan{start: i + 2, end: i + 2 + 60})
	}
	return spans
}

func captureReplayPeerUDPEndpointMode(endpoint string) string {
	switch strings.ToLower(strings.TrimSpace(endpoint)) {
	case "none", "empty", "no-p2p", "nop2p":
		return "empty"
	case "zero", "zeros":
		return "zero"
	case "drop", "suppress", "omit":
		return "drop"
	default:
		return ""
	}
}

func demonwareSockAddrForEndpoint(endpoint string) ([]byte, bool) {
	host, portText, err := net.SplitHostPort(strings.TrimSpace(endpoint))
	if err != nil {
		return nil, false
	}
	ip := net.ParseIP(host).To4()
	if ip == nil {
		return nil, false
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return nil, false
	}
	out := make([]byte, demonwareSockAddrWireLen)
	copy(out[:4], ip)
	binary.LittleEndian.PutUint16(out[4:6], uint16(port))
	return out, true
}

func looksLikeCapturedDemonwarePeerRecord(record []byte) bool {
	if len(record) != 60 {
		return false
	}
	private := record[8:14]
	public := record[26:32]
	if capturedAllZeroBytes(private) || capturedAllZeroBytes(public) {
		return false
	}
	if binary.LittleEndian.Uint16(private[4:6]) == 0 || binary.LittleEndian.Uint16(public[4:6]) == 0 {
		return false
	}
	return true
}
