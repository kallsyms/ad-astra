package bap

import (
	"encoding/hex"
	"testing"
)

func TestControllerSenseHardwareAndLive(t *testing.T) {
	t.Parallel()
	// Hardware June 16 frame46769 and live P frame8415. Both are complete
	// single-record updates; the latter carries sparse quantized array slot21.
	for _, tc := range []struct {
		hex            string
		field4, slot21 int
	}{
		{"00283ac2c280a0066102660000002680", 1, -1},
		{"00283ac2c280a006603340000110000000be00", -1, 8},
	} {
		b, _ := hex.DecodeString(tc.hex)
		rows, err := DecodeControllerSense(b)
		if err != nil || len(rows) != 1 {
			t.Fatalf("%s: %+v %v", tc.hex, rows, err)
		}
		x := rows[0]
		if x.Sensor != (StorySensorKey{0x41d61614, 1, 25}) || x.Mode != 0 || x.State != 3 || x.Flags != [2]bool{true, true} || x.Sequence == 0 {
			t.Fatal(x)
		}
		if tc.field4 >= 0 && (x.Fields[4] == nil || int(*x.Fields[4]) != tc.field4) {
			t.Fatal(x)
		}
		if tc.slot21 >= 0 && (x.Values[21] == nil || int(*x.Values[21]) != tc.slot21) {
			t.Fatal(x)
		}
		for n := 0; n < len(b); n++ {
			if _, err := DecodeControllerSense(b[:n]); err == nil {
				t.Fatalf("accepted truncation %d", n)
			}
		}
		b = append(b, 0)
		if _, err := DecodeControllerSense(b); err == nil {
			t.Fatal("accepted extra byte")
		}
	}
	// Native frame46750 is a mixed-family batch. A partially decoded first
	// controller must never escape when the next record is unsupported.
	b, _ := hex.DecodeString("00283ac2c280a006603360800000000000255075858501c00ddffc000000a84200000058")
	if x, err := DecodeControllerSense(b); err == nil || x != nil {
		t.Fatal("accepted partial mixed batch", x, err)
	}
}
