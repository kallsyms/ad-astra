package bap

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type captureReplay struct {
	connections []capturedBAPConnection
}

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
	direction   string
	frameKind   int
	id          uint16
	context     uint32
	payload     []byte
	resource    *ResourceList
	hasTiming   bool
	frameTS     float64
	frameOrder  int
	frameOffset int
}

type resourceReplayFrame struct {
	ConnectionIndex int
	Context         uint32
	FrameOrder      int
	FrameOffset     int
	List            ResourceList
}

type captureReplaySession struct {
	capture                *captureReplay
	conn                   *capturedBAPConnection
	serverIndex            int
	eventIndex             int
	pendingForcedResponses []forcedCapturedExchange
	contextRewrites        map[capturedResponseKey]uint32
	indexedHeads           map[capturedReplayRequestKey]int
	last02BEStatus         *capturedBAPFrame
}

type forcedCapturedExchange struct {
	clientFrame  capturedBAPFrame
	clientFrames []capturedBAPFrame
	serverFrames []capturedBAPFrame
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

var captureReplayAliases = map[string]string{
	"character-select-20260527": "captures/ps3/traffic/20260527-002932/decrypted-retail-preface-timed/decrypted_bap.jsonl",
	"titan-light8":              "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl",
	"titan-light8-20260529":     "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl",
	"titan-light8-raw-20260529": "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl",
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

	type record struct {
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

	var replay captureReplay
	var current *capturedBAPConnection
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var rec record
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
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "0x")
	if text == "" {
		return nil, nil
	}
	return hex.DecodeString(text)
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
		if a.hasTiming != b.hasTiming {
			return a.hasTiming
		}
		if a.frameTS != b.frameTS {
			return a.frameTS < b.frameTS
		}
		if a.frameOrder != b.frameOrder {
			return a.frameOrder < b.frameOrder
		}
		if a.direction != b.direction {
			return a.direction == "client_to_server"
		}
		return a.frameOffset < b.frameOffset
	})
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
	return &captureReplaySession{capture: r}
}

func (s *captureReplaySession) clearResponse(clientID uint16) (capturedBAPFrame, bool) {
	replyID := capturedBAPResponseID(clientID)
	if replyID == 0 {
		return capturedBAPFrame{}, false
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

func (s *captureReplaySession) framesForClient(clientID uint16, context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if s.conn == nil {
		s.selectConnection(clientID)
	}
	if s.conn == nil {
		return nil, false
	}
	if frames, ok := s.takePendingForcedResponseFrames(clientID, context, payload); ok {
		s.rememberGenerated02BEStatus(clientID, payload, frames)
		return frames, true
	}
	if s.conn.hasTimeline {
		frames, ok := s.framesForClientTimeline(clientID, context, payload)
		if ok {
			s.rememberGenerated02BEStatus(clientID, payload, frames)
			return frames, true
		}
		if frames, ok := s.repeatedGenerated02BEStatus(context, payload); ok {
			return frames, true
		}
		return nil, false
	}

	replyID := capturedBAPResponseID(clientID)
	if replyID == 0 {
		return nil, false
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
			return out, true
		}
	}
	return nil, false
}

func (s *captureReplaySession) rememberGenerated02BEStatus(clientID uint16, payload []byte, frames []capturedBAPFrame) {
	if clientID != 0x0a || capturedZeroAToken(payload) != 0x02be {
		return
	}
	for i := len(frames) - 1; i >= 0; i-- {
		if frames[i].id != 0x0b {
			continue
		}
		frame := frames[i]
		frame.payload = append([]byte(nil), frame.payload...)
		frame.resource = nil
		s.last02BEStatus = &frame
		return
	}
}

func (s *captureReplaySession) repeatedGenerated02BEStatus(context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	if capturedZeroAToken(payload) != 0x02be || s.last02BEStatus == nil {
		return nil, false
	}
	frame := *s.last02BEStatus
	frame.context = context
	frame.payload = append([]byte(nil), frame.payload...)
	frame.resource = nil
	return []capturedBAPFrame{frame}, true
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
	if matchIndex < 0 {
		return nil, false
	}

	skippedClientFrames, skippedOnlyClientFrames := s.skippedTimelineClientFrameCluster(startIndex, matchIndex)
	var skippedResponseExchanges []forcedCapturedExchange
	if !skippedOnlyClientFrames {
		skippedResponseExchanges = s.skippedTimelineResponseExchanges(startIndex, matchIndex)
	}
	matchedFrame := s.conn.events[matchIndex]
	s.noteCapturedClientContext(matchedFrame, context)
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
		return s.framesForReorderedTimelineCluster(skippedClientFrames, matchedFrame, serverFrames), true
	}
	if capturedTimelineDelaysMatchedResponseBehindSkippedAcks(clientID, payload, skippedResponseExchanges) {
		last := len(skippedResponseExchanges) - 1
		skippedResponseExchanges[last].serverFrames = append(skippedResponseExchanges[last].serverFrames, serverFrames...)
		s.queueForcedResponseExchanges(skippedResponseExchanges)
		return nil, true
	}
	s.queueForcedResponseExchanges(skippedResponseExchanges)
	return s.rewriteCapturedServerFrames(serverFrames), true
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
		if !s.timelineSearchCanReach(clientID, indexed.eventIndex) {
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
		if capturedClientSearchStopsAt(clientID, frame) {
			break
		}
		if !capturedClientFrameMatches(frame, clientID, context, payload) {
			continue
		}
		return i
	}
	return -1
}

