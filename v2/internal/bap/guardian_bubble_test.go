package bap

import (
	"bytes"
	"testing"
)

func TestPrivateAuthorityReleaseMergesChunksWithinSourceOnly(t *testing.T) {
	var pending bubbleRelease
	first := EntityAuthorityMask{SourceGroup: 12}
	first.Entities[7] = 1
	second := EntityAuthorityMask{SourceGroup: 12, UnknownKind: resourcePointer(int8(0))}
	second.Entities[7] = 2
	other := EntityAuthorityMask{SourceGroup: 13}
	other.Entities[15] = 8
	pending.addEntityAuthorityMask(first)
	pending.addEntityAuthorityMask(second)
	pending.addEntityAuthorityMask(other)
	pending.addEntityAuthorityMask(first)
	rows := pending.entityAuthorityClaims(91)
	if len(rows) != 2 {
		t.Fatal("source groups merged")
	}
	if rows[0][0] != 91 || rows[1][0] != 91 || rows[0][8] != 3 || rows[1][16] != 8 || rows[0][16] != 0 || rows[1][8] != 0 {
		t.Fatal("source masks or common epoch lost")
	}
	next := pending.entityAuthorityClaims(92)
	if next[0][0] != 92 || !bytes.Equal(rows[0][1:], next[0][1:]) {
		t.Fatal("next authority epoch changed mask ownership")
	}
}

func TestPrivateAuthorityMaskRejectsTruncationAndPadding(t *testing.T) {
	body := make([]byte, entityMaskBytes+2)
	body[0] = 23
	body[8] = 4
	body[len(body)-1] = 0x40
	value, err := parseEntityAuthorityMask(body, true)
	if err != nil || value.SourceGroup != 23 || value.Entities[7] != 4 || value.UnknownKind == nil || *value.UnknownKind != 1 {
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
