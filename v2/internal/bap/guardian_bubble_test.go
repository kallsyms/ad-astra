package bap

import (
	"testing"
)

func TestPrivateAuthorityMaskRejectsTruncationAndPadding(t *testing.T) {
	t.Parallel()
	body := make([]byte, entityMaskBytes+2)
	body[0] = 23
	body[8] = 4
	body[len(body)-1] = 0x40
	value, err := parseEntityAuthorityMask(body, true)
	if err != nil || value.SourceMapSlot != 23 || value.Entities[7] != 4 || value.UnknownKind == nil || *value.UnknownKind != 1 {
		t.Fatal("typed abandonment decode", err)
	}
	body[len(body)-1] |= 1
	if _, err := parseEntityAuthorityMask(body, true); err == nil {
		t.Fatal("nonzero padding accepted")
	}
	if _, err := parseEntityAuthorityMask(body[:len(body)-2], false); err == nil {
		t.Fatal("truncated mask accepted")
	}
}
