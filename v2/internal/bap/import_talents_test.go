package bap

import (
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"testing"
)

func TestEquipmentDyesClearUnusedChannels(t *testing.T) {
	var w SchemaBitWriter
	writeEquipmentDyes(&w, []db.ItemDye{{Channel: 5, Color: 4276}})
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
