package lobby

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/d1-server/internal/demonware"
)

const idleTimeout = 30 * time.Minute

type Server struct {
	Addr                             string
	AckMode                          string
	PostAuthRecords                  []PostAuthRecord
	PushHex                          string
	PushMode                         string
	ReadyID                          uint64
	HoldCharacterListTask            bool
	CharacterListTaskCompletionLimit int
}

type PostAuthRecord struct {
	MessageType byte
	Payload     []byte
	Name        string
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	addr := s.Addr
	if addr == "" {
		addr = "127.0.0.1:3074"
	}

	listenConfig := net.ListenConfig{}
	listener, err := listenConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	slog.Info("listening", "scheme", "demonware-lobby/tcp", "addr", listener.Addr().String())
	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go handleConnection(ctx, conn, s.AckMode, s.PushMode, s.PushHex, s.PostAuthRecords, s.ReadyID, s.HoldCharacterListTask, s.CharacterListTaskCompletionLimit)
	}
}

func handleConnection(ctx context.Context, conn net.Conn, ackMode, pushMode, pushHex string, postAuthRecords []PostAuthRecord, readyID uint64, holdCharacterListTask bool, characterListTaskCompletionLimit int) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	local := conn.LocalAddr().String()
	slog.Info("demonware lobby connection", "local", local, "remote", remote)

	buf := make([]byte, 4096)
	sentHeaderAck := false
	transcript := make([]byte, 0, 256)
	var clientHeaderPacket []byte
	var serverAckPacket []byte
	var sessionKeys demonware.Keys
	haveSession := false
	recvCounter := uint32(1)
	sendCounter := uint32(1)
	nextTransactionID := uint64(1)
	characterListTaskCompletions := 0
	heldCharacterListTasks := 0
	for {
		_ = conn.SetReadDeadline(time.Now().Add(idleTimeout))
		n, err := conn.Read(buf)
		if n > 0 {
			packet := append([]byte(nil), buf[:n]...)
			if !(haveSession && looksLikeRecord210(packet)) {
				slog.Info("demonware lobby packet",
					"local", local,
					"remote", remote,
					"len", len(packet),
					"hex", hex.EncodeToString(packet),
				)
			}
			if !sentHeaderAck && looksLikeClientHeader(packet) {
				clientHeaderPacket = append([]byte(nil), packet...)
				transcript = append(transcript, packet[8:]...)
				reply := serverHeaderAck(ackMode)
				serverAckPacket = append([]byte(nil), reply...)
				if _, err := conn.Write(reply); err != nil {
					slog.Warn("demonware lobby header ack failed",
						"local", local,
						"remote", remote,
						"err", err,
					)
					return
				}
				transcript = append(transcript, reply...)
				sentHeaderAck = true
				slog.Info("demonware lobby header ack",
					"local", local,
					"remote", remote,
					"len", len(reply),
					"hex", hex.EncodeToString(reply),
				)
			} else if sentHeaderAck && looksLikeClientAuth(packet) {
				var clientVerify [8]byte
				if len(packet) >= 8 {
					transcript = append(transcript, packet[:len(packet)-8]...)
					copy(clientVerify[:], packet[len(packet)-8:])
				}
				keys, keyName, matched := deriveMatchingKeys(
					transcript,
					clientHeaderPacket,
					serverAckPacket,
					packet,
					clientVerify,
				)
				if !matched {
					slog.Warn("demonware lobby client_auth verify mismatch",
						"local", local,
						"remote", remote,
						"got", hex.EncodeToString(clientVerify[:]),
						"want", hex.EncodeToString(keys.ClientVerify[:]),
					)
				} else {
					slog.Info("demonware lobby client_auth verify matched",
						"local", local,
						"remote", remote,
						"session_key", keyName,
					)
				}
				reply := serverAuthDone(keys.ResponseID)
				if _, err := conn.Write(reply); err != nil {
					slog.Warn("demonware lobby auth_done failed",
						"local", local,
						"remote", remote,
						"err", err,
					)
					return
				}
				sessionKeys = keys
				haveSession = true
				recvCounter = 1
				sendCounter = 1
				slog.Info("demonware lobby auth_done",
					"local", local,
					"remote", remote,
					"len", len(reply),
					"hex", hex.EncodeToString(reply),
				)
				if readyID == 0 {
					readyID = 1
				}
				payload := lobbyReadyPayload(readyID)
				record, err := demonware.BuildServerRecord210(sessionKeys, sendCounter, 0x04, payload)
				if err != nil {
					slog.Warn("demonware lobby ready build failed",
						"local", local,
						"remote", remote,
						"counter", sendCounter,
						"err", err,
					)
				} else if _, err := conn.Write(record); err != nil {
					slog.Warn("demonware lobby ready write failed",
						"local", local,
						"remote", remote,
						"counter", sendCounter,
						"err", err,
					)
					return
				} else {
					slog.Info("demonware lobby ready",
						"local", local,
						"remote", remote,
						"counter", sendCounter,
						"ready_id", readyID,
						"payload_len", len(payload),
						"payload_hex", hex.EncodeToString(payload),
						"record_len", len(record),
					)
					sendCounter++
				}
				for _, spec := range postAuthRecords {
					record, err := demonware.BuildServerRecord210(sessionKeys, sendCounter, spec.MessageType, spec.Payload)
					if err != nil {
						slog.Warn("demonware lobby post-auth record build failed",
							"local", local,
							"remote", remote,
							"name", spec.Name,
							"message_type", fmt.Sprintf("0x%02x", spec.MessageType),
							"counter", sendCounter,
							"err", err,
						)
						continue
					}
					if _, err := conn.Write(record); err != nil {
						slog.Warn("demonware lobby post-auth record write failed",
							"local", local,
							"remote", remote,
							"name", spec.Name,
							"message_type", fmt.Sprintf("0x%02x", spec.MessageType),
							"counter", sendCounter,
							"err", err,
						)
						return
					}
					slog.Info("demonware lobby post-auth record",
						"local", local,
						"remote", remote,
						"name", spec.Name,
						"message_type", fmt.Sprintf("0x%02x", spec.MessageType),
						"counter", sendCounter,
						"payload_len", len(spec.Payload),
						"payload_hex", hex.EncodeToString(spec.Payload),
						"record_len", len(record),
					)
					sendCounter++
				}
				if payload, name, ok, err := postAuthPushPayload(pushMode, pushHex); err != nil {
					slog.Warn("demonware lobby post-auth push skipped",
						"local", local,
						"remote", remote,
						"err", err,
					)
				} else if ok {
					record, err := demonware.BuildServerRecord210(sessionKeys, sendCounter, 0x02, payload)
					if err != nil {
						slog.Warn("demonware lobby post-auth push build failed",
							"local", local,
							"remote", remote,
							"mode", name,
							"err", err,
						)
					} else if _, err := conn.Write(record); err != nil {
						slog.Warn("demonware lobby post-auth push write failed",
							"local", local,
							"remote", remote,
							"mode", name,
							"counter", sendCounter,
							"err", err,
						)
						return
					} else {
						slog.Info("demonware lobby post-auth push",
							"local", local,
							"remote", remote,
							"mode", name,
							"counter", sendCounter,
							"payload_len", len(payload),
							"payload_hex", hex.EncodeToString(payload),
							"record_len", len(record),
						)
						sendCounter++
					}
				}
			} else if haveSession && looksLikeRecord210(packet) {
				record, err := demonware.ParseClientRecord210(sessionKeys, recvCounter, packet)
				if err != nil {
					slog.Warn("demonware lobby 210 record decode failed",
						"local", local,
						"remote", remote,
						"counter", recvCounter,
						"err", err,
					)
				} else {
					attrs := []any{
						"local", local,
						"remote", remote,
						"counter", record.Counter,
						"message_type", fmt.Sprintf("0x%02x", record.MessageType),
						"payload_len", len(record.Payload),
						"payload_head", hex.EncodeToString(safeSlice(record.Payload, 0, min(len(record.Payload), 64))),
					}
					if serviceID, taskID, ok := taskHeader(record.Payload); ok {
						attrs = append(attrs,
							"service_id", serviceID,
							"task_id", taskID,
							"payload_hex", hex.EncodeToString(record.Payload),
						)
					}
					holding := false
					logHeldTask := true
					if serviceID, taskID, ok := taskHeader(record.Payload); ok {
						holding = holdOpenServiceTask(serviceID, taskID, holdCharacterListTask, characterListTaskCompletions, characterListTaskCompletionLimit)
						if holding && isCharacterListServiceTask(serviceID, taskID) {
							heldCharacterListTasks++
							logHeldTask = shouldLogHeldCharacterListTask(heldCharacterListTasks)
						}
					}
					if logHeldTask {
						slog.Info("demonware lobby 210 record", attrs...)
					}
					if serviceID, taskID, ok := taskHeader(record.Payload); ok {
						if holding {
							if logHeldTask {
								slog.Info("demonware lobby service task held open",
									"local", local,
									"remote", remote,
									"service_id", serviceID,
									"task_id", taskID,
									"character_list_completions", characterListTaskCompletions,
									"character_list_completion_limit", characterListTaskCompletionLimit,
									"held_character_list_tasks", heldCharacterListTasks,
								)
							}
						} else {
							resultCount, resultBody := serviceTaskResult(serviceID, taskID)
							payload := taskCompletionPayloadWithBody(nextTransactionID, resultCount, resultBody)
							nextTransactionID++
							reply, err := demonware.BuildServerRecord210(sessionKeys, sendCounter, 0x05, payload)
							if err != nil {
								slog.Warn("demonware lobby task completion build failed",
									"local", local,
									"remote", remote,
									"counter", sendCounter,
									"service_id", serviceID,
									"task_id", taskID,
									"err", err,
								)
							} else if _, err := conn.Write(reply); err != nil {
								slog.Warn("demonware lobby task completion write failed",
									"local", local,
									"remote", remote,
									"counter", sendCounter,
									"service_id", serviceID,
									"task_id", taskID,
									"err", err,
								)
								return
							} else {
								slog.Info("demonware lobby task completion",
									"local", local,
									"remote", remote,
									"counter", sendCounter,
									"transaction_id", nextTransactionID-1,
									"service_id", serviceID,
									"task_id", taskID,
									"result_count", resultCount,
									"payload_len", len(payload),
									"payload_hex", hex.EncodeToString(payload),
									"record_len", len(reply),
								)
								sendCounter++
								if isCharacterListServiceTask(serviceID, taskID) {
									characterListTaskCompletions++
								}
							}
						}
					}
					recvCounter++
				}
			}
		}
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			if errors.Is(err, io.EOF) {
				slog.Info("demonware lobby closed", "local", local, "remote", remote)
				return
			}
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				slog.Info("demonware lobby idle timeout", "local", local, "remote", remote)
				return
			}
			slog.Warn("demonware lobby read failed",
				"local", local,
				"remote", remote,
				"err", fmt.Sprintf("%v", err),
			)
			return
		}
	}
}

