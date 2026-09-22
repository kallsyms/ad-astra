package stun

import (
	"encoding/hex"
	"net"
	"testing"

	"github.com/kallsyms/ad-astra/internal/stunwire"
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

func TestDemonwarePeerProbeResponseLong(t *testing.T) {
	request := mustDecodeHex(t, "288acfe5770000000000000000cb270b4d01")
	got, ok := demonwarePeerProbeResponse(request)
	if !ok {
		t.Fatal("expected peer probe response")
	}
	want := mustDecodeHex(t, "29000000008acfe57700000000014b00000000000000000000000190e7330801f4d000be72b92a992a94873998400fa68006f941d7d900000000500000000017d0fa1f45b6db1000000008000001005ae390621082108421089c88592f958a7a65308a3b3ae0")
	if string(got) != string(want) {
		t.Fatalf("response = %x, want %x", got, want)
	}
}

func TestDemonwareBDDTLSInitAckResponse(t *testing.T) {
	request := mustDecodeHex(t, "0102000000000000c964cb270b4d732282da")
	server := &Server{}
	got, ok := server.demonwareBDDTLSInitAckResponse(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: 3074}, request)
	if !ok {
		t.Fatal("expected bdDTLS init ack")
	}
	want := mustDecodeHex(t, "0202c96400000000030000005efcdd918652d8009c639200fce4a03c12251225c964000000006b82630a1728cb270b4d732282da")
	if string(got) != string(want) {
		t.Fatalf("response = %x, want %x", got, want)
	}
}

func TestDemonwareBDDTLSCookieAckResponse(t *testing.T) {
	request := mustDecodeHex(t, "03021225000000000202c96400000000030000005efcdd918652d8009c639200fce4a03c1225c964000000006b82630a1728cb270b4d732282dac0a801c3020c00ff00ff000000ff00ff00006b82630afb7e00248d7586d403cb270b4d732282da30440302070002011c021d0086276839d9f60ff9c38e0d5989a8aa08c758f7928dab5909eae332fd021c4ddd4aca689dadae5586143d57422441e5d6d0c7805f5f3a1b6f6386000000000000000000000000000000000000000000000000000000000000")
	server := &Server{}
	got, ok := server.demonwareBDDTLSCookieAckResponse(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: 3074}, request)
	if !ok {
		t.Fatal("expected bdDTLS cookie ack")
	}
	if len(got) != 116 {
		t.Fatalf("response length = %d, want 116", len(got))
	}
	wantPrefix := mustDecodeHex(t, "0402c96400000000")
	if string(got[:8]) != string(wantPrefix) {
		t.Fatalf("response prefix = %x, want %x", got[:8], wantPrefix)
	}
	if _, _, err := stunwire.DecodeBDDTLSP224PublicKey(got[8:108]); err != nil {
		t.Fatalf("response public key did not decode: %v", err)
	}
	wantSecurityID := mustDecodeHex(t, "cb270b4d732282da")
	if string(got[108:116]) != string(wantSecurityID) {
		t.Fatalf("security id = %x, want %x", got[108:116], wantSecurityID)
	}
}

func TestDemonwareBDDTLSEncryptDataRoundTrip(t *testing.T) {
	session := newBDDTLSSession(mustDecodeHex(t, "cb270b4d732282da"))
	session.clientTag = mustDecodeHex(t, "c964")
	session.candidates = []demonwareBDDTLSKeyCandidate{{
		Name:      "test",
		CipherKey: mustDecodeHex(t, "00112233445566778899aabbccddeeff"),
		HMACKey:   mustDecodeHex(t, "ffeeddccbbaa99887766554433221100"),
		HMACKind:  stunwire.HMACMurmurBEBlocksLETailBEOut,
	}}
	session.active = &session.candidates[0]

	plaintext := mustDecodeHex(t, "010000000200000003000000")
	packet, err := session.encryptData(plaintext)
	if err != nil {
		t.Fatalf("encryptData failed: %v", err)
	}
	if string(packet[:4]) != string(mustDecodeHex(t, "0602c964")) {
		t.Fatalf("packet prefix = %x, want 0602c964", packet[:4])
	}
	if got := packet[4:8]; string(got) != string(mustDecodeHex(t, "01000000")) {
		t.Fatalf("packet seq = %x, want 01000000", got)
	}

	got, candidate, err := session.decryptData(packet)
	if err != nil {
		t.Fatalf("decryptData failed: %v", err)
	}
	if candidate.Name != "test" {
		t.Fatalf("candidate name = %q, want test", candidate.Name)
	}
	if string(got) != string(plaintext) {
		t.Fatalf("plaintext = %x, want %x", got, plaintext)
	}
}

