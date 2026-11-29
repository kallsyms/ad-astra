package stun

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"net"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func TestBDDTLSRestartRateLimitedAndInFlightChallengeProtected(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 10), Port: 3074}
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	key := bytes.Repeat([]byte{0x55}, 16)
	session := server.ensureBDDTLSSessionWithKey(remote, id, key, nil)
	now := time.Unix(2000, 0)

	// An active unaccepted challenge must not be overwritten by a spoofed Init
	// with a different client tag, while legitimate retries with the same tag succeed.
	firstWire, ok := server.issueBDDTLSChallenge(session, remote, []byte{0x11, 0x22}, now)
	if !ok {
		t.Fatal("initial challenge failed")
	}
	if _, ok := server.issueBDDTLSChallenge(session, remote, []byte{0xaa, 0xbb}, now.Add(time.Second)); ok {
		t.Fatal("spoofed Init overwrote active in-flight challenge")
	}
	retryWire, ok := server.issueBDDTLSChallenge(session, remote, []byte{0x11, 0x22}, now.Add(time.Second))
	if !ok || !bytes.Equal(retryWire, firstWire) {
		t.Fatal("legitimate Init retry failed after spoofed Init")
	}

	// Establish the session so subsequent restart cycles are rate-limited.
	ack, err := stunwire.ParseInitAck(firstWire)
	if err != nil {
		t.Fatal(err)
	}
	peer := newBDDTLSSessionWithKey(id, key)
	fields, ok := stunwire.ParseCookieEcho(stunwire.MarshalCookieEcho(ack, peer.commonAddress, peer.publicKey))
	if !ok {
		t.Fatal("echo parse failed")
	}
	if _, accepted := server.acceptBDDTLSChallenge(session, remote, fields, now.Add(time.Second)); !accepted {
		t.Fatal("initial echo rejected")
	}

	// Repeated restart Init/Echo cycles within one second must hit the per-host rate limit.
	rateLimited := false
	restartNow := now.Add(10 * time.Second)
	for i := 0; i < maxBDDTLSHostHandshakesPerSecond+5; i++ {
		var tag [2]byte
		binary.BigEndian.PutUint16(tag[:], uint16(0x2000+i))
		wire, ok := server.issueBDDTLSChallenge(session, remote, tag[:], restartNow)
		if !ok {
			rateLimited = true
			break
		}
		restartAck, err := stunwire.ParseInitAck(wire)
		if err != nil {
			t.Fatal(err)
		}
		echoFields, ok := stunwire.ParseCookieEcho(stunwire.MarshalCookieEcho(restartAck, peer.commonAddress, peer.publicKey))
		if !ok {
			t.Fatal("restart echo parse failed")
		}
		if _, ok := server.acceptBDDTLSChallenge(session, remote, echoFields, restartNow); !ok {
			rateLimited = true
			break
		}
	}
	if !rateLimited {
		t.Fatal("restart challenges bypassed per-host rate limit")
	}

	// Retiring a session with a pending staged transport cleans up both tags.
	server.bddtlsMu.Lock()
	for k, s := range server.bddtlsSessions {
		server.removeBDDTLSSessionLocked(k, s)
	}
	server.bddtlsMu.Unlock()
	if len(server.bddtlsTags) != 0 {
		t.Fatalf("pending restart tags leaked after retirement: %+v", server.bddtlsTags)
	}
}

