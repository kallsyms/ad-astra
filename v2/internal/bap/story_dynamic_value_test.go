package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestStoryDynamicQuantizedValuePreservesFollowingRecords(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("captures/ps3/analysis/peer-parity-20260929/dynamic-value-244d.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		BodyHex string `json:"body_hex"`
		Start   int    `json:"dynamic_value_start_bit"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	index := -1
	for i, record := range update.Records {
		for _, value := range record.Values {
			if value.Schema != 0x8080244d {
				continue
			}
			index = i
			if !value.Bool || !reflect.DeepEqual(value.Integers, []int32{-2, 1, 1}) || value.Unknown0CQuantized == nil || *value.Unknown0CQuantized != 0 || record.Sequence != 1 {
				t.Fatalf("dynamic value lost native fields: %+v", value)
			}
		}
	}
	if index < 0 || len(update.Records)-index != 4 {
		t.Fatal("dynamic extent swallowed the three following records")
	}
	for i, record := range update.Records[index+1:] {
		t.Logf("following%d key%+v sequence%d", i, record.Sensor, record.Sequence)
		if record.Sequence != 2 || record.Sensor != (StorySensorKey{0x75179c09, 1, []int{20, 25, 29}[i]}) {
			t.Fatal("following sensed identity or sequence changed")
		}
	}
	// Preserve absent versus present-zero. Remove exactly this optional field's
	// four data bits while keeping the original following records and sequence.
	const mandatoryBits = 6 + 1 + 32 + 32
	r := newBubbleReader(body)
	var absent SchemaBitWriter
	writeOpaqueBits(&absent, readOpaqueBits(r, fixture.Start+mandatoryBits), fixture.Start+mandatoryBits)
	absent.WriteBit(false)
	r.Position += 5
	remaining := len(body)*8 - r.Position
	writeOpaqueBits(&absent, readOpaqueBits(r, remaining), remaining)
	without, err := DecodeStorySense(absent.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(without.Records) != len(update.Records) || !reflect.DeepEqual(without.Records[index+1:], update.Records[index+1:]) {
		t.Fatal("absent optional field shifted the following records")
	}
	for _, value := range without.Records[index].Values {
		if value.Schema == 0x8080244d && value.Unknown0CQuantized != nil {
			t.Fatal("absent quantized value became present zero")
		}
	}
	for n := 0; n < len(body); n++ {
		if _, err := DecodeStorySense(body[:n]); err == nil {
			t.Fatalf("accepted truncated input at%d", n)
		}
	}
}