func looksLikeClientHeader(packet []byte) bool {
	if len(packet) != 28 {
		return false
	}
	return binary.LittleEndian.Uint32(packet[0:4]) == 200 &&
		binary.LittleEndian.Uint32(packet[4:8]) == 200 &&
		binary.LittleEndian.Uint32(packet[8:12]) == 210
}

func looksLikeClientAuth(packet []byte) bool {
	return len(packet) >= 6 &&
		binary.LittleEndian.Uint32(packet[0:4]) > 0 &&
		packet[4] == 0xab &&
		packet[5] == 0x82
}

func looksLikeRecord210(packet []byte) bool {
	return len(packet) >= 6 &&
		binary.LittleEndian.Uint32(packet[0:4]) == uint32(len(packet)-4) &&
		packet[4] == 0xab &&
		packet[5] == 0x85
}

func taskHeader(payload []byte) (byte, byte, bool) {
	if len(payload) < 3 || payload[1] != 0x03 {
		return 0, 0, false
	}
	return payload[0], payload[2], true
}

func lobbyReadyPayload(readyID uint64) []byte {
	buf := demonware.NewByteBuffer()
	buf.UInt64(readyID)
	return buf.Bytes()
}

func taskCompletionPayload(transactionID uint64, resultCount uint32) []byte {
	return taskCompletionPayloadWithBody(transactionID, resultCount, nil)
}

