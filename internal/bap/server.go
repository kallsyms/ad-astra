package bap

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultMaxLoggedRead = 4096

type Server struct {
	Addr                                                            string
	MaxLoggedRead                                                   int
	PushMode                                                        string
	PushHex                                                         string
	PushTrigger                                                     string
	PushStartDelay                                                  time.Duration
	PushDelay                                                       time.Duration
	PushDelays                                                      string
	PushCadence                                                     string
	PushRewriteSelectedAccountToken                                 bool
	ZeroAResponse                                                   string
	ZeroATrigger                                                    string
	ZeroADelay                                                      time.Duration
	ZeroAOrder                                                      string
	ReplayCapture                                                   string
	ReplayActivityCapture                                           string
	ReplayActivityConnection                                        string
	ReplayActivityEndpoint                                          string
	ReplayPeerUDPEndpoint                                           string
	ReplayActivityStateUDPEndpoint                                  string
	ReplayForceAfterKeepalive                                       int
	ReplayForceAfterKeepalives                                      []int
	ReplayForceServerOnly                                           bool
	ReplayPrimeActivityClear                                        bool
	ReplayActivityPacing                                            bool
	ReplayActivityPacingMax                                         time.Duration
	ReplaySelectedAccountJoinResponseDelay                          time.Duration
	ReplaySelectedAccountFinalStatusDelay                           time.Duration
	ReplaySelectedAccountJoinResponseGateFile                       string
	ReplaySelectedAccountActivityPrepReadyFile                      string
	ReplayEndpointLaunchTailDelay                                   time.Duration
	ReplayEndpointLaunchTailSkip                                    int
	ReplayEndpointLaunchTailLimit                                   int
	ReplayLaunchSubtypeDelay                                        time.Duration
	ReplayPreferNoPeerChallenge                                     bool
	ReplayPreserveZeroActivityToken                                 bool
	ReplaySuppressActivityPromotion                                 bool
	ReplaySuppressStatusPromotion                                   bool
	ReplaySuppressLaunchPromotion                                   bool
	ReplaySuppressLaunchSkipped                                     bool
	ReplayPreservePreActivityLaunchRecords                          bool
	ReplaySelectedAccountAllow25To23                                bool
	ReplaySelectedAccountAllow25Across24To15                        bool
	ReplaySelectedAccountAllow25Across24To15AfterSeen15             bool
	ReplaySelectedAccount25CrossContinuationExchangeLimit           int
	ReplaySelectedAccountSynthetic2FStatus                          bool
	ReplaySelectedAccountAllowPost2F                                bool
	ReplaySelectedAccountAllowPost25                                bool
	ReplaySelectedAccountPost25PollFullContinuation                 bool
	ReplaySelectedAccountPost25PollBurstContinuation                bool
	ReplaySelectedAccountPost25PollExactOnly                        bool
	ReplaySelectedAccountPost25PollStatusOnly                       bool
	ReplayActivitySelectedAccountAllowPost25                        bool
	ReplayActivitySelectedAccountPost25PollFullContinuation         bool
	ReplayActivitySelectedAccountPost25PollBurstContinuation        bool
	ReplayActivitySelectedAccountPost25PollExactOnly                bool
	ReplayActivitySelectedAccountPost25PollStatusOnly               bool
	ReplaySelectedAccountStatusOnPreservedNonStatus15Polls          bool
	ReplayActivitySelectedAccountStatusOnPreservedNonStatus15Polls  bool
	ReplaySelectedAccountStrict06ResponseBurstMatch                 bool
	ReplayActivitySelectedAccountStrict06ResponseBurstMatch         bool
	ReplayActivitySelectedAccountReleaseResponding24AfterPolls      int
	ReplayActivitySelectedAccountReleaseResponding25AfterPolls      int
	ReplayActivitySelectedAccountReleaseNoResponse24AfterPolls      int
	ReplaySelectedAccountReleaseNonStatus06AfterPolls               int
	ReplayActivitySelectedAccountReleaseNonStatus06AfterPolls       int
	ReplaySelectedAccountReleaseNonStatus15AfterPolls               int
	ReplayActivitySelectedAccountReleaseNonStatus15AfterPolls       int
	ReplaySelectedAccountReleaseNonStatus15ToLiveAfterPolls         int
	ReplayActivitySelectedAccountReleaseNonStatus15ToLiveAfterPolls int
	ReplaySelectedAccountReleaseTerminal15AfterPolls                int
	ReplayActivitySelectedAccountReleaseTerminal15AfterPolls        int
	ReplaySelectedAccountPreferPost30Polls                          bool
	ReplaySelectedAccountPost30NoResponse25                         bool
	ReplaySelectedAccountPromotePostProbe25                         bool
	ReplaySelectedAccountPromotePostProbe15                         bool
	ReplaySelectedAccountAllow15As30                                bool
	ReplaySelectedAccountAllow15As11                                bool
	ReplaySelectedAccountAllow0FAs30                                bool
	ReplaySelectedAccountDeferShort15At24                           bool
	ReplaySelectedAccountPromotePost15Skipped24Response             bool
	ReplaySelectedAccountPostTail12Delay                            time.Duration
	ReplaySelectedAccountDropFirst25                                bool
	ReplaySelectedAccountProbeMode                                  string
	ReplayActivitySelectedAccountProbeMode                          string
	ReplaySelectedAccountRewriteMode                                string
	ReplaySelectedAccount30StatusRewriteMode                        string
	ReplaySelectedAccountTerminal                                   string
	ReplayActivitySelectedTerminal                                  string
	ReplayActivityAuthorityOverride                                 string
	ReplayDemoVaultGjallarhorn                                      bool
	ReplayDemoVaultGjallarhornIncidentOrdinal                       int
	ReplayDemoVaultItemKindOverride                                 uint16
	ReplayDemoCharacterItemTargetKey                                uint64
	ReplayDemoCharacterItemSourceKind                               uint16
	ReplayDemoCharacterItemKindOverride                             uint16
	ReplayDemoCharacterItemRewriteMode                              string
	ReplayCoordinator                                               *ReplayCoordinator
	Tracer                                                          *FrameTracer
	replayCacheMu                                                   sync.Mutex
	replayCache                                                     map[string]*captureReplay
	replayActivityConnectionMu                                      sync.Mutex
	replayActivityConnectionNext                                    int
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	if s.Addr == "" {
		return nil
	}

	// Capture parsing is intentionally done before the listener is published.
	// The larger preservation captures take multiple seconds to decode under
	// RPCS3 load. Doing that work only after an activity client connects shifts
	// the selected-account handshake and the related main-BAP resource pushes
	// well past their captured causal window.
	s.preloadCaptureReplays()

	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	slog.Info("bap listening", "addr", s.Addr)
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
	remote := conn.RemoteAddr().String()
	slog.Info("bap client connected",
		"remote", remote,
		"activity_replay", s.replayLocalAddrIsActivity(conn.LocalAddr().String()),
		"activity_authority_override", s.ReplayActivityAuthorityOverride,
	)

	state := bapConnState{traceConnIndex: -1}
	if s.Tracer != nil {
		state.traceConnIndex = s.Tracer.RecordConnection(remote, conn.LocalAddr().String())
	}
	activityReplay := s.replayLocalAddrIsActivity(conn.LocalAddr().String())
	state.activityReplay = activityReplay
	if activityReplay && s.ReplayCoordinator != nil {
		s.ReplayCoordinator.markActivityReplayStartedForRootRewrite()
	}
	replayPath := s.captureReplayPath(activityReplay)
	if replayPath != "" {
		replay, err := s.loadCaptureReplayCached(replayPath)
		if err != nil {
			slog.Warn("bap capture replay disabled", "remote", remote, "path", replayPath, "err", err)
		} else {
			peerEndpointMode := captureReplayPeerUDPEndpointMode(s.ReplayPeerUDPEndpoint)
			replayOptions := s.captureReplaySessionOptions(activityReplay)
			state.replay = replay.newSessionWithOptions(replayOptions)
			selectedPort, selectedPolicy := s.selectCaptureReplayConnectionForLocalPort(state.replay, conn.LocalAddr().String())
			slog.Info("bap capture replay loaded",
				"remote", remote,
				"path", replayPath,
				"connections", len(replay.connections),
				"peer_udp_endpoint_mode", peerEndpointMode,
				"endpoint_bypasses_launch_subtype", replayOptions.BypassLaunchSubtypeForEndpoint,
				"selected_account_allow_25_to_23", replayOptions.SelectedAccountAllow25To23,
				"selected_account_allow_25_across_24_to_15", replayOptions.SelectedAccountAllow25Across24To15,
				"selected_account_allow_25_across_24_to_15_after_seen15", replayOptions.SelectedAccountAllow25Across24To15AfterSeen15,
				"selected_account_25_cross_continuation_exchange_limit", replayOptions.SelectedAccount25CrossContinuationExchangeLimit,
				"selected_account_allow_post_2f_poll_continuation", replayOptions.SelectedAccountAllowPost2FPoll,
				"selected_account_allow_post_25_poll_continuation", replayOptions.SelectedAccountAllowPost25Poll,
				"selected_account_post_25_poll_full_continuation", replayOptions.SelectedAccountPost25PollFullContinuation,
				"selected_account_post_25_poll_burst_continuation", replayOptions.SelectedAccountPost25PollBurstContinuation,
				"selected_account_post_25_poll_exact_only", replayOptions.SelectedAccountPost25PollExactOnly,
				"selected_account_post_25_poll_status_only", replayOptions.SelectedAccountPost25PollStatusOnly,
				"selected_account_prefer_post30_polls", replayOptions.SelectedAccountPreferPost30Polls,
				"selected_account_post30_no_response_25", replayOptions.SelectedAccountPost30NoResponse25,
				"selected_account_promote_post_probe_25", replayOptions.SelectedAccountPromotePostProbe25,
				"selected_account_promote_post_probe_15", replayOptions.SelectedAccountPromotePostProbe15,
				"selected_account_allow_15_as_30", replayOptions.SelectedAccountAllow15As30,
				"selected_account_allow_15_as_11", replayOptions.SelectedAccountAllow15As11,
				"selected_account_allow_0f_as_30", replayOptions.SelectedAccountAllow0FAs30,
				"selected_account_disable_pre30_short15_borrow", replayOptions.SelectedAccountDisablePre30Short15Borrow,
				"selected_account_defer_first_pre30_poll_for_native_30", replayOptions.SelectedAccountDeferFirstPre30PollForNative30,
				"selected_account_normalize_late_25_mars_heartbeat", replayOptions.SelectedAccountNormalizeLate25MarsHeartbeat,
				"selected_account_promote_patrol_primary_state_at_25", replayOptions.SelectedAccountPromotePatrolPrimaryStateAt25,
				"selected_account_republish_patrol_primary_ready_state", replayOptions.SelectedAccountRepublishPatrolPrimaryReadyState,
				"selected_account_defer_short_15_at_24", replayOptions.SelectedAccountDeferShort15At24,
				"selected_account_promote_post15_skipped_24_response", replayOptions.SelectedAccountPromotePost15Skipped24Response,
				"selected_account_post_tail_12_delay", s.ReplaySelectedAccountPostTail12Delay,
				"selected_account_release_nonstatus_15_to_live_after_polls", replayOptions.SelectedAccountReleaseNonStatus15ToLiveAfterPolls,
				"selected_account_release_terminal_15_after_polls", replayOptions.SelectedAccountReleaseTerminal15AfterPolls,
				"selected_account_probe_mode", replayOptions.SelectedAccountProbeMode,
				"selected_account_rewrite_mode", normalizeSelectedAccountRewriteMode(s.ReplaySelectedAccountRewriteMode),
				"selected_account_30_status_rewrite_mode", replayOptions.SelectedAccount30StatusRewriteMode,
				"selected_account_terminal_mode", replayOptions.SelectedAccountTerminalMode,
				"selected_server_port", selectedPort,
				"selected_connection_index", state.replay.selectedConnectionIndex(),
				"selected_connection_policy", selectedPolicy,
			)
			if s.shouldPrimeActivityClear(selectedPort) {
				slog.Info("bap capture replay priming activity clear response", "remote", remote, "selected_server_port", selectedPort)
				s.sendCaptureReplayClearResponse(conn, remote, &state, 0x1e)
			}
		}
	}
	if s.ReplayDemoVaultGjallarhorn && s.ReplayCoordinator != nil && !activityReplay {
		s.ReplayCoordinator.registerDemoVaultMainConnection(s, conn, remote, &state)
	}
	defer func() {
		if s.ReplayCoordinator != nil {
			s.ReplayCoordinator.clearEndpointLaunchTailForState(&state)
			s.ReplayCoordinator.clearDemoVaultMainConnectionForState(&state)
		}
		slog.Info("bap session summary",
			"remote", remote,
			"client_messages", describeMessageIDs(state.clientMessages),
			"server_messages", describeMessageIDs(state.serverMessages),
			"pushes_sent", describePushes(state.sentPushes),
			"push_index", state.pushIndex,
			"push_count", len(state.pushes),
			"pending_0a_response", len(state.pendingZeroAReplies) > 0,
		)
		_ = conn.Close()
	}()

	maxRead := s.MaxLoggedRead
	if maxRead <= 0 {
		maxRead = defaultMaxLoggedRead
	}
	buf := make([]byte, maxRead)
	var pending []byte

	for {
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		n, err := conn.Read(buf)
		if n > 0 {
			slog.Info("bap client frame",
				"remote", remote,
				"bytes", n,
				"hex", hex.EncodeToString(buf[:n]),
			)
			pending = append(pending, buf[:n]...)
			pending = s.handleFrames(conn, remote, pending, &state)
		}
		if err == nil {
			continue
		}
		if errors.Is(err, io.EOF) {
			slog.Info("bap client disconnected", "remote", remote)
			return
		}
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			select {
			case <-ctx.Done():
				return
			default:
				continue
			}
		}
		slog.Warn("bap client read failed", "remote", remote, "err", err)
		return
	}
}

func (s *Server) preloadCaptureReplays() {
	seen := make(map[string]struct{}, 2)
	for _, path := range []string{s.ReplayCapture, s.ReplayActivityCapture} {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		resolved := resolveCaptureReplayPath(path)
		if _, ok := seen[resolved]; ok {
			continue
		}
		seen[resolved] = struct{}{}
		started := time.Now()
		replay, err := s.loadCaptureReplayCached(path)
		if err != nil {
			slog.Warn("bap capture replay preload failed", "path", path, "err", err)
			continue
		}
		slog.Info("bap capture replay preloaded",
			"path", path,
			"connections", len(replay.connections),
			"duration_ms", time.Since(started).Milliseconds(),
		)
	}
}

func (s *Server) loadCaptureReplayCached(path string) (*captureReplay, error) {
	resolved := resolveCaptureReplayPath(path)
	s.replayCacheMu.Lock()
	defer s.replayCacheMu.Unlock()
	if replay := s.replayCache[resolved]; replay != nil {
		return replay, nil
	}
	replay, err := loadCaptureReplay(path)
	if err != nil {
		return nil, err
	}
	if s.replayCache == nil {
		s.replayCache = make(map[string]*captureReplay)
	}
	s.replayCache[resolved] = replay
	return replay, nil
}

func (s *Server) captureReplayPath(activityReplay bool) string {
	if activityReplay {
		if path := strings.TrimSpace(s.ReplayActivityCapture); path != "" {
			return path
		}
	}
	return strings.TrimSpace(s.ReplayCapture)
}

func (s *Server) captureReplaySessionOptions(activityReplay bool) captureReplaySessionOptions {
	terminalMode := s.ReplaySelectedAccountTerminal
	probeMode := s.ReplaySelectedAccountProbeMode
	allowPost25 := s.ReplaySelectedAccountAllowPost25
	post25FullContinuation := s.ReplaySelectedAccountPost25PollFullContinuation
	post25BurstContinuation := s.ReplaySelectedAccountPost25PollBurstContinuation
	post25ExactOnly := s.ReplaySelectedAccountPost25PollExactOnly
	post25StatusOnly := s.ReplaySelectedAccountPost25PollStatusOnly
	statusOnPreservedNonStatus15Polls := s.ReplaySelectedAccountStatusOnPreservedNonStatus15Polls
	strict06ResponseBurstMatch := s.ReplaySelectedAccountStrict06ResponseBurstMatch
	releaseResponding24AfterPolls := 0
	releaseResponding25AfterPolls := 0
	releaseNoResponse24AfterPolls := 0
	releaseNonStatus06AfterPolls := s.ReplaySelectedAccountReleaseNonStatus06AfterPolls
	releaseNonStatus15AfterPolls := s.ReplaySelectedAccountReleaseNonStatus15AfterPolls
	releaseNonStatus15ToLiveAfterPolls := s.ReplaySelectedAccountReleaseNonStatus15ToLiveAfterPolls
	releaseTerminal15AfterPolls := s.ReplaySelectedAccountReleaseTerminal15AfterPolls
	if activityReplay {
		if activityTerminalMode := strings.TrimSpace(s.ReplayActivitySelectedTerminal); activityTerminalMode != "" {
			terminalMode = activityTerminalMode
		}
		if activityProbeMode := strings.TrimSpace(s.ReplayActivitySelectedAccountProbeMode); activityProbeMode != "" {
			probeMode = activityProbeMode
		}
		allowPost25 = allowPost25 || s.ReplayActivitySelectedAccountAllowPost25
		post25FullContinuation = post25FullContinuation || s.ReplayActivitySelectedAccountPost25PollFullContinuation
		post25BurstContinuation = post25BurstContinuation || s.ReplayActivitySelectedAccountPost25PollBurstContinuation
		post25ExactOnly = post25ExactOnly || s.ReplayActivitySelectedAccountPost25PollExactOnly
		post25StatusOnly = post25StatusOnly || s.ReplayActivitySelectedAccountPost25PollStatusOnly
		statusOnPreservedNonStatus15Polls = statusOnPreservedNonStatus15Polls || s.ReplayActivitySelectedAccountStatusOnPreservedNonStatus15Polls
		strict06ResponseBurstMatch = strict06ResponseBurstMatch || s.ReplayActivitySelectedAccountStrict06ResponseBurstMatch
		releaseResponding24AfterPolls = s.ReplayActivitySelectedAccountReleaseResponding24AfterPolls
		releaseResponding25AfterPolls = s.ReplayActivitySelectedAccountReleaseResponding25AfterPolls
		releaseNoResponse24AfterPolls = s.ReplayActivitySelectedAccountReleaseNoResponse24AfterPolls
		if s.ReplayActivitySelectedAccountReleaseNonStatus06AfterPolls > 0 {
			releaseNonStatus06AfterPolls = s.ReplayActivitySelectedAccountReleaseNonStatus06AfterPolls
		}
		if s.ReplayActivitySelectedAccountReleaseNonStatus15AfterPolls > 0 {
			releaseNonStatus15AfterPolls = s.ReplayActivitySelectedAccountReleaseNonStatus15AfterPolls
		}
		if s.ReplayActivitySelectedAccountReleaseNonStatus15ToLiveAfterPolls > 0 {
			releaseNonStatus15ToLiveAfterPolls = s.ReplayActivitySelectedAccountReleaseNonStatus15ToLiveAfterPolls
		}
		if s.ReplayActivitySelectedAccountReleaseTerminal15AfterPolls > 0 {
			releaseTerminal15AfterPolls = s.ReplayActivitySelectedAccountReleaseTerminal15AfterPolls
		}
	}
	return captureReplaySessionOptions{
		PreserveZeroActivityEndpointToken:                s.ReplayPreserveZeroActivityToken,
		PreferNoPeerApplicationChallenge:                 s.ReplayPreferNoPeerChallenge,
		BypassLaunchSubtypeForEndpoint:                   captureReplayPeerEndpointBypassesLaunchSubtype(s.ReplayPeerUDPEndpoint),
		SuppressActivityStatePromotion:                   s.ReplaySuppressActivityPromotion,
		SuppressStatusReportPromotion:                    s.ReplaySuppressStatusPromotion,
		SuppressLaunchSubtypePromotion:                   s.ReplaySuppressLaunchPromotion,
		SuppressLaunchSkippedPromotion:                   s.ReplaySuppressLaunchSkipped,
		PreservePreActivityLaunchCompletionRecords:       s.ReplayPreservePreActivityLaunchRecords,
		SelectedAccountAllow25To23:                       s.ReplaySelectedAccountAllow25To23,
		SelectedAccountAllow25Across24To15:               s.ReplaySelectedAccountAllow25Across24To15,
		SelectedAccountAllow25Across24To15AfterSeen15:    s.ReplaySelectedAccountAllow25Across24To15AfterSeen15,
		SelectedAccount25CrossContinuationExchangeLimit:  s.ReplaySelectedAccount25CrossContinuationExchangeLimit,
		SelectedAccountSynthetic2FStatus:                 s.ReplaySelectedAccountSynthetic2FStatus,
		SelectedAccountAllowPost2FPoll:                   s.ReplaySelectedAccountAllowPost2F,
		SelectedAccountAllowPost25Poll:                   allowPost25,
		SelectedAccountPost25PollFullContinuation:        post25FullContinuation,
		SelectedAccountPost25PollBurstContinuation:       post25BurstContinuation,
		SelectedAccountPost25PollExactOnly:               post25ExactOnly,
		SelectedAccountPost25PollStatusOnly:              post25StatusOnly,
		SelectedAccountStatusOnPreservedNonStatus15Polls: statusOnPreservedNonStatus15Polls,
		SelectedAccountStrict06ResponseBurstMatch:        strict06ResponseBurstMatch,
		SelectedAccountPreferPost30Polls:                 s.ReplaySelectedAccountPreferPost30Polls,
		SelectedAccountPost30NoResponse25:                s.ReplaySelectedAccountPost30NoResponse25,
		SelectedAccountPromotePostProbe25:                s.ReplaySelectedAccountPromotePostProbe25,
		SelectedAccountPromotePostProbe15:                s.ReplaySelectedAccountPromotePostProbe15,
		SelectedAccountAllow15As30:                       s.ReplaySelectedAccountAllow15As30,
		SelectedAccountAllow15As11:                       s.ReplaySelectedAccountAllow15As11,
		SelectedAccountAllow0FAs30:                       s.ReplaySelectedAccountAllow0FAs30,
		// A sibling-branch short-0x15 burst carries that sibling's activity
		// identity. Injecting it into a forced-destination replay can replace the
		// deliberately preserved wrapper immediately before the load heartbeat.
		SelectedAccountDisablePre30Short15Borrow: activityReplay && strings.TrimSpace(s.ReplayActivityAuthorityOverride) != "",
		// Give the client one poll interval to perform its own kind-0x30 transition
		// before allowing replay fallback to cross that no-response boundary.
		SelectedAccountDeferFirstPre30PollForNative30: activityReplay && strings.TrimSpace(s.ReplayActivityAuthorityOverride) != "",
		// A client that does not take that transition emits the sentinel state word
		// in its late Mars-wrapper heartbeat. Normalize it only inside the replay
		// matcher so the authoritative server branch can continue to membership.
		SelectedAccountNormalizeLate25MarsHeartbeat:        activityReplay && strings.TrimSpace(s.ReplayActivityAuthorityOverride) != "",
		SelectedAccountDeferShort15At24:                    s.ReplaySelectedAccountDeferShort15At24,
		SelectedAccountPromotePost15Skipped24Response:      s.ReplaySelectedAccountPromotePost15Skipped24Response,
		SelectedAccountDropFirst25Status:                   s.ReplaySelectedAccountDropFirst25,
		SelectedAccountReleaseResponding24AfterPolls:       releaseResponding24AfterPolls,
		SelectedAccountReleaseResponding25AfterPolls:       releaseResponding25AfterPolls,
		SelectedAccountReleaseNoResponse24AfterPolls:       releaseNoResponse24AfterPolls,
		SelectedAccountReleaseNonStatus06AfterPolls:        releaseNonStatus06AfterPolls,
		SelectedAccountReleaseNonStatus15AfterPolls:        releaseNonStatus15AfterPolls,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls:  releaseNonStatus15ToLiveAfterPolls,
		SelectedAccountReleaseTerminal15AfterPolls:         releaseTerminal15AfterPolls,
		SelectedAccountProbeMode:                           probeMode,
		SelectedAccount30StatusRewriteMode:                 s.ReplaySelectedAccount30StatusRewriteMode,
		SelectedAccountTerminalMode:                        terminalMode,
		SelectedAccountPreservePatrolActivityStatePhase:    activityReplay && replayActivityAuthorityNeedsPatrolStatePhaseBridge(s.ReplayActivityAuthorityOverride),
		SelectedAccountDelayPatrolActivityStatePhaseTo25:   activityReplay && replayActivityAuthorityDelaysPatrolPrimaryStatePhase(s.ReplayActivityAuthorityOverride),
		SelectedAccountPromotePatrolPrimaryStateAt25:       activityReplay && replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(s.ReplayActivityAuthorityOverride),
		SelectedAccountPreservePatrolPrimaryLocalPost30:    activityReplay && replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(s.ReplayActivityAuthorityOverride),
		SelectedAccountRepublishPatrolPrimaryReadyState:    activityReplay && replayActivityAuthorityRepublishesPatrolPrimaryReadyState(s.ReplayActivityAuthorityOverride),
		SelectedAccountAllowPatrolMembershipEvent24Advance: activityReplay && replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(s.ReplayActivityAuthorityOverride),
		SelectedAccountAdaptPatrolPostMembershipSplit:      activityReplay && replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(s.ReplayActivityAuthorityOverride),
		SelectedAccountAllowPatrolCombinedLocalMembership:  activityReplay && replayActivityAuthorityAllowsPatrolCombinedLocalMembership(s.ReplayActivityAuthorityOverride),
	}
}