func TestDemonwareBDDTLSDecryptDataFallsBackToLegacyIV(t *testing.T) {
	session := newBDDTLSSession(mustDecodeHex(t, "cb270b4d732282da"))
	session.clientTag = mustDecodeHex(t, "c964")
	session.candidates = []demonwareBDDTLSKeyCandidate{{
		Name:      "test",
		CipherKey: mustDecodeHex(t, "00112233445566778899aabbccddeeff"),
		HMACKey:   mustDecodeHex(t, "ffeeddccbbaa99887766554433221100"),
		HMACKind:  stunwire.HMACMurmurBEBlocksLETailBEOut,
		IVKind:    stunwire.IVLegacyFNV,
	}}
	session.active = &session.candidates[0]

	plaintext := mustDecodeHex(t, "0a4d402f80f9b1a951584f5b6a0749500c00ff00ff000000ff00ff00006b82630a6f1f00000000000003000000000000")
	packet, err := session.encryptData(plaintext)
	if err != nil {
		t.Fatalf("encryptData failed: %v", err)
	}

	got, candidate, err := session.decryptData(packet)
	if err != nil {
		t.Fatalf("decryptData failed: %v", err)
	}
	if candidate.IVKind != stunwire.IVLegacyFNV {
		t.Fatalf("candidate IV = %s, want legacy-fnv", candidate.IVKind.String())
	}
	if string(got) != string(plaintext) {
		t.Fatalf("plaintext = %x, want %x", got, plaintext)
	}
}

func TestDemonwareBDDTLSDecryptDataPrefersSequenceIV(t *testing.T) {
	session := newBDDTLSSession(mustDecodeHex(t, "cb270b4d732282da"))
	session.clientTag = mustDecodeHex(t, "c964")
	session.candidates = []demonwareBDDTLSKeyCandidate{{
		Name:      "test",
		CipherKey: mustDecodeHex(t, "00112233445566778899aabbccddeeff"),
		HMACKey:   mustDecodeHex(t, "ffeeddccbbaa99887766554433221100"),
		HMACKind:  stunwire.HMACMurmurBEBlocksLETailBEOut,
		IVKind:    stunwire.IVSeqLETagLE,
	}}
	session.active = &session.candidates[0]

	plaintext := mustDecodeHex(t, "300000000000030000000000000000000c00ff00ff000000ff00ff00006b82630a5a6b00000000000003000000000000")
	packet, err := session.encryptData(plaintext)
	if err != nil {
		t.Fatalf("encryptData failed: %v", err)
	}

	got, candidate, err := session.decryptData(packet)
	if err != nil {
		t.Fatalf("decryptData failed: %v", err)
	}
	if candidate.IVKind != stunwire.IVSeqLETagLE {
		t.Fatalf("candidate IV = %s, want seq-le/tag-le", candidate.IVKind.String())
	}
	if string(got) != string(plaintext) {
		t.Fatalf("plaintext = %x, want %x", got, plaintext)
	}
}

