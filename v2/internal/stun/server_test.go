package stun

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"net"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestDemonwareNATDiscoveryResponseUsesMappedAndServerSockAddrs(t *testing.T) {
	mapped := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3075}
	server := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074}

	got := stunwire.BuildDemonwareNATDiscoveryResponse(mapped, server)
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

func TestAlternateSourceAddrUsesEphemeralPort(t *testing.T) {
	got := alternateSourceAddr(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074})
	if got.Port != 0 {
		t.Fatalf("alternate source port = %d, want ephemeral port 0", got.Port)
	}
	if !got.IP.Equal(net.IPv4(127, 0, 0, 1)) {
		t.Fatalf("alternate source IP = %s, want 127.0.0.1", got.IP)
	}
}

func TestAlternateSignonNATSourceAddrUsesAdjacentLoopbackOnSamePort(t *testing.T) {
	got, ok := alternateSignonNATSourceAddr(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: 3074})
	if !ok {
		t.Fatal("expected alternate SignOn NAT source")
	}
	if !got.IP.Equal(net.IPv4(127, 0, 0, 3)) || got.Port != 3074 {
		t.Fatalf("alternate SignOn NAT source = %s, want 127.0.0.3:3074", got)
	}

	if _, ok := alternateSignonNATSourceAddr(&net.UDPAddr{IP: net.IPv4(192, 168, 1, 20), Port: 3074}); ok {
		t.Fatal("non-loopback primary unexpectedly produced a derived alternate source")
	}
}

func TestDemonwareIPDiscoveryResponseUsesMappedSockAddr(t *testing.T) {
	mapped := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: 10001}

	got := stunwire.BuildDemonwareIPDiscoveryResponse(mapped)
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
	got, ok := demonwareSignonNATProbeResponse([]byte{0x00, 0x01, 0x00, 0x01}, &net.UDPAddr{IP: net.IPv4(107, 130, 99, 10), Port: 2401})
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

	got, ok = demonwareSignonNATProbeResponse([]byte{0x00, 0x01, 0x00, 0x02}, &net.UDPAddr{IP: net.IPv4(107, 130, 99, 10), Port: 2401})
	if !ok {
		t.Fatal("expected alternate-source probe response")
	}
	want[3] = 0x02
	if string(got) != string(want) {
		t.Fatalf("alternate-source response = %x, want %x", got, want)
	}
}

func TestWorldRoleClassifiesActivityTokenPacket(t *testing.T) {
	packet := mustDecodeHex(t, "bef7ded745a706413f59cdf00c1c1f2924b6d67672536856e7856a888d39859b6408e1a360c89826e3c29e1862e1a4106db7da99f4edaf2edf4caa126e5fe0a71d22200a5db6a8d04037129f240b")
	if !stunwire.LooksLikeWorldActivityPacket(packet) {
		t.Fatal("expected 0x12d-tokenized world activity packet")
	}
	if got := (&Server{Role: "world"}).listenerScheme(); got != "world/udp" {
		t.Fatalf("world listener scheme = %q, want world/udp", got)
	}
	if got := (&Server{}).listenerScheme(); got != "stun/udp" {
		t.Fatalf("default listener scheme = %q, want stun/udp", got)
	}
}

func TestWorldRoleDoesNotClassifyKnownDemonwarePackets(t *testing.T) {
	for name, packet := range map[string][]byte{
		"nat-keepalive": mustDecodeHex(t, "0e0200336f32e00000000000000000000000ff00ff000000ff00ff0000"),
		"bddtls-data":   mustDecodeHex(t, "0602122501000000d6a09ebee85fed9930008b442a36f1fbdc63f9129501f902afebfa38a0431d324be9fab8d22dcc55"),
		"peer-intro":    mustDecodeHex(t, "0d02000cf5f77a8aba6faef50f63a742eac0a801c3020c422c1866020c"),
	} {
		if stunwire.LooksLikeWorldActivityPacket(packet) {
			t.Fatalf("%s packet classified as tokenized world activity: %x", name, packet)
		}
	}
}

