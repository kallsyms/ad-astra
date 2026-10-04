package stun

import (
	"bytes"
	"context"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func handshakeSocket(t *testing.T) *net.UDPConn {
	t.Helper()
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}
func handshakeRead(t *testing.T, c *net.UDPConn) []byte {
	t.Helper()
	if err := c.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 2048)
	n, _, err := c.ReadFromUDP(b)
	if err != nil {
		t.Fatal(err)
	}
	return b[:n]
}
func handshakeIdentity(t *testing.T, c *net.UDPConn) *worldhost.Identity {
	t.Helper()
	a := c.LocalAddr().(*net.UDPAddr)
	id, err := worldhost.NewIdentity(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: uint16(a.Port)})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestBDDTLSUDPExchangeAndDuplicateCookieAck(t *testing.T) {
	clientSocket, hostSocket := handshakeSocket(t), handshakeSocket(t)
	clientAddr, hostAddr := clientSocket.LocalAddr().(*net.UDPAddr), hostSocket.LocalAddr().(*net.UDPAddr)
	clientIdentity, hostIdentity := handshakeIdentity(t, clientSocket), handshakeIdentity(t, hostSocket)
	client, host := &Server{}, &Server{WorldHost: hostIdentity}
	session := client.ensureBDDTLSSessionWithKey(hostAddr, hostIdentity.Record.SecurityID[:], hostIdentity.Record.SecurityKey[:], nil)
	attempt, err := newPeerConnectionAttempt(clientIdentity, hostIdentity.Record, &client.peerConnections, &session.peerGenerationCounter)
	if err != nil {
		t.Fatal(err)
	}
	session.peerAttempt = attempt
	session.initiator = true
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- client.runBDDTLSHandshake(ctx, clientSocket, hostAddr, session, demonwareBDDTLSInitRequest(session.serverTag, session.securityID))
	}()
	if err = host.handlePacket(hostSocket, clientAddr, handshakeRead(t, hostSocket)); err != nil {
		t.Fatal(err)
	}
	if err = client.handlePacket(clientSocket, hostAddr, handshakeRead(t, clientSocket)); err != nil {
		t.Fatal(err)
	}
	if err = host.handlePacket(hostSocket, clientAddr, handshakeRead(t, hostSocket)); err != nil {
		t.Fatal(err)
	}
	ack := handshakeRead(t, clientSocket)
	if err = client.handlePacket(clientSocket, hostAddr, ack); err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("handshake did not finish on ACK")
	}
	session.mu.Lock()
	seq, keys := session.sendSeq, session.keys
	session.mu.Unlock()
	if err = client.handlePacket(clientSocket, hostAddr, ack); err != nil {
		t.Fatal(err)
	}
	if session.sendSeq != seq || session.keys != keys {
		t.Fatal("duplicate ACK regenerated initial data or keys")
	}
	request := handshakeRead(t, hostSocket)
	if err = host.handlePacket(hostSocket, clientAddr, request); err != nil {
		t.Fatal(err)
	}
	// Incoming request makes the responder publish its request and typed response.
	if err = client.handlePacket(clientSocket, hostAddr, handshakeRead(t, clientSocket)); err != nil {
		t.Fatal(err)
	}
	if err = client.handlePacket(clientSocket, hostAddr, handshakeRead(t, clientSocket)); err != nil {
		t.Fatal(err)
	}
	if !attempt.accepted() {
		t.Fatal("typed two-sided transaction exchange not accepted")
	}
	if bytes.Equal(session.publicKey, host.findBDDTLSSessionForSecurityID(clientAddr, session.securityID).publicKey) {
		t.Fatal("UDP peers reused private key")
	}
}

func TestBDDTLSInitiatorCancellationAndSingleLoop(t *testing.T) {
	local, remote := handshakeSocket(t), handshakeSocket(t)
	server := &Server{}
	addr := remote.LocalAddr().(*net.UDPAddr)
	session := server.ensureBDDTLSSessionWithKey(addr, []byte{1, 2, 3, 4, 5, 6, 7, 8}, make([]byte, 16), nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	init := demonwareBDDTLSInitRequest(session.serverTag, session.securityID)
	go func() { done <- server.runBDDTLSHandshake(ctx, local, addr, session, init) }()
	if !bytes.Equal(handshakeRead(t, remote), init) {
		t.Fatal("wrong initial packet")
	}
	if err := server.runBDDTLSHandshake(ctx, local, addr, session, init); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not stop initiator")
	}
	if session.handshakeRunning || session.handshakeState != bddtlsClosed {
		t.Fatal("cancel left pending handshake")
	}
	if err := remote.SetReadDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := remote.ReadFromUDP(make([]byte, 128)); err == nil {
		t.Fatal("duplicate loop or cancelled send published packet")
	}
}

