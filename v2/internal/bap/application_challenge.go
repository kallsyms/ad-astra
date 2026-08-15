package bap

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// venusMissionApplicationChallengePlaintext is the authenticated plaintext
// from the first retail Venus activity handoff in frame 13911 of
// captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl. The
// captured envelope decrypts to this 29-byte protobuf-like request followed by
// PKCS#7 padding. Re-encrypting the request with the current SignOn token keys
// preserves the v1.24 memory-range challenge while binding it to the local BAP
// session instead of replaying another session's invalid MAC.
var venusMissionApplicationChallengePlaintext = []byte{
	0x08, 0x02,
	0x10, 0xc1, 0x97, 0x86, 0x88, 0x04,
	0x1a, 0x09, 0x08, 0x01, 0x10, 0x80, 0x03, 0x18, 0x01, 0x20, 0x00,
	0x2a, 0x08, 0x08, 0xa0, 0xce, 0xc7, 0x02, 0x10, 0x80, 0x03,
}

func venusMissionApplicationChallengePayload() ([]byte, error) {
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, fmt.Errorf("generate application challenge IV: %w", err)
	}
	return buildApplicationChallengePayload(
		venusMissionApplicationChallengePlaintext,
		iv,
		retailBAPTokenKey,
		retailBAPTokenMACKey,
	)
}

func buildApplicationChallengePayload(plaintext, iv, key, macKey []byte) ([]byte, error) {
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("application challenge IV length = %d, want %d", len(iv), aes.BlockSize)
	}
	if len(key) < aes.BlockSize {
		return nil, fmt.Errorf("application challenge AES key length = %d, want at least %d", len(key), aes.BlockSize)
	}
	if len(macKey) < aes.BlockSize {
		return nil, fmt.Errorf("application challenge MAC key length = %d, want at least %d", len(macKey), aes.BlockSize)
	}

	paddingLen := aes.BlockSize - len(plaintext)%aes.BlockSize
	padded := make([]byte, len(plaintext)+paddingLen)
	copy(padded, plaintext)
	for i := len(plaintext); i < len(padded); i++ {
		padded[i] = byte(paddingLen)
	}

	// The client verifier uses the same envelope as the clear 0x1a login
	// record: u32be record length, 16-byte CBC IV, ciphertext, then a 32-byte
	// HMAC-SHA256. RecordLen excludes its own four-byte prefix.
	recordLen := len(padded) + 0x30
	payload := make([]byte, 4+recordLen)
	binary.BigEndian.PutUint32(payload[:4], uint32(recordLen))
	copy(payload[4:20], iv)

	block, err := aes.NewCipher(key[:aes.BlockSize])
	if err != nil {
		return nil, fmt.Errorf("create application challenge cipher: %w", err)
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(payload[20:20+len(padded)], padded)

	macStart := 20 + len(padded)
	mac := hmac.New(sha256.New, macKey[:aes.BlockSize])
	_, _ = mac.Write(payload[:macStart])
	copy(payload[macStart:], mac.Sum(nil))
	return payload, nil
}