func taskCompletionPayloadWithBody(transactionID uint64, resultCount uint32, resultBody []byte) []byte {
	buf := make([]byte, 8, 13)
	binary.LittleEndian.PutUint64(buf[:8], transactionID)
	header := demonware.NewByteBuffer()
	header.UInt32(resultCount)
	out := append(buf, header.Bytes()...)
	return append(out, resultBody...)
}

func holdOpenServiceTask(serviceID, taskID byte, holdCharacterListTask bool, characterListTaskCompletions, characterListTaskCompletionLimit int) bool {
	if !isCharacterListServiceTask(serviceID, taskID) {
		return false
	}
	if holdCharacterListTask {
		return true
	}
	return characterListTaskCompletionLimit >= 0 && characterListTaskCompletions >= characterListTaskCompletionLimit
}

func isCharacterListServiceTask(serviceID, taskID byte) bool {
	return serviceID == 0x8a && taskID == 9
}

func shouldLogHeldCharacterListTask(count int) bool {
	return count <= 5 || count%1000 == 0
}

func serviceTaskResult(serviceID, taskID byte) (uint32, []byte) {
	if serviceID == 0x8a && taskID == 1 {
		return 1, task1ProfileResultPayload()
	}
	return 0, nil
}

func task1ProfileResultPayload() []byte {
	buf := demonware.NewByteBuffer()
	buf.UInt32(0)
	buf.Blob([]byte{0, 0, 0, 0, 0, 0, 0, 1})
	return buf.Bytes()
}

