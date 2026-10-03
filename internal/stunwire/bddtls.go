package stunwire

import (
	"bytes"
	"crypto/hmac"
	"encoding/binary"
	"fmt"
)

// DecodeBDDTLSData authenticates and decrypts a v1.24 bdDTLS data packet using
// keys derived at cipher initialization. Unlike research decoding,
// it never guesses a key derivation or scores plaintext as a fabricated ACK.
// bdDTLSData::getIV (b5a7a0) hashes sequence LE + on-wire tag with Tiger.
// bdDTLSData::serialize (b5a97c) fills CBC padding with byte 1.
// The MAC includes the routing tag and excludes only the MAC field itself.
// Callers still select the owned session by endpoint and routing tag.
func DecodeBDDTLSData(packet, cipherKey, hmacKey []byte) ([]byte, error) {
	if len(cipherKey) != 16 || len(hmacKey) != 24 {
		return nil, fmt.Errorf("bdDTLS requires 16-byte cipher and 24-byte MAC keys")
	}
	if len(packet) < 34 || packet[0] != 6 || packet[1] != 2 || (len(packet)-18)%16 != 0 {
		return nil, fmt.Errorf("invalid bdDTLS data frame")
	}
	length := int(binary.LittleEndian.Uint16(packet[16:18]))
	if length < 1 || length > len(packet)-18 || len(packet)-18-length >= 16 {
		return nil, fmt.Errorf("invalid bdDTLS encrypted length")
	}
	mac := PacketMAC(hmacKey, BDDTLSAuthenticationInput(packet), HMACMurmurBEBlocksLETailBEOut)
	if !hmac.Equal(packet[8:16], mac) {
		return nil, fmt.Errorf("bdDTLS authentication failed")
	}
	out, err := DecryptDataBlocks(cipherKey, packet[2:4], binary.LittleEndian.Uint32(packet[4:8]), IVTigerSeqLETagBE, packet[18:])
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(out[length:], bytes.Repeat([]byte{1}, len(out)-length)) {
		return nil, fmt.Errorf("bdDTLS padding mismatch")
	}
	return out[:length], nil
}

// BDDTLSKeys is the single established v1.24 session key pair. Algorithm choices
// belong to offline research, not live session negotiation.
type BDDTLSKeys struct {
	CipherKey []byte
	HMACKey   []byte
}

func EncryptBDDTLSData(cipherKey, hmacKey, tag []byte, sequence uint32, plaintext []byte) ([]byte, error) {
	if len(cipherKey) != 16 || len(hmacKey) != 24 {
		return nil, fmt.Errorf("bdDTLS requires 16-byte cipher and 24-byte MAC keys")
	}
	return EncryptDataPacket(cipherKey, hmacKey, HMACMurmurBEBlocksLETailBEOut, IVTigerSeqLETagBE, tag, sequence, plaintext)
}
