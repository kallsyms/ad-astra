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
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	slog.Info("bap client connected", "remote", remote)

	maxRead := s.MaxLoggedRead
	if maxRead <= 0 {
		maxRead = defaultMaxLoggedRead
	}
	buf := make([]byte, maxRead)
	var pending []byte
	state := bapConnState{}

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
	crypto      sessionCrypto
	cryptoReady bool
	pushSent    bool
	pushesReady bool
	pushes      []appPush
	pushIndex   int
	nextPushSeq uint32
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
	slog.Info("bap message",
		"remote", remote,
		"id", msgID,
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
	slog.Info("bap response sent",
		"remote", remote,
		"id", 0x1a,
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
	slog.Info("bap encrypted message",
		"remote", remote,
		"id", msgID,
		"context", context,
		"payload_len", len(payload),
		"plaintext_hex", hex.EncodeToString(plaintext),
	)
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

	reply, err := encryptedStatusResponse(&state.crypto, replyID, context, 200)
	if err != nil {
		slog.Warn("bap encrypted response build failed", "remote", remote, "err", err)
		return
	}
	if _, err := conn.Write(reply); err != nil {
		slog.Warn("bap encrypted response write failed", "remote", remote, "err", err)
		return
	}
	slog.Info("bap encrypted response sent",
		"remote", remote,
		"id", replyID,
		"context", context,
		"bytes", len(reply),
		"hex", hex.EncodeToString(reply),
	)
	s.maybeSendPush(conn, remote, state, msgID)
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
		slog.Info("bap push sent",
			"remote", remote,
			"mode", mode,
			"bap_id", push.bapID,
			"app_id", push.appID,
			"seq", seq,
			"payload_len", len(push.payload),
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

func buildPushes(mode string, rawHex string) ([]appPush, error) {
	switch strings.TrimSpace(mode) {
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
	case "direct-12d-empty":
		return []appPush{{bapID: 0x12d}}, nil
	case "direct-1b-profile":
		return []appPush{{bapID: 0x1b, payload: profileBufferPayload()}}, nil
	case "direct-9-min":
		return []appPush{{bapID: 0x09, payload: selectedAccountPayload()}}, nil
	case "direct-9-account":
		return []appPush{{bapID: 0x09, payload: selectedAccountPayloadWithIDs()}}, nil
	case "direct-14-zero":
		return []appPush{{bapID: 0x14, payload: compactNinePayload(0, 0)}}, nil
	case "direct-14-minus1":
		return []appPush{{bapID: 0x14, payload: compactNinePayload(0, 0xffffffff)}}, nil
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
	case "direct-7b-empty-list":
		return []appPush{{bapID: 0x7b, payload: emptyListPayload()}}, nil
	case "direct-7b-one-zero":
		return []appPush{{bapID: 0x7b, payload: oneRecordListPayload(false)}}, nil
	case "direct-7b-one-account":
		return []appPush{{bapID: 0x7b, payload: oneRecordListPayload(true)}}, nil
	case "direct-bootstrap-valid":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
		}, nil
	case "direct-bootstrap-valid-14-zero":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true)},
			{bapID: 0x12d, payload: mode4ActivityPayload()},
			{bapID: 0x14, payload: compactNinePayload(0, 0)},
		}, nil
	case "direct-bootstrap-valid-14-minus1":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7b, payload: oneRecordListPayload(true)},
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
	case "direct-bootstrap-extended":
		return []appPush{
			{bapID: 0x1b, payload: profileBufferPayload()},
			{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x64, payload: selectedAccountPayloadWithIDs()},
			{bapID: 0x7c, payload: compactRecordPayload(true)},
			{bapID: 0x7b, payload: oneRecordListPayload(true)},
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
		payload, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(rawHex), "0x"))
		if err != nil {
			return nil, err
		}
		return []appPush{{bapID: 0x12d, payload: payload}}, nil
	default:
		return nil, errors.New("unknown BAP push mode")
	}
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

func selectedAccountPayload() []byte {
	payload := make([]byte, 0x0d)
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

func compactRecordPayload(accountIDs bool) []byte {
	payload := make([]byte, 0x0e)
	if accountIDs {
		binary.BigEndian.PutUint32(payload[0:4], 1)
		binary.BigEndian.PutUint64(payload[4:12], 1)
	}
	return payload
}

func emptyListPayload() []byte {
	return make([]byte, 4)
}

func oneRecordListPayload(accountIDs bool) []byte {
	payload := make([]byte, 25)
	binary.BigEndian.PutUint32(payload[0:4], 1)
	if accountIDs {
		binary.BigEndian.PutUint32(payload[4:8], 1)
		binary.BigEndian.PutUint64(payload[8:16], 1)
	}
	return payload
}

func mode4ActivityPayload() []byte {
	payload := make([]byte, 0x74)
	binary.BigEndian.PutUint16(payload[0x18:0x1a], 0x24)
	binary.BigEndian.PutUint16(payload[0x6a:0x6c], 4)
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
