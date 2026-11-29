package stun

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math"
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
	WorldHost         *worldhost.Identity
	WorldHosts        *worldhost.Directory
	Metrics           *observability.Metrics
	SignonAlternateIP net.IP
	Addr              string
	Role              string

	bddtlsMu        sync.Mutex
	bddtlsSessions  map[string]*demonwareBDDTLSSession
	bddtlsTags      map[string]map[uint16]*demonwareBDDTLSSession
	handshakeWindow time.Time
	handshakeCount  int
	handshakeHosts  map[string]int
	cookieSecret    [32]byte
	lastPrune       time.Time
	peerConnections peerprofile.ConnectionAllocator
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
	pending               *bddtlsPendingTransport
	acceptedPublicKey     []byte
	commonAddress         stunwire.CommonAddress
	handshakeState        bddtlsHandshakeState
	handshakeRunning      bool
	handshakePacket       []byte
	handshakeProgress     chan struct{}
	transportEpoch        uint64
	sendSeq               uint32
	recvWindow            bddtlsReplayWindow
	initiator             bool
	peerAttempt           *peerConnectionAttempt
	peerGenerationCounter uint32
	retired               bool
	admissionContext      context.Context
	remote                *net.UDPAddr
	lastActivity          time.Time
	stopRetirement        func() bool
}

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
	return s.serveConn(ctx, conn)
}

func (s *Server) serveConn(ctx context.Context, conn *net.UDPConn) error {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
		_ = conn.Close()
	}()

	slog.Info("listening", "scheme", s.listenerScheme(), "addr", conn.LocalAddr().String())
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		_ = conn.SetDeadline(time.Now())
	}()

	if s.needsPeerPump() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.servePeerPump(ctx, conn)
		}()
	}

	transport := s.transportName()
	buf := make([]byte, 1500)
	for {
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if errors.Is(err, net.ErrClosed) {
				return err
			}
			s.Metrics.Error(transport, "read")
			slog.Warn("udp read error",
				"scheme", s.listenerScheme(),
				"local", conn.LocalAddr().String(),
				"err", err,
			)
			timer := time.NewTimer(10 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil
			case <-timer.C:
			}
			continue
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
				"err", err,
			)
		}
	}
}

func (s *Server) needsPeerPump() bool {
	return s.isWorldRole() || s.WorldHost != nil || s.WorldHosts != nil
}