func TestDemonwareNATTraversalResponseEchoesPayloadAs0B(t *testing.T) {
	request := []byte{
		0x0a, 0x02, 0x00,
		0x88, 0x44, 0x3d, 0x97, 0xb6, 0xbd, 0xf0, 0xed,
		0x72, 0x94, 0x63, 0xa7, 0x42, 0xea,
		0x6b, 0x82, 0x63, 0x0a, 0x22, 0x8d,
		0x42, 0x2c, 0x18, 0x66, 0x02, 0x0c,
	}
	got, ok := demonwareNATTraversalResponse(request)
	if !ok {
		t.Fatal("expected NAT traversal response")
	}
	want := append([]byte(nil), request...)
	want[0] = 0x0b
	if string(got) != string(want) {
		t.Fatalf("response = %x, want %x", got, want)
	}
	if request[0] != 0x0a {
		t.Fatal("response mutated request")
	}
}

func TestDemonwarePeerIntroResponseEchoesPayloadAs0C(t *testing.T) {
	request := []byte{
		0x0d, 0x02, 0x00,
		0x0c, 0xf5, 0xf7, 0x7a, 0x8a, 0xba, 0x6f, 0xae,
		0xf5, 0x0f, 0x63, 0xa7, 0x42, 0xea,
		0xc0, 0xa8, 0x01, 0xc3, 0x02, 0x0c,
		0x42, 0x2c, 0x18, 0x66, 0x02, 0x0c,
	}
	got, ok := demonwarePeerIntroResponse(request)
	if !ok {
		t.Fatal("expected peer intro response")
	}
	want := append([]byte(nil), request...)
	want[0] = 0x0c
	if string(got) != string(want) {
		t.Fatalf("response = %x, want %x", got, want)
	}
}

func TestDemonwarePeerProbeResponseSimple(t *testing.T) {
	request := mustDecodeHex(t, "286dd9e7770000000001000000cb270b4d00")
	got, ok := demonwarePeerProbeResponse(request)
	if !ok {
		t.Fatal("expected peer probe response")
	}
	want := mustDecodeHex(t, "29010000006dd9e777000000000100000000000000000000000000")
	if string(got) != string(want) {
		t.Fatalf("response = %x, want %x", got, want)
	}
	if request[0] != demonwarePeerProbeRequestPacket {
		t.Fatal("response mutated request")
	}
}

func TestDemonwareVenusBDDTLSInitiatorPacketsUseLiveSecurityID(t *testing.T) {
	securityID := mustDecodeHex(t, "a5700e16b9428fe8")
	init := demonwareBDDTLSInitRequest([]byte{0xcf, 0x4b}, securityID)
	wantInit := mustDecodeHex(t, "0102000000000000cf4ba5700e16b9428fe8")
	if string(init) != string(wantInit) {
		t.Fatalf("init = %x, want %x", init, wantInit)
	}

}

func TestDemonwareVenusBDDTLSCookieEchoProjectsLocalTransport(t *testing.T) {
	initAck := mustDecodeHex(t, "0202cf4b0000000000000000fbbc24944b1567d55f1897d53b083600a32da32dcf4b00000000b5d0b727315003d0d1e44a172260")
	publicKey := mustDecodeHex(t, "30450302070002011c021d00a05d404a18a0733d30bec886de0869972980cb023076dd0905d2bea9021d00929a4cefacd3942715a3c17d51249d3425b4af615e219f27c9ca25430000000000000000000000000000000000000000000000000000000000")
	local := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074}
	ack, err := stunwire.ParseInitAck(initAck)
	if err != nil {
		t.Fatal(err)
	}
	address := stunwire.CommonAddress{Unknown1E: 1}
	address.Local[0] = worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: uint16(local.Port)}
	address.Public = address.Local[0]
	got := stunwire.MarshalCookieEcho(ack, address, publicKey)
	if len(got) != 199 {
		t.Fatalf("cookie echo length = %d, want 199", len(got))
	}
	if want := mustDecodeHex(t, "0302a32d00000000"); string(got[:8]) != string(want) {
		t.Fatalf("cookie echo prefix = %x, want %x", got[:8], want)
	}
	if string(got[8:60]) != string(initAck) {
		t.Fatal("cookie echo did not embed the live init ack")
	}
	endpoint := mustDecodeHex(t, "7f000001020c")
	if string(got[60:66]) != string(endpoint) || string(got[78:84]) != string(endpoint) {
		t.Fatalf("cookie echo endpoints = %x/%x, want %x", got[60:66], got[78:84], endpoint)
	}
	if gotID := got[91:99]; string(gotID) != string(initAck[44:52]) {
		t.Fatalf("cookie echo security id = %x, want %x", gotID, initAck[44:52])
	}
	if string(got[99:]) != string(publicKey) {
		t.Fatal("cookie echo did not carry the initiator public key")
	}
}

