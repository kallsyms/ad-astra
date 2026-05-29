package stun

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"syscall"
	"time"
)

const (
	bindingRequest  = 0x0001
	bindingResponse = 0x0101
	magicCookie     = 0x2112a442
	xorMappedAddr   = 0x0020

	demonwareNATDiscoveryRequest   = 0x14
	demonwareNATDiscoveryResponse  = 0x15
	demonwareNATDiscoveryVersion   = 0x02
	demonwareIPDiscoveryPacket     = 0x1e
	demonwareIPDiscoveryVersion    = 0x02
	demonwareNATTraversalKeepAlive = 0x0e
	demonwareSockAddrWireLen       = 6
)

type Server struct {
	Addr string
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	addr := s.Addr
	if addr == "" {
		addr = "127.0.0.1:3478"
	}

	listenConfig := net.ListenConfig{Control: setReusePort}
	packetConn, err := listenConfig.ListenPacket(ctx, "udp", addr)
	if err != nil {
		return err
	}
	conn, ok := packetConn.(*net.UDPConn)
	if !ok {
		_ = packetConn.Close()
		return fmt.Errorf("unexpected packet connection type %T", packetConn)
	}
	defer conn.Close()

	slog.Info("listening", "scheme", "stun/udp", "addr", conn.LocalAddr().String())
	go func() {
		<-ctx.Done()
		_ = conn.SetDeadline(time.Now())
	}()

	buf := make([]byte, 1500)
	for {
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if err := handlePacket(conn, remote, buf[:n]); err != nil {
			slog.Warn("stun packet ignored", "remote", remote.String(), "err", err)
		}
	}
}

func handlePacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	if looksLikeDemonwareNATTraversalKeepAlive(packet) {
		slog.Info("demonware nat traversal keepalive",
			"local", conn.LocalAddr().String(),
			"remote", remote.String(),
			"hex", hex.EncodeToString(packet),
		)
		return nil
	}
	if response, ok := demonwareSignonNATProbeResponse(packet); ok {
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware signon nat probe response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}
	if len(packet) < 20 {
		return handleDemonwareNATPacket(conn, remote, packet)
	}
	msgType := binary.BigEndian.Uint16(packet[0:2])
	msgLen := int(binary.BigEndian.Uint16(packet[2:4]))
	cookie := binary.BigEndian.Uint32(packet[4:8])
	if msgType != bindingRequest {
		return fmt.Errorf("unsupported message type 0x%04x", msgType)
	}
	if cookie != magicCookie {
		return fmt.Errorf("unsupported magic cookie 0x%08x", cookie)
	}
	if len(packet) < 20+msgLen {
		return fmt.Errorf("truncated packet: have %d want %d", len(packet), 20+msgLen)
	}

	response := make([]byte, 20, 32)
	binary.BigEndian.PutUint16(response[0:2], bindingResponse)
	binary.BigEndian.PutUint32(response[4:8], magicCookie)
	copy(response[8:20], packet[8:20])

	ip4 := remote.IP.To4()
	if ip4 != nil {
		attr := make([]byte, 12)
		binary.BigEndian.PutUint16(attr[0:2], xorMappedAddr)
		binary.BigEndian.PutUint16(attr[2:4], 8)
		attr[5] = 0x01
		binary.BigEndian.PutUint16(attr[6:8], uint16(remote.Port)^(magicCookie>>16))
		ip := binary.BigEndian.Uint32(ip4) ^ magicCookie
		binary.BigEndian.PutUint32(attr[8:12], ip)
		response = append(response, attr...)
		binary.BigEndian.PutUint16(response[2:4], uint16(len(response)-20))
	}

	_, err := conn.WriteToUDP(response, remote)
	if err == nil {
		slog.Info("stun binding response", "remote", remote.String())
	}
	return err
}

func looksLikeDemonwareNATTraversalKeepAlive(packet []byte) bool {
	return len(packet) >= 29 &&
		packet[0] == demonwareNATTraversalKeepAlive &&
		packet[1] == demonwareNATDiscoveryVersion &&
		packet[2] == 0x00
}

