package stun

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"encoding/binary"
	"fmt"
)

// DecodeCapturedP2P authenticates and decrypts a v1.24 bdDTLS data packet using
// keys logged at cipher initialization. Unlike the older live-server heuristic,
// it never guesses a key derivation or scores plaintext as a fabricated ACK.
// bdDTLSData::getIV (b5a7a0) hashes sequence LE + on-wire tag with Tiger.
// bdDTLSData::serialize (b5a97c) fills CBC padding with byte 1.
func DecodeCapturedP2P(packet, cipherKey, hmacKey []byte) ([]byte, error) {
	if len(packet) < 34 || packet[0] != 6 || packet[1] != 2 || (len(packet)-18)%16 != 0 {
		return nil, fmt.Errorf("invalid bdDTLS data frame")
	}
	length := int(binary.LittleEndian.Uint16(packet[16:18]))
	if length < 1 || length > len(packet)-18 || len(packet)-18-length >= 16 {
		return nil, fmt.Errorf("invalid bdDTLS encrypted length")
	}
	candidate := demonwareBDDTLSKeyCandidate{cipherKey: cipherKey, hmacKey: hmacKey, hmacKind: demonwareBDDTLSHMACMurmurBEBlocksLETailBEOut}
	if !hmac.Equal(packet[8:16], candidate.packetHMAC(demonwareBDDTLSHMACInputWithoutTag(packet))) {
		return nil, fmt.Errorf("bdDTLS authentication failed")
	}
	block, err := aes.NewCipher(cipherKey)
	if err != nil {
		return nil, err
	}
	iv := demonwareBDDTLSIV(block, packet[2:4], binary.LittleEndian.Uint32(packet[4:8]), demonwareBDDTLSIVTigerSeqLETagBE)
	out := append([]byte(nil), packet[18:]...)
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, out)
	if !bytes.Equal(out[length:], bytes.Repeat([]byte{1}, len(out)-length)) {
		return nil, fmt.Errorf("bdDTLS padding mismatch")
	}
	return out[:length], nil
}
