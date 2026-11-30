package bap

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"
)

//go:embed testdata/global-activity-unknown60-native.json
var globalActivityUnknown60Native []byte

func TestGlobalActivityUnknown60LegacyJSONAndNativeBits(t *testing.T) {
	t.Parallel()
	var fixture struct {
		BodyHex   string `json:"body_hex"`
		BitOffset int    `json:"unknown60_bit_offset"`
	}
	if err := json.Unmarshal(globalActivityUnknown60Native, &fixture); err != nil {
		t.Fatal(err)
	}
	original, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	state, err := ParseGlobalActivityState(original)
	if err != nil || !state.Unknown60 {
		t.Fatal("retained generated S01 required Boolean", state.Unknown60, err)
	}
	for _, value := range []bool{true, false} {
		t.Run(map[bool]string{true: "true", false: "false"}[value], func(t *testing.T) {
			state := state
			state.Unknown60 = value
			legacy, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(legacy, &fields); err != nil {
				t.Fatal(err)
			}
			if _, exists := fields["Unknown60"]; exists {
				t.Fatal("neutral Go name changed the legacy JSON format")
			}
			var actual bool
			if err := json.Unmarshal(fields["Valid"], &actual); err != nil || actual != value {
				t.Fatal("legacy Valid key", actual, err)
			}
			var restored GlobalActivityState
			if err := json.Unmarshal(legacy, &restored); err != nil || restored.Unknown60 != value {
				t.Fatal("legacy JSON input did not preserve the required Boolean", err)
			}
			body, err := restored.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			// This bit offset comes from the independent native descriptor walk,
			// before the variable map. Every other original bit must stay exact.
			want := bytes.Clone(original)
			if !value {
				want[fixture.BitOffset/8] &^= byte(1 << (7 - fixture.BitOffset%8))
			}
			if !bytes.Equal(body, want) {
				t.Fatal("whole encoded S01 differs outside the expected Boolean value")
			}
			decoded, err := ParseGlobalActivityState(body)
			if err != nil || decoded.Unknown60 != value {
				t.Fatal("native Boolean round trip", decoded.Unknown60, err)
			}
		})
	}
}
