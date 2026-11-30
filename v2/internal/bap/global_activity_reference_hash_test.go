package bap

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"
)

//go:embed testdata/global-activity-unknown60-native.json
var globalActivityReferenceHashFixture []byte

func TestGlobalActivityReferenceHashLegacyJSONAndNativeBits(t *testing.T) {
	t.Parallel()
	var fixture struct {
		BodyHex string `json:"body_hex"`
	}
	if err := json.Unmarshal(globalActivityReferenceHashFixture, &fixture); err != nil {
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
		name string
		hash uint32
	}{
		{"retained", state.ReferenceHash},
		{"zero", 0},
		{"all-ones", ^uint32(0)},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := state
			state.ReferenceHash = test.hash
			legacy, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(legacy, &fields); err != nil {
				t.Fatal(err)
			}
			if _, exists := fields["ReferenceHash"]; exists {
				t.Fatal("neutral Go name changed the legacy JSON format")
			}
			var actual uint32
			if err := json.Unmarshal(fields["SpawnHash"], &actual); err != nil || actual != test.hash {
				t.Fatal("legacy SpawnHash key", actual, err)
			}
			var restored GlobalActivityState
			if err := json.Unmarshal(legacy, &restored); err != nil || restored.ReferenceHash != test.hash {
				t.Fatal("legacy JSON input did not preserve the reference hash", err)
			}
			body, err := restored.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			// The original generated-server Council003 body was independently
			// decoded with native schema80800b8f. Its +58 u32 starts at bit621.
			// This checks representation preservation, not hash semantics.
			want := bytes.Clone(original)
			for bit := 0; bit < 32; bit++ {
				offset := 621 + bit
				mask := byte(1 << (7 - offset%8))
				want[offset/8] &^= mask
				if test.hash&(uint32(1)<<(31-bit)) != 0 {
					want[offset/8] |= mask
				}
			}
			if !bytes.Equal(body, want) {
				t.Fatal("whole S01 changed outside the reference-hash bits")
			}
		})
	}
}