func captureReplayPeerEndpointBypassesLaunchSubtype(endpoint string) bool {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return false
	}
	switch captureReplayPeerUDPEndpointMode(endpoint) {
	case "empty", "zero":
		return true
	case "drop":
		return false
	}
	_, ok := demonwareSockAddrForEndpoint(endpoint)
	return ok
}

func (s *Server) shouldPrimeActivityClear(selectedPort string) bool {
	if !s.ReplayPrimeActivityClear || selectedPort == "" {
		return false
	}
	_, activityPort, err := net.SplitHostPort(strings.TrimSpace(s.ReplayActivityEndpoint))
	return err == nil && selectedPort == activityPort
}

func (s *Server) selectCaptureReplayConnectionForLocalPort(session *captureReplaySession, localAddr string) (string, string) {
	_, port, err := net.SplitHostPort(localAddr)
	if err != nil || port == "" {
		return "", ""
	}

	policy := "captured-server-port"
	if s.replayLocalPortIsActivity(port) {
		if indexText := strings.TrimSpace(s.ReplayActivityConnection); indexText != "" {
			sequence := strings.Split(indexText, ",")
			if len(sequence) > 1 {
				s.replayActivityConnectionMu.Lock()
				sequenceIndex := s.replayActivityConnectionNext
				if sequenceIndex >= len(sequence) {
					sequenceIndex = len(sequence) - 1
				}
				selectedText := strings.TrimSpace(sequence[sequenceIndex])
				index, sequenceErr := strconv.Atoi(selectedText)
				if sequenceErr == nil && session.selectConnectionByIndex(index) {
					s.replayActivityConnectionNext++
					s.replayActivityConnectionMu.Unlock()
					return port, "activity-connection-sequence"
				}
				s.replayActivityConnectionMu.Unlock()
				slog.Warn("bap capture replay activity connection sequence index unavailable",
					"port", port,
					"activity_connection", indexText,
					"selected_activity_connection", selectedText,
					"err", sequenceErr,
				)
			} else {
				index, err := strconv.Atoi(indexText)
				if err == nil && session.selectConnectionByIndex(index) {
					return port, "activity-connection-index"
				}
				slog.Warn("bap capture replay activity connection index unavailable",
					"port", port,
					"activity_connection", indexText,
					"err", err,
				)
			}
		}
	}
	if session.selectConnectionForServerPort(port) {
		return port, policy
	}
	if s.replayLocalPortIsActivity(port) && selectFirstActivityCaptureConnection(session) {
		return port, "first-activity-connection"
	}
	return "", policy
}

func (s *Server) replayLocalAddrIsActivity(localAddr string) bool {
	_, port, err := net.SplitHostPort(localAddr)
	return err == nil && s.replayLocalPortIsActivity(port)
}

func (s *Server) replayLocalPortIsActivity(port string) bool {
	_, activityPort, err := net.SplitHostPort(strings.TrimSpace(s.ReplayActivityEndpoint))
	return err == nil && activityPort == port
}

func selectFirstActivityCaptureConnection(session *captureReplaySession) bool {
	if session == nil || session.capture == nil {
		return false
	}
	for i := range session.capture.connections {
		if session.capture.connections[i].firstEncryptedClientID == 0x06 {
			return session.selectConnectionByIndex(i)
		}
	}
	return false
}

type bapConnState struct {
	crypto               sessionCrypto
	cryptoReady          bool
	pushSent             bool
	pushesReady          bool
	pushes               []appPush
	pushIndex            int
	triggerPushSent      map[string]bool
	nextPushSeq          uint32
	pendingZeroAContext  uint32
	pendingZeroAReplies  []generatedBAPResponse
	pendingZeroANext     bool
	stage20ZeroARequests int
	keepaliveRequests    int
	clientMessages       []uint16
	serverMessages       []uint16
	sentPushes           []appPush
	replay               *captureReplaySession
	resourceSequences    map[resourceParentKey]uint32
	selectedAccount12s   int
	demoVaultItemSent    bool
	writeMu              sync.Mutex
	activityReplay       bool
	traceConnIndex       int
}

func (s *Server) traceFrame(state *bapConnState, direction string, frameKind int, msgID uint16, context uint32, payload []byte) {
	if s.Tracer == nil || state == nil || state.traceConnIndex < 0 {
		return
	}
	s.Tracer.RecordFrame(state.traceConnIndex, direction, frameKind, msgID, context, payload)
}

func (s *Server) handleFrames(conn net.Conn, remote string, pending []byte, state *bapConnState) []byte {
	for len(pending) >= 6 {
		bodyLen := int(binary.BigEndian.Uint32(pending[2:6]))
		frameLen := 6 + bodyLen
		if pending[0] != 0x01 || bodyLen < 0 {
			slog.Warn("bap unknown frame prefix",
				"remote", remote,
				"pending", len(pending),
				"hex", hex.EncodeToString(pending[:min(len(pending), 32)]),
			)
			return nil
		}
		if len(pending) < frameLen {
			return pending
		}

		body := pending[6:frameLen]
		switch pending[1] {
		case 0x02:
			if bodyLen < 6 {
				slog.Warn("bap short clear frame", "remote", remote, "body_len", bodyLen)
				return nil
			}
			s.handleClearFrame(conn, remote, body, state)
		case 0x01:
			s.handleEncryptedFrame(conn, remote, body, state)
		default:
			slog.Warn("bap unknown frame kind",
				"remote", remote,
				"kind", pending[1],
				"body_len", bodyLen,
				"hex", hex.EncodeToString(pending[:min(len(pending), 32)]),
			)
		}

		pending = pending[frameLen:]
	}
	return pending
}

func (s *Server) handleClearFrame(conn net.Conn, remote string, body []byte, state *bapConnState) {
	msgID := binary.BigEndian.Uint16(body[0:2])
	context := binary.BigEndian.Uint32(body[2:6])
	payload := body[6:]
	s.traceFrame(state, "client_to_server", 2, msgID, context, payload)
	state.recordClientMessage(msgID)
	slog.Info("bap message",
		"remote", remote,
		"id", msgID,
		"name", bapMessageName(msgID),
		"context", context,
		"body_len", len(body),
		"payload_len", len(payload),
	)
	if state.replay != nil {
		switch msgID {
		case 0x1e:
			if s.sendCaptureReplayClearResponse(conn, remote, state, msgID) {
				return
			}
		case 0x19:
			if s.sendCaptureReplayLoginResponse(conn, remote, state, context) {
				return
			}
		}
	}
	if msgID != 0x19 {
		return
	}

	reply := loginResponseForContext(context)
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap response write failed", "remote", remote, "err", err)
		return
	}
	s.traceFrame(state, "server_to_client", 2, 0x1a, context, reply[12:])
	state.crypto = newSessionCrypto()
	state.cryptoReady = true
	state.recordServerMessage(0x1a)
	slog.Info("bap response sent",
		"remote", remote,
		"id", 0x1a,
		"name", bapMessageName(0x1a),
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
}

func (s *Server) handleEncryptedFrame(conn net.Conn, remote string, body []byte, state *bapConnState) {
	if !state.cryptoReady {
		slog.Warn("bap encrypted frame before session crypto", "remote", remote, "body_len", len(body))
		return
	}
	if len(body) < bapGCMTagSize {
		slog.Warn("bap short encrypted frame", "remote", remote, "body_len", len(body))
		return
	}

	tag := body[:bapGCMTagSize]
	ciphertext := body[bapGCMTagSize:]
	plaintext, err := state.crypto.openClientFrame(tag, ciphertext)
	if err != nil {
		slog.Warn("bap encrypted frame decrypt failed",
			"remote", remote,
			"body_len", len(body),
			"err", err,
			"hex", hex.EncodeToString(body),
		)
		return
	}
	if len(plaintext) < 6 {
		slog.Warn("bap decrypted frame too short",
			"remote", remote,
			"plaintext_len", len(plaintext),
			"plaintext_hex", hex.EncodeToString(plaintext),
		)
		return
	}

	msgID := binary.BigEndian.Uint16(plaintext[0:2])
	context := binary.BigEndian.Uint32(plaintext[2:6])
	payload := plaintext[6:]
	s.traceFrame(state, "client_to_server", 1, msgID, context, payload)
	stage20ZeroARequestIndex := 0
	if msgID == 0x0a && isStage20GeneratedRequest(payload) {
		state.stage20ZeroARequests++
		stage20ZeroARequestIndex = state.stage20ZeroARequests
	}
	keepaliveIndex := 0
	if msgID == 0xfa {
		state.keepaliveRequests++
		keepaliveIndex = state.keepaliveRequests
	}
	state.recordClientMessage(msgID)
	logArgs := []any{
		"remote", remote,
		"id", msgID,
		"name", bapMessageName(msgID),
		"context", context,
		"payload_len", len(payload),
		"stage20_0a_index", stage20ZeroARequestIndex,
		"keepalive_index", keepaliveIndex,
		"plaintext_hex", hex.EncodeToString(plaintext),
	}
	logArgs = append(logArgs, stage20GeneratedRequestLogAttrs(payload)...)
	logArgs = append(logArgs, generatedRequestLogAttrs(msgID, payload)...)
	logArgs = append(logArgs, selectedAccountRequestLogAttrs(msgID, payload)...)
	slog.Info("bap encrypted message", logArgs...)
	if msgID == 0x17 {
		if s.sendIdentityLookupResponse(conn, remote, state, context, payload) {
			return
		}
	}
	if state.replay != nil {
		if s.sendCaptureReplayEncryptedResponses(conn, remote, state, msgID, context, payload) {
			if msgID == 0xfa {
				s.maybeForceCaptureReplayAfterKeepalive(conn, remote, state, keepaliveIndex)
			}
			s.maybeSendPush(conn, remote, state, msgID, stage20ZeroARequestIndex)
			return
		}
	}
	if msgID == 0x06 && state.replay != nil {
		if s.sendGeneratedServiceSelectResponse(conn, remote, state, context) {
			return
		}
	}
	if msgID == 0x0a {
		responses, shouldReply, err := buildZeroAResponsesForStage20Request(s.ZeroAResponse, payload, stage20ZeroARequestIndex)
		if err != nil {
			slog.Warn("bap 0x0a response build failed", "remote", remote, "mode", s.ZeroAResponse, "err", err)
			return
		}
		if !shouldReply {
			slog.Info("bap 0x0a response disabled", "remote", remote, "context", context)
			s.maybeSendPush(conn, remote, state, msgID, stage20ZeroARequestIndex)
			return
		}
		if s.shouldQueueZeroAResponse(stage20ZeroARequestIndex) {
			state.pendingZeroAContext = context
			state.pendingZeroAReplies = responses
			slog.Info("bap 0x0a encrypted response queued",
				"remote", remote,
				"context", context,
				"mode", zeroAResponseMode(s.ZeroAResponse),
				"trigger", s.zeroATrigger(),
				"response_count", len(responses),
				"responses", describeGeneratedResponses(responses),
			)
			return
		}
		s.sendZeroAResponses(conn, remote, state, context, responses)
		s.maybeSendPush(conn, remote, state, msgID, stage20ZeroARequestIndex)
		return
	}

	replyID := uint16(0)
	switch msgID {
	case 0x06:
		replyID = 0x07
	case 0x0c:
		replyID = 0x0d
	case 0x0e:
		replyID = 0x0f
	case 0x79:
		replyID = 0x7a
	case 0xfa:
		replyID = 0xfb
	case 0x12e:
		replyID = 0x12f
	default:
		s.maybeSendPush(conn, remote, state, msgID, stage20ZeroARequestIndex)
		return
	}

	if msgID == 0xfa && len(state.pendingZeroAReplies) > 0 && s.zeroAOrder() == "before-status" {
		s.sendPendingZeroAResponse(conn, remote, state)
	}

	reply, err := encryptedStatusResponse(&state.crypto, replyID, context, 200)
	if err != nil {
		slog.Warn("bap encrypted response build failed", "remote", remote, "err", err)
		return
	}
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap encrypted response write failed", "remote", remote, "err", err)
		return
	}
	s.traceFrame(state, "server_to_client", 1, replyID, context, []byte{0x00, 0xc8})
	state.recordServerMessage(replyID)
	slog.Info("bap encrypted response sent",
		"remote", remote,
		"id", replyID,
		"name", bapMessageName(replyID),
		"context", context,
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	if msgID == 0xfa && len(state.pendingZeroAReplies) > 0 && s.zeroAOrder() == "after-status" {
		s.sendPendingZeroAResponse(conn, remote, state)
	}
	s.maybeSendPush(conn, remote, state, msgID, 0)
	if msgID == 0xfa {
		s.maybeForceCaptureReplayAfterKeepalive(conn, remote, state, keepaliveIndex)
	}
	if msgID == 0xfa && len(state.pendingZeroAReplies) > 0 && s.zeroAOrder() == "after-pushes" {
		if state.pushSent || pushMode(s.PushMode) == "" || triggerSpecificPushPlansComplete(pushMode(s.PushMode), s.PushTrigger, state) {
			s.sendPendingZeroAResponse(conn, remote, state)
		} else {
			slog.Info("bap 0x0a response deferred until pushes complete",
				"remote", remote,
				"context", state.pendingZeroAContext,
				"push_index", state.pushIndex,
				"push_count", len(state.pushes),
			)
		}
	}
	if msgID == 0xfa && len(state.pendingZeroAReplies) > 0 && s.zeroAOrder() == "after-next-keepalive" {
		if !state.pushSent && pushMode(s.PushMode) != "" {
			slog.Info("bap 0x0a response deferred until pushes complete",
				"remote", remote,
				"context", state.pendingZeroAContext,
				"push_index", state.pushIndex,
				"push_count", len(state.pushes),
			)
			return
		}
		if state.pendingZeroANext {
			s.sendPendingZeroAResponse(conn, remote, state)
			state.pendingZeroANext = false
		} else {
			state.pendingZeroANext = true
			slog.Info("bap 0x0a response deferred until next keepalive",
				"remote", remote,
				"context", state.pendingZeroAContext,
			)
		}
	}
}

const stage20ProfileDispatcherMsg14ZeroAResponseMode = "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-msg14-term"

var knownZeroAResponseModes = []string{
	"off",
	"echo",
	"zero16",
	"token1f7-zero8",
	"token1f8-zero8",
	"token1f8-zero8-term",
	"token1f7-msg0-handle1-raw8-term",
	"token1f7-msg0-handle1-raw9-term",
	"token1f7-zero-identity-handle1-term",
	"token1f7-msg0-id1-handle1-term",
	"id0b-echo",
	"id0b-token1f7-request-id-term",
	"id0b-status0-token1f7-request-id-term",
	"id0b-statusc8-token1f7-request-id-term",
	"id0b-token1f7-msg0-handle1-term",
	"id0b-status0-token1f7-msg0-handle1-term",
	"id0b-statusc8-token1f7-msg0-handle1-term",
	"id0b-statusc8-sentinel-token1f7-msg0-handle1-term",
	"id0b-token1f7-msg1-handle1-term",
	"id0b-statusc8-token1f7-msg1-handle1-term",
	"id0b-token1f7-msg0-handle1-raw8-term",
	"id0b-statusc8-token1f7-msg0-handle1-raw8-term",
	"id0b-token1f7-msg0-handle1-raw9-term",
	"id0b-statusc8-token1f7-msg0-handle1-raw9-term",
	"id0b-token1f7-msg0-handle1-opt-scalars-term",
	"id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term",
	"id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term",
	"id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term",
	stage20ProfileDispatcherMsg14ZeroAResponseMode,
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:<hex>",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term",
	"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off",
	"id0b-token1f7-entry18-selector-term",
	"0a-then-id0b-statusc8-token1f7-msg0-handle1-term",
	"stage20-seq:<mode>[,<mode>...]",
	"hex:<payload>",
	"id0b-hex:<payload>",
}

// KnownZeroAResponseModes returns the accepted values/patterns for Server.ZeroAResponse.
func KnownZeroAResponseModes() []string {
	return append([]string(nil), knownZeroAResponseModes...)
}

type generatedBAPResponse struct {
	msgID   uint16
	mode    string
	payload []byte
}

func buildZeroAResponsesForStage20Request(mode string, requestPayload []byte, stage20RequestIndex int) ([]generatedBAPResponse, bool, error) {
	selectedMode, err := selectZeroAResponseMode(mode, stage20RequestIndex)
	if err != nil {
		return nil, false, err
	}
	return buildZeroAResponses(selectedMode, requestPayload)
}

func selectZeroAResponseMode(mode string, stage20RequestIndex int) (string, error) {
	text := strings.TrimSpace(mode)
	after, ok := strings.CutPrefix(text, "stage20-seq:")
	if !ok {
		return mode, nil
	}

	var modes []string
	for _, candidate := range strings.Split(after, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" {
			modes = append(modes, candidate)
		}
	}
	if len(modes) == 0 {
		return "", errors.New("stage20-seq response mode requires at least one nested mode")
	}

	index := 0
	if stage20RequestIndex > 0 {
		index = stage20RequestIndex - 1
		if index >= len(modes) {
			index = len(modes) - 1
		}
	}
	return modes[index], nil
}

func buildZeroAResponses(mode string, requestPayload []byte) ([]generatedBAPResponse, bool, error) {
	switch zeroAResponseMode(mode) {
	case "0a-then-id0b-statusc8-token1f7-msg0-handle1-term":
		return []generatedBAPResponse{
			{
				msgID:   0x0a,
				mode:    "token1f7-msg0-id1-handle1-term",
				payload: token1f7Msg0ID1Handle1Payload(),
			},
			{
				msgID:   0x0b,
				mode:    "id0b-statusc8-token1f7-msg0-handle1-term",
				payload: statusC8Payload(token1f7Dir1Msg0Handle1Payload()),
			},
		}, true, nil
	default:
		payload, shouldReply, err := buildZeroAResponsePayload(mode, requestPayload)
		if err != nil || !shouldReply {
			return nil, shouldReply, err
		}
		return []generatedBAPResponse{{
			msgID:   zeroAResponseMessageID(mode),
			mode:    zeroAResponseMode(mode),
			payload: payload,
		}}, true, nil
	}
}

