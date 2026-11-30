package bap

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"
)

//go:embed testdata/global-activity-unknown60-native.json
var globalActivityReferenceIndexFixture []byte

func TestGlobalActivityReferenceIndexLegacyJSONAndNativeBits(t *testing.T) {
	t.Parallel()
	var fixture struct {
		BodyHex string `json:"body_hex"`
	}
	if err := json.Unmarshal(globalActivityReferenceIndexFixture, &fixture); err != nil {
		t.Fatal(err)
	}
	original, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	state, err := ParseGlobalActivityState(original)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		index int32
	}{
		{"retained", state.ReferenceIndex},
		{"absent-sentinel", -1},
		{"maximum-wire-value", 1022},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := state
			state.ReferenceIndex = test.index
			legacy, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(legacy, &fields); err != nil {
				t.Fatal(err)
			}
			if _, exists := fields["ReferenceIndex"]; exists {
				t.Fatal("reference Go name changed the legacy JSON format")
			}
			var actual int32
			if err := json.Unmarshal(fields["InsertionPoint"], &actual); err != nil || actual != test.index {
				t.Fatal("legacy InsertionPoint key", actual, err)
			}
			var restored GlobalActivityState
			if err := json.Unmarshal(legacy, &restored); err != nil || restored.ReferenceIndex != test.index {
				t.Fatal("legacy JSON input did not preserve the reference index", err)
			}
			body, err := restored.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			// The independently native-decoded generated Council003 S01 puts
			// the biased10-bit +54 operand at bits611..620. These are codec
			// boundary values, not proposed playable insertion-point choices.
			want := bytes.Clone(original)
			for bit := 0; bit < 10; bit++ {
				offset := 611 + bit
				mask := byte(1 << (7 - offset%8))
				want[offset/8] &^= mask
				if uint32(test.index+1)&(uint32(1)<<(9-bit)) != 0 {
					want[offset/8] |= mask
				}
			}
			if !bytes.Equal(body, want) {
				t.Fatal("whole S01 changed outside the reference-index bits")
			}
		})
	}
}
