package investment

import "testing"

func TestHeroicStrikeActivitySelection(t *testing.T) {
	if len(heroicStrikeActivities) == 0 {
		t.Fatal("heroic strike activity map is empty")
	}
	for hash, wantKind := range heroicStrikeActivities {
		if hash == 0 || wantKind == "" {
			t.Fatalf("invalid heroic strike entry: %08x -> %q", hash, wantKind)
		}
		gotKind, admitted := HeroicStrikeActivity(hash)
		if !admitted || gotKind != wantKind {
			t.Fatalf("HeroicStrikeActivity(%08x) = (%q, %v), want (%q, true)", hash, gotKind, admitted, wantKind)
		}
		// Heroic playlist children must remain distinct from Nightfall playlist children.
		if _, inNightfall := NightfallStrikeActivity(hash); inNightfall {
			t.Fatalf("heroic strike %08x (%s) overlaps with Nightfall playlist", hash, wantKind)
		}
	}

	// Non-Heroic activities (zero hash, playlist parent, Nightfall children, story/other strikes) are rejected.
	for _, hash := range []uint32{0, 0xcf3577bb, 0x6841edf8, 0xcc01ce00, 0xf9988d64, 0x8529c59a, 0xd51e1dca} {
		if kind, admitted := HeroicStrikeActivity(hash); admitted {
			t.Fatalf("non-heroic activity %08x admitted as %q", hash, kind)
		}
	}
}

func TestHeroicStrikeEngramSupportsOrdinaryCryptarchConsumption(t *testing.T) {
	engram, ok := APIItemByHash(HeroicStrikeEngramHash)
	if !ok {
		t.Fatal("heroic strike engram definition missing")
	}
	for _, vendor := range []struct{ index, sale int }{{17, 88}, {37, 80}} {
		sale, found := CryptarchSaleByIndex(vendor.index, vendor.sale)
		if !found || sale.CostKind != engram.RawKind {
			t.Fatal("engram input identity mismatch", vendor)
		}
		for _, class := range []string{"titan", "hunter", "warlock"} {
			reward, err := CryptarchReward(sale, class, "60000019feed0001")
			if err != nil || !reward.Equippable || reward.TierType != engram.TierType || reward.BucketHash != engram.BucketHash {
				t.Fatalf("%s decryption: %+v %v", class, reward, err)
			}
		}
	}
}