func buildZeroAResponsePayload(mode string, requestPayload []byte) ([]byte, bool, error) {
	normalizedMode := zeroAResponseMode(mode)
	if key, ok, err := parseHeader3FFFFFFStage20KeyMode(normalizedMode); ok || err != nil {
		if err != nil {
			return nil, false, err
		}
		if isStage20GeneratedRequest(requestPayload) {
			return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(key)), true, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	}

	switch normalizedMode {
	case "echo":
		return append([]byte(nil), requestPayload...), true, nil
	case "zero16":
		return make([]byte, 0x10), true, nil
	case "token1f7-zero8":
		return []byte{0x01, 0xf7, 0, 0, 0, 0, 0, 0, 0, 0}, true, nil
	case "token1f8-zero8":
		return []byte{0x01, 0xf8, 0, 0, 0, 0, 0, 0, 0, 0}, true, nil
	case "token1f8-zero8-term":
		return []byte{0x01, 0xf8, 0, 0, 0, 0, 0, 0, 0, 0, 0}, true, nil
	case "token1f7-msg0-handle1-raw8-term":
		return token1f7Msg0Handle1Raw8Payload(), true, nil
	case "token1f7-msg0-handle1-raw9-term":
		return token1f7Msg0Handle1Raw9Payload(), true, nil
	case "token1f7-zero-identity-handle1-term":
		payload := make([]byte, 2+36+8+1)
		payload[0] = 0x01
		payload[1] = 0xf7
		binary.BigEndian.PutUint64(payload[2+36:2+36+8], 1)
		return payload, true, nil
	case "token1f7-msg0-id1-handle1-term":
		return token1f7Msg0ID1Handle1Payload(), true, nil
	case "id0b-echo":
		return append([]byte(nil), requestPayload...), true, nil
	case "id0b-token1f7-request-id-term":
		return token1f7Dir1RequestIDPayload(requestPayload)
	case "id0b-status0-token1f7-request-id-term":
		payload, ok, err := token1f7Dir1RequestIDPayload(requestPayload)
		if err != nil || !ok {
			return payload, ok, err
		}
		return statusPayload(0, payload), true, nil
	case "id0b-statusc8-token1f7-request-id-term":
		payload, ok, err := token1f7Dir1RequestIDPayload(requestPayload)
		if err != nil || !ok {
			return payload, ok, err
		}
		return statusC8Payload(payload), true, nil
	case "id0b-token1f7-msg0-handle1-term":
		return token1f7Dir1Msg0Handle1Payload(), true, nil
	case "id0b-status0-token1f7-msg0-handle1-term":
		return statusPayload(0, token1f7Dir1Msg0Handle1Payload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1Payload()), true, nil
	case "id0b-statusc8-sentinel-token1f7-msg0-handle1-term":
		return statusC8SentinelPayload(token1f7Dir1Msg0Handle1Payload()), true, nil
	case "id0b-token1f7-msg1-handle1-term":
		return token1f7Dir1Msg1Handle1Payload(), true, nil
	case "id0b-statusc8-token1f7-msg1-handle1-term":
		return statusC8Payload(token1f7Dir1Msg1Handle1Payload()), true, nil
	case "id0b-token1f7-msg0-handle1-raw8-term":
		return token1f7Msg0Handle1Raw8Payload(), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-raw8-term":
		return statusC8Payload(token1f7Msg0Handle1Raw8Payload()), true, nil
	case "id0b-token1f7-msg0-handle1-raw9-term":
		return token1f7Msg0Handle1Raw9Payload(), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-raw9-term":
		return statusC8Payload(token1f7Msg0Handle1Raw9Payload()), true, nil
	case "id0b-token1f7-msg0-handle1-opt-scalars-term":
		return token1f7Dir1Msg0Handle1OptScalarsPayload(), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1OptScalarsPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1AlignedSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1MaskSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off":
		if isStage20GeneratedRequest(requestPayload) {
			return nil, false, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term":
		if isStage20GeneratedRequest(requestPayload) {
			return statusC8Payload(append([]byte(nil), requestPayload...)), true, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term":
		if isStage20GeneratedRequest(requestPayload) {
			return statusC8Payload(token02bdDir1ZeroPayload()), true, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term":
		if isStage20GeneratedRequest(requestPayload) {
			return statusPayload(0, token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term":
		if isStage20GeneratedRequest(requestPayload) {
			return statusPayload(0, append([]byte(nil), requestPayload...)), true, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case stage20ProfileDispatcherMsg14ZeroAResponseMode:
		if isStage20GeneratedRequest(requestPayload) {
			return statusC8Payload(token1f7Dir1Msg14Handle1Payload()), true, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term":
		if isStage20GeneratedRequest(requestPayload) {
			return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey829f401bef391fd2Payload()), true, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey1Payload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey603b1b64Payload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off":
		if isStage20GeneratedRequest(requestPayload) {
			return nil, false, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey603b1b64Payload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey6c81dc24Payload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off":
		if isStage20GeneratedRequest(requestPayload) {
			return nil, false, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey6c81dc24Payload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey829f401bef391fd2Payload()), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off":
		if isStage20GeneratedRequest(requestPayload) {
			return nil, false, nil
		}
		return statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKey829f401bef391fd2Payload()), true, nil
	case "id0b-token1f7-entry18-selector-term":
		return token1f7Dir1Entry18SelectorPayload(), true, nil
	case "0a-then-id0b-statusc8-token1f7-msg0-handle1-term":
		return nil, false, errors.New("paired BAP 0x0a/0x0b response mode requires buildZeroAResponses")
	case "off":
		return nil, false, nil
	default:
		if payload, ok, err := parseZeroAHexMode(mode); ok || err != nil {
			return payload, ok, err
		}
		return nil, false, errors.New("unknown BAP 0x0a response mode " + strconv.Quote(strings.TrimSpace(mode)) + "; known modes: " + strings.Join(knownZeroAResponseModes, ", "))
	}
}

func zeroAResponseMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case "", "off", "none", "disabled":
		return "off"
	case "echo":
		return "echo"
	case "zero16":
		return "zero16"
	case "token1f7-zero8":
		return "token1f7-zero8"
	case "token1f8-zero8":
		return "token1f8-zero8"
	case "token1f8-zero8-term":
		return "token1f8-zero8-term"
	case "token1f7-msg0-handle1-raw8-term":
		return "token1f7-msg0-handle1-raw8-term"
	case "token1f7-msg0-handle1-raw9-term":
		return "token1f7-msg0-handle1-raw9-term"
	case "token1f7-zero-identity-handle1-term":
		return "token1f7-zero-identity-handle1-term"
	case "token1f7-msg0-id1-handle1-term":
		return "token1f7-msg0-id1-handle1-term"
	case "id0b-echo":
		return "id0b-echo"
	case "id0b-token1f7-request-id-term":
		return "id0b-token1f7-request-id-term"
	case "id0b-status0-token1f7-request-id-term":
		return "id0b-status0-token1f7-request-id-term"
	case "id0b-statusc8-token1f7-request-id-term":
		return "id0b-statusc8-token1f7-request-id-term"
	case "id0b-token1f7-msg0-handle1-term":
		return "id0b-token1f7-msg0-handle1-term"
	case "id0b-status0-token1f7-msg0-handle1-term":
		return "id0b-status0-token1f7-msg0-handle1-term"
	case "id0b-statusc8-token1f7-msg0-handle1-term":
		return "id0b-statusc8-token1f7-msg0-handle1-term"
	case "id0b-statusc8-sentinel-token1f7-msg0-handle1-term":
		return "id0b-statusc8-sentinel-token1f7-msg0-handle1-term"
	case "id0b-token1f7-msg1-handle1-term":
		return "id0b-token1f7-msg1-handle1-term"
	case "id0b-statusc8-token1f7-msg1-handle1-term":
		return "id0b-statusc8-token1f7-msg1-handle1-term"
	case "id0b-token1f7-msg0-handle1-raw8-term":
		return "id0b-token1f7-msg0-handle1-raw8-term"
	case "id0b-statusc8-token1f7-msg0-handle1-raw8-term":
		return "id0b-statusc8-token1f7-msg0-handle1-raw8-term"
	case "id0b-token1f7-msg0-handle1-raw9-term":
		return "id0b-token1f7-msg0-handle1-raw9-term"
	case "id0b-statusc8-token1f7-msg0-handle1-raw9-term":
		return "id0b-statusc8-token1f7-msg0-handle1-raw9-term"
	case "id0b-token1f7-msg0-handle1-opt-scalars-term":
		return "id0b-token1f7-msg0-handle1-opt-scalars-term"
	case "id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term":
		return "id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term"
	case "id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term":
		return "id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term"
	case "id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term":
		return "id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term"
	case stage20ProfileDispatcherMsg14ZeroAResponseMode:
		return stage20ProfileDispatcherMsg14ZeroAResponseMode
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term"
	case "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off":
		return "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off"
	case "id0b-token1f7-entry18-selector-term":
		return "id0b-token1f7-entry18-selector-term"
	case "0a-then-id0b-statusc8-token1f7-msg0-handle1-term":
		return "0a-then-id0b-statusc8-token1f7-msg0-handle1-term"
	default:
		return strings.TrimSpace(mode)
	}
}

func zeroAResponseMessageID(mode string) uint16 {
	if strings.HasPrefix(zeroAResponseMode(mode), "id0b-") {
		return 0x0b
	}
	return 0x0a
}

func isStage20GeneratedRequest(requestPayload []byte) bool {
	return len(requestPayload) >= 0x100 && requestPayload[0] == 0x02 && requestPayload[1] == 0xbd
}

func stage20GeneratedRequestLogAttrs(requestPayload []byte) []any {
	if !isStage20GeneratedRequest(requestPayload) {
		return nil
	}
	tailStart := len(requestPayload) - 32
	if tailStart < 0 {
		tailStart = 0
	}
	tail := requestPayload[tailStart:]
	return []any{
		"stage20_tail_hex", hex.EncodeToString(tail),
		"stage20_tail_words", formatBEWords(tail, 4),
		"stage20_tail_qwords", formatBEWords(tail, 8),
	}
}

func formatBEWords(data []byte, width int) string {
	if width != 4 && width != 8 {
		return ""
	}
	parts := make([]string, 0, len(data)/width)
	for offset := 0; offset+width <= len(data); offset += width {
		var value uint64
		if width == 4 {
			value = uint64(binary.BigEndian.Uint32(data[offset : offset+width]))
		} else {
			value = binary.BigEndian.Uint64(data[offset : offset+width])
		}
		text := strconv.FormatUint(value, 16)
		if pad := width*2 - len(text); pad > 0 {
			text = strings.Repeat("0", pad) + text
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, ",")
}

func token1f7Msg0ID1Handle1Payload() []byte {
	payload := make([]byte, 2+36+8+1)
	payload[0] = 0x01
	payload[1] = 0xf7

	body := payload[2 : 2+36]
	// Diagnostic candidate for the entry-18 body/identity shape. Runtime showed
	// that same-id 0x0a replies select the field-1 identity callback, not the
	// field-2 promotion callback, so keep this out of clean baseline runs.
	binary.BigEndian.PutUint64(body[8:16], 1)
	binary.BigEndian.PutUint64(payload[2+36:2+36+8], 1)
	return payload
}

func token1f7Msg0Handle1Raw8Payload() []byte {
	return []byte{0x01, 0xf7, 0, 0, 0, 0, 0, 0, 0, 1, 0}
}

func token1f7Msg0Handle1Raw9Payload() []byte {
	return []byte{0x01, 0xf7, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0}
}

func token1f7Dir1Msg0Handle1Payload() []byte {
	return token1f7Dir1MsgHandle1Payload(0)
}

func token1f7Dir1Msg1Handle1Payload() []byte {
	return token1f7Dir1MsgHandle1Payload(1)
}

func token1f7Dir1Msg14Handle1Payload() []byte {
	return token1f7Dir1MsgHandle1Payload(0x14)
}

func token1f7Dir1MsgHandle1Payload(message uint32) []byte {
	var bits msbBitWriter

	// Diagnostic candidate for BAP 0x0b / decode-direction-1. Static RE shows
	// idx-1 completion uses schema 0x80801825. Runtime traces show the leading
	// 0x80801796 field consumes a 4-bit status enum before the scalar fields:
	// encoded 0 leaves message[0] at its default 0xff, encoded 1 yields success
	// status 0, and encoded 5 yields status 4. The trailing 0x80801941 field is
	// still unresolved; write zero presence bits plus the no-extension bit.
	// The direction-1 decoder reads through the padded absent trailer, so keep
	// five zero bytes of slack to avoid a parser overrun.
	bits.writeUint(1, 4)                // field 0: encoded success status
	bits.writeUint(1, 64)               // field 1: qword at decoded message+0x08
	bits.writeUint(uint64(message), 32) // field 2: message selector probe
	bits.writeUint(0, 32)               // field 3
	bits.writeUint(0, 7)                // field 4 absent/zero probe bits plus no-extension bit

	payload := []byte{0x01, 0xf7}
	return append(payload, generatedDir1AbsentTrailer(bits.bytes())...)
}

func statusC8Payload(payload []byte) []byte {
	return statusPayload(200, payload)
}

func statusPayload(status uint16, payload []byte) []byte {
	out := make([]byte, 2, 2+len(payload))
	binary.BigEndian.PutUint16(out, status)
	return append(out, payload...)
}

func statusC8SentinelPayload(payload []byte) []byte {
	out := statusPayload(200, nil)
	out = binary.BigEndian.AppendUint64(out, 0x7fffffffffffffff)
	return append(out, payload...)
}

func token1f7Dir1Msg0Handle1OptScalarsPayload() []byte {
	var bits msbBitWriter

	// Same root shape as token1f7Dir1Msg0Handle1Payload, but populate the
	// scalar-looking optional fields of nested schema 0x80801941. This is a
	// bounded probe for whether those optional fields fill the queued row's
	// sidecar words or change the stage-19 route decision.
	bits.writeUint(1, 4)  // field 0: encoded success status
	bits.writeUint(1, 64) // field 1: qword at decoded message+0x08
	bits.writeUint(0, 32) // field 2
	bits.writeUint(0, 32) // field 3

	bits.writeBit(true) // 0x80801941 field 0 present
	bits.writeUint(1, 64)
	bits.writeBit(true) // 0x80801941 field 1 present
	bits.writeUint(1, 64)
	bits.writeBit(false) // 0x80801941 field 2 absent
	bits.writeBit(false) // 0x80801941 field 3 absent
	bits.writeBit(false) // 0x80801941 field 4 absent
	bits.writeBit(true)  // 0x80801941 field 5 present
	bits.writeUint(1, 32)
	bits.writeBit(false) // no extension

	payload := []byte{0x01, 0xf7}
	return append(payload, bits.bytes()...)
}

func token1f7Dir1Msg0Handle1AlignedSentinelPayload() []byte {
	var bits msbBitWriter

	bits.writeUint(1, 4)  // field 0: encoded success status
	bits.writeUint(1, 64) // field 1: qword at decoded message+0x08
	bits.writeUint(0, 32) // field 2
	bits.writeUint(0, 32) // field 3

	// Diagnostic variant: pad before the nested 0x80801941 sentinel. Runtime
	// traces show this still reaches the missing type-5 descriptor branch.
	bits.writeUint(0, 24)
	bits.writeBit(true) // 0x80801941 field 0 present
	bits.writeUint(0x7fffffffffffffff, 64)
	bits.writeUint(0, 5) // 0x80801941 fields 1-5 absent
	bits.writeBit(false) // no extension

	payload := []byte{0x01, 0xf7}
	return append(payload, generatedDir1AbsentTrailer(bits.bytes())...)
}

func token1f7Dir1Msg0Handle1MaskSentinelPayload() []byte {
	var bits msbBitWriter

	bits.writeUint(1, 4)  // field 0: encoded success status
	bits.writeUint(1, 64) // field 1: qword at decoded message+0x08
	bits.writeUint(0, 32) // field 2
	bits.writeUint(0, 32) // field 3

	// Diagnostic variant: treat 0x80801941 as a presence flag plus five mask
	// bits. Runtime traces show this writes fffffffff8000000 to message+0x18.
	bits.writeBit(true) // 0x80801941 field 0 present
	bits.writeUint(0, 5)
	bits.writeUint(0x7fffffffffffffff, 64)
	bits.writeBit(false) // no extension

	payload := []byte{0x01, 0xf7}
	return append(payload, generatedDir1AbsentTrailer(bits.bytes())...)
}

func token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload() []byte {
	return token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(0x7fffffffffffffff)
}

func token1f7Dir1Msg0Handle1Header3FFFFFFKey1Payload() []byte {
	return token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(0x0000000100000000)
}

func token1f7Dir1Msg0Handle1Header3FFFFFFKey603b1b64Payload() []byte {
	return token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(0x00000000603b1b64)
}

func token1f7Dir1Msg0Handle1Header3FFFFFFKey6c81dc24Payload() []byte {
	return token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(0x000000006c81dc24)
}

func token1f7Dir1Msg0Handle1Header3FFFFFFKey829f401bef391fd2Payload() []byte {
	return token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(0x829f401bef391fd2)
}

func token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(key uint64) []byte {
	var bits msbBitWriter

	bits.writeUint(1, 4)  // field 0: encoded success status
	bits.writeUint(1, 64) // field 1: qword at decoded message+0x08
	bits.writeUint(0, 32) // field 2
	bits.writeUint(0, 32) // field 3

	// Runtime trace-positive form: preserve the generated handler path while
	// putting the type-5 key at decoded message+0x18.
	bits.writeBit(true)
	bits.writeUint(0x03ffffff, 32)
	bits.writeUint(key, 64)
	bits.writeBit(false) // no extension

	payload := []byte{0x01, 0xf7}
	return append(payload, generatedDir1AbsentTrailer(bits.bytes())...)
}

func token02bdDir1ZeroPayload() []byte {
	payload := []byte{0x02, 0xbd}
	// Direction-1 schema 0x8080189b nests zero-field schema 0x80801796 with
	// an 8-bit span. Keep the usual slack used by generated dir1 probes.
	return append(payload, generatedDir1AbsentTrailer([]byte{0})...)
}

func token1f7Dir1Entry18SelectorPayload() []byte {
	var bits msbBitWriter

	// Direction-1 schema 0x80801825 decodes field 1 at object+0x08 as a
	// 64-bit scalar. The generated callback resolver reads object+0x08 and
	// object+0x0c as the selector key/bias. Runtime notes identify entry 18's
	// target type as 0x8080345b, whose field table includes the investment
	// promotion callback 0x00bb8a40.
	bits.writeUint(1, 4)
	bits.writeUint(0x8080345b00000000, 64)
	bits.writeUint(0, 32)
	bits.writeUint(0, 32)
	bits.writeUint(0, 7)

	payload := []byte{0x01, 0xf7}
	return append(payload, generatedDir1AbsentTrailer(bits.bytes())...)
}

func token1f7Dir1RequestIDPayload(requestPayload []byte) ([]byte, bool, error) {
	if len(requestPayload) < 18 {
		return nil, false, errors.New("BAP 0x0a request is too short for id0b-token1f7-request-id-term")
	}
	if requestPayload[0] != 0x01 || requestPayload[1] != 0xf7 {
		return nil, false, errors.New("BAP 0x0a request token is not 0x01f7")
	}

	var bits msbBitWriter
	bits.writeUint(1, 4) // field 0: encoded success status
	bits.writeUint(binary.BigEndian.Uint64(requestPayload[2:10]), 64)
	bits.writeUint(uint64(binary.BigEndian.Uint32(requestPayload[10:14])), 32)
	bits.writeUint(uint64(binary.BigEndian.Uint32(requestPayload[14:18])), 32)
	bits.writeUint(0, 7) // 0x80801941 optional fields absent plus no-extension bit

	payload := []byte{0x01, 0xf7}
	return append(payload, generatedDir1AbsentTrailer(bits.bytes())...), true, nil
}

func generatedDir1AbsentTrailer(bits []byte) []byte {
	out := append([]byte(nil), bits...)
	return append(out, 0, 0, 0, 0, 0)
}

func parseZeroAHexMode(mode string) ([]byte, bool, error) {
	text := strings.TrimSpace(mode)
	text = strings.TrimPrefix(text, "id0b-")
	if after, ok := strings.CutPrefix(text, "hex:"); ok {
		payload, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(after), "0x"))
		if err != nil {
			return nil, false, err
		}
		return payload, true, nil
	}
	return nil, false, nil
}

func parseHeader3FFFFFFStage20KeyMode(mode string) (uint64, bool, error) {
	const prefix = "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:"
	after, ok := strings.CutPrefix(strings.TrimSpace(mode), prefix)
	if !ok {
		return 0, false, nil
	}
	text := strings.TrimPrefix(strings.TrimSpace(after), "0x")
	if text == "" {
		return 0, true, errors.New("stage20 key response mode requires a hex key")
	}
	key, err := strconv.ParseUint(text, 16, 64)
	if err != nil {
		return 0, true, err
	}
	return key, true, nil
}

func (s *Server) shouldQueueZeroAResponse(stage20ZeroARequestIndex int) bool {
	switch s.zeroATrigger() {
	case "first-keepalive":
		return true
	case "stage20-first-keepalive":
		return stage20ZeroARequestIndex > 0
	default:
		return false
	}
}

func (s *Server) zeroATrigger() string {
	switch strings.TrimSpace(s.ZeroATrigger) {
	case "", "immediate":
		return "immediate"
	case "first-keepalive":
		return "first-keepalive"
	case "stage20-first-keepalive":
		return "stage20-first-keepalive"
	default:
		return "immediate"
	}
}

func (s *Server) zeroAOrder() string {
	switch strings.TrimSpace(s.ZeroAOrder) {
	case "", "after-status":
		return "after-status"
	case "before-status":
		return "before-status"
	case "after-pushes":
		return "after-pushes"
	case "after-next-keepalive":
		return "after-next-keepalive"
	default:
		return "after-status"
	}
}

func (s *Server) sendPendingZeroAResponse(conn net.Conn, remote string, state *bapConnState) {
	if s.ZeroADelay > 0 {
		slog.Info("bap 0x0a response delay",
			"remote", remote,
			"context", state.pendingZeroAContext,
			"delay", s.ZeroADelay.String(),
		)
		time.Sleep(s.ZeroADelay)
	}
	s.sendZeroAResponses(conn, remote, state, state.pendingZeroAContext, state.pendingZeroAReplies)
	state.pendingZeroAReplies = nil
	state.pendingZeroAContext = 0
	state.pendingZeroANext = false
}

func (s *Server) sendZeroAResponses(conn net.Conn, remote string, state *bapConnState, context uint32, responses []generatedBAPResponse) {
	for _, response := range responses {
		if !s.sendGeneratedBAPResponse(conn, remote, state, context, response) {
			return
		}
	}
}

func (s *Server) sendGeneratedBAPResponse(conn net.Conn, remote string, state *bapConnState, context uint32, response generatedBAPResponse) bool {
	reply, err := encryptedBAPMessage(&state.crypto, response.msgID, context, response.payload)
	if err != nil {
		slog.Warn("bap generated encrypted response build failed", "remote", remote, "id", response.msgID, "err", err)
		return false
	}
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap generated encrypted response write failed", "remote", remote, "id", response.msgID, "err", err)
		return false
	}
	s.traceFrame(state, "server_to_client", 1, response.msgID, context, response.payload)
	state.recordServerMessage(response.msgID)
	slog.Info("bap generated encrypted response sent",
		"remote", remote,
		"id", response.msgID,
		"name", bapMessageName(response.msgID),
		"context", context,
		"mode", response.mode,
		"trigger", s.zeroATrigger(),
		"payload_len", len(response.payload),
		"payload_sha256_8", payloadDigestPrefixHex(response.payload),
		"payload_head", payloadHeadHex(response.payload, 16),
		"payload_tail", payloadTailHex(response.payload, 16),
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	return true
}

func (s *Server) sendGeneratedServiceSelectResponse(conn net.Conn, remote string, state *bapConnState, context uint32) bool {
	if state.replay == nil {
		return false
	}
	token, ok := state.replay.selectedAccountServiceToken()
	if !ok {
		return false
	}
	payload := serviceSelectStatusPayload(token)
	reply, err := encryptedBAPMessage(&state.crypto, 0x07, context, payload)
	if err != nil {
		slog.Warn("bap service-select response build failed", "remote", remote, "err", err)
		return false
	}
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap service-select response write failed", "remote", remote, "err", err)
		return false
	}
	s.traceFrame(state, "server_to_client", 1, 0x07, context, payload)
	state.recordServerMessage(0x07)
	slog.Info("bap service-select response sent",
		"remote", remote,
		"id", 0x07,
		"name", bapMessageName(0x07),
		"context", context,
		"payload_len", len(payload),
		"payload_sha256_8", payloadDigestPrefixHex(payload),
		"payload_head", payloadHeadHex(payload, 16),
		"payload_tail", payloadTailHex(payload, 16),
		"service_token", hex.EncodeToString(token),
		"service_locator", serviceSelectLocator,
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	return true
}

const serviceSelectLocator = "TUE_05262026_220846_351216@x64@tiger.service@N15C03VM0332"

func serviceSelectStatusPayload(token []byte) []byte {
	payload := make([]byte, 2+1+8+128)
	binary.BigEndian.PutUint16(payload[0:2], 200)
	payload[2] = 2
	copy(payload[3:11], token)
	copy(payload[11:], []byte(serviceSelectLocator))
	return payload
}

func (s *Server) sendIdentityLookupResponse(conn net.Conn, remote string, state *bapConnState, context uint32, requestPayload []byte) bool {
	payload, ok := buildIdentityLookupResponse(requestPayload)
	if !ok {
		slog.Warn("bap identity lookup response unsupported request shape",
			"remote", remote,
			"context", context,
			"payload_len", len(requestPayload),
			"payload_sha256_8", payloadDigestPrefixHex(requestPayload),
			"payload_head", payloadHeadHex(requestPayload, 16),
		)
		return false
	}

	reply, err := encryptedBAPMessage(&state.crypto, 0x18, context, payload)
	if err != nil {
		slog.Warn("bap identity lookup response build failed", "remote", remote, "err", err)
		return false
	}
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap identity lookup response write failed", "remote", remote, "err", err)
		return false
	}
	s.traceFrame(state, "server_to_client", 1, 0x18, context, payload)
	state.recordServerMessage(0x18)
	slog.Info("bap identity lookup response sent",
		"remote", remote,
		"id", 0x18,
		"name", bapMessageName(0x18),
		"context", context,
		"payload_len", len(payload),
		"payload_sha256_8", payloadDigestPrefixHex(payload),
		"payload_head", payloadHeadHex(payload, 16),
		"payload_tail", payloadTailHex(payload, 16),
		"parent_key", "0x"+strconv.FormatUint(identityLookupParentKey, 16),
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	if state.replay != nil {
		if state.replay.consumeSyntheticResponse(0x17, context, requestPayload) {
			slog.Info("bap capture replay consumed synthetic identity lookup",
				"remote", remote,
				"id", 0x17,
				"name", bapMessageName(0x17),
				"context", context,
			)
		} else {
			slog.Info("bap capture replay synthetic identity lookup miss",
				"remote", remote,
				"id", 0x17,
				"name", bapMessageName(0x17),
				"context", context,
			)
		}
	}
	return true
}

func loginResponse() []byte {
	return loginResponseForContext(0)
}

func loginResponseForContext(context uint32) []byte {
	record := sessionRecord()
	payload := make([]byte, 2+len(record))
	binary.BigEndian.PutUint16(payload[0:2], 200)
	copy(payload[2:], record)
	return clearBAPMessage(0x1a, context, payload)
}

func sessionRecord() []byte {
	return sessionRecordWithKeys(retailBAPTokenKey, retailBAPTokenMACKey)
}

func sessionRecordWithKeys(key, macKey []byte) []byte {
	return sessionRecordWithPlaintextAndKeys(sessionPlaintext(), key, macKey)
}

func sessionRecordWithPlaintextAndKeys(plaintext, key, macKey []byte) []byte {
	const (
		recordLen     = 0x50
		ciphertextLen = recordLen - 0x30
	)
	if len(plaintext) != ciphertextLen {
		panic("bap: session plaintext must be exactly one login record ciphertext block")
	}
	record := make([]byte, 4+recordLen)
	binary.BigEndian.PutUint32(record[0:4], recordLen)

	iv := record[4:20]
	copy(iv, []byte("d1-local-bap-iv"))

	block, err := aes.NewCipher(key[:aes.BlockSize])
	if err != nil {
		panic(err)
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(record[20:20+ciphertextLen], plaintext)

	mac := hmac.New(sha256.New, macKey[:aes.BlockSize])
	mac.Write(record[:20+ciphertextLen])
	copy(record[20+ciphertextLen:], mac.Sum(nil))
	return record
}

func frame(msgID uint16, payload []byte) []byte {
	bodyLen := 6 + len(payload)
	out := make([]byte, 6+bodyLen)
	out[0] = 0x01
	out[1] = 0x02
	binary.BigEndian.PutUint32(out[2:6], uint32(bodyLen))
	binary.BigEndian.PutUint16(out[6:8], msgID)
	copy(out[12:], payload)
	return out
}

func encryptedStatusResponse(crypto *sessionCrypto, msgID uint16, context uint32, status uint16) ([]byte, error) {
	plaintext := make([]byte, 8)
	binary.BigEndian.PutUint16(plaintext[0:2], msgID)
	binary.BigEndian.PutUint32(plaintext[2:6], context)
	binary.BigEndian.PutUint16(plaintext[6:8], status)
	return encryptedMessage(crypto, plaintext)
}

func encryptedBAPMessage(crypto *sessionCrypto, msgID uint16, context uint32, payload []byte) ([]byte, error) {
	plaintext := make([]byte, 6+len(payload))
	binary.BigEndian.PutUint16(plaintext[0:2], msgID)
	binary.BigEndian.PutUint32(plaintext[2:6], context)
	copy(plaintext[6:], payload)
	return encryptedMessage(crypto, plaintext)
}

func encryptedMessage(crypto *sessionCrypto, plaintext []byte) ([]byte, error) {
	tag, ciphertext, err := crypto.sealServerFrame(plaintext)
	if err != nil {
		return nil, err
	}
	bodyLen := len(tag) + len(ciphertext)
	out := make([]byte, 6+bodyLen)
	out[0] = 0x01
	out[1] = 0x01
	binary.BigEndian.PutUint32(out[2:6], uint32(bodyLen))
	copy(out[6:], tag)
	copy(out[6+len(tag):], ciphertext)
	return out, nil
}

func encryptedAppPush(crypto *sessionCrypto, appID uint32, seq uint32, appPayload []byte) ([]byte, error) {
	payload := make([]byte, 13+len(appPayload))
	payload[0] = 1
	binary.BigEndian.PutUint32(payload[1:5], appID)
	binary.BigEndian.PutUint32(payload[5:9], uint32(len(appPayload)))
	binary.BigEndian.PutUint32(payload[9:13], seq)
	copy(payload[13:], appPayload)
	return encryptedBAPMessage(crypto, 0x11, seq, payload)
}

func pushMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case "", "off", "none", "disabled":
		return ""
	default:
		return strings.TrimSpace(mode)
	}
}

func splitPushTriggers(triggers string) []string {
	parts := strings.FieldsFunc(triggers, func(r rune) bool {
		return r == ',' || r == '+'
	})
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func matchingPushTrigger(triggers string, requestID uint16, requestIndex int, stage20ZeroARequestIndex int, keepaliveIndex int) (string, bool) {
	for _, trigger := range splitPushTriggers(triggers) {
		if pushTriggerMatches(trigger, requestID, requestIndex, stage20ZeroARequestIndex, keepaliveIndex) {
			return trigger, true
		}
	}
	return "", false
}

func firstUnknownPushTrigger(triggers string) string {
	for _, trigger := range splitPushTriggers(triggers) {
		if !knownPushTrigger(trigger) {
			return trigger
		}
	}
	return ""
}

func knownPushTrigger(trigger string) bool {
	switch trigger {
	case "post-nat", "post-generated-ack", "first-keepalive", "post-keepalive", "post-stage20-generated":
		return true
	}
	if after, ok := strings.CutPrefix(trigger, "post-keepalive-from-"); ok {
		_, ok := parsePositiveInt(after)
		return ok
	}
	if after, ok := strings.CutPrefix(trigger, "post-keepalive-"); ok {
		_, ok := parsePositiveInt(after)
		return ok
	}
	if after, ok := strings.CutPrefix(trigger, "post-stage20-generated-from-"); ok {
		_, ok := parsePositiveInt(after)
		return ok
	}
	if after, ok := strings.CutPrefix(trigger, "post-stage20-generated-"); ok {
		_, ok := parsePositiveInt(after)
		return ok
	}
	if _, _, _, ok := parsePostIDPushTrigger(trigger); ok {
		return true
	}
	return false
}

func pushTriggerMatches(trigger string, requestID uint16, requestIndex int, stage20ZeroARequestIndex int, keepaliveIndex int) bool {
	switch trigger {
	case "post-nat":
		return requestID == 0x12e
	case "post-generated-ack":
		return requestID == 0x0c
	case "first-keepalive":
		return requestID == 0xfa
	case "post-keepalive":
		return requestID == 0xfa
	case "post-stage20-generated":
		return requestID == 0x0a && stage20ZeroARequestIndex > 0
	}
	if after, ok := strings.CutPrefix(trigger, "post-keepalive-from-"); ok {
		index, ok := parsePositiveInt(after)
		return ok && requestID == 0xfa && keepaliveIndex >= index
	}
	if after, ok := strings.CutPrefix(trigger, "post-keepalive-"); ok {
		index, ok := parsePositiveInt(after)
		return ok && requestID == 0xfa && keepaliveIndex == index
	}
	if after, ok := strings.CutPrefix(trigger, "post-stage20-generated-from-"); ok {
		index, ok := parsePositiveInt(after)
		return ok && requestID == 0x0a && stage20ZeroARequestIndex >= index
	}
	if after, ok := strings.CutPrefix(trigger, "post-stage20-generated-"); ok {
		index, ok := parsePositiveInt(after)
		return ok && requestID == 0x0a && stage20ZeroARequestIndex == index
	}
	if msgID, index, from, ok := parsePostIDPushTrigger(trigger); ok {
		if requestID != msgID {
			return false
		}
		if index == 0 {
			return true
		}
		if from {
			return requestIndex >= index
		}
		return requestIndex == index
	}
	return false
}

func parsePositiveInt(text string) (int, bool) {
	value, err := strconv.Atoi(text)
	return value, err == nil && value > 0
}

func parsePostIDPushTrigger(trigger string) (uint16, int, bool, bool) {
	rest, ok := strings.CutPrefix(trigger, "post-id-")
	if !ok {
		return 0, 0, false, false
	}

	idText := rest
	index := 0
	from := false
	if before, after, ok := strings.Cut(rest, "-from-"); ok {
		parsedIndex, ok := parsePositiveInt(after)
		if !ok {
			return 0, 0, false, false
		}
		idText = before
		index = parsedIndex
		from = true
	} else if before, after, ok := strings.Cut(rest, "-"); ok {
		parsedIndex, ok := parsePositiveInt(after)
		if !ok {
			return 0, 0, false, false
		}
		idText = before
		index = parsedIndex
	}

	id, err := strconv.ParseUint(strings.TrimSpace(idText), 0, 16)
	if err != nil {
		return 0, 0, false, false
	}
	return uint16(id), index, from, true
}

func clientMessageIndex(state *bapConnState, requestID uint16) int {
	count := 0
	for _, id := range state.clientMessages {
		if id == requestID {
			count++
		}
	}
	return count
}

func (s *Server) maybeSendPush(conn net.Conn, remote string, state *bapConnState, requestID uint16, stage20ZeroARequestIndex int) {
	mode := pushMode(s.PushMode)
	cadence := s.pushCadence()
	if mode == "" || (state.pushSent && cadence.mode != "repeat-burst") {
		return
	}

	keepaliveIndex := 0
	if requestID == 0xfa {
		keepaliveIndex = state.keepaliveRequests
		if keepaliveIndex == 0 {
			keepaliveIndex = 1
		}
	}
	requestIndex := clientMessageIndex(state, requestID)
	trigger := strings.TrimSpace(s.PushTrigger)
	if trigger == "" {
		trigger = "post-nat"
	}
	triggerName, ok := matchingPushTrigger(trigger, requestID, requestIndex, stage20ZeroARequestIndex, keepaliveIndex)
	if !ok {
		if unknown := firstUnknownPushTrigger(trigger); unknown != "" {
			slog.Warn("bap push disabled by unknown trigger", "remote", remote, "trigger", unknown)
			state.pushSent = true
		}
		return
	}
	if state.pushSent && cadence.mode == "repeat-burst" {
		state.pushIndex = 0
		state.pushSent = false
	}
	if cadence.mode == "repeat-burst" && state.pushIndex >= len(state.pushes) {
		state.pushIndex = 0
	}
	if state.pushIndex > 0 && cadence.mode == "repeat-burst" {
		slog.Info("bap push repeat burst resetting plan", "remote", remote, "trigger", triggerName, "push_index", state.pushIndex)
		state.pushIndex = 0
	}
	if state.pushSent {
		return
	}

	if triggerName == "" {
		slog.Warn("bap push disabled by unknown trigger", "remote", remote, "trigger", trigger)
		state.pushSent = true
		return
	}
	if options, ok, err := parseBlackGardenQuestDiagnosticMode(mode); ok {
		if err != nil {
			slog.Warn("bap black garden quest diagnostic mode parse failed", "remote", remote, "mode", mode, "err", err)
			state.pushSent = true
			return
		}
		pushes, err := blackGardenQuestDiagnosticPushesWithOptions(state, options)
		if err != nil {
			slog.Warn("bap black garden quest diagnostic push build failed", "remote", remote, "err", err)
			state.pushSent = true
			return
		}
		slog.Info("bap black garden quest diagnostic push plan built",
			"remote", remote,
			"mode", mode,
			"trigger", triggerName,
			"push_count", len(pushes),
			"plan", describePushes(pushes),
			"payloads", describePushPayloads(pushes),
		)
		if !s.writePushes(conn, remote, state, mode, triggerName, pushes) {
			state.pushSent = true
			return
		}
		state.pushSent = true
		return
	}
	if options, ok, err := parseInventoryAcquisitionSelectedMode(mode); ok {
		if err != nil {
			slog.Warn("bap inventory acquisition selected diagnostic mode parse failed", "remote", remote, "mode", mode, "err", err)
			state.pushSent = true
			return
		}
		pushes, err := inventoryAcquisitionSelectedPushes(state, options)
		if err != nil {
			slog.Warn("bap inventory acquisition selected diagnostic push build failed", "remote", remote, "err", err)
			state.pushSent = true
			return
		}
		slog.Info("bap inventory acquisition selected diagnostic push plan built",
			"remote", remote,
			"mode", mode,
			"trigger", triggerName,
			"push_count", len(pushes),
			"plan", describePushes(pushes),
			"payloads", describePushPayloads(pushes),
			"captured_context", inventoryAcquisitionCapturedContext,
			"captured_sequence", inventoryAcquisitionCapturedSequence,
			"item_key", fmt.Sprintf("0x%016x", uint64(inventoryAcquisitionItemKey)),
		)
		if !s.writePushes(conn, remote, state, mode, triggerName, pushes) {
			state.pushSent = true
			return
		}
		state.pushSent = true
		return
	}
	if mode == inventoryAcquisitionDiagnosticPushMode {
		pushes, err := inventoryAcquisitionDiagnosticPushes(state)
		if err != nil {
			slog.Warn("bap inventory acquisition diagnostic push build failed", "remote", remote, "err", err)
			state.pushSent = true
			return
		}
		slog.Info("bap inventory acquisition diagnostic push plan built",
			"remote", remote,
			"mode", mode,
			"trigger", triggerName,
			"push_count", len(pushes),
			"plan", describePushes(pushes),
			"payloads", describePushPayloads(pushes),
			"captured_context", inventoryAcquisitionCapturedContext,
			"captured_sequence", inventoryAcquisitionCapturedSequence,
			"item_key", fmt.Sprintf("0x%016x", uint64(inventoryAcquisitionItemKey)),
		)
		if !s.writePushes(conn, remote, state, mode, triggerName, pushes) {
			state.pushSent = true
			return
		}
		state.pushSent = true
		return
	}
	if mode == inventoryAcquisitionMeta3DiagnosticPushMode {
		pushes, err := inventoryAcquisitionMeta3DiagnosticPushes(state)
		if err != nil {
			slog.Warn("bap inventory acquisition meta3 diagnostic push build failed", "remote", remote, "err", err)
			state.pushSent = true
			return
		}
		slog.Info("bap inventory acquisition meta3 diagnostic push plan built",
			"remote", remote,
			"mode", mode,
			"trigger", triggerName,
			"push_count", len(pushes),
			"plan", describePushes(pushes),
			"payloads", describePushPayloads(pushes),
			"captured_context", inventoryAcquisitionCapturedContext,
			"captured_sequence", inventoryAcquisitionCapturedSequence,
			"item_key", fmt.Sprintf("0x%016x", uint64(inventoryAcquisitionItemKey)),
		)
		if !s.writePushes(conn, remote, state, mode, triggerName, pushes) {
			state.pushSent = true
			return
		}
		state.pushSent = true
		return
	}
	if mode == inventoryGearAcquisitionDiagnosticPushMode {
		pushes, err := inventoryGearAcquisitionDiagnosticPushes(state)
		if err != nil {
			slog.Warn("bap inventory gear acquisition diagnostic push build failed", "remote", remote, "err", err)
			state.pushSent = true
			return
		}
		slog.Info("bap inventory gear acquisition diagnostic push plan built",
			"remote", remote,
			"mode", mode,
			"trigger", triggerName,
			"push_count", len(pushes),
			"plan", describePushes(pushes),
			"payloads", describePushPayloads(pushes),
			"captured_context", inventoryGearAcquisitionCapturedContext,
			"captured_sequence", inventoryGearAcquisitionCapturedSequence,
			"item_key", fmt.Sprintf("0x%016x", uint64(inventoryGearAcquisitionItemKey)),
		)
		if !s.writePushes(conn, remote, state, mode, triggerName, pushes) {
			state.pushSent = true
			return
		}
		state.pushSent = true
		return
	}
	if pushes, planName, handled := triggerSpecificPushes(mode, triggerName); handled {
		if len(pushes) == 0 {
			slog.Warn("bap trigger-specific push skipped", "remote", remote, "mode", mode, "trigger", triggerName, "plan", planName)
			return
		}
		if state.triggerPushSent == nil {
			state.triggerPushSent = make(map[string]bool)
		}
		sentKey := triggerSpecificPushSentKey(planName, triggerName, stage20ZeroARequestIndex, keepaliveIndex)
		if state.triggerPushSent[sentKey] {
			return
		}
		slog.Info("bap trigger-specific push plan built",
			"remote", remote,
			"mode", mode,
			"trigger", triggerName,
			"plan_name", planName,
			"sent_key", sentKey,
			"push_count", len(pushes),
			"plan", describePushes(pushes),
			"payloads", describePushPayloads(pushes),
		)
		if !s.writePushes(conn, remote, state, mode, triggerName, pushes) {
			state.triggerPushSent[sentKey] = true
			return
		}
		state.triggerPushSent[sentKey] = true
		return
	}

	if !state.pushesReady {
		pushes, err := buildPushes(mode, s.PushHex)
		if err != nil {
			slog.Warn("bap push build failed", "remote", remote, "mode", mode, "err", err)
			state.pushSent = true
			return
		}
		state.pushes = pushes
		state.pushesReady = true
		slog.Info("bap push plan built",
			"remote", remote,
			"mode", mode,
			"push_count", len(pushes),
			"plan", describePushes(pushes),
			"payloads", describePushPayloads(pushes),
		)
	}

	pushes := state.pushes[state.pushIndex:]
	if cadence.mode == "per-trigger" && len(pushes) > 1 {
		pushes = pushes[:1]
	} else if cadence.mode == "chunk" && len(pushes) > cadence.chunkSize {
		pushes = pushes[:cadence.chunkSize]
	}
	if !s.writePushes(conn, remote, state, mode, triggerName, pushes) {
		state.pushSent = true
		return
	}
	state.pushIndex += len(pushes)
	if state.pushIndex >= len(state.pushes) {
		state.pushSent = true
	}
}

func (s *Server) writePushes(conn net.Conn, remote string, state *bapConnState, mode string, triggerName string, pushes []appPush) bool {
	pushDelays, err := parsePushDelayList(s.PushDelays)
	if err != nil {
		slog.Warn("bap push delay list parse failed", "remote", remote, "delays", s.PushDelays, "err", err)
		pushDelays = nil
	}
	if state.nextPushSeq == 0 {
		state.nextPushSeq = 1
		if s.PushStartDelay > 0 {
			slog.Info("bap push start delay", "remote", remote, "delay", s.PushStartDelay.String())
			time.Sleep(s.PushStartDelay)
		}
	}
	for i, push := range pushes {
		if delay := pushDelayBeforeIndex(s.PushDelay, pushDelays, i); delay > 0 {
			time.Sleep(delay)
		}
		rewrittenSelectedAccountToken := false
		if s.PushRewriteSelectedAccountToken {
			if rewrittenPush, rewritten := rewritePushSelectedAccountToken(state, push); rewritten {
				push = rewrittenPush
				rewrittenSelectedAccountToken = true
			}
		}
		seq := state.nextPushSeq
		state.nextPushSeq++
		frame, err := buildPushFrame(&state.crypto, push, seq)
		if err != nil {
			slog.Warn("bap push frame build failed", "remote", remote, "bap_id", push.bapID, "app_id", push.appID, "seq", seq, "err", err)
			return false
		}
		if _, err := conn.Write(frame); err != nil {
			slog.Warn("bap push write failed", "remote", remote, "bap_id", push.bapID, "app_id", push.appID, "seq", seq, "err", err)
			return false
		}
		s.traceFrame(state, "server_to_client", 1, push.bapID, seq, push.payload)
		state.recordServerMessage(push.bapID)
		if push.bapID == 0x7b {
			if list, err := ParseResourceListPayload(push.payload); err == nil {
				state.noteResourceListSequences(list)
			}
		}
		state.sentPushes = append(state.sentPushes, push)
		slog.Info("bap push sent",
			"remote", remote,
			"mode", mode,
			"trigger", triggerName,
			"bap_id", push.bapID,
			"bap_name", bapMessageName(push.bapID),
			"app_id", push.appID,
			"app_name", bapAppIDName(push.appID),
			"seq", seq,
			"payload_len", len(push.payload),
			"payload_sha256_8", payloadDigestPrefixHex(push.payload),
			"payload_head", payloadHeadHex(push.payload, 16),
			"payload_tail", payloadTailHex(push.payload, 16),
			"selected_account_token_rewritten", rewrittenSelectedAccountToken,
			"bytes", len(frame),
			"hex", hex.EncodeToString(frame),
		)
	}
	return true
}

func parsePushDelayList(raw string) ([]time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	delays := make([]time.Duration, 0, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("delay %d is empty", i+1)
		}
		delay, err := time.ParseDuration(part)
		if err != nil {
			return nil, fmt.Errorf("delay %d %q: %w", i+1, part, err)
		}
		if delay < 0 {
			return nil, fmt.Errorf("delay %d %q is negative", i+1, part)
		}
		delays = append(delays, delay)
	}
	return delays, nil
}

func pushDelayBeforeIndex(defaultDelay time.Duration, delays []time.Duration, pushIndex int) time.Duration {
	if pushIndex <= 0 {
		return 0
	}
	delayIndex := pushIndex - 1
	if delayIndex < len(delays) {
		return delays[delayIndex]
	}
	return defaultDelay
}

func rewritePushSelectedAccountToken(state *bapConnState, push appPush) (appPush, bool) {
	if state == nil || state.replay == nil || push.appWrapper || push.bapID != 0x09 || len(push.payload) < 9 || push.payload[0] != 0x01 {
		return push, false
	}
	liveToken := state.replay.selectedAccountLiveServiceToken
	capturedToken := push.payload[1:9]
	rewrittenPayload, rewritten := rewriteCaptureReplaySelectedAccountTokenPayload(push.bapID, push.payload, capturedToken, liveToken)
	if !rewritten {
		return push, false
	}
	out := push
	out.payload = rewrittenPayload
	return out, true
}

func (s *Server) maybeForceCaptureReplayAfterKeepalive(conn net.Conn, remote string, state *bapConnState, keepaliveIndex int) bool {
	if state.replay == nil || !s.shouldForceCaptureReplayAfterKeepalive(keepaliveIndex) {
		return false
	}

	exchange, ok := state.replay.forceNextEncryptedExchange()
	if !ok {
		slog.Info("bap capture replay force miss",
			"remote", remote,
			"keepalive_index", keepaliveIndex,
		)
		return false
	}

	slog.Info("bap capture replay force exchange",
		"remote", remote,
		"keepalive_index", keepaliveIndex,
		"captured_client_id", exchange.clientFrame.id,
		"captured_client_name", bapMessageName(exchange.clientFrame.id),
		"captured_client_context", exchange.clientFrame.context,
		"captured_client_count", len(exchange.clientFrames),
		"server_frame_count", len(exchange.serverFrames),
		"server_only", s.ReplayForceServerOnly,
	)

	frames := exchange.serverFrames
	if s.ReplayForceServerOnly {
		var responseExchanges []forcedCapturedExchange
		frames, responseExchanges = splitCapturedForcedFramesForClients(exchange.allClientFrames(), frames)
		state.replay.queueForcedResponseExchanges(responseExchanges)
		queuedResponseFrameCount := 0
		for _, responseExchange := range responseExchanges {
			queuedResponseFrameCount += len(responseExchange.serverFrames)
		}
		if len(frames) == 0 {
			slog.Info("bap capture replay force skipped",
				"remote", remote,
				"keepalive_index", keepaliveIndex,
				"reason", "no_server_initiated_frames",
				"queued_response_exchange_count", len(responseExchanges),
				"queued_response_frame_count", queuedResponseFrameCount,
			)
			return false
		}
		slog.Info("bap capture replay force filtered",
			"remote", remote,
			"keepalive_index", keepaliveIndex,
			"forced_frame_count", len(frames),
			"queued_response_exchange_count", len(responseExchanges),
			"queued_response_frame_count", queuedResponseFrameCount,
		)
	}
	for _, frame := range frames {
		payload, err := frame.wirePayload()
		if err != nil {
			slog.Warn("bap capture replay force payload build failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
		payload, rewrittenSelectedAccount := s.rewriteCaptureReplaySelectedAccountPayloads(state, frame, payload)
		payload, rewrittenResourceIdentity := s.rewriteCaptureReplayResourcePayloads(state, frame, payload)
		payload, rewrittenActivityEndpoint := s.rewriteCaptureReplayActivityEndpoint(frame.id, payload)
		payload, rewrittenPeerUDPEndpoint := s.rewriteCaptureReplayPeerUDPEndpoint(frame.id, payload)
		payload, rewrittenDemoVaultItemKind := s.rewriteDemoVaultCapturedWeaponItemKind(frame, payload)
		payload, rewrittenDemoCharacterItemKind := s.rewriteDemoCharacterItemKind(frame, payload)
		reply, err := encryptedBAPMessage(&state.crypto, frame.id, frame.context, payload)
		if err != nil {
			slog.Warn("bap capture replay force build failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
		if _, err := conn.Write(reply); err != nil {
			slog.Warn("bap capture replay force write failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
		s.traceFrame(state, "server_to_client", 1, frame.id, frame.context, payload)
		state.recordServerMessage(frame.id)
		state.noteCapturedServerFrame(frame)
		slog.Info("bap capture replay force sent",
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
			"bytes", len(reply),
			"hex", hex.EncodeToString(reply),
		)
	}
	return true
}

func (s *Server) shouldForceCaptureReplayAfterKeepalive(keepaliveIndex int) bool {
	if s.ReplayForceAfterKeepalive > 0 && keepaliveIndex == s.ReplayForceAfterKeepalive {
		return true
	}
	for _, target := range s.ReplayForceAfterKeepalives {
		if target > 0 && keepaliveIndex == target {
			return true
		}
	}
	return false
}

func capturedServerInitiatedFrames(clientFrame capturedBAPFrame, frames []capturedBAPFrame) []capturedBAPFrame {
	out, _ := splitCapturedForcedFrames(clientFrame, frames)
	return out
}

func splitCapturedForcedFrames(clientFrame capturedBAPFrame, frames []capturedBAPFrame) ([]capturedBAPFrame, []capturedBAPFrame) {
	serverInitiated, responseExchanges := splitCapturedForcedFramesForClients([]capturedBAPFrame{clientFrame}, frames)
	var responses []capturedBAPFrame
	for _, exchange := range responseExchanges {
		responses = append(responses, exchange.serverFrames...)
	}
	return serverInitiated, responses
}

func splitCapturedForcedFramesForClients(clientFrames []capturedBAPFrame, frames []capturedBAPFrame) ([]capturedBAPFrame, []forcedCapturedExchange) {
	if capturedSelectedAccountResponseBatch(clientFrames, frames) {
		last := len(clientFrames) - 1
		exchanges := make([]forcedCapturedExchange, 0, len(clientFrames))
		for i, clientFrame := range clientFrames {
			exchange := forcedCapturedExchange{
				clientFrame:  clientFrame,
				clientFrames: append([]capturedBAPFrame(nil), clientFrames[:i+1]...),
			}
			if i == last {
				exchange.clientFrames = append([]capturedBAPFrame(nil), clientFrames...)
				exchange.serverFrames = append([]capturedBAPFrame(nil), frames...)
			}
			exchanges = append(exchanges, exchange)
		}
		return nil, exchanges
	}

	serverInitiated := make([]capturedBAPFrame, 0, len(frames))
	responseByClient := make(map[int][]capturedBAPFrame)
	activeResponseIndex := -1
	for _, frame := range frames {
		responseIndex := -1
		for i, clientFrame := range clientFrames {
			if capturedFrameRespondsToClient(clientFrame, frame) {
				responseIndex = i
				break
			}
		}
		if responseIndex >= 0 {
			responseByClient[responseIndex] = append(responseByClient[responseIndex], frame)
			activeResponseIndex = responseIndex
		} else if activeResponseIndex >= 0 {
			responseByClient[activeResponseIndex] = append(responseByClient[activeResponseIndex], frame)
		} else {
			serverInitiated = append(serverInitiated, frame)
		}
	}

	responseExchanges := make([]forcedCapturedExchange, 0, len(responseByClient))
	for i, clientFrame := range clientFrames {
		responseFrames := responseByClient[i]
		if len(responseFrames) == 0 && capturedBAPResponseID(clientFrame.id) != 0 {
			continue
		}
		responseExchanges = append(responseExchanges, forcedCapturedExchange{
			clientFrame:  clientFrame,
			clientFrames: []capturedBAPFrame{clientFrame},
			serverFrames: responseFrames,
		})
	}
	return serverInitiated, responseExchanges
}

func capturedSelectedAccountResponseBatch(clientFrames []capturedBAPFrame, frames []capturedBAPFrame) bool {
	if len(clientFrames) == 0 || len(frames) == 0 {
		return false
	}
	for _, frame := range clientFrames {
		if frame.id != 0x08 || !frame.isEncrypted() {
			return false
		}
	}
	for _, frame := range frames {
		if frame.id != 0x09 || !frame.isEncrypted() {
			return false
		}
	}
	return true
}

func capturedFrameRespondsToClient(clientFrame, serverFrame capturedBAPFrame) bool {
	replyID := capturedBAPResponseID(clientFrame.id)
	if replyID == 0 || serverFrame.id != replyID {
		return false
	}
	if capturedResponseUsesClientContext(clientFrame.id) && serverFrame.context != clientFrame.context {
		return false
	}
	return true
}

type appPush struct {
	bapID      uint16
	appID      uint32
	payload    []byte
	appWrapper bool
}

func (state *bapConnState) recordClientMessage(id uint16) {
	state.clientMessages = append(state.clientMessages, id)
}

func (state *bapConnState) recordServerMessage(id uint16) {
	state.serverMessages = append(state.serverMessages, id)
}

func (state *bapConnState) noteCapturedServerFrame(frame capturedBAPFrame) {
	if frame.context >= state.nextPushSeq {
		state.nextPushSeq = frame.context + 1
	}
	state.noteResourceSequences(frame)
}

var knownPushModes = []string{
	"12d-zero",
	"12d-empty",
	"bootstrap-zero",
	"direct-12d-zero",
	"direct-12d-mode4",
	"direct-12d-mode16",
	"direct-12d-empty",
	"direct-1b-profile",
	"direct-1b-counted-profile",
	"direct-1b-profile-setup-complete",
	"direct-9-min",
	"direct-9-account",
	"direct-14-zero",
	"direct-14-minus1",
	"direct-1c-type5",
	"direct-2c-type4-bind",
	"direct-64-account",
	"direct-7c-zero",
	"direct-7c-account",
	"direct-profile-account",
	"direct-profile-zero-account",
	"direct-7b-empty-list",
	"direct-7b-one-zero",
	"direct-7b-one-account",
	"direct-7b-one-account-flag1",
	"direct-7b-type4-snapshot",
	"direct-7b-type4-snapshot-a1-emptyblob",
	"direct-7b-type4-childschema-full",
	blackGardenQuestDiagnosticPushMode,
	inventoryAcquisitionDiagnosticPushMode,
	inventoryAcquisitionMeta3DiagnosticPushMode,
	inventoryAcquisitionSelectedPushMode,
	"direct-bootstrap-valid",
	"direct-bootstrap-valid-14-zero",
	"direct-bootstrap-valid-app1d1e-14-zero",
	"direct-bootstrap-zero-account-app1d1e-14-zero",
	"direct-bootstrap-valid-1b-09-7b",
	"direct-bootstrap-valid-14-zero-7b0c1",
	"direct-bootstrap-valid16-14-zero",
	"direct-bootstrap-valid-14-zero-12d16",
	"direct-bootstrap-valid-12d4-14-zero-12d16",
	"direct-bootstrap-valid-2c4-7b4-14-zero",
	"direct-bootstrap-valid-14bind-7b4",
	"direct-bootstrap-valid-14bind-7b4-childraw",
	"direct-bootstrap-valid-14bind-7b4-childkey",
	"direct-bootstrap-valid-14bind-7b4-childkey-nopres",
	"direct-bootstrap-valid-14bind-7b4-childkey-delta",
	"direct-bootstrap-valid-14bind-7b4-childschema",
	"direct-bootstrap-valid-14bind-7b4-childschema-delta",
	"direct-bootstrap-valid-14bind-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b4-childschema-full-apply",
	"direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply",
	"direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-counted1b-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-apply",
	"direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-12d16",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-12d-stage20-key",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-14bind",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key9-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-bodykey9-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key603b-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key6c81dc24-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-childclass0-min-apply",
	splitStage20RouteBits4E4CPushMode,
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4d4f-childclass0-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-row2d-keys-field3-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-row2d-keys-min-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-package-row-keys-field3-apply",
	splitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushMode,
	splitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushMode,
	splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushMode,
	splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode,
	splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode,
	splitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushMode,
	splitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushMode,
	stage20RouteBits4C4ERouteRow2DMinSource7KeysEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode,
	stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
	stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode,
	stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
	stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode,
	stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode,
	stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode,
	stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode,
	stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode,
	stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode,
	stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSource14InfEarlyPushMode,
	stage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinEarlyPushMode,
	stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinEarlyPushMode,
	stage20RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinEarlyPushMode,
	splitStage20ParamKeyExamplePushMode,
	splitStage20ParamKeyField3Stage20ExamplePushMode,
	splitStage20ParamKeysField3Stage20ExamplePushMode,
	stage20ParamKeyField3EarlyExamplePushMode,
	splitStage20RouteBranchKeysPushMode,
	splitStage20PackageRowKeysPushMode,
	splitStage20RouteRow2DKeysPushMode,
	stage20RouteBranchKeysEarlyPushMode,
	stage20PackageRowKeysEarlyPushMode,
	stage20RouteRow2DKeysEarlyPushMode,
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-stage20-request-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-stage20-request-sibling-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-stage20-request-sibling-values-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-sibling-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-apply",
	field3Stage20RequestSiblingValues01705BothPushMode,
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-24-apply",
	"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-all1-apply",
	"direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-apply",
	"direct-bootstrap-valid-14bind-7b0c1-flags-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3head-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f5-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f4f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f2f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f1f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-counted1b",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-1c5",
	"direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-counted1b-1c5",
	"direct-bootstrap-valid16-flag7b-14-zero",
	"direct-bootstrap-valid-14-minus1",
	"direct-raw-auth-trampoline",
	"app-raw-auth-trampoline",
	"direct-raw-auth-combined14",
	"direct-bootstrap-extended",
	"direct-bootstrap-min",
	"direct-bootstrap-zero",
	"hex",
}

const splitStage20Field3PushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-stage20-request-apply"
const splitStage20Field3SiblingPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-stage20-request-sibling-apply"
const splitStage20Field3SiblingValuesPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-stage20-request-sibling-values-apply"
const splitStage20Field3SiblingOnlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-field3-sibling-apply"
const splitStage20Mode16ActivityPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-12d16"
const splitStage20TupleActivityPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-12d-stage20-key"
const splitStage20BindGatePushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-14bind"
const splitStage20Key9PushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key9-childclass0-min-apply"
const splitStage20BodyKey9PushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-bodykey9-childclass0-min-apply"
const splitStage20Key603bPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key603b-childclass0-min-apply"
const splitStage20Key6c81dc24PushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key6c81dc24-childclass0-min-apply"
const splitStage20RouteBits4C4EPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-childclass0-min-apply"
const splitStage20RouteBits4E4CPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4e4c-childclass0-min-apply"
const splitStage20RouteBits4D4FPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4d4f-childclass0-min-apply"
const splitStage20RouteBits4C4ERouteRow2DKeysPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-row2d-keys-field3-apply"
const splitStage20RouteBits4C4ERouteRow2DKeysMinPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-row2d-keys-min-apply"
const splitStage20RouteBits4C4EPackageRowKeysPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-package-row-keys-field3-apply"
const splitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-package-row-keys-field3-route-row2d-keys-min-apply"
const splitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-apply"
const splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-apply"
const splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-row4-source-keys-apply"
const splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-row4-source-keys-min-apply"
const splitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-and-package0e-row-keys-field3-route-row2d-keys-min-apply"
const splitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4c4e-route-row2d-keys-min-source7-keys-field3-apply"
const stage20RouteBits4C4ERouteRow2DMinSource7KeysEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-row2d-keys-min-source7-keys-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-min-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-active-row0008-key-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-active-row0008-key-field3-then-14bind"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-active-row0008-key-field3-active-link21-key-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-active-row0008-key-field3-active-link21-key-field3-then-14bind"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14bind"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear"
const stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-selector-token-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-selector-token-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear"
const stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-apply"
const stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear"
const stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-plus-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear"
const stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-plus-routebits4c4e-route-and-package-row-keys-field3-selector-token-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear"
const stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode = "stage20-diagnostic-active-row0008-provider-list-source7-children-profilecomplete-then-14clear"
const stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode = "stage20-diagnostic-active-row0008-key-provider-list-source7-children-profilecomplete-then-14clear"
const stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-plus-routebits4c4e-route-and-package-row-keys-field3-selector-token-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-12d-stage20-key-then-14clear"
const stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-and-package0e-row-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-apply"
const stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-and-package0e-row-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode = "direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14bind"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode = "direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14inf"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-root-source-key-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSource14InfEarlyPushMode = "direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-root-source-key-field3-apply"
const stage20RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4e4c-route-branch-keys-field3-route-row2d-keys-min-apply"
const splitStage20ParamKeyPrefix = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key:"
const splitStage20ParamKeySuffix = "-childclass0-min-apply"
const splitStage20ParamKeyExamplePushMode = splitStage20ParamKeyPrefix + "cc635276" + splitStage20ParamKeySuffix
const splitStage20ParamKeyField3Stage20Suffix = "-childclass0-field3-stage20-request-sibling-values-01705-both-apply"
const splitStage20ParamKeyField3Stage20ExamplePushMode = splitStage20ParamKeyPrefix + "cc635276" + splitStage20ParamKeyField3Stage20Suffix
const splitStage20ParamKeysPrefix = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-keys:"
const splitStage20ParamKeysField3Stage20ExamplePushMode = splitStage20ParamKeysPrefix + "cc635276,efcc9d19" + splitStage20ParamKeyField3Stage20Suffix
const stage20ParamKeyField3EarlyPrefix = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-key:"
const stage20ParamKeyField3EarlyExamplePushMode = stage20ParamKeyField3EarlyPrefix + "cc635276" + splitStage20ParamKeyField3Stage20Suffix
const splitStage20RouteBranchKeysPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-stage20-route-branch-keys-field3-apply"
const splitStage20PackageRowKeysPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-stage20-package-row-keys-field3-apply"
const splitStage20RouteRow2DKeysPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-stage20-route-row2d-keys-field3-apply"
const stage20RouteBranchKeysEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-stage20-route-branch-keys-field3-apply"
const stage20PackageRowKeysEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-stage20-package-row-keys-field3-apply"
const stage20RouteRow2DKeysEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-stage20-route-row2d-keys-field3-apply"
const stage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-apply"
const stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinEarlyPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-apply"
const field3Stage20RequestSiblingValues01705BothPushMode = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-01705-both-apply"

var splitStage20RouteBranchKeys = []uint64{
	// Package-derived branch keys from the accepting 80822007 route:
	// 0034/0035/003b/003f/002c, plus descriptor-lookup keys seen near Stage20.
	0x00000000869e4b9f,
	0x00000000b5fe16a5,
	0x000000002f9af702,
	0x0000000050da29e8,
	0x0000000070037e22,
	0x00000000b4ad3452,
	0xd867a6127bdf6671,
	0xf1c2f4c2bcc0c446,
	0x537e615d7dccd2d7,
	0x76fadc9a6ef5051c,
}

var splitStage20PackageRowKeys = []uint64{
	// Package-derived child keys from 80822010_ref-80802dd5 rows 002c, 0034,
	// 0035, 0036, 003b, and 003d. This covers the active 80822009 route row
	// list, including the active-only 0036 branch keys omitted from the
	// accepting-route diagnostic set.
	0x76fadc9a6ef5051c,
	0xf1c2f4c2bcc0c446,
	0x0000000070037e22,
	0x00000000a50bcb42,
	0x00000000b4ad3452,
	0x00000000b82eac56,
	0x44453e42388d4bef,
	0xb25d4a440572c1af,
	0xa7082b5bbacaf3fa,
	0x000000002f9af702,
	0x0000000050da29e8,
	0xd867a6127bdf6671,
	0x38b4af906dfd3218,
	0x5a57a99656ff5c52,
	0xacc210fcc5d55b49,
	0x537e615d7dccd2d7,
	0x00000000609a75f0,
	0x41ab3c3150b09277,
}

var splitStage20RouteAndPackageRowKeys = uniqueStage20Keys(splitStage20RouteBranchKeys, splitStage20PackageRowKeys)

var splitStage20Row4SourceKeys = []uint64{
	// Source-key candidates from active package 80aa200d row 0004.
	0x08e0b32b5562154b,
	0x000000000d20b3dd,
}

var splitStage20Package0ERowKeys = []uint64{
	// Package-derived child keys from 8082200e_ref-80802dd5 rows 0000 and
	// 0013 that were not covered by the active 80822010 row list or the
	// route-bit 004e push. The 8082200e package is the owner family previously
	// seen around the Stage20 descriptor-row filtering path.
	0x000000003c22e1da,
	0x000000006bfa47d2,
	0x00000000cdc8f2b2,
	0x00000000d21c3a38,
	0x67781cea24371eb5,
	0xcbbc3b66595648c7,
	0xe91dc9d6ce3a53db,
	0x00000000cccbecb2,
}

var splitStage20RouteAndPackage0ERowKeys = uniqueStage20Keys(splitStage20RouteAndPackageRowKeys, splitStage20Package0ERowKeys)

var splitStage20RouteRow2DKeys = []uint64{
	// Package-derived child keys from 8082202d_ref-80802dd5 internal rows
	// 000c and 000d. Those row ids match the good/bad runtime route-admission
	// row ids produced from the active 0x0d descriptor third word.
	0x0000000070037e22,
	0x00000000a50bcb42,
	0x00000000b4ad3452,
	0x00000000b82eac56,
	0x19b23bff8e0b2203,
	0x26e802d776adc197,
	0x3a3c6696507daf1a,
	0x44453e42388d4bef,
	0x9bd5f6b74e1ee9af,
	0xa7deec214caee1cb,
	0xf1c2f4c2bcc0c446,
}

var splitStage20RouteRow2DSource7Keys = []uint64{
	// Package-derived child keys from 8082202d_ref-80802dd5 row 000b.
	// That row has seven children, matching the healthy selector source_count=7
	// seen for sibling 80822007/002d.
	0x0000000070037e22,
	0x00000000b4ad3452,
	0x38b4af906dfd3218,
	0x2e86ce22cfabebe6,
	0xacc210fcc5d55b49,
	0xe57b39d18dcb069e,
	0xf1c2f4c2bcc0c446,
}

var splitStage20RouteRow2DActiveRow0008MissingKeys = []uint64{
	// The active 80822009/002d provider binds to 8082202d row 0008. Its two
	// other children are already covered by route-row2d/source7 plans; this is
	// the remaining first child that currently appears as a raw/static target.
	0x000000002f4ef26b,
}

var splitStage20ActiveRootSourceKeys = []uint64{
	// Same-hit selected source key from the bad active 80822009/0032 installer
	// admission. The source object is the 80822009 root under the same parent.
	0x000000002ff97421,
}

var splitStage20ActiveLink21Keys = []uint64{
	// Same-hit link24 object key from the bad active 80822009/0032 dependency
	// branch. The linked object is 80822009/00210200 under the same active root.
	0x00000000cc89a6bd,
}

var splitStage20SelectorTokenKeys = []uint64{
	// Accepting 80822007/002d selector snapshots carry these package-family
	// tokens where the active 80822009/002d selector carries only row-0008
	// source material.
	0x0000000080aa24e2,
	0x0000000080aa2615,
}

func uniqueStage20Keys(groups ...[]uint64) []uint64 {
	seen := make(map[uint64]bool)
	var out []uint64
	for _, group := range groups {
		for _, key := range group {
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, key)
		}
	}
	return out
}

// KnownPushModes returns the accepted values for Server.PushMode in flag-help order.
func KnownPushModes() []string {
	return append([]string(nil), knownPushModes...)
}

func buildPushes(mode string, rawHex string) ([]appPush, error) {
	mode = strings.TrimSpace(mode)
	if options, ok, err := parseBlackGardenQuestDiagnosticMode(mode); ok {
		if err != nil {
			return nil, err
		}
		return blackGardenQuestDiagnosticPushesWithOptions(nil, options)
	}
	if options, ok, err := parseInventoryAcquisitionSelectedMode(mode); ok {
		if err != nil {
			return nil, err
		}
		return inventoryAcquisitionSelectedPushes(nil, options)
	}
	if mode == inventoryAcquisitionDiagnosticPushMode {
		return inventoryAcquisitionDiagnosticPushes(nil)
	}
	if mode == inventoryAcquisitionMeta3DiagnosticPushMode {
		return inventoryAcquisitionMeta3DiagnosticPushes(nil)
	}
	if mode == inventoryGearAcquisitionDiagnosticPushMode {
		return inventoryGearAcquisitionDiagnosticPushes(nil)
	}
	if key, ok, err := parseStage20ParamKeyField3EarlyMode(mode); ok || err != nil {
		if err != nil {
			return nil, err
		}
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteKeyField3Stage20FollowupPushes(key)...)
		return pushes, nil
	}
	if mode == stage20RouteBranchKeysEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20PackageRowKeysEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, splitStage20PackageRowKeysFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteRow2DKeysEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, splitStage20RouteRow2DKeysFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteRow2DMinSource7KeysEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteRow2DMinSource7KeysFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushMode {
		return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes(), nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes()
		pushes = append(pushes, stage20BindGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushes()
		pushes = append(pushes, stage20BindGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
		pushes = append(pushes, stage20BindGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
		pushes = append(pushes, stage20ActiveRow0008ProviderListSource7ChildrenFollowupPushes()...)
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
		pushes = append(pushes, stage20ActiveRow0008KeyProviderListSource7ChildrenFollowupPushes()...)
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
		pushes = append(pushes, stage20TupleActivityThenClearFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), nil
	}
	if mode == stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		pushes := stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
		pushes = append(pushes, stage20ClearGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes()
		pushes = append(pushes, stage20BindGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode {
		pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes()
		pushes = append(pushes, stage20InfGateFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSource14InfEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(0, 0xffffffff))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceFollowupPushes()...)
		return pushes, nil
	}
	if mode == stage20RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinEarlyPushMode {
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	}
	if key, paramSuffix, ok, err := parseSplitStage20ParamKeyMode(mode); ok || err != nil {
		if err != nil {
			return nil, err
		}
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		followup, _ := splitStage20ParamKeyFollowupPushes(key, paramSuffix)
		pushes = append(pushes, followup...)
		return pushes, nil
	}
	if keys, paramSuffix, ok, err := parseSplitStage20ParamKeysMode(mode); ok || err != nil {
		if err != nil {
			return nil, err
		}
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		followup, _ := splitStage20ParamKeysFollowupPushes(keys, paramSuffix)
		pushes = append(pushes, followup...)
		return pushes, nil
	}
	switch mode {
	case "12d-zero":
		return []appPush{{bapID: 0x11, appID: 0x12d, payload: make([]byte, 0x80), appWrapper: true}}, nil
	case "12d-empty":
		return []appPush{{bapID: 0x11, appID: 0x12d, appWrapper: true}}, nil
	case "bootstrap-zero":
		return []appPush{
			{bapID: 0x11, appID: 0x1b, payload: make([]byte, 0x100), appWrapper: true},
			{bapID: 0x11, appID: 0x09, payload: make([]byte, 0x0d), appWrapper: true},
			{bapID: 0x11, appID: 0x7b, appWrapper: true},
			{bapID: 0x11, appID: 0x12d, payload: make([]byte, 0x80), appWrapper: true},
		}, nil
	case "direct-12d-zero":
		return []appPush{{bapID: 0x12d, payload: make([]byte, 0x80)}}, nil
	case "direct-12d-mode4":
		return []appPush{{bapID: 0x12d, payload: mode4ActivityPayload()}}, nil
	case "direct-12d-mode16":
		return []appPush{{bapID: 0x12d, payload: mode16ActivityPayload()}}, nil
	case "direct-12d-empty":
		return []appPush{{bapID: 0x12d}}, nil
	case "direct-1b-profile":
		return []appPush{{bapID: 0x1b, payload: profileBufferPayload()}}, nil
	case "direct-1b-counted-profile":
		return []appPush{{bapID: 0x1b, payload: countedProfileBufferPayload()}}, nil
	case "direct-1b-profile-setup-complete":
		return []appPush{{bapID: 0x1b, payload: profileSetupCompletePayload()}}, nil
	case "direct-9-min":
		return []appPush{{bapID: 0x09, payload: selectedAccountPayload()}}, nil
	case "direct-9-account":
		return []appPush{{bapID: 0x09, payload: selectedAccountPayloadWithIDs()}}, nil
	case "direct-14-zero":
		return []appPush{{bapID: 0x14, payload: compactNinePayload(0, 0)}}, nil
	case "direct-14-minus1":
		return []appPush{{bapID: 0x14, payload: compactNinePayload(0, 0xffffffff)}}, nil
	case "direct-1c-type5":
		return []appPush{{bapID: 0x1c, payload: contentPackageType5Payload()}}, nil
	case "direct-2c-type4-bind":
		return []appPush{{bapID: 0x11, appID: 0x2c, payload: parentBindPayload(4, 1, 2), appWrapper: true}}, nil
	case "direct-64-account":
		return []appPush{{bapID: 0x64, payload: selectedAccountPayloadWithIDs()}}, nil
	case "direct-7c-zero":
		return []appPush{{bapID: 0x7c, payload: compactRecordPayload(false)}}, nil
	case "direct-7c-account":
		return []appPush{{bapID: 0x7c, payload: compactRecordPayload(true)}}, nil
	case "direct-profile-account":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
		}, nil
	case "direct-profile-zero-account":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayload()},
		}, nil
	case "direct-7b-empty-list":
		return []appPush{{bapID: 0x7b, payload: emptyListPayload()}}, nil
	case "direct-7b-one-zero":
		return []appPush{{bapID: 0x7b, payload: oneRecordListPayload(false, 0)}}, nil
	case "direct-7b-one-account":
		return []appPush{{bapID: 0x7b, payload: oneRecordListPayload(true, 0)}}, nil
	case "direct-7b-one-account-flag1":
		return []appPush{{bapID: 0x7b, payload: oneRecordListPayload(true, 1)}}, nil
	case "direct-7b-type4-snapshot":
		return []appPush{{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)}}, nil
	case "direct-7b-type4-snapshot-a1-emptyblob":
		return []appPush{
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0xa1, payload: variableBlobPayload(2, 0, nil)},
		}, nil
	case "direct-7b-type4-childschema-full":
		return []appPush{{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 0, 1, []childRecord{type4Class2FullChildRecord()})}}, nil
	case "direct-bootstrap-valid":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
		}, nil
	case "direct-bootstrap-valid-14-zero":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-valid-app1d1e-14-zero":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x11, appID: 0x1d, payload: raw1DTrampolinePayload(0, 0, 0), appWrapper: true},
			{bapID: 0x11, appID: 0x1e, payload: raw1ETrampolinePayload(0, 0, 0), appWrapper: true},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-zero-account-app1d1e-14-zero":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayload()},
			{bapID: 0x11, appID: 0x1d, payload: raw1DTrampolinePayload(0, 0, 0), appWrapper: true},
			{bapID: 0x11, appID: 0x1e, payload: raw1ETrampolinePayload(0, 0, 0), appWrapper: true},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-valid-1b-09-7b":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
		}, nil
	case "direct-bootstrap-valid-14-zero-7b0c1":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1MinimalChildRecord()})},
		}, nil
	case "direct-bootstrap-valid16-14-zero":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-valid-14-zero-12d16":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
		}, nil
	case "direct-bootstrap-valid-12d4-14-zero-12d16":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
		}, nil
	case "direct-bootstrap-valid-2c4-7b4-14-zero":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x11, appID: 0x2c, payload: parentBindPayload(4, 1, 2), appWrapper: true},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childraw":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 0, 1, []childRecord{type4Class2RawChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childkey":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 0, 1, []childRecord{type4Class2MinimalKeyChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childkey-nopres":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 0, 1, []childRecord{type4Class2NoPresenceKeyChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childkey-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2MinimalKeyChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childschema":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 0, 1, []childRecord{type4Class2SchemaKeyChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childschema-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2SchemaKeyChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-childschema-full-apply":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 1, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, type4ParentDescriptorKey, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, type4ParentDescriptorKey, 1, 1, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply":
		return type4Class0MinBootstrapPushes(compactNinePayload(0, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply":
		return type4Class0MinBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-counted1b-apply":
		return type4Class0MinCountedProfileBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-apply":
		return type4Class0MinProfileCompleteBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply":
		return type4Class0MinBootstrapPushesForKey(compactNinePayload(1, 0), type4Row34DescriptorKey), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply":
		return type4Class0MinBootstrapPushesWithBodyKey(compactNinePayload(1, 0), type4Row34DescriptorKey), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16":
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, appPush{bapID: 0x12d, payload: mode16ActivityPayload()})
		return pushes, nil
	case splitStage20Mode16ActivityPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, mode16ActivityFollowupPushes()...)
		return pushes, nil
	case splitStage20TupleActivityPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, stage20TupleActivityFollowupPushes()...)
		return pushes, nil
	case splitStage20BindGatePushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, stage20BindGateFollowupPushes()...)
		return pushes, nil
	case splitStage20Key9PushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0Key9FollowupPushes()...)
		return pushes, nil
	case splitStage20BodyKey9PushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0BodyKey9FollowupPushes()...)
		return pushes, nil
	case splitStage20Key603bPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0Key603bFollowupPushes()...)
		return pushes, nil
	case splitStage20Key6c81dc24PushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0Key6c81dc24FollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4EPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4EFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4E4CPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4E4CFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4D4FPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4D4FFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteRow2DKeysPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteRow2DKeysFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteRow2DKeysMinPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4EPackageRowKeysPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4EPackageRowKeysFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4EPackageRowKeysRouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0RouteBits4C4ERouteRow2DMinSource7KeysFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteBranchKeysPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
		return pushes, nil
	case splitStage20PackageRowKeysPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, splitStage20PackageRowKeysFollowupPushes()...)
		return pushes, nil
	case splitStage20RouteRow2DKeysPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, splitStage20RouteRow2DKeysFollowupPushes()...)
		return pushes, nil
	case splitStage20Field3PushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0Field3Stage20RequestFollowupPushes()...)
		return pushes, nil
	case splitStage20Field3SiblingPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0Field3Stage20RequestSiblingFollowupPushes()...)
		return pushes, nil
	case splitStage20Field3SiblingValuesPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0Field3Stage20RequestSiblingValuesFollowupPushes()...)
		return pushes, nil
	case splitStage20Field3SiblingOnlyPushMode:
		pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
		pushes = append(pushes, type4Class0Field3SiblingFollowupPushes()...)
		return pushes, nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply":
		return type4Class0ScalarsBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply":
		return type4Class0NumericNestedBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply":
		return type4Class0NumericNestedField7BootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply":
		return type4Class0Field1BootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply":
		return type4Class0Field3BootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply":
		return type4Class0Field3Stage20RequestBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply":
		return type4Class0Field3Stage20RequestSiblingBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-apply":
		return type4Class0Field3Stage20RequestSiblingValuesBootstrapPushes(compactNinePayload(1, 0)), nil
	case field3Stage20RequestSiblingValues01705BothPushMode:
		return type4Class0Field3Stage20RequestSiblingValues01705BothBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply":
		return type4Class0Field3SiblingBootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply":
		return type4Class0Field5BootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply":
		return type4Class0Field11BootstrapPushes(compactNinePayload(1, 0)), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-24-apply":
		return type4Class0Field8BootstrapPushes(compactNinePayload(1, 0), type4Class0Field8Index24Value1), nil
	case "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-all1-apply":
		return type4Class0Field8BootstrapPushes(compactNinePayload(1, 0), type4Class0Field8AllValue1), nil
	case "direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-apply":
		return type4Class0MinBootstrapPushes(compactNinePayload(0, 0xffffffff)), nil
	case "direct-bootstrap-valid-14bind-7b0c1-flags-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1FlagsChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3head-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3HeadField4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f5-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F5Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F5F6Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F5F6F7F8Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F5F6F7F8F9Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F5F6F7F8F9F10Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F5F6F7F8F9F10F11Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f4f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F4F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f2f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F2F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f1f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F1F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-counted1b":
		return []appPush{
			{bapID: 0x1b, payload: countedProfileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-1c5":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
			{bapID: 0x1c, payload: contentPackageType5Payload()},
		}, nil
	case "direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-counted1b-1c5":
		return []appPush{
			{bapID: 0x1b, payload: countedProfileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(0, 0, 0, 1, []childRecord{parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4ChildRecord()})},
			{bapID: 0x7b, payload: parentSnapshotPayload(4, 1, 0, 1)},
			{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, 1, 1, 0, []childRecord{type4Class2FullChildRecord()})},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
			{bapID: 0x1c, payload: contentPackageType5Payload()},
		}, nil
	case "direct-bootstrap-valid16-flag7b-14-zero":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 1)},
			{bapID: 0x12d, payload: mode16ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-valid-14-minus1":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0xffffffff)},
		}, nil
	case "direct-raw-auth-trampoline":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x14, payload: raw1DTrampolinePayload(0, 0, 0)},
			{bapID: 0x12d, payload: raw1ETrampolinePayload(0, 0, 0)},
		}, nil
	case "app-raw-auth-trampoline":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x11, appID: 0x1d, payload: raw1DTrampolinePayload(0, 0, 0), appWrapper: true},
			{bapID: 0x11, appID: 0x1e, payload: raw1ETrampolinePayload(0, 0, 0), appWrapper: true},
		}, nil
	case "direct-raw-auth-combined14":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x14, payload: raw1DTrampolinePayload(0, 0, 0)},
		}, nil
	case "direct-bootstrap-extended":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x64, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7c, payload: compactRecordPayload(true)},
			{bapID: 0x7b, payload: oneRecordListPayload(true, 0)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-min":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: emptyListPayload()},
			{bapID: 0x12d, payload: make([]byte, 0x80)},
		}, nil
	case "direct-bootstrap-zero":
		return []appPush{
			{bapID: 0x1b, payload: make([]byte, 0x100)},
			{bapID: 0x09, payload: make([]byte, 0x0d)},
			{bapID: 0x7b, payload: emptyListPayload()},
			{bapID: 0x12d, payload: make([]byte, 0x80)},
		}, nil
	case "hex":
		pushes, err := parseRawPushHexList(rawHex)
		if err != nil {
			return nil, err
		}
		return pushes, nil
	default:
		return nil, errors.New("unknown BAP push mode " + strconv.Quote(mode) + "; known modes: " + strings.Join(knownPushModes, ", "))
	}
}