func (s *captureReplaySession) timelineSearchCanReach(clientID uint16, targetIndex int) bool {
	if s.conn == nil || targetIndex <= s.eventIndex {
		return true
	}
	for i := s.eventIndex; i < targetIndex && i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if capturedClientSearchStopsAt(clientID, frame) {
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
	if start >= end || s.conn == nil {
		return nil
	}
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

		if len(clientFrames) == 0 {
			continue
		}
		_, responseExchanges := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
		out = append(out, responseExchanges...)
	}
	return out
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

func (s *captureReplaySession) framesForReorderedTimelineCluster(skippedClientFrames []capturedBAPFrame, matchedFrame capturedBAPFrame, serverFrames []capturedBAPFrame) []capturedBAPFrame {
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
	return s.rewriteCapturedServerFrames(out)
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
			})
			continue
		}
		s.queueForcedResponseFrames(exchange.clientFrame, exchange.serverFrames)
	}
}

func (s *captureReplaySession) takePendingForcedResponseFrames(clientID uint16, context uint32, payload []byte) ([]capturedBAPFrame, bool) {
	for i, exchange := range s.pendingForcedResponses {
		if !capturedClientFrameMatches(exchange.clientFrame, clientID, context, payload) {
			continue
		}

		s.noteCapturedClientContext(exchange.clientFrame, context)
		frames := make([]capturedBAPFrame, 0, len(exchange.serverFrames))
		for _, frame := range exchange.serverFrames {
			if rewritten, ok := s.rewriteCapturedServerFrame(frame); ok {
				frames = append(frames, rewritten)
			}
		}
		s.pendingForcedResponses = append(s.pendingForcedResponses[:i], s.pendingForcedResponses[i+1:]...)
		return frames, true
	}
	return nil, false
}

func (s *captureReplaySession) rewriteCapturedServerFrames(frames []capturedBAPFrame) []capturedBAPFrame {
	out := make([]capturedBAPFrame, 0, len(frames))
	for _, frame := range frames {
		if rewritten, ok := s.rewriteCapturedServerFrame(frame); ok {
			out = append(out, rewritten)
		}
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

func capturedTimelineDelaysMatchedResponseBehindSkippedAcks(clientID uint16, payload []byte, skippedResponseExchanges []forcedCapturedExchange) bool {
	if len(skippedResponseExchanges) == 0 || clientID != 0x0a || len(payload) < 2 {
		return false
	}
	if binary.BigEndian.Uint16(payload[:2]) != 0x02be {
		return false
	}
	for _, exchange := range skippedResponseExchanges {
		if exchange.clientFrame.id == 0x0c {
			return true
		}
	}
	return false
}

func capturedClientSearchStopsAt(clientID uint16, frame capturedBAPFrame) bool {
	if frame.id == clientID {
		return false
	}
	switch clientID {
	case 0xfa:
		return frame.id != 0xfa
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
	default:
		return true
	}
}

func capturedReplayRequestKeyForFrame(frame capturedBAPFrame) capturedReplayRequestKey {
	return capturedReplayRequestKeyFor(frame.id, frame.payload)
}

func capturedReplayRequestKeyFor(clientID uint16, payload []byte) capturedReplayRequestKey {
	key := capturedReplayRequestKey{id: clientID, payloadLen: -1}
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
	default:
		return false
	}
}

func (s *captureReplaySession) noteCapturedClientContext(frame capturedBAPFrame, liveContext uint32) {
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
	s.contextRewrites[capturedResponseKey{id: replyID, context: frame.context}] = liveContext
}

func (s *captureReplaySession) rewriteCapturedServerFrame(frame capturedBAPFrame) (capturedBAPFrame, bool) {
	if len(s.contextRewrites) == 0 {
		return frame, !capturedServerResponseUsesClientContext(frame.id)
	}
	key := capturedResponseKey{id: frame.id, context: frame.context}
	context, ok := s.contextRewrites[key]
	if !ok {
		return frame, !capturedServerResponseUsesClientContext(frame.id)
	}
	frame.context = context
	delete(s.contextRewrites, key)
	return frame, true
}

func capturedServerResponseUsesClientContext(serverID uint16) bool {
	switch serverID {
	case 0x07, 0x0b, 0x0d, 0x13, 0x16, 0x18, 0x1a, 0x1f, 0x21, 0x2b, 0x7a, 0xfb, 0x12f:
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

func (s *Server) sendCaptureReplayLoginResponse(conn net.Conn, remote string, state *bapConnState) bool {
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
	if !cryptoOK {
		slog.Warn("bap capture replay login crypto unavailable", "remote", remote, "payload_len", len(payload))
		return false
	}

	reply := clearBAPMessage(frame.id, frame.context, payload)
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
		"context", frame.context,
		"payload_len", len(payload),
		"payload_sha256_8", payloadDigestPrefixHex(payload),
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

	for _, frame := range frames {
		payload, err := frame.wirePayload()
		if err != nil {
			slog.Warn("bap capture replay encrypted payload build failed", "remote", remote, "id", frame.id, "err", err)
			return false
		}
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
		slog.Info("bap capture replay encrypted sent",
			"remote", remote,
			"id", frame.id,
			"name", bapMessageName(frame.id),
			"context", frame.context,
			"payload_len", len(payload),
			"payload_sha256_8", payloadDigestPrefixHex(payload),
			"payload_head", payloadHeadHex(payload, 16),
			"payload_tail", payloadTailHex(payload, 16),
			"bytes", len(reply),
			"hex", hex.EncodeToString(reply),
		)
	}
	return true
}
