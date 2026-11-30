package bap

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestBubbleMemberUnknown20LegacyJSONAndNativeBits(t *testing.T) {
	t.Parallel()
	for _, value := range []uint32{0, 1, 1<<19 | 1, 1<<20 - 1} {
		member := bubbleMember{Unknown20: value}
		encoded, err := json.Marshal(member)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}
		if _, exists := fields["Unknown20"]; exists {
			t.Fatal("neutral Go name escaped into legacy JSON", string(encoded))
		}
		var legacyValue uint32
		if err := json.Unmarshal(fields["Count"], &legacyValue); err != nil || legacyValue != value {
			t.Fatalf("legacy Count value %s: got %d, want %d, err=%v", fields["Count"], legacyValue, value, err)
		}
		var restored bubbleMember
		if err := json.Unmarshal(encoded, &restored); err != nil || restored.Unknown20 != value {
			t.Fatalf("legacy JSON decode: got %d, want %d, err=%v", restored.Unknown20, value, err)
		}
	}

	// Pristine 1.24 descriptors: 80800c6f fields +0/+4/+8 use 32/2
	// bits followed by 80800e4a's 8/2/5/1 bits. The required unsigned
	// 20-bit field at native +20 therefore occupies wire bits [50,70).
	// These offsets establish representation, not a native bit-index meaning.
	var before, after SchemaBitWriter
	writeBubbleMember(&before, bubbleMember{})
	writeBubbleMember(&after, bubbleMember{Unknown20: 1<<20 - 1})
	baseline, changed := before.Bytes(), after.Bytes()
	if len(baseline) != len(changed) {
		t.Fatal("native member length changed")
	}
	for bit := 0; bit < len(baseline)*8; bit++ {
		oldBit := (baseline[bit/8] >> (7 - bit%8)) & 1
		newBit := (changed[bit/8] >> (7 - bit%8)) & 1
		if bit >= 50 && bit < 70 {
			if oldBit != 0 || newBit != 1 {
				t.Fatalf("native unsigned field bit %d: %d -> %d", bit, oldBit, newBit)
			}
		} else if oldBit != newBit {
			t.Fatalf("unrelated native member bit %d changed", bit)
		}
	}
}

func TestBubbleMemberUnknown20CapturedMembershipJSONRoundTrip(t *testing.T) {
	t.Parallel()
	// Original hardware June16 S0b frame1054; this is an encoding/JSON
	// compatibility witness, not proof of the native field's semantic name.
	body := crossingResponse(t, 1054, SAReplicateMembership).Body
	membership, ok := decodeTowerMembership(body)
	if !ok || len(membership.Members) == 0 {
		t.Fatal("captured full membership missing")
	}
	for index, member := range membership.Members {
		encoded, err := json.Marshal(member)
		if err != nil {
			t.Fatal(err)
		}
		var restored bubbleMember
		if err := json.Unmarshal(encoded, &restored); err != nil {
			t.Fatal(err)
		}
		membership.Members[index] = restored
	}
	if got := membership.marshal(); !bytes.Equal(got, body) {
		t.Fatalf("hardware membership changed through legacy JSON\ngot  %x\nwant %x", got, body)
	}
}
