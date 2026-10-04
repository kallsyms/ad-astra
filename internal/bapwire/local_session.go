package bapwire

import (
	"crypto/aes"
	"crypto/rand"
)

// NewSessionRecord generates transport material independently for every socket,
// including explicitly insecure local sessions. Four PKCS#7 bytes complete the
// native 28-byte session material to the required AES block boundary.
func NewSessionRecord(keys TokenKeys) ([]byte, []byte, error) {
	plaintext := make([]byte, 32)
	if _, err := rand.Read(plaintext[:28]); err != nil {
		return nil, nil, err
	}
	for i := 28; i < len(plaintext); i++ {
		plaintext[i] = 4
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, nil, err
	}
	record, err := SealCBCRecord(plaintext, iv, keys.Key[:], keys.MACKey[:])
	return plaintext, record, err
}