func TestBDDTLSReplayWindowAndSendSeqExhaustion(t *testing.T) {
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	key := bytes.Repeat([]byte{0x61}, 16)
	sender := newBDDTLSSessionWithKey(id, key)
	receiver := newBDDTLSSessionWithKey(id, key)
	sender.clientTag = append([]byte(nil), receiver.serverTag...)
	if err := sender.deriveKeys(receiver.publicKey); err != nil {
		t.Fatal(err)
	}
	if err := receiver.deriveKeys(sender.publicKey); err != nil {
		t.Fatal(err)
	}

	makePacket := func(seq uint32) []byte {
		t.Helper()
		pkt, err := stunwire.EncryptBDDTLSData(sender.keys.CipherKey, sender.keys.HMACKey, receiver.serverTag, seq, []byte{byte(seq)})
		if err != nil {
			t.Fatal(err)
		}
		return pkt
	}

	// Tampered packet at seq=50 must NOT advance the replay window.
	tampered := makePacket(50)
	tampered[len(tampered)-1] ^= 1
	if _, err := receiver.decryptData(tampered); err == nil {
		t.Fatal("tampered packet accepted")
	}

	// Valid packets including out-of-order within 64-packet window succeed once.
	p10 := makePacket(10)
	p8 := makePacket(8)
	p73 := makePacket(73)
	p9 := makePacket(9)
	p11 := makePacket(11)

	if _, err := receiver.decryptData(p10); err != nil {
		t.Fatalf("seq 10 rejected: %v", err)
	}
	if _, err := receiver.decryptData(p10); err == nil {
		t.Fatal("replayed seq 10 accepted")
	}
	if _, err := receiver.decryptData(p8); err != nil {
		t.Fatalf("out-of-order seq 8 rejected: %v", err)
	}
	if _, err := receiver.decryptData(p8); err == nil {
		t.Fatal("replayed seq 8 accepted")
	}
	if _, err := receiver.decryptData(p73); err != nil {
		t.Fatalf("seq 73 rejected: %v", err)
	}
	// 73 - 9 = 64 -> outside 64-packet window.
	if _, err := receiver.decryptData(p9); err == nil {
		t.Fatal("stale seq 9 outside 64-packet window accepted")
	}
	// 73 - 11 = 62 -> still inside 64-packet window.
	if _, err := receiver.decryptData(p11); err != nil {
		t.Fatalf("in-window seq 11 rejected: %v", err)
	}

	// Send sequence exhaustion must fail instead of wrapping to 0.
	sender.sendSeq = math.MaxUint32
	if _, err := sender.encryptData([]byte{1}); err == nil {
		t.Fatal("encryptData wrapped uint32 sendSeq to 0")
	}
}

func TestBDDTLSLocalTagNeverEqualsPeerTag(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 11), Port: 3074}
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	key := bytes.Repeat([]byte{0x77}, 16)
	session := server.ensureBDDTLSSessionWithKey(remote, id, key, nil)
	now := time.Unix(3000, 0)

	// Request with clientTag == session.serverTag must receive a distinct LocalTag.
	sameTag := append([]byte(nil), session.serverTag...)
	wire, ok := server.issueBDDTLSChallenge(session, remote, sameTag, now)
	if !ok {
		t.Fatal("challenge failed")
	}
	ack, err := stunwire.ParseInitAck(wire)
	if err != nil {
		t.Fatal(err)
	}
	if ack.LocalTag == ack.PeerTag || ack.LocalTag == ([2]byte{}) {
		t.Fatalf("LocalTag (%x) collided with PeerTag (%x)", ack.LocalTag, ack.PeerTag)
	}
	if server.findBDDTLSSession(remote, ack.LocalTag[:]) != session {
		t.Fatal("updated LocalTag was not indexed")
	}

	// Stateless validation must also reject forged LocalTag == PeerTag.
	server.bddtlsMu.Lock()
	server.cookieSecret = [32]byte{1}
	badAck := stunwire.InitAck{
		ReplyTag:         [2]byte{0x12, 0x34},
		PeerTag:          [2]byte{0x12, 0x34},
		LocalTag:         [2]byte{0x12, 0x34},
		InitTag:          [2]byte{0x12, 0x34},
		ObservedIP:       [4]byte{192, 0, 2, 11},
		ObservedPort:     3074,
		TimestampSeconds: uint32(now.Unix()),
	}
	badAck.Cookie = server.bddtlsCookieLocked(badAck, key)
	badFields := stunwire.CookieEchoFields{
		ReplyTag: badAck.InitTag,
		InitAck:  badAck,
	}
	valid := server.validateStatelessBDDTLSChallengeLocked(remote, badFields, key, now)
	server.bddtlsMu.Unlock()
	if valid {
		t.Fatal("stateless validation accepted LocalTag == PeerTag")
	}
}