func TestDemonwareRemoteHostBDDTLSWaitsForClientJoinMessages(t *testing.T) {
	request := mustDecodeHex(t, "0102000000000000c96436e86051aba87a95")
	remote := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: 3074}
	server := &Server{RemoteHostJoinProfile: true}
	if _, ok := server.demonwareBDDTLSInitAckResponse(remote, request); !ok {
		t.Fatal("expected bdDTLS init ack")
	}
	session := server.findBDDTLSSessionForSecurityID(remote, mustDecodeHex(t, "36e86051aba87a95"))
	if session == nil || !session.remoteHost {
		t.Fatalf("remote-host session = %+v, want client-initiated join role", session)
	}
	if responses, err := server.receivePeerData(session, mustDecodeHex(t, "c4002c"), 0); err == nil && len(responses) != 0 {
		t.Fatalf("remote-host responses = %d, want no synthetic join response", len(responses))
	}
}

func TestDemonwareObservedKeyHashMatchesClientOverwriteSemantics(t *testing.T) {
	securityKey := mustDecodeHex(t, "000102030405060708090a0b0c0d0e0f")
	sharedSecret := mustDecodeHex(t, "101112131415161718191a1b1c1d1e1f202122232425262728292a2b")

	cipherInput := demonwareObservedKeyHash(securityKey, sharedSecret, []byte("cypherKeySuffix"), "cipher")
	wantCipher := mustDecodeHex(t, "000102030405060708090a0b0c0d0e0f6379706865724b65795375666669781f202122232425262728292a2b000000000000000000000000000000000000000000000000")
	if string(cipherInput) != string(wantCipher) {
		t.Fatalf("cipher KDF input = %x, want %x", cipherInput, wantCipher)
	}

	hmacInput := demonwareObservedKeyHash(securityKey, sharedSecret, []byte("SuffixForHMACKey"), "hmac")
	wantHMAC := mustDecodeHex(t, "000102030405060708090a0b0c0d0e0f537566666978466f72484d41434b6579000000000000000028292a2b000000000000000000000000000000000000000000000000")
	if string(hmacInput) != string(wantHMAC) {
		t.Fatalf("HMAC KDF input = %x, want %x", hmacInput, wantHMAC)
	}
}

func TestBDDTLSSessionUsesEstablishedKeysForOpaqueData(t *testing.T) {
	securityID := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	securityKey := bytes.Repeat([]byte{0x61}, 16)
	first := newBDDTLSSessionWithKey(securityID, securityKey)
	second := newBDDTLSSessionWithKey(securityID, securityKey)
	first.clientTag = append([]byte(nil), second.serverTag...)
	if _, err := first.decryptData(nil); err == nil {
		t.Fatal("accepted data before key derivation")
	}
	if err := first.deriveKeys(second.publicKey); err != nil {
		t.Fatal(err)
	}
	if err := second.deriveKeys(first.publicKey); err != nil {
		t.Fatal(err)
	}
	// Authentication does not depend on a recognized application message or
	// printable/nonzero plaintext. Equal keys must also work across block edges.
	for _, size := range []int{1, 15, 16, 17, 48} {
		plain := make([]byte, size)
		packet, err := first.encryptData(plain)
		if err != nil {
			t.Fatal(err)
		}
		got, err := second.decryptData(packet)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("opaque payload of %d bytes: %x %v", size, got, err)
		}
		packet[len(packet)-1] ^= 1
		if _, err := second.decryptData(packet); err == nil {
			t.Fatal("accepted unauthenticated data")
		}
	}
}

