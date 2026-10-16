package stun

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func TestIncomingInitFloodDoesNotReserveSessions(t *testing.T) {
	server := &Server{WorldHost: &worldhost.Identity{}}
	init := stunwire.Init{InitTag: [2]byte{1, 2}}
	for port := 10000; port < 12000; port++ {
		remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: port}
		if _, ok := server.demonwareBDDTLSInitAckResponse(remote, init.Marshal()); !ok {
			t.Fatal("valid Init did not receive a stateless challenge")
		}
	}
	if len(server.bddtlsSessions) != 0 || len(server.bddtlsTags) != 0 || server.handshakeCount != 0 || len(server.handshakeHosts) != 0 {
		t.Fatal("unproven endpoints consumed transport admission")
	}
}

func TestCredentialReplacementRequiresFreshCookieBeforeAllocation(t *testing.T) {
	identity := &worldhost.Identity{}
	server := &Server{WorldHost: identity}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 3074}
	init := stunwire.Init{InitTag: [2]byte{1, 2}}
	echoFor := func() []byte {
		t.Helper()
		packet, ok := server.demonwareBDDTLSInitAckResponse(remote, init.Marshal())
		if !ok {
			t.Fatal("Init failed")
		}
		ack, err := stunwire.ParseInitAck(packet)
		if err != nil {
			t.Fatal(err)
		}
		peer := newBDDTLSSessionWithKey(ack.SecurityID[:], identity.Record.SecurityKey[:])
		return stunwire.MarshalCookieEcho(ack, peer.commonAddress, peer.publicKey)
	}
	oldEcho := echoFor()
	if _, ok := server.demonwareBDDTLSCookieAckResponse(remote, oldEcho); !ok {
		t.Fatal("initial handshake failed")
	}
	old := server.findBDDTLSSessionForSecurityID(remote, init.SecurityID[:])
	identity.Record.SecurityKey[0] = 1
	newEcho := echoFor()
	if !old.retired || len(server.bddtlsSessions) != 0 {
		t.Fatal("credential replacement retained or immediately replaced the old association")
	}
	if _, ok := server.demonwareBDDTLSCookieAckResponse(remote, oldEcho); ok || len(server.bddtlsSessions) != 0 {
		t.Fatal("old credential cookie allocated a replacement")
	}
	if _, ok := server.demonwareBDDTLSCookieAckResponse(remote, newEcho); !ok || len(server.bddtlsSessions) != 1 {
		t.Fatal("fresh cookie did not establish the replacement")
	}
}

func TestStatelessCookieBindsEnvelopeEndpointKeyAndExpiry(t *testing.T) {
	server := &Server{WorldHost: &worldhost.Identity{}}
	remote := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 3074}
	now := time.Now().Truncate(time.Second)
	key := server.WorldHost.Record.SecurityKey[:]
	wire, ok := server.issueStatelessBDDTLSChallenge(remote, stunwire.Init{InitTag: [2]byte{1, 2}}, key, now)
	if !ok {
		t.Fatal("challenge failed")
	}
	ack, err := stunwire.ParseInitAck(wire)
	if err != nil {
		t.Fatal(err)
	}
	peer := newBDDTLSSessionWithKey(ack.SecurityID[:], key)
	echo := stunwire.MarshalCookieEcho(ack, peer.commonAddress, peer.publicKey)
	fields, ok := stunwire.ParseCookieEcho(echo)
	if !ok {
		t.Fatal("invalid fixture")
	}
	for offset := 0; offset < 60; offset++ {
		bad := bytes.Clone(echo)
		bad[offset] ^= 1
		if _, accepted := server.demonwareBDDTLSCookieAckResponse(remote, bad); accepted || len(server.bddtlsSessions) != 0 {
			t.Fatalf("tampered envelope byte %d admitted", offset)
		}
	}
	other := *remote
	other.Port++
	if _, accepted := server.demonwareBDDTLSCookieAckResponse(&other, echo); accepted || len(server.bddtlsSessions) != 0 {
		t.Fatal("cookie moved to another endpoint")
	}
	for _, when := range []time.Time{now.Add(-time.Nanosecond), now.Add(bddtlsCookieLifetime)} {
		if server.validateStatelessBDDTLSChallenge(remote, fields, key, when) {
			t.Fatal("future or expired cookie accepted")
		}
	}
	if server.validateStatelessBDDTLSChallenge(remote, fields, bytes.Repeat([]byte{1}, 16), now) {
		t.Fatal("cookie accepted after credential replacement")
	}
	if _, accepted := server.demonwareBDDTLSCookieAckResponse(remote, echo); !accepted || len(server.bddtlsSessions) != 1 {
		t.Fatal("valid cookie did not establish exactly one transport")
	}
	if _, accepted := server.demonwareBDDTLSCookieAckResponse(remote, echo); !accepted || len(server.bddtlsSessions) != 1 {
		t.Fatal("Echo retry allocated another transport")
	}
}