func triggerSpecificPushes(mode string, triggerName string) ([]appPush, string, bool) {
	if !isSplitStage20PushMode(mode) {
		return nil, "", false
	}
	switch {
	case triggerName == "post-generated-ack":
		switch mode {
		case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode:
			return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes(), "bootstrap-row0008-active", true
		case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode:
			return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushes(), "bootstrap-row0008-active-link21", true
		case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode:
			return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), "bootstrap-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
			return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), "bootstrap-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode:
			return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(), "bootstrap-profilecomplete-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
			return stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), "bootstrap-selector-tokens-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
			return stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), "bootstrap-route-package-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode:
			return stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(), "bootstrap-profilecomplete-route-package-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode:
			return stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(), "bootstrap-profilecomplete-route-package-selector-tokens-source7-row0008-active-link21-root-source", true
		case stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode,
			stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode:
			return stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(), "bootstrap-profilecomplete-route-package-selector-tokens-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode:
			return stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(), "bootstrap-profilecomplete-route-package-selector-tokens-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
			return stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), "bootstrap-route-package0e-source7-row0008-active-link21-root-source", true
		case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode:
			return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes(), "bootstrap-source7-row0008-active-link21-root-source-14inf", true
		case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode:
			return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes(), "bootstrap-source7-row0008-active-link21-root-source-14inf", true
		}
		return type4Class0MinBootstrapPushes(compactNinePayload(1, 0)), "bootstrap-min", true
	case triggerName == "first-keepalive" || strings.HasPrefix(triggerName, "post-keepalive") || strings.HasPrefix(triggerName, "post-stage20-generated"):
		pushes, planName := splitStage20FollowupPushes(mode)
		return pushes, planName, true
	default:
		return nil, "unsupported-trigger", true
	}
}

