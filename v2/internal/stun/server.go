package stun

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"math/bits"
	"net"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/cxmcc/tiger"
	"github.com/kallsyms/d1-server/v2/internal/observability"
	"golang.org/x/sys/unix"
)

const (
	bindingRequest  = 0x0001
	bindingResponse = 0x0101
	magicCookie     = 0x2112a442
	xorMappedAddr   = 0x0020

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
var demonwarePeerProbeLongResponseSuffix = mustDecodeStaticHex("4b00000000000000000000000190e7330801f4d000be72b92a992a94873998400fa68006f941d7d900000000500000000017d0fa1f45b6db1000000008000001005ae390621082108421089c88592f958a7a65308a3b3ae0")
var demonwareVenusPeerProbeLongResponseSuffix = mustDecodeStaticHex("4800000000000000000000000190e7330801f4d000be72b92a992a94873998400fa68006f941d7d900000000500000000017d0fa1f45b6db08000000005cf3946310821084210842fc4d3de97c527a0ba45183ee30")
var demonwareRemoteHostPeerProbeLongResponseSuffix = mustDecodeStaticHex("4500000000000000000000000190e7330801f4d000be72b92a992a94873998400fa68004007002440000012100000000500000000017d0fa1f4533fe08010000090420842336269ef4be293d05d228c1f718")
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

// These are live bdConnection initiator payloads recovered from the local
// 2026-05-30 bdDTLS run. The same direction is used by the retail Venus peer:
// it sends a 48-byte Init chunk and a 196-byte state packet immediately after
// the CookieAck. Endpoint fields are projected from the live listener below.
var demonwareVenusBDDTLSControlTemplate = mustDecodeStaticHex("c4002c0000000000000c45c0a801c4040c00ff00ff000000ff00ff00006b82630ad03700000000000003000000000000")
var demonwareVenusBDDTLSStateTemplate = mustDecodeStaticHex("c90b28be720000c9530000c953b964e169ae64505b4826968097d1c93741c0a801c4040c00ff00ff000000ff00ff00006b82630ad0370000000000000300000000000000000000000000c9538036e00d6de486ad766a4a086a666be6e96869460aa92aac6aa0000000000000000000000000000000000000001fb21ce661003e9a0000000001d0137ffffe439ccc2007d340037ca0ebec0000000078000000000be87d0fa2db6d8400800005cf3946310821084210842fc4d3de97c527a0ba45183ee300")
var demonwareVenusBDDTLSExtendedStateTemplate = mustDecodeStaticHex("c90b28be720000c9530000c953b964e169ae64505b4826968097d1c93741c0a801c4040c00ff00ff000000ff00ff00006b82630ad0370000000000000300000000000000000000000000c9538036e00d6de486ad766a4a086a666be6e96869460aa92aac6aa0000000000000000000000000000000000000001fb21ce661003e9a0000000001d0137ffffe439ccc2007d340037ca0ebec0000000078000000000be87d0fa2db6d8400800005cf3946310821084210842fc4d3de97c527a0ba45183ee3880058000000000000188b81500388081801fe01fe000001fe01fe0000d704c615a06e000000000000060000000000")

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

type demonwareBDDTLSKeyCandidate struct {
	name      string
	cipherKey []byte
	hmacKey   []byte
	hmacKind  demonwareBDDTLSHMACKind
	ivKind    demonwareBDDTLSIVKind
}

type demonwareBDDTLSHMACKind int

const (
	demonwareBDDTLSHMACSHA1 demonwareBDDTLSHMACKind = iota
	demonwareBDDTLSHMACSHA256
	demonwareBDDTLSHMACMurmurBEBlocksBEOut
	demonwareBDDTLSHMACMurmurBEBlocksLEOut
	demonwareBDDTLSHMACMurmurBEBlocksLETailBEOut
	demonwareBDDTLSHMACMurmurBEBlocksLETailLEOut
	demonwareBDDTLSHMACMurmurLEBlocksBEOut
	demonwareBDDTLSHMACMurmurLEBlocksLEOut
)

type demonwareBDDTLSIVKind int

const (
	demonwareBDDTLSIVLegacyFNV demonwareBDDTLSIVKind = iota
	demonwareBDDTLSIVSeqBETagBE
	demonwareBDDTLSIVSeqBETagLE
	demonwareBDDTLSIVSeqLETagBE
	demonwareBDDTLSIVSeqLETagLE
	demonwareBDDTLSIVSeqLEMinus1TagLE
	demonwareBDDTLSIVSeqLEPlus1TagLE
	demonwareBDDTLSIVRawSeqLETagLE
	demonwareBDDTLSIVMurmurBEBlocksBEOutSeqLETagLE
	demonwareBDDTLSIVMurmurBEBlocksLEOutSeqLETagLE
	demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagLE
	demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagLE
	demonwareBDDTLSIVMurmurLEBlocksBEOutSeqLETagLE
	demonwareBDDTLSIVMurmurLEBlocksLEOutSeqLETagLE
	demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagBE
	demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagBE
	demonwareBDDTLSIVTigerSeqLETagLE
	demonwareBDDTLSIVTiger2SeqLETagLE
	demonwareBDDTLSIVTigerLaneBESeqLETagLE
	demonwareBDDTLSIVTiger2LaneBESeqLETagLE
	demonwareBDDTLSIVSHA1SeqLETagLE
	demonwareBDDTLSIVSHA256SeqLETagLE
	demonwareBDDTLSIVMD5SeqLETagLE
	demonwareBDDTLSIVTigerSeqLETagBE
	demonwareBDDTLSIVTiger2SeqLETagBE
	demonwareBDDTLSIVTigerLaneBESeqLETagBE
	demonwareBDDTLSIVTiger2LaneBESeqLETagBE
	demonwareBDDTLSIVSHA1SeqLETagBE
	demonwareBDDTLSIVSHA256SeqLETagBE
	demonwareBDDTLSIVMD5SeqLETagBE
)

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

func handlePacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	return (&Server{bddtlsSessions: make(map[string]*demonwareBDDTLSSession)}).handlePacket(conn, remote, packet)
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
	msgType := binary.BigEndian.Uint16(packet[0:2])
	msgLen := int(binary.BigEndian.Uint16(packet[2:4]))
	cookie := binary.BigEndian.Uint32(packet[4:8])
	if msgType != bindingRequest {
		return fmt.Errorf("unsupported message type 0x%04x", msgType)
	}
	if cookie != magicCookie {
		return fmt.Errorf("unsupported magic cookie 0x%08x", cookie)
	}
	if len(packet) < 20+msgLen {
		return fmt.Errorf("truncated packet: have %d want %d", len(packet), 20+msgLen)
	}

	response := make([]byte, 20, 32)
	binary.BigEndian.PutUint16(response[0:2], bindingResponse)
	binary.BigEndian.PutUint32(response[4:8], magicCookie)
	copy(response[8:20], packet[8:20])

	ip4 := remote.IP.To4()
	if ip4 != nil {
		attr := make([]byte, 12)
		binary.BigEndian.PutUint16(attr[0:2], xorMappedAddr)
		binary.BigEndian.PutUint16(attr[2:4], 8)
		attr[5] = 0x01
		binary.BigEndian.PutUint16(attr[6:8], uint16(remote.Port)^(magicCookie>>16))
		ip := binary.BigEndian.Uint32(ip4) ^ magicCookie
		binary.BigEndian.PutUint32(attr[8:12], ip)
		response = append(response, attr...)
		binary.BigEndian.PutUint16(response[2:4], uint16(len(response)-20))
	}

	_, err := s.writePacket(conn, response, remote)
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
			"active_candidate", session.active.name,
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
		"active_candidate", session.active.name,
		"initial_seqs", []uint32{
			binary.LittleEndian.Uint32(session.initialData[0][4:8]),
			binary.LittleEndian.Uint32(session.initialData[1][4:8]),
		},
		"initial_plaintext_hex", initialPlaintexts,
		"initial_hex", initialPackets,
	)
	return true, nil
}

