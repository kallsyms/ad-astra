package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestApplyGeneratedResponseBodyFromCapture(t *testing.T) {
	payload := []byte{0x00, 0xc8, 0x00, 0xce, 0x18, 0x00, 0x00, 0x00, 0x01}
	t.Setenv(generatedResponseMutationEnv, "token=0x00ce,ordinal=1,op=body-from-capture,source=captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl,source_frame=254")

	if err := applyConfiguredGeneratedResponseMutations(0x00ce, 1, &payload); err != nil {
		t.Fatalf("applyConfiguredGeneratedResponseMutations: %v", err)
	}
	if len(payload) != 4177 {
		t.Fatalf("payload len = %d, want 4177", len(payload))
	}
	sum := sha256.Sum256(payload)
	if got := hex.EncodeToString(sum[:4]); got != "bfd855c8" {
		t.Fatalf("payload sha8 = %s, want bfd855c8", got)
	}
}

func TestGeneratedResponseMutationIgnoresOtherOrdinal(t *testing.T) {
	payload := []byte{0x00, 0xc8, 0x00, 0xce, 0x18, 0x00, 0x00, 0x00, 0x01}
	original := append([]byte(nil), payload...)
	t.Setenv(generatedResponseMutationEnv, "token=0x00ce,ordinal=2,op=body-from-capture,source=captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl,source_frame=254")

	if err := applyConfiguredGeneratedResponseMutations(0x00ce, 1, &payload); err != nil {
		t.Fatalf("applyConfiguredGeneratedResponseMutations: %v", err)
	}
	if string(payload) != string(original) {
		t.Fatalf("payload changed for non-matching ordinal: %x", payload)
	}
}
