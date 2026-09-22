package stunwire

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

const (
	bdDTLSInit            = 0x01
	bdDTLSData            = 0x06
	natTraversalKeepAlive = 0x0e
	peerIntroRequest      = 0x0d
	bdDTLSVersion         = 0x02
	bdDTLSInitAck         = 0x02
	bdDTLSCookieEcho      = 0x03
	bdDTLSCookieAck       = 0x04
	bdDTLSPublicKeyLength = 100
)

// LooksLikeWorldActivityPacket is the observed 78-byte world UDP discriminator.
// These exclusions prevent known Demonware packets of the same length from
// being mislabeled as activity traffic.
func LooksLikeWorldActivityPacket(packet []byte) bool {
	if len(packet) != 78 {
		return false
	}
	for _, kind := range [...]byte{bdDTLSData, natTraversalKeepAlive, peerIntroRequest, bdDTLSInit} {
		if packet[0] == kind && packet[1] == bdDTLSVersion {
			return false
		}
	}
	return true
}

// WorldActivityLogAttributes requires a packet accepted by LooksLikeWorldActivityPacket.
func WorldActivityLogAttributes(local, remote string, packet []byte) []any {
	sum := sha256.Sum256(packet)
	attrs := []any{
		"local", local,
		"remote", remote,
		"bytes", len(packet),
		"token", hex.EncodeToString(packet[:4]),
		"counter", packet[4],
		"payload_sha256_8", hex.EncodeToString(sum[:8]),
		"payload_head", hex.EncodeToString(packet[:min(len(packet), 16)]),
		"payload_tail", hex.EncodeToString(packet[max(0, len(packet)-16):]),
		"hex", hex.EncodeToString(packet),
	}
	if len(packet) >= 12 {
		attrs = append(attrs, "stable_head", hex.EncodeToString(packet[5:12]))
	}
	return attrs
}

// CookieEchoFields preserves the captured tail-relative layout. The >=108
// envelope bound and two fixed header bytes are the live listeners' admission
// rule; trailing extensions before the final key remain accepted.
type CookieEchoFields struct {
	ClientTag  [2]byte
	SecurityID [8]byte
	PublicKey  [bdDTLSPublicKeyLength]byte
}

func ParseCookieEcho(packet []byte) (CookieEchoFields, bool) {
	var fields CookieEchoFields
	if len(packet) < 108 || packet[0] != bdDTLSCookieEcho || packet[1] != bdDTLSVersion ||
		packet[8] != bdDTLSInitAck || packet[9] != bdDTLSVersion {
		return fields, false
	}
	copy(fields.ClientTag[:], packet[10:12])
	copy(fields.SecurityID[:], packet[len(packet)-108:len(packet)-100])
	copy(fields.PublicKey[:], packet[len(packet)-100:])
	return fields, true
}

func CookieAck(fields CookieEchoFields, serverPublicKey []byte) []byte {
	response := make([]byte, 0, 116)
	response = append(response, bdDTLSCookieAck, bdDTLSVersion)
	response = append(response, fields.ClientTag[:]...)
	response = append(response, 0, 0, 0, 0)
	response = append(response, serverPublicKey...)
	response = append(response, fields.SecurityID[:]...)
	return response
}

func EchoResponse(packet []byte, requestType, responseType byte) ([]byte, bool) {
	if len(packet) < 3 || packet[0] != requestType || packet[1] != bdDTLSVersion || packet[2] != 0 {
		return nil, false
	}
	response := append([]byte(nil), packet...)
	response[0] = responseType
	return response, true
}

func AckPayload(sequence uint32) []byte {
	out := make([]byte, 6)
	binary.LittleEndian.PutUint16(out[:2], 1)
	binary.LittleEndian.PutUint32(out[2:6], sequence)
	return out
}

func AckPairPayload(firstSequence, secondSequence uint32) []byte {
	out := make([]byte, 12)
	copy(out[:6], AckPayload(firstSequence))
	copy(out[6:], AckPayload(secondSequence))
	return out
}

func OpenPayload(clientPlaintext []byte) []byte {
	out := make([]byte, 48)
	sum := sha256.Sum256(clientPlaintext)
	copy(out[:16], sum[:16])
	if len(clientPlaintext) >= 64 {
		copy(out[16:], clientPlaintext[32:64])
	} else if len(clientPlaintext) >= 48 {
		copy(out[16:], clientPlaintext[16:48])
	}
	return out
}

func PeerReadyPayload(sequence uint32) []byte {
	out := make([]byte, 20)
	copy(out[:6], AckPayload(sequence))
	binary.LittleEndian.PutUint16(out[6:8], 3)
	return out
}
