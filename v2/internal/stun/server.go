package stun

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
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

type Server struct {
	WorldHost             *worldhost.Identity
	WorldHosts            *worldhost.Directory
	Metrics               *observability.Metrics
	SignonAlternateIP     net.IP
	Addr                  string
	Role                  string
	VenusPeerProbeProfile bool
	RemoteHostJoinProfile bool
	VenusPeerSetups       <-chan VenusPeerSetup

	bddtlsMu        sync.Mutex
	bddtlsSessions  map[string]*demonwareBDDTLSSession
	peerConnections peerprofile.ConnectionAllocator
}

// VenusPeerSetup is the live client transport advertised to the Director.
// The successful retail Venus branch has another peer initiate traversal and
// bdDTLS toward this record, so the world UDP listener consumes it directly.
type VenusPeerSetup struct {
	worldhost.PeerAdmission
}

type demonwareBDDTLSSession struct {
	mu                    sync.Mutex // Protects mutable handshake, key and sequence state.
	securityID            []byte
	securityKey           []byte
	clientTag             []byte
	serverTag             []byte
	privateKey            []byte
	publicKey             []byte
	keys                  *stunwire.BDDTLSKeys
	challenge             *bddtlsChallenge
	acceptedPublicKey     []byte
	commonAddress         stunwire.CommonAddress
	handshakeState        bddtlsHandshakeState
	handshakeRunning      bool
	handshakePacket       []byte
	handshakeProgress     chan struct{}
	transportEpoch        uint64
	sendSeq               uint32
	venusInit             bool
	peerAttempt           *peerConnectionAttempt
	peerGenerationCounter uint32
	remoteHost            bool
	retired               bool
	admissionContext      context.Context
	remote                *net.UDPAddr
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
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
	if s.VenusPeerSetups != nil {
		go s.serveVenusPeerSetups(ctx, conn)
	}
	go s.servePeerPump(ctx, conn)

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
			if !setup.Current() {
				continue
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
	if !setup.Current() {
		return context.Canceled
	}
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(setup.Context, cancel)
	defer stop()
	defer cancel()
	destination := setup.PeerRecord
	var err error
	endpoint := destination.Address.Private
	if endpoint.IP == ([4]byte{}) || endpoint.PortLE == 0 {
		endpoint = destination.Address.Public
	}
	if endpoint.IP == ([4]byte{}) || endpoint.PortLE == 0 {
		return fmt.Errorf("live peer record has no destination endpoint")
	}
	remote := &net.UDPAddr{IP: net.IP(endpoint.IP[:]), Port: int(endpoint.PortLE)}
	securityID := destination.SecurityID[:]
	session := s.ensureBDDTLSSessionWithKey(remote, securityID, destination.SecurityKey[:], setup.Context)
	if session == nil {
		return fmt.Errorf("bdDTLS session tag space exhausted")
	}
	session.mu.Lock()
	if session.peerAttempt == nil {
		session.peerAttempt, err = newPeerConnectionAttempt(setup.Host, destination, &s.peerConnections, &session.peerGenerationCounter)
		if err != nil {
			session.mu.Unlock()
			return err
		}
	}
	session.venusInit = true
	initiatorTag := append([]byte(nil), session.serverTag...)
	attempt := session.peerAttempt
	session.mu.Unlock()

	// Introduction is current endpoint discovery. QoS probes (0x28) measure
	// quality independently; their captured spacing is not a DTLS prerequisite.
	introduction := stunwire.PeerIntroduction{Private: attempt.connection.Address.Private, Public: attempt.connection.Address.Public}
	if _, err := rand.Read(introduction.Unknown03[:]); err != nil {
		return err
	}
	if _, err := s.writePacket(conn, introduction.Marshal(), remote); err != nil {
		return err
	}
	return s.runBDDTLSHandshake(ctx, conn, remote, session, demonwareBDDTLSInitRequest(initiatorTag, securityID))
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
	return stunwire.EchoResponse(packet, demonwareNATTraversalRequestPacket, demonwareNATTraversalResponsePacket)
}

func demonwarePeerIntroResponse(packet []byte) ([]byte, bool) {
	return stunwire.EchoResponse(packet, demonwarePeerIntroRequestPacket, demonwarePeerIntroResponsePacket)
}

func demonwarePeerProbeResponse(packet []byte) ([]byte, bool) {
	return demonwarePeerProbeResponseWithSuffix(packet, nil)
}

func (s *Server) demonwarePeerProbeResponse(packet []byte) ([]byte, bool) {
	var suffix []byte
	if s != nil && s.WorldHosts != nil {
		if len(packet) != 18 {
			return nil, false
		}
		owner := s.WorldHosts.LookupProbe([4]byte(packet[13:17]))
		if owner == nil || owner.Context.Err() != nil {
			return nil, false
		}
		suffix = owner.Identity.Advertisement().Probe().Marshal()
	} else if s != nil && s.WorldHost != nil {
		if len(packet) != 18 || !bytes.Equal(packet[13:17], s.WorldHost.Record.SecurityID[:4]) {
			return nil, false
		}
		suffix = s.WorldHost.Advertisement().Probe().Marshal()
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
	if packet[17] == 0x01 && len(longSuffix) != 0 {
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
	request := stunwire.Init{}
	copy(request.InitTag[:], tag)
	copy(request.SecurityID[:], securityID)
	return request.Marshal()
}

func (s *Server) handleDemonwareBDDTLSInitAck(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) (bool, error) {
	ack, err := stunwire.ParseInitAck(packet)
	if err != nil {
		return false, nil
	}
	securityID := ack.SecurityID[:]
	session := s.findBDDTLSSessionForSecurityID(remote, securityID)
	if session == nil {
		return true, fmt.Errorf("bdDTLS init ack before Venus initiator session for %s", hex.EncodeToString(securityID))
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return true, nil
	}
	if !session.venusInit || !bytes.Equal(ack.ReplyTag[:], session.serverTag) {
		return true, fmt.Errorf("bdDTLS init ack for wrong initiator tag %x", packet[2:4])
	}
	if session.handshakeState != bddtlsInitSent {
		return true, nil
	}
	// The responder tag at 28:30 is the tag used by initiator-to-client data.
	session.clientTag = append(session.clientTag[:0], ack.InitTag[:]...)
	address := session.commonAddress
	if session.peerAttempt != nil {
		address = stunwire.CommonAddressFromPeerAddress(session.peerAttempt.connection.Address)
	} else {
		local := localUDPAddr(conn)
		copy(address.Local[0].IP[:], local.IP.To4())
		address.Local[0].PortLE = uint16(local.Port)
		address.Public = address.Local[0]
	}
	echo := stunwire.MarshalCookieEcho(ack, address, session.publicKey)
	if len(echo) == 0 {
		return true, fmt.Errorf("build bdDTLS cookie echo")
	}
	session.handshakePacket = append(session.handshakePacket[:0], echo...)
	session.handshakeState = bddtlsEchoSent
	session.notifyHandshakeProgress()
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

func (s *Server) handleDemonwareBDDTLSCookieAck(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) (bool, error) {
	ack, err := stunwire.ParseCookieAck(packet)
	if err != nil {
		return false, nil
	}
	securityID := ack.SecurityID[:]
	session := s.findBDDTLSSessionForSecurityID(remote, securityID)
	if session == nil {
		return true, fmt.Errorf("bdDTLS cookie ack before Venus initiator session for %s", hex.EncodeToString(securityID))
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return true, nil
	}
	if !bytes.Equal(ack.ReplyTag[:], session.serverTag) {
		return true, fmt.Errorf("bdDTLS cookie ack for wrong tag %x", ack.ReplyTag[:])
	}
	if session.handshakeState == bddtlsEstablished {
		return true, nil
	}
	if session.handshakeState != bddtlsEchoSent {
		return true, fmt.Errorf("bdDTLS cookie ack before cookie echo")
	}
	if session.keys == nil {
		if err := session.deriveKeys(ack.PublicKey[:]); err != nil {
			return true, err
		}
	}
	session.handshakeState = bddtlsEstablished
	session.notifyHandshakeProgress()
	if session.remoteHost {
		slog.Info("experimental remote-host bddtls cookie ack received",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"security_id", hex.EncodeToString(securityID),
			"tag", hex.EncodeToString(ack.ReplyTag[:]),
		)
		return true, nil
	}
	plaintexts, err := session.peerAttempt.initialPayloads(int64(s.peerConnections.NowMillis()))
	if err != nil {
		return true, err
	}
	for _, plaintext := range plaintexts {
		packet, err := session.encryptData(plaintext)
		if err != nil {
			return true, err
		}
		if _, err = s.writePacket(conn, packet, remote); err != nil {
			return true, err
		}
	}
	return true, nil
}

func (s *Server) demonwareBDDTLSInitAckResponse(remote *net.UDPAddr, packet []byte) ([]byte, bool) {
	if remote == nil || remote.IP.To4() == nil || remote.Port < 1 || remote.Port > 65535 {
		return nil, false
	}
	request, err := stunwire.ParseInit(packet)
	if err != nil {
		return nil, false
	}
	clientTag, securityID := request.InitTag[:], request.SecurityID[:]
	session := s.ensureBDDTLSSession(remote, securityID)
	if session == nil {
		return nil, false
	}
	return s.issueBDDTLSChallenge(session, remote, clientTag, time.Now())
}

func (s *Server) demonwareBDDTLSCookieAckResponse(remote *net.UDPAddr, packet []byte) ([]byte, bool) {
	fields, ok := stunwire.ParseCookieEcho(packet)
	if !ok {
		return nil, false
	}
	session := s.findBDDTLSSessionForSecurityID(remote, fields.SecurityID[:])
	if session == nil {
		return nil, false
	}
	return s.acceptBDDTLSChallenge(session, remote, fields, time.Now())
}

func (s *Server) ensureBDDTLSSession(remote *net.UDPAddr, securityID []byte) *demonwareBDDTLSSession {
	var key []byte
	var owner *worldhost.Owner
	var identity *worldhost.Identity
	if s.WorldHosts != nil && len(securityID) == 8 {
		owner = s.WorldHosts.Lookup([8]byte(securityID))
		if owner != nil {
			key = owner.Identity.Record.SecurityKey[:]
			identity = owner.Identity
		}
	} else if s.WorldHost != nil && bytes.Equal(securityID, s.WorldHost.Record.SecurityID[:]) {
		key = s.WorldHost.Record.SecurityKey[:]
		identity = s.WorldHost
	}
	var ownerContext context.Context
	if owner != nil {
		ownerContext = owner.Context
	}
	session := s.ensureBDDTLSSessionWithKey(remote, securityID, key, ownerContext)
	if session != nil && identity != nil {
		session.mu.Lock()
		if session.peerAttempt == nil {
			// Incoming admission shares the owner's allocator, but does not
			// invent an outgoing world join or player identity.
			session.peerAttempt = &peerConnectionAttempt{connection: s.peerConnections.Next(&session.peerGenerationCounter, identity.Record.Address)}
		}
		session.mu.Unlock()
	}
	return session
}

func (s *Server) ensureBDDTLSSessionWithKey(remote *net.UDPAddr, securityID, securityKey []byte, ownerContext context.Context) *demonwareBDDTLSSession {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	if s.bddtlsSessions == nil {
		s.bddtlsSessions = make(map[string]*demonwareBDDTLSSession)
	}
	key := remote.String() + "/" + hex.EncodeToString(securityID)
	if session := s.bddtlsSessions[key]; session != nil {
		session.mu.Lock()
		changed := !session.currentAdmission() || session.admissionContext != ownerContext || (len(securityKey) == 16 && !bytes.Equal(session.securityKey, securityKey))
		if changed {
			// Changed credentials or admission start a new transport/attempt. Old ciphers and
			// delayed application packets belong to the retired admission.
			session.retired = true
		}
		session.mu.Unlock()
		if !changed {
			return session
		}
	}
	session := newBDDTLSSessionWithKey(securityID, securityKey)
	if session == nil {
		return nil
	}
	// Tags distinguish simultaneous transports at one UDP endpoint. Keep them
	// stable until a validated restart, and do not reuse a live tag.
	used := make(map[uint16]bool)
	for existingKey, existing := range s.bddtlsSessions {
		if strings.HasPrefix(existingKey, remote.String()+"/") {
			used[binary.BigEndian.Uint16(existing.serverTag)] = true
		}
	}
	if len(used) >= 65535 {
		return nil
	}
	tag := binary.BigEndian.Uint16(session.serverTag)
	for used[tag] || tag == 0 {
		tag++
	}
	binary.BigEndian.PutUint16(session.serverTag, tag)
	session.remote = net.UDPAddrFromAddrPort(remote.AddrPort())
	session.admissionContext = ownerContext
	if ownerContext != nil {
		context.AfterFunc(ownerContext, func() {
			session.mu.Lock()
			defer session.mu.Unlock()
			if session.admissionContext == ownerContext {
				session.retired = true
			}
		})
	}
	s.bddtlsSessions[key] = session
	return session
}

func newBDDTLSSessionWithKey(securityID, securityKey []byte) *demonwareBDDTLSSession {
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	privateKey, x, y, err := elliptic.GenerateKey(elliptic.P224(), rand.Reader)
	if err != nil {
		return nil
	}
	var tag [2]byte
	for tag == ([2]byte{}) {
		if _, err = rand.Read(tag[:]); err != nil {
			return nil
		}
	}
	// Native bdCommonAddr constructor 00b27b24: zero identifier, type1.
	// Meanings remain unresolved; do not invent a per-session device identifier.
	address := stunwire.CommonAddress{Unknown1E: 1}
	return &demonwareBDDTLSSession{
		securityID:    append([]byte(nil), securityID...),
		securityKey:   append([]byte(nil), securityKey...),
		serverTag:     append([]byte(nil), tag[:]...),
		privateKey:    privateKey,
		publicKey:     stunwire.EncodeBDDTLSP224PublicKey(x, y),
		commonAddress: address,
	}
}

func (s *demonwareBDDTLSSession) deriveKeys(clientPublicKey []byte) error {
	securityKey := s.securityKey
	if len(securityKey) != 16 {
		return fmt.Errorf("missing bdSecurityKey for %s", hex.EncodeToString(s.securityID))
	}

	x, y, err := stunwire.DecodeBDDTLSP224PublicKey(clientPublicKey)
	if err != nil {
		return err
	}
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	sharedX, _ := elliptic.P224().ScalarMult(x, y, s.privateKey)
	shared28 := stunwire.LeftPadBytes(sharedX.Bytes(), 28)
	cipherInput := demonwareObservedKeyHash(securityKey, shared28, []byte("cypherKeySuffix\x00"), "cipher")
	hmacInput := demonwareObservedKeyHash(securityKey, shared28, []byte("SuffixForHMACKey\x00"), "hmac")
	cipherDigest := stunwire.TigerDigest(cipherInput, false)
	hmacDigest := stunwire.TigerDigest(hmacInput, false)
	s.keys = &stunwire.BDDTLSKeys{
		CipherKey: append([]byte(nil), cipherDigest[:aes.BlockSize]...),
		HMACKey:   append([]byte(nil), hmacDigest...),
	}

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
	session := s.findBDDTLSSession(remote, packet[2:4])
	if session == nil {
		return true, fmt.Errorf("bdDTLS data before session")
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return true, nil
	}
	plaintext, err := session.decryptData(packet)
	if err != nil {
		return true, err
	}
	slog.Info("demonware bddtls data decrypted",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"tag", hex.EncodeToString(packet[2:4]),
		"seq", binary.LittleEndian.Uint32(packet[4:8]),
		"plaintext_len", len(plaintext),
		"plaintext_hex", hex.EncodeToString(plaintext),
	)

	now := int64(s.peerConnections.NowMillis())
	responses, err := s.receivePeerData(session, plaintext, now)
	if err != nil {
		return true, err
	}
	for _, responsePlaintext := range responses {
		response, err := session.encryptData(responsePlaintext)
		if err != nil {
			return true, err
		}
		if _, err := s.writePacket(conn, response, remote); err != nil {
			return true, err
		}

		slog.Info("demonware bddtls data response",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"tag", hex.EncodeToString(response[2:4]),
			"seq", binary.LittleEndian.Uint32(response[4:8]),
			"plaintext_len", len(responsePlaintext),
			"plaintext_hex", hex.EncodeToString(responsePlaintext),
			"hex", hex.EncodeToString(response),
		)
	}
	return true, nil
}

func (s *Server) findBDDTLSSession(remote *net.UDPAddr, tag []byte) *demonwareBDDTLSSession {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	prefix := remote.String() + "/"
	for key, session := range s.bddtlsSessions {
		if strings.HasPrefix(key, prefix) && bytes.Equal(session.serverTag, tag) {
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

func (s *demonwareBDDTLSSession) decryptData(packet []byte) ([]byte, error) {
	if s.keys == nil {
		return nil, fmt.Errorf("bdDTLS data before key derivation")
	}
	return stunwire.DecodeBDDTLSData(packet, s.keys.CipherKey, s.keys.HMACKey)
}

func (s *demonwareBDDTLSSession) encryptData(plaintext []byte) ([]byte, error) {
	if s.keys == nil {
		return nil, fmt.Errorf("bdDTLS send before key derivation")
	}
	if len(s.clientTag) != 2 {
		return nil, fmt.Errorf("bdDTLS send before client tag")
	}
	nextSequence := s.sendSeq + 1
	packet, err := stunwire.EncryptBDDTLSData(s.keys.CipherKey, s.keys.HMACKey, s.clientTag, nextSequence, plaintext)
	if err != nil {
		return nil, err
	}
	s.sendSeq = nextSequence
	return packet, nil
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

// Caller holds the session mutex. Context is checked synchronously as well as
// by the retirement callback, so a queued response cannot win callback latency.
func (s *demonwareBDDTLSSession) currentAdmission() bool {
	return !s.retired && (s.admissionContext == nil || s.admissionContext.Err() == nil)
}
