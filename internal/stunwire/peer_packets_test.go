package stunwire

import (
	"bytes"
	"testing"
)

func TestCookieEchoNativeLayoutAndBounds(t *testing.T) {
	packet := make([]byte, 199)
	packet[0], packet[1], packet[8], packet[9] = 3, 2, 2, 2
	packet[10], packet[11] = 0x12, 0x34
	copy(packet[len(packet)-108:len(packet)-100], []byte{1, 2, 3, 4, 5, 6, 7, 8})
	for i := range 100 {
		packet[len(packet)-100+i] = byte(i)
	}
	fields, ok := ParseCookieEcho(packet)
	if !ok || fields.ClientTag != [2]byte{0x12, 0x34} || fields.SecurityID != [8]byte{1, 2, 3, 4, 5, 6, 7, 8} {
		t.Fatalf("parsed fields = %+v, ok=%v", fields, ok)
	}
	serverKey := bytes.Repeat([]byte{0xa5}, 100)
	ack := CookieAck(fields, serverKey)
	if len(ack) != 116 || ack[0] != 4 || ack[1] != 2 || !bytes.Equal(ack[8:108], serverKey) || !bytes.Equal(ack[108:], fields.SecurityID[:]) {
		t.Fatalf("cookie ack = %x", ack)
	}
	for _, bad := range [][]byte{packet[:198], append(append([]byte(nil), packet...), 0), append([]byte{0}, packet[1:]...), append([]byte(nil), packet...)} {
		if len(bad) == len(packet) && bad[0] == 3 {
			bad[8] = 0
		}
		if _, accepted := ParseCookieEcho(bad); accepted {
			t.Fatalf("accepted malformed echo %x", bad)
		}
	}
}

func TestWorldActivityDiscriminatorExcludesKnownPackets(t *testing.T) {
	packet := make([]byte, 78)
	packet[0] = 0xc4
	if !LooksLikeWorldActivityPacket(packet) {
		t.Fatal("ordinary 78-byte world packet rejected")
	}
	for _, kind := range []byte{0x06, 0x0e, 0x0d, 0x01} {
		packet[0], packet[1] = kind, 2
		if LooksLikeWorldActivityPacket(packet) {
			t.Fatalf("known Demonware kind %02x accepted", kind)
		}
	}
}

func TestEchoResponseEnforcesExactPayloadLength(t *testing.T) {
	valid := make([]byte, peerIntroductionLength)
	valid[0], valid[1], valid[2] = 0x0d, 0x02, 0x00
	valid[3] = 0xaa
	got, ok := EchoResponse(valid, 0x0d, 0x0c)
	if !ok || len(got) != peerIntroductionLength || got[0] != 0x0c || valid[0] != 0x0d {
		t.Fatalf("valid echo failed: ok=%v len=%d", ok, len(got))
	}
	for _, length := range []int{0, 2, 3, 28, 30, 1500} {
		bad := make([]byte, length)
		if length >= 3 {
			bad[0], bad[1], bad[2] = 0x0d, 0x02, 0x00
		}
		if _, ok := EchoResponse(bad, 0x0d, 0x0c); ok {
			t.Fatalf("EchoResponse accepted length %d", length)
		}
	}
}

func TestWireHelpersBoundsChecks(t *testing.T) {
	for _, length := range []int{0, 8, 15} {
		if got := BDDTLSAuthenticationInput(make([]byte, length)); got != nil {
			t.Fatalf("BDDTLSAuthenticationInput(%d) = %x, want nil", length, got)
		}
	}
	packet := make([]byte, 20)
	for i := range packet {
		packet[i] = byte(i)
	}
	auth := BDDTLSAuthenticationInput(packet)
	if len(auth) != 12 || !bytes.Equal(auth[:8], packet[:8]) || !bytes.Equal(auth[8:], packet[16:]) {
		t.Fatalf("BDDTLSAuthenticationInput(20) = %x", auth)
	}

	for _, length := range []int{0, 4, 5, 11, 12} {
		attrs := WorldActivityLogAttributes("127.0.0.1:3074", "127.0.0.1:4000", make([]byte, length))
		if len(attrs) == 0 {
			t.Fatalf("WorldActivityLogAttributes(%d) returned empty slice", length)
		}
	}

	stunReq := make([]byte, 20)
	stunReq[1] = 0x01
	stunReq[4], stunReq[5], stunReq[6], stunReq[7] = 0x21, 0x12, 0xa4, 0x42
	resp, err := BindingResponse(stunReq, nil)
	if err != nil || len(resp) != 20 {
		t.Fatalf("BindingResponse(nil remote) = (%x, %v), want 20-byte header", resp, err)
	}
}
