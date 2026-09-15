package stun

import (
	"context"
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

func TestReusePortListener(t *testing.T) {
	config := net.ListenConfig{Control: setReusePort}
	first, err := config.ListenPacket(context.Background(), "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	// Check both options: on some platforms SO_REUSEADDR alone can allow the
	// second UDP bind, so a successful bind does not prove SO_REUSEPORT was set.
	raw, err := first.(*net.UDPConn).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var socketErr error
	var reuseAddr, reusePort int
	if err := raw.Control(func(fd uintptr) {
		reuseAddr, socketErr = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEADDR)
		if socketErr != nil {
			return
		}
		reusePort, socketErr = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEPORT)
	}); err != nil {
		t.Fatal(err)
	}
	if socketErr != nil {
		t.Fatal(socketErr)
	}
	// Darwin returns the option bit, whereas Linux returns one.
	if reuseAddr == 0 || reusePort == 0 {
		t.Fatalf("reuseaddr=%d reuseport=%d", reuseAddr, reusePort)
	}
	second, err := config.ListenPacket(context.Background(), "udp4", first.LocalAddr().String())
	if err != nil {
		t.Fatalf("bind shared UDP port: %v", err)
	}
	defer second.Close()
}