func TestDemonwareBDDTLSDecryptDataPrefersMurmurIV(t *testing.T) {
	session := newBDDTLSSession(mustDecodeHex(t, "cb270b4d732282da"))
	session.clientTag = mustDecodeHex(t, "c964")
	session.candidates = []demonwareBDDTLSKeyCandidate{{
		Name:      "test",
		CipherKey: mustDecodeHex(t, "00112233445566778899aabbccddeeff"),
		HMACKey:   mustDecodeHex(t, "ffeeddccbbaa99887766554433221100"),
		HMACKind:  stunwire.HMACMurmurBEBlocksLETailBEOut,
		IVKind:    stunwire.IVMurmurBEBlocksLETailBEOutSeqLETagLE,
	}}
	session.active = &session.candidates[0]

	plaintext := mustDecodeHex(t, "300000000000030000000000000000000c00ff00ff000000ff00ff00006b82630a5a6b00000000000003000000000000")
	packet, err := session.encryptData(plaintext)
	if err != nil {
		t.Fatalf("encryptData failed: %v", err)
	}

	got, candidate, err := session.decryptData(packet)
	if err != nil {
		t.Fatalf("decryptData failed: %v", err)
	}
	if candidate.IVKind != stunwire.IVMurmurBEBlocksLETailBEOutSeqLETagLE {
		t.Fatalf("candidate IV = %s, want murmur-beblocks-letail-beout-seq-le/tag-le", candidate.IVKind.String())
	}
	if string(got) != string(plaintext) {
		t.Fatalf("plaintext = %x, want %x", got, plaintext)
	}
}

func TestDemonwareBDDTLSPacketScorePrefersCompactControlPayloads(t *testing.T) {
	control := mustDecodeHex(t, "c4002c0000000000000bdcc0a801c4040c00ff00ff000000ff00ff00006b82630af41000000000000003000000000000")
	oldGuess := mustDecodeHex(t, "2100c89f9c6000414c9d3c06c5b2a3c033054681fe37cd75f80c3af2c50a1a5c3ab239ccf7d656ed21b7c305e1fb7f5e69610d50ee2c1b3cf0ef729fecfd1b98141f208984b7bc19dee63c81fc2b97e42f03d4c45b77e8449166ed004d289b416ff21c825de515217caf10af5a207ec4a3a236b0aa3fa387ae3118c82609db78c2607982e8af941cec17884ad24c2ddc352590361acab9d3406de8f5fbbf0d57d0465bf3bb6ed954080474be6998d68cab11b35a01125aa5d6b82779eb391c95dd84f243")

	if stunwire.DemonwareBDDTLSPacketScore(control) == 0 {
		t.Fatal("expected compact control payload to look like bdConnection data")
	}
	if stunwire.DemonwareBDDTLSPacketScore(control) <= stunwire.DemonwareBDDTLSPacketScore(oldGuess) {
		t.Fatalf("control score %d <= old guess score %d", stunwire.DemonwareBDDTLSPacketScore(control), stunwire.DemonwareBDDTLSPacketScore(oldGuess))
	}
}

func TestDemonwareBDDTLSInitialResponseSchedule(t *testing.T) {
	session := newBDDTLSSession(mustDecodeHex(t, "cb270b4d732282da"))
	if responses := session.responsesForClientData(1, []byte{0xaa}); len(responses) != 0 {
		t.Fatalf("seq1 responses = %d, want 0", len(responses))
	}

	responses := session.responsesForClientData(2, []byte{0xaa, 0xbb})
	if len(responses) != 2 {
		t.Fatalf("seq2 responses = %d, want 2", len(responses))
	}
	wantLens := []int{12, 48}
	for i, response := range responses {
		if len(response) != wantLens[i] {
			t.Fatalf("response %d len = %d, want %d", i, len(response), wantLens[i])
		}
	}

	responses = session.responsesForClientData(3, []byte{0xcc})
	if len(responses) != 2 || len(responses[0]) != 20 || len(responses[1]) != 6 {
		t.Fatalf("seq3 responses = %d lens=%v, want 20-byte ready plus 6-byte ack", len(responses), responseLens(responses))
	}

	responses = session.responsesForClientData(4, []byte{0xdd})
	if len(responses) != 1 || len(responses[0]) != 6 {
		t.Fatalf("post-open responses = %d len0=%d, want one 6-byte ack", len(responses), len(responses[0]))
	}
}

func responseLens(responses [][]byte) []int {
	lens := make([]int, len(responses))
	for i, response := range responses {
		lens[i] = len(response)
	}
	return lens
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
