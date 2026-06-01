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
	capture                           *captureReplay
	conn                              *capturedBAPConnection
	serverIndex                       int
	eventIndex                        int
	pendingForcedResponses            []forcedCapturedExchange
	contextRewrites                   map[capturedResponseKey]uint32
	activityEndpointTokens            map[capturedResponseKey][]byte
	twoAResponseTokens                map[capturedResponseKey][]byte
	lastTwoBStatusBySubtype           map[byte]capturedBAPFrame
	indexedHeads                      map[capturedReplayRequestKey]int
	last02BEStatus                    *capturedBAPFrame
	lastSelectedAccountFrame          *capturedBAPFrame
	nextSelectedAccountContext        uint32
	selectedAccountTerminalSeen       bool
	selectedAccountTerminalResponse   bool
	selectedAccountPromoted25         bool
	selectedAccountPromoted30         bool
	selectedAccountPromoted2F         bool
	selectedAccountPromoted23After30  bool
	selectedAccountAllow25To23        bool
	selectedAccountAllowPost2FPoll    bool
	selectedAccountProbeMode          string
	pendingSelectedAccountTerminal    []capturedBAPFrame
	activityEndpointEnd               int
	pastPromotionSent                 map[capturedReplayFrameKey]bool
	launchPromotionStoppedAtEndpoint  bool
	syntheticNoPeerEndpointBypass     bool
	pendingEndpointLaunchTail         []capturedBAPFrame
	preserveZeroActivityEndpointToken bool
	preferNoPeerApplicationChallenge  bool
	bypassLaunchSubtypeForEndpoint    bool
	suppressActivityStatePromotion    bool
	suppressStatusReportPromotion     bool
	suppressLaunchSubtypePromotion    bool
	suppressLaunchSkippedPromotion    bool
	selectedAccountTerminalMode       string
}

type forcedCapturedExchange struct {
	clientFrame  capturedBAPFrame
	clientFrames []capturedBAPFrame
	serverFrames []capturedBAPFrame
	endIndex     int
}

type capturedReplayRequestKey struct {
	id         uint16
	token      uint16
	payloadLen int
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
	PreserveZeroActivityEndpointToken bool
	PreferNoPeerApplicationChallenge  bool
	BypassLaunchSubtypeForEndpoint    bool
	SuppressActivityStatePromotion    bool
	SuppressStatusReportPromotion     bool
	SuppressLaunchSubtypePromotion    bool
	SuppressLaunchSkippedPromotion    bool
	SelectedAccountAllow25To23        bool
	SelectedAccountAllowPost2FPoll    bool
	SelectedAccountProbeMode          string
	SelectedAccountTerminalMode       string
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
	"character-select-20260527": "captures/ps3/traffic/20260527-002932/decrypted-retail-preface-timed/decrypted_bap.jsonl",
	"titan-light8":              "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl",
	"titan-light8-20260529":     "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl",
	"titan-light8-raw-20260529": "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl",
	"tower-load-20260528":       "captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl",
	"tower-launch-20260529":     "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap_titan_light8_tower_merge.jsonl",
	"tower-launch-raw-20260529": "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl",
}

