package bitstream

import (
	"encoding/hex"
	"math"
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

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s did not panic", name)
		}
	}()
	fn()
}

func TestBitAtAndSetBitRejectNegativeAndOutOfRange(t *testing.T) {
	buf := []byte{0xff}
	for _, offset := range []int{-8, -7, -1, 8, 9} {
		assertPanics(t, "BitAt", func() { _ = BitAt(buf, offset) })
		assertPanics(t, "SetBit", func() { SetBit(buf, offset, 0) })
	}
	assertPanics(t, "BitAt empty", func() { _ = BitAt(nil, 0) })
	assertPanics(t, "SetBit empty", func() { SetBit(nil, 0, 1) })

	SetBit(buf, 0, 0)
	SetBit(buf, 7, 0)
	if buf[0] != 0x7e || BitAt(buf, 0) != 0 || BitAt(buf, 1) != 1 || BitAt(buf, 7) != 0 {
		t.Fatalf("unexpected buffer state: %02x", buf[0])
	}
}

func TestWriteUintAtRejectsOverflowRange(t *testing.T) {
	buf := make([]byte, 2)
	assertPanics(t, "overflow offset+width", func() { WriteUintAt(buf, math.MaxInt, 1, 1) })
	assertPanics(t, "overflow offset+64", func() { WriteUintAt(buf, math.MaxInt-10, 64, 1) })
	assertPanics(t, "negative offset", func() { WriteUintAt(buf, -1, 1, 1) })
	assertPanics(t, "negative width", func() { WriteUintAt(buf, 0, -1, 1) })
	assertPanics(t, "width > 64", func() { WriteUintAt(make([]byte, 16), 0, 65, 1) })
	assertPanics(t, "past end", func() { WriteUintAt(buf, 13, 4, 1) })

	WriteUintAt(buf, 4, 8, 0xa5)
	if got := ReadUintAt(buf, 4, 8); got != 0xa5 {
		t.Fatalf("ReadUintAt = %#x, want 0xa5", got)
	}
}
