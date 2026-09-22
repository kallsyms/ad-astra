package stun

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/elliptic"
	"crypto/sha256"

	"encoding/binary"
	"encoding/hex"
	"fmt"
	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"log/slog"

	"net"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/observability"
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

// Captured peer-probe profiles. The request echo fields are patched in by
// demonwarePeerProbeResponseWithSuffix. The Venus profile comes from the
// successful peer that proceeds into bdDTLS at frames 21083/21095 of the
// 20260728 hardware capture; using the unrelated Tower profile at that
// boundary makes RPCS3 abandon probing and retry the Director reservation.
var demonwarePeerProbeLongResponseSuffix = peerprofile.TowerProbe().Marshal()
var demonwareVenusPeerProbeLongResponseSuffix = peerprofile.VenusProbe().Marshal()
var demonwareRemoteHostPeerProbeLongResponseSuffix = peerprofile.RemoteHostProbe().Marshal()
var demonwareVenusPeerIntroToken = mustDecodeStaticHex("a5951109bd5aff96ea90df3b129f")
var demonwareVenusPeerIntroDelay = 631 * time.Millisecond
var demonwareVenusPeerProbeTemplates = [][]byte{
	mustDecodeStaticHex("28919ea71b00000000050000000000000001"),
	mustDecodeStaticHex("287500bd1b00000000080000000000000000"),
	mustDecodeStaticHex("281415c11b00000000090000000000000000"),
	mustDecodeStaticHex("283526c51b000000000b00000000000000"),
	mustDecodeStaticHex("28ad38c91b000000000d00000000000001"),
}
var demonwareVenusPeerProbeDelays = []time.Duration{
	202 * time.Millisecond,
	1400 * time.Millisecond,
	267 * time.Millisecond,
	267 * time.Millisecond,
	267 * time.Millisecond,
}
var demonwareVenusBDDTLSInitiatorTag = mustDecodeStaticHex("cf4b")
var demonwareVenusBDDTLSCookieEchoTransportTail = mustDecodeStaticHex("fc0fe61de35c02")
var demonwareVenusBDDTLSInitialDataGap = 33 * time.Millisecond

var demonwareBDDTLSInitAckCookie = mustDecodeStaticHex("5efcdd918652d8009c639200fce4a03c")
var demonwareBDDTLSServerTag = []byte{0x12, 0x25}
var demonwareBDDTLSInitAckTail = mustDecodeStaticHex("6b82630a1728")

var demonwareBDDTLSServerPrivateScalar = mustDecodeStaticHex("1f1e1d1c1b1a191817161514131211100f0e0d0c0b0a090807060504")

// Seeded from BAP 0x2b endpoint/security records observed in PS3 captures.
var demonwareBDDTLSSecurityKeys = map[string][]byte{
	"cb270b4d732282da": mustDecodeStaticHex("41f4a260cc5968903ed83ec371bcc00f"),
	"71a4b7e787f071c3": mustDecodeStaticHex("7c0c03f997a52c701c4f887950639c08"),
	"36e86051aba87a95": mustDecodeStaticHex("159f0c41c1246971b28f712b6049a586"),
}

func mustDecodeStaticHex(s string) []byte {
	out, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return out
}

type Server struct {
	Metrics               *observability.Metrics
	SignonAlternateIP     net.IP
	Addr                  string
	Role                  string
	VenusPeerProbeProfile bool
	RemoteHostJoinProfile bool
	VenusPeerSetups       <-chan VenusPeerSetup

	bddtlsMu       sync.Mutex
	bddtlsSessions map[string]*demonwareBDDTLSSession
}

// VenusPeerSetup is the live client transport advertised to the Director.
// The successful retail Venus branch has another peer initiate traversal and
// bdDTLS toward this record, so the world UDP listener consumes it directly.
type VenusPeerSetup struct {
	PeerRecord []byte
	PeerName   string
}

