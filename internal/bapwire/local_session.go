package bapwire

import "crypto/aes"

// MustSealLocalSessionRecord constructs the deterministic local/replay login
// envelope. Live callers select their own session keys before invoking it.
func MustSealLocalSessionRecord(plaintext, key, macKey []byte) []byte {
	if len(plaintext) != 0x20 {
		panic("bap: session plaintext must be exactly one login record ciphertext block")
	}
	iv := make([]byte, aes.BlockSize)
	copy(iv, "d1-local-bap-iv")
	record, err := SealCBCRecord(plaintext, iv, key, macKey)
	if err != nil {
		panic(err)
	}
	return record
}