func isSplitStage20PushMode(mode string) bool {
	if _, _, ok, err := parseSplitStage20ParamKeyMode(mode); ok {
		return err == nil
	}
	if _, _, ok, err := parseSplitStage20ParamKeysMode(mode); ok {
		return err == nil
	}
	switch mode {
	case splitStage20Field3PushMode,
		splitStage20Field3SiblingPushMode,
		splitStage20Field3SiblingValuesPushMode,
		splitStage20Field3SiblingOnlyPushMode,
		splitStage20Mode16ActivityPushMode,
		splitStage20TupleActivityPushMode,
		splitStage20BindGatePushMode,
		splitStage20Key9PushMode,
		splitStage20BodyKey9PushMode,
		splitStage20Key603bPushMode,
		splitStage20Key6c81dc24PushMode,
		splitStage20RouteBits4C4EPushMode,
		splitStage20RouteBits4E4CPushMode,
		splitStage20RouteBits4D4FPushMode,
		splitStage20RouteBits4C4ERouteRow2DKeysPushMode,
		splitStage20RouteBits4C4ERouteRow2DKeysMinPushMode,
		splitStage20RouteBits4C4EPackageRowKeysPushMode,
		splitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushMode,
		splitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushMode,
		splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushMode,
		splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode,
		splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode,
		splitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushMode,
		splitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushMode,
		stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode,
		stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode,
		stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode,
		stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode,
		stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode,
		stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode,
		stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode,
		stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode,
		stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode,
		stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode,
		stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode,
		splitStage20RouteBranchKeysPushMode,
		splitStage20PackageRowKeysPushMode,
		splitStage20RouteRow2DKeysPushMode:
		return true
	default:
		return false
	}
}

