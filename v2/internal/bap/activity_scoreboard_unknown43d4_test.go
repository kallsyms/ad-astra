package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestActivityScoreboardUnknown43D4LegacyJSON(t *testing.T) {
	t.Parallel()
	// Native808008d0 root2: presence, count5, optional float32 entries.
	// These literal records hold every other field absent and do not derive
	// their expected bytes from the Go encoder.
	for _, test := range []struct {
		name    string
		legacy  string
		values  string
		wireHex string
		bits    int
	}{
		{"absent", `{"Totals":null}`, "null", "40", 8},
		{"empty", `{"Totals":[]}`, "[]", "4800", 13},
		{"sparse", `{"Totals":[null,1.25]}`, "[null,1.25]", "4893fa000000", 47},
	} {
		t.Run(test.name, func(t *testing.T) {
			var state ActivityScoreboard
			if err := json.Unmarshal([]byte(test.legacy), &state); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			if string(fields["Totals"]) != test.values || fields["Unknown43D4"] != nil {
				t.Fatalf("legacy JSON representation changed: %s", encoded)
			}
			record, err := state.marshal(false)
			if err != nil {
				t.Fatal(err)
			}
			want, err := hex.DecodeString(test.wireHex)
			if err != nil {
				t.Fatal(err)
			}
			if record.Bits != test.bits || !bytes.Equal(record.Data, want) {
				t.Fatalf("vector wire changed: got%x/%d want%x/%d", record.Data, record.Bits, want, test.bits)
			}
			decoded, reset, err := parseActivityScoreboard(record)
			if err != nil || reset {
				t.Fatalf("parse vector: reset=%v err=%v", reset, err)
			}
			values, err := json.Marshal(decoded.Unknown43D4)
			if err != nil || string(values) != test.values {
				t.Fatalf("decoded vector changed: %s err=%v", values, err)
			}
		})
	}
}
