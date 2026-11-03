package bapwire

import (
	"encoding/hex"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

func TestParticipationUnknown3D9PreservesSignedWireAndLegacyJSON(t *testing.T) {
	// Native 80801927 has six absent predecessors, then one presence bit and
	// an eight-bit code biased by 0x80. These literal bodies were independently
	// decoded against the native descriptor, including the final zero pad bit.
	for _, fixture := range []struct {
		value int8
		body  string
	}{
		{-128, "0200"},
		{-1, "02fe"},
		{0, "0300"},
		{1, "0302"},
		{127, "03fe"},
	} {
		t.Run(strconv.Itoa(int(fixture.value)), func(t *testing.T) {
			var roster ParticipationRoster
			legacy := []byte(`{"Ready":` + strconv.Itoa(int(fixture.value)) + `}`)
			if err := json.Unmarshal(legacy, &roster); err != nil || roster.Unknown3D9 == nil || *roster.Unknown3D9 != fixture.value {
				t.Fatal("legacy signed-byte JSON changed", roster, err)
			}
			var writer bitstream.SchemaBitWriter
			if err := roster.WriteTo(&writer); err != nil {
				t.Fatal(err)
			}
			if got := hex.EncodeToString(writer.Bytes()); got != fixture.body {
				t.Fatal("native signed-byte body changed", got, fixture.body)
			}
			encoded, err := json.Marshal(roster)
			if err != nil {
				t.Fatal(err)
			}
			var keys map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &keys); err != nil {
				t.Fatal(err)
			}
			if string(keys["Ready"]) != strconv.Itoa(int(fixture.value)) || keys["Unknown3D9"] != nil {
				t.Fatal("persisted participation JSON key changed", string(encoded))
			}
		})
	}
	var writer bitstream.SchemaBitWriter
	if err := (ParticipationRoster{}).WriteTo(&writer); err != nil || hex.EncodeToString(writer.Bytes()) != "00" {
		t.Fatal("absent final byte became present", writer.Bytes(), err)
	}
}