func splitStage20FollowupPushes(mode string) ([]appPush, string) {
	if key, paramSuffix, ok, err := parseSplitStage20ParamKeyMode(mode); ok && err == nil {
		return splitStage20ParamKeyFollowupPushes(key, paramSuffix)
	}
	if keys, paramSuffix, ok, err := parseSplitStage20ParamKeysMode(mode); ok && err == nil {
		return splitStage20ParamKeysFollowupPushes(keys, paramSuffix)
	}
	switch mode {
	case splitStage20Mode16ActivityPushMode:
		return mode16ActivityFollowupPushes(), "stage20-12d16-followup"
	case splitStage20TupleActivityPushMode:
		return stage20TupleActivityFollowupPushes(), "stage20-12d-stage20-key-followup"
	case splitStage20BindGatePushMode:
		return stage20BindGateFollowupPushes(), "stage20-14bind-followup"
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode:
		return stage20BindGateFollowupPushes(), "stage20-row0008-14bind-followup"
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode:
		return stage20BindGateFollowupPushes(), "stage20-row0008-active-link21-14bind-followup"
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode:
		return stage20BindGateFollowupPushes(), "stage20-source7-row0008-active-link21-root-source-14bind-followup"
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
		return stage20ClearGateFollowupPushes(), "stage20-source7-row0008-active-link21-root-source-14clear-followup"
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode:
		return stage20ClearGateFollowupPushes(), "stage20-profilecomplete-source7-row0008-active-link21-root-source-14clear-followup"
	case stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
		return stage20ClearGateFollowupPushes(), "stage20-selector-tokens-source7-row0008-active-link21-root-source-14clear-followup"
	case stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
		return stage20ClearGateFollowupPushes(), "stage20-route-package-source7-row0008-active-link21-root-source-14clear-followup"
	case stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode:
		return stage20ClearGateFollowupPushes(), "stage20-profilecomplete-route-package-source7-row0008-active-link21-root-source-14clear-followup"
	case stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode:
		return stage20ClearGateFollowupPushes(), "stage20-profilecomplete-route-package-selector-tokens-source7-row0008-active-link21-root-source-14clear-followup"
	case stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode:
		pushes := stage20ActiveRow0008ProviderListSource7ChildrenFollowupPushes()
		return append(pushes, stage20ClearGateFollowupPushes()...), "stage20-diagnostic-active-row0008-provider-list-source7-children-14clear-followup"
	case stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode:
		pushes := stage20ActiveRow0008KeyProviderListSource7ChildrenFollowupPushes()
		return append(pushes, stage20ClearGateFollowupPushes()...), "stage20-diagnostic-active-row0008-key-provider-list-source7-children-14clear-followup"
	case stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode:
		return stage20TupleActivityThenClearFollowupPushes(), "stage20-profilecomplete-route-package-selector-tokens-source7-row0008-active-link21-root-source-12d-stage20-key-14clear-followup"
	case stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode:
		return stage20ClearGateFollowupPushes(), "stage20-route-package0e-source7-row0008-active-link21-root-source-14clear-followup"
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode:
		return stage20BindGateFollowupPushes(), "stage20-source7-row0008-active-link21-root-source-14inf-14bind-followup"
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode:
		return stage20InfGateFollowupPushes(), "stage20-source7-row0008-active-link21-root-source-14inf-followup"
	case splitStage20Key9PushMode:
		return type4Class0Key9FollowupPushes(), "stage20-key9-childclass0-followup"
	case splitStage20BodyKey9PushMode:
		return type4Class0BodyKey9FollowupPushes(), "stage20-bodykey9-childclass0-followup"
	case splitStage20Key603bPushMode:
		return type4Class0Key603bFollowupPushes(), "stage20-key603b-childclass0-followup"
	case splitStage20Key6c81dc24PushMode:
		return type4Class0Key6c81dc24FollowupPushes(), "stage20-key6c81dc24-childclass0-followup"
	case splitStage20RouteBits4C4EPushMode:
		return type4Class0RouteBits4C4EFollowupPushes(), "stage20-routebits4c4e-childclass0-followup"
	case splitStage20RouteBits4E4CPushMode:
		return type4Class0RouteBits4E4CFollowupPushes(), "stage20-routebits4e4c-childclass0-followup"
	case splitStage20RouteBits4D4FPushMode:
		return type4Class0RouteBits4D4FFollowupPushes(), "stage20-routebits4d4f-childclass0-followup"
	case splitStage20RouteBits4C4ERouteRow2DKeysPushMode:
		return type4Class0RouteBits4C4ERouteRow2DKeysFollowupPushes(), "stage20-routebits4c4e-route-row2d-keys-field3-followup"
	case splitStage20RouteBits4C4ERouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteRow2DKeysMinFollowupPushes(), "stage20-routebits4c4e-route-row2d-keys-min-followup"
	case splitStage20RouteBits4C4EPackageRowKeysPushMode:
		return type4Class0RouteBits4C4EPackageRowKeysFollowupPushes(), "stage20-routebits4c4e-package-row-keys-field3-followup"
	case splitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4EPackageRowKeysRouteRow2DKeysMinFollowupPushes(), "stage20-routebits4c4e-package-row-keys-field3-route-row2d-keys-min-followup"
	case splitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinFollowupPushes(), "stage20-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-followup"
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes(), "stage20-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-followup"
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode:
		return type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysFollowupPushes(), "stage20-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-row4-source-keys-followup"
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinFollowupPushes(), "stage20-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-row4-source-keys-min-followup"
	case splitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinFollowupPushes(), "stage20-routebits4c4e-route-and-package0e-row-keys-field3-route-row2d-keys-min-followup"
	case splitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushMode:
		return type4Class0RouteBits4C4ERouteRow2DMinSource7KeysFollowupPushes(), "stage20-routebits4c4e-route-row2d-keys-min-source7-keys-field3-followup"
	case splitStage20RouteBranchKeysPushMode:
		return splitStage20RouteBranchKeysFollowupPushes(), "stage20-route-branch-keys-field3-followup"
	case splitStage20PackageRowKeysPushMode:
		return splitStage20PackageRowKeysFollowupPushes(), "stage20-package-row-keys-field3-followup"
	case splitStage20RouteRow2DKeysPushMode:
		return splitStage20RouteRow2DKeysFollowupPushes(), "stage20-route-row2d-keys-field3-followup"
	case splitStage20Field3SiblingPushMode:
		return type4Class0Field3Stage20RequestSiblingFollowupPushes(), "stage20-field3-request-sibling-followup"
	case splitStage20Field3SiblingValuesPushMode:
		return type4Class0Field3Stage20RequestSiblingValuesFollowupPushes(), "stage20-field3-request-sibling-values-followup"
	case splitStage20Field3SiblingOnlyPushMode:
		return type4Class0Field3SiblingFollowupPushes(), "stage20-field3-sibling-followup"
	default:
		return type4Class0Field3Stage20RequestFollowupPushes(), "stage20-field3-request-followup"
	}
}

func parseSplitStage20ParamKeyMode(mode string) (uint64, string, bool, error) {
	after, ok := strings.CutPrefix(strings.TrimSpace(mode), splitStage20ParamKeyPrefix)
	if !ok {
		return 0, "", false, nil
	}
	for _, suffix := range []string{splitStage20ParamKeySuffix, splitStage20ParamKeyField3Stage20Suffix} {
		keyText, ok := strings.CutSuffix(after, suffix)
		if !ok {
			continue
		}
		keyText = strings.TrimPrefix(strings.TrimSpace(keyText), "0x")
		if keyText == "" {
			return 0, suffix, true, errors.New("parameterized Stage20 key push mode requires a hex key")
		}
		key, err := strconv.ParseUint(keyText, 16, 64)
		if err != nil {
			return 0, suffix, true, err
		}
		return key, suffix, true, nil
	}
	return 0, "", true, errors.New("parameterized Stage20 key push mode must end with " + strconv.Quote(splitStage20ParamKeySuffix) + " or " + strconv.Quote(splitStage20ParamKeyField3Stage20Suffix))
}

func parseSplitStage20ParamKeysMode(mode string) ([]uint64, string, bool, error) {
	after, ok := strings.CutPrefix(strings.TrimSpace(mode), splitStage20ParamKeysPrefix)
	if !ok {
		return nil, "", false, nil
	}
	for _, suffix := range []string{splitStage20ParamKeySuffix, splitStage20ParamKeyField3Stage20Suffix} {
		keyText, ok := strings.CutSuffix(after, suffix)
		if !ok {
			continue
		}
		keys, err := parseStage20HexKeyList(keyText)
		if err != nil {
			return nil, suffix, true, err
		}
		if len(keys) < 2 {
			return nil, suffix, true, errors.New("parameterized Stage20 keys push mode requires at least two hex keys")
		}
		return keys, suffix, true, nil
	}
	return nil, "", true, errors.New("parameterized Stage20 keys push mode must end with " + strconv.Quote(splitStage20ParamKeySuffix) + " or " + strconv.Quote(splitStage20ParamKeyField3Stage20Suffix))
}

func parseStage20HexKeyList(text string) ([]uint64, error) {
	var keys []uint64
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimPrefix(strings.TrimSpace(part), "0x")
		if part == "" {
			return nil, errors.New("parameterized Stage20 keys push mode requires non-empty hex keys")
		}
		key, err := strconv.ParseUint(part, 16, 64)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, nil
}

func parseStage20ParamKeyField3EarlyMode(mode string) (uint64, bool, error) {
	after, ok := strings.CutPrefix(strings.TrimSpace(mode), stage20ParamKeyField3EarlyPrefix)
	if !ok {
		return 0, false, nil
	}
	keyText, ok := strings.CutSuffix(after, splitStage20ParamKeyField3Stage20Suffix)
	if !ok {
		return 0, true, errors.New("parameterized early Stage20 key push mode must end with " + strconv.Quote(splitStage20ParamKeyField3Stage20Suffix))
	}
	keyText = strings.TrimPrefix(strings.TrimSpace(keyText), "0x")
	if keyText == "" {
		return 0, true, errors.New("parameterized early Stage20 key push mode requires a hex key")
	}
	key, err := strconv.ParseUint(keyText, 16, 64)
	if err != nil {
		return 0, true, err
	}
	return key, true, nil
}

func splitStage20ParamKeyFollowupPushes(key uint64, paramSuffix string) ([]appPush, string) {
	switch paramSuffix {
	case splitStage20ParamKeyField3Stage20Suffix:
		return type4Class0RouteKeyField3Stage20FollowupPushes(key), "stage20-param-key-field3-stage20-followup"
	default:
		return type4Class0RouteKeyFollowupPushes(key), "stage20-param-key-childclass0-followup"
	}
}

func splitStage20ParamKeysFollowupPushes(keys []uint64, paramSuffix string) ([]appPush, string) {
	var pushes []appPush
	for _, key := range keys {
		keyPushes, _ := splitStage20ParamKeyFollowupPushes(key, paramSuffix)
		pushes = append(pushes, keyPushes...)
	}
	switch paramSuffix {
	case splitStage20ParamKeyField3Stage20Suffix:
		return pushes, "stage20-param-keys-field3-stage20-followup"
	default:
		return pushes, "stage20-param-keys-childclass0-followup"
	}
}

func splitStage20RouteBranchKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteBranchKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20PackageRowKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20PackageRowKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20RouteAndPackageRowKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteAndPackageRowKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20Row4SourceKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20Row4SourceKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20Row4SourceKeysMinFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20Row4SourceKeys, splitStage20ParamKeySuffix)
	return pushes
}

func splitStage20Package0ERowKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20Package0ERowKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20RouteAndPackage0ERowKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteAndPackage0ERowKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20RouteRow2DKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteRow2DKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20RouteRow2DKeysMinFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteRow2DKeys, splitStage20ParamKeySuffix)
	return pushes
}

func splitStage20RouteRow2DSource7KeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteRow2DSource7Keys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20RouteRow2DSource7KeysMinFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteRow2DSource7Keys, splitStage20ParamKeySuffix)
	return pushes
}

func splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20RouteRow2DActiveRow0008MissingKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20ActiveRootSourceKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20ActiveRootSourceKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20ActiveLink21KeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20ActiveLink21Keys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func splitStage20SelectorTokenKeysFollowupPushes() []appPush {
	pushes, _ := splitStage20ParamKeysFollowupPushes(splitStage20SelectorTokenKeys, splitStage20ParamKeyField3Stage20Suffix)
	return pushes
}

func stage20Source7Class0Children() []childRecord {
	children := make([]childRecord, 0, len(splitStage20RouteRow2DSource7Keys))
	for _, key := range splitStage20RouteRow2DSource7Keys {
		children = append(children, type4Class0ChildRecordForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}))
	}
	return children
}

func stage20ProviderListSource7ChildrenFollowupPushes(parentKey uint64) []appPush {
	// The 0x7b helpers can express a parent/class0 child snapshot, not the
	// runtime owner+0x178 provider pair, flags, or current-child fields.
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, parentKey, 2, 1, stage20Source7Class0Children())},
	}
}

func stage20ActiveRow0008ProviderListSource7ChildrenFollowupPushes() []appPush {
	return stage20ProviderListSource7ChildrenFollowupPushes(splitStage20ActiveRootSourceKeys[0])
}

func stage20ActiveRow0008KeyProviderListSource7ChildrenFollowupPushes() []appPush {
	return stage20ProviderListSource7ChildrenFollowupPushes(splitStage20RouteRow2DActiveRow0008MissingKeys[0])
}

func stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	return append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyFollowupPushes()...)
}

func stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	return append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyFollowupPushes()...)
}

func stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	return append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes()...)
}

func stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes() []appPush {
	pushes := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	pushes[0].payload = profileSetupCompletePayload()
	return pushes
}

func stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	return append(pushes, type4Class0RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes()...)
}

func stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	return append(pushes, type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes()...)
}

func stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes() []appPush {
	pushes := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	pushes[0].payload = profileSetupCompletePayload()
	return pushes
}

func stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	pushes = append(pushes, type4Class0RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes()...)
	pushes[0].payload = profileSetupCompletePayload()
	return pushes
}

func stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	return append(pushes, type4Class0RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes()...)
}

func stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes() []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(0, 0xffffffff))
	return append(pushes, type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes()...)
}

func triggerSpecificPushSentKey(planName string, triggerName string, stage20ZeroARequestIndex int, keepaliveIndex int) string {
	if _, ok := strings.CutPrefix(triggerName, "post-stage20-generated-from-"); ok && stage20ZeroARequestIndex > 0 {
		return planName + "/stage20-" + strconv.Itoa(stage20ZeroARequestIndex)
	}
	if _, ok := strings.CutPrefix(triggerName, "post-keepalive-from-"); ok && keepaliveIndex > 0 {
		return planName + "/keepalive-" + strconv.Itoa(keepaliveIndex)
	}
	return planName
}

func triggerSpecificPlanWasSent(state *bapConnState, planName string) bool {
	if state.triggerPushSent[planName] {
		return true
	}
	prefix := planName + "/"
	for sentKey := range state.triggerPushSent {
		if strings.HasPrefix(sentKey, prefix) {
			return true
		}
	}
	return false
}

func triggerSpecificPushPlansComplete(mode string, triggers string, state *bapConnState) bool {
	if !isSplitStage20PushMode(mode) || len(state.triggerPushSent) == 0 {
		return false
	}
	if strings.TrimSpace(triggers) == "" {
		triggers = "post-nat"
	}
	sawPlan := false
	for _, trigger := range splitPushTriggers(triggers) {
		pushes, planName, handled := triggerSpecificPushes(mode, trigger)
		if !handled || len(pushes) == 0 || planName == "" || planName == "unsupported-trigger" {
			continue
		}
		sawPlan = true
		if !triggerSpecificPlanWasSent(state, planName) {
			return false
		}
	}
	return sawPlan
}

func type4Class0MinBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0MinimalChildRecord())
}

func type4Class0MinCountedProfileBootstrapPushes(gatePayload []byte) []appPush {
	pushes := type4Class0MinBootstrapPushes(gatePayload)
	pushes[0].payload = countedProfileBufferPayload()
	return pushes
}

func type4Class0MinProfileCompleteBootstrapPushes(gatePayload []byte) []appPush {
	pushes := type4Class0MinBootstrapPushes(gatePayload)
	pushes[0].payload = profileSetupCompletePayload()
	return pushes
}

func type4Class0MinBootstrapPushesForKey(gatePayload []byte, key uint64) []appPush {
	return type4Class0BootstrapPushesForKey(gatePayload, key, type4Class0MinimalChildRecordForKey(key))
}

func type4Class0MinBootstrapPushesWithBodyKey(gatePayload []byte, bodyKey uint64) []appPush {
	return type4Class0BootstrapPushesForKey(gatePayload, type4ParentDescriptorKey, type4Class0MinimalChildRecordWithBodyKey(bodyKey))
}

func type4Class0Field8BootstrapPushes(gatePayload []byte, field8 type4Class0Field8Mode) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field8ChildRecord(field8))
}

func type4Class0ScalarsBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0ScalarsChildRecord())
}

func type4Class0NumericNestedBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0NumericNestedChildRecord())
}

func type4Class0NumericNestedField7BootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0NumericNestedField7ChildRecord())
}

func type4Class0Field1BootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field1ChildRecord())
}

func type4Class0Field3BootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field3ChildRecord())
}

func type4Class0Field3Stage20RequestBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field3Stage20RequestChildRecord())
}

func type4Class0Field3Stage20RequestSiblingBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field3Stage20RequestSiblingChildRecord())
}

func type4Class0Field3Stage20RequestSiblingValuesBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field3Stage20RequestSiblingValuesChildRecord())
}

func type4Class0Field3Stage20RequestSiblingValues01705BothBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field3Stage20RequestSiblingValues01705BothChildRecord())
}

func type4Class0Field3Stage20RequestFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, type4ParentDescriptorKey, 1, 1, []childRecord{type4Class0Field3Stage20RequestChildRecord()})},
	}
}

func type4Class0Field3Stage20RequestSiblingFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, type4ParentDescriptorKey, 1, 1, []childRecord{type4Class0Field3Stage20RequestSiblingChildRecord()})},
	}
}

func type4Class0Field3Stage20RequestSiblingValuesFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, type4ParentDescriptorKey, 1, 1, []childRecord{type4Class0Field3Stage20RequestSiblingValuesChildRecord()})},
	}
}

func type4Class0Field3SiblingFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, type4ParentDescriptorKey, 1, 1, []childRecord{type4Class0Field3SiblingChildRecord()})},
	}
}

func mode16ActivityFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x12d, payload: mode16ActivityPayload()},
	}
}

func stage20TupleActivityFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x12d, payload: stage20TupleActivityPayload()},
	}
}

