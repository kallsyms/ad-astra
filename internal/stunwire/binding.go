package stunwire

import (
	"encoding/binary"
	"fmt"
	"net"
)

const (
	bindingRequest  = 0x0001
	bindingResponse = 0x0101
	magicCookie     = 0x2112a442
	xorMappedAddr   = 0x0020
)

// BindingResponse echoes the transaction ID and reports the observed IPv4 endpoint.
func BindingResponse(packet []byte, remote *net.UDPAddr) ([]byte, error) {
	if len(packet) < 20 {
		return nil, fmt.Errorf("truncated STUN header")
	}
	msgType := binary.BigEndian.Uint16(packet[0:2])
	msgLen := int(binary.BigEndian.Uint16(packet[2:4]))
	cookie := binary.BigEndian.Uint32(packet[4:8])
	if msgType != bindingRequest {
		return nil, fmt.Errorf("unsupported message type 0x%04x", msgType)
	}
	if cookie != magicCookie {
		return nil, fmt.Errorf("unsupported magic cookie 0x%08x", cookie)
	}
	if len(packet) < 20+msgLen {
		return nil, fmt.Errorf("truncated packet: have %d want %d", len(packet), 20+msgLen)
	}

	response := make([]byte, 20, 32)
	binary.BigEndian.PutUint16(response[0:2], bindingResponse)
	binary.BigEndian.PutUint32(response[4:8], magicCookie)
	copy(response[8:20], packet[8:20])

	var ip4 net.IP
	if remote != nil {
		ip4 = remote.IP.To4()
	}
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

	return response, nil
}