func demonwareVenusBDDTLSPayloads(local *net.UDPAddr) ([][]byte, error) {
	if local == nil || local.IP.To4() == nil {
		return nil, fmt.Errorf("build Venus bdDTLS payloads without IPv4 listener")
	}
	endpoint := demonwareSockAddrForUDP(local)
	control := append([]byte(nil), demonwareVenusBDDTLSControlTemplate...)
	state := append([]byte(nil), demonwareVenusBDDTLSStateTemplate...)
	extended := append([]byte(nil), demonwareVenusBDDTLSExtendedStateTemplate...)
	for _, target := range []struct {
		payload []byte
		offsets []int
	}{
		{payload: control, offsets: []int{11, 29}},
		{payload: state, offsets: []int{30, 48}},
		{payload: extended, offsets: []int{30, 48}},
	} {
		for _, offset := range target.offsets {
			copy(target.payload[offset:offset+demonwareSockAddrWireLen], endpoint)
		}
	}
	return [][]byte{control, state, extended}, nil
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
	x, y := curve.ScalarBaseMult(privateKey)
	return &demonwareBDDTLSSession{
		securityID:  append([]byte(nil), securityID...),
		securityKey: append([]byte(nil), securityKey...),
		serverTag:   append([]byte(nil), demonwareBDDTLSServerTag...),
		privateKey:  privateKey,
		publicKey:   encodeBDDTLSP224PublicKey(x, y),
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

	x, y, err := decodeBDDTLSP224PublicKey(clientPublicKey)
	if err != nil {
		return err
	}
	sharedX, _ := elliptic.P224().ScalarMult(x, y, s.privateKey)
	sharedSecrets := demonwareBDDTLSSharedSecretVariants(sharedX.Bytes())
	base := make([]demonwareBDDTLSKeyCandidate, 0, 512)
	fallback := make([]demonwareBDDTLSKeyCandidate, 0, 512)
	shared28 := leftPadBytes(sharedX.Bytes(), 28)
	cipherInput := demonwareObservedKeyHash(securityKey, shared28, []byte("cypherKeySuffix\x00"), "cipher")
	hmacInput := demonwareObservedKeyHash(securityKey, shared28, []byte("SuffixForHMACKey\x00"), "hmac")
	cipherDigest := tigerDigest(cipherInput, false)
	hmacDigest := tigerDigest(hmacInput, false)
	base = append(base, demonwareBDDTLSKeyCandidate{
		name:      "shared28/nul-suffix/observed-overwrite/tiger/tiger/hmac-murmur-beblocks-letail-beout",
		cipherKey: append([]byte(nil), cipherDigest[:aes.BlockSize]...),
		hmacKey:   append([]byte(nil), hmacDigest...),
		hmacKind:  demonwareBDDTLSHMACMurmurBEBlocksLETailBEOut,
		ivKind:    demonwareBDDTLSIVTigerSeqLETagBE,
	})
	for _, sharedSecret := range sharedSecrets {
		for _, suffixes := range []struct {
			name   string
			cipher []byte
			hmac   []byte
		}{
			{name: "nul-suffix", cipher: []byte("cypherKeySuffix\x00"), hmac: []byte("SuffixForHMACKey\x00")},
			{name: "raw-suffix", cipher: []byte("cypherKeySuffix"), hmac: []byte("SuffixForHMACKey")},
		} {
			for _, kdf := range []struct {
				name string
				fn   func([]byte, []byte, []byte, string) []byte
			}{
				{name: "observed-overwrite", fn: demonwareObservedKeyHash},
				{name: "security-shared-suffix", fn: demonwareSecuritySharedSuffixHash},
				{name: "shared-security-suffix", fn: demonwareSharedSecuritySuffixHash},
				{name: "security-suffix-shared", fn: demonwareSecuritySuffixSharedHash},
				{name: "shared-suffix-security", fn: demonwareSharedSuffixSecurityHash},
			} {
				cipherDigests := kdf.fn(securityKey, sharedSecret.value, suffixes.cipher, "cipher")
				hmacDigests := kdf.fn(securityKey, sharedSecret.value, suffixes.hmac, "hmac")
				for _, cipherDigest := range demonwareDigestVariants(cipherDigests) {
					if len(cipherDigest.value) < aes.BlockSize {
						continue
					}
					for _, hmacDigest := range demonwareDigestVariants(hmacDigests) {
						candidates := demonwareBDDTLSKeyCandidates(
							sharedSecret.name+"/"+suffixes.name+"/"+kdf.name+"/"+cipherDigest.name+"/"+hmacDigest.name,
							cipherDigest.value[:aes.BlockSize],
							hmacDigest.value,
						)
						if cipherDigest.name == hmacDigest.name {
							base = append(base, candidates...)
						} else {
							fallback = append(fallback, candidates...)
						}
					}
				}
			}
		}
	}
	s.candidates = append(base, fallback...)
	slog.Info("demonware bddtls key candidates derived",
		"security_id", hex.EncodeToString(s.securityID),
		"candidate_count", len(s.candidates),
	)
	return nil
}

type demonwareNamedBytes struct {
	name  string
	value []byte
}

func demonwareBDDTLSSharedSecretVariants(secret []byte) []demonwareNamedBytes {
	padded28 := leftPadBytes(secret, 28)
	padded32 := leftPadBytes(secret, 32)
	trimmed := append([]byte(nil), secret...)
	reversed28 := reverseBytes(padded28)
	return []demonwareNamedBytes{
		{name: "shared28", value: padded28},
		{name: "shared32", value: padded32},
		{name: "shared-trim", value: trimmed},
		{name: "shared28-rev", value: reversed28},
	}
}

func demonwareDigestVariants(data []byte) []demonwareNamedBytes {
	sha256Digest := sha256.Sum256(data)
	sha1Digest := sha1.Sum(data)
	md5Digest := md5.Sum(data)
	tigerV1 := tigerDigest(data, false)
	tigerV2 := tigerDigest(data, true)
	murmurBE := murmur3x64Digest(data, binary.BigEndian, binary.BigEndian)
	murmurLE := murmur3x64Digest(data, binary.BigEndian, binary.LittleEndian)
	murmurBEBlocksLETailBEOut := murmur3x64DigestWithTail(data, binary.BigEndian, binary.LittleEndian, binary.BigEndian)
	murmurBEBlocksLETailLEOut := murmur3x64DigestWithTail(data, binary.BigEndian, binary.LittleEndian, binary.LittleEndian)
	murmurLEBlocksBEOut := murmur3x64Digest(data, binary.LittleEndian, binary.BigEndian)
	murmurLEBlocksLEOut := murmur3x64Digest(data, binary.LittleEndian, binary.LittleEndian)
	return []demonwareNamedBytes{
		{name: "sha256", value: sha256Digest[:]},
		{name: "sha1", value: sha1Digest[:]},
		{name: "md5", value: md5Digest[:]},
		{name: "tiger", value: tigerV1},
		{name: "tiger2", value: tigerV2},
		{name: "murmur-be", value: murmurBE},
		{name: "murmur-be-leout", value: murmurLE},
		{name: "murmur-beblocks-letail-beout", value: murmurBEBlocksLETailBEOut},
		{name: "murmur-beblocks-letail-leout", value: murmurBEBlocksLETailLEOut},
		{name: "murmur-le-beout", value: murmurLEBlocksBEOut},
		{name: "murmur-le", value: murmurLEBlocksLEOut},
	}
}

func demonwareBDDTLSKeyCandidates(name string, cipherKey, hmacKey []byte) []demonwareBDDTLSKeyCandidate {
	cipherCopy := append([]byte(nil), cipherKey...)
	hmacCopy := append([]byte(nil), hmacKey...)
	return []demonwareBDDTLSKeyCandidate{
		{name: name + "/hmac-sha1", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACSHA1},
		{name: name + "/hmac-sha256", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACSHA256},
		{name: name + "/hmac-murmur-beblocks-beout", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACMurmurBEBlocksBEOut},
		{name: name + "/hmac-murmur-beblocks-leout", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACMurmurBEBlocksLEOut},
		{name: name + "/hmac-murmur-beblocks-letail-beout", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACMurmurBEBlocksLETailBEOut},
		{name: name + "/hmac-murmur-beblocks-letail-leout", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACMurmurBEBlocksLETailLEOut},
		{name: name + "/hmac-murmur-leblocks-beout", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACMurmurLEBlocksBEOut},
		{name: name + "/hmac-murmur-leblocks-leout", cipherKey: cipherCopy, hmacKey: hmacCopy, hmacKind: demonwareBDDTLSHMACMurmurLEBlocksLEOut},
	}
}

func demonwareObservedKeyHash(securityKey, sharedSecret, suffix []byte, phase string) []byte {
	buf := make([]byte, 0x44)
	copy(buf[0:16], securityKey)
	shared28 := leftPadBytes(sharedSecret, 28)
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

func demonwareSecuritySharedSuffixHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, 16+len(sharedSecret)+len(suffix))
	buf = append(buf, securityKey...)
	buf = append(buf, sharedSecret...)
	buf = append(buf, suffix...)
	return buf
}

func demonwareSharedSecuritySuffixHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, len(sharedSecret)+16+len(suffix))
	buf = append(buf, sharedSecret...)
	buf = append(buf, securityKey...)
	buf = append(buf, suffix...)
	return buf
}

func demonwareSecuritySuffixSharedHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, 16+len(suffix)+len(sharedSecret))
	buf = append(buf, securityKey...)
	buf = append(buf, suffix...)
	buf = append(buf, sharedSecret...)
	return buf
}

func demonwareSharedSuffixSecurityHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, len(sharedSecret)+len(suffix)+16)
	buf = append(buf, sharedSecret...)
	buf = append(buf, suffix...)
	buf = append(buf, securityKey...)
	return buf
}

func tigerDigest(data []byte, tiger2 bool) []byte {
	h := tiger.New()
	if tiger2 {
		h = tiger.New2()
	}
	_, _ = h.Write(data)
	return h.Sum(nil)
}

func reverseBytes(data []byte) []byte {
	out := make([]byte, len(data))
	for i := range data {
		out[i] = data[len(data)-1-i]
	}
	return out
}

func murmur3x64Digest(data []byte, blockOrder binary.ByteOrder, outputOrder binary.ByteOrder) []byte {
	return murmur3x64DigestWithTail(data, blockOrder, blockOrder, outputOrder)
}

func murmur3x64DigestWithTail(data []byte, blockOrder binary.ByteOrder, tailOrder binary.ByteOrder, outputOrder binary.ByteOrder) []byte {
	h1, h2 := murmur3x64_128(data, 0, blockOrder, tailOrder)
	out := make([]byte, 16)
	outputOrder.PutUint64(out[:8], h1)
	outputOrder.PutUint64(out[8:], h2)
	return out
}

