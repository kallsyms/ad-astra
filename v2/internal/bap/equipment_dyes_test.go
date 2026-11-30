package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestEquipmentMaterialsUseManifestDefaultsAndLockedPalettes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		kind     int
		expected map[uint32]uint32
	}{
		{0x8e0e, map[uint32]uint32{1667433279: 3199611724, 1667433278: 3195987603}},
		{0x80c8, map[uint32]uint32{662199250: 569834638, 1367384683: 3309718759, 218592586: 1645792872}},
	} {
		dyes := resolvedEquipmentDyes(db.Item{RawBAPKind: tc.kind}, nil)
		if len(dyes) != len(tc.expected) {
			t.Fatal("missing definition palettes", tc.kind, dyes)
		}
		for _, d := range dyes {
			channel, ok := investment.DyeChannelHash(d.PaletteLookupIndex)
			if !ok {
				t.Fatal(d)
			}
			hash, ok := investment.CustomizationHash(d.Color, false)
			if !ok || tc.expected[channel] != hash {
				t.Fatal("palette differs from manifest", d, hash)
			}
		}
	}
}