func ParsePostAuthRecords(spec string) ([]PostAuthRecord, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, nil
	}

	parts := strings.Split(spec, ",")
	records := make([]PostAuthRecord, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		typeText, payloadHex, ok := strings.Cut(part, ":")
		if !ok {
			return nil, fmt.Errorf("post-auth record %q must be type:hex", part)
		}
		typeValue, err := strconv.ParseUint(strings.TrimSpace(typeText), 0, 8)
		if err != nil {
			return nil, fmt.Errorf("post-auth record %q has invalid type: %w", part, err)
		}
		payloadHex = strings.TrimSpace(payloadHex)
		payload, err := hex.DecodeString(payloadHex)
		if err != nil {
			return nil, fmt.Errorf("post-auth record %q has invalid payload hex: %w", part, err)
		}
		records = append(records, PostAuthRecord{
			MessageType: byte(typeValue),
			Payload:     payload,
			Name:        fmt.Sprintf("type-0x%02x", typeValue),
		})
	}
	return records, nil
}

func postAuthPushPayload(mode, rawHex string) ([]byte, string, bool, error) {
	if rawHex != "" {
		payload, err := hex.DecodeString(rawHex)
		if err != nil {
			return nil, "hex", false, err
		}
		return payload, "hex", true, nil
	}

	switch mode {
	case "", "none":
		return nil, "", false, nil
	case "event-ab-empty":
		return demonware.BuildLobbyPushPayload(0xab, nil), mode, true, nil
	case "event-1d-zero-u64":
		buf := demonware.NewByteBuffer()
		buf.UInt64(0)
		return demonware.BuildLobbyPushPayload(0x1d, buf.Bytes()), mode, true, nil
	case "event-1e-zero":
		buf := demonware.NewByteBuffer()
		buf.UInt64(0)
		buf.UInt32(0)
		buf.UInt64Alt(0)
		return demonware.BuildLobbyPushPayload(0x1e, buf.Bytes()), mode, true, nil
	default:
		return nil, mode, false, fmt.Errorf("unknown lobby post-auth push mode %q", mode)
	}
}