func murmur3x64_128(data []byte, seed uint32, blockOrder binary.ByteOrder, tailOrder binary.ByteOrder) (uint64, uint64) {
	const (
		c1 uint64 = 0x87c37b91114253d5
		c2 uint64 = 0x4cf5ad432745937f
	)

	h1 := uint64(seed)
	h2 := uint64(seed)
	nblocks := len(data) / 16
	for i := 0; i < nblocks; i++ {
		block := data[i*16:]
		k1 := blockOrder.Uint64(block[:8])
		k2 := blockOrder.Uint64(block[8:16])

		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1

		h1 = bits.RotateLeft64(h1, 27)
		h1 += h2
		h1 = h1*5 + 0x52dce729

		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2

		h2 = bits.RotateLeft64(h2, 31)
		h2 += h1
		h2 = h2*5 + 0x38495ab5
	}

	tail := data[nblocks*16:]
	var k1, k2 uint64
	for i, b := range tail {
		if i < 8 {
			if tailOrder == binary.BigEndian {
				k1 |= uint64(b) << uint(56-(i*8))
			} else {
				k1 |= uint64(b) << uint(i*8)
			}
			continue
		}
		j := i - 8
		if tailOrder == binary.BigEndian {
			k2 |= uint64(b) << uint(56-(j*8))
		} else {
			k2 |= uint64(b) << uint(j*8)
		}
	}
	if len(tail) > 8 {
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
	}
	if len(tail) > 0 {
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
	}

	length := uint64(len(data))
	h1 ^= length
	h2 ^= length
	h1 += h2
	h2 += h1
	h1 = murmur3fmix64(h1)
	h2 = murmur3fmix64(h2)
	h1 += h2
	h2 += h1
	return h1, h2
}

func murmur3fmix64(k uint64) uint64 {
	k ^= k >> 33
	k *= 0xff51afd7ed558ccd
	k ^= k >> 33
	k *= 0xc4ceb9fe1a85ec53
	k ^= k >> 33
	return k
}

