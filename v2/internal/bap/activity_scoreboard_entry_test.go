package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// Fixtures are constructed from the native8080099a type9/raw32 descriptor and
// independently decoded by NativeSchemaReader. They do not come from this codec.
func TestActivityScoreboardEntryNativeKeyBits(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Cases []struct {
			RawKey    uint32 `json:"raw_key"`
			RawKeyHex string `json:"raw_key_hex"`
			Bits      int    `json:"bits"`
			RecordHex string `json:"record_hex"`
		} `json:"cases"`
	}
	data, err := os.ReadFile("testdata/activity-scoreboard-entry-native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 4 {
		t.Fatal("native key fixture must include zero, authored key and both high-bit boundaries")
	}
	for _, test := range fixture.Cases {
		t.Run(test.RawKeyHex, func(t *testing.T) {
			wire, err := hex.DecodeString(test.RecordHex)
			if err != nil {
				t.Fatal(err)
			}
			parsed, reset, err := parseActivityScoreboard(initialSensorRecord{Data: wire, Bits: test.Bits})
			if err != nil || reset || parsed.Unknown4438 == nil || len(*parsed.Unknown4438) != 1 {
				t.Fatalf("native entry decode: reset=%v err=%v state=%#v", reset, err, parsed)
			}
			entry := (*parsed.Unknown4438)[0]
			if entry.DefinitionKey == nil || uint32(*entry.DefinitionKey) != test.RawKey ||
				entry.Unknown08 == nil || *entry.Unknown08 != 0 || entry.Team == nil || *entry.Team != 16 {
				t.Fatalf("native field bits or companions changed: %#v", entry)
			}
			key, character, team := int32(test.RawKey), uint64(0), int8(16)
			entries := []ActivityScoreboardEntry{{DefinitionKey: &key, Unknown08: &character, Team: &team}}
			encoded, err := (ActivityScoreboard{Unknown4438: &entries}).marshal(false)
			if err != nil {
				t.Fatal(err)
			}
			if encoded.Bits != test.Bits || !bytes.Equal(encoded.Data, wire) {
				t.Fatalf("raw key %08x: got %x/%d bits, native wants %x/%d", test.RawKey, encoded.Data, encoded.Bits, wire, test.Bits)
			}
		})
	}
}

func TestActivityScoreboardEntryDefinitionKeyLegacyJSON(t *testing.T) {
	t.Parallel()
	legacy := []byte(`{"Unknown00":322170965,"Unknown08":0,"Team":16}`)
	var entry ActivityScoreboardEntry
	if err := json.Unmarshal(legacy, &entry); err != nil {
		t.Fatal(err)
	}
	if entry.DefinitionKey == nil || *entry.DefinitionKey != 0x1333f055 {
		t.Fatalf("legacy definition key was not retained: %#v", entry.DefinitionKey)
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, legacy) {
		t.Fatalf("legacy entry JSON changed: got%s, want%s", encoded, legacy)
	}
}
