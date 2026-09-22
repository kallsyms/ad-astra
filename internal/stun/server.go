package stun

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/elliptic"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"syscall"
	"time"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"golang.org/x/sys/unix"
)

const (
	demonwareNATDiscoveryRequest        = 0x14
	demonwareNATDiscoveryResponse       = 0x15
	demonwareNATDiscoveryVersion        = 0x02
	demonwareIPDiscoveryPacket          = 0x1e
	demonwareIPDiscoveryVersion         = 0x02
	demonwareNATTraversalRequestPacket  = 0x0a
	demonwareNATTraversalResponsePacket = 0x0b
	demonwarePeerIntroRequestPacket     = 0x0d
	demonwarePeerIntroResponsePacket    = 0x0c
	demonwarePeerProbeRequestPacket     = 0x28
	demonwarePeerProbeResponsePacket    = 0x29
	demonwareBDDTLSInitPacket           = 0x01
	demonwareBDDTLSInitAckPacket        = 0x02
	demonwareBDDTLSCookieEchoPacket     = 0x03
	demonwareBDDTLSCookieAckPacket      = 0x04
	demonwareBDDTLSDataPacket           = 0x06
	demonwareNATTraversalKeepAlive      = 0x0e
	demonwareSockAddrWireLen            = 6
)

// Captured from the retail Tower peer-probe exchange. The request echo fields
// are patched in by demonwarePeerProbeResponse.
var demonwarePeerProbeLongResponseSuffix = peerprofile.TowerProbe().Marshal()

var demonwareBDDTLSInitAckCookie = mustDecodeStaticHex("5efcdd918652d8009c639200fce4a03c")
var demonwareBDDTLSServerTag = []byte{0x12, 0x25}
var demonwareBDDTLSInitAckTail = mustDecodeStaticHex("6b82630a1728")

var demonwareBDDTLSServerPrivateScalar = mustDecodeStaticHex("1f1e1d1c1b1a191817161514131211100f0e0d0c0b0a090807060504")

// Seeded from BAP 0x2b endpoint/security records observed in PS3 captures.
var demonwareBDDTLSSecurityKeys = map[string][]byte{
	"cb270b4d732282da": mustDecodeStaticHex("41f4a260cc5968903ed83ec371bcc00f"),
	"71a4b7e787f071c3": mustDecodeStaticHex("7c0c03f997a52c701c4f887950639c08"),
}

func mustDecodeStaticHex(s string) []byte {
	out, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return out
}

type Server struct {
	Addr string
	Role string

	bddtlsSessions map[string]*demonwareBDDTLSSession
}

type demonwareBDDTLSSession struct {
	securityID []byte
	clientTag  []byte
	serverTag  []byte
	privateKey []byte
	publicKey  []byte
	candidates []demonwareBDDTLSKeyCandidate
	active     *demonwareBDDTLSKeyCandidate
	sendSeq    uint32
	initial    bool
	opened     bool
}

type demonwareBDDTLSKeyCandidate = stunwire.KeyCandidate

func (s *Server) ListenAndServe(ctx context.Context) error {
	addr := s.Addr
	if addr == "" {
		addr = "127.0.0.1:3478"
	}

	listenConfig := net.ListenConfig{Control: setReusePort}
	packetConn, err := listenConfig.ListenPacket(ctx, "udp", addr)
	if err != nil {
		return err
	}
	conn, ok := packetConn.(*net.UDPConn)
	if !ok {
		_ = packetConn.Close()
		return fmt.Errorf("unexpected packet connection type %T", packetConn)
	}
	defer conn.Close()

	slog.Info("listening", "scheme", s.listenerScheme(), "addr", conn.LocalAddr().String())
	go func() {
		<-ctx.Done()
		_ = conn.SetDeadline(time.Now())
	}()
	if s.bddtlsSessions == nil {
		s.bddtlsSessions = make(map[string]*demonwareBDDTLSSession)
	}

	buf := make([]byte, 1500)
	for {
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		packet := buf[:n]
		if err := s.handlePacket(conn, remote, packet); err != nil {
			slog.Warn(s.ignoredPacketMessage(),
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"bytes", n,
				"hex", hex.EncodeToString(packet),
				"err", err,
			)
		}
	}
}

func (s *Server) listenerScheme() string {
	if s.isWorldRole() {
		return "world/udp"
	}
	return "stun/udp"
}

func (s *Server) ignoredPacketMessage() string {
	if s.isWorldRole() {
		return "world udp packet ignored"
	}
	return "stun packet ignored"
}