func deriveMatchingKeys(
	defaultTranscript []byte,
	clientHeaderPacket []byte,
	serverAckPacket []byte,
	clientAuthPacket []byte,
	clientVerify [8]byte,
) (demonware.Keys, string, bool) {
	fallback := demonware.Keys{}
	fallbackName := ""

	type transcriptPart struct {
		name string
		data []byte
	}
	headerParts := []transcriptPart{{name: "header-default", data: safeSlice(clientHeaderPacket, 8, len(clientHeaderPacket))}}
	headerParts = append(headerParts,
		transcriptPart{name: "header-full", data: clientHeaderPacket},
		transcriptPart{name: "header-after-first-c8", data: safeSlice(clientHeaderPacket, 4, len(clientHeaderPacket))},
		transcriptPart{name: "header-protos", data: safeSlice(clientHeaderPacket, 8, 24)},
	)
	ackParts := []transcriptPart{{name: "ack-full", data: serverAckPacket}}
	ackParts = append(ackParts,
		transcriptPart{name: "ack-no-length", data: safeSlice(serverAckPacket, 4, len(serverAckPacket))},
		transcriptPart{name: "ack-no-marker", data: safeSlice(serverAckPacket, 5, len(serverAckPacket))},
		transcriptPart{name: "ack-payload", data: safeSlice(serverAckPacket, 6, len(serverAckPacket))},
	)
	authEnd := len(clientAuthPacket) - 8
	authParts := []transcriptPart{{name: "auth-full-no-verify", data: safeSlice(clientAuthPacket, 0, authEnd)}}
	authParts = append(authParts,
		transcriptPart{name: "auth-no-length", data: safeSlice(clientAuthPacket, 4, authEnd)},
		transcriptPart{name: "auth-payload", data: safeSlice(clientAuthPacket, 6, authEnd)},
		transcriptPart{name: "auth-full-with-verify", data: clientAuthPacket},
	)

	for _, candidate := range demonware.SessionKeyCandidates() {
		for _, extract := range []struct {
			name string
			fn   func([24]byte, []byte) demonware.Keys
		}{
			{name: "hkdf", fn: demonware.DeriveKeys},
			{name: "alt-extract", fn: demonware.DeriveKeysAltExtract},
		} {
			keys := extract.fn(candidate.Key, defaultTranscript)
			if fallbackName == "" {
				fallback = keys
				fallbackName = candidate.Name + "/default/" + extract.name
			}
			if keys.ClientVerify == clientVerify {
				return keys, candidate.Name + "/default/" + extract.name, true
			}
		}
	}

	for _, header := range headerParts {
		for _, ack := range ackParts {
			for _, auth := range authParts {
				transcript := make([]byte, 0, len(header.data)+len(ack.data)+len(auth.data))
				transcript = append(transcript, header.data...)
				transcript = append(transcript, ack.data...)
				transcript = append(transcript, auth.data...)
				for _, candidate := range demonware.SessionKeyCandidates() {
					for _, extract := range []struct {
						name string
						fn   func([24]byte, []byte) demonware.Keys
					}{
						{name: "hkdf", fn: demonware.DeriveKeys},
						{name: "alt-extract", fn: demonware.DeriveKeysAltExtract},
					} {
						keys := extract.fn(candidate.Key, transcript)
						if keys.ClientVerify == clientVerify {
							return keys, candidate.Name + "/" + header.name + "/" + ack.name + "/" + auth.name + "/" + extract.name, true
						}
					}
				}
			}
		}
	}
	return fallback, fallbackName, false
}

func safeSlice(data []byte, start, end int) []byte {
	if start < 0 {
		start = 0
	}
	if end > len(data) {
		end = len(data)
	}
	if start > end {
		start = end
	}
	return data[start:end]
}

func serverHeaderAck(mode string) []byte {
	if mode == "raw" {
		reply := make([]byte, 4+8+8)
		binary.LittleEndian.PutUint32(reply[0:4], 210)
		binary.LittleEndian.PutUint64(reply[4:12], 1)
		copy(reply[12:20], []byte{0xd1, 0x10, 0xc0, 0xde, 0, 0, 0, 1})
		return reply
	}

	body := make([]byte, 1+4+8+8)
	body[0] = 0x81
	binary.LittleEndian.PutUint32(body[1:5], 210)
	binary.LittleEndian.PutUint64(body[5:13], 1)
	copy(body[13:21], []byte{0xd1, 0x10, 0xc0, 0xde, 0, 0, 0, 1})
	return frame(body)
}

func serverAuthDone(responseID [8]byte) []byte {
	reply := make([]byte, 4+1+1+len(responseID))
	binary.LittleEndian.PutUint32(reply[0:4], uint32(1+1+len(responseID)))
	reply[4] = 0xab
	reply[5] = 0x83
	copy(reply[6:], responseID[:])
	return reply
}

func frame(body []byte) []byte {
	reply := make([]byte, 4+1+len(body))
	binary.LittleEndian.PutUint32(reply[:4], uint32(len(body)+1))
	reply[4] = 0xab
	copy(reply[5:], body)
	return reply
}
