package bitstream

import (
	"bytes"
	"testing"
)

func TestBigEndianShiftWidthAndEmpty(t *testing.T) {
	if got := ShiftLeftBE([]byte{0xff, 0xff}, 4, 1, 0x03); !bytes.Equal(got, []byte{0xf3}) {
		t.Fatalf("left shift low byte = %x, want f3", got)
	}
	if got := ShiftRightBE([]byte{0x12, 0x34}, 4, 2); !bytes.Equal(got, []byte{0x01, 0x23}) {
		t.Fatalf("right shift = %x, want 0123", got)
	}
	if got := ShiftLeftBE(nil, 2, 0, 1); got != nil {
		t.Fatalf("zero-width result = %x, want nil", got)
	}
	if got := ShiftRightBE(nil, 2, 2); !bytes.Equal(got, []byte{0, 0}) {
		t.Fatalf("empty input = %x, want 0000", got)
	}
}

func TestReplaceBitsAcrossByteBoundary(t *testing.T) {
	buf := []byte{0x0a, 0x80, 0x0a, 0x80}
	if !ReplaceAllEqualLengthBits(buf, []byte{0xa8}, []byte{0x52}) {
		t.Fatal("expected replacement at non-byte-aligned offsets")
	}
	if !bytes.Equal(buf, []byte{0x05, 0x20, 0x05, 0x20}) {
		t.Fatalf("replaced bits = %x, want 05200520", buf)
	}
	if ReplaceAllEqualLengthBits(buf, nil, nil) {
		t.Fatal("empty pattern should not replace")
	}
}

func TestReplaceBytesSkipsReplacedMatches(t *testing.T) {
	buf := []byte("aaaa")
	if !ReplaceAllEqualLength(buf, []byte("aa"), []byte("ab")) || string(buf) != "abab" {
		t.Fatalf("byte replacement = %q, want abab", buf)
	}
}
