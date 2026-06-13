package wire

import (
	"encoding/hex"
	"testing"
)

func TestEncoderAndParser(t *testing.T) {
	enc := NewEncoder()
	enc.Varint(1, 300)
	enc.Bytes(2, []byte("abc"))
	enc.Fixed32(3, 0xaabbccdd)
	enc.Fixed64(4, 0x0102030405060708)

	got := hex.EncodeToString(enc.BytesValue())
	want := "08ac0212036162631dddccbbaa210807060504030201"
	if got != want {
		t.Fatalf("encoded = %s, want %s", got, want)
	}

	fields, err := Parse(enc.BytesValue())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(fields) != 4 {
		t.Fatalf("field count = %d, want 4", len(fields))
	}
	if fields[0].Number != 1 || fields[0].Type != TypeVarint || fields[0].Value != 300 {
		t.Fatalf("field 1 = %+v", fields[0])
	}
	if fields[1].Number != 2 || fields[1].Type != TypeBytes || string(fields[1].Bytes) != "abc" {
		t.Fatalf("field 2 = %+v", fields[1])
	}
}
