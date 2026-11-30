package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
)

func TestActivityScoreboardConfigurationKeyLegacyJSON(t *testing.T) {
	t.Parallel()
	// Native808008d0: reset0/authority1, absent vectors, present raw32
	// configuration key, absent clock. These literal40-bit records do not
	// derive their expected bytes from the Go encoder.
	for _, test := range []struct {
		key     uint32
		wireHex string
	}{
		{0, "4200000000"},
		{0x811c9dc5, "4302393b8a"},
		{0xffffffff, "43fffffffe"},
	} {
		t.Run(fmt.Sprintf("%08x", test.key), func(t *testing.T) {
			legacy := []byte(fmt.Sprintf(`{"DefinitionHash":%d}`, test.key))
			var state ActivityScoreboard
			if err := json.Unmarshal(legacy, &state); err != nil {
				t.Fatal(err)
			}
			if state.ConfigurationKey == nil || *state.ConfigurationKey != test.key {
				t.Fatalf("legacy JSON key was not retained: %#v", state.ConfigurationKey)
			}
			encodedJSON, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encodedJSON, &fields); err != nil {
				t.Fatal(err)
			}
			if string(fields["DefinitionHash"]) != fmt.Sprint(test.key) || fields["ConfigurationKey"] != nil {
				t.Fatalf("legacy JSON representation changed: %s", encodedJSON)
			}
			record, err := state.marshal(false)
			if err != nil {
				t.Fatal(err)
			}
			want, err := hex.DecodeString(test.wireHex)
			if err != nil {
				t.Fatal(err)
			}
			if record.Bits != 40 || !bytes.Equal(record.Data, want) {
				t.Fatalf("configuration key wire changed: got%x/%d, want%x/40", record.Data, record.Bits, want)
			}
			decoded, reset, err := parseActivityScoreboard(record)
			if err != nil || reset || decoded.ConfigurationKey == nil || *decoded.ConfigurationKey != test.key {
				t.Fatalf("configuration key parse changed: reset=%v err=%v state=%#v", reset, err, decoded)
			}
		})
	}
	var absent ActivityScoreboard
	if err := json.Unmarshal([]byte(`{"DefinitionHash":null}`), &absent); err != nil || absent.ConfigurationKey != nil {
		t.Fatalf("legacy null key changed: state=%#v err=%v", absent, err)
	}
}