func (s *Server) isWorldRole() bool {
	return strings.EqualFold(strings.TrimSpace(s.Role), "world")
}

func (s *Server) handlePacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	if looksLikeDemonwareNATTraversalKeepAlive(packet) {
		slog.Info("demonware nat traversal keepalive",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"hex", hex.EncodeToString(packet),
		)
		return nil
	}
	if response, ok := demonwareSignonNATProbeResponse(packet); ok {
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware signon nat probe response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if response, ok := demonwareNATTraversalResponse(packet); ok {
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware nat traversal response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if response, ok := demonwarePeerIntroResponse(packet); ok {
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware peer intro response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if response, ok := demonwarePeerProbeResponse(packet); ok {
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware peer probe response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if response, ok := s.demonwareBDDTLSInitAckResponse(remote, packet); ok {
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware bddtls init ack",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if response, ok := s.demonwareBDDTLSCookieAckResponse(remote, packet); ok {
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware bddtls cookie ack",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if handled, err := s.handleDemonwareBDDTLSData(conn, remote, packet); handled {
		return err
	}
	if s.handleWorldActivityPacket(conn, remote, packet) {
		return nil
	}
	if len(packet) < 20 {
		return handleDemonwareNATPacket(conn, remote, packet)
	}
	response, err := stunwire.BindingResponse(packet, remote)
	if err != nil {
		return err
	}

	_, err = conn.WriteToUDP(response, remote)
	if err == nil {
		slog.Info("stun binding response", "remote", remote.String())
	}
	return err
}

func (s *Server) handleWorldActivityPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) bool {
	if !s.isWorldRole() || !stunwire.LooksLikeWorldActivityPacket(packet) {
		return false
	}
	slog.Info("world activity udp packet", stunwire.WorldActivityLogAttributes(conn.LocalAddr().String(), remote.String(), packet)...)
	return true
}

func looksLikeDemonwareNATTraversalKeepAlive(packet []byte) bool {
	return len(packet) >= 29 &&
		packet[0] == demonwareNATTraversalKeepAlive &&
		packet[1] == demonwareNATDiscoveryVersion &&
		packet[2] == 0x00
}

func demonwareSignonNATProbeResponse(packet []byte) ([]byte, bool) {
	if len(packet) != 4 || packet[0] != 0x00 || packet[1] != 0x01 || packet[2] != 0x00 {
		return nil, false
	}

	switch packet[3] {
	case 0x01:
		return append(append([]byte(nil), packet...), []byte{
			0x1d, 0x41, 0x95, 0xb6,
			0xff, 0xdd, 0x76, 0xc3,
			0xf6, 0xbc, 0xf6, 0xbc,
		}...), true
	case 0x04:
		return append(append([]byte(nil), packet...), []byte{
			0x1d, 0x41, 0x95, 0xb6,
			0x57, 0xfa, 0x76, 0xc3,
			0xf6, 0xbc, 0xf6, 0xbc,
		}...), true
	default:
		return nil, false
	}
}

func demonwareNATTraversalResponse(packet []byte) ([]byte, bool) {
	return stunwire.EchoResponse(packet, demonwareNATTraversalRequestPacket, demonwareNATTraversalResponsePacket)
}

func demonwarePeerIntroResponse(packet []byte) ([]byte, bool) {
	return stunwire.EchoResponse(packet, demonwarePeerIntroRequestPacket, demonwarePeerIntroResponsePacket)
}

func demonwarePeerProbeResponse(packet []byte) ([]byte, bool) {
	if len(packet) != 18 || packet[0] != demonwarePeerProbeRequestPacket {
		return nil, false
	}

	response := make([]byte, 0, 14+len(demonwarePeerProbeLongResponseSuffix))
	response = append(response, demonwarePeerProbeResponsePacket)
	response = append(response, packet[9:13]...)
	response = append(response, packet[1:5]...)
	response = append(response, packet[5:9]...)
	response = append(response, 0x01)
	if packet[17] == 0x01 {
		response = append(response, demonwarePeerProbeLongResponseSuffix...)
	} else {
		response = append(response, make([]byte, 13)...)
	}
	return response, true
}

func (s *Server) demonwareBDDTLSInitAckResponse(remote *net.UDPAddr, packet []byte) ([]byte, bool) {
	if len(packet) != 18 ||
		packet[0] != demonwareBDDTLSInitPacket ||
		packet[1] != demonwareNATDiscoveryVersion {
		return nil, false
	}

	clientTag := packet[8:10]
	securityID := packet[10:18]
	session := s.ensureBDDTLSSession(remote, securityID)
	session.clientTag = append(session.clientTag[:0], clientTag...)
	response := make([]byte, 0, 52)
	response = append(response, demonwareBDDTLSInitAckPacket, demonwareNATDiscoveryVersion)
	response = append(response, clientTag...)
	response = append(response, 0x00, 0x00, 0x00, 0x00)
	response = append(response, 0x03, 0x00, 0x00, 0x00)
	response = append(response, demonwareBDDTLSInitAckCookie...)
	response = append(response, demonwareBDDTLSServerTag...)
	response = append(response, demonwareBDDTLSServerTag...)
	response = append(response, clientTag...)
	response = append(response, 0x00, 0x00, 0x00, 0x00)
	response = append(response, demonwareBDDTLSInitAckTail...)
	response = append(response, securityID...)
	return response, true
}

func (s *Server) demonwareBDDTLSCookieAckResponse(remote *net.UDPAddr, packet []byte) ([]byte, bool) {
	fields, ok := stunwire.ParseCookieEcho(packet)
	if !ok {
		return nil, false
	}
	session := s.ensureBDDTLSSession(remote, fields.SecurityID[:])
	session.clientTag = append(session.clientTag[:0], fields.ClientTag[:]...)
	if err := session.deriveCandidates(fields.PublicKey[:]); err != nil {
		slog.Warn("demonware bddtls key derivation failed",
			"remote", remote.String(),
			"security_id", hex.EncodeToString(fields.SecurityID[:]),
			"err", err,
		)
	}
	return stunwire.CookieAck(fields, session.publicKey), true
}

func (s *Server) ensureBDDTLSSession(remote *net.UDPAddr, securityID []byte) *demonwareBDDTLSSession {
	if s.bddtlsSessions == nil {
		s.bddtlsSessions = make(map[string]*demonwareBDDTLSSession)
	}
	key := remote.String() + "/" + hex.EncodeToString(securityID)
	if session := s.bddtlsSessions[key]; session != nil {
		return session
	}
	session := newBDDTLSSession(securityID)
	s.bddtlsSessions[key] = session
	return session
}

func newBDDTLSSession(securityID []byte) *demonwareBDDTLSSession {
	curve := elliptic.P224()
	privateKey := append([]byte(nil), demonwareBDDTLSServerPrivateScalar...)
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	x, y := curve.ScalarBaseMult(privateKey)
	return &demonwareBDDTLSSession{
		securityID: append([]byte(nil), securityID...),
		serverTag:  append([]byte(nil), demonwareBDDTLSServerTag...),
		privateKey: privateKey,
		publicKey:  stunwire.EncodeBDDTLSP224PublicKey(x, y),
	}
}

func (s *demonwareBDDTLSSession) deriveCandidates(clientPublicKey []byte) error {
	securityKey := demonwareBDDTLSSecurityKeys[hex.EncodeToString(s.securityID)]
	if len(securityKey) != 16 {
		return fmt.Errorf("missing bdSecurityKey for %s", hex.EncodeToString(s.securityID))
	}

	x, y, err := stunwire.DecodeBDDTLSP224PublicKey(clientPublicKey)
	if err != nil {
		return err
	}
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	sharedX, _ := elliptic.P224().ScalarMult(x, y, s.privateKey)
	s.candidates = stunwire.ResearchKeyCandidates(securityKey, sharedX.Bytes(), demonwareObservedKeyHash)
	slog.Info("demonware bddtls key candidates derived",
		"security_id", hex.EncodeToString(s.securityID),
		"candidate_count", len(s.candidates),
	)
	return nil
}

func demonwareObservedKeyHash(securityKey, sharedSecret, suffix []byte, phase string) []byte {
	buf := make([]byte, 0x44)
	copy(buf[0:16], securityKey)
	copy(buf[16:], sharedSecret)
	if phase == "cipher" {
		copy(buf[16:], suffix)
		return buf
	}
	clear(buf[16:40])
	copy(buf[16:], suffix)
	return buf
}

func (s *Server) handleDemonwareBDDTLSData(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) (bool, error) {
	if len(packet) < 18 ||
		packet[0] != demonwareBDDTLSDataPacket ||
		packet[1] != demonwareNATDiscoveryVersion {
		return false, nil
	}
	session := s.findBDDTLSSession(remote)
	if session == nil {
		return true, fmt.Errorf("bdDTLS data before session")
	}
	plaintext, candidate, err := session.decryptData(packet)
	if err != nil {
		return true, err
	}
	if session.active == nil || (session.active.IVKind == stunwire.IVLegacyFNV && candidate.IVKind != stunwire.IVLegacyFNV) {
		active := candidate
		session.active = &active
	}
	slog.Info("demonware bddtls data decrypted",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"candidate", candidate.Name,
		"iv", candidate.IVKind.String(),
		"tag", hex.EncodeToString(packet[2:4]),
		"seq", binary.LittleEndian.Uint32(packet[4:8]),
		"plaintext_len", len(plaintext),
		"plaintext_hex", hex.EncodeToString(plaintext),
	)

	responses := session.responsesForClientData(binary.LittleEndian.Uint32(packet[4:8]), plaintext)
	for _, responsePlaintext := range responses {
		response, err := session.encryptData(responsePlaintext)
		if err != nil {
			return true, err
		}
		if _, err := conn.WriteToUDP(response, remote); err != nil {
			return true, err
		}
		slog.Info("demonware bddtls data sent",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"candidate", session.active.Name,
			"iv", session.active.IVKind.String(),
			"tag", hex.EncodeToString(response[2:4]),
			"seq", binary.LittleEndian.Uint32(response[4:8]),
			"plaintext_len", len(responsePlaintext),
			"plaintext_hex", hex.EncodeToString(responsePlaintext),
			"hex", hex.EncodeToString(response),
		)
	}
	return true, nil
}

func (s *Server) findBDDTLSSession(remote *net.UDPAddr) *demonwareBDDTLSSession {
	prefix := remote.String() + "/"
	for key, session := range s.bddtlsSessions {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			return session
		}
	}
	return nil
}

func (s *demonwareBDDTLSSession) decryptData(packet []byte) ([]byte, demonwareBDDTLSKeyCandidate, error) {
	if len(s.candidates) == 0 {
		return nil, demonwareBDDTLSKeyCandidate{}, fmt.Errorf("bdDTLS data before key derivation")
	}
	plaintextLen := int(binary.LittleEndian.Uint16(packet[16:18]))
	ciphertext := packet[18:]
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, demonwareBDDTLSKeyCandidate{}, fmt.Errorf("bdDTLS ciphertext length %d is not AES-block aligned", len(ciphertext))
	}
	if plaintextLen > len(ciphertext) {
		return nil, demonwareBDDTLSKeyCandidate{}, fmt.Errorf("bdDTLS plaintext length %d exceeds ciphertext length %d", plaintextLen, len(ciphertext))
	}

	var hmacMismatches []string
	var fallbackPlaintext []byte
	var fallbackCandidate demonwareBDDTLSKeyCandidate
	var fallbackDiagnostics []string
	var bestPlaintext []byte
	var bestCandidate demonwareBDDTLSKeyCandidate
	bestScore := 0
	for _, candidate := range s.candidates {
		for _, input := range stunwire.DemonwareBDDTLSHMACInputs(packet) {
			if !bytes.Equal(packet[8:16], candidate.PacketHMAC(input)) {
				continue
			}
			block, err := aes.NewCipher(candidate.CipherKey)
			if err != nil {
				return nil, demonwareBDDTLSKeyCandidate{}, err
			}
			for _, ivVariant := range stunwire.IVVariants(block, packet[2:4], binary.LittleEndian.Uint32(packet[4:8])) {
				plainPadded := append([]byte(nil), ciphertext...)
				cipher.NewCBCDecrypter(block, ivVariant.IV).CryptBlocks(plainPadded, plainPadded)
				plaintext := plainPadded[:plaintextLen]
				score := stunwire.CandidatePacketScore(candidate.Name, candidate.IVKind, plaintext)
				if score == 0 {
					if ivVariant.Kind == stunwire.IVLegacyFNV && fallbackPlaintext == nil {
						fallbackPlaintext = append([]byte(nil), plaintext...)
						fallbackCandidate = candidate
						fallbackCandidate.IVKind = ivVariant.Kind
					}
					if fallbackPlaintext == nil || len(fallbackDiagnostics) < 32 {
						fallbackDiagnostics = append(fallbackDiagnostics, stunwire.IVDiagnostic(ivVariant.Kind, plaintext))
					}
					continue
				}
				candidate.IVKind = ivVariant.Kind
				if score > bestScore {
					bestScore = score
					bestPlaintext = append(bestPlaintext[:0], plaintext...)
					bestCandidate = candidate
				}
			}
		}
		if len(hmacMismatches) < 20 {
			hmacMismatches = append(hmacMismatches, candidate.Name)
		}
	}
	if bestPlaintext != nil {
		return bestPlaintext, bestCandidate, nil
	}
	if fallbackPlaintext != nil {
		slog.Info("demonware bddtls legacy IV fallback",
			"candidate", fallbackCandidate.Name,
			"tag", hex.EncodeToString(packet[2:4]),
			"seq", binary.LittleEndian.Uint32(packet[4:8]),
			"plaintext_len", len(fallbackPlaintext),
			"packet_hex", hex.EncodeToString(packet),
			"iv_diagnostics", fallbackDiagnostics,
		)
		return fallbackPlaintext, fallbackCandidate, nil
	}
	return nil, demonwareBDDTLSKeyCandidate{}, fmt.Errorf("bdDTLS HMAC mismatch candidate_count=%d candidate_sample=%v tag=%s seq=%d packet_hmac=%s len=%d",
		len(s.candidates),
		hmacMismatches,
		hex.EncodeToString(packet[2:4]),
		binary.LittleEndian.Uint32(packet[4:8]),
		hex.EncodeToString(packet[8:16]),
		len(packet),
	)
}

