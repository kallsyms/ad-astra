package stunwire

import (
	"bytes"
	"net"
	"testing"
)

func TestSockAddrIPv4AndFallbackWidth(t *testing.T) {
	for _, ip := range []net.IP{net.IPv4(127, 0, 0, 1), net.ParseIP("::1"), nil} {
		got := AppendDemonwareSockAddr([]byte{9}, &net.UDPAddr{IP: ip, Port: 3074})
		if !bytes.Equal(got, []byte{9, 127, 0, 0, 1, 2, 12}) {
			t.Fatalf("address %v: %x", ip, got)
		}
	}
}
