package investment

import (
	"fmt"
	"testing"
)

func TestCrotaLootDifficultyAndClassRestrictions(t *testing.T) {
	// Independent original-2015 table: hard exclusive primary weapons never
	// replace the normal-only special/heavy eligibility on a normal completion.
	normalOnly := map[uint32]bool{560601823: true, 3615265777: true, 2361858758: true, 1267147308: true, 788203480: true}
	hardOnly := map[uint32]bool{868574327: true, 4144666151: true, 437329200: true, 4252504452: true}
	for class, name := range []string{"titan", "hunter", "warlock"} {
		for _, hard := range []bool{false, true} {
			for _, encounter := range []string{"abyss", "bridge", "council", "finale", "abyss-chest", "hall-chest"} {
				for seed := range 60 {
					credits, err := CrotaEncounterRewards(fmt.Sprint(seed), "guardian", name, encounter, hard)
					if err != nil {
						t.Fatal(err)
					}
					shared := encounter == "council" || encounter == "abyss-chest" || encounter == "hall-chest"
					want := 1
					if hard && !shared {
						want = 2
					}
					if len(credits) != want {
						t.Fatal("incorrect credit count", credits)
					}
					for _, credit := range credits {
						for _, item := range credit.Items {
							d, _ := APIItemByHash(item.Hash)
							if d.ClassType != 3 && d.ClassType != class {
								t.Fatal("foreign armor", d.Name)
							}
							if hard && normalOnly[item.Hash] || !hard && hardOnly[item.Hash] {
								t.Fatal("wrong difficulty weapon", d.Name)
							}
							if shared && credit.Slot != "crotas-end/"+encounter+"/shared" {
								t.Fatal("shared encounter has difficulty lockout")
							}
						}
					}
				}
			}
		}
	}
}