func TestDemonwareRemoteHostWaitsForClientSessionMessages(t *testing.T) {
	session := &demonwareBDDTLSSession{remoteHost: true}
	responses, err := (&Server{}).receivePeerData(session, mustDecodeHex(t, "c4002c"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(responses) != 0 {
		t.Fatalf("remote-host responses = %d, want 0", len(responses))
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

func mustDecodeHex(t *testing.T, s string) []byte {
	t.Helper()
	out, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("decode hex: %v", err)
	}
	return out
}

func TestSignonNATProbeUsesEachLivePeer(t *testing.T) {
	// Hardware July 28: 107.130.99.10:3074 encoded with this mask.
	hardware := mustDecodeHex(t, "000100011d4195b6fabe76c3f6bcf6bc")
	got, ok := demonwareSignonNATProbeResponse([]byte{0, 1, 0, 1}, &net.UDPAddr{IP: net.IPv4(107, 130, 99, 10), Port: 3074})
	if !ok || !bytes.Equal(got, hardware) {
		t.Fatalf("hardware encoding %x", got)
	}
	for _, remote := range []*net.UDPAddr{{IP: net.IPv4(172, 30, 13, 11), Port: 3074}, {IP: net.IPv4(172, 30, 13, 12), Port: 3074}, {IP: net.IPv4(192, 168, 1, 4), Port: 49215}} {
		got, ok := demonwareSignonNATProbeResponse([]byte{0, 1, 0, 2}, remote)
		if !ok {
			t.Fatal("live peer rejected")
		}
		mask := binary.BigEndian.Uint32(got[10:14])
		ip := binary.BigEndian.Uint32(got[4:8]) ^ mask
		port := binary.BigEndian.Uint16(got[8:10]) ^ uint16(mask)
		if ip != binary.BigEndian.Uint32(remote.IP.To4()) || int(port) != remote.Port {
			t.Fatalf("wrong mapped endpoint %v", remote)
		}
	}
	for _, remote := range []*net.UDPAddr{nil, {IP: net.ParseIP("::1"), Port: 3074}, {IP: net.IPv4(1, 2, 3, 4), Port: 0}} {
		if _, ok := demonwareSignonNATProbeResponse([]byte{0, 1, 0, 1}, remote); ok {
			t.Fatal("invalid peer accepted")
		}
	}
}

// Exercise actual sockets, including the alternate source required by Destiny's
// four-byte SignOn NAT protocol, without contacting a retail endpoint.
func TestPrivateNATOverUDP(t *testing.T) {
	primary, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	client, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	s := &Server{SignonAlternateIP: net.IPv4(127, 0, 0, 2)}
	for _, variant := range []byte{1, 2} {
		packet := []byte{0, 1, 0, variant}
		if _, err = client.WriteToUDP(packet, primary.LocalAddr().(*net.UDPAddr)); err != nil {
			t.Fatal(err)
		}
		primary.SetReadDeadline(time.Now().Add(time.Second))
		buf := make([]byte, 1500)
		n, remote, err := primary.ReadFromUDP(buf)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.handlePacket(primary, remote, buf[:n]); err != nil {
			t.Fatal(err)
		}
		client.SetReadDeadline(time.Now().Add(time.Second))
		n, source, err := client.ReadFromUDP(buf)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := demonwareSignonNATProbeResponse(packet, client.LocalAddr().(*net.UDPAddr))
		if !bytes.Equal(buf[:n], want) {
			t.Fatal("NAT reply differs")
		}
		if source.Port != primary.LocalAddr().(*net.UDPAddr).Port || !source.IP.Equal(net.IPv4(127, 0, 0, variant)) {
			t.Fatalf("wrong source: %s", source)
		}
	}
}
