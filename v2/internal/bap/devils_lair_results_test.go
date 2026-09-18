package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDevilsLairPostgameUsesOnlyStrikeController(t *testing.T) {
	native, _ := hex.DecodeString("d060000000116f04eba00000050080005e330020472771400000000ffffffff02393b8a01fffe047277140")
	baseline := initialSensorRecord{native, 341}
	for _, stage := range []string{"prepare", "present"} {
		got, n, err := rewriteDevilsLairPostgameController(baseline, stage, 5)
		if err != nil || n != 341 {
			t.Fatal(err, n)
		}
		for bit := 106; bit < 341; bit++ {
			if bitAt(got, bit) != bitAt(native, bit) {
				t.Fatalf("opaque tail changed at%d", bit)
			}
		}
		body, err := buildDevilsLairPostgameBody(stage, 5)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil || len(records) != 1 {
			t.Fatal("scope", err, len(records))
		}
		record, ok := records[StorySensorKey{Key: 0x4786c0e0, Variant: 16, Index: 3}]
		if !ok || record.Bits != n || !bytes.Equal(record.Data, got) {
			t.Fatal("wrong controller source")
		}
		// Warmind60774 final countdown and60901 results prove this exact prefix,
		// except the intentional reset=false. Their foreign map/tail are not used.
		wantHex := "dca0000001604727715fffffffc16620573fc040000220001922400811c9dc5000000003fffffffc08e4ee2807fff811c9dc50"
		if stage == "present" {
			wantHex = "e0a0000001604727715fffffffc16620573fc040000220001922400811c9dc5000000003fffffffc08e4ee2807fff811c9dc50"
		}
		want, _ := hex.DecodeString(wantHex)
		want[0] &^= 0x80
		for bit := 0; bit < 106; bit++ {
			if bitAt(got, bit) != bitAt(want, bit) {
				t.Fatalf("native prefix mismatch at%d", bit)
			}
		}
	}
	if !bytes.Equal(native, baseline.Data) {
		t.Fatal("input mutated")
	}
}

func TestDevilsLairPostgameRejectsUnknownLayoutAndRewind(t *testing.T) {
	source, _ := hex.DecodeString("d060000000116f04eba00000050080005e330020472771400000000ffffffff02393b8a01fffe047277140")
	for _, tc := range []struct {
		name   string
		bits   int
		mutate func([]byte)
	}{
		{"truncated", 340, func([]byte) {}},
		{"extra-bit", 342, func([]byte) {}},
		{"nonzero-padding", 341, func(b []byte) { b[42] |= 1 }},
		{"no-authority", 341, func(b []byte) { b[0] &^= 0x40 }},
		{"foreign-variable", 341, func(b []byte) { b[13] |= 1 }},
		{"unknown-index-vector", 341, func(b []byte) { b[42] |= 8 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := append([]byte(nil), source...)
			tc.mutate(b)
			if _, _, err := rewriteDevilsLairPostgameController(initialSensorRecord{b, tc.bits}, "present", 5); err == nil {
				t.Fatal("unsupported layout accepted")
			}
		})
	}
	for _, field3 := range []int32{-1, 0, 4} {
		if _, _, err := rewriteDevilsLairPostgameController(initialSensorRecord{source, 341}, "present", field3); err == nil {
			t.Fatal("rewind accepted", field3)
		}
	}
	if _, _, err := rewriteDevilsLairPostgameController(initialSensorRecord{source, 341}, "unknown", 5); err == nil {
		t.Fatal("unknown stage accepted")
	}
	// Explicit later lifetimes can keep their own monotonic field3.
	if _, _, err := rewriteDevilsLairPostgameController(initialSensorRecord{source, 341}, "present", 6); err != nil {
		t.Fatal(err)
	}
}