func stage20TupleActivityThenClearFollowupPushes() []appPush {
	pushes := stage20TupleActivityFollowupPushes()
	return append(pushes, stage20ClearGateFollowupPushes()...)
}

func stage20BindGateFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x14, payload: compactNinePayload(0, 0)},
	}
}

func stage20ClearGateFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x14, payload: compactNinePayload(1, 0)},
	}
}

func stage20InfGateFollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x14, payload: compactNinePayload(0, 0xffffffff)},
	}
}

func type4Class0Key9FollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotPayload(4, type4Row34DescriptorKey, 0, 1)},
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, type4Row34DescriptorKey, 1, 1, []childRecord{type4Class0MinimalChildRecordForKey(type4Row34DescriptorKey)})},
	}
}

func type4Class0Key603bFollowupPushes() []appPush {
	return type4Class0RouteKeyFollowupPushes(type4OwnerRouteDescriptorKey)
}

func type4Class0Key6c81dc24FollowupPushes() []appPush {
	return type4Class0RouteKeyFollowupPushes(type4Stage20BindingDescriptorKey)
}

func type4Class0RouteBits4D4FFollowupPushes() []appPush {
	pushes := type4Class0RouteKeyFollowupPushes(type4RouteBit4DDescriptorKey)
	return append(pushes, type4Class0RouteKeyFollowupPushes(type4RouteBit4FDescriptorKey)...)
}

func type4Class0RouteBits4C4EFollowupPushes() []appPush {
	pushes := type4Class0RouteKeyFollowupPushes(type4RouteBit4CDescriptorKey)
	return append(pushes, type4Class0RouteKeyFollowupPushes(type4RouteBit4EDescriptorKey)...)
}

func type4Class0RouteBits4E4CFollowupPushes() []appPush {
	pushes := type4Class0RouteKeyFollowupPushes(type4RouteBit4EDescriptorKey)
	return append(pushes, type4Class0RouteKeyFollowupPushes(type4RouteBit4CDescriptorKey)...)
}

func type4Class0RouteBits4C4ERouteRow2DKeysFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	return append(pushes, splitStage20RouteRow2DKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteRow2DKeysMinFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	return append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
}

func type4Class0RouteBits4C4EPackageRowKeysFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	return append(pushes, splitStage20PackageRowKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4EPackageRowKeysRouteRow2DKeysMinFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20PackageRowKeysFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteAndPackageRowKeysFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes()
	return append(pushes, splitStage20Row4SourceKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes()
	return append(pushes, splitStage20Row4SourceKeysMinFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteAndPackage0ERowKeysFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteRow2DMinSource7KeysFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DSource7KeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DSource7KeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DSource7KeysMinFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyFollowupPushes()
	return append(pushes, splitStage20ActiveLink21KeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DSource7KeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20ActiveLink21KeysFollowupPushes()...)
	return append(pushes, splitStage20ActiveRootSourceKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20SelectorTokenKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DSource7KeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20ActiveLink21KeysFollowupPushes()...)
	return append(pushes, splitStage20ActiveRootSourceKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteAndPackageRowKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DSource7KeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20ActiveLink21KeysFollowupPushes()...)
	return append(pushes, splitStage20ActiveRootSourceKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteAndPackageRowKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20SelectorTokenKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DSource7KeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20ActiveLink21KeysFollowupPushes()...)
	return append(pushes, splitStage20ActiveRootSourceKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4EFollowupPushes()
	pushes = append(pushes, splitStage20RouteAndPackage0ERowKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DSource7KeysFollowupPushes()...)
	pushes = append(pushes, splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()...)
	pushes = append(pushes, splitStage20ActiveLink21KeysFollowupPushes()...)
	return append(pushes, splitStage20ActiveRootSourceKeysFollowupPushes()...)
}

func type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysFollowupPushes()
	return append(pushes, splitStage20ActiveRootSourceKeysFollowupPushes()...)
}

func type4Class0RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinFollowupPushes() []appPush {
	pushes := type4Class0RouteBits4E4CFollowupPushes()
	pushes = append(pushes, splitStage20RouteBranchKeysFollowupPushes()...)
	return append(pushes, splitStage20RouteRow2DKeysMinFollowupPushes()...)
}

func type4Class0RouteKeyFollowupPushes(key uint64) []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotPayload(4, key, 0, 1)},
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, key, 1, 1, []childRecord{type4Class0MinimalChildRecordForKey(key)})},
	}
}

func type4Class0RouteKeyField3Stage20FollowupPushes(key uint64) []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotPayload(4, key, 0, 1)},
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, key, 1, 1, []childRecord{type4Class0ChildRecordForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})})},
	}
}

func type4Class0BodyKey9FollowupPushes() []appPush {
	return []appPush{
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, type4ParentDescriptorKey, 1, 1, []childRecord{type4Class0MinimalChildRecordWithBodyKey(type4Row34DescriptorKey)})},
	}
}

func type4Class0Field3SiblingBootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field3SiblingChildRecord())
}

func type4Class0Field5BootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field5ChildRecord())
}

func type4Class0Field11BootstrapPushes(gatePayload []byte) []appPush {
	return type4Class0BootstrapPushes(gatePayload, type4Class0Field11ChildRecord())
}

func type4Class0BootstrapPushes(gatePayload []byte, class0 childRecord) []appPush {
	return type4Class0BootstrapPushesForKey(gatePayload, type4ParentDescriptorKey, class0)
}

func type4Class0BootstrapPushesForKey(gatePayload []byte, key uint64, class0 childRecord) []appPush {
	return []appPush{
		{bapID: 0x1b, payload: profileBufferPayload()},
		{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
		{bapID: 0x12d, payload: mode4ActivityPayload()},
		{bapID: 0x14, payload: gatePayload},
		{bapID: 0x7b, payload: parentSnapshotPayload(4, key, 0, 1)},
		{bapID: 0x7b, payload: parentSnapshotWithChildrenPayload(4, key, 1, 1, []childRecord{class0})},
	}
}

func describePushes(pushes []appPush) string {
	var out strings.Builder
	for i, push := range pushes {
		if i > 0 {
			out.WriteByte(' ')
		}
		out.WriteByte('#')
		out.WriteString(strconv.Itoa(i + 1))
		out.WriteString(":bap=0x")
		out.WriteString(strconv.FormatUint(uint64(push.bapID), 16))
		if name := bapMessageName(push.bapID); name != "" {
			out.WriteByte('(')
			out.WriteString(name)
			out.WriteByte(')')
		}
		if push.appWrapper {
			out.WriteString("/app=0x")
			out.WriteString(strconv.FormatUint(uint64(push.appID), 16))
			if name := bapAppIDName(push.appID); name != "" {
				out.WriteByte('(')
				out.WriteString(name)
				out.WriteByte(')')
			}
		}
		out.WriteString("/len=")
		out.WriteString(strconv.Itoa(len(push.payload)))
	}
	return out.String()
}

func describePushPayloads(pushes []appPush) string {
	var out strings.Builder
	for i, push := range pushes {
		if i > 0 {
			out.WriteByte(' ')
		}
		out.WriteByte('#')
		out.WriteString(strconv.Itoa(i + 1))
		out.WriteString(":")
		out.WriteString(formatBAPID(push.bapID))
		if push.appWrapper {
			out.WriteString("/app=0x")
			out.WriteString(strconv.FormatUint(uint64(push.appID), 16))
			if name := bapAppIDName(push.appID); name != "" {
				out.WriteByte('(')
				out.WriteString(name)
				out.WriteByte(')')
			}
		}
		out.WriteString("/len=")
		out.WriteString(strconv.Itoa(len(push.payload)))
		out.WriteString("/sha256_8=")
		out.WriteString(payloadDigestPrefixHex(push.payload))
		if head := payloadHeadHex(push.payload, 16); head != "" {
			out.WriteString("/head=")
			out.WriteString(head)
		}
		if tail := payloadTailHex(push.payload, 16); tail != "" {
			out.WriteString("/tail=")
			out.WriteString(tail)
		}
	}
	return out.String()
}

func describeGeneratedResponses(responses []generatedBAPResponse) string {
	var out strings.Builder
	for i, response := range responses {
		if i > 0 {
			out.WriteByte(' ')
		}
		out.WriteByte('#')
		out.WriteString(strconv.Itoa(i + 1))
		out.WriteString(":id=")
		out.WriteString(formatBAPID(response.msgID))
		out.WriteString("/mode=")
		out.WriteString(response.mode)
		out.WriteString("/len=")
		out.WriteString(strconv.Itoa(len(response.payload)))
		out.WriteString("/sha256_8=")
		out.WriteString(payloadDigestPrefixHex(response.payload))
		if head := payloadHeadHex(response.payload, 16); head != "" {
			out.WriteString("/head=")
			out.WriteString(head)
		}
		if tail := payloadTailHex(response.payload, 16); tail != "" {
			out.WriteString("/tail=")
			out.WriteString(tail)
		}
	}
	return out.String()
}

func payloadDigestPrefixHex(payload []byte) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:8])
}

func payloadHeadHex(payload []byte, maxBytes int) string {
	if maxBytes <= 0 || len(payload) == 0 {
		return ""
	}
	return hex.EncodeToString(payload[:min(len(payload), maxBytes)])
}

func payloadTailHex(payload []byte, maxBytes int) string {
	if maxBytes <= 0 || len(payload) <= maxBytes {
		return ""
	}
	return hex.EncodeToString(payload[len(payload)-maxBytes:])
}

func describeMessageIDs(ids []uint16) string {
	var out strings.Builder
	for i, id := range ids {
		if i > 0 {
			out.WriteString(" -> ")
		}
		out.WriteString(formatBAPID(id))
	}
	return out.String()
}

func formatBAPID(id uint16) string {
	var out strings.Builder
	out.WriteString("0x")
	out.WriteString(strconv.FormatUint(uint64(id), 16))
	if name := bapMessageName(id); name != "" {
		out.WriteByte('(')
		out.WriteString(name)
		out.WriteByte(')')
	}
	return out.String()
}

func bapMessageName(id uint16) string {
	switch id {
	case 0x06:
		return "service-select-request"
	case 0x07:
		return "service-select-status"
	case 0x08:
		return "selected-account-request"
	case 0x09:
		return "selected-account"
	case 0x0a:
		return "generated-completion-request"
	case 0x0b:
		return "generated-completion-response"
	case 0x0c:
		return "generated-completion-ack-request"
	case 0x0d:
		return "generated-completion-ack-status"
	case 0x0e:
		return "unknown-0e-request"
	case 0x0f:
		return "unknown-0f-status"
	case 0x11:
		return "application-wrapper"
	case 0x12:
		return "unknown-12-request"
	case 0x13:
		return "unknown-13-status"
	case 0x14:
		return "account-activity-bind"
	case 0x15:
		return "unknown-15-request"
	case 0x16:
		return "unknown-16-status"
	case 0x17:
		return "identity-key-lookup-request"
	case 0x18:
		return "identity-key-lookup-status"
	case 0x19:
		return "session-login-request"
	case 0x1a:
		return "session-login-response"
	case 0x1e:
		return "retail-preface-request"
	case 0x1f:
		return "retail-preface-response"
	case 0x20:
		return "unknown-20-request"
	case 0x21:
		return "unknown-21-status"
	case 0x1b:
		return "profile-buffer"
	case 0x2a:
		return "unknown-2a-request"
	case 0x2b:
		return "unknown-2b-status"
	case 0x64:
		return "selected-account-extended"
	case 0x79:
		return "encrypted-handshake-request"
	case 0x7a:
		return "encrypted-handshake-status"
	case 0x7b:
		return "record-list"
	case 0x7c:
		return "compact-record"
	case 0xa1:
		return "variable-blob"
	case 0xfa:
		return "keepalive-request"
	case 0xfb:
		return "keepalive-status"
	case 0x12d:
		return "activity-state"
	case 0x12e:
		return "nat-report"
	case 0x12f:
		return "nat-report-status"
	default:
		return ""
	}
}

func bapAppIDName(id uint32) string {
	switch id {
	case 0x09:
		return "selected-account"
	case 0x1b:
		return "profile-buffer"
	case 0x1d:
		return "auth-trampoline-selector"
	case 0x1e:
		return "auth-trampoline-carrier"
	case 0x2c:
		return "parent-bind"
	case 0x7b:
		return "record-list"
	case 0x12d:
		return "activity-state"
	default:
		return ""
	}
}

func parseRawPushHexList(rawHex string) ([]appPush, error) {
	var pushes []appPush
	for _, part := range strings.Split(rawHex, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if mode, ok := strings.CutPrefix(part, "mode:"); ok {
			modePushes, err := buildPushes(strings.TrimSpace(mode), "")
			if err != nil {
				return nil, err
			}
			pushes = append(pushes, modePushes...)
			continue
		}
		push, err := parseRawPushHex(part)
		if err != nil {
			return nil, err
		}
		pushes = append(pushes, push)
	}
	if len(pushes) == 0 {
		return nil, errors.New("empty BAP push hex")
	}
	return pushes, nil
}

func parseRawPushHex(rawHex string) (appPush, error) {
	text := strings.TrimSpace(rawHex)
	if appIDText, rest, ok := strings.Cut(text, ":"); ok && strings.EqualFold(strings.TrimSpace(appIDText), "app") {
		appIDText, payloadText, ok := strings.Cut(rest, ":")
		if !ok {
			return appPush{}, errors.New("app push hex must be app:<app-id>:<hex>")
		}
		appID, err := strconv.ParseUint(strings.TrimSpace(appIDText), 0, 32)
		if err != nil {
			return appPush{}, err
		}
		payload, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(payloadText), "0x"))
		if err != nil {
			return appPush{}, err
		}
		return appPush{
			bapID:      0x11,
			appID:      uint32(appID),
			payload:    payload,
			appWrapper: true,
		}, nil
	}

	bapID := uint16(0x12d)
	if prefix, rest, ok := strings.Cut(text, ":"); ok {
		id, err := strconv.ParseUint(strings.TrimSpace(prefix), 0, 16)
		if err != nil {
			return appPush{}, err
		}
		bapID = uint16(id)
		text = strings.TrimSpace(rest)
	}
	payload, err := hex.DecodeString(strings.TrimPrefix(text, "0x"))
	if err != nil {
		return appPush{}, err
	}
	return appPush{bapID: bapID, payload: payload}, nil
}

func buildPushFrame(crypto *sessionCrypto, push appPush, seq uint32) ([]byte, error) {
	if push.appWrapper {
		return encryptedAppPush(crypto, push.appID, seq, push.payload)
	}
	return encryptedBAPMessage(crypto, push.bapID, seq, push.payload)
}

type pushCadenceSpec struct {
	mode      string
	chunkSize int
}

func (s *Server) pushCadence() pushCadenceSpec {
	raw := strings.TrimSpace(s.PushCadence)
	if suffix, ok := strings.CutPrefix(raw, "chunk:"); ok {
		size, err := strconv.Atoi(strings.TrimSpace(suffix))
		if err == nil && size > 0 {
			return pushCadenceSpec{mode: "chunk", chunkSize: size}
		}
		return pushCadenceSpec{mode: "burst"}
	}
	switch raw {
	case "", "burst":
		return pushCadenceSpec{mode: "burst"}
	case "per-trigger":
		return pushCadenceSpec{mode: "per-trigger", chunkSize: 1}
	case "repeat-burst":
		return pushCadenceSpec{mode: "repeat-burst"}
	default:
		return pushCadenceSpec{mode: "burst"}
	}
}

func profileBufferPayload() []byte {
	payload := make([]byte, 0x100)
	copy(payload, []byte("d1-local-profile"))
	return payload
}

func countedProfileBufferPayload() []byte {
	name := []byte("d1-local-profile")
	payload := make([]byte, 0x100)
	payload[0] = byte(len(name))
	copy(payload[1:], name)
	return payload
}

func profileSetupCompletePayload() []byte {
	payload := countedProfileBufferPayload()
	payload[0]++
	payload[1+int(payload[0])-1] = 1
	return payload
}

func selectedAccountPayload() []byte {
	payload := make([]byte, 0x11)
	payload[0] = 1
	return payload
}

func selectedAccountPayloadWithIDs() []byte {
	payload := selectedAccountPayload()
	binary.BigEndian.PutUint64(payload[1:9], 1)
	binary.BigEndian.PutUint32(payload[9:13], 1)
	return payload
}

func compactNinePayload(kind byte, value uint32) []byte {
	payload := make([]byte, 9)
	payload[0] = kind
	binary.BigEndian.PutUint32(payload[1:5], value)
	return payload
}

func contentPackageType5Payload() []byte {
	payload := make([]byte, 0x114)
	binary.BigEndian.PutUint32(payload[0:4], 5)
	binary.BigEndian.PutUint32(payload[4:8], 1)
	return payload
}

func parentBindPayload(parentType byte, parentKey uint64, stateArg byte) []byte {
	payload := make([]byte, 0x11)
	payload[0] = parentType
	binary.BigEndian.PutUint64(payload[8:16], parentKey)
	payload[0x10] = stateArg
	return payload
}

func compactRecordPayload(accountIDs bool) []byte {
	payload := make([]byte, 0x0e)
	if accountIDs {
		binary.BigEndian.PutUint32(payload[0:4], 1)
		binary.BigEndian.PutUint64(payload[4:12], 1)
	}
	return payload
}

func variableBlobPayload(kind byte, id uint32, body []byte) []byte {
	if kind != 1 && kind != 2 {
		panic("bap: variable blob kind must be 1 or 2")
	}
	headerLen := 9
	if kind == 1 {
		headerLen = 13
	}
	payload := make([]byte, headerLen+len(body))
	payload[0] = kind
	binary.BigEndian.PutUint32(payload[1:5], id)
	binary.BigEndian.PutUint32(payload[5:9], uint32(len(body)))
	copy(payload[headerLen:], body)
	return payload
}

func emptyListPayload() []byte {
	return resourceListPayload(ResourceList{})
}

func oneRecordListPayload(accountIDs bool, flags byte) []byte {
	parent := ResourceParent{Flags: flags}
	if accountIDs {
		parent.Type = 1
		parent.Key = 1
	}
	return resourceListPayload(ResourceList{Parents: []ResourceParent{parent}})
}

func parentSnapshotPayload(parentType uint32, parentKey uint64, sequence uint32, flags byte) []byte {
	return resourceListPayload(ResourceList{Parents: []ResourceParent{{
		Type:     parentType,
		Key:      parentKey,
		Sequence: sequence,
		Flags:    flags,
	}}})
}

type childRecord struct {
	childType uint32
	childKey  uint64
	body      []byte
}

// Runtime lookup in 0x0041b928 compares the child header against the resolved
// schema object token, not the nested row schema checksum at 0x00f89c68+4.
const type4ParentDescriptorKey = 0x0000000100000000
const type4Row34DescriptorKey = 0x0000000900000000
const type4OwnerRouteDescriptorKey = 0x00000000603b1b64
const type4Stage20BindingDescriptorKey = 0x000000006c81dc24
const type4RouteBit4CDescriptorKey = 0xe5ad5231721d2d43
const type4RouteBit4DDescriptorKey = 0x93179419e7eb3bb2
const type4RouteBit4EDescriptorKey = 0x39103557c456a048
const type4RouteBit4FDescriptorKey = 0xfd783812182c38e3
const type4Class0ChildHeaderToken = 0x88190fe1
const type4Class2ChildHeaderToken = 0x264e4bef
const parent0Class1ChildHeaderToken = 0xa0a1bc80

func parentSnapshotWithChildrenPayload(parentType uint32, parentKey uint64, sequence uint32, flags byte, children []childRecord) []byte {
	resourceChildren := make([]ResourceChild, 0, len(children))
	for _, child := range children {
		resourceChildren = append(resourceChildren, ResourceChild{
			Token: child.childType,
			Key:   child.childKey,
			Body:  child.body,
		})
	}
	return resourceListPayload(ResourceList{Parents: []ResourceParent{{
		Type:     parentType,
		Key:      parentKey,
		Sequence: sequence,
		Flags:    flags,
		Children: resourceChildren,
	}}})
}

func type4Class2RawChildRecord() childRecord {
	body := make([]byte, 0x78)
	binary.BigEndian.PutUint64(body[0:8], 1)
	binary.BigEndian.PutUint16(body[0x10:0x12], 1)
	binary.BigEndian.PutUint16(body[0x18:0x1a], 1)
	binary.BigEndian.PutUint16(body[0x28:0x2a], 1)
	binary.BigEndian.PutUint32(body[0x30:0x34], 1)
	return childRecord{
		childType: 0x80801732,
		childKey:  1,
		body:      body,
	}
}

func parent0Class1MinimalChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      []byte{0x80, 0, 0, 0, 0, 0, 0, 0, 0x80},
	}
}

func parent0Class1FlagsChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1FlagsBody(),
	}
}

func parent0Class1FlagsBody() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)

	// Leave fields 2-4 absent in this bounded first trial. Field 3 is a large
	// profile/list subtree, and field 4 starts with an unresolved type 11 field.
	bits.writeBit(false)
	bits.writeBit(false)
	bits.writeBit(false)

	return bits.bytes()
}

func parent0Class1Field2ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Body(),
	}
}

func parent0Class1Field2Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)

	// field 2: nested 0x8080181a at row+0x0c. It is a fixed-width,
	// no-presence 0x24-byte scalar block; encode scalar value 1 throughout.
	writeParent0Class1Field2(&bits)

	// Leave the large profile/list subtree and unresolved tail absent.
	bits.writeBit(false)
	bits.writeBit(false)

	return bits.bytes()
}

func parent0Class1Field2Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field4Body(),
	}
}

func parent0Class1Field2Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)

	// Leave field 3 absent; it is the large profile/list subtree.
	bits.writeBit(false)

	// field 4: nested 0x80801923 at row+0x7a0. The decoded schema has
	// presence bits for a zero-width type 11 field, a biased u32, and a biased
	// s16; encode scalar value 1 for the bounded numeric fields.
	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3HeadField4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3HeadField4Body(),
	}
}

func parent0Class1Field2Field3HeadField4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)

	// field 3: nested 0x80801855 at row+0x30. Field 0 is a biased u32; leave
	// the twelve larger nested/profile/list subtrees absent for this trial.
	writeParent0Class1Field3Head(&bits)
	for i := 0; i < 12; i++ {
		bits.writeBit(false)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F5Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F5Field4Body(),
	}
}

func parent0Class1Field2Field3F5Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	// field3 fields 1-4 are nested/profile-heavy branches. Field 5 is a
	// bounded numeric block: nested 0x808046d7 with 26 biased s16 fields.
	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}
	bits.writeBit(true)
	writeParent0Class1PresentS16Block(&bits, 26)
	for i := 0; i < 7; i++ {
		bits.writeBit(false)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F5F6Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F5F6Field4Body(),
	}
}

func parent0Class1Field2Field3F5F6Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	// Add the next bounded numeric block after field5: field6 is nested
	// 0x808045c4 with 16 biased s16 fields.
	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}
	bits.writeBit(true)
	writeParent0Class1PresentS16Block(&bits, 26)
	bits.writeBit(true)
	writeParent0Class1PresentS16Block(&bits, 16)
	for i := 0; i < 6; i++ {
		bits.writeBit(false)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F5F6F7F8Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F5F6F7F8Field4Body(),
	}
}

func parent0Class1Field2Field3F5F6F7F8Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	// Fields 5-8 are the bounded numeric portion of field3. Field5 has 26
	// biased s16 values; fields 6-8 each use the 16-value 0x808045c4 schema.
	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F5F6F7F8F9Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F5F6F7F8F9Field4Body(),
	}
}

func parent0Class1Field2Field3F5F6F7F8F9Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	bits.writeBit(true)
	writeParent0Class1LeafU8U32Block(&bits, 16)
	for i := 0; i < 3; i++ {
		bits.writeBit(false)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F5F6F7F8F9F10Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F5F6F7F8F9F10Field4Body(),
	}
}

func parent0Class1Field2Field3F5F6F7F8F9F10Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 2; i++ {
		bits.writeBit(true)
		writeParent0Class1LeafU8U32Block(&bits, 16)
	}
	for i := 0; i < 2; i++ {
		bits.writeBit(false)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F5F6F7F8F9F10F11Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F5F6F7F8F9F10F11Field4Body(),
	}
}

func parent0Class1Field2Field3F5F6F7F8F9F10F11Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 3; i++ {
		bits.writeBit(true)
		writeParent0Class1LeafU8U32Block(&bits, 16)
	}
	bits.writeBit(false)

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body(),
	}
}

func parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	for i := 0; i < 4; i++ {
		bits.writeBit(false)
	}
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 4; i++ {
		bits.writeBit(true)
		writeParent0Class1LeafU8U32Block(&bits, 16)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F4F5F6F7F8F9F10F11F12Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F4F5F6F7F8F9F10F11F12Field4Body(),
	}
}

func parent0Class1Field2Field3F4F5F6F7F8F9F10F11F12Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	for i := 0; i < 3; i++ {
		bits.writeBit(false)
	}
	bits.writeBit(true) // field3 field4: 8 no-presence nested 0x80801889 records.
	writeParent0Class1LeafU8U64Block(&bits, 8)
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 4; i++ {
		bits.writeBit(true)
		writeParent0Class1LeafU8U32Block(&bits, 16)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F2F5F6F7F8F9F10F11F12Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F2F5F6F7F8F9F10F11F12Field4Body(),
	}
}

