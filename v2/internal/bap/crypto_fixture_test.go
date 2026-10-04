package bap

import "crypto/aes"

// Offline injected sessions use deterministic material; network handshakes do not.
func sessionPlaintext() []byte {
	const marker = "d1-local-bap-session"
	const ciphertextLen = 0x20

	plaintext := make([]byte, ciphertextLen)
	copy(plaintext, []byte(marker))
	pad := aes.BlockSize - (len(marker) % aes.BlockSize)
	for i := len(plaintext) - pad; i < len(plaintext); i++ {
		plaintext[i] = byte(pad)
	}
	return plaintext
}
