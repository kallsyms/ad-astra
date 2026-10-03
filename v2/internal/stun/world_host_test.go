package stun

import (
	"bytes"
	"net"
	"testing"

	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func TestWorldHostAdvertisementKeyReachesDTLS(t *testing.T) {
	host, err := worldhost.NewIdentity(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{WorldHost: host}
	remote := &net.UDPAddr{IP: net.IPv4(10, 1, 2, 3), Port: 4567}
	request := demonwareBDDTLSInitRequest([]byte{7, 8}, host.Record.SecurityID[:])
	if _, ok := server.demonwareBDDTLSInitAckResponse(remote, request); !ok {
		t.Fatal("current host ID rejected")
	}
	session := server.findBDDTLSSessionForSecurityID(remote, host.Record.SecurityID[:])
	if session == nil {
		t.Fatal("missing current host session")
	}
	if !bytes.Equal(session.securityKey, host.Record.SecurityKey[:]) {
		t.Fatal("DTLS used a different key from the Director advertisement")
	}
	// A client-initiated identity must not inherit this server host's key.
	other := server.ensureBDDTLSSession(remote, []byte{1, 2, 3, 4, 5, 6, 7, 8})
	if bytes.Equal(other.securityKey, host.Record.SecurityKey[:]) {
		t.Fatal("foreign ID inherited host credentials")
	}
}

func TestDistinctWorldCredentialsAndRetirement(t *testing.T) {
	directory := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	server := &Server{WorldHosts: directory}
	a, err := directory.NewOwner()
	if err != nil {
		t.Fatal(err)
	}
	b, err := directory.NewOwner()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Retire()
	defer b.Retire()
	remote := &net.UDPAddr{IP: net.IPv4(10, 1, 2, 3), Port: 4567}
	first := server.ensureBDDTLSSession(remote, a.Identity.Record.SecurityID[:])
	second := server.ensureBDDTLSSession(remote, b.Identity.Record.SecurityID[:])
	if first == second || !bytes.Equal(first.securityKey, a.Identity.Record.SecurityKey[:]) || !bytes.Equal(second.securityKey, b.Identity.Record.SecurityKey[:]) {
		t.Fatal("world credential resolution crossed owners")
	}
	a.Retire()
	first.mu.Lock()
	current := first.currentAdmission()
	first.mu.Unlock()
	second.mu.Lock()
	otherCurrent := second.currentAdmission()
	second.mu.Unlock()
	if current || !otherCurrent {
		t.Fatal("world lifetime did not retire only its own session")
	}
}