func hmacMurmur3x64(key, input []byte, blockOrder binary.ByteOrder, tailOrder binary.ByteOrder, outputOrder binary.ByteOrder) []byte {
	if len(key) > 64 {
		key = murmur3x64DigestWithTail(key, blockOrder, tailOrder, outputOrder)
	}
	ipad := make([]byte, 64)
	opad := make([]byte, 64)
	copy(ipad, key)
	copy(opad, key)
	for i := range ipad {
		ipad[i] ^= 0x36
		opad[i] ^= 0x5c
	}
	innerInput := make([]byte, 0, len(ipad)+len(input))
	innerInput = append(innerInput, ipad...)
	innerInput = append(innerInput, input...)
	inner := murmur3x64DigestWithTail(innerInput, blockOrder, tailOrder, outputOrder)
	outerInput := make([]byte, 0, len(opad)+len(inner))
	outerInput = append(outerInput, opad...)
	outerInput = append(outerInput, inner...)
	return murmur3x64DigestWithTail(outerInput, blockOrder, tailOrder, outputOrder)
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
	if session.active == nil || (session.active.ivKind == demonwareBDDTLSIVLegacyFNV && candidate.ivKind != demonwareBDDTLSIVLegacyFNV) {
		active := candidate
		session.active = &active
	}
	slog.Info("demonware bddtls data decrypted",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"candidate", candidate.name,
		"iv", candidate.ivKind.String(),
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
			"candidate", session.active.name,
			"iv", session.active.ivKind.String(),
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
		for _, input := range demonwareBDDTLSHMACInputs(packet) {
			if !bytes.Equal(packet[8:16], s.active.packetHMAC(input)) {
				continue
			}
			block, err := aes.NewCipher(s.active.cipherKey)
			if err != nil {
				return nil, demonwareBDDTLSKeyCandidate{}, err
			}
			plainPadded := append([]byte(nil), ciphertext...)
			iv := demonwareBDDTLSIV(block, packet[2:4], binary.LittleEndian.Uint32(packet[4:8]), s.active.ivKind)
			cipher.NewCBCDecrypter(block, iv).CryptBlocks(plainPadded, plainPadded)
			activePlaintext := plainPadded[:plaintextLen]
			if demonwareBDDTLSCompactPacketScore(activePlaintext) > 0 {
				return append([]byte(nil), activePlaintext...), *s.active, nil
			}
			break
		}
	}
	for _, candidate := range s.candidates {
		for _, input := range demonwareBDDTLSHMACInputs(packet) {
			if !bytes.Equal(packet[8:16], candidate.packetHMAC(input)) {
				continue
			}
			block, err := aes.NewCipher(candidate.cipherKey)
			if err != nil {
				return nil, demonwareBDDTLSKeyCandidate{}, err
			}
			for _, ivVariant := range demonwareBDDTLSIVVariants(block, packet[2:4], binary.LittleEndian.Uint32(packet[4:8])) {
				plainPadded := append([]byte(nil), ciphertext...)
				cipher.NewCBCDecrypter(block, ivVariant.iv).CryptBlocks(plainPadded, plainPadded)
				plaintext := plainPadded[:plaintextLen]
				score := demonwareBDDTLSCandidatePacketScore(candidate, plaintext)
				if score == 0 {
					if ivVariant.kind == demonwareBDDTLSIVLegacyFNV && fallbackPlaintext == nil {
						fallbackPlaintext = append([]byte(nil), plaintext...)
						fallbackCandidate = candidate
						fallbackCandidate.ivKind = ivVariant.kind
					}
					if fallbackPlaintext == nil || len(fallbackDiagnostics) < 32 {
						fallbackDiagnostics = append(fallbackDiagnostics, demonwareBDDTLSIVDiagnostic(ivVariant.kind, plaintext))
					}
					continue
				}
				candidate.ivKind = ivVariant.kind
				if score > bestScore {
					bestScore = score
					bestPlaintext = append(bestPlaintext[:0], plaintext...)
					bestCandidate = candidate
				}
			}
		}
		if len(hmacMismatches) < 20 {
			hmacMismatches = append(hmacMismatches, candidate.name)
		}
	}
	if bestPlaintext != nil {
		return bestPlaintext, bestCandidate, nil
	}
	if fallbackPlaintext != nil {
		slog.Info("demonware bddtls legacy IV fallback",
			"candidate", fallbackCandidate.name,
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

	block, err := aes.NewCipher(s.active.cipherKey)
	if err != nil {
		return nil, err
	}
	s.sendSeq++
	paddedLen := (len(plaintext) + aes.BlockSize - 1) & -aes.BlockSize
	if paddedLen == 0 {
		paddedLen = aes.BlockSize
	}
	plainPadded := make([]byte, paddedLen)
	copy(plainPadded, plaintext)

	packet := make([]byte, 18+paddedLen)
	packet[0] = demonwareBDDTLSDataPacket
	packet[1] = demonwareNATDiscoveryVersion
	copy(packet[2:4], s.clientTag)
	binary.LittleEndian.PutUint32(packet[4:8], s.sendSeq)
	binary.LittleEndian.PutUint16(packet[16:18], uint16(len(plaintext)))

	iv := demonwareBDDTLSIV(block, packet[2:4], s.sendSeq, s.active.ivKind)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(packet[18:], plainPadded)
	copy(packet[8:16], s.active.packetHMAC(demonwareBDDTLSHMACInputWithoutTag(packet)))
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

func (c demonwareBDDTLSKeyCandidate) packetHMAC(input []byte) []byte {
	switch c.hmacKind {
	case demonwareBDDTLSHMACSHA256:
		mac := hmac.New(sha256.New, c.hmacKey)
		_, _ = mac.Write(input)
		return mac.Sum(nil)[:8]
	case demonwareBDDTLSHMACMurmurBEBlocksBEOut:
		return hmacMurmur3x64(c.hmacKey, input, binary.BigEndian, binary.BigEndian, binary.BigEndian)[:8]
	case demonwareBDDTLSHMACMurmurBEBlocksLEOut:
		return hmacMurmur3x64(c.hmacKey, input, binary.BigEndian, binary.BigEndian, binary.LittleEndian)[:8]
	case demonwareBDDTLSHMACMurmurBEBlocksLETailBEOut:
		return hmacMurmur3x64(c.hmacKey, input, binary.BigEndian, binary.LittleEndian, binary.BigEndian)[:8]
	case demonwareBDDTLSHMACMurmurBEBlocksLETailLEOut:
		return hmacMurmur3x64(c.hmacKey, input, binary.BigEndian, binary.LittleEndian, binary.LittleEndian)[:8]
	case demonwareBDDTLSHMACMurmurLEBlocksBEOut:
		return hmacMurmur3x64(c.hmacKey, input, binary.LittleEndian, binary.LittleEndian, binary.BigEndian)[:8]
	case demonwareBDDTLSHMACMurmurLEBlocksLEOut:
		return hmacMurmur3x64(c.hmacKey, input, binary.LittleEndian, binary.LittleEndian, binary.LittleEndian)[:8]
	default:
		mac := hmac.New(sha1.New, c.hmacKey)
		_, _ = mac.Write(input)
		return mac.Sum(nil)[:8]
	}
}

func demonwareBDDTLSHMACInputs(packet []byte) [][]byte {
	zeroedHMAC := append([]byte(nil), packet...)
	clear(zeroedHMAC[8:16])

	headerAndCiphertext := make([]byte, 0, len(packet)-10)
	headerAndCiphertext = append(headerAndCiphertext, packet[:8]...)
	headerAndCiphertext = append(headerAndCiphertext, packet[18:]...)
	return [][]byte{demonwareBDDTLSHMACInputWithoutTag(packet), zeroedHMAC, headerAndCiphertext}
}

func demonwareBDDTLSHMACInputWithoutTag(packet []byte) []byte {
	withoutHMAC := make([]byte, 0, len(packet)-8)
	withoutHMAC = append(withoutHMAC, packet[:8]...)
	withoutHMAC = append(withoutHMAC, packet[16:]...)
	return withoutHMAC
}

type demonwareBDDTLSIVVariant struct {
	kind demonwareBDDTLSIVKind
	iv   []byte
}

func demonwareBDDTLSIVVariants(block cipher.Block, tag []byte, seq uint32) []demonwareBDDTLSIVVariant {
	return []demonwareBDDTLSIVVariant{
		{kind: demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagLE)},
		{kind: demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagLE)},
		{kind: demonwareBDDTLSIVMurmurBEBlocksBEOutSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurBEBlocksBEOutSeqLETagLE)},
		{kind: demonwareBDDTLSIVMurmurBEBlocksLEOutSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurBEBlocksLEOutSeqLETagLE)},
		{kind: demonwareBDDTLSIVMurmurLEBlocksBEOutSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurLEBlocksBEOutSeqLETagLE)},
		{kind: demonwareBDDTLSIVMurmurLEBlocksLEOutSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurLEBlocksLEOutSeqLETagLE)},
		{kind: demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagBE)},
		{kind: demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagBE)},
		{kind: demonwareBDDTLSIVTigerSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTigerSeqLETagLE)},
		{kind: demonwareBDDTLSIVTiger2SeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTiger2SeqLETagLE)},
		{kind: demonwareBDDTLSIVTigerLaneBESeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTigerLaneBESeqLETagLE)},
		{kind: demonwareBDDTLSIVTiger2LaneBESeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTiger2LaneBESeqLETagLE)},
		{kind: demonwareBDDTLSIVSHA1SeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSHA1SeqLETagLE)},
		{kind: demonwareBDDTLSIVSHA256SeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSHA256SeqLETagLE)},
		{kind: demonwareBDDTLSIVMD5SeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMD5SeqLETagLE)},
		{kind: demonwareBDDTLSIVTigerSeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTigerSeqLETagBE)},
		{kind: demonwareBDDTLSIVTiger2SeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTiger2SeqLETagBE)},
		{kind: demonwareBDDTLSIVTigerLaneBESeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTigerLaneBESeqLETagBE)},
		{kind: demonwareBDDTLSIVTiger2LaneBESeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVTiger2LaneBESeqLETagBE)},
		{kind: demonwareBDDTLSIVSHA1SeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSHA1SeqLETagBE)},
		{kind: demonwareBDDTLSIVSHA256SeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSHA256SeqLETagBE)},
		{kind: demonwareBDDTLSIVMD5SeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVMD5SeqLETagBE)},
		{kind: demonwareBDDTLSIVSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSeqLETagLE)},
		{kind: demonwareBDDTLSIVSeqLEMinus1TagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSeqLEMinus1TagLE)},
		{kind: demonwareBDDTLSIVSeqLEPlus1TagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSeqLEPlus1TagLE)},
		{kind: demonwareBDDTLSIVSeqBETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSeqBETagBE)},
		{kind: demonwareBDDTLSIVSeqBETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSeqBETagLE)},
		{kind: demonwareBDDTLSIVSeqLETagBE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVSeqLETagBE)},
		{kind: demonwareBDDTLSIVRawSeqLETagLE, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVRawSeqLETagLE)},
		{kind: demonwareBDDTLSIVLegacyFNV, iv: demonwareBDDTLSIV(block, tag, seq, demonwareBDDTLSIVLegacyFNV)},
	}
}

