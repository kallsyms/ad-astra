package stunwire

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

const (
	bdDTLSInit             = 0x01
	bdDTLSData             = 0x06
	natTraversalKeepAlive  = 0x0e
	peerIntroRequest       = 0x0d
	bdDTLSVersion          = 0x02
	bdDTLSInitAck          = 0x02
	bdDTLSCookieEcho       = 0x03
	bdDTLSCookieAck        = 0x04
	bdDTLSPublicKeyLength  = 100
	peerIntroductionLength = 29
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

// WorldActivityLogAttributes formats structured log fields for a world activity packet.
func WorldActivityLogAttributes(local, remote string, packet []byte) []any {
	sum := sha256.Sum256(packet)
	attrs := []any{
		"local", local,
		"remote", remote,
		"bytes", len(packet),
		"payload_sha256_8", hex.EncodeToString(sum[:8]),
		"payload_head", hex.EncodeToString(packet[:min(len(packet), 16)]),
		"payload_tail", hex.EncodeToString(packet[max(0, len(packet)-16):]),
		"hex", hex.EncodeToString(packet),
	}
	if len(packet) >= 5 {
		attrs = append(attrs,
			"token", hex.EncodeToString(packet[:4]),
			"counter", packet[4],
		)
	}
	if len(packet) >= 12 {
		attrs = append(attrs, "stable_head", hex.EncodeToString(packet[5:12]))
	}
	return attrs
}

// CookieEchoFields preserves all native fields instead of accepting arbitrary
// tail-relative extensions. Native 00b54920 reads exactly 199 wire bytes.
type CookieEchoFields struct {
	ReplyTag       [2]byte
	HeaderSequence uint32
	InitAck        InitAck
	Address        CommonAddress
	ClientTag      [2]byte
	SecurityID     [8]byte
	PublicKey      [bdDTLSPublicKeyLength]byte
}

func ParseCookieEcho(packet []byte) (CookieEchoFields, bool) {
	var fields CookieEchoFields
	if len(packet) != 199 || packet[0] != bdDTLSCookieEcho || packet[1] != bdDTLSVersion {
		return fields, false
	}
	var err error
	fields.InitAck, err = ParseInitAck(packet[8:60])
	if err != nil {
		return fields, false
	}
	fields.Address, err = ParseCommonAddress(packet[60:91])
	if err != nil {
		return fields, false
	}
	copy(fields.ReplyTag[:], packet[2:4])
	fields.HeaderSequence = binary.LittleEndian.Uint32(packet[4:8])
	fields.ClientTag = fields.InitAck.ReplyTag
	copy(fields.SecurityID[:], packet[91:99])
	copy(fields.PublicKey[:], packet[99:])
	return fields, true
}

func MarshalCookieEcho(ack InitAck, address CommonAddress, publicKey []byte) []byte {
	if len(publicKey) != bdDTLSPublicKeyLength {
		return nil
	}
	out := []byte{bdDTLSCookieEcho, bdDTLSVersion, ack.InitTag[0], ack.InitTag[1], 0, 0, 0, 0}
	out = append(out, ack.Marshal()...)
	out = append(out, address.Marshal()...)
	out = append(out, ack.SecurityID[:]...)
	return append(out, publicKey...)
}

func CookieAck(fields CookieEchoFields, serverPublicKey []byte) []byte {
	if len(serverPublicKey) != bdDTLSPublicKeyLength {
		return nil
	}
	ack := CookieAckFields{ReplyTag: fields.ClientTag, SecurityID: fields.SecurityID}
	copy(ack.PublicKey[:], serverPublicKey)
	return ack.Marshal()
}

func EchoResponse(packet []byte, requestType, responseType byte) ([]byte, bool) {
	if len(packet) != peerIntroductionLength || packet[0] != requestType || packet[1] != bdDTLSVersion || packet[2] != 0 {
		return nil, false
	}
	response := append([]byte(nil), packet...)
	response[0] = responseType
	return response, true
}