func (s *demonwareBDDTLSSession) responsesForClientData(seq uint32, plaintext []byte) [][]byte {
	if !s.initial {
		if seq < 2 {
			return nil
		}
		s.initial = true
		return [][]byte{
			stunwire.AckPairPayload(seq-1, seq),
			stunwire.OpenPayload(plaintext),
		}
	}
	if !s.opened {
		s.opened = true
		return [][]byte{
			stunwire.PeerReadyPayload(seq),
			stunwire.AckPayload(seq),
		}
	}
	return [][]byte{stunwire.AckPayload(seq)}
}

func (s *demonwareBDDTLSSession) encryptData(plaintext []byte) ([]byte, error) {
	if s.active == nil {
		return nil, fmt.Errorf("bdDTLS send before active key candidate")
	}
	if len(s.clientTag) != 2 {
		return nil, fmt.Errorf("bdDTLS send before client tag")
	}
	nextSequence := s.sendSeq + 1
	packet, err := stunwire.EncryptDataPacket(s.active.CipherKey, s.active.HMACKey, s.active.HMACKind, s.active.IVKind, s.clientTag, nextSequence, plaintext)
	if err != nil {
		return nil, err
	}
	s.sendSeq = nextSequence
	return packet, nil
}

func handleDemonwareNATPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	slog.Info("demonware nat packet",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"hex", hex.EncodeToString(packet),
	)

	if len(packet) == 3 && packet[0] == demonwareIPDiscoveryPacket && packet[1] == 0x03 && packet[2] == 0x00 {
		response := stunwire.BuildDemonwareIPDiscoveryResponse(remote)
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware ip discovery response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}

	if len(packet) != 4 ||
		packet[0] != demonwareNATDiscoveryRequest ||
		packet[1] != demonwareNATDiscoveryVersion ||
		packet[2] != 0x00 {
		return nil
	}

	local := localUDPAddr(conn)
	if local == nil {
		local = &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0}
	}

	response := stunwire.BuildDemonwareNATDiscoveryResponse(remote, local)

	source := conn
	closeSource := false
	if packet[3] == 0x03 {
		altSource, err := net.ListenUDP("udp", alternateSourceAddr(local))
		if err != nil {
			return fmt.Errorf("open alternate NAT discovery source: %w", err)
		}
		source = altSource
		closeSource = true
	}
	if closeSource {
		defer source.Close()
	}

	_, err := source.WriteToUDP(response, remote)
	if err == nil {
		slog.Info("demonware nat discovery response",
			"local", conn.LocalAddr().String(),
			"source", source.LocalAddr().String(),
			"remote", remote.String(),
			"test", packet[3],
			"hex", hex.EncodeToString(response),
		)
	}
	return err
}

func localUDPAddr(conn *net.UDPConn) *net.UDPAddr {
	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return nil
	}
	return addr
}

func alternateSourceAddr(primary *net.UDPAddr) *net.UDPAddr {
	ip := primary.IP
	if ip == nil || ip.IsUnspecified() {
		ip = net.IPv4(127, 0, 0, 1)
	}
	return &net.UDPAddr{IP: ip, Port: 0}
}

func setReusePort(network, address string, c syscall.RawConn) error {
	var controlErr error
	if err := c.Control(func(fd uintptr) {
		if err := unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEADDR, 1); err != nil {
			controlErr = err
			return
		}
		if err := unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEPORT, 1); err != nil {
			controlErr = err
			return
		}
	}); err != nil {
		return err
	}
	return controlErr
}
