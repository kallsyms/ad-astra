package stun

import "github.com/kallsyms/ad-astra/internal/stunwire"

// DecodeCapturedP2P uses the same authenticated codec as live v1.24 transport.
// Capture tools supply private keys logged at cipher initialization; they never
// use payload shape to select a successful decryption.
func DecodeCapturedP2P(packet, cipherKey, hmacKey []byte) ([]byte, error) {
	return stunwire.DecodeBDDTLSData(packet, cipherKey, hmacKey)
}