func (s *Server) transportName() string {
	if s.isWorldRole() {
		return "world_udp"
	}
	return "stun"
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
		slog.Debug("demonware nat traversal keepalive",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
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
			slog.Debug("demonware signon nat probe response",
				"local", conn.LocalAddr().String(),
				"source", source.LocalAddr().String(),
				"remote", remote.String(),
			)
		}
		return err
	}
	if response, ok := demonwareNATTraversalResponse(packet); ok {
		_, err := s.writePacket(conn, response, remote)
		if err == nil {
			slog.Debug("demonware nat traversal response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
			)
		}
		return err
	}
	if response, ok := demonwarePeerIntroResponse(packet); ok {
		_, err := s.writePacket(conn, response, remote)
		if err == nil {
			slog.Debug("demonware peer intro response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
			)
		}
		return err
	}
	if response, ok := s.demonwarePeerProbeResponse(packet); ok {
		_, err := s.writePacket(conn, response, remote)
		if err == nil {
			slog.Debug("demonware peer probe response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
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
			slog.Debug("demonware bddtls init ack",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
			)
		}
		return err
	}
	if response, ok := s.demonwareBDDTLSCookieAckResponse(remote, packet); ok {
		_, err := s.writePacket(conn, response, remote)
		if err == nil {
			slog.Debug("demonware bddtls cookie ack",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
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
		slog.Debug("stun binding response", "remote", remote.String())
	}
	return err
}

func (s *Server) handleWorldActivityPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) bool {
	if !s.isWorldRole() || !stunwire.LooksLikeWorldActivityPacket(packet) {
		return false
	}
	slog.Debug("world activity udp packet", "local", conn.LocalAddr().String(), "remote", remote.String(), "length", len(packet))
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

func (s *Server) handleDemonwareBDDTLSInitAck(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) (bool, error) {
	ack, err := stunwire.ParseInitAck(packet)
	if err != nil {
		return false, nil
	}
	securityID := ack.SecurityID[:]
	session := s.findBDDTLSSessionForSecurityID(remote, securityID)
	if session == nil {
		return true, fmt.Errorf("bdDTLS init ack before initiator session for %s", hex.EncodeToString(securityID))
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return true, nil
	}
	if !session.initiator || !bytes.Equal(ack.ReplyTag[:], session.serverTag) {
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
	slog.Debug("demonware initiator bddtls cookie echo sent",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"security_id", hex.EncodeToString(securityID),
		"tag", hex.EncodeToString(session.clientTag),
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
		return true, fmt.Errorf("bdDTLS cookie ack before initiator session for %s", hex.EncodeToString(securityID))
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return true, nil
	}
	if !session.initiator || !bytes.Equal(ack.ReplyTag[:], session.serverTag) {
		return true, fmt.Errorf("bdDTLS cookie ack for wrong initiator tag %x", ack.ReplyTag[:])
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
	plaintexts, err := session.peerAttempt.initialPayloads(int64(s.peerConnections.NowMillis()))
	if err != nil {
		return true, err
	}
	session.handshakeState = bddtlsEstablished
	session.lastActivity = time.Now()
	session.notifyHandshakeProgress()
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
	session, key := s.currentBDDTLSHandshake(remote, securityID)
	if session != nil {
		return s.issueBDDTLSChallenge(session, remote, clientTag, time.Now())
	}
	if len(key) != 16 {
		return nil, false
	}
	return s.issueStatelessBDDTLSChallenge(remote, request, key, time.Now())
}

func (s *Server) demonwareBDDTLSCookieAckResponse(remote *net.UDPAddr, packet []byte) ([]byte, bool) {
	if remote == nil || remote.IP.To4() == nil || remote.Port < 1 || remote.Port > 65535 {
		return nil, false
	}
	fields, ok := stunwire.ParseCookieEcho(packet)
	if !ok {
		return nil, false
	}
	session, key := s.currentBDDTLSHandshake(remote, fields.SecurityID[:])
	if session == nil {
		if !s.validateStatelessBDDTLSChallenge(remote, fields, key, time.Now()) {
			return nil, false
		}
		// No session or EC key exists until return-path ownership is proven.
		if _, _, err := stunwire.DecodeBDDTLSP224PublicKey(fields.PublicKey[:]); err != nil {
			return nil, false
		}
		session = s.ensureBDDTLSSession(remote, fields.SecurityID[:])
		if session == nil {
			return nil, false
		}
	}
	return s.acceptBDDTLSChallenge(session, remote, fields, time.Now())
}

func (s *Server) bddtlsWorldCredentials(securityID []byte) ([]byte, *worldhost.Owner, *worldhost.Identity) {
	var key []byte
	var owner *worldhost.Owner
	var identity *worldhost.Identity
	if s.WorldHosts != nil && len(securityID) == 8 {
		owner = s.WorldHosts.Lookup([8]byte(securityID))
		if owner != nil && (owner.Context == nil || owner.Context.Err() == nil) {
			key = owner.Identity.Record.SecurityKey[:]
			identity = owner.Identity
		} else {
			owner = nil
		}
	} else if s.WorldHost != nil && bytes.Equal(securityID, s.WorldHost.Record.SecurityID[:]) {
		key = s.WorldHost.Record.SecurityKey[:]
		identity = s.WorldHost
	}
	return key, owner, identity
}

// Look up and retire stale associations without allocating their replacements.
// Crossed handshakes may use an outgoing peer's already admitted credentials.
func (s *Server) currentBDDTLSHandshake(remote *net.UDPAddr, securityID []byte) (*demonwareBDDTLSSession, []byte) {
	key, owner, _ := s.bddtlsWorldCredentials(securityID)
	var ownerContext context.Context
	if owner != nil {
		ownerContext = owner.Context
	}
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	s.pruneBDDTLSSessionsLocked(time.Now())
	index := remote.String() + "/" + hex.EncodeToString(securityID)
	session := s.bddtlsSessions[index]
	if session != nil {
		session.mu.Lock()
		valid := session.currentAdmission() && (len(key) != 16 || session.matchesAdmission(key, ownerContext))
		session.mu.Unlock()
		if !valid {
			s.removeBDDTLSSessionLocked(index, session)
			session = nil
		}
	}
	return session, key
}

// Caller holds the session mutex.
func (s *demonwareBDDTLSSession) matchesAdmission(key []byte, ownerContext context.Context) bool {
	return s.currentAdmission() && s.admissionContext == ownerContext && bytes.Equal(s.securityKey, key)
}

func (s *Server) ensureBDDTLSSession(remote *net.UDPAddr, securityID []byte) *demonwareBDDTLSSession {
	key, owner, identity := s.bddtlsWorldCredentials(securityID)
	// A transport without an admitted world key can never authenticate. Reject
	// it before consuming the shared handshake budget or generating an EC key.
	if len(key) != 16 {
		// A crossed Init may target an already admitted outgoing association.
		// Its credentials came from the owned peer descriptor, not this packet.
		if existing := s.findBDDTLSSessionForSecurityID(remote, securityID); existing != nil {
			existing.mu.Lock()
			admitted := existing.currentAdmission() && len(existing.securityKey) == 16
			existing.mu.Unlock()
			if admitted {
				return existing
			}
		}
		return nil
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
	if remote == nil {
		return nil
	}
	key := remote.String() + "/" + hex.EncodeToString(securityID)
	now := time.Now()

	// Phase 1: check for existing session and admit rate/capacity under lock.
	s.bddtlsMu.Lock()
	if s.bddtlsSessions == nil {
		s.bddtlsSessions = make(map[string]*demonwareBDDTLSSession)
		s.bddtlsTags = make(map[string]map[uint16]*demonwareBDDTLSSession)
	}
	s.pruneBDDTLSSessionsLocked(now)
	if session := s.bddtlsSessions[key]; session != nil {
		session.mu.Lock()
		changed := !session.matchesAdmission(securityKey, ownerContext)
		if changed {
			// Changed credentials or admission start a new transport/attempt. Old ciphers and
			// delayed application packets belong to the retired admission.
			session.retired = true
		}
		session.mu.Unlock()
		if !changed {
			s.bddtlsMu.Unlock()
			return session
		}
		s.removeBDDTLSSessionLocked(key, session)
	}
	if !s.admitBDDTLSHandshakeLocked(remote, now) {
		s.bddtlsMu.Unlock()
		return nil
	}
	s.bddtlsMu.Unlock()

	// Phase 2: generate P-224 key pair outside s.bddtlsMu.
	session := newBDDTLSSessionWithKey(securityID, securityKey)
	if session == nil {
		return nil
	}

	// Phase 3: re-acquire s.bddtlsMu, re-check concurrent insert/capacity, and index.
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	if existing := s.bddtlsSessions[key]; existing != nil {
		existing.mu.Lock()
		changed := !existing.matchesAdmission(securityKey, ownerContext)
		if changed {
			existing.retired = true
		}
		existing.mu.Unlock()
		if !changed {
			return existing
		}
		s.removeBDDTLSSessionLocked(key, existing)
	}
	if !s.admitBDDTLSCapacityLocked(remote) {
		return nil
	}
	// Tags distinguish simultaneous transports at one UDP endpoint. Keep them
	// stable until a validated restart, and do not reuse a live tag.
	tags := s.bddtlsTags[remote.String()]
	if tags == nil {
		tags = make(map[uint16]*demonwareBDDTLSSession)
		s.bddtlsTags[remote.String()] = tags
	}
	tag := binary.BigEndian.Uint16(session.serverTag)
	for tags[tag] != nil || tag == 0 {
		tag++
	}
	binary.BigEndian.PutUint16(session.serverTag, tag)
	tags[tag] = session
	session.lastActivity = now
	session.remote = net.UDPAddrFromAddrPort(remote.AddrPort())
	session.admissionContext = ownerContext
	if ownerContext != nil {
		session.stopRetirement = context.AfterFunc(ownerContext, func() {
			s.bddtlsMu.Lock()
			defer s.bddtlsMu.Unlock()
			if s.bddtlsSessions[key] == session {
				s.removeBDDTLSSessionLocked(key, session)
			}
		})
	}
	s.bddtlsSessions[key] = session
	return session
}

func generateBDDTLSKeyPair() (privateKey, publicKey []byte, err error) {
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	priv, x, y, err := elliptic.GenerateKey(elliptic.P224(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return priv, stunwire.EncodeBDDTLSP224PublicKey(x, y), nil
}

func newBDDTLSSessionWithKey(securityID, securityKey []byte) *demonwareBDDTLSSession {
	privateKey, publicKey, err := generateBDDTLSKeyPair()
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
		publicKey:     publicKey,
		commonAddress: address,
	}
}

func deriveBDDTLSKeys(securityID, securityKey, privateKey, clientPublicKey []byte) (*stunwire.BDDTLSKeys, error) {
	if len(securityKey) != 16 {
		return nil, fmt.Errorf("missing bdSecurityKey for %s", hex.EncodeToString(securityID))
	}

	x, y, err := stunwire.DecodeBDDTLSP224PublicKey(clientPublicKey)
	if err != nil {
		return nil, err
	}
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	sharedX, _ := elliptic.P224().ScalarMult(x, y, privateKey)
	shared28 := stunwire.LeftPadBytes(sharedX.Bytes(), 28)
	cipherInput := demonwareObservedKeyHash(securityKey, shared28, []byte("cypherKeySuffix\x00"), "cipher")
	hmacInput := demonwareObservedKeyHash(securityKey, shared28, []byte("SuffixForHMACKey\x00"), "hmac")
	cipherDigest := stunwire.TigerDigest(cipherInput)
	hmacDigest := stunwire.TigerDigest(hmacInput)
	return &stunwire.BDDTLSKeys{
		CipherKey: append([]byte(nil), cipherDigest[:aes.BlockSize]...),
		HMACKey:   append([]byte(nil), hmacDigest...),
	}, nil
}

func (s *demonwareBDDTLSSession) deriveKeys(clientPublicKey []byte) error {
	keys, err := deriveBDDTLSKeys(s.securityID, s.securityKey, s.privateKey, clientPublicKey)
	if err != nil {
		return err
	}
	s.keys = keys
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
	if remote == nil {
		return true, fmt.Errorf("bdDTLS data without remote address")
	}
	session := s.findBDDTLSSession(remote, packet[2:4])
	if session == nil {
		return true, fmt.Errorf("bdDTLS data before session")
	}
	var retiredTag []byte
	defer func() {
		if len(retiredTag) == 2 {
			s.retireOldBDDTLSTag(remote, retiredTag, session)
		}
	}()
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return true, nil
	}
	plaintext, promotedRetiredTag, err := session.decryptDataForTag(packet)
	if err != nil {
		return true, err
	}
	retiredTag = promotedRetiredTag
	session.lastActivity = time.Now()
	localAddr := ""
	if conn != nil && conn.LocalAddr() != nil {
		localAddr = conn.LocalAddr().String()
	}
	slog.Debug("demonware bddtls data decrypted",
		"local", localAddr,
		"remote", remote.String(),
		"tag", hex.EncodeToString(packet[2:4]),
		"seq", binary.LittleEndian.Uint32(packet[4:8]),
		"plaintext_len", len(plaintext),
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

		slog.Debug("demonware bddtls data response",
			"local", localAddr,
			"remote", remote.String(),
			"tag", hex.EncodeToString(response[2:4]),
			"seq", binary.LittleEndian.Uint32(response[4:8]),
			"plaintext_len", len(responsePlaintext),
		)
	}
	return true, nil
}

func (s *Server) retireOldBDDTLSTag(remote *net.UDPAddr, oldTag []byte, session *demonwareBDDTLSSession) {
	if remote == nil || len(oldTag) != 2 {
		return
	}
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	session.mu.Lock()
	defer session.mu.Unlock()
	if bytes.Equal(session.serverTag, oldTag) || (session.pending != nil && bytes.Equal(session.pending.serverTag, oldTag)) {
		return
	}
	tags := s.bddtlsTags[remote.String()]
	tagU16 := binary.BigEndian.Uint16(oldTag)
	if tags[tagU16] == session {
		delete(tags, tagU16)
		if len(tags) == 0 {
			delete(s.bddtlsTags, remote.String())
		}
	}
}

func (s *Server) findBDDTLSSession(remote *net.UDPAddr, tag []byte) *demonwareBDDTLSSession {
	if remote == nil || len(tag) != 2 {
		return nil
	}
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	return s.bddtlsTags[remote.String()][binary.BigEndian.Uint16(tag)]
}

func (s *Server) findBDDTLSSessionForSecurityID(remote *net.UDPAddr, securityID []byte) *demonwareBDDTLSSession {
	if remote == nil {
		return nil
	}
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	return s.bddtlsSessions[remote.String()+"/"+hex.EncodeToString(securityID)]
}

func (s *demonwareBDDTLSSession) decryptDataForTag(packet []byte) (plaintext []byte, retiredTag []byte, err error) {
	if len(packet) < 18 {
		return nil, nil, fmt.Errorf("invalid bdDTLS data frame")
	}
	tag := packet[2:4]
	if s.pending != nil && bytes.Equal(tag, s.pending.serverTag) {
		plaintext, err = stunwire.DecodeBDDTLSData(packet, s.pending.keys.CipherKey, s.pending.keys.HMACKey)
		if err != nil {
			return nil, nil, err
		}
		retiredTag = append([]byte(nil), s.serverTag...)
		pending := s.pending
		s.pending = nil
		s.serverTag = pending.serverTag
		s.clientTag = pending.clientTag
		s.privateKey = pending.privateKey
		s.publicKey = pending.publicKey
		s.keys = pending.keys
		s.acceptedPublicKey = pending.acceptedPublicKey
		s.sendSeq = 0
		s.recvWindow = bddtlsReplayWindow{}
		s.recvWindow.accept(binary.LittleEndian.Uint32(packet[4:8]))
		s.transportEpoch++
		s.handshakeRunning = false
		s.handshakeState = bddtlsEstablished
		s.notifyHandshakeProgress()
		return plaintext, retiredTag, nil
	}
	if !bytes.Equal(tag, s.serverTag) {
		return nil, nil, fmt.Errorf("bdDTLS data for retired tag")
	}
	plaintext, err = s.decryptData(packet)
	return plaintext, nil, err
}

func (s *demonwareBDDTLSSession) decryptData(packet []byte) ([]byte, error) {
	if s.keys == nil {
		return nil, fmt.Errorf("bdDTLS data before key derivation")
	}
	if len(packet) < 18 {
		return nil, fmt.Errorf("invalid bdDTLS data frame")
	}
	seq := binary.LittleEndian.Uint32(packet[4:8])
	if !s.recvWindow.allow(seq) {
		return nil, fmt.Errorf("bdDTLS replayed sequence %d", seq)
	}
	plaintext, err := stunwire.DecodeBDDTLSData(packet, s.keys.CipherKey, s.keys.HMACKey)
	if err != nil {
		return nil, err
	}
	s.recvWindow.accept(seq)
	return plaintext, nil
}

func (s *demonwareBDDTLSSession) encryptData(plaintext []byte) ([]byte, error) {
	if s.keys == nil {
		return nil, fmt.Errorf("bdDTLS send before key derivation")
	}
	if len(s.clientTag) != 2 {
		return nil, fmt.Errorf("bdDTLS send before client tag")
	}
	if s.sendSeq == math.MaxUint32 {
		return nil, fmt.Errorf("bdDTLS send sequence exhausted")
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
	slog.Debug("demonware nat packet",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
	)

	if len(packet) == 3 && packet[0] == demonwareIPDiscoveryPacket && packet[1] == 0x03 && packet[2] == 0x00 {
		response := stunwire.BuildDemonwareIPDiscoveryResponse(remote)
		_, err := s.writePacket(conn, response, remote)
		if err == nil {
			slog.Debug("demonware ip discovery response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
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
		slog.Debug("demonware nat discovery response",
			"local", conn.LocalAddr().String(),
			"source", source.LocalAddr().String(),
			"remote", remote.String(),
			"test", packet[3],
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
	transport := s.transportName()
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