func demonwareSignonNATProbeResponse(packet []byte) ([]byte, bool) {
	if len(packet) != 4 || packet[0] != 0x00 || packet[1] != 0x01 || packet[2] != 0x00 {
		return nil, false
	}

	switch packet[3] {
	case 0x01:
		return append(append([]byte(nil), packet...), []byte{
			0x1d, 0x41, 0x95, 0xb6,
			0xff, 0xdd, 0x76, 0xc3,
			0xf6, 0xbc, 0xf6, 0xbc,
		}...), true
	case 0x04:
		return append(append([]byte(nil), packet...), []byte{
			0x1d, 0x41, 0x95, 0xb6,
			0x57, 0xfa, 0x76, 0xc3,
			0xf6, 0xbc, 0xf6, 0xbc,
		}...), true
	default:
		return nil, false
	}
}

func handleDemonwareNATPacket(conn *net.UDPConn, remote *net.UDPAddr, packet []byte) error {
	slog.Info("demonware nat packet",
		"local", conn.LocalAddr().String(),
		"remote", remote.String(),
		"hex", hex.EncodeToString(packet),
	)

	if len(packet) == 3 && packet[0] == demonwareIPDiscoveryPacket && packet[1] == 0x03 && packet[2] == 0x00 {
		response := buildDemonwareIPDiscoveryResponse(remote)
		_, err := conn.WriteToUDP(response, remote)
		if err == nil {
			slog.Info("demonware ip discovery response",
				"local", conn.LocalAddr().String(),
				"remote", remote.String(),
				"hex", hex.EncodeToString(response),
			)
		}
		return err
	}

	if len(packet) != 4 ||
		packet[0] != demonwareNATDiscoveryRequest ||
		packet[1] != demonwareNATDiscoveryVersion ||
		packet[2] != 0x00 {
		return nil
	}

	local := localUDPAddr(conn)
	if local == nil {
		local = &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0}
	}

	response := buildDemonwareNATDiscoveryResponse(remote, local)

	source := conn
	closeSource := false
	if packet[3] == 0x03 {
		altSource, err := net.ListenUDP("udp", alternateSourceAddr(local))
		if err != nil {
			return fmt.Errorf("open alternate NAT discovery source: %w", err)
		}
		source = altSource
		closeSource = true
	}
	if closeSource {
		defer source.Close()
	}

	_, err := source.WriteToUDP(response, remote)
	if err == nil {
		slog.Info("demonware nat discovery response",
			"local", conn.LocalAddr().String(),
			"source", source.LocalAddr().String(),
			"remote", remote.String(),
			"test", packet[3],
			"hex", hex.EncodeToString(response),
		)
	}
	return err
}

func localUDPAddr(conn *net.UDPConn) *net.UDPAddr {
	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return nil
	}
	return addr
}

func alternateSourceAddr(primary *net.UDPAddr) *net.UDPAddr {
	ip := primary.IP
	if ip == nil || ip.IsUnspecified() {
		ip = net.IPv4(127, 0, 0, 1)
	}
	return &net.UDPAddr{IP: ip, Port: primary.Port + 1}
}

func buildDemonwareNATDiscoveryResponse(mapped, server *net.UDPAddr) []byte {
	response := make([]byte, 0, 3+(demonwareSockAddrWireLen*2))
	response = append(response, demonwareNATDiscoveryResponse, demonwareNATDiscoveryVersion, 0x00)
	response = appendDemonwareSockAddr(response, mapped)
	response = appendDemonwareSockAddr(response, server)
	return response
}

func buildDemonwareIPDiscoveryResponse(mapped *net.UDPAddr) []byte {
	response := make([]byte, 0, 3+demonwareSockAddrWireLen)
	response = append(response, demonwareIPDiscoveryPacket, demonwareIPDiscoveryVersion, 0x00)
	response = appendDemonwareSockAddr(response, mapped)
	return response
}

func appendDemonwareSockAddr(dst []byte, addr *net.UDPAddr) []byte {
	ip4 := addr.IP.To4()
	if ip4 == nil {
		ip4 = net.IPv4(127, 0, 0, 1)
	}

	dst = append(dst, ip4...)
	port := addr.Port
	dst = append(dst, byte(port), byte(port>>8))
	return dst
}

func setReusePort(network, address string, c syscall.RawConn) error {
	var controlErr error
	if err := c.Control(func(fd uintptr) {
		if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
			controlErr = err
			return
		}
		if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEPORT, 1); err != nil {
			controlErr = err
			return
		}
	}); err != nil {
		return err
	}
	return controlErr
}
