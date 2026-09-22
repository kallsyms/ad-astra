package wire

import (
	"bytes"
	"testing"
)

func TestRawVarintRewritePreservesOtherFields(t *testing.T) {
	// An extended field tag, a byte string, and a noncanonical but valid varint.
	payload := []byte{0x80, 0x01, 0x05, 0x12, 0x02, 0xaa, 0xbb, 0x18, 0x81, 0x00}
	raw, ok := RawVarintField(payload, 0, 0x18)
	if !ok || !bytes.Equal(raw, []byte{0x81, 0x00}) {
		t.Fatal(raw, ok)
	}
	rewritten, ok := ReplaceRawVarintField(payload, 0, 0x18, []byte{0x7f})
	if !ok || !bytes.Equal(rewritten, []byte{0x80, 0x01, 0x05, 0x12, 0x02, 0xaa, 0xbb, 0x18, 0x7f}) {
		t.Fatal(rewritten, ok)
	}
	if payload[8] != 0x81 {
		t.Fatal("input changed")
	}
}

func TestRawVarintRejectsMalformedPrefixes(t *testing.T) {
	for _, data := range [][]byte{
		{0x08, 0x80},
		{0x08, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02},
		{0x12, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f, 0x18, 1},
		{0x09, 1, 2, 3},
	} {
		if _, _, ok := RawVarintFieldBounds(data, 0, 0x18); ok {
			t.Fatalf("malformed prefix accepted: %x", data)
		}
		if _, err := Parse(data); err == nil {
			t.Fatalf("parser accepted malformed field: %x", data)
		}
	}
	if _, _, ok := RawVarintFieldBounds([]byte{0x18, 1}, -1, 0x18); ok {
		t.Fatal("negative offset accepted")
	}
}