type demonwareBDDTLSSession struct {
	securityID  []byte
	securityKey []byte
	clientTag   []byte
	serverTag   []byte
	privateKey  []byte
	publicKey   []byte
	candidates  []demonwareBDDTLSKeyCandidate
	active      *demonwareBDDTLSKeyCandidate
	sendSeq     uint32
	initialData [][]byte
	venusInit   bool
	venusData   [][]byte
	remoteHost  bool
	initial     bool
	opened      bool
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
	if s.VenusPeerSetups != nil {
		go s.serveVenusPeerSetups(ctx, conn)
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
		transport := "stun"
		if s.Role == "world" {
			transport = "world_udp"
		}
		s.Metrics.Message(transport, "in")
		s.Metrics.Bytes(transport, "in", n)
		packet := buf[:n]
		if err := s.handlePacket(conn, remote, packet); err != nil {
			s.Metrics.Error(transport, "handle")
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

func (s *Server) serveVenusPeerSetups(ctx context.Context, conn *net.UDPConn) {
	for {
		select {
		case <-ctx.Done():
			return
		case setup, ok := <-s.VenusPeerSetups:
			if !ok {
				return
			}
			if s.RemoteHostJoinProfile {
				// The advertised peer is the remote activity host, while this
				// record describes the local joining client. Drain the notification
				// but do not dial the client: retail waits for the joiner to initiate
				// bdDTLS with the host identity published by Director subtype 1.
				slog.Info("remote-host join awaiting client-initiated bddtls",
					"local", conn.LocalAddr().String(),
					"peer_name", setup.PeerName,
				)
				continue
			}
			if err := s.dialVenusPeer(ctx, conn, setup); err != nil && ctx.Err() == nil {
				slog.Warn("demonware Venus inbound peer dial failed",
					"local", conn.LocalAddr().String(),
					"peer_name", setup.PeerName,
					"err", err,
				)
			}
		}
	}
}

func (s *Server) dialVenusPeer(ctx context.Context, conn *net.UDPConn, setup VenusPeerSetup) error {
	if len(setup.PeerRecord) != 60 {
		return fmt.Errorf("live peer record length %d, want 60", len(setup.PeerRecord))
	}
	local, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || local.IP.To4() == nil {
		return fmt.Errorf("derive Venus peer target from %T", conn.LocalAddr())
	}
	remotePort := int(binary.LittleEndian.Uint16(setup.PeerRecord[12:14]))
	if remotePort == 0 {
		return fmt.Errorf("live peer record has zero private port")
	}
	remote := &net.UDPAddr{IP: append(net.IP(nil), local.IP...), Port: remotePort}
	securityID := append([]byte(nil), setup.PeerRecord[:8]...)
	securityKey := append([]byte(nil), setup.PeerRecord[44:60]...)
	session := s.ensureBDDTLSSessionWithKey(remote, securityID, securityKey)
	session.clientTag = append(session.clientTag[:0], demonwareVenusBDDTLSInitiatorTag...)
	session.venusInit = true

	// The successful hardware peer does not introduce itself until 631 ms
	// after the Director publishes the client-facing reservation.  Sending the
	// intro in the same scheduling turn as that BAP response is too early: the
	// client will answer probes but has not installed the peer yet, so it drops
	// both the intro and the later bdDTLS Init.
	if err := waitForContext(ctx, demonwareVenusPeerIntroDelay); err != nil {
		return err
	}

	endpoint := demonwareSockAddrForUDP(local)
	intro := make([]byte, 0, 37)
	intro = append(intro, demonwarePeerIntroRequestPacket, demonwareNATDiscoveryVersion, 0x00)
	intro = append(intro, demonwareVenusPeerIntroToken...)
	intro = append(intro, endpoint...)
	intro = append(intro, endpoint...)
	if _, err := s.writePacket(conn, intro, remote); err != nil {
		return err
	}
	slog.Info("demonware Venus inbound peer intro sent",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"security_id", hex.EncodeToString(securityID),
		"peer_name", setup.PeerName,
		"hex", hex.EncodeToString(intro),
	)

	for i, template := range demonwareVenusPeerProbeTemplates {
		if err := waitForContext(ctx, demonwareVenusPeerProbeDelays[i]); err != nil {
			return err
		}
		probe := append([]byte(nil), template...)
		copy(probe[13:17], securityID[:4])
		if _, err := s.writePacket(conn, probe, remote); err != nil {
			return err
		}
		slog.Info("demonware Venus inbound peer probe sent",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"ordinal", i+1,
			"hex", hex.EncodeToString(probe),
		)
	}
	if err := waitForContext(ctx, 1469*time.Millisecond); err != nil {
		return err
	}
	init := demonwareBDDTLSInitRequest(demonwareVenusBDDTLSInitiatorTag, securityID)
	if _, err := s.writePacket(conn, init, remote); err != nil {
		return err
	}
	slog.Info("demonware Venus inbound bddtls init sent",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"security_id", hex.EncodeToString(securityID),
		"hex", hex.EncodeToString(init),
	)
	return nil
}

func waitForContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func demonwareSockAddrForUDP(addr *net.UDPAddr) []byte {
	out := make([]byte, demonwareSockAddrWireLen)
	copy(out[:4], addr.IP.To4())
	binary.LittleEndian.PutUint16(out[4:6], uint16(addr.Port))
	return out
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
	if response, ok := demonwareSignonNATProbeResponse(packet, remote); ok {
		source := conn
		closeSource := false
		if packet[3] == 0x02 {
			alternate, ok := alternateSignonNATSourceAddr(localUDPAddr(conn))
			if ip := s.SignonAlternateIP.To4(); ip != nil {
				alternate = &net.UDPAddr{IP: ip, Port: localUDPAddr(conn).Port}
				ok = true
			}
			if !ok {
				return fmt.Errorf("derive alternate signon NAT probe source from %s", conn.LocalAddr())
			}
			alternateSource, err := net.ListenUDP("udp4", alternate)
			if err != nil {
				return fmt.Errorf("open alternate signon NAT probe source %s: %w", alternate, err)
			}
			source = alternateSource
			closeSource = true
		}
		if closeSource {
			defer source.Close()
		}

		_, err := s.writePacket(source, response, remote)
		if err == nil {
			slog.Info("demonware signon nat probe response",
				"local", conn.LocalAddr().String(),
				"source", source.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if response, ok := demonwareNATTraversalResponse(packet); ok {
		_, err := s.writePacket(conn, response, remote)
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
		_, err := s.writePacket(conn, response, remote)
		if err == nil {
			slog.Info("demonware peer intro response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if response, ok := s.demonwarePeerProbeResponse(packet); ok {
		_, err := s.writePacket(conn, response, remote)
		if err == nil {
			slog.Info("demonware peer probe response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"request_hex", hex.EncodeToString(packet),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if handled, err := s.handleDemonwareBDDTLSInitAck(conn, remote, packet); handled {
		return err
	}
	if handled, err := s.handleDemonwareBDDTLSCookieAck(conn, remote, packet); handled {
		return err
	}
	if response, ok := s.demonwareBDDTLSInitAckResponse(remote, packet); ok {
		_, err := s.writePacket(conn, response, remote)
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
		_, err := s.writePacket(conn, response, remote)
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
		return s.handleDemonwareNATPacket(conn, remote, packet)
	}
	response, err := stunwire.BindingResponse(packet, remote)
	if err != nil {
		return err
	}

	_, err = s.writePacket(conn, response, remote)
	if err == nil {
		slog.Info("stun binding response", "remote", remote.String())
	}
	return err
}

func (s *Server) handleWorldActivityPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) bool {
	if !s.isWorldRole() || !looksLikeWorldActivityPacket(packet) {
		return false
	}
	sum := sha256.Sum256(packet)
	attrs := []any{
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"bytes", len(packet),
		"token", hex.EncodeToString(packet[:4]),
		"counter", packet[4],
		"payload_sha256_8", hex.EncodeToString(sum[:8]),
		"payload_head", hex.EncodeToString(packet[:min(len(packet), 16)]),
		"payload_tail", hex.EncodeToString(packet[max(0, len(packet)-16):]),
		"hex", hex.EncodeToString(packet),
	}
	if len(packet) >= 12 {
		attrs = append(attrs, "stable_head", hex.EncodeToString(packet[5:12]))
	}
	slog.Info("world activity udp packet", attrs...)
	return true
}

func looksLikeWorldActivityPacket(packet []byte) bool {
	if len(packet) != 78 {
		return false
	}
	if packet[0] == demonwareBDDTLSDataPacket && packet[1] == demonwareNATDiscoveryVersion {
		return false
	}
	if packet[0] == demonwareNATTraversalKeepAlive && packet[1] == demonwareNATDiscoveryVersion {
		return false
	}
	if packet[0] == demonwarePeerIntroRequestPacket && packet[1] == demonwareNATDiscoveryVersion {
		return false
	}
	if packet[0] == demonwareBDDTLSInitPacket && packet[1] == demonwareNATDiscoveryVersion {
		return false
	}
	return true
}

func looksLikeDemonwareNATTraversalKeepAlive(packet []byte) bool {
	return len(packet) >= 29 &&
		packet[0] == demonwareNATTraversalKeepAlive &&
		packet[1] == demonwareNATDiscoveryVersion &&
		packet[2] == 0x00
}

// The retail SignOn probe obfuscates IPv4 with the response's 32-bit
// mask, and its port with the low 16 bits. July 28 hardware response
// 000100011d4195b6fabe76c3f6bcf6bc decodes to 107.130.99.10:3074.
// Returning the captured tuple aliases every live client's public endpoint.
func demonwareSignonNATProbeResponse(packet []byte, remote *net.UDPAddr) ([]byte, bool) {
	if len(packet) != 4 || packet[0] != 0 || packet[1] != 1 || packet[2] != 0 || remote == nil || remote.IP.To4() == nil || remote.Port <= 0 || remote.Port > 65535 {
		return nil, false
	}
	switch packet[3] {
	case 1, 2, 4:
	default:
		return nil, false
	}
	const mask uint32 = 0x76c3f6bc
	out := make([]byte, 16)
	copy(out, packet)
	binary.BigEndian.PutUint32(out[4:8], binary.BigEndian.Uint32(remote.IP.To4())^mask)
	binary.BigEndian.PutUint16(out[8:10], uint16(remote.Port)^uint16(mask&0xffff))
	binary.BigEndian.PutUint32(out[10:14], mask)
	binary.BigEndian.PutUint16(out[14:16], uint16(mask&0xffff))
	return out, true
}

func demonwareNATTraversalResponse(packet []byte) ([]byte, bool) {
	return demonwareEchoResponse(packet, demonwareNATTraversalRequestPacket, demonwareNATTraversalResponsePacket)
}

func demonwarePeerIntroResponse(packet []byte) ([]byte, bool) {
	return demonwareEchoResponse(packet, demonwarePeerIntroRequestPacket, demonwarePeerIntroResponsePacket)
}

func demonwarePeerProbeResponse(packet []byte) ([]byte, bool) {
	return demonwarePeerProbeResponseWithSuffix(packet, demonwarePeerProbeLongResponseSuffix)
}

func (s *Server) demonwarePeerProbeResponse(packet []byte) ([]byte, bool) {
	suffix := demonwarePeerProbeLongResponseSuffix
	if s != nil {
		if s.RemoteHostJoinProfile {
			suffix = demonwareRemoteHostPeerProbeLongResponseSuffix
		} else if s.VenusPeerProbeProfile {
			suffix = demonwareVenusPeerProbeLongResponseSuffix
		}
	}
	return demonwarePeerProbeResponseWithSuffix(packet, suffix)
}

func demonwarePeerProbeResponseWithSuffix(packet, longSuffix []byte) ([]byte, bool) {
	if len(packet) != 18 || packet[0] != demonwarePeerProbeRequestPacket {
		return nil, false
	}

	response := make([]byte, 0, 14+len(longSuffix))
	response = append(response, demonwarePeerProbeResponsePacket)
	response = append(response, packet[9:13]...)
	response = append(response, packet[1:5]...)
	response = append(response, packet[5:9]...)
	response = append(response, 0x01)
	if packet[17] == 0x01 {
		response = append(response, longSuffix...)
	} else {
		response = append(response, make([]byte, 13)...)
	}
	return response, true
}

func demonwareBDDTLSInitRequest(tag, securityID []byte) []byte {
	if len(tag) != 2 || len(securityID) != 8 {
		return nil
	}
	out := make([]byte, 0, 18)
	out = append(out, demonwareBDDTLSInitPacket, demonwareNATDiscoveryVersion)
	out = append(out, make([]byte, 6)...)
	out = append(out, tag...)
	out = append(out, securityID...)
	return out
}

func (s *Server) handleDemonwareBDDTLSInitAck(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) (bool, error) {
	if len(packet) != 52 || packet[0] != demonwareBDDTLSInitAckPacket || packet[1] != demonwareNATDiscoveryVersion {
		return false, nil
	}
	securityID := packet[44:52]
	session := s.findBDDTLSSessionForSecurityID(remote, securityID)
	if session == nil {
		return true, fmt.Errorf("bdDTLS init ack before Venus initiator session for %s", hex.EncodeToString(securityID))
	}
	if !bytes.Equal(packet[2:4], demonwareVenusBDDTLSInitiatorTag) {
		return true, fmt.Errorf("bdDTLS init ack tag %x, want %x", packet[2:4], demonwareVenusBDDTLSInitiatorTag)
	}
	// The responder tag at 28:30 is the tag used by initiator-to-client data.
	session.clientTag = append(session.clientTag[:0], packet[28:30]...)
	echo := demonwareBDDTLSCookieEcho(packet, session.publicKey, localUDPAddr(conn))
	if len(echo) == 0 {
		return true, fmt.Errorf("build bdDTLS cookie echo")
	}
	if _, err := s.writePacket(conn, echo, remote); err != nil {
		return true, err
	}
	slog.Info("demonware Venus inbound bddtls cookie echo sent",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"security_id", hex.EncodeToString(securityID),
		"tag", hex.EncodeToString(session.clientTag),
		"hex", hex.EncodeToString(echo),
	)
	return true, nil
}

func demonwareBDDTLSCookieEcho(initAck, publicKey []byte, local *net.UDPAddr) []byte {
	if len(initAck) != 52 || len(publicKey) != 100 || local == nil || local.IP.To4() == nil {
		return nil
	}
	securityID := initAck[44:52]
	endpoint := demonwareSockAddrForUDP(local)
	out := make([]byte, 0, 199)
	out = append(out, demonwareBDDTLSCookieEchoPacket, demonwareNATDiscoveryVersion)
	out = append(out, initAck[28:30]...)
	out = append(out, make([]byte, 4)...)
	out = append(out, initAck...)
	out = append(out, endpoint...)
	out = append(out, 0x00, 0xff, 0x00, 0xff, 0x00, 0x00, 0x00, 0xff, 0x00, 0xff, 0x00, 0x00)
	out = append(out, endpoint...)
	out = append(out, demonwareVenusBDDTLSCookieEchoTransportTail...)
	out = append(out, securityID...)
	out = append(out, publicKey...)
	return out
}

func (s *Server) handleDemonwareBDDTLSCookieAck(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) (bool, error) {
	if len(packet) != 116 || packet[0] != demonwareBDDTLSCookieAckPacket || packet[1] != demonwareNATDiscoveryVersion {
		return false, nil
	}
	securityID := packet[108:116]
	session := s.findBDDTLSSessionForSecurityID(remote, securityID)
	if session == nil {
		return true, fmt.Errorf("bdDTLS cookie ack before Venus initiator session for %s", hex.EncodeToString(securityID))
	}
	if len(session.candidates) == 0 {
		if err := session.deriveCandidates(packet[8:108]); err != nil {
			return true, err
		}
	}
	if len(session.candidates) == 0 {
		return true, fmt.Errorf("bdDTLS cookie ack produced no key candidate")
	}
	if session.active == nil {
		active := session.candidates[0]
		session.active = &active
	}
	if session.remoteHost {
		slog.Info("experimental remote-host bddtls cookie ack received",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"security_id", hex.EncodeToString(securityID),
			"tag", hex.EncodeToString(packet[2:4]),
			"candidate_count", len(session.candidates),
			"active_candidate", session.active.Name,
		)
		return true, nil
	}
	if len(session.venusData) == 0 {
		var err error
		session.venusData, err = demonwareVenusBDDTLSPayloads(localUDPAddr(conn))
		if err != nil {
			return true, err
		}
	}
	firstInitial := len(session.initialData) == 0
	if firstInitial {
		for _, plaintext := range session.venusData[:2] {
			initialData, err := session.encryptData(plaintext)
			if err != nil {
				return true, err
			}
			session.initialData = append(session.initialData, initialData)
		}
	}
	if !firstInitial {
		slog.Info("demonware Venus duplicate bddtls cookie ack ignored",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"security_id", hex.EncodeToString(securityID),
		)
		return true, nil
	}
	for i, initialData := range session.initialData {
		if _, err := s.writePacket(conn, initialData, remote); err != nil {
			return true, err
		}
		if i+1 < len(session.initialData) {
			time.Sleep(demonwareVenusBDDTLSInitialDataGap)
		}
	}
	initialPlaintexts := []string{hex.EncodeToString(session.venusData[0]), hex.EncodeToString(session.venusData[1])}
	initialPackets := []string{hex.EncodeToString(session.initialData[0]), hex.EncodeToString(session.initialData[1])}
	slog.Info("demonware Venus inbound bddtls cookie ack received",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"security_id", hex.EncodeToString(securityID),
		"tag", hex.EncodeToString(packet[2:4]),
		"candidate_count", len(session.candidates),
		"active_candidate", session.active.Name,
		"initial_seqs", []uint32{
			binary.LittleEndian.Uint32(session.initialData[0][4:8]),
			binary.LittleEndian.Uint32(session.initialData[1][4:8]),
		},
		"initial_plaintext_hex", initialPlaintexts,
		"initial_hex", initialPackets,
	)
	return true, nil
}

// Bungie peer messages recovered from the local 2026-05-30 bdDTLS run:
// connect-request (native kind 4), join-request (kind 9), and both messages
// in one packet. They are not Demonware Init chunks. Native codec evidence:
// notes/embedded-payload-layouts.md. Endpoints are projected below.
func demonwareVenusBDDTLSPayloads(local *net.UDPAddr) ([][]byte, error) {
	if local == nil || local.IP.To4() == nil {
		return nil, fmt.Errorf("build Venus bdDTLS payloads without IPv4 listener")
	}
	endpoint := worldwire.SockAddr{PortLE: uint16(local.Port)}
	copy(endpoint.IP[:], local.IP.To4())
	control := peerprofile.VenusConnectRequest()
	control.Address.Private, control.Address.Public = endpoint, endpoint
	join := peerprofile.VenusJoinRequest()
	join.JoiningPeers[0].Address.Private = endpoint
	join.JoiningPeers[0].Address.Public = endpoint
	// Preserve the historical projection: the diagnostic second connect request
	// inside the extended packet retains its captured address.
	return [][]byte{
		worldwire.MarshalPeerPacket(true, control),
		worldwire.MarshalPeerPacket(true, join),
		worldwire.MarshalPeerPacket(true, join, peerprofile.VenusConnectRequest()),
	}, nil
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
	if s.RemoteHostJoinProfile {
		// The client initiated this transport as the joiner. Wait for its
		// compact connection/session messages after the handshake instead of
		// synthesizing client-originated requests from the host side.
		session.remoteHost = true
	}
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
	if len(packet) < 108 ||
		packet[0] != demonwareBDDTLSCookieEchoPacket ||
		packet[1] != demonwareNATDiscoveryVersion ||
		packet[8] != demonwareBDDTLSInitAckPacket ||
		packet[9] != demonwareNATDiscoveryVersion {
		return nil, false
	}

	clientTag := packet[10:12]
	securityID := packet[len(packet)-108 : len(packet)-100]
	session := s.ensureBDDTLSSession(remote, securityID)
	session.clientTag = append(session.clientTag[:0], clientTag...)
	clientPublicKey := packet[len(packet)-100:]
	if err := session.deriveCandidates(clientPublicKey); err != nil {
		slog.Warn("demonware bddtls key derivation failed",
			"remote", remote.String(),
			"security_id", hex.EncodeToString(securityID),
			"err", err,
		)
	}
	response := make([]byte, 0, 116)
	response = append(response, demonwareBDDTLSCookieAckPacket, demonwareNATDiscoveryVersion)
	response = append(response, clientTag...)
	response = append(response, 0x00, 0x00, 0x00, 0x00)
	response = append(response, session.publicKey...)
	response = append(response, securityID...)
	return response, true
}

func demonwareEchoResponse(packet []byte, requestType, responseType byte) ([]byte, bool) {
	if len(packet) < 3 || packet[0] != requestType || packet[1] != demonwareNATDiscoveryVersion || packet[2] != 0x00 {
		return nil, false
	}
	response := append([]byte(nil), packet...)
	response[0] = responseType
	return response, true
}

func (s *Server) ensureBDDTLSSession(remote *net.UDPAddr, securityID []byte) *demonwareBDDTLSSession {
	return s.ensureBDDTLSSessionWithKey(remote, securityID, nil)
}

func (s *Server) ensureBDDTLSSessionWithKey(remote *net.UDPAddr, securityID, securityKey []byte) *demonwareBDDTLSSession {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	if s.bddtlsSessions == nil {
		s.bddtlsSessions = make(map[string]*demonwareBDDTLSSession)
	}
	key := remote.String() + "/" + hex.EncodeToString(securityID)
	if session := s.bddtlsSessions[key]; session != nil {
		if len(securityKey) == 16 {
			session.securityKey = append(session.securityKey[:0], securityKey...)
		}
		return session
	}
	session := newBDDTLSSessionWithKey(securityID, securityKey)
	s.bddtlsSessions[key] = session
	return session
}

func newBDDTLSSession(securityID []byte) *demonwareBDDTLSSession {
	return newBDDTLSSessionWithKey(securityID, demonwareBDDTLSSecurityKeys[hex.EncodeToString(securityID)])
}

func newBDDTLSSessionWithKey(securityID, securityKey []byte) *demonwareBDDTLSSession {
	curve := elliptic.P224()
	privateKey := append([]byte(nil), demonwareBDDTLSServerPrivateScalar...)
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	x, y := curve.ScalarBaseMult(privateKey)
	return &demonwareBDDTLSSession{
		securityID:  append([]byte(nil), securityID...),
		securityKey: append([]byte(nil), securityKey...),
		serverTag:   append([]byte(nil), demonwareBDDTLSServerTag...),
		privateKey:  privateKey,
		publicKey:   stunwire.EncodeBDDTLSP224PublicKey(x, y),
	}
}

func (s *demonwareBDDTLSSession) deriveCandidates(clientPublicKey []byte) error {
	securityKey := s.securityKey
	if len(securityKey) != 16 {
		securityKey = demonwareBDDTLSSecurityKeys[hex.EncodeToString(s.securityID)]
	}
	if len(securityKey) != 16 {
		return fmt.Errorf("missing bdSecurityKey for %s", hex.EncodeToString(s.securityID))
	}

	x, y, err := stunwire.DecodeBDDTLSP224PublicKey(clientPublicKey)
	if err != nil {
		return err
	}
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	sharedX, _ := elliptic.P224().ScalarMult(x, y, s.privateKey)
	s.candidates = nil
	shared28 := stunwire.LeftPadBytes(sharedX.Bytes(), 28)
	cipherInput := demonwareObservedKeyHash(securityKey, shared28, []byte("cypherKeySuffix\x00"), "cipher")
	hmacInput := demonwareObservedKeyHash(securityKey, shared28, []byte("SuffixForHMACKey\x00"), "hmac")
	cipherDigest := stunwire.TigerDigest(cipherInput, false)
	hmacDigest := stunwire.TigerDigest(hmacInput, false)
	s.candidates = append(s.candidates, demonwareBDDTLSKeyCandidate{
		Name:      "shared28/nul-suffix/observed-overwrite/tiger/tiger/hmac-murmur-beblocks-letail-beout",
		CipherKey: append([]byte(nil), cipherDigest[:aes.BlockSize]...),
		HMACKey:   append([]byte(nil), hmacDigest...),
		HMACKind:  stunwire.HMACMurmurBEBlocksLETailBEOut,
		IVKind:    stunwire.IVTigerSeqLETagBE,
	})
	s.candidates = append(s.candidates, stunwire.ResearchKeyCandidates(securityKey, sharedX.Bytes(), demonwareObservedKeyHash)...)
	slog.Info("demonware bddtls key candidates derived",
		"security_id", hex.EncodeToString(s.securityID),
		"candidate_count", len(s.candidates),
	)
	return nil
}

func demonwareObservedKeyHash(securityKey, sharedSecret, suffix []byte, phase string) []byte {
	buf := make([]byte, 0x44)
	copy(buf[0:16], securityKey)
	shared28 := stunwire.LeftPadBytes(sharedSecret, 28)
	copy(buf[16:], shared28)
	// The live client's packet MAC proves these overwrite semantics. Cipher
	// derivation replaces only the suffix bytes and preserves the remaining
	// shared-secret tail. HMAC derivation first clears 24 bytes, then copies the
	// suffix, while preserving the final four shared-secret bytes.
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
		if _, err := s.writePacket(conn, response, remote); err != nil {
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
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	prefix := remote.String() + "/"
	for key, session := range s.bddtlsSessions {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			return session
		}
	}
	return nil
}

func (s *Server) findBDDTLSSessionForSecurityID(remote *net.UDPAddr, securityID []byte) *demonwareBDDTLSSession {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	return s.bddtlsSessions[remote.String()+"/"+hex.EncodeToString(securityID)]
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
	if s.active != nil {
		for _, input := range stunwire.DemonwareBDDTLSHMACInputs(packet) {
			if !bytes.Equal(packet[8:16], s.active.PacketHMAC(input)) {
				continue
			}
			block, err := aes.NewCipher(s.active.CipherKey)
			if err != nil {
				return nil, demonwareBDDTLSKeyCandidate{}, err
			}
			plainPadded := append([]byte(nil), ciphertext...)
			iv := stunwire.DemonwareBDDTLSIV(block, packet[2:4], binary.LittleEndian.Uint32(packet[4:8]), s.active.IVKind)
			cipher.NewCBCDecrypter(block, iv).CryptBlocks(plainPadded, plainPadded)
			activePlaintext := plainPadded[:plaintextLen]
			if stunwire.DemonwareBDDTLSCompactPacketScore(activePlaintext) > 0 {
				return append([]byte(nil), activePlaintext...), *s.active, nil
			}
			break
		}
	}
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
				score := demonwareBDDTLSCandidatePacketScore(candidate, plaintext)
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
	if s.remoteHost {
		return nil
	}
	if s.venusInit {
		return s.responsesForVenusClientData(seq)
	}
	if !s.initial {
		if seq < 2 {
			return nil
		}
		s.initial = true
		return [][]byte{
			demonwareBDDTLSAckPairPayload(seq-1, seq),
			demonwareBDDTLSOpenPayload(plaintext),
		}
	}
	if !s.opened {
		s.opened = true
		return [][]byte{
			demonwareBDDTLSPeerReadyPayload(seq),
			demonwareBDDTLSAckPayload(seq),
		}
	}
	return [][]byte{demonwareBDDTLSAckPayload(seq)}
}

func (s *demonwareBDDTLSSession) responsesForVenusClientData(seq uint32) [][]byte {
	if len(s.venusData) != 3 {
		return nil
	}
	if seq == 2 {
		// The initiator repeats its 48-byte Init chunk after the responder's
		// first two compact replies. This is the last locally recovered
		// initiator payload that is close enough to retail to expose the Venus
		// world and HUD. Retail sends a distinct 56-byte packet here; until its
		// plaintext is recovered, do not create an artificial state loop from
		// unrelated 196/242-byte local templates.
		return [][]byte{s.venusData[0]}
	}
	return nil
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

func demonwareBDDTLSAckPayload(seq uint32) []byte {
	out := make([]byte, 6)
	binary.LittleEndian.PutUint16(out[:2], 0x0001)
	binary.LittleEndian.PutUint32(out[2:6], seq)
	return out
}

func demonwareBDDTLSAckPairPayload(firstSeq, secondSeq uint32) []byte {
	out := make([]byte, 12)
	copy(out[:6], demonwareBDDTLSAckPayload(firstSeq))
	copy(out[6:], demonwareBDDTLSAckPayload(secondSeq))
	return out
}

func demonwareBDDTLSOpenPayload(clientPlaintext []byte) []byte {
	out := make([]byte, 48)
	copy(out[:16], demonwareBDDTLSStableToken(clientPlaintext))
	if len(clientPlaintext) >= 64 {
		copy(out[16:], clientPlaintext[32:64])
	} else if len(clientPlaintext) >= 48 {
		copy(out[16:], clientPlaintext[16:48])
	}
	return out
}

func demonwareBDDTLSPeerReadyPayload(seq uint32) []byte {
	out := make([]byte, 20)
	copy(out[:6], demonwareBDDTLSAckPayload(seq))
	binary.LittleEndian.PutUint16(out[6:8], 0x0003)
	return out
}

func demonwareBDDTLSStableToken(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:16]
}

func demonwareBDDTLSCandidatePacketScore(candidate demonwareBDDTLSKeyCandidate, packet []byte) int {
	compactScore := stunwire.DemonwareBDDTLSCompactPacketScore(packet)
	legacyScore := stunwire.DemonwareBDDTLSLegacyChunkScore(packet)
	if compactScore > 0 && (candidate.IVKind == stunwire.IVTigerSeqLETagBE || strings.Contains(candidate.Name, "/tiger/tiger/")) {
		return compactScore + legacyScore
	}
	return legacyScore
}

func (s *Server) handleDemonwareNATPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	slog.Info("demonware nat packet",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"hex", hex.EncodeToString(packet),
	)

	if len(packet) == 3 && packet[0] == demonwareIPDiscoveryPacket && packet[1] == 0x03 && packet[2] == 0x00 {
		response := stunwire.BuildDemonwareIPDiscoveryResponse(remote)
		_, err := s.writePacket(conn, response, remote)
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

	_, err := s.writePacket(source, response, remote)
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

// alternateSignonNATSourceAddr models the second-address response used by
// retail SignOn NAT probe 0x00010002. The July 28 hardware capture sends the
// request to one server address and receives the response from the adjacent
// address on the same UDP port. Restrict this derived address to loopback so a
// local preservation server never tries to claim an unrelated LAN address.
func alternateSignonNATSourceAddr(primary *net.UDPAddr) (*net.UDPAddr, bool) {
	if primary == nil || primary.Port == 0 {
		return nil, false
	}
	ip := primary.IP.To4()
	if ip == nil || !ip.IsLoopback() || ip[3] == 0xff {
		return nil, false
	}
	alternateIP := append(net.IP(nil), ip...)
	alternateIP[3]++
	return &net.UDPAddr{IP: alternateIP, Port: primary.Port}, true
}

func setReusePort(network, address string, c syscall.RawConn) error {
	var controlErr error
	if err := c.Control(func(fd uintptr) {
		if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
			controlErr = err
			return
		}
		if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, unix.SO_REUSEPORT, 1); err != nil {
			controlErr = err
			return
		}
	}); err != nil {
		return err
	}
	return controlErr
}

func (s *Server) writePacket(conn *net.UDPConn, data []byte, remote *net.UDPAddr) (int, error) {
	n, err := conn.WriteToUDP(data, remote)
	transport := "stun"
	if s.isWorldRole() {
		transport = "world_udp"
	}
	s.Metrics.Bytes(transport, "out", n)
	if err != nil {
		s.Metrics.Error(transport, "write")
	} else {
		s.Metrics.Message(transport, "out")
	}
	return n, err
}
