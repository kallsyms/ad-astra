package bap

import (
	"encoding/hex"
	"testing"
)

const ghostSenseHex = "003afed1b401600d300000003800000000000000100000000b0100404380000000c040153a40000000400000001fc000004000000040000000000000004000000040000000000000000000000100"

// A newly observed collectible, not the Restoration mission scan. This tests
// the general incident envelope against a live input absent from our original
// hardware fixtures. No semantics are assigned to the event-specific payload.
func TestDeadGhostCollectionIncident(t *testing.T) {
	b, err := hex.DecodeString("12f037889470b89d0c8800000003bcd7b212804000811c9dc5811c9dc5811c9dc5200000000ef35ec80c0003c4dda8b71ca135d50defc3fa1b7b7242edf8383d963ad883d0c1c8260bee30000000e0")
	if err != nil {
		t.Fatal(err)
	}
	x, err := DecodeStoryIncident(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Events) != 2 || x.Events[0] != 1504 || x.Events[1] != 1777 || len(x.Arguments) != 0 || len(x.Payload) != 74 {
		t.Fatalf("unexpected collectible incident: %+v", x)
	}
	for n := 0; n < len(b); n++ {
		if _, err := DecodeStoryIncident(b[:n]); err == nil {
			t.Fatalf("accepted collectible incident truncation %d", n)
		}
	}
}

func TestStoryCaptureDecoders(t *testing.T) {
	b, _ := hex.DecodeString(ghostSenseHex)
	x, err := DecodeStorySense(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Records) != 1 || !restorationGhostSense(x.Records[0]) || x.Records[0].Sequence != 2 {
		t.Fatalf("%+v", x)
	}
	for n := 0; n < len(b); n++ {
		if _, err := DecodeStorySense(b[:n]); err == nil {
			t.Fatalf("accepted truncation %d", n)
		}
	}
	bad := append([]byte(nil), b...)
	bad[len(bad)-1] |= 1
	if _, err := DecodeStorySense(bad); err == nil {
		t.Fatal("accepted nonzero padding")
	}
	bad = append([]byte(nil), b...)
	writeMSBUintBits(bad, 199, 32, 0x8080ffff)
	if _, err := DecodeStorySense(bad); err == nil {
		t.Fatal("accepted unknown dynamic schema")
	}
	for _, tc := range []struct {
		hex string
		id  uint16
		n   int
	}{
		{"0dbb01a47f1fbce8800000003bcd7b2000", 2934, 13},
		{"0d7a87447f1fbd08800000003bcd7b20800000003bcd7b2030000f1346a35595be113266cd1e4b3be25981f4feb0a998c1f108b1415041e065daa840f6c0", 2805, 58},
	} {
		b, _ := hex.DecodeString(tc.hex)
		x, err := DecodeStoryIncident(b)
		if err != nil {
			t.Fatal(err)
		}
		if len(x.Events) != 1 || x.Events[0] != tc.id || len(x.Payload) != tc.n {
			t.Fatalf("%+v", x)
		}
		for n := 0; n < len(b); n++ {
			if _, err := DecodeStoryIncident(b[:n]); err == nil {
				t.Fatalf("accepted incident truncation %d", n)
			}
		}
	}
}
func TestStoryCoalescedSense(t *testing.T) {
	b, _ := hex.DecodeString(ghostSenseHex)
	const recordBits = 607
	joined := make([]byte, 154)
	for n := 0; n < 2; n++ {
		for bit := 0; bit < recordBits; bit++ {
			writeMSBUintBits(joined, 10+n*recordBits+bit, 1, readMSBUintBits(b, 10+bit, 1))
		}
	}
	x, err := DecodeStorySense(joined)
	if err != nil || len(x.Records) != 2 {
		t.Fatalf("batch: %+v %v", x, err)
	}
	// A recognized first record must not make a mixed unsupported batch valid.
	writeMSBUintBits(joined, 10+recordBits+1+32, 7, 13)
	if _, err := DecodeStorySense(joined); err == nil {
		t.Fatal("accepted unsupported second record")
	}
}

func TestStoryProjectionCaptureAvailable(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	wanted := 0
	for _, list := range storyObjectiveRows {
		wanted += len(list)
	}
	if len(rows) != wanted {
		t.Fatalf("rows=%d", len(rows))
	}
	for key, row := range rows {
		if row.Body[1]&0x80 != 0 {
			t.Fatalf("unexpected authority map %+v", key)
		}
	}
}

// Real request decoding through the adapter, with two independent writers.
