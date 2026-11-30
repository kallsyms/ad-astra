package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestDevilsLairWalkerScriptAuthority(t *testing.T) {
	t.Parallel()
	data, err := readDevilsLairProjection(bytes.NewReader(strikeProjectionFixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		frame, size, revision int
		selectors             []int
	}{{8813, 190, 1, []int{0, 9, 3, 3}}, {8895, 88, 2, []int{3, 8, 3, 9}}} {
		records, err := readInitialSensorRecords(data.rows[storyProjectionRow{1, tc.frame, tc.size}].Body)
		if err != nil {
			t.Fatal(err)
		}
		record := records[StorySensorKey{0x634863c2, 2, 6}]
		got, err := readDevilsLairActorAuthority(record)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Field6Present || got.Field6Revision != uint32(tc.revision) || got.Field6Offset != 0 || len(got.Scripts) != 4 {
			t.Fatalf("frame%d: %+v", tc.frame, got)
		}
		for i, e := range got.Scripts {
			if e.KeySelector != tc.selectors[i] || e.ValueSelector != 0 {
				t.Fatalf("frame%d entry%d: %+v", tc.frame, i, e)
			}
		}
		for n := 0; n < record.Bits; n++ {
			cut := initialSensorRecord{Data: record.Data[:(n+7)/8], Bits: n}
			if _, err := readDevilsLairActorAuthority(cut); err == nil {
				t.Fatalf("frame%d truncation%d accepted", tc.frame, n)
			}
		}
		for _, bit := range []int{got.Scripts[0].Start, got.Scripts[0].Start + 4} {
			bad := initialSensorRecord{Data: append([]byte(nil), record.Data...), Bits: record.Bits}
			width := 4
			if bit == got.Scripts[0].Start+4 {
				width = 2
			}
			writeMSBUintBits(bad.Data, bit, width, 0)
			if _, err := readDevilsLairActorAuthority(bad); err == nil {
				t.Fatal("invalid biased selector accepted")
			}
		}
		bad := initialSensorRecord{Data: append([]byte(nil), record.Data...), Bits: record.Bits}
		writeMSBUintBits(bad.Data, record.Bits-1, 1, 1)
		if _, err := readDevilsLairActorAuthority(bad); err == nil {
			t.Fatal("sensed payload accepted")
		}
	}
	for _, tc := range []struct {
		frame, size, index int
		raw                uint32
	}{{8818, 51, 74, 1}, {8845, 51, 74, 2}, {8870, 74, 74, 3}, {8906, 51, 75, 1}, {8929, 51, 75, 2}} {
		records, _ := readInitialSensorRecords(data.rows[storyProjectionRow{1, tc.frame, tc.size}].Body)
		got, err := readDevilsLairActorAuthority(records[StorySensorKey{0x634863c2, 2, 6}])
		if err != nil {
			t.Fatal(err)
		}
		if got.Field5Ref != (StorySensorKey{0x634863c2, 56, tc.index}) || got.Field5Value != tc.raw {
			t.Fatalf("frame%d route %+v", tc.frame, got)
		}
	}
}
func TestDevilsLairWalkerNativeInputReceipts(t *testing.T) {
	t.Parallel()
	var manifest struct {
		Inputs []struct {
			Frame                 int `json:"frame"`
			Variant, Index, Field int
			Value                 uint64
			Sequence              uint32
			Payload               string `json:"payload_hex"`
		} `json:"walker_inputs"`
	}
	if err := json.Unmarshal(bytes.SplitN(strikeProjectionFixture(t), []byte("\n"), 2)[0], &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Inputs) != 7 {
		t.Fatal("missing input receipts")
	}
	for _, e := range manifest.Inputs {
		raw, err := hex.DecodeString(e.Payload)
		if err != nil {
			t.Fatal(err)
		}
		req, err := ParseSelectedAccountRequest(raw)
		if err != nil {
			t.Fatal(err)
		}
		if req.Kind != SAKind06 {
			t.Fatal("not C06")
		}
		decoded, err := DecodeStorySense(raw[21:])
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, r := range decoded.Records {
			if r.Sensor == (StorySensorKey{0x634863c2, e.Variant, e.Index}) && r.Sequence == e.Sequence {
				value, present := r.NativeFields[e.Field]
				found = present && value == e.Value
			}
		}
		if !found {
			t.Fatalf("native input frame%d missing exact field/sequence", e.Frame)
		}
	}
}
