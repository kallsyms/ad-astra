package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// The May 28 replay challenge is a memory-range request, followed by PKCS#7
// padding and authenticated AES-CBC. These historical token keys and IV belong
// to frame 3822, captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl.
// This preserves the legacy replay envelope; v2 seals with the live token keys.
func noPeerApplicationChallengePayload20260528() ([]byte, error) {
	request := bapwire.ApplicationMemoryChallenge{
		Kind: 2, Nonce: 948147503,
		Parameters:  bapwire.ChallengeParameters{Unknown1: 1, Length: 11775, Unknown3: 1},
		MemoryRange: bapwire.ChallengeMemoryRange{Address: 0x18511c, Length: 11775},
	}
	return bapwire.SealPKCS7CBCRecord(request.Marshal(),
		[]byte{0xc5, 0x1e, 0xf0, 0x1c, 0x40, 0xa6, 0x2b, 0x4e, 0x00, 0x54, 0xed, 0x6d, 0x84, 0x8f, 0x07, 0xd7},
		[]byte{0xb8, 0xcc, 0x68, 0x2e, 0x6d, 0xac, 0xf1, 0x77, 0xdf, 0xe6, 0xe8, 0x0e, 0x66, 0xc7, 0xa6, 0x7f},
		[]byte{0x0f, 0x5e, 0xdd, 0xf5, 0xc6, 0x60, 0x8d, 0x47, 0xa8, 0x45, 0x53, 0xdb, 0xfa, 0x41, 0x33, 0xcb},
	)
}
