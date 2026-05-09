package lobby

import (
	"encoding/binary"
	"testing"
)

func TestServerHeaderAckFrameCarriesParserPaddingByte(t *testing.T) {
	got := serverHeaderAck("")
	if len(got) != 26 {
		t.Fatalf("serverHeaderAck length = %d, want 26", len(got))
	}
	if binary.LittleEndian.Uint32(got[:4]) != 22 {
		t.Fatalf("frame length prefix = %d, want 22", binary.LittleEndian.Uint32(got[:4]))
	}
	if got[4] != 0xab {
		t.Fatalf("frame marker = %#x, want 0xab", got[4])
	}
	if got[5] != 0x81 {
		t.Fatalf("frame type = %#x, want 0x81", got[5])
	}
	if binary.LittleEndian.Uint32(got[6:10]) != 210 {
		t.Fatalf("selected protocol = %d, want 210", binary.LittleEndian.Uint32(got[6:10]))
	}
}

func TestServerHeaderAckRawDiagnosticMode(t *testing.T) {
	got := serverHeaderAck("raw")
	if len(got) != 20 {
		t.Fatalf("raw serverHeaderAck length = %d, want 20", len(got))
	}
	if binary.LittleEndian.Uint32(got[:4]) != 210 {
		t.Fatalf("raw selected protocol = %d, want 210", binary.LittleEndian.Uint32(got[:4]))
	}
}

func TestServerAuthDoneFrame(t *testing.T) {
	responseID := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	got := serverAuthDone(responseID)
	if len(got) != 14 {
		t.Fatalf("serverAuthDone length = %d, want 14", len(got))
	}
	if binary.LittleEndian.Uint32(got[:4]) != 10 {
		t.Fatalf("frame length prefix = %d, want 10", binary.LittleEndian.Uint32(got[:4]))
	}
	if got[4] != 0xab || got[5] != 0x83 {
		t.Fatalf("frame header = %x, want ab83", got[4:6])
	}
	if string(got[6:]) != string(responseID[:]) {
		t.Fatalf("response id = %x, want %x", got[6:], responseID)
	}
}
