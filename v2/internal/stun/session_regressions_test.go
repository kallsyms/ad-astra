package stun

import (
	"bytes"
	"encoding/binary"
	"net"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func TestBDDTLSDataRequiresMatchingEndpointAndSessionTag(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}
	first := server.ensureBDDTLSSessionWithKey(remote, []byte{1, 2, 3, 4, 5, 6, 7, 8}, make([]byte, 16), nil)
	second := server.ensureBDDTLSSessionWithKey(remote, []byte{8, 7, 6, 5, 4, 3, 2, 1}, make([]byte, 16), nil)
	first.keys = &stunwire.BDDTLSKeys{CipherKey: make([]byte, 16), HMACKey: make([]byte, 24)}
	second.keys = &stunwire.BDDTLSKeys{CipherKey: bytes.Repeat([]byte{1}, 16), HMACKey: bytes.Repeat([]byte{2}, 24)}
	packet, err := stunwire.EncryptBDDTLSData(first.keys.CipherKey, first.keys.HMACKey, first.serverTag, 1, make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		remote *net.UDPAddr
		tag    []byte
	}{
		{"wrong endpoint", &net.UDPAddr{IP: remote.IP, Port: remote.Port + 1}, first.serverTag},
		{"unknown tag", remote, []byte{0, 0}},
		{"other session tag", remote, second.serverTag},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := append([]byte(nil), packet...)
			copy(bad[2:4], tc.tag)
			// The routing tag is authenticated. Session selection must also
			// reject endpoints/tags outside the owned transport.
			if handled, err := server.handleDemonwareBDDTLSData(nil, tc.remote, bad); !handled || err == nil {
				t.Fatalf("invalid session accepted: handled=%v err=%v", handled, err)
			}
		})
	}
}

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
			s.WorldHost = &worldhost.Identity{}
			copy(s.WorldHost.Record.SecurityID[:], id)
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
			if s.findBDDTLSSession(remote, ack[28:30]) != nil {
				t.Fatal("Init reserved a session")
			}
			parsed, err := stunwire.ParseInitAck(ack)
			if err != nil {
				t.Fatal(err)
			}
			peer := newBDDTLSSessionWithKey(id, s.WorldHost.Record.SecurityKey[:])
			if _, ok := s.demonwareBDDTLSCookieAckResponse(remote, stunwire.MarshalCookieEcho(parsed, peer.commonAddress, peer.publicKey)); !ok {
				t.Fatal("valid Echo rejected")
			}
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
	s.WorldHost = &worldhost.Identity{}
	copy(s.WorldHost.Record.SecurityID[:], id)
	request := demonwareBDDTLSInitRequest([]byte{0x12, 0x34}, id)
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			for range 100 {
				session := s.ensureBDDTLSSessionWithKey(remote, id, key, nil)
				session.mu.Lock()
				session.initiator = true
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