func TestBDDTLSCookieAckRequiresInitiatorAndInitialPayloads(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 4000}
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	key := bytes.Repeat([]byte{0x88}, 16)
	session := server.ensureBDDTLSSessionWithKey(remote, id, key, nil)
	peer := newBDDTLSSessionWithKey(id, key)

	ack := stunwire.CookieAckFields{
		ReplyTag:   [2]byte(session.serverTag),
		SecurityID: [8]byte(id),
	}
	copy(ack.PublicKey[:], peer.publicKey)

	// Responder session (initiator=false) must reject CookieAck even in echoSent state.
	session.handshakeState = bddtlsEchoSent
	if handled, err := server.handleDemonwareBDDTLSCookieAck(nil, remote, ack.Marshal()); !handled || err == nil {
		t.Fatalf("non-initiator accepted CookieAck: handled=%v err=%v", handled, err)
	}
	if session.handshakeState == bddtlsEstablished {
		t.Fatal("non-initiator marked established")
	}

	// Initiator session with nil peerAttempt must fail without marking established.
	session.initiator = true
	if handled, err := server.handleDemonwareBDDTLSCookieAck(nil, remote, ack.Marshal()); !handled || err == nil {
		t.Fatalf("nil peerAttempt accepted CookieAck: handled=%v err=%v", handled, err)
	}
	if session.handshakeState == bddtlsEstablished {
		t.Fatal("session marked established when initialPayloads failed")
	}
}

func TestBDDTLSWorldCredentialsChecksOwnerContextAndMetricsRole(t *testing.T) {
	dir := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	owner, err := dir.NewOwner()
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{WorldHosts: dir, Role: " WORLD "}
	if s.transportName() != "world_udp" || !s.needsPeerPump() {
		t.Fatalf("world role helpers inconsistent: transport=%q pump=%v", s.transportName(), s.needsPeerPump())
	}
	stunOnly := &Server{}
	if stunOnly.transportName() != "stun" || stunOnly.needsPeerPump() {
		t.Fatalf("stun-only helpers inconsistent: transport=%q pump=%v", stunOnly.transportName(), stunOnly.needsPeerPump())
	}

	// Simulate canceled owner context even before removal.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	owner.Context = canceledCtx
	if key, gotOwner, id := s.bddtlsWorldCredentials(owner.Identity.Record.SecurityID[:]); key != nil || gotOwner != nil || id != nil {
		t.Fatal("bddtlsWorldCredentials returned credentials for canceled owner")
	}
	owner.Retire()
}

func TestServeConnCleanShutdownAndTransientReadErrorResilience(t *testing.T) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	client, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		_ = conn.Close()
		t.Fatal(err)
	}
	defer client.Close()

	srv := &Server{Role: "world"}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- srv.serveConn(ctx, conn)
	}()

	// Force a transient read deadline error while ctx is still live, then clear it.
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Millisecond)); err != nil {
		cancel()
		t.Fatal(err)
	}
	time.Sleep(25 * time.Millisecond)
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		cancel()
		t.Fatal(err)
	}

	// Listener must still be alive and answer a real SignOn NAT probe.
	probe := []byte{0x00, 0x01, 0x00, 0x01}
	if _, err := client.WriteToUDP(probe, conn.LocalAddr().(*net.UDPAddr)); err != nil {
		cancel()
		t.Fatal(err)
	}
	_ = client.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 64)
	n, _, err := client.ReadFromUDP(buf)
	if err != nil {
		cancel()
		t.Fatalf("listener died after transient read error: %v", err)
	}
	if n != 16 || !bytes.Equal(buf[:4], probe) {
		cancel()
		t.Fatalf("unexpected reply after transient read error: %x", buf[:n])
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serveConn returned error on clean cancel: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serveConn did not shut down cleanly")
	}
}
