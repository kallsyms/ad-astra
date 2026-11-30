package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type arraySenseFixture struct {
	Source       string `json:"source"`
	Frame        int    `json:"frame"`
	DynamicStart int    `json:"dynamic_value_start_bit"`
	Preceding    int    `json:"preceding_records"`
	BodyHex      string `json:"body_hex"`
}

func arraySenseFixtures(t *testing.T) []arraySenseFixture {
	t.Helper()
	p, e := resolveRepoRelativePath("progress_logs/mission-player-state-20260917-evidence/warmind-array-sensed-values.json")
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		Cases []arraySenseFixture `json:"cases"`
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	if len(f.Cases) != 4 {
		t.Fatalf("fixture count=%d", len(f.Cases))
	}
	return f.Cases
}

func TestStoryArraySensedNativeAndLive(t *testing.T) {
	t.Parallel()
	for _, f := range arraySenseFixtures(t) {
		t.Run(fmt.Sprintf("%s_%d", f.Source, f.Frame), func(t *testing.T) {
			b, e := hex.DecodeString(f.BodyHex)
			if e != nil {
				t.Fatal(e)
			}
			d, e := DecodeStorySense(b)
			if e != nil {
				t.Fatal(e)
			}
			if d.Prefix != 0 || len(d.Records) != f.Preceding+1 {
				t.Fatalf("unexpected batch %+v", d)
			}
			r := d.Records[len(d.Records)-1]
			wantSequence, wantValue := uint32(1), int32(0)
			if f.Frame == 60658 {
				wantSequence = 2
			}
			if f.Frame == 60666 {
				wantSequence, wantValue = 3, 1
			}
			if r.Sensor != (StorySensorKey{0x85639451, 4, 48}) || r.Sequence != wantSequence || len(r.Values) != 2 || r.Values[1].Schema != 0x808014b3 || len(r.Values[1].Integers) != 1 || r.Values[1].Integers[0] != wantValue {
				t.Fatalf("array record %+v", r)
			}
			if _, ok := warmindDefenseEvent(r); ok {
				t.Fatal("numeric sensed argument became completion")
			}
			if f.Preceding == 37 {
				found := false
				for _, s := range d.Records {
					if s.Sensor == (StorySensorKey{0x85639451, 1, 16}) {
						found = s.Sequence == 1 && s.NativeFields[7] == 1
					}
				}
				if !found {
					t.Fatal("initial squad16 record lost")
				}
			}
			for n := 0; n < len(b); n++ {
				if _, e := DecodeStorySense(b[:n]); e == nil {
					t.Fatalf("accepted truncation at%d", n)
				}
			}
		})
	}
}

func TestStoryArraySensedCoalescedTrailingRecord(t *testing.T) {
	t.Parallel()
	var f arraySenseFixture
	for _, v := range arraySenseFixtures(t) {
		if v.Frame == 60666 {
			f = v
		}
	}
	b, _ := hex.DecodeString(f.BodyHex)
	// Replace the native batch terminator after the six-bit scalar and sequence
	// with a known native60744 record. No search or byte-alignment assumption.
	prefixBits := f.DynamicStart + 6 + 32
	final, _ := hex.DecodeString("0030ac728a21600c300000002800000000000000100000000000000010")
	var w SchemaBitWriter
	for i := 0; i < prefixBits; i++ {
		w.WriteBit(readMSBUintBits(b, i, 1) != 0)
	}
	// 60744 contains10 prefix bits, one220-bit complete record, then terminator.
	// Copy through its known terminator; remaining source bits are zero padding.
	for i := 10; i < 231; i++ {
		w.WriteBit(readMSBUintBits(final, i, 1) != 0)
	}
	d, e := DecodeStorySense(w.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Records) != 2 {
		t.Fatalf("trailing record lost: %+v", d)
	}
	if _, ok := warmindDefenseEvent(d.Records[0]); ok {
		t.Fatal("argument update falsely completes")
	}
	if _, ok := warmindDefenseEvent(d.Records[1]); !ok {
		t.Fatalf("trailing native destruction lost: %+v", d.Records[1])
	}
}
