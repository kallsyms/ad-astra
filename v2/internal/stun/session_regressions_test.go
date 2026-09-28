package stun

import (
	"bytes"
	"encoding/binary"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"net"
	"sync"
	"testing"
	"time"
)

func TestInitAckAdvertisesObservedPeerAndDistinctSessionTags(t *testing.T) {
	s := &Server{}
	firstID := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	secondID := []byte{8, 7, 6, 5, 4, 3, 2, 1}
	for _, remote := range []*net.UDPAddr{
		{IP: net.IPv4(73, 230, 226, 127), Port: 3074},
		{IP: net.IPv4(172, 59, 233, 99), Port: 51940},
	} {
		var previousTag []byte
		for _, id := range [][]byte{firstID, secondID} {
			request := demonwareBDDTLSInitRequest([]byte{0x12, 0x34}, id)
			ack, ok := s.demonwareBDDTLSInitAckResponse(remote, request)
			if !ok || len(ack) != 52 {
				t.Fatal("invalid InitAck", ack)
			}
			if !bytes.Equal(ack[38:42], remote.IP.To4()) || int(binary.LittleEndian.Uint16(ack[42:44])) != remote.Port {
				t.Fatalf("wrong observed endpoint: %x", ack[38:44])
			}
			if bytes.Equal(previousTag, ack[28:30]) {
				t.Fatal("shared local tag for distinct security IDs")
			}
			previousTag = append([]byte(nil), ack[28:30]...)
			chosen := s.findBDDTLSSession(remote, ack[28:30])
			if chosen == nil || !bytes.Equal(chosen.securityID, id) {
				t.Fatal("packet tag selected wrong session")
			}
			retry, ok := s.demonwareBDDTLSInitAckResponse(remote, request)
			if !ok || !bytes.Equal(ack, retry) {
				t.Fatal("handshake retry changed identity")
			}
		}
		if s.findBDDTLSSession(remote, []byte{0, 0}) != nil {
			t.Fatal("unknown tag selected arbitrary session")
		}
	}
}

func TestConcurrentSTUNHandshakeAndLiveKeyUpdates(t *testing.T) {
	s := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	key := make([]byte, 16)
	request := demonwareBDDTLSInitRequest([]byte{0x12, 0x34}, id)
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			for range 100 {
				session := s.ensureBDDTLSSessionWithKey(remote, id, key)
				session.mu.Lock()
				session.venusInit = true
				session.mu.Unlock()
				ack, ok := s.demonwareBDDTLSInitAckResponse(remote, request)
				if !ok || s.findBDDTLSSession(remote, ack[28:30]) != session {
					t.Error("concurrent session identity changed")
				}
			}
		})
	}
	workers.Wait()
}

func TestPacedInitialDataKeepsLaterRepliesInSequence(t *testing.T) {
	serverConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer serverConn.Close()
	peer, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	remote := peer.LocalAddr().(*net.UDPAddr)
	s := &Server{}
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	session := s.ensureBDDTLSSession(remote, id)
	candidate := demonwareBDDTLSKeyCandidate{
		CipherKey: make([]byte, 16), HMACKey: make([]byte, 24),
		HMACKind: stunwire.HMACMurmurBEBlocksLETailBEOut, IVKind: stunwire.IVTigerSeqLETagBE,
	}
	session.candidates = []demonwareBDDTLSKeyCandidate{candidate}
	session.active = &session.candidates[0]
	session.clientTag = []byte{0x41, 0x42}
	session.venusInit = true
	session.venusData = [][]byte{stunwire.AckPayload(1), stunwire.AckPayload(2), stunwire.AckPayload(3)}
	cookieAck := make([]byte, 116)
	cookieAck[0], cookieAck[1] = 4, 2
	copy(cookieAck[2:4], session.serverTag)
	copy(cookieAck[108:], id)
	if handled, err := s.handleDemonwareBDDTLSCookieAck(serverConn, remote, cookieAck); !handled || err != nil {
		t.Fatalf("cookie ack: %v %v", handled, err)
	}
	// Exercise the shared paced queue with an ordinary acknowledgement. Venus
	// application refusals no longer trigger a fake third packet by ordinal.
	session.venusInit = false
	session.initial = true
	session.opened = true
	packet, err := stunwire.EncryptDataPacket(candidate.CipherKey, candidate.HMACKey, candidate.HMACKind, candidate.IVKind, session.serverTag, 2, stunwire.AckPayload(1))
	if err != nil {
		t.Fatal(err)
	}
	if handled, err := s.handleDemonwareBDDTLSData(serverConn, remote, packet); !handled || err != nil {
		t.Fatalf("early reply: %v %v", handled, err)
	}
	if err = peer.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	for sequence := uint32(1); sequence <= 3; sequence++ {
		buf := make([]byte, 1500)
		n, _, err := peer.ReadFromUDP(buf)
		if err != nil {
			t.Fatal(err)
		}
		if n < 8 || binary.LittleEndian.Uint32(buf[4:8]) != sequence {
			t.Fatalf("out-of-order packet %x, want sequence %d", buf[:n], sequence)
		}
	}
}