func demonwareBDDTLSIV(block cipher.Block, tag []byte, seq uint32, kind demonwareBDDTLSIVKind) []byte {
	ivSeed := make([]byte, aes.BlockSize)
	switch kind {
	case demonwareBDDTLSIVMurmurBEBlocksBEOutSeqLETagLE:
		return demonwareBDDTLSMurmurIVSeed(tag, seq, binary.BigEndian, binary.BigEndian, binary.BigEndian)
	case demonwareBDDTLSIVMurmurBEBlocksLEOutSeqLETagLE:
		return demonwareBDDTLSMurmurIVSeed(tag, seq, binary.BigEndian, binary.BigEndian, binary.LittleEndian)
	case demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagLE:
		return demonwareBDDTLSMurmurIVSeed(tag, seq, binary.BigEndian, binary.LittleEndian, binary.BigEndian)
	case demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagLE:
		return demonwareBDDTLSMurmurIVSeed(tag, seq, binary.BigEndian, binary.LittleEndian, binary.LittleEndian)
	case demonwareBDDTLSIVMurmurLEBlocksBEOutSeqLETagLE:
		return demonwareBDDTLSMurmurIVSeed(tag, seq, binary.LittleEndian, binary.LittleEndian, binary.BigEndian)
	case demonwareBDDTLSIVMurmurLEBlocksLEOutSeqLETagLE:
		return demonwareBDDTLSMurmurIVSeed(tag, seq, binary.LittleEndian, binary.LittleEndian, binary.LittleEndian)
	case demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagBE:
		return demonwareBDDTLSMurmurIVSeedWithTagOrder(tag, seq, false, binary.BigEndian, binary.LittleEndian, binary.BigEndian)
	case demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagBE:
		return demonwareBDDTLSMurmurIVSeedWithTagOrder(tag, seq, false, binary.BigEndian, binary.LittleEndian, binary.LittleEndian)
	case demonwareBDDTLSIVTigerSeqLETagLE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, true, func(seed []byte) []byte {
			return tigerDigest(seed, false)
		})
	case demonwareBDDTLSIVTiger2SeqLETagLE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, true, func(seed []byte) []byte {
			return tigerDigest(seed, true)
		})
	case demonwareBDDTLSIVTigerLaneBESeqLETagLE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, true, func(seed []byte) []byte {
			return reverseDigestLanes(tigerDigest(seed, false), 8)
		})
	case demonwareBDDTLSIVTiger2LaneBESeqLETagLE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, true, func(seed []byte) []byte {
			return reverseDigestLanes(tigerDigest(seed, true), 8)
		})
	case demonwareBDDTLSIVSHA1SeqLETagLE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, true, func(seed []byte) []byte {
			sum := sha1.Sum(seed)
			return sum[:]
		})
	case demonwareBDDTLSIVSHA256SeqLETagLE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, true, func(seed []byte) []byte {
			sum := sha256.Sum256(seed)
			return sum[:]
		})
	case demonwareBDDTLSIVMD5SeqLETagLE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, true, func(seed []byte) []byte {
			sum := md5.Sum(seed)
			return sum[:]
		})
	case demonwareBDDTLSIVTigerSeqLETagBE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, false, func(seed []byte) []byte {
			return tigerDigest(seed, false)
		})
	case demonwareBDDTLSIVTiger2SeqLETagBE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, false, func(seed []byte) []byte {
			return tigerDigest(seed, true)
		})
	case demonwareBDDTLSIVTigerLaneBESeqLETagBE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, false, func(seed []byte) []byte {
			return reverseDigestLanes(tigerDigest(seed, false), 8)
		})
	case demonwareBDDTLSIVTiger2LaneBESeqLETagBE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, false, func(seed []byte) []byte {
			return reverseDigestLanes(tigerDigest(seed, true), 8)
		})
	case demonwareBDDTLSIVSHA1SeqLETagBE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, false, func(seed []byte) []byte {
			sum := sha1.Sum(seed)
			return sum[:]
		})
	case demonwareBDDTLSIVSHA256SeqLETagBE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, false, func(seed []byte) []byte {
			sum := sha256.Sum256(seed)
			return sum[:]
		})
	case demonwareBDDTLSIVMD5SeqLETagBE:
		return demonwareBDDTLSDigestIVSeed(tag, seq, false, func(seed []byte) []byte {
			sum := md5.Sum(seed)
			return sum[:]
		})
	case demonwareBDDTLSIVSeqBETagBE:
		binary.BigEndian.PutUint32(ivSeed[:4], seq)
		copy(ivSeed[4:6], tag)
	case demonwareBDDTLSIVSeqBETagLE:
		binary.BigEndian.PutUint32(ivSeed[:4], seq)
		ivSeed[4] = tag[1]
		ivSeed[5] = tag[0]
	case demonwareBDDTLSIVSeqLETagBE:
		binary.LittleEndian.PutUint32(ivSeed[:4], seq)
		copy(ivSeed[4:6], tag)
	case demonwareBDDTLSIVSeqLETagLE:
		binary.LittleEndian.PutUint32(ivSeed[:4], seq)
		ivSeed[4] = tag[1]
		ivSeed[5] = tag[0]
	case demonwareBDDTLSIVSeqLEMinus1TagLE:
		binary.LittleEndian.PutUint32(ivSeed[:4], seq-1)
		ivSeed[4] = tag[1]
		ivSeed[5] = tag[0]
	case demonwareBDDTLSIVSeqLEPlus1TagLE:
		binary.LittleEndian.PutUint32(ivSeed[:4], seq+1)
		ivSeed[4] = tag[1]
		ivSeed[5] = tag[0]
	case demonwareBDDTLSIVRawSeqLETagLE:
		binary.LittleEndian.PutUint32(ivSeed[:4], seq)
		ivSeed[4] = tag[1]
		ivSeed[5] = tag[0]
		return ivSeed
	default:
		seqBytes := make([]byte, 4)
		binary.BigEndian.PutUint32(seqBytes, seq)
		hashedSeq := fnv1a32(seqBytes)
		binary.LittleEndian.PutUint32(ivSeed[:4], hashedSeq)
		ivSeed[4] = tag[1]
		ivSeed[5] = tag[0]
	}
	out := make([]byte, aes.BlockSize)
	block.Encrypt(out, ivSeed)
	return out
}

func demonwareBDDTLSMurmurIVSeed(tag []byte, seq uint32, blockOrder, tailOrder, outputOrder binary.ByteOrder) []byte {
	return demonwareBDDTLSMurmurIVSeedWithTagOrder(tag, seq, true, blockOrder, tailOrder, outputOrder)
}

func demonwareBDDTLSMurmurIVSeedWithTagOrder(tag []byte, seq uint32, reverseTag bool, blockOrder, tailOrder, outputOrder binary.ByteOrder) []byte {
	seed := make([]byte, 6)
	binary.LittleEndian.PutUint32(seed[:4], seq)
	if reverseTag {
		seed[4] = tag[1]
		seed[5] = tag[0]
	} else {
		copy(seed[4:6], tag)
	}
	return murmur3x64DigestWithTail(seed, blockOrder, tailOrder, outputOrder)
}

