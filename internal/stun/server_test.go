package stun

import (
	"net"
	"testing"
)

func TestDemonwareNATDiscoveryResponseUsesMappedAndServerSockAddrs(t *testing.T) {
	mapped := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3075}
	server := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074}

	got := buildDemonwareNATDiscoveryResponse(mapped, server)
	if len(got) != 3+(demonwareSockAddrWireLen*2) {
		t.Fatalf("response length = %d, want %d", len(got), 3+(demonwareSockAddrWireLen*2))
	}

	wantHeader := []byte{0x15, 0x02, 0x00}
	if string(got[:3]) != string(wantHeader) {
		t.Fatalf("response header = %x, want %x", got[:3], wantHeader)
	}

	wantMappedEndpoint := []byte{0x7f, 0x00, 0x00, 0x01, 0x03, 0x0c}
	if string(got[3:9]) != string(wantMappedEndpoint) {
		t.Fatalf("mapped endpoint = %x, want %x", got[3:9], wantMappedEndpoint)
	}

	serverStart := 3 + demonwareSockAddrWireLen
	wantServerEndpoint := []byte{0x7f, 0x00, 0x00, 0x01, 0x02, 0x0c}
	if string(got[serverStart:serverStart+6]) != string(wantServerEndpoint) {
		t.Fatalf("server endpoint = %x, want %x", got[serverStart:serverStart+6], wantServerEndpoint)
	}
}

func TestAlternateSourceAddrUsesNextPort(t *testing.T) {
	got := alternateSourceAddr(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074})
	if got.Port != 3075 {
		t.Fatalf("alternate source port = %d, want 3075", got.Port)
	}
	if !got.IP.Equal(net.IPv4(127, 0, 0, 1)) {
		t.Fatalf("alternate source IP = %s, want 127.0.0.1", got.IP)
	}
}

func TestDemonwareIPDiscoveryResponseUsesMappedSockAddr(t *testing.T) {
	mapped := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: 10001}

	got := buildDemonwareIPDiscoveryResponse(mapped)
	want := []byte{
		0x1e, 0x02, 0x00,
		0x7f, 0x00, 0x00, 0x02,
		0x11, 0x27,
	}
	if string(got) != string(want) {
		t.Fatalf("response = %x, want %x", got, want)
	}
}

func TestDemonwareSignonNATProbeResponse(t *testing.T) {
	got, ok := demonwareSignonNATProbeResponse([]byte{0x00, 0x01, 0x00, 0x01})
	if !ok {
		t.Fatal("expected signon NAT probe response")
	}
	want := []byte{
		0x00, 0x01, 0x00, 0x01,
		0x1d, 0x41, 0x95, 0xb6,
		0xff, 0xdd, 0x76, 0xc3,
		0xf6, 0xbc, 0xf6, 0xbc,
	}
	if string(got) != string(want) {
		t.Fatalf("response = %x, want %x", got, want)
	}

	if _, ok := demonwareSignonNATProbeResponse([]byte{0x00, 0x01, 0x00, 0x02}); ok {
		t.Fatal("probe 0x00010002 should remain unanswered")
	}
}

func TestDemonwareNATTraversalKeepAliveDetection(t *testing.T) {
	keepAlive := []byte{
		0x0e, 0x02, 0x00,
		0x00, 0x01, 0x02, 0x03, 0x04,
		0x05, 0x06, 0x07, 0x08, 0x09,
		0xde, 0xad, 0xbe, 0xef,
		0x7f, 0x00, 0x00, 0x02, 0x11, 0x27,
		0x7f, 0x00, 0x00, 0x02, 0x02, 0x0c,
	}
	if !looksLikeDemonwareNATTraversalKeepAlive(keepAlive) {
		t.Fatal("expected Demonware NAT traversal keepalive")
	}

	short := []byte{0x0e, 0x02, 0x00}
	if looksLikeDemonwareNATTraversalKeepAlive(short) {
		t.Fatal("short packet should not be treated as NAT traversal keepalive")
	}
}
