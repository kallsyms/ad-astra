package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestSelectedSenseValidatesAllCaptureRequests(t *testing.T) {
	for _, name := range selectedAccountKind06FixtureNames {
		fixture := loadSelectedAccountBurstFixtureForTest(t, name)
		req, update, ok := selectedSensePayload(fixture.CapturedRequestPayload)
		if !ok || len(update.Records) == 0 {
			t.Fatalf("could not decode %s", name)
		}
		if !selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, fixture.CapturedRequestPayload) {
			t.Fatalf("capture did not match itself: %s", name)
		}
		// Nonzero tail padding and every truncation must fail the actual matcher.
		corrupted := append([]byte(nil), fixture.CapturedRequestPayload...)
		corrupted[len(corrupted)-1] |= 1
		if selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, corrupted) {
			t.Fatalf("accepted nonzero tail in %s", name)
		}
		for n := range len(req.Body) {
			truncated := req
			truncated.Body = req.Body[:n]
			if selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, truncated.Marshal()) {
				t.Fatalf("accepted truncation %s at %d", name, n)
			}
		}
	}
}

func TestSelectedSenseReordersCompleteCapturedRecords(t *testing.T) {
	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_20)
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	_, data, _ := selectedAccountSchemaBody(req)
	r := newBubbleReader(data)
	r.u(10)
	type span struct{ start, end int }
	var records []span
	for range 4 {
		start := r.BitOffset()
		if !r.bit() {
			t.Fatal("missing captured record")
		}
		r.u(32)
		if family := int(r.u(7)) - 1; family != 1 {
			t.Fatal("expected captured squad", family)
		}
		r.u(16)
		if !r.bit() {
			t.Fatal("missing squad state")
		}
		if _, err := scanSelectedSchema(r, 0x80800357, -1, 0); err != nil {
			t.Fatal(err)
		}
		r.u(32)
		records = append(records, span{start, r.BitOffset()})
	}
	marshal := func(order []int) []byte {
		var w SchemaBitWriter
		w.WriteUint(0, 10)
		for _, i := range order {
			copySchemaBits(&w, data, records[i].start, records[i].end)
		}
		w.WriteBit(false)
		full := append(make([]byte, 4), w.Bytes()...)
		changed := req
		changed.Body = full[:len(full)-4]
		copy(changed.Trailer[:], full[len(full)-4:])
		return changed.Marshal()
	}
	if !selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, marshal([]int{3, 2, 1, 0})) {
		t.Fatal("record order changed replay selection")
	}
	if selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, marshal([]int{0, 1, 2, 2})) {
		t.Fatal("duplicate record replaced missing sensor")
	}
	if selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, marshal([]int{0, 1, 2, 3, 0})) {
		t.Fatal("extra record ignored")
	}
}

func TestSelectedSenseRetainsNestedFieldsAndSequence(t *testing.T) {
	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_12)
	req, update, ok := selectedSensePayload(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatal("decode failed")
	}
	record := update.Records[0]
	if record.SchemaFields[3].Children[2].Value != 2 || record.Sequence != 3 {
		t.Fatalf("lost nested field or sequence: %+v", record)
	}
	// Independent observed actor38 state has the same scalar fields but a
	// different nested counter and sequence, and must not replay the early row.
	changed := selectedAccountKind06C0E009A240Payload(t, []byte{0, 0, 4, 0x84, 0x20}, []byte{0, 0, 1, 0x40})
	if selectedAccountKind06PayloadsMatch(req.Marshal(), changed) {
		t.Fatal("nested actor state was ignored")
	}
	req.Trailer = [4]byte{0xde, 0xad, 0xbe, 0xef}
	if _, err := decodeSelectedSense(req); err == nil {
		t.Fatal("arbitrary trailer accepted")
	}
}

func TestVenusPreludeCoalescedCaptures(t *testing.T) {
	raw, err := os.ReadFile("testdata/venus-prelude-senses.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Source string `json:"source"`
		Schema string `json:"schema_hex"`
	}
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range fixtures {
		t.Run(fixture.Source, func(t *testing.T) {
			data, err := hex.DecodeString(fixture.Schema)
			if err != nil {
				t.Fatal(err)
			}
			update, err := DecodeStorySense(data)
			if err != nil {
				t.Fatal(err)
			}
			if !venusLatePreludeSense(update) {
				t.Fatal("captured prelude rejected")
			}
			slices.Reverse(update.Records)
			if !venusLatePreludeSense(update) {
				t.Fatal("reordered prelude rejected")
			}
			for i := range update.Records {
				if update.Records[i].Sensor.Variant == 12 {
					update.Records[i].Sequence++
				}
			}
			if venusLatePreludeSense(update) {
				t.Fatal("later player report swallowed as prelude")
			}
			for n := range len(data) {
				if _, err := DecodeStorySense(data[:n]); err == nil {
					t.Fatalf("accepted truncation at %d", n)
				}
			}
		})
	}
}