const (
	selectedAccountTerminalModeCapture                  = "capture"
	selectedAccountTerminalModeDrop0B                   = "drop-0b"
	selectedAccountTerminalModeFirst                    = "first"
	selectedAccountTerminalModeDefer                    = "defer"
	selectedAccountTerminalModeMinimal                  = "minimal"
	selectedAccountTerminalModeStatus                   = "terminal-status"
	selectedAccountTerminalModeContinuity               = "continuity"
	selectedAccountTerminalModeContinuityPost15Status   = "continuity-post15-status"
	selectedAccountTerminalModeContinuityPost1525Status = "continuity-post15-25-status"
	selectedAccountTerminalModeContinuityPollPost15     = "continuity-poll-post15-status"
	selectedAccountTerminalModeContinuityPost15State    = "continuity-post15-state"
	selectedAccountTerminalModeMinimalPost15State       = "minimal-post15-state"
	selectedAccountTerminalModeMinimalPollPost15State   = "minimal-poll-post15-state"

	selectedAccountProbeModeMinimal = "minimal"
	selectedAccountProbeModeDefer   = "defer"
)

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
		selectedAccountTerminalModeContinuity,
		selectedAccountTerminalModeContinuityPost15Status,
		selectedAccountTerminalModeContinuityPost1525Status,
		selectedAccountTerminalModeContinuityPollPost15,
		selectedAccountTerminalModeContinuityPost15State,
		selectedAccountTerminalModeMinimalPost15State,
		selectedAccountTerminalModeMinimalPollPost15State,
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
		capture:                           r,
		preserveZeroActivityEndpointToken: options.PreserveZeroActivityEndpointToken,
		preferNoPeerApplicationChallenge:  options.PreferNoPeerApplicationChallenge,
		bypassLaunchSubtypeForEndpoint:    options.BypassLaunchSubtypeForEndpoint,
		suppressActivityStatePromotion:    options.SuppressActivityStatePromotion,
		suppressStatusReportPromotion:     options.SuppressStatusReportPromotion,
		suppressLaunchSubtypePromotion:    options.SuppressLaunchSubtypePromotion,
		suppressLaunchSkippedPromotion:    options.SuppressLaunchSkippedPromotion,
		selectedAccountAllow25To23:        options.SelectedAccountAllow25To23,
		selectedAccountAllowPost2FPoll:    options.SelectedAccountAllowPost2FPoll,
		selectedAccountProbeMode:          probeMode,
		selectedAccountTerminalMode:       terminalMode,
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
	if s.conn == nil {
		s.selectConnection(clientID)
	}
	if s.conn == nil {
		return nil, false
	}
	s.noteSelectedAccountTerminalSeen(clientID, payload)
	if frames, ok := s.syntheticNoPeerPreLaunchActivityEndpointFrames(clientID, context, payload); ok {
		s.rememberReusableResponsesFromFrames(frames)
		return frames, true
	}
	if frames, ok := s.takePendingForcedResponseFrames(clientID, context, payload); ok {
		s.rememberReusableResponsesFromFrames(frames)
		return frames, true
	}
	if clientID == 0x08 && selectedAccountTerminalModeUsesEarlyTerminalFallback(s.selectedAccountTerminalMode) {
		if frames, ok := s.terminalSelectedAccountPrototypeFrames(payload); ok {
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
		if frames, ok := s.syntheticSelectedAccountShort15StatusFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.syntheticSelectedAccountPostTerminalStatusFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if frames, ok := s.deferSelectedAccountNoPeerPollFrames(payload); ok {
			s.rememberReusableResponsesFromFrames(frames)
			return frames, true
		}
		if capturedSelectedAccountRequestKind(payload) == 0x0f && s.selectedAccountPollCanDrainCapturedContinuation() {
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
			if frames, ok := s.futureSelectedAccount25Frames(context, payload); ok {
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
				if frames, ok := s.syntheticSelectedAccountRepeated2FStatusFrames(payload); ok {
					s.rememberReusableResponsesFromFrames(frames)
					return frames, true
				}
			}
			if !s.selectedAccountFallbackAllowed(payload) {
				return nil, true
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
	case selectedAccountTerminalModeMinimal, selectedAccountTerminalModeMinimalPost15State, selectedAccountTerminalModeMinimalPollPost15State, selectedAccountTerminalModeStatus, selectedAccountTerminalModeContinuityPost15Status, selectedAccountTerminalModeContinuityPost1525Status, selectedAccountTerminalModeContinuityPollPost15:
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

func (s *captureReplaySession) syntheticSelectedAccountPost2FPollStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if capturedSelectedAccountRequestKind(payload) != 0x0f || !s.selectedAccountPollCanDrainCapturedContinuation() {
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
	if s.futureSelectedAccountExactPayloadMatch(payload) {
		return nil, false
	}
	frame, ok := minimalSelectedAccountStatusFrame(payload)
	if !ok {
		return nil, false
	}
	return s.renumberSelectedAccountFrames([]capturedBAPFrame{frame}), true
}

func (s *captureReplaySession) syntheticSelectedAccountPostTerminalStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if !s.selectedAccountTerminalSeen {
		return nil, false
	}
	switch capturedSelectedAccountRequestKind(payload) {
	case 0x0f:
	case 0x15:
		if selectedAccountTerminalModeUsesPost15State(s.selectedAccountTerminalMode) && s.selectedAccountPromoted23After30 {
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
		if !s.selectedAccountPromoted23After30 {
			return nil, false
		}
		if s.selectedAccountTerminalMode == selectedAccountTerminalModeContinuityPost1525Status {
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

func (s *captureReplaySession) selectedAccountFallbackFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil {
		return nil, false
	}
	requestKind := capturedSelectedAccountRequestKind(payload)
	maxFrames := 0
	if requestKind == 0x0e {
		maxFrames = 16
	}
	var frames []capturedBAPFrame
	lastClientKind := byte(0)
	var lastClientPayload []byte
	for i := s.eventIndex; i < len(s.conn.events); {
		frame := s.conn.events[i]
		if frame.direction == "client_to_server" && frame.id == 0x08 {
			lastClientKind = capturedSelectedAccountRequestKind(frame.payload)
			lastClientPayload = frame.payload
			i++
			continue
		}
		if frame.direction != "server_to_client" || !frame.isEncrypted() || frame.id != 0x09 {
			i++
			continue
		}
		if lastClientKind == 0x0e && requestKind != 0x0e {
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
		if !s.selectedAccountFallbackBurstMatchesRequest(requestKind, lastClientKind) {
			if s.selectedAccountFallbackScanStops(requestKind, lastClientKind) {
				return nil, false
			}
			continue
		}
		s.eventIndex = i
		frames = append(frames, s.conn.events[start:i]...)
		if lastClientKind == 0x30 {
			s.selectedAccountPromoted30 = true
		}
		if lastClientKind == 0x2f {
			s.selectedAccountPromoted2F = true
		}
		if requestKind == 0x25 {
			s.selectedAccountPromoted25 = true
		}
		if requestKind == 0x25 && lastClientKind == 0x23 && s.selectedAccountPromoted30 {
			s.selectedAccountPromoted23After30 = true
		}
		if maxFrames == 0 || len(frames) >= maxFrames {
			break
		}
	}
	if len(frames) == 0 {
		return nil, false
	}
	if maxFrames > 0 && len(frames) > maxFrames {
		frames = frames[:maxFrames]
	}
	return s.rewriteCapturedServerFramesForClient(frames, 0x08, lastClientPayload, payload), true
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
	if requestKind == 0x0f && s.selectedAccountPromoted2F && capturedKind != 0 {
		return true
	}
	return false
}

func (s *captureReplaySession) selectedAccountFallbackBurstMatchesRequest(requestKind, capturedKind byte) bool {
	if requestKind == 0 {
		return false
	}
	if requestKind == capturedKind {
		return true
	}
	if s.selectedAccountAllow25To23 && requestKind == 0x25 && capturedKind == 0x23 && (s.selectedAccountPromoted30 || s.selectedAccountPromoted2F) {
		return true
	}
	if s.selectedAccountAllowPost2FPoll && requestKind == 0x0f && s.selectedAccountPromoted2F && selectedAccountPost2FPollContinuationKind(capturedKind) {
		return true
	}
	return false
}

func selectedAccountPost2FPollContinuationKind(kind byte) bool {
	switch kind {
	case 0x15, 0x2d:
		return true
	default:
		return false
	}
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
	case 0x0c, 0x0d, 0x15, 0x25, 0x2f, 0x30:
		return true
	default:
		return false
	}
}

func (s *captureReplaySession) selectedAccountFallbackAllowed(payload []byte) bool {
	if capturedSelectedAccountRequestKind(payload) == 0x0f && s.selectedAccountPollCanDrainCapturedContinuation() {
		return true
	}
	return capturedSelectedAccountFallbackAllowed(payload)
}

func (s *captureReplaySession) selectedAccountPollCanDrainCapturedContinuation() bool {
	return s.selectedAccountPromoted2F || s.selectedAccountPromoted25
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
	frame := *s.last02BEStatus
	frame.context = context
	frame.payload = append([]byte(nil), frame.payload...)
	frame.resource = nil
	frames := []capturedBAPFrame{frame}
	if tail := s.takeDeferredEndpointLaunchTailFrames(0x0a, payload); len(tail) > 0 {
		frames = append(append([]capturedBAPFrame(nil), tail...), frames...)
	}
	s.markPromotedServerFrames(frames)
	return frames, true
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
	return s.generated02BEPollBeforeCapturedSkippedAck(payload) ||
		s.generated02BEPollBeforeCapturedIdentityLookup(payload)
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
	matchIndex, ok := s.indexedTimelineMatchIndex(clientID, context, payload)
	if !ok {
		matchIndex = s.linearTimelineMatchIndex(clientID, context, payload)
	}
	if matchIndex < 0 && clientID == 0xab {
		matchIndex = s.statusReportMatchIndex(context, payload)
	}
	if matchIndex < 0 && clientID == 0x08 {
		matchIndex = s.currentTerminalSelectedAccountMatchIndex(payload)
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
		return s.framesForReorderedTimelineCluster(skippedClientFrames, matchedFrame, serverFrames, clientID, payload), true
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
	if selectedAccountTerminal {
		serverFrames = s.prependPendingSelectedAccountTerminalFrames(serverFrames)
	}
	if selectedAccountTerminal {
		s.dropPendingSelectedAccountExchanges()
	}
	if clientID == 0x08 && selectedAccountKind == 0x30 && len(serverFrames) > 0 {
		s.selectedAccountPromoted30 = true
	}
	if clientID == 0x08 && selectedAccountKind == 0x25 && len(serverFrames) > 0 {
		s.selectedAccountPromoted25 = true
	}
	if clientID == 0x08 && selectedAccountKind == 0x2f && len(serverFrames) > 0 {
		s.selectedAccountPromoted2F = true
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
	if selectedAccountTerminal && len(rewritten) > 0 {
		s.selectedAccountTerminalResponse = true
		s.dropPendingSelectedAccountExchanges()
	}
	s.markPromotedServerFrames(serverFrames)
	return rewritten, true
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
		if capturedClientSearchStopsAt(clientID, payload, frame) {
			break
		}
		if !capturedClientFrameMatches(frame, clientID, context, payload) {
			continue
		}
		return i
	}
	return -1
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
		if rewritten[i].context > liveContext {
			continue
		}
		delta := uint32(10)
		for _, frame := range frames {
			if frame.id == 0x1c && frame.context > matchedFrame.context {
				delta = frame.context - matchedFrame.context
				break
			}
		}
		context := liveContext + delta
		if context <= liveContext {
			context = liveContext + 1
		}
		rewritten[i].context = context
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
		if capturedClientSearchStopsAt(clientID, payload, frame) {
			return false
		}
	}
	return true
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
		mode == selectedAccountTerminalModeMinimalPollPost15State
}

func selectedAccountTerminalModeUsesPreTerminalPollStatus(mode string) bool {
	return mode == selectedAccountTerminalModeContinuityPollPost15 ||
		mode == selectedAccountTerminalModeMinimalPollPost15State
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
		if capturedClientSearchStopsAt(clientID, payload, frame) {
			return false
		}
		if capturedClientFrameMatches(frame, clientID, context, payload) {
			return true
		}
	}
	return false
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

func (s *captureReplaySession) deferNoPeerEndpointLaunchTailFrames(clientID uint16, payload []byte, frames []capturedBAPFrame) []capturedBAPFrame {
	if !s.suppressLaunchSkippedPromotion || !s.endpointBypassesLaunchSubtype(clientID, payload) || len(frames) == 0 {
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
	out := make([]capturedBAPFrame, 0, len(frames))
	for _, frame := range frames {
		if rewritten, ok := s.rewriteCapturedServerFrame(frame); ok {
			rewritten = annotateSelectedAccountReplayFrame(rewritten, clientID, capturedPayload, livePayload)
			out = append(out, rewritten)
		}
	}
	if clientID == 0x08 {
		out = s.renumberSelectedAccountFrames(out)
	}
	return out
}

func (s *captureReplaySession) filterSelectedAccountTerminalMismatchFrames(frames []capturedBAPFrame, clientID uint16, capturedPayload, livePayload []byte) []capturedBAPFrame {
	if !capturedSelectedAccountTerminalMismatch(capturedPayload, livePayload) || clientID != 0x08 {
		return frames
	}
	switch s.selectedAccountTerminalMode {
	case selectedAccountTerminalModeDefer:
		return nil
	case selectedAccountTerminalModeMinimal, selectedAccountTerminalModeMinimalPost15State, selectedAccountTerminalModeMinimalPollPost15State:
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
	frame.selectedAccountCapturedRequest = append([]byte(nil), capturedPayload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), livePayload...)
	return frame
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
				return !capturedZeroAPayloadsMatch(frame.payload, payload)
			}
			switch frame.id {
			case 0x0c, 0xfa:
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
	if capturedSelectedAccountRequestKind(capturedPayload) == 0x0e || capturedSelectedAccountRequestKind(livePayload) == 0x0e {
		if len(capturedPayload) != len(livePayload) {
			return false
		}
		return bytes.Equal(capturedPayload[8:], livePayload[8:])
	}
	return bytes.Equal(capturedPayload[8:16], livePayload[8:16])
}

func capturedSelectedAccountPayloadsExactlyMatch(capturedPayload, livePayload []byte) bool {
	if len(capturedPayload) < 8 || len(livePayload) < 8 || len(capturedPayload) != len(livePayload) {
		return false
	}
	return bytes.Equal(capturedPayload[8:], livePayload[8:])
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

func capturedReplayRequestKeyForFrame(frame capturedBAPFrame) capturedReplayRequestKey {
	return capturedReplayRequestKeyFor(frame.id, frame.payload)
}

func capturedReplayRequestKeyFor(clientID uint16, payload []byte) capturedReplayRequestKey {
	key := capturedReplayRequestKey{id: clientID, payloadLen: -1}
	if clientID == 0x08 {
		key.payloadLen = len(payload)
		key.token = capturedSelectedAccountRequestSelector(payload)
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

func capturedSelectedAccountRequestSelector(payload []byte) uint16 {
	if len(payload) < 14 {
		return 0
	}
	return binary.BigEndian.Uint16(payload[12:14])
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
			return
		}
	}
	if len(s.capture.connections) > 0 {
		s.conn = &s.capture.connections[0]
		s.serverIndex = s.conn.firstEncryptedServerIndex()
		s.eventIndex = 0
	}
}

func (s *captureReplaySession) selectConnectionForServerPort(port string) bool {
	return s.selectConnectionForServerPortOccurrence(port, 0)
}

func (s *captureReplaySession) selectConnectionForServerPortOccurrence(port string, occurrence int) bool {
	port = strings.TrimSpace(port)
	if port == "" {
		return false
	}
	selected := -1
	seen := 0
	for i := range s.capture.connections {
		conn := &s.capture.connections[i]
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
		return false
	}
	s.selectConnectionByIndex(selected)
	return true
}

func (s *captureReplaySession) selectConnectionByIndex(index int) bool {
	if index < 0 || index >= len(s.capture.connections) {
		return false
	}
	s.conn = &s.capture.connections[index]
	s.serverIndex = s.conn.firstEncryptedServerIndex()
	s.eventIndex = 0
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
	frames, ok := state.replay.framesForClient(clientID, context, payload)
	if !ok {
		slog.Info("bap capture replay encrypted miss",
			"remote", remote,
			"id", clientID,
			"name", bapMessageName(clientID),
			"context", context,
		)
		return false
	}
	if len(frames) == 0 {
		slog.Info("bap capture replay encrypted deferred",
			"remote", remote,
			"id", clientID,
			"name", bapMessageName(clientID),
			"context", context,
		)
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
	var previousFrame *capturedBAPFrame
	for _, frame := range frames {
		if paceActivityEndpoint && previousFrame != nil {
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
		payload, rewrittenSelectedAccount := rewriteCaptureReplaySelectedAccountPayload(frame.id, payload, frame.selectedAccountCapturedRequest, frame.selectedAccountLiveRequest)
		payload, rewrittenActivityEndpoint := s.rewriteCaptureReplayActivityEndpoint(frame.id, payload)
		payload, rewrittenPeerUDPEndpoint := s.rewriteCaptureReplayPeerUDPEndpoint(frame.id, payload)
		reply, err := encryptedBAPMessage(&state.crypto, frame.id, frame.context, payload)
		if err != nil {
			slog.Warn("bap capture replay encrypted build failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
		if _, err := conn.Write(reply); err != nil {
			slog.Warn("bap capture replay encrypted write failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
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
			"activity_endpoint_rewritten", rewrittenActivityEndpoint,
			"peer_udp_endpoint_rewritten", rewrittenPeerUDPEndpoint,
			"bytes", len(reply),
			"hex", hex.EncodeToString(reply),
		}
		logArgs = append(logArgs, selectedAccountResponseLogAttrs(frame.id, payload)...)
		logArgs = append(logArgs, selectedAccountReplayRequestLogAttrs(frame)...)
		slog.Info("bap capture replay encrypted sent", logArgs...)
		frameCopy := frame
		previousFrame = &frameCopy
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

func rewriteCaptureReplaySelectedAccountPayload(id uint16, payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	if id != 0x09 || len(payload) == 0 || len(capturedRequest) == 0 || len(capturedRequest) != len(liveRequest) {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	if len(capturedRequest) >= 8 && !bytes.Equal(capturedRequest[:8], liveRequest[:8]) && !capturedAllZeroBytes(capturedRequest[:8]) {
		rewritten = replaceAllEqualLength(out, capturedRequest[:8], liveRequest[:8]) || rewritten
	}
	for _, span := range selectedAccountRequestRewriteSpans(capturedRequest, liveRequest) {
		if span.semantic && !selectedAccountResponseAllowsSemanticRequestRewrite(payload) {
			continue
		}
		oldValue := capturedRequest[span.start:span.end]
		newValue := liveRequest[span.start:span.end]
		if len(oldValue) < 4 || bytes.Equal(oldValue, newValue) || capturedAllZeroBytes(oldValue) {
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
	if !rewritten {
		return payload, false
	}
	return out, true
}

func selectedAccountRequestRewriteSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	spans := selectedAccountRequestDiffSpans(capturedRequest, liveRequest)
	spans = append(spans, selectedAccountSemanticDiffSpans(capturedRequest, liveRequest)...)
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

type selectedAccountDiffSpan struct {
	start    int
	end      int
	semantic bool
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

func selectedAccountSemanticDiffSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	if len(capturedRequest) != len(liveRequest) || len(capturedRequest) < 21 {
		return nil
	}
	if !bytes.Equal(capturedRequest[:17], liveRequest[:17]) {
		return nil
	}
	kind := binary.BigEndian.Uint32(capturedRequest[9:13])
	bodyLen := int(binary.BigEndian.Uint32(capturedRequest[13:17]))
	if bodyLen < 4 || len(capturedRequest) < 17+bodyLen {
		return nil
	}
	switch kind {
	case 0x30:
	default:
		return nil
	}
	if bytes.Equal(capturedRequest[17:21], liveRequest[17:21]) {
		return nil
	}
	return []selectedAccountDiffSpan{{start: 17, end: 21, semantic: true}}
}

func selectedAccountResponseAllowsSemanticRequestRewrite(payload []byte) bool {
	kind, ok := capturedSelectedAccountResponseKind(payload)
	if !ok {
		return false
	}
	switch kind {
	case 0x12:
		return true
	default:
		return false
	}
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
	if id != 0x2b || strings.TrimSpace(s.ReplayPeerUDPEndpoint) == "" {
		return payload, false
	}
	spans := capturedDemonwarePeerRecordSpans(payload)
	if len(spans) == 0 {
		return payload, false
	}

	var sockAddr []byte
	switch captureReplayPeerUDPEndpointMode(s.ReplayPeerUDPEndpoint) {
	case "empty":
		return rewriteCapturedTwoBPeerRecordToNoPeers(payload)
	case "zero":
		sockAddr = make([]byte, demonwareSockAddrWireLen)
	case "drop":
		return payload, false
	default:
		var ok bool
		sockAddr, ok = demonwareSockAddrForEndpoint(s.ReplayPeerUDPEndpoint)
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
