package investment

import "testing"

func TestNightfallStrikeActivitySelection(t *testing.T) {
	if len(nightfallStrikeActivities) == 0 {
		t.Fatal("nightfall strike activity map is empty")
	}
	for hash, wantKind := range nightfallStrikeActivities {
		if hash == 0 || wantKind == "" {
			t.Fatalf("invalid nightfall strike entry: %08x -> %q", hash, wantKind)
		}
		gotKind, admitted := NightfallStrikeActivity(hash)
		if !admitted || gotKind != wantKind {
			t.Fatalf("NightfallStrikeActivity(%08x) = (%q, %v), want (%q, true)", hash, gotKind, admitted, wantKind)
		}
		// Nightfall playlist children must remain distinct from Heroic playlist children.
		if _, inHeroic := HeroicStrikeActivity(hash); inHeroic {
			t.Fatalf("nightfall strike %08x (%s) overlaps with Heroic playlist", hash, wantKind)
		}
	}

	// Non-Nightfall activities (zero hash, playlist parents, Heroic children, story/other strikes) are rejected.
	for _, hash := range []uint32{0, 0x6841edf8, 0xcf3577bb, 0x440b2150, 0xfbfdf050, 0xf9988d64, 0x8529c59a, 0xd51e1dca, 0x31a01db8} {
		if kind, admitted := NightfallStrikeActivity(hash); admitted {
			t.Fatalf("non-nightfall activity %08x admitted as %q", hash, kind)
		}
	}
}
