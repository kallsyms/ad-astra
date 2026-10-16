package stun

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestHandshakeAdmissionIsBoundedAndExpires(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 4000}
	for i := 0; i < maxBDDTLSHostSessions+10; i++ {
		remote.Port = 4000 + i
		var id [8]byte
		binary.BigEndian.PutUint64(id[:], uint64(i))
		session := server.ensureBDDTLSSessionWithKey(remote, id[:], make([]byte, 16), nil)
		if (session != nil) != (i < maxBDDTLSHostSessions) {
			t.Fatalf("admission %d", i)
		}
	}
	server.bddtlsMu.Lock()
	server.pruneBDDTLSSessionsLocked(time.Now().Add(pendingBDDTLSLifetime + time.Second))
	if len(server.bddtlsSessions) != 0 || len(server.bddtlsTags) != 0 {
		t.Fatal("expired handshakes retained")
	}
	server.bddtlsMu.Unlock()
}

func TestRetiredAdmissionRemovesTransportIndexes(t *testing.T) {
	server := &Server{}
	ctx, cancel := context.WithCancel(context.Background())
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 4000}
	session := server.ensureBDDTLSSessionWithKey(remote, make([]byte, 8), make([]byte, 16), ctx)
	if session == nil {
		t.Fatal("admission failed")
	}
	cancel()
	// Pruning must also work synchronously, before the context callback runs.
	server.bddtlsMu.Lock()
	server.lastPrune = time.Time{}
	server.pruneBDDTLSSessionsLocked(time.Now())
	server.bddtlsMu.Unlock()
	if server.findBDDTLSSession(remote, session.serverTag) != nil || server.findBDDTLSSessionForSecurityID(remote, session.securityID) != nil {
		t.Fatal("retired transport still indexed")
	}
}

func TestUnknownSecurityIDDoesNotConsumeAdmission(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 4000}
	for range maxBDDTLSHandshakesPerSecond + 1 {
		if server.ensureBDDTLSSession(remote, make([]byte, 8)) != nil {
			t.Fatal("unknown world admitted")
		}
	}
	if server.handshakeCount != 0 || len(server.bddtlsSessions) != 0 {
		t.Fatal("unknown world consumed budget")
	}
	if server.ensureBDDTLSSessionWithKey(remote, make([]byte, 8), make([]byte, 16), nil) == nil {
		t.Fatal("unknown traffic blocked admitted world")
	}
}
