package bap

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"
)

//go:embed testdata/global-activity-unknown60-native.json
var globalActivityUnknown518Fixture []byte

func TestGlobalActivityUnknown518LegacyJSONAndNativeBits(t *testing.T) {
	t.Parallel()
	var fixture struct {
		BodyHex string `json:"body_hex"`
	}
	if err := json.Unmarshal(globalActivityUnknown518Fixture, &fixture); err != nil {
		t.Fatal(err)
	}
	original, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	state, err := ParseGlobalActivityState(original)
	if err != nil || state.Unknown518 != EmptyDefinitionHash {
		t.Fatal("retained generated S01 operand", state.Unknown518, err)
	}
	for _, test := range []struct {
		name  string
		value uint32
	}{
		{"retained", EmptyDefinitionHash},
		{"different-bits", 0x01234567},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := state
			state.Unknown518 = test.value
			legacy, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(legacy, &fields); err != nil {
				t.Fatal(err)
			}
			if _, exists := fields["Unknown518"]; exists {
				t.Fatal("neutral Go name changed the legacy JSON format")
			}
			var actual uint32
			if err := json.Unmarshal(fields["VariableStateHash"], &actual); err != nil || actual != test.value {
				t.Fatal("legacy VariableStateHash key", actual, err)
			}
			var restored GlobalActivityState
			if err := json.Unmarshal(legacy, &restored); err != nil || restored.Unknown518 != test.value {
				t.Fatal("legacy JSON input did not preserve the operand", err)
			}
			body, err := restored.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			// Independent native decoding of this original generated-server
			// Council003 body puts the +518 u32 after its four Boolean entries,
			// at bit956. This is byte preservation, not a new semantic value.
			want := bytes.Clone(original)
			for bit := 0; bit < 32; bit++ {
				offset := 956 + bit
				mask := byte(1 << (7 - offset%8))
				want[offset/8] &^= mask
				if test.value&(uint32(1)<<(31-bit)) != 0 {
					want[offset/8] |= mask
				}
			}
			if !bytes.Equal(body, want) {
				t.Fatal("whole S01 changed outside the expected +518 bits")
			}
		})
	}
}