func demonwareBDDTLSDigestIVSeed(tag []byte, seq uint32, reverseTag bool, digest func([]byte) []byte) []byte {
	seed := make([]byte, 6)
	binary.LittleEndian.PutUint32(seed[:4], seq)
	if reverseTag {
		seed[4] = tag[1]
		seed[5] = tag[0]
	} else {
		copy(seed[4:6], tag)
	}
	sum := digest(seed)
	return append([]byte(nil), sum[:aes.BlockSize]...)
}

func reverseDigestLanes(data []byte, laneSize int) []byte {
	out := append([]byte(nil), data...)
	for start := 0; start+laneSize <= len(out); start += laneSize {
		for left, right := start, start+laneSize-1; left < right; left, right = left+1, right-1 {
			out[left], out[right] = out[right], out[left]
		}
	}
	return out
}

func (k demonwareBDDTLSIVKind) String() string {
	switch k {
	case demonwareBDDTLSIVMurmurBEBlocksBEOutSeqLETagLE:
		return "murmur-beblocks-beout-seq-le/tag-le"
	case demonwareBDDTLSIVMurmurBEBlocksLEOutSeqLETagLE:
		return "murmur-beblocks-leout-seq-le/tag-le"
	case demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagLE:
		return "murmur-beblocks-letail-beout-seq-le/tag-le"
	case demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagLE:
		return "murmur-beblocks-letail-leout-seq-le/tag-le"
	case demonwareBDDTLSIVMurmurLEBlocksBEOutSeqLETagLE:
		return "murmur-leblocks-beout-seq-le/tag-le"
	case demonwareBDDTLSIVMurmurLEBlocksLEOutSeqLETagLE:
		return "murmur-leblocks-leout-seq-le/tag-le"
	case demonwareBDDTLSIVMurmurBEBlocksLETailBEOutSeqLETagBE:
		return "murmur-beblocks-letail-beout-seq-le/tag-be"
	case demonwareBDDTLSIVMurmurBEBlocksLETailLEOutSeqLETagBE:
		return "murmur-beblocks-letail-leout-seq-le/tag-be"
	case demonwareBDDTLSIVTigerSeqLETagLE:
		return "tiger-seq-le/tag-le"
	case demonwareBDDTLSIVTiger2SeqLETagLE:
		return "tiger2-seq-le/tag-le"
	case demonwareBDDTLSIVTigerLaneBESeqLETagLE:
		return "tiger-lanebe-seq-le/tag-le"
	case demonwareBDDTLSIVTiger2LaneBESeqLETagLE:
		return "tiger2-lanebe-seq-le/tag-le"
	case demonwareBDDTLSIVSHA1SeqLETagLE:
		return "sha1-seq-le/tag-le"
	case demonwareBDDTLSIVSHA256SeqLETagLE:
		return "sha256-seq-le/tag-le"
	case demonwareBDDTLSIVMD5SeqLETagLE:
		return "md5-seq-le/tag-le"
	case demonwareBDDTLSIVTigerSeqLETagBE:
		return "tiger-seq-le/tag-be"
	case demonwareBDDTLSIVTiger2SeqLETagBE:
		return "tiger2-seq-le/tag-be"
	case demonwareBDDTLSIVTigerLaneBESeqLETagBE:
		return "tiger-lanebe-seq-le/tag-be"
	case demonwareBDDTLSIVTiger2LaneBESeqLETagBE:
		return "tiger2-lanebe-seq-le/tag-be"
	case demonwareBDDTLSIVSHA1SeqLETagBE:
		return "sha1-seq-le/tag-be"
	case demonwareBDDTLSIVSHA256SeqLETagBE:
		return "sha256-seq-le/tag-be"
	case demonwareBDDTLSIVMD5SeqLETagBE:
		return "md5-seq-le/tag-be"
	case demonwareBDDTLSIVSeqBETagBE:
		return "seq-be/tag-be"
	case demonwareBDDTLSIVSeqBETagLE:
		return "seq-be/tag-le"
	case demonwareBDDTLSIVSeqLETagBE:
		return "seq-le/tag-be"
	case demonwareBDDTLSIVSeqLETagLE:
		return "seq-le/tag-le"
	case demonwareBDDTLSIVSeqLEMinus1TagLE:
		return "seq-le-minus1/tag-le"
	case demonwareBDDTLSIVSeqLEPlus1TagLE:
		return "seq-le-plus1/tag-le"
	case demonwareBDDTLSIVRawSeqLETagLE:
		return "raw-seq-le/tag-le"
	default:
		return "legacy-fnv"
	}
}

func looksLikeDemonwareBDPacket(packet []byte) bool {
	return demonwareBDDTLSPacketScore(packet) > 0
}

func demonwareBDDTLSCandidatePacketScore(candidate demonwareBDDTLSKeyCandidate, packet []byte) int {
	compactScore := demonwareBDDTLSCompactPacketScore(packet)
	legacyScore := demonwareBDDTLSLegacyChunkScore(packet)
	if compactScore > 0 && (candidate.ivKind == demonwareBDDTLSIVTigerSeqLETagBE || strings.Contains(candidate.name, "/tiger/tiger/")) {
		return compactScore + legacyScore
	}
	return legacyScore
}

func demonwareBDDTLSPacketScore(packet []byte) int {
	return demonwareBDDTLSCompactPacketScore(packet) + demonwareBDDTLSLegacyChunkScore(packet)
}

func demonwareBDDTLSCompactPacketScore(packet []byte) int {
	if len(packet) < 6 {
		return 0
	}

	score := 0
	// Retail bdConnection payloads seen after the Tower launch are not the
	// simple 0x0001 ACK chunks we initially guessed; valid client payloads
	// repeatedly start with compact 0xc* control bytes such as c4/c8/c9/cc.
	if packet[0]&0xf0 == 0xc0 {
		score += 100
		switch packet[0] {
		case 0xc4, 0xc8, 0xc9, 0xcc:
			score += 50
		}
		if len(packet) >= 3 {
			beLen := int(binary.BigEndian.Uint16(packet[1:3]))
			if beLen > 0 && beLen <= len(packet) {
				score += 20
			}
			if beLen+4 == len(packet) {
				score += 30
			}
		}
	}
	return score
}

