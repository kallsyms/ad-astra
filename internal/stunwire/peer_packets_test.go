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
