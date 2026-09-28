package bap

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestTalentDeltaMatchesRetailSchema(t *testing.T) {
	// Retail 20260529-003132 selected inventory, sequence 258, key
	// 60000019d42416a9. Only the item row is retained here.
	full, err := hex.DecodeString("b000000cea120b54c0000000000000001e00000003000000018000c163780000c8ac000064560000322b00db8f80807f7f7f8980807f7f7f8c8080c0424000000000000000000040000040000040000000000000000040000000000000000000002000000000000000100bfffbfffbfffbfffbfffbfffbfffbfffe0000000200000002000000020000000200000002000000020000000200000000")
	if err != nil {
		t.Fatal(err)
	}
	state := investment.TalentState{Grid: 132, Progression: 109, XP: [3]int32{3210, 3210, 3210}, Abilities: [5][3]int8{{15, 0, 0}, {-1, -1, -1}, {9, 0, 0}, {-1, -1, -1}, {12, 0, 0}}}
	for _, n := range []int{9, 12, 15, 24} {
		state.Nodes[n] = 1
	}
	// Extract the entire retail root.4 except the unexported final variant byte.
	var want SchemaBitWriter
	for range 4 {
		want.WriteBit(false)
	}
	for at := 233; at < 843; at++ {
		want.WriteBit(readMSBUintBits(full, at, 1) != 0)
	}
	for range 3 {
		want.WriteBit(false)
	}
	got := BuildTalentStateDelta(state)
	if !bytes.Equal(got, want.Bytes()) {
		t.Fatalf("talent delta differs from retail\ngot %x\nwant %x", got, want.Bytes())
	}
}

func TestImportedDyeAndLevelWireFields(t *testing.T) {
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
	state := investment.TalentState{ItemLevel: 48, RequiredLevel: 40, QualityLevel: 0, Grid: 326, Progression: 228}
	body := buildImportedItemDelta(state)
	r = newBubbleReader(body)
	if r.u(2) != 0 || !r.bit() {
		t.Fatal("unexpected item root prefix")
	}
	for _, want := range []int{48, 40} {
		if !r.bit() {
			t.Fatal("missing level")
		}
		if got := int64(r.u(32)) - 2147483648; got != int64(want) {
			t.Fatal(got, want)
		}
	}
	if !r.bit() || r.u(16) != 32768 || r.bit() || !r.bit() {
		t.Fatal("bad quality/talent prefix")
	}
}

// The imported firearm fixture uses grid 326; starter items now also have
// persisted native talent state and must not be mistaken for that firearm.
