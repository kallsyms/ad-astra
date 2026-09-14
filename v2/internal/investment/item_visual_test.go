package investment

import "testing"

func TestVisualDefinitionClassArrangement(t *testing.T) {
	// Universal racing armor has a different model for each class.
	v := ItemVisualDefinition{ArtArrangement: -1, Arrangements: []ItemArtArrangement{{0, 9}, {3655393761, 3126}, {671679327, 2893}, {2271682572, 3314}}}
	for class, want := range map[string]int{"titan": 3126, "hunter": 2893, "warlock": 3314, "unknown": 9} {
		if got := v.ArrangementForClass(class); got != want {
			t.Fatalf("%s=%d, want %d", class, got, want)
		}
	}
}

func TestVisualCatalogIndicesMatchHardwareEquipment(t *testing.T) {
	// 20260528-235221 Titan card: these are separate pattern/model fields,
	// not raw item kinds. The first-gun card supplies Khvostov's indices.
	for kind, want := range map[uint16][2]int{0x80cc: {-1, 191}, 0x80c6: {-1, 188}, 0x80c8: {-1, 189}, 0x80ce: {-1, 192}, 0x80ca: {-1, 190}, 0x8e0e: {19, 2364}, 0x8dbd: {18, 2321}, 0x835e: {0, -1}} {
		d, ok := APIItemByRawKind(kind)
		if !ok || d.Visual == nil {
			t.Fatalf("missing visual definition %04x", kind)
		}
		if got := [2]int{d.Visual.WeaponPattern, d.Visual.ArrangementForClass("titan")}; got != want {
			t.Fatalf("%04x=%v, want %v", kind, got, want)
		}
	}
}
