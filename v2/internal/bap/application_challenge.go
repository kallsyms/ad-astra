package bap

import (
	"crypto/aes"
	"crypto/rand"
	"fmt"
	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// venusMissionApplicationChallengePlaintext is the authenticated plaintext
// from the first retail Venus activity handoff in frame 13911 of
// captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl. The
// captured envelope decrypts to this 29-byte protobuf-like request followed by
// PKCS#7 padding. Re-encrypting the request with the current SignOn token keys
// preserves the v1.24 memory-range challenge while binding it to the local BAP
// session instead of replaying another session's invalid MAC.
var venusMissionApplicationChallengePlaintext = (bapwire.ApplicationMemoryChallenge{
	Kind:        2,
	Nonce:       1090620353,
	Parameters:  bapwire.ChallengeParameters{Unknown1: 1, Length: 384, Unknown3: 1},
	MemoryRange: bapwire.ChallengeMemoryRange{Address: 0x51e720, Length: 384},
}).Marshal()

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

	return bapwire.SealPKCS7CBCRecord(plaintext, iv, key, macKey)
}
