package bap

import (
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestEquipmentDyesClearUnusedChannels(t *testing.T) {
	t.Parallel()
	var w SchemaBitWriter
	writeEquipmentDyes(&w, []db.ItemDye{{PaletteLookupIndex: 5, Color: 4276}})
	r := newBubbleReader(w.Bytes())
	if !r.bit() {
		t.Fatal("missing dye override")
	}
	for n := range 6 {
		if !r.bit() {
			t.Fatal("channel absent")
		}
		channel := int(r.u(8)) - 128
		if !r.bit() {
			t.Fatal("color absent")
		}
		color := int(r.u(16)) - 32768
		if n == 0 {
			if channel != 5 || color != 4276 {
				t.Fatal(channel, color)
			}
		} else if channel != -1 || color != -1 {
			t.Fatal("stale dye channel", n, channel, color)
		}
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
}

// The legacy JSON keys and complete native dye block come from actual Roster027 B.
// The 157-bit dye block starts at card bit 1668; only trailing zero padding is added.
func TestEquipmentDyePaletteLookupIndexCompatibility(t *testing.T) {
	t.Parallel()
	const legacy = `[{"channel":1,"color":3805},{"channel":0,"color":567},{"channel":2,"color":569}]`
	var dyes []db.ItemDye
	if err := json.Unmarshal([]byte(legacy), &dyes); err != nil {
		t.Fatal(err)
	}
	if len(dyes) != 3 || dyes[0].PaletteLookupIndex != 1 || dyes[1].PaletteLookupIndex != 0 || dyes[2].PaletteLookupIndex != 2 {
		t.Fatalf("legacy nonzero lookup indices lost: %+v", dyes)
	}
	encoded, err := json.Marshal(dyes)
	if err != nil || string(encoded) != legacy {
		t.Fatalf("legacy JSON changed: %s, %v", encoded, err)
	}
	var w SchemaBitWriter
	writeEquipmentDyes(&w, dyes)
	const captured = "e071dbb80c11be0b04737fbfffdfeffff7fbfff8"
	if got := hex.EncodeToString(w.Bytes()); got != captured {
		t.Fatalf("captured Roster dye block changed: got %s, want %s", got, captured)
	}
}