func TestBDDTLSNativeRetryLimit(t *testing.T) {
	local, remote := handshakeSocket(t), handshakeSocket(t)
	server := &Server{}
	addr := remote.LocalAddr().(*net.UDPAddr)
	session := server.ensureBDDTLSSessionWithKey(addr, []byte{1, 2, 3, 4, 5, 6, 7, 8}, make([]byte, 16), nil)
	init := demonwareBDDTLSInitRequest(session.serverTag, session.securityID)
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err := server.runBDDTLSHandshake(context.Background(), local, addr, session, init)
		if err == nil || time.Since(start) != 6*time.Second {
			t.Fatalf("retry termination: %v after %v", err, time.Since(start))
		}
	})
	for range 6 {
		if !bytes.Equal(handshakeRead(t, remote), init) {
			t.Fatal("retry changed handshake identity")
		}
	}
	if session.handshakeState != bddtlsClosed || session.handshakeRunning {
		t.Fatal("retry exhaustion left active loop")
	}
	if err := remote.SetReadDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := remote.ReadFromUDP(make([]byte, 128)); err == nil {
		t.Fatal("more than six Init sends")
	}
}

func TestCrossedHandshakeRetiresOldInitiatorWork(t *testing.T) {
	local, remote := handshakeSocket(t), handshakeSocket(t)
	server := &Server{}
	addr := remote.LocalAddr().(*net.UDPAddr)
	id, key := []byte{1, 2, 3, 4, 5, 6, 7, 8}, bytes.Repeat([]byte{0x29}, 16)
	session := server.ensureBDDTLSSessionWithKey(addr, id, key, nil)
	peer := newBDDTLSSessionWithKey(id, key)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- server.runBDDTLSHandshake(ctx, local, addr, session, demonwareBDDTLSInitRequest(session.serverTag, id))
	}()
	handshakeRead(t, remote)
	// A simultaneous peer Init/Echo establishes this association before the old
	// outgoing Init receives a reply. Exercise actual dispatch, not flag writes.
	if err := server.handlePacket(local, addr, demonwareBDDTLSInitRequest(peer.serverTag, id)); err != nil {
		t.Fatal(err)
	}
	ack, err := stunwire.ParseInitAck(handshakeRead(t, remote))
	if err != nil {
		t.Fatal(err)
	}
	if err = server.handlePacket(local, addr, stunwire.MarshalCookieEcho(ack, peer.commonAddress, peer.publicKey)); err != nil {
		t.Fatal(err)
	}
	if _, err = stunwire.ParseCookieAck(handshakeRead(t, remote)); err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-done:
		if err != context.Canceled {
			t.Fatalf("superseded loop: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("old initiator did not retire")
	}
	if session.handshakeState != bddtlsEstablished || session.keys == nil || session.handshakeRunning {
		t.Fatal("old loop destroyed crossed established transport")
	}
}

func TestBDDTLSOldDeadlineDoesNotImmediatelyRetryEcho(t *testing.T) {
	local, remote := handshakeSocket(t), handshakeSocket(t)
	server := &Server{}
	addr := remote.LocalAddr().(*net.UDPAddr)
	session := server.ensureBDDTLSSessionWithKey(addr, []byte{1, 2, 3, 4, 5, 6, 7, 8}, make([]byte, 16), nil)
	session.initiator = true
	init := demonwareBDDTLSInitRequest(session.serverTag, session.securityID)
	var echo []byte
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- server.runBDDTLSHandshake(ctx, local, addr, session, init) }()
		synctest.Wait()
		time.Sleep(900 * time.Millisecond)
		// Delay notification delivery to deterministically exercise the case
		// where the old Init deadline observes the real InitAck transition first.
		session.mu.Lock()
		progress := session.handshakeProgress
		session.handshakeProgress = nil
		session.mu.Unlock()
		ack := stunwire.InitAck{ReplyTag: [2]byte(session.serverTag), InitTag: [2]byte{7, 9}, SecurityID: [8]byte(session.securityID)}
		if err := server.handlePacket(local, addr, ack.Marshal()); err != nil {
			t.Fatal(err)
		}
		session.mu.Lock()
		echo = append([]byte(nil), session.handshakePacket...)
		session.handshakeProgress = progress
		session.mu.Unlock()
		time.Sleep(200 * time.Millisecond)
		synctest.Wait()
		session.mu.Lock()
		session.notifyHandshakeProgress()
		session.mu.Unlock()
		synctest.Wait()
		// Still before a full Echo retry interval, even though the Init timer fired.
		time.Sleep(700 * time.Millisecond)
		cancel()
		if err := <-done; err != context.Canceled {
			t.Fatalf("cancel: %v", err)
		}
	})
	if !bytes.Equal(handshakeRead(t, remote), init) || !bytes.Equal(handshakeRead(t, remote), echo) {
		t.Fatal("initial Init/Echo exchange differs")
	}
	if err := remote.SetReadDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := remote.ReadFromUDP(make([]byte, 256)); err == nil {
		t.Fatal("old Init deadline immediately retransmitted Echo")
	}
}