func parent0Class1Field2Field3F2F5F6F7F8F9F10F11F12Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	bits.writeBit(false) // field3 field1: nested profile-heavy branch absent.
	bits.writeBit(true)  // field3 field2: nested 0x808040d1, 32 no-presence u32-ish values.
	writeParent0Class1FlatU32Block(&bits, 32)
	for i := 0; i < 2; i++ {
		bits.writeBit(false)
	}
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 4; i++ {
		bits.writeBit(true)
		writeParent0Class1LeafU8U32Block(&bits, 16)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F1F5F6F7F8F9F10F11F12Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F1F5F6F7F8F9F10F11F12Field4Body(),
	}
}

func parent0Class1Field2Field3F1F5F6F7F8F9F10F11F12Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	bits.writeBit(true) // field3 field1: 5 no-presence nested 0x8080196c records.
	writeParent0Class1Field3Field1Block(&bits, 5)
	for i := 0; i < 3; i++ {
		bits.writeBit(false)
	}
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 4; i++ {
		bits.writeBit(true)
		writeParent0Class1LeafU8U32Block(&bits, 16)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4ChildRecord() childRecord {
	return childRecord{
		childType: parent0Class1ChildHeaderToken,
		childKey:  1,
		body:      parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4Body(),
	}
}

func parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4Body() []byte {
	var bits msbBitWriter

	writeParent0Class1KeyAndFlags(&bits)
	writeParent0Class1Field2(&bits)
	writeParent0Class1Field3Head(&bits)

	for i := 0; i < 2; i++ {
		bits.writeBit(false)
	}
	bits.writeBit(true) // field3 field3: 20 no-presence nested 0x8080183c records.
	writeParent0Class1Field3Field3Block(&bits, 20)
	bits.writeBit(false)
	for _, count := range []int{26, 16, 16, 16} {
		bits.writeBit(true)
		writeParent0Class1PresentS16Block(&bits, count)
	}
	for i := 0; i < 4; i++ {
		bits.writeBit(true)
		writeParent0Class1LeafU8U32Block(&bits, 16)
	}

	writeParent0Class1Field4(&bits)

	return bits.bytes()
}

func writeParent0Class1KeyAndFlags(bits *msbBitWriter) {
	// parent0/class1 field 0: u64 key at row+0x00.
	bits.writeBit(true)
	bits.writeUint(1, 64)

	// field 1: nested 0x808017fc at row+0x08; three biased u8 fields.
	bits.writeBit(true)
	bits.writeBit(true)
	bits.writeUint(0x81, 8)
	bits.writeBit(true)
	bits.writeUint(0x81, 8)
	bits.writeBit(true)
	bits.writeUint(0x81, 8)

}

func writeParent0Class1Field2(bits *msbBitWriter) {
	bits.writeBit(true)
	bits.writeUint(0x8001, 16)
	bits.writeUint(0x81, 8)
	bits.writeUint(0x81, 8)
	bits.writeUint(0x81, 8)
	for i := 0; i < 3; i++ {
		bits.writeUint(0x8001, 16)
	}
	for i := 0; i < 3; i++ {
		bits.writeUint(0x8001, 16)
	}
	for i := 0; i < 3; i++ {
		bits.writeUint(0x8001, 16)
	}
	bits.writeUint(0x8001, 16)
	bits.writeUint(1, 32)
	bits.writeUint(2, 2)
}

func writeParent0Class1Field3Head(bits *msbBitWriter) {
	bits.writeBit(true)
	bits.writeBit(true)
	bits.writeUint(0x80000001, 32)
}

func writeParent0Class1PresentS16Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(0x8001, 16)
	}
}

func writeParent0Class1FlatU32Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeUint(1, 32)
	}
}

func writePresentBiasedU32Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(0x80000001, 32)
	}
}

func writeNoPresenceBiasedS16Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeUint(0x8001, 16)
	}
}

func writePresentBiasedU8Bits2Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(2, 2)
	}
}

func writeNoPresenceU64Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeUint(1, 64)
	}
}

func writePresentU64Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(1, 64)
	}
}

func writePresentZeroU64Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(0, 64)
	}
}

func writeNoPresenceU32Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeUint(1, 32)
	}
}

func writeNoPresenceZeroU32Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeUint(0, 32)
	}
}

func writePresentU32PairBlock(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(1, 32)
		bits.writeBit(true)
		bits.writeUint(1, 32)
	}
}

func writeParent0Class1Field3Field1Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(0x81, 8)
		bits.writeBit(true)
		writeParent0Class1FlatU32Block(bits, 8)
	}
}

func writeParent0Class1Field3Field3Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(1, 64)
		bits.writeBit(true)
		bits.writeUint(0x8001, 16)
		bits.writeBit(true)
		bits.writeUint(0x81, 8)
		bits.writeBit(true)
		bits.writeUint(0x8001, 16)
		bits.writeBit(true)
		writeParent0Class1LeafU8S16Block(bits, 6)
	}
}

func writeParent0Class1LeafU8S16Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(0x81, 8)
		bits.writeBit(true)
		bits.writeUint(0x8001, 16)
	}
}

func writeParent0Class1LeafU8U64Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(0x81, 8)
		bits.writeBit(true)
		bits.writeUint(1, 64)
	}
}

func writeParent0Class1LeafU8U32Block(bits *msbBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.writeBit(true)
		bits.writeUint(0x81, 8)
		bits.writeBit(true)
		bits.writeUint(0x80000001, 32)
	}
}

func writeParent0Class1Field4(bits *msbBitWriter) {
	bits.writeBit(true)
	bits.writeBit(true)
	bits.writeBit(true)
	bits.writeUint(0x80000001, 32)
	bits.writeBit(true)
	bits.writeUint(0x8001, 16)
}

func type4Class2MinimalKeyChildRecord() childRecord {
	return childRecord{
		childType: 0x80801732,
		childKey:  1,
		body:      []byte{0x80, 0, 0, 0, 0, 0, 0, 0, 0x80},
	}
}

func type4Class2SchemaKeyChildRecord() childRecord {
	return childRecord{
		childType: type4Class2ChildHeaderToken,
		childKey:  1,
		body:      []byte{0x80, 0, 0, 0, 0, 0, 0, 0, 0x80},
	}
}

func type4Class2FullChildRecord() childRecord {
	return childRecord{
		childType: type4Class2ChildHeaderToken,
		childKey:  1,
		body:      type4Class2FullBody(),
	}
}

func type4Class0MinimalChildRecord() childRecord {
	return type4Class0Field8ChildRecord(type4Class0Field8Absent)
}

func type4Class0MinimalChildRecordForKey(key uint64) childRecord {
	return type4Class0Field8ChildRecordForKey(key, type4Class0Field8Absent)
}

func type4Class0MinimalChildRecordWithBodyKey(bodyKey uint64) childRecord {
	return type4Class0Field8ChildRecordWithBodyKey(type4ParentDescriptorKey, bodyKey, type4Class0Field8Absent)
}

func type4Class0Field8ChildRecord(field8 type4Class0Field8Mode) childRecord {
	return type4Class0Field8ChildRecordForKey(type4ParentDescriptorKey, field8)
}

func type4Class0Field8ChildRecordForKey(key uint64, field8 type4Class0Field8Mode) childRecord {
	return type4Class0ChildRecordForKey(key, type4Class0BodyOptions{field8: field8})
}

func type4Class0Field8ChildRecordWithBodyKey(childKey uint64, bodyKey uint64, field8 type4Class0Field8Mode) childRecord {
	return type4Class0ChildRecordWithKeys(childKey, bodyKey, type4Class0BodyOptions{field8: field8})
}

func type4Class0ScalarsChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{scalarOnes: true})
}

func type4Class0NumericNestedChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{numericNestedOnes: true})
}

func type4Class0NumericNestedField7ChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{numericNestedOnes: true, field7Ones: true})
}

func type4Class0Field1ChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field1Ones: true})
}

func type4Class0Field3ChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field3Ones: true})
}

func type4Class0Field3Stage20RequestChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field3Stage20Req: true})
}

func type4Class0Field3Stage20RequestSiblingChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field3Stage20ReqSibling: true})
}

func type4Class0Field3Stage20RequestSiblingValuesChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field3Stage20ReqSiblingValues: true})
}

func type4Class0Field3Stage20RequestSiblingValues01705BothChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})
}

func type4Class0Field3SiblingChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field3SiblingOnes: true})
}

func type4Class0Field5ChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field5Ones: true})
}

func type4Class0Field11ChildRecord() childRecord {
	return type4Class0ChildRecord(type4Class0BodyOptions{field11Ones: true})
}

func type4Class0ChildRecord(options type4Class0BodyOptions) childRecord {
	return type4Class0ChildRecordForKey(type4ParentDescriptorKey, options)
}

func type4Class0ChildRecordForKey(key uint64, options type4Class0BodyOptions) childRecord {
	return type4Class0ChildRecordWithKeys(key, key, options)
}

func type4Class0ChildRecordWithKeys(childKey uint64, bodyKey uint64, options type4Class0BodyOptions) childRecord {
	return childRecord{
		childType: type4Class0ChildHeaderToken,
		childKey:  childKey,
		body:      type4Class0BodyForKey(bodyKey, options),
	}
}

func type4Class0MinimalBody() []byte {
	return type4Class0Body(type4Class0BodyOptions{})
}

type type4Class0Field8Mode int

const (
	type4Class0Field8Absent type4Class0Field8Mode = iota
	type4Class0Field8Index24Value1
	type4Class0Field8AllValue1
)

type type4Class0BodyOptions struct {
	field8                                 type4Class0Field8Mode
	field1Ones                             bool
	field3Ones                             bool
	field3Stage20Req                       bool
	field3Stage20ReqSibling                bool
	field3Stage20ReqSiblingValues          bool
	field3Stage20ReqSiblingValues01705Both bool
	field3SiblingOnes                      bool
	field5Ones                             bool
	scalarOnes                             bool
	numericNestedOnes                      bool
	field7Ones                             bool
	field11Ones                            bool
}

func type4Class0Body(options type4Class0BodyOptions) []byte {
	return type4Class0BodyForKey(type4ParentDescriptorKey, options)
}

func type4Class0BodyForKey(key uint64, options type4Class0BodyOptions) []byte {
	var bits msbBitWriter

	// parent4/class0 root wraps nested 0x808018c7 without a presence bit.
	// Nested field 0 is the row key at row+0x00, used by task13 lookup.
	bits.writeBit(true)
	bits.writeUint(key, 64)

	// Optional fields 1-7 of 0x808018c7. Diagnostic modes enable individual
	// nested or scalar branches while leaving the rest absent.
	bits.writeBit(options.field1Ones)
	if options.field1Ones {
		bits.writeUint(1, 4)               // nested 0x80804621 field 0: 4-bit scalar.
		writeNoPresenceU64Block(&bits, 10) // nested field 1: 0x80804787 u64 slots.
	}
	bits.writeBit(options.scalarOnes)
	if options.scalarOnes {
		bits.writeUint(1, 64) // field 2: u64 value 1.
	}
	bits.writeBit(options.field3Ones || options.field3Stage20Req || options.field3Stage20ReqSibling || options.field3Stage20ReqSiblingValues || options.field3Stage20ReqSiblingValues01705Both || options.field3SiblingOnes)
	if options.field3Ones {
		writeClass0Field3BoundedBlock(&bits) // field 3: resolved 0x8080172c branch.
	} else if options.field3Stage20Req {
		writeClass0Field3Stage20RequestBlock(&bits) // field 3: shape observed in the stage20 0x02bd request.
	} else if options.field3Stage20ReqSibling {
		writeClass0Field3Stage20RequestSiblingBlock(&bits) // field 3: observed branch plus unresolved 0x808017f0 sibling.
	} else if options.field3Stage20ReqSiblingValues {
		writeClass0Field3Stage20RequestSiblingValuesBlock(&bits) // field 3: stage20+sibling with populated resolved branch.
	} else if options.field3Stage20ReqSiblingValues01705Both {
		writeClass0Field3Stage20RequestSiblingValues01705BothBlock(&bits) // field 3: additionally enables 0x80801705.field1.
	} else if options.field3SiblingOnes {
		writeClass0Field3SiblingBlock(&bits) // field 3: 0x808017d6 -> 0x808017f0 branch.
	}
	bits.writeBit(options.scalarOnes)
	if options.scalarOnes {
		bits.writeUint(2, 2) // field 4: value 1 with schema bias 1.
	}
	bits.writeBit(options.field5Ones)
	if options.field5Ones {
		writeClass0Field5Block(&bits) // field 5: nested 0x80804662.
	}
	bits.writeBit(options.numericNestedOnes)
	if options.numericNestedOnes {
		writePresentBiasedU32Block(&bits, 128) // field 6: nested 0x8080472b.
	}
	bits.writeBit(options.field7Ones)
	if options.field7Ones {
		writePresentBiasedU8Bits2Block(&bits, 1024) // field 7: nested 0x80804595.
	}

	// Field 8 is a no-presence nested 0x80801807. Its second no-presence
	// branch is a 256-field bitset schema. The diagnostic modes mark either the
	// stage20 progress index or every entry present with scalar value 1.
	for i := 0; i < 256; i++ {
		present := options.field8 == type4Class0Field8AllValue1 || (options.field8 == type4Class0Field8Index24Value1 && i == 0x24)
		bits.writeBit(present)
		if present {
			bits.writeUint(2, 2) // value 1 with schema bias 1.
		}
	}

	// Optional fields 9-13 of 0x808018c7.
	bits.writeBit(options.numericNestedOnes)
	if options.numericNestedOnes {
		writeNoPresenceBiasedS16Block(&bits, 27) // field 9: nested 0x80805af2.
	}
	bits.writeBit(options.numericNestedOnes)
	if options.numericNestedOnes {
		writeNoPresenceBiasedS16Block(&bits, 5) // field 10: nested 0x80804712.
	}
	bits.writeBit(options.field11Ones)
	if options.field11Ones {
		writePresentU32PairBlock(&bits, 256) // field 11: nested 0x80804625 -> 0x8080192e entries.
	}
	bits.writeBit(options.scalarOnes)
	if options.scalarOnes {
		bits.writeUint(0x80000001, 32) // field 12: value 1 with signed bias.
	}
	bits.writeBit(options.scalarOnes)
	if options.scalarOnes {
		bits.writeUint(1, 32) // field 13: u32 value 1.
	}

	return bits.bytes()
}

func writeClass0Field3BoundedBlock(bits *msbBitWriter) {
	bits.writeBit(true) // 0x80801716 field 0: nested 0x8080172c.
	bits.writeBit(true) // 0x8080172c field 0: nested 0x808047c9.
	writePresentU64Block(bits, 128)
	bits.writeBit(true) // 0x8080172c field 1: nested 0x808041c3.
	writeNoPresenceU32Block(bits, 4)
	bits.writeBit(false) // 0x80801716 field 1: unresolved branch absent.
}

func writeClass0Field3Stage20RequestBlock(bits *msbBitWriter) {
	bits.writeBit(true) // 0x80801716 field 0: nested 0x8080172c.
	bits.writeBit(true) // 0x8080172c field 0: nested 0x808047c9.
	writePresentZeroU64Block(bits, 128)
	bits.writeBit(true) // 0x8080172c field 1: nested 0x808041c3.
	writeNoPresenceZeroU32Block(bits, 4)
	bits.writeBit(true) // 0x80801716 field 1: nested 0x808017d6.
	bits.writeBit(true) // 0x808017d6 field 0: nested 0x80801705.
	bits.writeBit(true) // 0x80801705 field 0: nested 0x808018c5.
	// 0x808018c5 has two no-presence type-11 fields with zero bit width.
	bits.writeBit(false) // 0x80801705 field 1 absent.
	bits.writeBit(false) // 0x808017d6 field 1 absent.
}

func writeClass0Field3Stage20RequestSiblingBlock(bits *msbBitWriter) {
	bits.writeBit(true) // 0x80801716 field 0: nested 0x8080172c.
	bits.writeBit(true) // 0x8080172c field 0: nested 0x808047c9.
	writePresentZeroU64Block(bits, 128)
	bits.writeBit(true) // 0x8080172c field 1: nested 0x808041c3.
	writeNoPresenceZeroU32Block(bits, 4)
	bits.writeBit(true) // 0x80801716 field 1: nested 0x808017d6.
	bits.writeBit(true) // 0x808017d6 field 0: nested 0x80801705.
	bits.writeBit(true) // 0x80801705 field 0: nested 0x808018c5.
	// 0x808018c5 has two no-presence type-11 fields with zero bit width.
	bits.writeBit(false) // 0x80801705 field 1 absent.
	bits.writeBit(true)  // 0x808017d6 field 1: nested 0x808017f0.
	writeClass0Field3Field017f0Ones(bits)
}

func writeClass0Field3Stage20RequestSiblingValuesBlock(bits *msbBitWriter) {
	bits.writeBit(true) // 0x80801716 field 0: nested 0x8080172c.
	bits.writeBit(true) // 0x8080172c field 0: nested 0x808047c9.
	writePresentU64Block(bits, 128)
	bits.writeBit(true) // 0x8080172c field 1: nested 0x808041c3.
	writeNoPresenceU32Block(bits, 4)
	bits.writeBit(true) // 0x80801716 field 1: nested 0x808017d6.
	bits.writeBit(true) // 0x808017d6 field 0: nested 0x80801705.
	bits.writeBit(true) // 0x80801705 field 0: nested 0x808018c5.
	// 0x808018c5 has two no-presence type-11 fields with zero bit width.
	bits.writeBit(false) // 0x80801705 field 1 absent.
	bits.writeBit(true)  // 0x808017d6 field 1: nested 0x808017f0.
	writeClass0Field3Field017f0Ones(bits)
}

func writeClass0Field3Stage20RequestSiblingValues01705BothBlock(bits *msbBitWriter) {
	bits.writeBit(true) // 0x80801716 field 0: nested 0x8080172c.
	bits.writeBit(true) // 0x8080172c field 0: nested 0x808047c9.
	writePresentU64Block(bits, 128)
	bits.writeBit(true) // 0x8080172c field 1: nested 0x808041c3.
	writeNoPresenceU32Block(bits, 4)
	bits.writeBit(true) // 0x80801716 field 1: nested 0x808017d6.
	bits.writeBit(true) // 0x808017d6 field 0: nested 0x80801705.
	bits.writeBit(true) // 0x80801705 field 0: nested 0x808018c5.
	// 0x808018c5 has two no-presence type-11 fields with zero bit width.
	bits.writeBit(true) // 0x80801705 field 1: nested 0x808018c5.
	// 0x808018c5 has two no-presence type-11 fields with zero bit width.
	bits.writeBit(true) // 0x808017d6 field 1: nested 0x808017f0.
	writeClass0Field3Field017f0Ones(bits)
}

func writeClass0Field3SiblingBlock(bits *msbBitWriter) {
	bits.writeBit(false) // 0x80801716 field 0: already tested resolved branch absent.
	bits.writeBit(true)  // 0x80801716 field 1: nested 0x808017d6.
	bits.writeBit(false) // 0x808017d6 field 0: unresolved 0x80801705/0x808018c5 branch absent.
	bits.writeBit(true)  // 0x808017d6 field 1: nested 0x808017f0.

	writeClass0Field3Field017f0Ones(bits)
}

func writeClass0Field3Field017f0Ones(bits *msbBitWriter) {
	// 0x808017f0 is a 12-byte presence-gated scalar/opaque block. Leave the
	// unknown type-2 fields absent and set only the decoded biased u8-ish fields.
	bits.writeBit(false) // field 0: type 2/opaque absent.
	for _, width := range []int{4, 3, 4, 2, 2, 3} {
		bits.writeBit(true)
		bits.writeUint(2, width)
	}
	for i := 0; i < 5; i++ {
		bits.writeBit(false) // fields 7-11: type 2/opaque absent.
	}
}

func writeClass0Field5Block(bits *msbBitWriter) {
	bits.writeBit(true)            // 0x80804662 field 0: biased u32.
	bits.writeUint(0x80000001, 32) // value 1 with signed bias.
	bits.writeBit(true)            // 0x80804662 field 1: nested 0x80804591.
	for i := 0; i < 128; i++ {
		bits.writeBit(true)
		bits.writeUint(0x8001, 16)
		bits.writeBit(true)
		bits.writeUint(1, 64)
		bits.writeBit(true)
		bits.writeUint(0x80000001, 32)
		bits.writeBit(true)
		bits.writeUint(0x80000001, 32)
	}
}

func type4Class2FullBody() []byte {
	var bits msbBitWriter

	// type4/class2 field 0: u64 key at row+0x00.
	bits.writeBit(true)
	bits.writeUint(1, 64)

	// field 1: nested 0x80801920 at row+0x08.
	bits.writeBit(true)
	bits.writeUint(1, 64) // nested field 0: u64
	bits.writeUint(2, 2)  // nested field 1: stored halfword 1, bias 1, width 2

	// field 2: nested 0x80801711 at row+0x18.
	bits.writeBit(true)
	bits.writeBit(true)
	bits.writeUint(0x80000001, 32)
	bits.writeBit(true)
	bits.writeUint(0x80000001, 32)
	bits.writeBit(true)
	bits.writeUint(0x8001, 16)

	// field 3: biased 16-bit scalar at row+0x24.
	bits.writeBit(true)
	bits.writeUint(0x8001, 16)

	// field 4: nested 0x80801846 at row+0x28. Most nested fields are still
	// unknown, so only the scalar-like fields are populated for this trial.
	bits.writeBit(true)
	bits.writeBit(false)
	bits.writeBit(false)
	bits.writeBit(true)
	bits.writeUint(0x8001, 16)
	bits.writeBit(false)
	bits.writeBit(false)
	bits.writeBit(true)
	bits.writeUint(1, 8)

	return bits.bytes()
}

type msbBitWriter struct {
	data []byte
	nbit int
}

func (w *msbBitWriter) writeBit(value bool) {
	if w.nbit%8 == 0 {
		w.data = append(w.data, 0)
	}
	if value {
		w.data[len(w.data)-1] |= 1 << (7 - uint(w.nbit%8))
	}
	w.nbit++
}

func (w *msbBitWriter) writeUint(value uint64, width int) {
	if width < 0 || width > 64 {
		panic("bap: invalid bit width")
	}
	for i := width - 1; i >= 0; i-- {
		w.writeBit(value&(uint64(1)<<uint(i)) != 0)
	}
}

func (w *msbBitWriter) bytes() []byte {
	return append([]byte(nil), w.data...)
}

func type4Class2NoPresenceKeyChildRecord() childRecord {
	body := make([]byte, 8)
	binary.BigEndian.PutUint64(body, 1)
	return childRecord{
		childType: 0x80801732,
		childKey:  1,
		body:      body,
	}
}

func mode4ActivityPayload() []byte {
	payload := make([]byte, 0x74)
	binary.BigEndian.PutUint16(payload[0x18:0x1a], 0x24)
	binary.BigEndian.PutUint16(payload[0x6a:0x6c], 4)
	return payload
}

func mode16ActivityPayload() []byte {
	payload := make([]byte, 0x80)
	copy(payload[0:0x10], []byte("d1-local-12d-key"))
	binary.BigEndian.PutUint64(payload[0x10:0x18], 1)
	binary.BigEndian.PutUint16(payload[0x18:0x1a], 0x24)
	copy(payload[0x1a:0x3e], []byte("d1-local-selected-activity-key-0001"))
	binary.BigEndian.PutUint64(payload[0x50:0x58], 1)
	binary.BigEndian.PutUint64(payload[0x58:0x60], 1)
	binary.BigEndian.PutUint16(payload[0x68:0x6a], 0)
	binary.BigEndian.PutUint16(payload[0x6a:0x6c], 0x10)
	binary.BigEndian.PutUint16(payload[0x6c:0x6e], 1)
	binary.BigEndian.PutUint16(payload[0x6e:0x70], 0)
	binary.BigEndian.PutUint32(payload[0x78:0x7c], 1)
	binary.BigEndian.PutUint32(payload[0x7c:0x80], 1)
	return payload
}

func stage20TupleActivityPayload() []byte {
	payload := mode16ActivityPayload()
	key := []byte{
		0x70, 0x1c, 0xfa, 0x3e, 0x7f, 0x9b, 0x89, 0xaf,
		0xec, 0xba, 0xba, 0xe3, 0x40, 0xfb, 0x9d, 0x24,
		0x76, 0xfa, 0xdc, 0x9a, 0x6e, 0xf5, 0x05, 0x1c,
		0xf1, 0xc2, 0xf4, 0xc2, 0xbc, 0xc0, 0xc4, 0x46,
		0x00, 0x00, 0x00, 0x24,
	}
	copy(payload[0x1a:0x3e], key)
	return payload
}

func raw1DTrampolinePayload(accountIndex, privateSlot, currentSlot byte) []byte {
	payload := make([]byte, 9)
	payload[0] = accountIndex
	payload[1] = privateSlot
	payload[2] = currentSlot
	return payload
}

func raw1ETrampolinePayload(accountIndex, privateSlot, currentSlot byte) []byte {
	payload := mode4ActivityPayload()
	payload[0] = accountIndex
	payload[1] = privateSlot
	payload[2] = currentSlot
	copy(payload[0x10:0x18], []byte("d1local0"))
	return payload
}
