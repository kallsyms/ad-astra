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
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"time"
)

const defaultMaxLoggedRead = 4096

type Server struct {
	Addr          string
	MaxLoggedRead int
	PushMode      string
	PushHex       string
	PushTrigger   string
	PushDelay     time.Duration
	PushCadence   string
	ZeroAResponse string
	ZeroATrigger  string
	ZeroADelay    time.Duration
	ZeroAOrder    string
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	if s.Addr == "" {
		return nil
	}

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
	slog.Info("bap client connected", "remote", remote)

	state := bapConnState{}
	defer func() {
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

type bapConnState struct {
	crypto              sessionCrypto
	cryptoReady         bool
	pushSent            bool
	pushesReady         bool
	pushes              []appPush
	pushIndex           int
	nextPushSeq         uint32
	pendingZeroAContext uint32
	pendingZeroAReplies []generatedBAPResponse
	clientMessages      []uint16
	serverMessages      []uint16
	sentPushes          []appPush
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
	state.recordClientMessage(msgID)
	slog.Info("bap message",
		"remote", remote,
		"id", msgID,
		"name", bapMessageName(msgID),
		"context", context,
		"body_len", len(body),
		"payload_len", len(payload),
	)
	if msgID != 0x19 {
		return
	}

	reply := loginResponse()
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap response write failed", "remote", remote, "err", err)
		return
	}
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
	state.recordClientMessage(msgID)
	slog.Info("bap encrypted message",
		"remote", remote,
		"id", msgID,
		"name", bapMessageName(msgID),
		"context", context,
		"payload_len", len(payload),
		"plaintext_hex", hex.EncodeToString(plaintext),
	)
	if msgID == 0x0a {
		responses, shouldReply, err := buildZeroAResponses(s.ZeroAResponse, payload)
		if err != nil {
			slog.Warn("bap 0x0a response build failed", "remote", remote, "mode", s.ZeroAResponse, "err", err)
			return
		}
		if !shouldReply {
			slog.Info("bap 0x0a response disabled", "remote", remote, "context", context)
			return
		}
		if s.zeroATrigger() == "first-keepalive" {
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
		return
	}

	replyID := uint16(0)
	switch msgID {
	case 0x79:
		replyID = 0x7a
	case 0xfa:
		replyID = 0xfb
	case 0x12e:
		replyID = 0x12f
	default:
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
	state.recordServerMessage(replyID)
	slog.Info("bap encrypted response sent",
		"remote", remote,
		"id", replyID,
		"name", bapMessageName(replyID),
		"context", context,
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	s.maybeSendPush(conn, remote, state, msgID)
	if msgID == 0xfa && len(state.pendingZeroAReplies) > 0 && s.zeroAOrder() == "after-status" {
		s.sendPendingZeroAResponse(conn, remote, state)
	}
	if msgID == 0xfa && len(state.pendingZeroAReplies) > 0 && s.zeroAOrder() == "after-pushes" {
		if state.pushSent || strings.TrimSpace(s.PushMode) == "" {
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
}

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
	"id0b-token1f7-msg0-handle1-term",
	"id0b-statusc8-token1f7-msg0-handle1-term",
	"id0b-token1f7-msg0-handle1-opt-scalars-term",
	"id0b-token1f7-entry18-selector-term",
	"0a-then-id0b-statusc8-token1f7-msg0-handle1-term",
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
	switch zeroAResponseMode(mode) {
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
		return []byte{0x01, 0xf7, 0, 0, 0, 0, 0, 0, 0, 1, 0}, true, nil
	case "token1f7-msg0-handle1-raw9-term":
		return []byte{0x01, 0xf7, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0}, true, nil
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
	case "id0b-token1f7-msg0-handle1-term":
		return token1f7Dir1Msg0Handle1Payload(), true, nil
	case "id0b-statusc8-token1f7-msg0-handle1-term":
		return statusC8Payload(token1f7Dir1Msg0Handle1Payload()), true, nil
	case "id0b-token1f7-msg0-handle1-opt-scalars-term":
		return token1f7Dir1Msg0Handle1OptScalarsPayload(), true, nil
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
	case "id0b-token1f7-msg0-handle1-term":
		return "id0b-token1f7-msg0-handle1-term"
	case "id0b-statusc8-token1f7-msg0-handle1-term":
		return "id0b-statusc8-token1f7-msg0-handle1-term"
	case "id0b-token1f7-msg0-handle1-opt-scalars-term":
		return "id0b-token1f7-msg0-handle1-opt-scalars-term"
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

func token1f7Dir1Msg0Handle1Payload() []byte {
	var bits msbBitWriter

	// Diagnostic candidate for BAP 0x0b / decode-direction-1. Static RE shows
	// idx-1 completion uses schema 0x80801825. Its leading nested
	// 0x80801796 field resolves as a zero-field embedded base in this table,
	// so it consumes no payload bits. The trailing 0x80801941 field is still
	// unresolved; write zero presence bits plus the no-extension bit so the
	// handle-like qword at decoded message+0x08 stays aligned.
	bits.writeUint(1, 64) // field 1: qword at decoded message+0x08
	bits.writeUint(0, 32) // field 2
	bits.writeUint(0, 32) // field 3
	bits.writeUint(0, 7)  // field 4 absent/zero probe bits plus no-extension bit

	payload := []byte{0x01, 0xf7}
	return append(payload, bits.bytes()...)
}

func statusC8Payload(payload []byte) []byte {
	out := make([]byte, 2, 2+len(payload))
	out[0] = 0x00
	out[1] = 0xc8
	return append(out, payload...)
}

func token1f7Dir1Msg0Handle1OptScalarsPayload() []byte {
	var bits msbBitWriter

	// Same root shape as token1f7Dir1Msg0Handle1Payload, but populate the
	// scalar-looking optional fields of nested schema 0x80801941. This is a
	// bounded probe for whether those optional fields fill the queued row's
	// sidecar words or change the stage-19 route decision.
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

func token1f7Dir1Entry18SelectorPayload() []byte {
	var bits msbBitWriter

	// Direction-1 schema 0x80801825 decodes field 1 at object+0x08 as a
	// 64-bit scalar. The generated callback resolver reads object+0x08 and
	// object+0x0c as the selector key/bias. Runtime notes identify entry 18's
	// target type as 0x8080345b, whose field table includes the investment
	// promotion callback 0x00bb8a40.
	bits.writeUint(0x8080345b00000000, 64)
	bits.writeUint(0, 32)
	bits.writeUint(0, 32)
	bits.writeUint(0, 7)

	payload := []byte{0x01, 0xf7}
	return append(payload, bits.bytes()...)
}

func token1f7Dir1RequestIDPayload(requestPayload []byte) ([]byte, bool, error) {
	if len(requestPayload) < 18 {
		return nil, false, errors.New("BAP 0x0a request is too short for id0b-token1f7-request-id-term")
	}
	if requestPayload[0] != 0x01 || requestPayload[1] != 0xf7 {
		return nil, false, errors.New("BAP 0x0a request token is not 0x01f7")
	}

	var bits msbBitWriter
	bits.writeUint(binary.BigEndian.Uint64(requestPayload[2:10]), 64)
	bits.writeUint(uint64(binary.BigEndian.Uint32(requestPayload[10:14])), 32)
	bits.writeUint(uint64(binary.BigEndian.Uint32(requestPayload[14:18])), 32)
	bits.writeUint(0, 7) // 0x80801941 optional fields absent plus no-extension bit

	payload := []byte{0x01, 0xf7}
	return append(payload, bits.bytes()...), true, nil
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

func (s *Server) zeroATrigger() string {
	switch strings.TrimSpace(s.ZeroATrigger) {
	case "", "immediate":
		return "immediate"
	case "first-keepalive":
		return "first-keepalive"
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

func loginResponse() []byte {
	record := sessionRecord()
	payload := make([]byte, 2+len(record))
	binary.BigEndian.PutUint16(payload[0:2], 200)
	copy(payload[2:], record)
	return frame(0x1a, payload)
}

func sessionRecord() []byte {
	const (
		recordLen     = 0x50
		ciphertextLen = recordLen - 0x30
	)
	record := make([]byte, 4+recordLen)
	binary.BigEndian.PutUint32(record[0:4], recordLen)

	iv := record[4:20]
	copy(iv, []byte("d1-local-bap-iv"))

	plaintext := sessionPlaintext()

	block, err := aes.NewCipher(fixed16("d1-local-token-b"))
	if err != nil {
		panic(err)
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(record[20:20+ciphertextLen], plaintext)

	mac := hmac.New(sha256.New, fixed16("d1-local-token-c"))
	mac.Write(record[:20+ciphertextLen])
	copy(record[20+ciphertextLen:], mac.Sum(nil))
	return record
}

func fixed16(s string) []byte {
	out := make([]byte, 16)
	copy(out, []byte(s))
	return out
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
	return encryptedBAPMessage(crypto, 0x11, 0, payload)
}

func (s *Server) maybeSendPush(conn net.Conn, remote string, state *bapConnState, requestID uint16) {
	mode := strings.TrimSpace(s.PushMode)
	if mode == "" || state.pushSent {
		return
	}

	trigger := strings.TrimSpace(s.PushTrigger)
	if trigger == "" {
		trigger = "post-nat"
	}
	switch trigger {
	case "post-nat":
		if requestID != 0x12e {
			return
		}
	case "first-keepalive":
		if requestID != 0xfa {
			return
		}
	default:
		slog.Warn("bap push disabled by unknown trigger", "remote", remote, "trigger", trigger)
		state.pushSent = true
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

	if state.nextPushSeq == 0 {
		state.nextPushSeq = 1
	}
	pushes := state.pushes[state.pushIndex:]
	if s.pushCadence() == "per-trigger" && len(pushes) > 1 {
		pushes = pushes[:1]
	}
	for i, push := range pushes {
		if i > 0 && s.PushDelay > 0 {
			time.Sleep(s.PushDelay)
		}
		seq := state.nextPushSeq
		state.nextPushSeq++
		frame, err := buildPushFrame(&state.crypto, push, seq)
		if err != nil {
			slog.Warn("bap push frame build failed", "remote", remote, "bap_id", push.bapID, "app_id", push.appID, "seq", seq, "err", err)
			state.pushSent = true
			return
		}
		if _, err := conn.Write(frame); err != nil {
			slog.Warn("bap push write failed", "remote", remote, "bap_id", push.bapID, "app_id", push.appID, "seq", seq, "err", err)
			state.pushSent = true
			return
		}
		state.recordServerMessage(push.bapID)
		state.sentPushes = append(state.sentPushes, push)
		slog.Info("bap push sent",
			"remote", remote,
			"mode", mode,
			"bap_id", push.bapID,
			"bap_name", bapMessageName(push.bapID),
			"app_id", push.appID,
			"app_name", bapAppIDName(push.appID),
			"seq", seq,
			"payload_len", len(push.payload),
			"payload_sha256_8", payloadDigestPrefixHex(push.payload),
			"payload_head", payloadHeadHex(push.payload, 16),
			"payload_tail", payloadTailHex(push.payload, 16),
			"bytes", len(frame),
			"hex", hex.EncodeToString(frame),
		)
		state.pushIndex++
	}
	if state.pushIndex >= len(state.pushes) {
		state.pushSent = true
	}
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
	"direct-9-min",
	"direct-9-account",
	"direct-14-zero",
	"direct-14-minus1",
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
	"direct-bootstrap-valid",
	"direct-bootstrap-valid-14-zero",
	"direct-bootstrap-valid-app1d1e-14-zero",
	"direct-bootstrap-zero-account-app1d1e-14-zero",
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

// KnownPushModes returns the accepted values for Server.PushMode in flag-help order.
func KnownPushModes() []string {
	return append([]string(nil), knownPushModes...)
}

func buildPushes(mode string, rawHex string) ([]appPush, error) {
	mode = strings.TrimSpace(mode)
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
	case "direct-9-min":
		return []appPush{{bapID: 0x09, payload: selectedAccountPayload()}}, nil
	case "direct-9-account":
		return []appPush{{bapID: 0x09, payload: selectedAccountPayloadWithIDs()}}, nil
	case "direct-14-zero":
		return []appPush{{bapID: 0x14, payload: compactNinePayload(0, 0)}}, nil
	case "direct-14-minus1":
		return []appPush{{bapID: 0x14, payload: compactNinePayload(0, 0xffffffff)}}, nil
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
	case 0x09:
		return "selected-account"
	case 0x0a:
		return "generated-completion-request"
	case 0x0b:
		return "generated-completion-response"
	case 0x11:
		return "application-wrapper"
	case 0x14:
		return "account-activity-bind"
	case 0x19:
		return "session-login-request"
	case 0x1a:
		return "session-login-response"
	case 0x1b:
		return "profile-buffer"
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

func (s *Server) pushCadence() string {
	switch strings.TrimSpace(s.PushCadence) {
	case "", "burst":
		return "burst"
	case "per-trigger":
		return "per-trigger"
	default:
		return "burst"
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
	return make([]byte, 4)
}

func oneRecordListPayload(accountIDs bool, flags byte) []byte {
	payload := make([]byte, 25)
	binary.BigEndian.PutUint32(payload[0:4], 1)
	if accountIDs {
		binary.BigEndian.PutUint32(payload[4:8], 1)
		binary.BigEndian.PutUint64(payload[8:16], 1)
	}
	payload[20] = flags
	return payload
}

func parentSnapshotPayload(parentType uint32, parentKey uint64, sequence uint32, flags byte) []byte {
	payload := make([]byte, 25)
	binary.BigEndian.PutUint32(payload[0:4], 1)
	binary.BigEndian.PutUint32(payload[4:8], parentType)
	binary.BigEndian.PutUint64(payload[8:16], parentKey)
	binary.BigEndian.PutUint32(payload[16:20], sequence)
	payload[20] = flags
	return payload
}

type childRecord struct {
	childType uint32
	childKey  uint64
	body      []byte
}

// Runtime lookup in 0x0041b928 compares the child header against the resolved
// schema object token, not the nested row schema checksum at 0x00f89c68+4.
const type4Class2ChildHeaderToken = 0x264e4bef
const parent0Class1ChildHeaderToken = 0xa0a1bc80

func parentSnapshotWithChildrenPayload(parentType uint32, parentKey uint64, sequence uint32, flags byte, children []childRecord) []byte {
	payloadLen := 25
	for _, child := range children {
		payloadLen += 16 + len(child.body)
	}
	payload := make([]byte, payloadLen)
	binary.BigEndian.PutUint32(payload[0:4], 1)
	binary.BigEndian.PutUint32(payload[4:8], parentType)
	binary.BigEndian.PutUint64(payload[8:16], parentKey)
	binary.BigEndian.PutUint32(payload[16:20], sequence)
	payload[20] = flags
	binary.BigEndian.PutUint32(payload[21:25], uint32(len(children)))

	offset := 25
	for _, child := range children {
		binary.BigEndian.PutUint32(payload[offset:offset+4], child.childType)
		binary.BigEndian.PutUint64(payload[offset+4:offset+12], child.childKey)
		binary.BigEndian.PutUint32(payload[offset+12:offset+16], uint32(len(child.body)))
		copy(payload[offset+16:], child.body)
		offset += 16 + len(child.body)
	}
	return payload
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