func demonwareBDDTLSLegacyChunkScore(packet []byte) int {
	if len(packet) < 6 {
		return 0
	}

	score := 0
	encryptedLen := int(binary.LittleEndian.Uint16(packet[:2]))
	if encryptedLen <= len(packet) {
		score += 20
		if len(packet) == 6 {
			score += 20
		}
		if len(packet) > 6 && packet[6] < 0x0f {
			score += 20
		}
	}
	return score
}

func demonwareBDDTLSIVDiagnostic(kind demonwareBDDTLSIVKind, plaintext []byte) string {
	headLen := min(len(plaintext), aes.BlockSize)
	encryptedLen := -1
	chunkType := -1
	if len(plaintext) >= 2 {
		encryptedLen = int(binary.LittleEndian.Uint16(plaintext[:2]))
	}
	if len(plaintext) > 6 {
		chunkType = int(plaintext[6])
	}
	return fmt.Sprintf("%s:head=%s encrypted_len=%d chunk=%d score=%d",
		kind.String(),
		hex.EncodeToString(plaintext[:headLen]),
		encryptedLen,
		chunkType,
		demonwareBDDTLSPacketScore(plaintext),
	)
}

func demonwareBDDTLSLegacyIV(block cipher.Block, tag []byte, seq uint32) []byte {
	seqBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(seqBytes, seq)
	hashedSeq := fnv1a32(seqBytes)
	ivSeed := make([]byte, aes.BlockSize)
	binary.LittleEndian.PutUint32(ivSeed[:4], hashedSeq)
	ivSeed[4] = tag[1]
	ivSeed[5] = tag[0]
	out := make([]byte, aes.BlockSize)
	block.Encrypt(out, ivSeed)
	return out
}

func fnv1a32(data []byte) uint32 {
	h := uint32(0x811c9dc5)
	for _, b := range data {
		h = h*0x1000193 ^ uint32(b)
	}
	return h
}

func encodeBDDTLSP224PublicKey(x, y *big.Int) []byte {
	encodedX := encodePositiveInteger(x, 28)
	encodedY := encodePositiveInteger(y, 28)
	body := []byte{
		0x03, 0x02, 0x07, 0x00,
		0x02, 0x01, 0x1c,
		0x02, byte(len(encodedX)),
	}
	body = append(body, encodedX...)
	body = append(body, 0x02, byte(len(encodedY)))
	body = append(body, encodedY...)
	out := []byte{0x30, byte(len(body))}
	out = append(out, body...)
	for len(out) < 100 {
		out = append(out, 0)
	}
	return out[:100]
}

func encodePositiveInteger(v *big.Int, width int) []byte {
	b := leftPadBytes(v.Bytes(), width)
	if len(b) > 0 && b[0]&0x80 != 0 {
		return append([]byte{0}, b...)
	}
	return b
}

func decodeBDDTLSP224PublicKey(data []byte) (*big.Int, *big.Int, error) {
	der := bytes.TrimRight(data, "\x00")
	if len(der) < 13 || der[0] != 0x30 || int(der[1])+2 > len(der) {
		return nil, nil, fmt.Errorf("invalid P-224 public key envelope")
	}
	der = der[:int(der[1])+2]
	pos := 2
	expectedPrefix := []byte{0x03, 0x02, 0x07, 0x00, 0x02, 0x01, 0x1c}
	if len(der) < pos+len(expectedPrefix) || !bytes.Equal(der[pos:pos+len(expectedPrefix)], expectedPrefix) {
		return nil, nil, fmt.Errorf("invalid P-224 public key prefix")
	}
	pos += len(expectedPrefix)
	x, next, err := decodeBDDTLSInteger(der, pos)
	if err != nil {
		return nil, nil, fmt.Errorf("decode P-224 x: %w", err)
	}
	y, next, err := decodeBDDTLSInteger(der, next)
	if err != nil {
		return nil, nil, fmt.Errorf("decode P-224 y: %w", err)
	}
	if next != len(der) {
		return nil, nil, fmt.Errorf("trailing P-224 key data: %d bytes", len(der)-next)
	}
	if !elliptic.P224().IsOnCurve(x, y) {
		return nil, nil, fmt.Errorf("P-224 public key is not on curve")
	}
	return x, y, nil
}

func decodeBDDTLSInteger(data []byte, pos int) (*big.Int, int, error) {
	if pos+2 > len(data) || data[pos] != 0x02 {
		return nil, pos, fmt.Errorf("missing INTEGER tag at %d", pos)
	}
	ln := int(data[pos+1])
	pos += 2
	if ln == 0 || pos+ln > len(data) {
		return nil, pos, fmt.Errorf("invalid INTEGER length %d", ln)
	}
	value := data[pos : pos+ln]
	if len(value) > 1 && value[0] == 0 {
		value = value[1:]
	}
	return new(big.Int).SetBytes(value), pos + ln, nil
}

func leftPadBytes(data []byte, width int) []byte {
	if len(data) >= width {
		return append([]byte(nil), data[len(data)-width:]...)
	}
	out := make([]byte, width)
	copy(out[width-len(data):], data)
	return out
}

func handleDemonwareNATPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	return (&Server{}).handleDemonwareNATPacket(conn, remote, packet)
}
func (s *Server) handleDemonwareNATPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	slog.Info("demonware nat packet",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"hex", hex.EncodeToString(packet),
	)

	if len(packet) == 3 && packet[0] == demonwareIPDiscoveryPacket && packet[1] == 0x03 && packet[2] == 0x00 {
		response := buildDemonwareIPDiscoveryResponse(remote)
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

	response := buildDemonwareNATDiscoveryResponse(remote, local)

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

func buildDemonwareNATDiscoveryResponse(mapped, server *net.UDPAddr) []byte {
	response := make([]byte, 0, 3+(demonwareSockAddrWireLen*2))
	response = append(response, demonwareNATDiscoveryResponse, demonwareNATDiscoveryVersion, 0x00)
	response = appendDemonwareSockAddr(response, mapped)
	response = appendDemonwareSockAddr(response, server)
	return response
}

func buildDemonwareIPDiscoveryResponse(mapped *net.UDPAddr) []byte {
	response := make([]byte, 0, 3+demonwareSockAddrWireLen)
	response = append(response, demonwareIPDiscoveryPacket, demonwareIPDiscoveryVersion, 0x00)
	response = appendDemonwareSockAddr(response, mapped)
	return response
}

func appendDemonwareSockAddr(dst []byte, addr *net.UDPAddr) []byte {
	ip4 := addr.IP.To4()
	if ip4 == nil {
		ip4 = net.IPv4(127, 0, 0, 1)
	}

	dst = append(dst, ip4...)
	port := addr.Port
	dst = append(dst, byte(port), byte(port>>8))
	return dst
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
