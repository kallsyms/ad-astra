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
	"time"

	"github.com/kallsyms/d1-server/internal/demonware"
)

const idleTimeout = 30 * time.Minute

type Server struct {
	Addr    string
	AckMode string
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
		go handleConnection(ctx, conn, s.AckMode)
	}
}

func handleConnection(ctx context.Context, conn net.Conn, ackMode string) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	local := conn.LocalAddr().String()
	slog.Info("demonware lobby connection", "local", local, "remote", remote)

	buf := make([]byte, 4096)
	sentHeaderAck := false
	transcript := make([]byte, 0, 256)
	var clientHeaderPacket []byte
	var serverAckPacket []byte
	for {
		_ = conn.SetReadDeadline(time.Now().Add(idleTimeout))
		n, err := conn.Read(buf)
		if n > 0 {
			packet := append([]byte(nil), buf[:n]...)
			slog.Info("demonware lobby packet",
				"local", local,
				"remote", remote,
				"len", len(packet),
				"hex", hex.EncodeToString(packet),
			)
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
				slog.Info("demonware lobby auth_done",
					"local", local,
					"remote", remote,
					"len", len(reply),
					"hex", hex.EncodeToString(reply),
				)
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
