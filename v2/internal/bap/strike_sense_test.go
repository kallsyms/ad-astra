package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func TestStrikeSenseNativeHeadersAndFamily37(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("progress_logs/2026-09-19-strike-sense-fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Frame, Prefix, Records int
			Body                   string `json:"body_hex"`
			LastKey                string `json:"last_key"`
			LastVariant            int    `json:"last_variant"`
			LastIndex              int    `json:"last_index"`
			LastSequence           uint32 `json:"last_sequence"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 8 {
		t.Fatalf("cases=%d", len(fixture.Cases))
	}
	for i, f := range fixture.Cases {
		t.Run(fmt.Sprintf("frame%d_%d", f.Frame, i), func(t *testing.T) {
			body, err := hex.DecodeString(f.Body)
			if err != nil {
				t.Fatal(err)
			}
			got, err := DecodeStorySense(body)
			if err != nil {
				t.Fatal(err)
			}
			if int(got.Prefix) != f.Prefix || len(got.Records) != f.Records {
				t.Fatalf("header/count: %+v", got)
			}
			key, err := strconv.ParseUint(f.LastKey, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			last := got.Records[len(got.Records)-1]
			if last.Sensor != (StorySensorKey{uint32(key), f.LastVariant, f.LastIndex}) || last.Sequence != f.LastSequence {
				t.Fatalf("trailing record lost: %+v", last)
			}
			if i == 0 || f.Frame == 8890 {
				first := got.Records[0]
				want := uint64(1)
				if f.Frame == 8890 {
					want = 2
				}
				if first.Sensor != (StorySensorKey{0x634863c2, 37, 21}) || first.NativeFields[0] != want || first.Sequence != uint32(want) {
					t.Fatalf("family37: %+v", first)
				}
			}
			for n := 0; n < len(body); n++ {
				if _, err := DecodeStorySense(body[:n]); err == nil {
					t.Fatalf("accepted truncation%d", n)
				}
			}
			bad := append([]byte(nil), body...)
			bad[1] |= 0x40 // Native writer's required zero at bit9.
			if _, err := DecodeStorySense(bad); err == nil {
				t.Fatal("accepted unsupported header marker")
			}
			// Same bounded layout supports every byte value, not just observed1/2.
			for _, prefix := range []uint16{0, 2, 4, 510, 512, 514, 516, 1022} {
				copy(bad, body)
				bad[0] = byte(prefix >> 2)
				bad[1] = (bad[1] & 0x3f) | byte(prefix<<6)
				d, err := DecodeStorySense(bad)
				if err != nil || d.Prefix != prefix || len(d.Records) != len(got.Records) {
					t.Fatalf("byte header%d: %+v %v", prefix, d, err)
				}
			}
		})
	}
}

func TestStrikeSenseFamily37Metadata(t *testing.T) {
	t.Parallel()
	// Retail descriptors011a0f58 and0115a90c:31-bit scalar plus a mandatory
	// (32,7,16)-bit resource reference. No presence flags or variable arrays.
	s := selectedSchemas[0x8080228d]
	if len(s.Fields) != 2 || s.Fields[0].Presence || s.Fields[0].Width != 31 || s.Fields[1].Presence || s.Fields[1].Nested != 0x808004b1 {
		t.Fatalf("family37 schema: %+v", s)
	}
	r := selectedSchemas[0x808004b1]
	if len(r.Fields) != 3 {
		t.Fatalf("reference schema: %+v", r)
	}
	for i, w := range []int{32, 7, 16} {
		if r.Fields[i].Presence || r.Fields[i].Width != w || r.Fields[i].Nested != 0 {
			t.Fatalf("reference field%d: %+v", i, r.Fields[i])
		}
	}
}
