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
	dir := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	owner, err := dir.NewOwner()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{WorldHosts: dir, Role: "world"}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 10), Port: 3074}
	id := owner.Identity.Record.SecurityID[:]
	key := owner.Identity.Record.SecurityKey[:]
	session := server.ensureBDDTLSSession(remote, id)
	if session == nil {
		t.Fatal("failed to allocate session for active world owner")
	}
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

	// Stage one more pending restart (Init + CookieEcho, before authenticated data)
	// in a fresh rate window, then retire via owner.Retire() and verify both active
	// and staged tags are no longer routable.
	pendingTime := restartNow.Add(2 * time.Second)
	pendingWire, ok := server.issueBDDTLSChallenge(session, remote, []byte{0x44, 0x55}, pendingTime)
	if !ok {
		t.Fatal("expected staged restart challenge after rate window reset")
	}
	pendingAck, err := stunwire.ParseInitAck(pendingWire)
	if err != nil {
		t.Fatal(err)
	}
	pendingEcho, ok := stunwire.ParseCookieEcho(stunwire.MarshalCookieEcho(pendingAck, peer.commonAddress, peer.publicKey))
	if !ok {
		t.Fatal("pending restart echo parse failed")
	}
	if _, accepted := server.acceptBDDTLSChallenge(session, remote, pendingEcho, pendingTime); !accepted {
		t.Fatal("pending restart echo rejected")
	}
	if server.findBDDTLSSession(remote, ack.LocalTag[:]) != session {
		t.Fatal("active tag was not indexed before retirement")
	}
	if server.findBDDTLSSession(remote, pendingAck.LocalTag[:]) != session {
		t.Fatal("staged restart tag was not indexed before retirement")
	}

	owner.Retire()
	// Trigger synchronous handshake lookup so retirement has definitely settled.
	if got, _ := server.currentBDDTLSHandshake(remote, id); got != nil {
		t.Fatal("retired owner still returned active bdDTLS session")
	}
	if server.findBDDTLSSession(remote, ack.LocalTag[:]) != nil {
		t.Fatal("active tag remained routable after owner retirement")
	}
	if server.findBDDTLSSession(remote, pendingAck.LocalTag[:]) != nil {
		t.Fatal("pending restart tag remained routable after owner retirement")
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
	dir := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	owner, err := dir.NewOwner()
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Retire()

	server := &Server{WorldHosts: dir, Role: "world"}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 11), Port: 3074}
	id := owner.Identity.Record.SecurityID[:]
	key := owner.Identity.Record.SecurityKey[:]

	// Stateless Init handler must always issue a LocalTag distinct from PeerTag.
	initPkt := (stunwire.Init{
		InitTag:    [2]byte{0x12, 0x34},
		SecurityID: [8]byte(id),
	}).Marshal()
	statelessWire, ok := server.demonwareBDDTLSInitAckResponse(remote, initPkt)
	if !ok {
		t.Fatal("stateless Init rejected for active owner")
	}
	statelessAck, err := stunwire.ParseInitAck(statelessWire)
	if err != nil {
		t.Fatal(err)
	}
	if statelessAck.LocalTag == statelessAck.PeerTag || statelessAck.LocalTag == ([2]byte{}) {
		t.Fatalf("stateless LocalTag (%x) collided with PeerTag (%x)", statelessAck.LocalTag, statelessAck.PeerTag)
	}

	// A CookieEcho whose LocalTag is forged to equal PeerTag must be rejected by the handler.
	peer := newBDDTLSSessionWithKey(id, key)
	forgedAck := statelessAck
	forgedAck.LocalTag = forgedAck.PeerTag
	forgedAck.InitTag = forgedAck.PeerTag
	forgedEcho := stunwire.MarshalCookieEcho(forgedAck, peer.commonAddress, peer.publicKey)
	if _, accepted := server.demonwareBDDTLSCookieAckResponse(remote, forgedEcho); accepted {
		t.Fatal("handler accepted forged CookieEcho with LocalTag == PeerTag")
	}

	// Stateful path: Init with clientTag == session.serverTag must receive a distinct LocalTag.
	session := server.ensureBDDTLSSession(remote, id)
	if session == nil {
		t.Fatal("failed to allocate stateful session")
	}
	sameTag := append([]byte(nil), session.serverTag...)
	collisionInit := (stunwire.Init{
		InitTag:    [2]byte(sameTag),
		SecurityID: [8]byte(id),
	}).Marshal()
	wire, ok := server.demonwareBDDTLSInitAckResponse(remote, collisionInit)
	if !ok {
		t.Fatal("stateful Init with colliding tag failed")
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

func TestBDDTLSWorldCredentialsChecksOwnerLifecycleAndMetricsRole(t *testing.T) {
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

	// Active owner returns valid credentials; retiring the owner revokes them immediately.
	if key, gotOwner, identity := s.bddtlsWorldCredentials(owner.Identity.Record.SecurityID[:]); len(key) != 16 || gotOwner != owner || identity == nil {
		t.Fatal("bddtlsWorldCredentials failed for active owner")
	}
	owner.Retire()
	if key, gotOwner, identity := s.bddtlsWorldCredentials(owner.Identity.Record.SecurityID[:]); key != nil || gotOwner != nil || identity != nil {
		t.Fatal("bddtlsWorldCredentials returned credentials for retired owner")
	}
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
