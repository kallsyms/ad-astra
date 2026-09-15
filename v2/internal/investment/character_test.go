package investment

import "testing"

func TestCharacterIdentityEnums(t *testing.T) {
	classes := []uint32{3655393761, 671679327, 2271682572}
	races := []uint32{3887404748, 2803282938, 898834093}
	genders := []uint32{3111576190, 2204441813}
	for c := ClassTitan; c <= ClassWarlock; c++ {
		for r := RaceHuman; r <= RaceExo; r++ {
			for g := GenderMasculine; g <= GenderFeminine; g++ {
				pc, ok := ParseClass(c.String())
				if !ok || pc != c || c.Hash() != classes[c] {
					t.Fatal(c)
				}
				pr, ok := ParseRace(r.String())
				if !ok || pr != r || r.Hash() != races[r] {
					t.Fatal(r)
				}
				pg, ok := ParseGender(g.String())
				if !ok || pg != g || g.Hash() != genders[g] {
					t.Fatal(g)
				}
				hr, ok := RaceByHash(r.Hash())
				if !ok || hr != r {
					t.Fatal(r)
				}
			}
		}
	}
	if _, ok := ParseClass("any"); ok {
		t.Fatal("non-playable class accepted")
	}
	if _, ok := ParseRace("unknown"); ok {
		t.Fatal("unknown race accepted")
	}
	if _, ok := ParseGender("unknown"); ok {
		t.Fatal("unknown gender accepted")
	}
}
