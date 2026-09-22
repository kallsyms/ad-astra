package bitstream

import (
	"encoding/hex"
	"testing"
)

func TestSchemaBitWriterUsesMSBFirstOrder(t *testing.T) {
	var bits SchemaBitWriter

	bits.WriteBit(true)
	bits.WriteUint(1, 64)

	if bits.BitLen() != 65 {
		t.Fatalf("bit length = %d, want 65", bits.BitLen())
	}
	if got := hex.EncodeToString(bits.Bytes()); got != "800000000000000080" {
		t.Fatalf("schema bits = %s, want accepted keyed-row minimal payload", got)
	}

	reader := NewSchemaBitReader(bits.Bytes())
	present, err := reader.ReadBit()
	if err != nil {
		t.Fatal(err)
	}
	if !present {
		t.Fatal("first presence bit = false, want true")
	}
	value, err := reader.ReadUint(64)
	if err != nil {
		t.Fatal(err)
	}
	if value != 1 {
		t.Fatalf("read uint = %d, want 1", value)
	}
	if reader.BitOffset() != 65 {
		t.Fatalf("reader bit offset = %d, want 65", reader.BitOffset())
	}
}

func TestSchemaBitReaderRejectsOverread(t *testing.T) {
	reader := NewSchemaBitReader([]byte{0x80})
	if _, err := reader.ReadUint(9); err == nil {
		t.Fatal("ReadUint accepted more bits than the buffer contains")
	}
}
